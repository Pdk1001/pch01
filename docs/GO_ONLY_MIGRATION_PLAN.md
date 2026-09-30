# Go-Only Migration Plan: VP1/VP2 Operator Reason Entry to `10.109.10.11`

> **Status:** Phase 1 COMPLETE (PCH01 VP1/V2 monitor live on .11); Phase 2 READY (Filler820/FillerRebuilt/HMPS publishers tested)  
> **Created:** 2026-07-28  
> **Last verified:** 2026-09-28 14:00 SAST — Phase 1 verified live on .11 (PCH01_ProductionMonitor_v3 running, :8088); Phase 2 publishers built & locally tested; deployment package ready for .11  
> **Branch:** `feature/migrate-to-10.109.10.11`  
> **Scope:** Migrate only Go-based applications. Leave Python services (`PLC NATS Service`, retort datalogger, etc.) untouched on `10.109.10.8`.  
> **Starting point:** The active VP1/VP2 HMI/reason-entry workstream (industrial PC operator station).  
> **Discovery (2026-07-28):** `plc.PCH01` messages are already published to NATS on `10.109.10.8:4222` by the existing `PCH01_PLCMonitor_v2` / Python PLC NATS Service. No new PCH01 publisher is needed for the first phase.

---

## 1. Why start with VP1/VP2 reason entry?

The VP1/VP2 operator reason-entry project is the ideal migration starter because:

1. **It is already the active workstream** — industrial PC acquired, operator station HTML built, legacy downtime UI fixed.
2. **It has source code available** — `source/downtime_tracker/` and `source/dashboard/` are recovered and functional.
3. **It touches no Python services** — purely Go + PostgreSQL + NATS.
4. **It can run safely on `.11` without touching `.8`** — a parallel instance of the PCH01 downtime tracker can subscribe to NATS on `.11` once a publisher exists there.
5. **It delivers immediate operational value** — operators get a clean reason-entry station, and we prove the new server works.

---

## 2. Migration scope boundary

### In scope (Go only)

| Service | Source | Action on `.11` |
|---|---|---|
| PCH01 Downtime Tracker | `source/downtime_tracker/` | Deploy as central VP1/VP2 downtime API |
| PCH01 Operator Dashboard | `source/dashboard/` (operator_station.html + downtime.js) | Deploy as web UI on `.11` |
| PCH01 Publisher | **Not needed for Phase 1** | Existing `plc.PCH01` traffic already available on `nats://10.109.10.8:4222` |
| NATS Server | Download binary | Install on `.11` for future services; Phase 1 can consume `.8` NATS directly |
| PostgreSQL 15 | EDB installer | Install on `.11` |
| PCH01 Monitor / Reporting API | Later phase | Out of scope for this starter |

### Out of scope (do not touch)

- Python `PLC NATS Service` on `.8`
- Retort / KS_Line services
- `PCH01_PLCMonitor_v2` on `.8`
- HMPS, Filler 820, Filler Rebuilt services (Phase 2)
- Legacy dashboard on `.8` (port 8081)

---

## 3. Target topology for VP1/VP2 reason entry

```
[Allen-Bradley PLC 10.109.99.120]
        │
        │ EtherNet/IP
        ▼
[TopServer 6 / PCH01_PLCMonitor_v2 on 10.109.10.8]  ← unchanged
        │
        │ NATS  nats://10.109.10.8:4222  (existing)
        ▼
[pch01_downtime_tracker on 10.109.10.11]  ← port 8083
        │ PostgreSQL 10.109.10.11:5432 / pch01_downtime
        ▼
[operator_dashboard on 10.109.10.11]      ← port 8089
        │
        ▼
[Industrial PC browser] → http://10.109.10.11:8089/#downtime
```

Key design decisions:

