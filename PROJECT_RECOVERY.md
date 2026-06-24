# PCH01 Production Monitoring System — Project Recovery Document

**Started:** 2026-06-22  
**Status:** 🔴 In Progress — Source code lost, recovery underway  
**Server:** Windows Server 2016 @ 10.109.10.8  
**Dev Machine:** 10.109.10.197  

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
