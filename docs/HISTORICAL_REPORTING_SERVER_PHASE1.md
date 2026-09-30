# Historical Reporting Server — Phase 1 Installation Guide

> **Server:** `10.109.10.11` (Windows Server 2016 Standard)  
> **Goal:** Install and harden PostgreSQL 15 as the historical logging and reporting database.  
> **Status:** DEPLOYED — PostgreSQL 15 installed and running on .11:5432; pch01_production DB created  
> **Created:** 2026-07-15  
> **Last verified:** 2026-09-28 14:00 SAST — PostgreSQL 15 confirmed running; pch01_dt user active (pch01_2026); postgres superuser = wwAdmin; ready for filler820_production, filler_rebuilt_production, hmps_production creation  
> **Branch:** `feature/historical-reporting-server`

---

## 1. Scope

This document covers the **first phase** of building a dedicated historical reporting server:

1. Install PostgreSQL 15 on `10.109.10.11`.
2. Configure data directory, network binding, authentication, and logging.
3. Harden the instance (firewall, restricted users, no remote superuser login).
4. Verify connectivity from the dev machine and from `10.109.10.8`.
5. Leave the server ready for Phase 2 (data replication / ETL from `10.109.10.8`).

**Out of scope for Phase 1:** schema creation, data migration, reporting service, dashboards, replication.

---

## 2. Pre-installation findings

| Item | Value |
|---|---|
| OS | Microsoft Windows Server 2016 Standard, build 10.0.14393 |
| RAM | ~7.6 GB total, ~2.2 GB free |
| Disk (C:) | 930 GB free (93.7%) |
| PostgreSQL installed? | **No** |
| Existing listeners | HTTP (80), HTTPS (443), port `8090` (`aaGR` — likely AVEVA/Wonderware) |
| Port 5432 status | Closed / nothing listening |

**Note:** Port 8090 is already in use. Do **not** use 8090 for the future reporting service. Use `8091` or higher.

---

## 3. Prerequisites

Before starting:

- [ ] Administrator access to `10.109.10.11` (RDP or console).
- [ ] Maintenance window agreed (this server is not yet production-critical, but avoid disrupting `aaGR`).
- [ ] Decide the PostgreSQL data path. Recommendation: `D:\PostgreSQL\15\data` if a D: drive exists; otherwise `C:\PostgreSQL\15\data` to keep it outside `Program Files`.
- [ ] Decide service account. Recommendation: a dedicated `NT SERVICE\postgresql-x64-15` service account (installer default) or a domain service account if managed service accounts are in use.
- [ ] Plant subnet CIDR confirmed (e.g., `10.109.10.0/24`).

---

## 4. Download PostgreSQL 15

### 4.1 Official EDB installer

On `10.109.10.11`, open a browser or use PowerShell:

```powershell
# Create download folder
New-Item -ItemType Directory -Force -Path 'C:\Installers' | Out-Null

# Download PostgreSQL 15 EDB installer (64-bit)
Invoke-WebRequest `
    -Uri 'https://get.enterprisedb.com/postgresql/postgresql-15.12-1-windows-x64.exe' `
    -OutFile 'C:\Installers\postgresql-15.12-1-windows-x64.exe' `
    -UseBasicParsing
```

> **Note:** Verify the exact latest PostgreSQL 15 installer URL at https://www.enterprisedb.com/downloads/postgres-postgresql-downloads. The URL above is an example; update the version if a newer 15.x release is available.

### 4.2 Checksum verification (recommended)

Download the SHA256 checksum from the same page and verify:

```powershell
$expected = '<SHA256_FROM_EDB_WEBSITE>'
$actual   = (Get-FileHash 'C:\Installers\postgresql-15.12-1-windows-x64.exe' -Algorithm SHA256).Hash
if ($expected -eq $actual) { Write-Host 'Checksum OK' -ForegroundColor Green }
else { Write-Host 'Checksum MISMATCH' -ForegroundColor Red }
```

---

## 5. Install PostgreSQL 15

### 5.1 Silent install (recommended)

Run from an **elevated** PowerShell or CMD on `10.109.10.11`:

```powershell
C:\Installers\postgresql-15.12-1-windows-x64.exe `
    --mode unattended `
    --unattendedmodeui minimal `
    --superaccount postgres `
    --superpassword '<STRONG_POSTGRES_PASSWORD>' `
    --serverport 5432 `
    --install_runtimes 0
