# PCH01 Production Monitoring System — Project Recovery Document

> **Created:** 2026-06-22
> **Last verified:** 2026-09-15 (header only; recovery facts reflect earlier dates inline)
> **Status:** 🔴 In Progress — Source code lost, recovery underway
> **Server:** Windows Server 2016 @ 10.109.10.8
> **Dev Machine:** 10.109.10.197

> **Freshness rule:** Inline facts are dated where they appear. Re-confirm any "current state" claim against live servers before acting if reading well after **Last verified**.

---

## 🚨 CRITICAL — DO NOT DISTURB THE RUNNING SERVER

> **The production system on 10.109.10.8 is LIVE and actively serving a running factory floor.**
>
> All source code reconstruction and development work happens **on this dev machine only**.  
> Do **NOT**:
> - Stop, restart, or reconfigure any Windows service on the server
> - Modify any database schemas or data on the server PostgreSQL instance
> - Overwrite any `.exe` files in `C:\Services\` or `C:\PCH01_Production\` on the server
> - Change `pg_hba.conf` or any other server configuration without a specific maintenance window
> - Push untested code directly to the server
>
> **Deployment rule:** New executables are only moved to the server after full local testing,  
> with an agreed maintenance window and a rollback plan in place.
>
> Currently running and must not be interrupted:
> | Service | Function |
> |---|---|
> | `HMPS_Publisher` | Live OPC UA → NATS data feed for HMPS line |
> | `HMPS_DowntimeTracker` | Live HMPS stoppage monitoring (6,555 events recorded) |
> | `PCH01_PLCMonitor_v2` | Live Allen-Bradley PLC data feed |
> | `PCH01_DowntimeTracker_v2` | PCH01 VP1/VP2 stoppage monitoring |
> | `PCH01_ProductionMonitor_v2` | PCH01 shift summary service |
> | `postgresql-x64-15` | All production databases |
> | `NATS Server` | Message broker for all services |
> | Retort batch monitor | 28.8M+ readings — separate project, also live |

---

## Background

The source code for this project lived at `D:\Software Projects\opc_server\` on a development machine whose hard drive crashed. The only artefacts recovered locally are the contents of this workspace (`D:\PCH01_Production\`), which was the **February 4, 2026 production deployment package** — compiled executables, configuration files, data files, scripts, and documentation.

However, an examination of the live server on **2026-06-22** shows the system has continued to evolve well beyond that snapshot. New services were added, databases were migrated from SQLite to PostgreSQL, and entirely new components were deployed — all without any corresponding update to the local codebase copy.

The goal of this document is to map the gap between what we have locally and what is currently running on the server, then systematically recover or rebuild the missing pieces.

---

## ⚠️ Project Scope Clarification (2026-06-22)

### THIS Project — PCH01 / HMPS Production Monitor
The project being recovered here covers:
- **VP1 & VP2** — Volpak pouch fillers on the PCH01 production line (Allen-Bradley PLC at 10.109.99.120)
- **HMPS** — A separate production line whose data is collected via **OPC UA/DA client** (Go package) connecting to **TopServer 6** running on the server (10.109.10.8). TopServer 6 aggregates HMPS PLC data and exposes it as an OPC server.

The compiled executables in this workspace (`*_production.exe` files) are the deployable artefacts for this project.

### SEPARATE Project — Retort Monitoring System
⚠️ **Note for later recovery:** The `plc_data` database (28.8M+ readings, actively writing today) and `hmi_db` belong to a **completely separate Retort 1–5 batch monitoring project**. This system monitors autoclave/retort processes, is built in Go, and writes temperature/pressure readings continuously. This project also lost its source code and needs to be recovered separately — but it is **not in scope here**.

---

---

## What We Have Locally (Salvaged)

### Compiled Executables (4 of 6 services)
| Executable | Size | Built |
|---|---|---|
| `plc_monitor/plc_monitor_production.exe` | 6.43 MB | 2026-02-04 |
| `production_monitor/production_monitor_production.exe` | 11.42 MB | 2026-02-04 |
| `reporting_api/reporting_api_production.exe` | 12.04 MB | 2026-02-04 |
| `downtime_tracker/downtime_tracker_production.exe` | 10.10 MB | 2026-02-04 |

**Not recovered:** `alarm_manager_production.exe`, `dashboard_production.exe`

### Data & Configuration Files
| File | Purpose |
|---|---|
| `plc_monitor/plc_data/PCH01.csv` | All 68 PLC tag definitions (topic, IP, tag name, rate, description, type) |
| `downtime_tracker/data/downtime_reasons.csv` | 25 downtime reason codes across 5 categories |
| `downtime_tracker/pch01_config.json` | Downtime tracker service config |
| `downtime_tracker/data/downtime_tracker.db` | SQLite — historical downtime events |
| `downtime_tracker/data/downtime_tracker_sqlite_archive_20260414.db` | SQLite archive from 2026-04-14 |
| `production_monitor/production_v2.db` | SQLite — production shift summaries |
| `production_monitor/production_calendar.db` | SQLite — calendar-based production data |
| `production_monitor/templates/daily_production_template.xlsx` | Excel report template |
| `production_monitor/templates/weekly_production_template.xlsx` | Excel report template |

### HMPS Service Folder — `Services/hmps/` ✅ RECOVERED (2026-06-22)
| File | Purpose |
|---|---|
| `Services/hmps/hmps_publisher.exe` | OPC UA → NATS publisher (compiled Go) |
| `Services/hmps/downtime_tracker_hmps.exe` | NATS consumer → PostgreSQL downtime tracker (compiled Go) |
| `Services/hmps/hmps_config.json` | Full config: NATS, PostgreSQL DSN, API port 8085, thresholds |
| `Services/hmps/config/tags.csv` | All 40+ OPC UA tag definitions with node IDs |
| `Services/hmps/HMPS_category_mapping.csv` | FAULTS.F[n] to fault category/priority mapping |
| `Services/hmps/data/hmps_downtime.db` | SQLite fallback database |
| `Services/hmps/logs/hmps_downtime.log` | Service logs |
| `Services/hmps/install_services.bat` | NSSM installer script |
| `Services/hmps/README.md` | Deployment and update instructions |
| Script | Purpose |
|---|---|
| `scripts/install_services_nssm_CLEAN.ps1` | Primary NSSM service installer |
| `scripts/install_services_nssm.ps1` | NSSM service installer (alternate) |
| `scripts/start_all_services.bat` / `stop_all_services.bat` | Manual start/stop |
| `scripts/start_services.ps1` / `stop_services.ps1` | PowerShell start/stop |
| `scripts/hmps postgress.txt` | PostgreSQL setup commands for HMPS line |

### Documentation (in `docs/`)
- `README.md` — PLC Monitor architecture, alarm manager design
- `PRODUCTION_BUILD_SUMMARY.md` — Feb 4 build details, build commands
- `DEPLOYMENT_STRATEGY.md` — Full deployment guide
- `DEPLOYMENT_INSTRUCTIONS.md` — Step-by-step transfer and install
- `OPERATIONS_GUIDE.md` — Cheat sheet V3, startup sequence, API endpoints
- `PRE_DEPLOYMENT_CHECKLIST.md` — Pre-deployment verification
- `CODE_CLEANUP_LIST.md` — What was cleaned up for production build

### Screenshots (Visual Evidence of Deployed State)
| Screenshot | Shows |
|---|---|
| `PCH01 Services.png` | Windows Services panel — all running services |
| `PCH01 ex services.png` | Additional services view |
| `PCH01_error.png` | PLCMonitor_v2 start error |
| `PCH01 Production Monitor V2.png` | Production Monitor web UI |
| `HMPS Downtime Tracker.png` | HMPS downtime tracker UI |
| `HMPS Downtime Tracker Updated.png` | Updated HMPS UI |
| `HMPS Downtime Tracker 2.png` | HMPS downtime detail view |
| `hmps-daily-downtime-reports.png` | Daily downtime report UI |

---

## What Is Currently Running on the Server (Discovered 2026-06-22)

### PostgreSQL 15 Databases — Full Schema Audit (2026-06-22)

| Database | Owner | Tables | Rows | Status | Purpose |
|---|---|---|---|---|---|
| `plc_data` | postgres | batches, batch_readings, plc_events | 2,235 / **28,813,162** / 0 | 🟢 **ACTIVELY WRITING RIGHT NOW** | Retort 1-5 batch monitoring — 28M+ readings from 2025-06-04 to today |
| `pch01_production` | pch01_prod | *(none)* | — | 🔴 Empty | Created but never populated — schema not yet built |
| `pch01_downtime` | pch01_dt | downtime_events, downtime_reasons, daily_downtime_reports, hmps_daily_reports | 7 / 22 / 0 / 0 | 🟡 Stale (last write: 2026-04-14) | PCH01 VP1/VP2 stoppage tracking |
| `pch01_alarms` | pch01_alarm | *(none)* | — | 🔴 Empty | Created but never populated |
| `hmi_db` | postgres | batch_data, historical_data, retort_batches, retort_data_points, service_status | 73,876 / 122,598 / 33 / 0 / 1 | 🟡 Stale (last write: 2025-03-25) | Older retort + KS_Line HMI data logger — superseded by plc_data |
| `hmps_production` | hmps | downtime_events, downtime_reasons, hmps_daily_reports | (live) | 🟢 Active | HMPS line downtime tracking |
| `postgres` | postgres | — | — | system | Default |

### Database Schemas — Detail

#### `plc_data` — Retort Batch Monitor (ACTIVE)
```
batches          : id, plc_name(Retort1-5), start_time, end_time, max/min/avg temp+pressure, completed
batch_readings   : id, batch_id, reading_time, temperature, pressure, raw_data
plc_events       : id, plc_name, event_time, triggered, temperature, pressure, event_data
```
- Retort3 batch #2268 started **today at 09:39** and is still running
- 2,235 total batches recorded since June 2025
- 28.8 million readings — ~35,000 readings/batch average

#### `pch01_downtime` — PCH01 VP1/VP2 Stoppage Tracker
```
downtime_events         : id, equipment_name(VP1/VP2), stoppage_start/end_time, duration_seconds,
                          shift_day, shift_type, shift_date, reason_category, reason_detail,
                          reason_comment, operator_name, reason_entry_time, acknowledgment_source,
                          status, acknowledged, created_at, updated_at, machine_id