- **No new publisher for Phase 1.** The existing NATS stream on `.8` already carries `plc.PCH01` with `VP1_Stopped`, `VP2_Stopped`, `Shift_Day`, and all production tags.
- **Downtime tracker on `.11` subscribes directly to `.8` NATS.** This is a read-only consumer and does not affect `.8` services.
- **Downtime tracker writes to PostgreSQL on `.11`.** This becomes the authoritative reason-entry database for the new operator station.
- **Operator dashboard runs on `.11`.** Industrial PC opens a browser to `.11:8089`.
- **No changes to `.8` services.** We only add a NATS subscriber and an inbound PostgreSQL connection from the plant subnet.

---

## 4. Pre-migration checklist

Before building, confirm:

- [ ] `10.109.10.11` has PostgreSQL 15 installed (Phase 0 guide already written).
- [ ] `10.109.10.11` has NATS Server installed and running on port 4222.
- [ ] Network path from `.11` to `.8:49320` is open (OPC UA).
- [ ] PCH01 tags are browsable via `opc_browser` from `.11`.
- [ ] `10.109.10.11:5432`, `8083`, `8089`, `4222` are not already in use.

---

## 5. Implementation steps

### Step 1 — Install foundation on `.11`

Use the existing Phase 1 guide:  
[docs/HISTORICAL_REPORTING_SERVER_PHASE1.md](docs/HISTORICAL_REPORTING_SERVER_PHASE1.md)

Additions:

1. Install NATS Server on `.11` for future phases (optional for Phase 1).
2. Create PostgreSQL database `pch01_downtime` with owner `pch01_dt`.
3. Create Windows Firewall rules for ports `5432`, `8083`, `8089` from plant subnet.
4. Ensure `.11` can reach `.8:4222` (NATS).

### Step 2 — Confirm NATS data availability (done)

Verified: `plc.PCH01` is already published to `nats://10.109.10.8:4222` with the flat `plc`/`tags` contract. The payload includes:

- `VP1_Stopped`, `VP2_Stopped`
- `VP1_Running`, `VP2_Running`
- `Shift_Day`, `Active_Index`, `Morning_Shift_Flag`
- All pouch/runtime/downtime arrays

This matches exactly what `source/downtime_tracker/monitor/stoppage_monitor.go` expects (`PLCData.Tags map[string]interface{}`).

No publisher build is required for Phase 1.

The legacy PCH01 PLC monitor publishes 68 tags. For the downtime tracker we need at minimum:

| Tag | Purpose |
|---|---|
| `VP1_Stopped` | VP1 stoppage trigger |
| `VP2_Stopped` | VP2 stoppage trigger |
| `Shift_Day` | Shift day index for production monitor (optional here) |
| `VP1_Running` | Live state confirmation |
| `VP2_Running` | Live state confirmation |

For the initial reason-entry scope we can publish a **minimal tag set** (5–10 tags). This avoids needing all 68 tags immediately.

#### NATS payload contract

Use the flat `plc`/`tags` contract to match the downtime tracker expectation:

```json
{
  "plc": "PCH01",
  "timestamp": "2026-07-28T08:30:00+02:00",
  "tags": {
    "VP1_Stopped": { "value": false, "quality": "Good", "timestamp": "..." },
    "VP2_Stopped": { "value": false, "quality": "Good", "timestamp": "..." },
    "Shift_Day":   { "value": 3, "quality": "Good", "timestamp": "..." }
  }
}
```

> Note: `source/downtime_tracker/monitor/stoppage_monitor.go` currently expects `map[string]interface{}` in `PLCData.Tags`, not the `TagValue` wrapper. We need to decide whether to publish flat values or enhance the downtime tracker decoder. **Recommended:** publish flat values initially to minimise changes.

### Step 3 — Configure and deploy `downtime_tracker` on `.11`

#### Config: `pch01_config.json`