```

| Parameter | Purpose |
|---|---|
| `--mode unattended` | No GUI prompts |
| `--unattendedmodeui minimal` | Show only progress bar |
| `--superaccount postgres` | Default superuser name |
| `--superpassword` | Set a strong password for `postgres` user |
| `--serverport 5432` | Standard PostgreSQL port |
| `--install_runtimes 0` | Skip Visual C++ redistributables if already installed |

> **Security note:** Record the `postgres` password in the company password vault. Do not store it in plain text in this repository.

### 5.2 Confirm installation

After install completes:

```powershell
Get-Service postgresql-x64-15
```

Expected output: `Status = Running`, `StartType = Automatic`.

---

## 6. Post-installation configuration

### 6.1 Locate configuration files

Default paths with the EDB installer:

| Path | File |
|---|---|
| `C:\Program Files\PostgreSQL\15\data\` | `postgresql.conf` |
| `C:\Program Files\PostgreSQL\15\data\` | `pg_hba.conf` |

If you changed the data directory during install, locate it with:

```powershell
Get-ChildItem -Path 'C:\', 'D:\', 'E:\' -Filter 'postgresql.conf' -Recurse -ErrorAction SilentlyContinue
```

### 6.2 Backup original config files

```powershell
$pgData = 'C:\Program Files\PostgreSQL\15\data'
Copy-Item "$pgData\postgresql.conf" "$pgData\postgresql.conf.original"
Copy-Item "$pgData\pg_hba.conf" "$pgData\pg_hba.conf.original"
```

### 6.3 Configure `postgresql.conf`

Edit `postgresql.conf`. Apply these changes:

```ini
# Connection settings
listen_addresses = '10.109.10.11, localhost'
port = 5432
max_connections = 100

# Memory settings (adjust based on available RAM; server has ~7.6 GB total)
shared_buffers = 2GB
effective_cache_size = 5GB
work_mem = 16MB
maintenance_work_mem = 512MB

# Write-ahead logging
wal_level = replica
max_wal_size = 2GB
min_wal_size = 512MB

# Logging
logging_collector = on
log_directory = 'log'
log_filename = 'postgresql-%Y-%m-%d_%H%M%S.log'
log_rotation_age = 1d
log_rotation_size = 100MB
log_min_messages = warning
log_min_error_statement = error
log_connections = on
log_disconnections = on
log_line_prefix = '%t [%p]: [%l-1] user=%u,db=%d,app=%a,client=%h '

# Locale / time
lc_messages = 'English_United States.1252'
lc_monetary = 'English_United States.1252'
lc_numeric = 'English_United States.1252'
lc_time = 'English_United States.1252'
timezone = 'Africa/Johannesburg'
```

**Important notes:**

- `wal_level = replica` enables both streaming replication and logical replication publication support if needed later.
- `listen_addresses` is restricted to the server IP and localhost only.
- Timezone is set to `Africa/Johannesburg` to match the Filler 820 / Filler Rebuilt services on `10.109.10.8`.

### 6.4 Configure `pg_hba.conf`

Restrict access to the plant subnet only. Example for `10.109.10.0/24`:

```text
# TYPE  DATABASE        USER            ADDRESS                 METHOD

# Local connections (local admin access)
local   all             postgres                                scram-sha-256
host    all             postgres        127.0.0.1/32            scram-sha-256
host    all             postgres        ::1/128                 scram-sha-256

# Plant network access — reporting user(s) only
host    all             reporting       10.109.10.0/24          scram-sha-256

# Replication account (Phase 3 if logical replication is used)
host    replication     replicator      10.109.10.8/32          scram-sha-256

# Deny everything else implicitly
```

**Rules applied:**

- `postgres` superuser can connect only locally.
- `reporting` user can connect from any plant IP.
- `replicator` account is reserved for future logical replication from `10.109.10.8`.

### 6.5 Apply configuration changes

Restart PostgreSQL:

```powershell
Restart-Service postgresql-x64-15
```

Verify it is listening on the correct IP/port:

```powershell
Get-NetTCPConnection -State Listen | Where-Object LocalPort -eq 5432 |
    Select-Object LocalAddress, LocalPort, OwningProcess,
        @{N='ProcessName';E={(Get-Process -Id $_.OwningProcess -ErrorAction SilentlyContinue).Name}}
```

Expected: `LocalAddress = 10.109.10.11` or `0.0.0.0`.

---

## 7. Create reporting database and users

Connect locally with `psql`:

```powershell
& 'C:\Program Files\PostgreSQL\15\bin\psql.exe' -U postgres -h localhost -p 5432
```

Run the following SQL:

```sql
-- Create the historical reporting database
CREATE DATABASE historical OWNER postgres ENCODING 'UTF8' LC_COLLATE 'English_United States.1252' LC_CTYPE 'English_United States.1252' TEMPLATE template0;

-- Create a read-only reporting user
CREATE USER reporting WITH PASSWORD '<STRONG_REPORTING_PASSWORD>' LOGIN;

-- Grant connect to the database
GRANT CONNECT ON DATABASE historical TO reporting;

-- Grant usage on future schemas
\c historical
CREATE SCHEMA IF NOT EXISTS reporting AUTHORIZATION postgres;
GRANT USAGE ON SCHEMA reporting TO reporting;
ALTER DEFAULT PRIVILEGES IN SCHEMA reporting GRANT SELECT ON TABLES TO reporting;
ALTER DEFAULT PRIVILEGES IN SCHEMA reporting GRANT SELECT ON SEQUENCES TO reporting;

-- Create a replication user (Phase 3 logical replication, disabled until then)
CREATE USER replicator WITH PASSWORD '<STRONG_REPLICATOR_PASSWORD>' LOGIN REPLICATION;