daily_downtime_reports  : id, report_date, shift_day, vp1/vp2_total_downtime_seconds,
                          vp1/vp2_stoppage_count, vp1/vp2_avg_duration_seconds,
                          acknowledged_count, unacknowledged_count, acknowledgment_rate,
                          top_reasons_json, generated_at
downtime_reasons        : id, category, reason, description, reason_code, enabled, created_at
hmps_daily_reports      : id, production_date, shift_day_index, recipe_name,
                          ds/ns_cases, ds/ns_pouch_infeed, ds/ns_running/idle/down_seconds,
                          ds/ns_rate_per_hour, recorded_at, snapshot_trigger
```
- 7 downtime events recorded, all from 2026-04-14, all "Short Stoppage / Auto-closed (< 10 min)"
- All VP1/VP2, Day Shift, durations 46–413 seconds
- No daily reports generated yet (0 rows)
- `hmps_daily_reports` table exists here too (shared schema with hmps_production)

#### `hmi_db` — Older Retort/KS_Line Data Logger (STALE)
```
historical_data    : id, timestamp, tag_name, value  — 122,598 rows (2025-03-17 to 2025-03-25 only)
batch_data         : id, batch_id, timestamp, tag_name, value — 73,876 rows
retort_batches     : id, retort_id, batch_start/end, released, released_by/time, product_code, batch_number
retort_data_points : id, batch_id, timestamp, temperature, pressure, setpoint — 0 rows
service_status     : service_name(datalogger), last_update, status, message, connection_info(jsonb), metrics(jsonb)
```
- "datalogger" service last reported running 2025-03-25 — has been **dead for 15 months**
- Tags include: KS_Line conveyor/pump sensors, Retort1-5 temp/pressure
- Superseded by `plc_data` which took over retort monitoring in June 2025

### Windows Services (from screenshots)
Services confirmed running on the server beyond the Feb 2026 package:
- `PCH01_PLCMonitor_v2` — updated version (had start error at some point)
- `PCH01_ProductionMonitor_v2` — updated version
- `PCH01_ReportingAPI` and `PCH01_ReportingAPI_v2` — two versions exist
- `PCH01_DowntimeTracker` and `PCH01_DowntimeTracker_v2` — two versions exist
- `HMPS_DowntimeTracker` — HMPS line, uses PostgreSQL
- `PLC DataLogger`, `PLC Monitoring System`, `PLC NATS Service` — additional services not in local docs
- `postgresql-x64-15` — PostgreSQL service

---

## Known Issues (from logs and screenshots)

1. **Downtime reasons CSV not loading** — `service_stderr.log` shows all 25 rows skipped with "Warning: Skipping invalid CSV row N". The executable expects a different format than the current CSV.
2. **PCH01_PLCMonitor_v2 start error** — `PCH01_error.png` shows "Windows could not start the PCH01 PLC Monitor v2 service." Likely a missing dependency or incorrect working directory in the NSSM config.
3. **Two versions of services** — v1 and v2 of both Reporting API and Downtime Tracker exist on the server, suggesting in-place upgrades happened without removing old services.
4. **Config mismatch** — `pch01_config.json` contains a PostgreSQL DSN (`pch01_dt / wwAdmin / pch01_downtime`) but the Feb 2026 executables use SQLite. The config evolved after the crash.

---

## The Gap — What Changed Between Feb 2026 and Now

| Area | Feb 2026 State | Current State (Jun 2026) | Gap |
|---|---|---|---|
| Database backend | SQLite only | PostgreSQL for all services | All services rewritten to use PostgreSQL |
| **Retort Monitor** | Not documented at all | `plc_data` — 28.8M readings, **LIVE TODAY** | Entirely new service built after Feb 2026 |
| **PLC Monitor** | PCH01 Volpak only, NATS publish | Now also monitors Retort1-5, writes to `plc_data` | Major rewrite — batch-based data model |
| Alarm Manager | Not deployed | `pch01_alarms` DB exists (empty) | DB created but tables never built |
| Dashboard | Not deployed | `hmi_db` datalogger (stale since March 2025) | Superseded; new retort monitoring took over |
| Downtime Tracker | SQLite `downtime_tracker.db` | `pch01_downtime` PostgreSQL, 7 events (April 2026) | Migrated to PostgreSQL, mostly inactive |
| Production Monitor | SQLite `production_v2.db` | `pch01_production` PostgreSQL (empty!) | DB created but no schema/data |
| HMPS line | Basic PostgreSQL tracker | `hmps_production` — active, OPC client via TopServer 6 | OPC client source code lost |
| **KS_Line / Retort HMI** | Not documented | `hmi_db` — dead since March 2025 | Older system, superseded |

### Key Revelations
- The server's most active database (`plc_data`, 28.8M rows) belongs to the **separate Retort project** — not this one.
- The PCH01 Volpak monitoring (VP1/VP2) has only 7 downtime events, all from April 2026. The service may have stopped or the line may have been down.
- **HMPS data collection** uses a **Go OPC client package** connecting to **TopServer 6** on the server — this is a different data path from the Allen-Bradley gologix library used for VP1/VP2. The OPC client source code is also lost.
- `pch01_production` and `pch01_alarms` are empty shells — these services were planned for PostgreSQL migration but never completed it.

### ⚠️ Open Question — NATS Message Format (2026-06-22)

On 2026-06-22 we used a read-only `nats_listener` tool to capture live NATS traffic from the server.

**`plc.HMPS` was silent** — the HMPS PLC was powered off (machine not running on Monday morning SA time). TopServer 6 was running but returning `StatusBad` for all tags and hitting `context deadline exceeded` on batch reads. No NATS messages were published.

**`plc.PCH01` was live** and revealed the format used by the PCH01 publisher:
```json
{ "plc": "PCH01", "timestamp": "2026-06-22T...", "tags": { "VP1_Running": true, "Shift_Day": 1 } }
```
Tag values are **flat primitives** and the envelope uses `"plc"` as the machine identifier key.

**Our rebuilt `hmps_publisher`** currently produces:
```json
{ "topic": "plc.HMPS", "timestamp": "...", "tags": { "CYCLE_STOPPED": { "value": false, "quality": "Good", "timestamp": "..." } } }
```
Tag values are **nested objects** with `value/quality/timestamp` fields, envelope uses `"topic"`.

**Action required:** Next time the HMPS machine is running, capture a live `plc.HMPS` message to confirm which format `downtime_tracker_hmps.exe` on the server actually expects. Run from dev machine:
```
D:\PCH01_Production\source\nats_listener\nats_listener.exe -topic plc.HMPS -count 2
```
**Do not change either service's message format** until this is confirmed.

---

## Next Steps

### Phase 1 — Map the Live Server ✅ COMPLETE
- [x] Query `plc_data` DB — Retort 1-5 batch monitor, 28.8M readings, ACTIVE TODAY
- [x] Query `pch01_production` DB — empty (no schema built yet)
- [x] Query `pch01_downtime` DB — 7 downtime events (April 2026), PostgreSQL migration done
- [x] Query `pch01_alarms` DB — empty (no schema built yet)
- [x] Query `hmi_db` — older retort/KS_Line logger, dead since March 2025
- [x] Query `hmps_production` DB — same schema as pch01_downtime, active
- [ ] List running Windows Services — get exact NSSM config for each service
- [ ] Check API health endpoints — http://10.109.10.8:8082, :8083, :8084

### Phase 2 — Reconstruct Source Code (Priority Order)
- [x] Rebuild `hmps_publisher` — OPC UA → NATS bridge, compiles to 10.83 MB exe (`source/hmps_publisher/`)
- [x] Build `nats_listener` — read-only NATS diagnostic tool (`source/nats_listener/`)
- [ ] **BLOCKED** — Confirm NATS message format for `plc.HMPS` (see Open Question above) before rebuilding `downtime_tracker_hmps`
- [ ] Rebuild `downtime_tracker_hmps` — NATS consumer, fault classifier, PostgreSQL writer, REST API :8085
- [ ] Rebuild `plc_monitor` — Allen-Bradley gologix client reading 68 tags from PCH01 PLC, publishing to `plc.PCH01`
- [ ] Rebuild `downtime_tracker` (PCH01) — VP1/VP2 stoppage monitor, writing to `pch01_downtime`
- [ ] Rebuild `production_monitor` — shift summary service, build `pch01_production` schema
- [ ] Rebuild `reporting_api` — unified REST API (7 endpoints) over production + downtime data
- [ ] Rebuild `alarm_manager` — alarm detection service, build `pch01_alarms` schema
- [ ] Note: Retort monitoring source code recovery is a **separate workstream**

### Phase 3 — Fix Known Issues
- [ ] Fix downtime reasons CSV parsing (all 25 rows being skipped)
- [ ] Resolve PLCMonitor_v2 start error
- [ ] Clean up duplicate service versions (v1 vs v2)
- [ ] Reconcile `pch01_config.json` — update to match current PostgreSQL config

### Phase 4 — Re-establish Development Workflow
- [x] Set up Go development environment on dev machine (Go 1.26.4, Node.js 24.17.0, Git 2.54.0)
- [x] Re-create project folder structure at `D:\PCH01_Production\source\`
- [x] Establish git repository for ongoing version control (2026-06-22 initial commit)
- [ ] Document build and deployment process for each service

---
### HMPS Data Collection — Technical Detail

| Item | Detail |
|---|---|
| Protocol | OPC UA or OPC DA (to be confirmed) |
| OPC Server | TopServer 6 (Software Toolbox) running on 10.109.10.8 |
| Go Package | Likely `gopcua/opcua` (OPC UA) or `konimarti/opc` (OPC DA) |
| Target DB | `hmps_production` PostgreSQL — tables: `hmps_daily_reports`, `downtime_events`, `downtime_reasons` |
| Executable | `downtime_tracker_hmps.exe` (referenced in scripts) |
| Config | `hmps_config.json` (referenced in scripts, not recovered locally) |
| Service Name | `HMPS_DowntimeTracker` (confirmed from Windows Services screenshot) |

---
### HMPS Data Collection — Technical Architecture

**Confirmed from Windows Services screenshot + C:\Services\hmps folder (2026-06-22):**

```
TopServer 6 (opc.tcp://10.109.10.8:49320)
         ↓  [OPC UA — gopcua/opcua]
HMPS_Publisher (C:\Services\hmps\hmps_publisher.exe)
  Args: -endpoint opc.tcp://10.109.10.8:49320
        -nats nats://10.109.10.8:4222
        -tags config/tags.csv
        -interval 1s
         ↓  [NATS pub: plc.HMPS]

---

## Filler 820 Workstream Addendum (2026-06-24)

This is a separate, currently active local workstream in `source/filler820_*`.

### Current status
- `filler820_monitor` runs locally on port `8086`
- Startup cleanup closes orphaned downtime rows left open by previous runs
- Startup backfill populates historical `fault_description` values for older events
- Fault codes are loaded from `source/filler820_monitor/config/fault_codes.csv`
- The dashboard has a backup copy at `source/filler820_monitor/web/index_v1.html`

### Current dashboard context
- Right-side layout now uses KPI cards plus a time-distribution card
- KPI cards currently show stoppages, cans produced, efficiency, live cans/min, running %, stopped %, and fault time
- Live cans/min is shown as a rate card with a shift-average reference underneath

### Fault description context
- SEQ fault codes 60-65 are known and documented
- EM fault codes 1-40 are documented from the exported L5X
- Codes 41 and 45 remain placeholders until the `F820_EM` routine is exported
- Held, build-back, and stopped states now have fallback maintenance descriptions even when no fault code is present
HMPS_DowntimeTracker (C:\Services\hmps\downtime_tracker_hmps.exe)
  Config: hmps_config.json
  API: :8085 (localhost only)
         ↓
  hmps_production PostgreSQL + data/hmps_downtime.db (SQLite fallback)
```

| Item | Detail |
|---|---|
| Protocol | **OPC UA** confirmed |
| OPC Endpoint | `opc.tcp://10.109.10.8:49320` (TopServer 6 / KEPServer) |
| NATS Topic | `plc.HMPS` |
| Publisher Exe | `C:\Services\hmps\hmps_publisher.exe` |

---

## Source Code Recovery — 2026-07-01 (opc_server folder recovered)

**Date:** 2026-07-01  
**Source:** `D:\opc_server\` — a partially recovered historical dev repo from a previously unrecovered drive.  
**Discovery document in recovered folder:** `D:\opc_server\project_discovery.md` — written 2026-06-03 by the developer, after the original crash. This is the most authoritative description of the system state at the time of the second attempt at recovery. It supersedes the February 2026 deployment package notes wherever they conflict.

### What Was Found in D:\opc_server\

70 Go source files across 7 Go modules. Full source recovered for services that were previously listed as lost:

| Module | Path in opc_server | Date | Description |
|---|---|---|---|
| `alarm_manager` | `alarm_manager/` | Oct 2025 | Alarm detection, SQLite `alarm_data.db`, OEE metrics |
| `downtime_tracker` | `downtime_tracker/` | Apr 2026 | **Most complete.** Dual SQLite/PostgreSQL, PCH01 + HMPS modes in one binary |
| `production_monitor` | `production_monitor/` | Feb 2026 | Shift summary service, SQLite only (PostgreSQL migration was planned but not in source) |
| `dashboard` | `dashboard/` | Mar 2026 | Go backend + all JS/CSS frontend including HMPS pages |
| `hmps_publisher` | `hmps_publisher/` | Mar 2026 | Original OPC UA → NATS Go publisher with correct payload format |
| `plc_nats_service` (Python) | `deployed on server discovered/plc_server/PLC_NATS_Service/` | Dec 2024 | **The currently live server publisher.** Python service (poc.py, PyInstaller exe) |

Additional findings:
- Full Python source for the live **PLC NATS Service** (`poc.py`, `hmps_subscriber.py`) — this service publishes ALL NATS topics (`plc.PCH01`, `plc.HMPS`, `plc.KS_Line`, `plc.Retort1-6`) on the live server
- Deployed dashboard artefacts (`dashboard.exe` v1.1, all missing JS/CSS files)
- Deployed alarm manager binary (matches Feb 2026 build)
- Config files: `hmps_config.json`, `pch01_config.json` for the downtime tracker (PostgreSQL-targeted)

### What Was Imported to This Workspace

All imports were additive — **no existing files were overwritten**.

| Destination | Source | Files |
|---|---|---|
| `source/alarm_manager/` | `opc_server/alarm_manager/` | 59 files (Go source + database) |
| `source/downtime_tracker/` | `opc_server/downtime_tracker/` | 54 files (Go source, configs, tools) |
| `source/production_monitor/` | `opc_server/production_monitor/` | 37 files (Go source, tools) |
| `source/dashboard/` | `opc_server/dashboard/` + deployed static | 56 files including all JS/CSS |
| `source/hmps_publisher_recovered/` | `opc_server/hmps_publisher/` | Reference copy — correct NATS format |
| `source/plc_nats_service_python/` | `opc_server/deployed on server discovered/.../src/` | Python source of live server publisher |

### Still Missing

- **Reporting API Go source** — not found anywhere. Binary only (`reporting_api_production.exe`, port 8084). All recovery locations searched. This service must be rebuilt from scratch if needed.
- Production monitor PostgreSQL source — the recovered source is SQLite-only; the PostgreSQL migration was planned but not committed.

### Critical Finding — hmps_publisher Payload Format

The **rebuilt** `source/hmps_publisher/main.go` (done June 22, 2026 during initial recovery) uses the **wrong** NATS message format:
```json
{ "topic": "plc.HMPS", "timestamp": "...", "tags": { "CYCLE_STOPPED": { "value": false, "quality": "Good" } } }
```

The **original** `source/hmps_publisher_recovered/main.go` uses the **correct** format that matches the PCH01 contract and that all downstream services (downtime_tracker, dashboard, alarm_manager) expect:
```json
{ "plc": "HMPS", "timestamp": "...", "tags": { "CYCLE_STOPPED": false, ... } }
```

**Before building any new HMPS publisher, the source must be replaced with the recovered version.**

### Critical Finding — Architecture at Crash Time (June 2026)

The `project_discovery.md` document clarifies that by June 2026 (at crash time), the architecture had diverged from the Feb 2026 docs in important ways:

| Component | Feb 2026 doc assumed | June 2026 reality |
|---|---|---|
| PLC data publisher | Go `plc_monitor_production.exe` | **Python `plc_nats_service.exe`** — handles PCH01, HMPS, KS_Line, Retort1-6 |
| HMPS publisher | Go `hmps_publisher.exe` on server | Python service handles HMPS too; Go publisher may be retired |
| PCH01 Downtime Tracker | Running on server | Running on **dev machine** (port 8083, SQLite) — data was lost when dev offline |
| Dashboard | Running on server | Running on **dev machine** (port 8081) |
| KS_Line PLC | Not documented | Added — IP `10.109.99.124`, published to `plc.KS_Line`, no Go source exists |
| PostgreSQL migration | Planned | pch01_downtime had 7 real events (April 2026), pch01_production still empty |

---

## Updated Phase Checklist — 2026-07-01

### Phase 1 — Map the Live Server ✅ COMPLETE

### Phase 2 — Source Code Recovery ✅ SUBSTANTIALLY COMPLETE

| Service | Source | Status |
|---|---|---|
| `hmps_publisher` | `source/hmps_publisher_recovered/` | ✅ Recovered — original, correct format |
| `hmps_downtime_tracker` / HMPS mode | `source/downtime_tracker/` | ✅ Recovered — dual-mode binary |
| `alarm_manager` | `source/alarm_manager/` | ✅ Recovered |
| `production_monitor` | `source/production_monitor/` | ✅ Recovered (SQLite only) |
| `dashboard` | `source/dashboard/` | ✅ Recovered (source is behind v1.1 exe — frontend JS bridges gap) |
| `plc_nats_service` (Python) | `source/plc_nats_service_python/` | ✅ Recovered (currently live) |
| `filler820_monitor` | `source/filler820_monitor/` | ✅ Active development |
| `filler820_publisher` | `source/filler820_publisher/` | ✅ Active development |
| `reporting_api` | — | ❌ **Source NOT FOUND** — binary only |
| `plc_monitor` (Go, PCH01) | — | ⚠️ Feb 2026 binary. Python service now covers PCH01 on server |
| `KS_Line` (any) | — | ❌ **No Go source** — Python service only |

### Phase 3 — Unified Dashboard ✅ COMPLETE (2026-07-01)

`source/plant_dashboard/` is built and working at http://localhost:8090.

| Component | Status |
|---|---|
| Go proxy backend (`main.go`) | ✅ Built (`plant_dashboard.exe`) |
| CSS design system (`plant.css`) | ✅ Complete |
| Shell navigation (`shell.js`) | ✅ Complete |
| Filler 820 page (`page-f820.js`) | ✅ Complete — live data, all fields correct |
| HMPS page (`page-hmps.js`) | ✅ Complete — needs HMPS services running |
| Overview page (`page-overview.js`) | ✅ Complete |
| VP1/VP2 pages | ⏳ Deferred — PCH01 DT must move to server first |

### Phase 4 — HMPS Rebuild

See section below.

### Phase 5 — PCH01 PostgreSQL Migration

- Downtime tracker source supports PostgreSQL (`pch01_config.json` has correct DSN)
- Production monitor needs PostgreSQL path added (SQLite only in recovered source)
- Pattern to follow: `source/downtime_tracker/` HMPS implementation (dual-driver, `Rebind()`)

---

## HMPS Rebuild Plan — 2026-07-01

### Objective

Produce two deployable HMPS binaries that can replace the currently running HMPS services on the server during the next maintenance window:
1. `hmps_publisher.exe` — OPC UA (KEPServer) → NATS
2. `downtime_tracker_hmps.exe` — NATS → PostgreSQL + REST API :8085

The server's live services **must not be disturbed** until the new binaries are fully tested locally.

### Service 1: hmps_publisher

**Source:** `source/hmps_publisher_recovered/main.go` (original March 2026 — correct payload format)

**Config:** `source/hmps_publisher_recovered/config/tags.csv` — 30+ tags including 70 FAULTS.F[n] bits, HMPS normalized reporting tags, and native fallback tags. This is the authoritative tag list.

**NATS payload contract:**
```json
{ "plc": "HMPS", "timestamp": "2026-07-01T07:00:00Z", "tags": { "CYCLE_STOPPED": false, "HMPS_CASE_COUNTER": 1234, ... } }
```

**Build steps:**
1. Copy `source/hmps_publisher_recovered/` content over `source/hmps_publisher/` (replace main.go and go.mod)
2. Copy `source/hmps_publisher_recovered/config/tags.csv` → `source/hmps_publisher/config/tags.csv`
3. Run `go mod tidy` in `source/hmps_publisher/`
4. Run `go build -ldflags="-s -w" -o hmps_publisher.exe .`
5. Test against local NATS listener

**Known behaviour:**
- Retries OPC UA connection indefinitely on failure
- Batch-reads all enabled tags per publish interval (default 1s)
- Skips tags with non-OK OPC status (logs warning, does not halt)
- Tags with `Enabled=false` in CSV are loaded but excluded from publish
- FAULTS.F[n] are comment lines in tags.csv — check all are `Enabled=true`

### Service 2: hmps_downtime_tracker (downtime_tracker in HMPS mode)

**Source:** `source/downtime_tracker/` — single binary, mode controlled by config file

**Config to use:** `source/downtime_tracker/hmps_config.json`
```json
{
  "nats_url": "nats://10.109.10.8:4222",
  "nats_topic": "plc.HMPS",
  "database_driver": "postgres",
  "database_dsn": "host=localhost port=5432 user=hmps password=hmps_secure_2026 dbname=hmps_production sslmode=disable",
  "api_port": 8085,
  "downtime_mode": "hmps_auto_reason",
  "machine_id": "HMPS",
  "hmps_fault_config": "config/HMPS_category_mapping.csv",
  "report_generation_time": "07:05",
  "min_stoppage_duration": 30,
  "tag_flutter_window": 10
}
```

**Fault mapping file required:** `source/downtime_tracker/config/HMPS_category_mapping.csv`  
This file is available at `Services/hmps/HMPS_category_mapping.csv` in this workspace — copy it before building.

**Build steps:**
1. Ensure Go module dependencies are up to date: `go mod tidy` in `source/downtime_tracker/`
2. Run `go build -ldflags="-s -w" -o downtime_tracker_hmps.exe .`
3. Place alongside `hmps_config.json` and `config/HMPS_category_mapping.csv`
4. Test locally pointing at production NATS (read-only observation first)

**Key behaviour (hmps_auto_reason mode):**
- Stop trigger: `CYCLE_STOPPED` tag goes `true`
- Resume trigger: `CYCLE_STOPPED` returns `false`
- Fault reason: scans `FAULTS.F[n]` bits; first active fault → lookup in HMPS_category_mapping.csv
- If no fault bit active at stop: reason = "Unclassified / No fault bits active"
- Shift snapshot triggered at 07:00 daily (reads HMPS_DS_*/HMPS_NS_* tags from NATS)
- Reports written to `hmps_daily_reports` PostgreSQL table
- Flutter window: stoppages < 10s merged/discarded

### HMPS Deployment Checklist (for maintenance window)

- [ ] Build and test both binaries locally
- [ ] Confirm `plc.HMPS` NATS message format matches `{ "plc": "HMPS", ... }` with live capture
- [ ] Confirm `hmps_production` PostgreSQL schema is compatible (no migration needed if table structure unchanged)
- [ ] Back up current server binaries: `C:\Services\hmps\hmps_publisher.exe`, `C:\Services\hmps\downtime_tracker_hmps.exe`
- [ ] Copy new binaries + config + HMPS_category_mapping.csv to `C:\Services\hmps\` on server
- [ ] Stop `HMPS_Publisher` service on server
- [ ] Stop `HMPS_DowntimeTracker` service on server
- [ ] Start `HMPS_Publisher` service — verify OPC UA connection in logs
- [ ] Start `HMPS_DowntimeTracker` service — verify NATS subscription + DB connection in logs
- [ ] Monitor for 10 minutes: confirm stoppages being recorded correctly
- [ ] Rollback plan: restore backed-up binaries if any issue
| Publisher Args | `-endpoint opc.tcp://10.109.10.8:49320 -nats nats://10.109.10.8:4222 -tags config/tags.csv -interval 1s` |
| Downtime Exe | `C:\Services\hmps\downtime_tracker_hmps.exe` |
| Downtime Mode | `hmps_auto_reason` — auto-classifies stops using `HMPS_category_mapping.csv` |
| API Port | `8085` (localhost only — different from PCH01's 8083) |
| SQLite fallback | `data/hmps_downtime.db` |
| PostgreSQL DSN | `host=localhost port=5432 user=hmps password=hmps_secure_2026 dbname=hmps_production` |
| Fault config | `HMPS_category_mapping.csv` — maps FAULTS.F[0..n] OPC bits to fault categories |

**OPC UA Tags (config/tags.csv — 40+ tags, namespace ns=2):**
- **Machine state:** `CYCLE_STOPPED`, `CYCLE_RUNNING`, `PRODUCTION_RUNNING` (Boolean)
- **Case counting:** `CARTON_PUSHED_OUT_ONS` (pulse), `BATCH_COUNT`, `TOTAL_BATCH_COUNT`
- **Recipe:** `RECIPE_INDICATOR` (Short: 1=Jelly, 2=Gravy, 4=Soup, 8=Pate)
- **Shift reporting (HMPS-owned PLC tags):** `HMPS_DS/NS_CASES_PACKED`, `HMPS_DS/NS_RUNNING/IDLE/DOWN_TIME`, `HMPS_DS/NS_CASE_RATE`, `HMPS_DS/NS_POUCH_INFEED`
- **Live state:** `HMPS_MACHINE_STATE` (0=UNKNOWN, 1=RUNNING, 2=IDLE, 3=DOWN)
- **Fault bits:** `FAULTS.F[0]` through `FAULTS.F[n]` (Boolean alarm bits)
- **Native shift tags (fallback):** Morning/Afternoon/Night shift counts LHS/RHS

**HMPS Live Data State (queried 2026-06-22):**
- **6,555 downtime events** recorded from 2026-03-30 to 2026-06-20 — system is well-established
- 6,554 closed, 1 stale open event (Door 1 Opened from 2026-03-30 — a ghost record from early testing)
- Last production report: 2026-06-16 (Gravy — 3,107 day cases, 3,174 night cases)
- Auto-reason classification working correctly — faults mapped to categories from `HMPS_category_mapping.csv`

**Top fault categories (all time):**
| Category | Events | Avg Duration | Total Downtime |
|---|---|---|---|
| Safety (doors/estops) | 2,955 | 3m 16s | 160 hrs |
| Pneumatics & Cylinders | 2,940 | 1m 20s | 65 hrs |
| Unknown (disabled bits) | 496 | 14m 15s | 118 hrs |
| Motion & Servo | 91 | 2m 44s | 4 hrs |
| Drives & Communications | 10 | 31m 40s | 5 hrs |

**Note:** The `Glue System` and `Process Interlock` categories appear in data but not in the recovered `HMPS_category_mapping.csv` — the CSV on the server has been updated since the copy we have locally.

---

## Key Reference Information

### Network
| Resource | Address |
|---|---|
| Windows Server 2016 | 10.109.10.8 |
| PCH01 PLC (Allen-Bradley) | 10.109.99.120:44818 |
| NATS Server | 10.109.10.8:4222 |
| PostgreSQL 15 | 10.109.10.8:5432 |
| Dev Machine | 10.109.10.197 |

### Service Ports
| Service | Port |
|---|---|
| Production Monitor API | 8082 |
| Downtime Tracker API | 8083 |
| Reporting API | 8084 |
| Dashboard (planned) | 8081 |

### PostgreSQL Credentials (from recovered config)
| Database | User | Password |
|---|---|---|
| `pch01_downtime` | `pch01_dt` | `wwAdmin` |
| `hmps_production` | `hmps` | `hmps_secure_2026` |

### PLC Tag Summary (PCH01.csv — 68 tags)
Key tags monitored:
- `VP1_Running`, `VP1_Stopped`, `VP2_Running`, `VP2_Stopped` — machine state (BOOL, 1s)
- `VP1_Production_Info[0]`, `VP2_Production_Info[0]` — pouch counts (DINT, 2s)
- `VP1_DS_Running_Time[0-6]`, `VP1_NS_Running_Time[0-6]` — per-day runtime arrays (DINT, 2s)
- `VP1_DS_Stopped_Time[0-6]`, `VP1_NS_Stopped_Time[0-6]` — per-day downtime arrays (DINT, 2s)
- Same pattern for VP2
- `Shift_Day` — current day index 0=Sun…6=Sat (DINT, 30s)

### Downtime Reason Categories (downtime_reasons.csv)
`Mechanical` (5), `Material` (4), `Operational` (5), `Quality` (4), `External` (4), `Other` (3)

---

*Last updated: 2026-06-22 — Initial recovery assessment*