```json
{
  "nats_url": "nats://10.109.10.8:4222",
  "nats_topic": "plc.PCH01",
  "database_driver": "postgres",
  "database_dsn": "host=10.109.10.11 port=5432 user=pch01_dt password=<SECURE> dbname=pch01_downtime sslmode=disable",
  "api_port": 8083,
  "api_host": "0.0.0.0",
  "min_stoppage_duration": 30,
  "hmi_threshold_duration": 600,
  "acknowledgment_timeout": 5,
  "tag_flutter_window": 10,
  "report_generation_time": "07:05",
  "monitored_tags": ["VP1_Stopped", "VP2_Stopped"],
  "downtime_mode": "pch01_hmi_assisted",
  "machine_id": "PCH01"
}
```

#### Build and deploy

```powershell
cd source/downtime_tracker
go build -ldflags="-s -w" -o downtime_tracker_pch01.exe .
```

Copy to `.11`:

```powershell
$dest = "\\10.109.10.11\d$\Services\pch01_downtime"
New-Item -ItemType Directory -Force -Path $dest
Copy-Item "source/downtime_tracker/downtime_tracker_pch01.exe" "$dest\"
Copy-Item "source/downtime_tracker/pch01_config.json"            "$dest\"
Copy-Item "source/downtime_tracker/data/downtime_reasons.csv"    "$dest\data\" -Force
```

#### Install as NSSM service

```powershell
$nssm = "C:\nssm\nssm.exe"
$base = "D:\Services\pch01_downtime"

& $nssm install PCH01_DowntimeTracker "$base\downtime_tracker_pch01.exe"
& $nssm set PCH01_DowntimeTracker AppDirectory "$base"
& $nssm set PCH01_DowntimeTracker AppParameters "-config pch01_config.json"
& $nssm set PCH01_DowntimeTracker AppStdout "$base\logs\service_stdout.log"
& $nssm set PCH01_DowntimeTracker AppStderr "$base\logs\service_stderr.log"
& $nssm set PCH01_DowntimeTracker Start SERVICE_AUTO_START
& $nssm set PCH01_DowntimeTracker ObjectName LocalSystem

& $nssm start PCH01_DowntimeTracker
```

### Step 4 — Deploy operator dashboard on `.11`

#### Option A: Use existing `source/dashboard/main.go` (Gin-based)

- Rebuild with `operator_station.html` as the entry page.
- Serve static files.
- Config: listen on `0.0.0.0:8089`.

#### Option B: Build a minimal Go static-file server (recommended)

A tiny Go server avoids pulling in the entire Gin dashboard. It only serves the operator station files and proxies nothing.

```go
// source/operator_dashboard/main.go
package main

import (
    "log"
    "net/http"
    "os"
    "path/filepath"
)

func main() {
    port := os.Getenv("PORT")
    if port == "" { port = "8089" }
    exe, _ := os.Executable()
    staticDir := filepath.Join(filepath.Dir(exe), "static")
    fs := http.FileServer(http.Dir(staticDir))
    http.Handle("/", http.StripPrefix("/", fs))
    log.Printf("Operator dashboard on :%s", port)
    log.Fatal(http.ListenAndServe(":"+port, nil))
}
```

#### Operator station page

Use the existing `source/dashboard/static/operator_station.html` as the base. Verify it calls the downtime API on the same host (it currently uses `window.location.hostname:8083` in `downtime.js`).

When served from `.11:8089`, it will naturally call `.11:8083`.

#### Build and deploy

```powershell
cd source/operator_dashboard
go build -ldflags="-s -w" -o operator_dashboard.exe .
```

Copy to `.11`:

```powershell
$dest = "\\10.109.10.11\d$\Services\operator_dashboard"
New-Item -ItemType Directory -Force -Path "$dest\static"
Copy-Item "source/operator_dashboard/operator_dashboard.exe" "$dest\"
Copy-Item "source/dashboard/static/operator_station.html" "$dest\static\index.html"
Copy-Item "source/dashboard/static/css/*" "$dest\static\css\" -Recurse -Force
Copy-Item "source/dashboard/static/js/downtime.js" "$dest\static\js\" -Force
Copy-Item "source/dashboard/static/js/*" "$dest\static\js\" -Recurse -Force
```