-- Do not grant replicator any database privileges yet
```

Exit `psql`:

```text
\q
```

---

## 8. Windows Firewall configuration

Open an **elevated** PowerShell session on `10.109.10.11`.

### 8.1 Allow PostgreSQL inbound from plant subnet only

```powershell
$ruleName = 'PostgreSQL 15 - Plant Subnet Only'
$existing = Get-NetFirewallRule -DisplayName $ruleName -ErrorAction SilentlyContinue
if ($existing) {
    Remove-NetFirewallRule -DisplayName $ruleName
}

New-NetFirewallRule `
    -DisplayName $ruleName `
    -Direction Inbound `
    -Protocol TCP `
    -LocalPort 5432 `
    -RemoteAddress '10.109.10.0/24' `
    -Action Allow `
    -Profile Any `
    -Group 'PostgreSQL'
```

### 8.2 Verify firewall rule

```powershell
Get-NetFirewallRule -DisplayName 'PostgreSQL 15 - Plant Subnet Only' | Get-NetFirewallAddressFilter
Get-NetFirewallRule -DisplayName 'PostgreSQL 15 - Plant Subnet Only' | Get-NetFirewallPortFilter
```

### 8.3 Block inbound PostgreSQL from other networks

By default, Windows Firewall blocks inbound traffic unless a rule allows it. The rule above is scoped to `10.109.10.0/24`, so other networks are implicitly denied.

---

## 9. Verification checklist

### 9.1 Local connection

On `10.109.10.11`:

```powershell
& 'C:\Program Files\PostgreSQL\15\bin\psql.exe' -U reporting -h localhost -d historical -c 'SELECT version();'
```

Expected: PostgreSQL 15.x version string.

### 9.2 Remote connection from dev machine

From this dev machine (`10.109.10.197` or similar), test with `psql` if available, or PowerShell:

```powershell
Test-NetConnection -ComputerName 10.109.10.11 -Port 5432 -WarningAction SilentlyContinue
```

Expected: `TcpTestSucceeded = True`.

### 9.3 Remote connection from production server

On `10.109.10.8`, run:

```powershell
Test-NetConnection -ComputerName 10.109.10.11 -Port 5432 -WarningAction SilentlyContinue
```

If `psql` is installed on `10.109.10.8`:

```powershell
psql -h 10.109.10.11 -U reporting -d historical -c 'SELECT version();'
```

Expected: version string returned.

### 9.4 Confirm superuser cannot connect remotely

From any plant machine other than `10.109.10.11`:

```powershell
psql -h 10.109.10.11 -U postgres -d historical -c 'SELECT 1;'
```

Expected: authentication failure (`pg_hba.conf rejects connection`).

---

## 10. Security hardening summary

| Control | Applied |
|---|---|
| Listen only on server IP + localhost | `postgresql.conf` |
| Restrict remote access to plant subnet | `pg_hba.conf` + firewall |
| `postgres` superuser local-only | `pg_hba.conf` |
| Dedicated read-only `reporting` user | Database role |
| Dedicated `replicator` user (future use) | Database role with `REPLICATION` |
| Strong passwords stored in password vault | Installer + `CREATE USER` |
| Logging enabled for connections/disconnections | `postgresql.conf` |
| Firewall rule scoped to subnet | Windows Firewall |

---

## 11. Rollback plan

If something goes wrong, restore the original configuration or remove PostgreSQL entirely.

### 11.1 Roll back configuration changes only

```powershell
$pgData = 'C:\Program Files\PostgreSQL\15\data'
Stop-Service postgresql-x64-15
Copy-Item "$pgData\postgresql.conf.original" "$pgData\postgresql.conf" -Force
Copy-Item "$pgData\pg_hba.conf.original" "$pgData\pg_hba.conf" -Force
Start-Service postgresql-x64-15
```

### 11.2 Full uninstall

1. Stop the service:
   ```powershell
   Stop-Service postgresql-x64-15
   ```
2. Uninstall via Control Panel → Programs and Features → PostgreSQL 15.
3. Delete data directory if no longer needed (default: `C:\Program Files\PostgreSQL\15\data`).
4. Remove firewall rule:
   ```powershell
   Remove-NetFirewallRule -DisplayName 'PostgreSQL 15 - Plant Subnet Only'
   ```

---

## 12. Phase 2 preview

After Phase 1 is complete and verified, the next phase is **data sync**:

1. Create target schemas/tables on `10.109.10.11`:
   - `reporting.filler820_shift_summaries`
   - `reporting.filler820_downtime_events`
   - `reporting.hmps_daily_reports`
   - `reporting.hmps_downtime_events`
   - `reporting.pch01_downtime_events`
   - `reporting.pch01_daily_downtime_reports`
   - `reporting.retort_batches`
   - `reporting.retort_batch_readings`
2. Build a scheduled ETL job or logical replication to move data from `10.109.10.8`.
3. Validate row counts and timestamps.

See `docs/HISTORICAL_REPORTING_SERVER_PHASE2.md` (to be created).

---

## 13. Change log

| Date | Change |
|---|---|
| 2026-07-28 | Document created on branch `feature/historical-reporting-server` |
