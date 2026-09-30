# Deploy VP1/VP2 Operator Reason Entry to `10.109.10.11` — Work Instruction

> **Purpose:** Step-by-step deployment guide for installing PostgreSQL, the PCH01 downtime tracker, and the operator dashboard on `10.109.10.11`.  
> **Audience:** Developer / system administrator performing the deployment.  
> **Scope:** Go-only services. No Python services on `10.109.10.8` are modified.  
> **Created:** 2026-07-28  
> **Last verified:** 2026-09-28 14:00 SAST — PostgreSQL 15 confirmed installed on .11; pch01_production DB created; pch01_dt password = pch01_2026; postgres superuser = wwAdmin  
> **Branch:** `feature/migrate-to-10.109.10.11`

---

## Prerequisites

- RDP access from dev machine to `10.109.10.11`.
- Administrator account on `10.109.10.11`.
- NSSM (Non-Sucking Service Manager) installed and on `PATH` on `10.109.10.11`.
- Network path from `10.109.10.11` to `10.109.10.8:4222` (NATS) is open.
- Deployment packages built on dev machine:
  - `deploy/historical_reporting_server/`
  - `deploy/pch01_downtime_tracker/`
  - `deploy/operator_dashboard/`

---

## Part 1 — Copy deployment files to `10.109.10.11`

### Option A — Using PowerShell from the dev machine

Run from the dev machine (`d:\PCH01_Production`). Adjust the drive letter on `.11` if you are using `C:\Installers` instead of `D:\Installers`.

```powershell
# PostgreSQL installer
$pgDest = "\\10.109.10.11\c$\Installers\pgsql15"
New-Item -ItemType Directory -Force -Path $pgDest
Copy-Item "d:\PCH01_Production\deploy\historical_reporting_server\*" $pgDest -Recurse -Force

# PCH01 downtime tracker
$dtDest = "\\10.109.10.11\c$\Installers\pch01_downtime"
New-Item -ItemType Directory -Force -Path $dtDest
Copy-Item "d:\PCH01_Production\deploy\pch01_downtime_tracker\*" $dtDest -Recurse -Force

# Operator dashboard
$dashDest = "\\10.109.10.11\c$\Installers\operator_dashboard"
New-Item -ItemType Directory -Force -Path $dashDest
Copy-Item "d:\PCH01_Production\deploy\operator_dashboard\*" $dashDest -Recurse -Force
```

### Option B — Copy manually via RDP / File Explorer

If PowerShell copying fails, use RDP Clipboard or File Explorer:

1. On the dev machine, locate:
   - `d:\PCH01_Production\deploy\historical_reporting_server`
   - `d:\PCH01_Production\deploy\pch01_downtime_tracker`
   - `d:\PCH01_Production\deploy\operator_dashboard`

2. RDP to `10.109.10.11`.