Install as NSSM service:

```powershell
& $nssm install PCH01_OperatorDashboard "$dest\operator_dashboard.exe"
& $nssm set PCH01_OperatorDashboard AppDirectory "$dest"
& $nssm set PCH01_OperatorDashboard AppStdout "$dest\logs\service_stdout.log"
& $nssm set PCH01_OperatorDashboard AppStderr "$dest\logs\service_stderr.log"
& $nssm set PCH01_OperatorDashboard Start SERVICE_AUTO_START
& $nssm start PCH01_OperatorDashboard
```

### Step 5 — Configure industrial PC

On the new industrial PC:

1. Open browser.
2. Navigate to `http://10.109.10.11:8089/#downtime`.
3. Create desktop shortcut.
4. Optional: enable kiosk/fullscreen mode.

### Step 6 — Test end-to-end

1. Verify `pch01_publisher` is publishing to `nats://10.109.10.11:4222`.
2. Verify `PCH01_DowntimeTracker` is receiving messages and writing to PostgreSQL.
3. Open operator station on industrial PC.
4. Trigger a controlled stoppage (or wait for live one).
5. Enter category, reason, operator.
6. Verify row is acknowledged and persisted in PostgreSQL on `.11`.

---

## 6. Files to create / modify

### New files

| File | Purpose |
|---|---|
| `source/operator_dashboard/main.go` | Minimal static-file server for operator station |
| `source/operator_dashboard/go.mod` | Module file |
| `deploy/pch01_downtime/pch01_config.json` | Production config for `.11` |
| `deploy/pch01_downtime/install_services.ps1` | NSSM installer |
| `deploy/operator_dashboard/install_service.ps1` | NSSM installer |

### Modified files

| File | Change |
|---|---|
| `source/downtime_tracker/main.go` | Remove remaining emoji/checkmark logging |
| `source/dashboard/static/js/downtime.js` | Already points to same-host `:8083`; no change expected |
| `docs/MIGRATE_TO_10.109.10.11_UPGRADE_PROPOSAL.md` | Mark VP1/VP2 reason entry as Phase 1 complete |

---

## 7. Risk and safety notes

| Risk | Mitigation |
|---|---|
| Downtime tracker source still has emoji/checkmarks | Strip before building production exe |
| `.11` cannot reach `.8:4222` | Verify with `Test-NetConnection 10.109.10.8 -Port 4222` |
| Two downtime trackers (.8 and .11) could both run | Keep `.8` tracker stopped during testing; cut over only after validation |
| PostgreSQL not yet installed on `.11` | Execute Phase 0 install first |
| Operator station UI points to wrong API host | Serve from `.11`; `downtime.js` uses `window.location.hostname` |
| Data loss during migration | Migrate historical SQLite data to PostgreSQL before go-live (optional) |

---

## 8. Acceptance criteria

- [ ] `PCH01_DowntimeTracker` on `.11` receives existing `plc.PCH01` NATS messages from `.8` and creates stoppage rows in PostgreSQL.
- [ ] Operator station on `.11:8089` loads without errors.
- [ ] Operator can enter category, reason, and operator name for a VP1/VP2 stoppage.
- [ ] Acknowledged stoppage persists in PostgreSQL `pch01_downtime` on `.11`.
- [ ] No Python services on `.8` were modified or stopped.

---

## 9. Next steps after this phase

1. Migrate PCH01 production monitor and reporting API to `.11`.
2. Add HMPS, Filler 820, Filler Rebuilt services to `.11`.
3. Deploy unified `plant_dashboard` on `.11`.
4. Plan cutover from `.8` to `.11` for the full Go stack.

---

## 10. Change log

| Date | Change |
|---|---|
| 2026-07-28 | Created focused Go-only migration plan starting from VP1/VP2 reason entry |