3. In the RDP session, create these folders (use the drive letter available on `.11`, e.g. `C:\` or `D:\`):
   ```text
   C:\Installers\pgsql15
   C:\Installers\pch01_downtime
   C:\Installers\operator_dashboard
   ```

4. Copy each deployment folder's **contents** into the matching folder:
   - Copy `deploy\historical_reporting_server\*` → `C:\Installers\pgsql15\`
   - Copy `deploy\pch01_downtime_tracker\*` → `C:\Installers\pch01_downtime\`
   - Copy `deploy\operator_dashboard\*` → `C:\Installers\operator_dashboard\`

> **Tip:** If RDP clipboard is slow, zip each `deploy\...` folder on the dev machine, copy the zip file(s) via RDP clipboard or a shared network folder, then extract inside the RDP session.

---

## Part 2 — Install PostgreSQL 15 on `10.109.10.11`

### 2.1 Open RDP and PowerShell as Administrator

1. RDP to `10.109.10.11`.
2. Open **PowerShell as Administrator**.

### 2.2 (Optional) Offline installer download

If `10.109.10.11` has no internet access, download the PostgreSQL 15 installer on the dev machine first and copy it into the `pgsql15` folder before running the install script.

On the dev machine:

```powershell
Invoke-WebRequest `
    -Uri 'https://get.enterprisedb.com/postgresql/postgresql-15.12-1-windows-x64.exe' `
    -OutFile 'd:\PCH01_Production\deploy\historical_reporting_server\postgresql-15.12-1-windows-x64.exe' `
    -UseBasicParsing
```

Then copy it to `.11` so it ends up as:

```text
C:\Installers\pgsql15\postgresql-15.12-1-windows-x64.exe
```

The installer script will detect the file and skip the download.

### 2.3 Run the installer

```powershell
cd C:\Installers\pgsql15
.\install_postgresql.ps1
```

> **Note:** If PostgreSQL fails to start after install with an error about `effective_io_concurrency`, the template has already been fixed in the repository. For the current install, run the fix manually:
> ```powershell
> $pgData = 'C:\Program Files\PostgreSQL\15\data'
> (Get-Content "$pgData\postgresql.conf") `
>     -replace '^effective_io_concurrency = 200', 'effective_io_concurrency = 0' `
>     -replace '^random_page_cost = 1.1', 'random_page_cost = 4.0' `
>     | Set-Content "$pgData\postgresql.conf"
> Start-Service postgresql-x64-15
> ```

You will be prompted for three passwords:

- `postgres` superuser password
- `reporting` user password
- `replicator` user password
- `pch01_2026` pch01_dt password # for all tables created

Store all passwords in the company password vault.

### 2.4 Verify local connection

```powershell
& 'C:\Program Files\PostgreSQL\15\bin\psql.exe' -U reporting -h localhost -d historical -c 'SELECT version();'
```

Expected output: `PostgreSQL 15.x ...`

### 2.5 Verify remote connectivity from dev machine

From the dev machine:

```powershell
Test-NetConnection -ComputerName 10.109.10.11 -Port 5432
```

Expected: `TcpTestSucceeded = True`

---

## Part 3 — Create the `pch01_downtime` database

### 3.1 Set the application password

On `10.109.10.11`, edit:

```
C:\Installers\pch01_downtime\create_pch01_downtime_db.sql
```

Replace `<SET_STRONG_PASSWORD>` with a strong password for the `pch01_dt` user.

### 3.2 Run the SQL script

```powershell
$env:PGPASSWORD = '<postgres_superuser_password>'
& 'C:\Program Files\PostgreSQL\15\bin\psql.exe' -U postgres -h localhost -f 'C:\Installers\pch01_downtime\create_pch01_downtime_db.sql'
Remove-Item Env:\PGPASSWORD
```

### 3.3 Verify the database

```powershell
& 'C:\Program Files\PostgreSQL\15\bin\psql.exe' -U pch01_dt -h localhost -d pch01_downtime -c 'SELECT current_database(), current_user;'
```

Expected: `pch01_downtime` and `pch01_dt`.

---

## Part 4 — Deploy PCH01 Downtime Tracker

### 4.1 Copy package to service directory

```powershell
New-Item -ItemType Directory -Force -Path 'C:\Services\pch01_downtime'
Copy-Item 'C:\Installers\pch01_downtime\package\*' 'C:\Services\pch01_downtime\' -Recurse -Force
```

### 4.2 Set the PostgreSQL password

Edit:

```
C:\Services\pch01_downtime\config\pch01_config.json
```

Replace `<SET_PASSWORD>` in the `database_dsn` field with the `pch01_dt` password.

### 4.3 Verify NATS reachability

```powershell
Test-NetConnection -ComputerName 10.109.10.8 -Port 4222
```

Expected: `TcpTestSucceeded = True`

### 4.4 Install NSSM service

```powershell
cd C:\Services\pch01_downtime
C:\Installers\pch01_downtime\install_service.ps1
```

### 4.5 Verify service

```powershell
Get-Service PCH01_DowntimeTracker_v2
```

Expected: `Status = Running`

### 4.6 Test API health

```powershell
Invoke-RestMethod http://localhost:8083/api/health
```

Expected: JSON with `status` = `healthy` or similar.

---

## Part 5 — Deploy Operator Dashboard

### 5.1 Copy package to service directory

```powershell
New-Item -ItemType Directory -Force -Path 'C:\Services\operator_dashboard'
Copy-Item 'C:\Installers\operator_dashboard\package\*' 'C:\Services\operator_dashboard\' -Recurse -Force
```

### 5.2 Install NSSM service

```powershell
cd C:\Services\operator_dashboard
C:\Installers\operator_dashboard\install_service.ps1
```

### 5.3 Verify service

```powershell
Get-Service PCH01_OperatorDashboard
```

Expected: `Status = Running`

### 5.4 Test dashboard URL

From any machine on the plant network:

```powershell
Invoke-RestMethod http://10.109.10.11:8089
```

Or open in browser: `http://10.109.10.11:8089/#downtime`

---

## Part 6 — End-to-end functional test

### 6.1 Confirm data flow

1. Check that `PCH01_DowntimeTracker_v2` logs show NATS connection:
   ```powershell
   Get-Content 'C:\Services\pch01_downtime\logs\service_stdout.log' -Tail 30
   ```

2. Open `http://10.109.10.11:8089/#downtime` in a browser.

3. Verify downtime reasons load (dropdowns populate).

4. Trigger or wait for a live VP1/VP2 stoppage.

5. Click **Enter Reason**, select category and reason, enter operator name, submit.

6. Verify the event is acknowledged in the history table.

### 6.2 Verify PostgreSQL persistence

```powershell
& 'C:\Program Files\PostgreSQL\15\bin\psql.exe' -U pch01_dt -h localhost -d pch01_downtime -c 'SELECT id, equipment_name, stoppage_start_time, reason_category, reason_detail, operator_name, acknowledged FROM downtime_events ORDER BY id DESC LIMIT 5;'
```

Expected: recent VP1/VP2 events, including the acknowledged row.

---

## Part 7 — Post-deployment checklist

| Check | Expected result |
|---|---|
| PostgreSQL service running | `Get-Service postgresql-x64-15` → `Running` |
| PCH01 downtime tracker running | `Get-Service PCH01_DowntimeTracker_v2` → `Running` |
| Operator dashboard running | `Get-Service PCH01_OperatorDashboard` → `Running` |
| PostgreSQL port reachable from dev | `Test-NetConnection 10.109.10.11 -Port 5432` → `True` |
| Downtime API health OK | `http://10.109.10.11:8083/api/health` returns healthy |
| Dashboard loads | `http://10.109.10.11:8089/#downtime` opens |
| Reason entry persists | Acknowledged event visible in PostgreSQL |
| No `.8` services modified | Python and Go services on `.8` still running as before |

---

## Part 8 — Rollback

### Rollback PCH01 downtime tracker

```powershell
nssm stop PCH01_DowntimeTracker_v2
nssm remove PCH01_DowntimeTracker_v2 confirm
```

### Rollback operator dashboard

```powershell
nssm stop PCH01_OperatorDashboard
nssm remove PCH01_OperatorDashboard confirm
```

### Rollback PostgreSQL (only if absolutely necessary)

1. Stop service: `Stop-Service postgresql-x64-15`
2. Uninstall via **Control Panel → Programs and Features**.
3. Delete data directory: `C:\Program Files\PostgreSQL\15\data`
4. Remove firewall rule:
   ```powershell
   Remove-NetFirewallRule -DisplayName 'PostgreSQL 15 - Plant Subnet Only'
   ```

---

## Part 9 — Troubleshooting

| Symptom | Cause | Fix |
|---|---|---|
| `Test-NetConnection 10.109.10.11 5432` fails | Firewall blocks PostgreSQL | Check Windows Firewall rule on `.11` |
| Downtime tracker cannot connect to NATS | `.11` cannot reach `.8:4222` | Open firewall path; confirm NATS running on `.8` |
| Dashboard shows blank page | Static files missing | Verify `C:\Services\operator_dashboard\static\index.html` exists |
| API health returns error | Database connection failed | Check `database_dsn` password and `pch01_dt` user |
| Duplicate stoppage events | Old `.8` tracker also running | Stop `PCH01_DowntimeTracker_v2` on `.8` only after validation |

---

## Part 10 — Related documents

- [HISTORICAL_REPORTING_SERVER_PHASE1.md](HISTORICAL_REPORTING_SERVER_PHASE1.md) — PostgreSQL installation details
- [GO_ONLY_MIGRATION_PLAN.md](GO_ONLY_MIGRATION_PLAN.md) — Migration strategy and scope
- [MIGRATE_TO_10.109.10.11_UPGRADE_PROPOSAL.md](MIGRATE_TO_10.109.10.11_UPGRADE_PROPOSAL.md) — Full migration proposal

---

## Change log

| Date | Change |
|---|---|
| 2026-07-28 | Document created |
