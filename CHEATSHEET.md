# PCH01 Production System — Cheat Sheet
> **Created:** 2026-06-24 (approx., rev 1)
> **Last verified:** 2026-09-30 14:10 SAST — Added modern gologix_publisher + unified_dashboard startup guide
> **NOTE:** This document covers BOTH local dev (Docker Compose on localhost) AND server deployment (10.109.10.8/10.109.10.11).

> **Freshness rule:** Commands/paths reflect 2026-07-03 (rev 6). Note: as of 2026-09-15, TopServer OPC UA on `.8:49320` is down, so the publisher steps below will fail until it's restored. Re-confirm before use.

---

## Quick Reference

| Service | Exe location (local) | Port | NATS topic |
|---|---|---|---|
| Filler820 Publisher | `source\filler820_publisher\filler820_publisher.exe` | — | `plc.Filler820` (publish) |
| Filler820 Monitor | `source\filler820_monitor\filler820_monitor.exe` | **8086** | `plc.Filler820` (subscribe) |
| FillerRebuilt Publisher | `source\filler_rebuilt_publisher\filler_rebuilt_publisher.exe` | — | `plc.FillerRebuilt` (publish) |
| FillerRebuilt Monitor | `source\filler_rebuilt_monitor\filler_rebuilt_monitor.exe` | **8087** | `plc.FillerRebuilt` (subscribe) |
| HMPS Publisher | `source\hmps_publisher_recovered\hmps_publisher.exe` | — | `plc.HMPS` (publish) |
| HMPS Downtime Tracker | `source\downtime_tracker\downtime_tracker_hmps.exe` | **8085** | `plc.HMPS` (subscribe) |
| Plant Dashboard | `source\plant_dashboard\plant_dashboard.exe` | **8090** | — (proxy gateway) |

---

## ⭐ NEW: Local Development Startup (2026-09-30+)

**Modern unified system:** Generic gologix_publisher (reads direct PLC) + unified_dashboard (all 5 machines) + Docker Compose services.

### Prerequisites

- Docker Desktop running
- Go 1.26+ (for rebuilding publishers/dashboard)
- Windows PowerShell with admin access

### Quick Start (4 steps, ~1–2 minutes)

#### Step 1: Start NATS & PostgreSQL (Docker Compose)

```powershell
cd "d:\PCH01_Production"
docker-compose -f docker-compose.local.yml up -d
```

**Verify services ready:**
```powershell
# NATS UI: http://localhost:8080
# PostgreSQL: localhost:5432 (user: postgres, password: postgres)
# PgAdmin: http://localhost:5050

Invoke-WebRequest http://localhost:8080 -UseBasicParsing | Select-Object StatusCode  # should be 200
```

#### Step 2: Build unified_dashboard (if needed)

```powershell
cd "d:\PCH01_Production\source\unified_dashboard"
go build -o unified_dashboard_local.exe .
```

#### Step 3: Start unified_dashboard backend

```powershell
cd "d:\PCH01_Production\source\unified_dashboard"
.\unified_dashboard_local.exe
```

**Expected output:**
```
2026/09/30 14:00:00 ═══════════════════════════════════════════════════════════
2026/09/30 14:00:00 unified_dashboard starting
2026/09/30 14:00:00 Config loaded: 5 machines (filler820, filler_rebuilt, hmps, vp1, vp2)
2026/09/30 14:00:00 PostgreSQL pools initialized (5 databases)
2026/09/30 14:00:00 NATS connected to nats://localhost:4222
2026/09/30 14:00:00 Subscribed to topics: plc.Filler820, plc.FillerRebuilt, plc.HMPS, plc.PCH01
2026/09/30 14:00:00 HTTP API listening on :9000
```

**Dashboard UI:** http://localhost:9000

#### Step 4: Start gologix publishers (one per terminal)

Each reads PLC via EtherNet/IP and publishes to NATS. Start in separate terminals:

**Terminal A — Filler820 Publisher** (reads from ControlLogix at 10.109.99.127)
```powershell
cd "d:\PCH01_Production\source\gologix_publisher"
.\gologix_publisher.exe -config "d:\PCH01_Production\source\gologix_publisher\config\pch01_filler820.json"
```

**Terminal B — VP1 Publisher** (reads from CompactLogix at 10.109.99.120)
```powershell
cd "d:\PCH01_Production\source\gologix_publisher"
.\gologix_publisher.exe -config "d:\PCH01_Production\source\gologix_publisher\config\pch01_vp1.json"
```

**Terminal C — VP2 Publisher** (reads from CompactLogix at 10.109.99.120)
```powershell
cd "d:\PCH01_Production\source\gologix_publisher"
.\gologix_publisher.exe -config "d:\PCH01_Production\source\gologix_publisher\config\pch01_vp2.json"
```

**Expected output (each publisher):**
```
2026/09/30 14:00:05 Generic gologix Publisher starting
2026/09/30 14:00:05 Machine ID      : vp1
2026/09/30 14:00:05 OPC Endpoint    : 10.109.99.120
2026/09/30 14:00:05 NATS Broker     : nats://localhost:4222
2026/09/30 14:00:05 NATS Topic      : plc.PCH01
2026/09/30 14:00:05 Loaded 8 enabled tags from config/pch01_vp1_tags.csv
2026/09/30 14:00:05 Connected to NATS at nats://localhost:4222
2026/09/30 14:00:05 Connected to OPC UA at 10.109.99.120
2026/09/30 14:00:05 Publishing to NATS topic plc.PCH01 every 5s
```

### Architecture Overview

```
PLC Hardware (on production floor)
├── ControlLogix @ 10.109.99.127:44818 (Filler820)
└── CompactLogix @ 10.109.99.120:44818 (VP1, VP2)
         ↓ [EtherNet/IP direct read]
gologix_publisher (3 instances)
         ↓ [publish JSON to NATS]
NATS @ localhost:4222
         ↓ [subscribe]
unified_dashboard @ localhost:9000
         ↓ [extractMetrics()]
PostgreSQL (localhost:5432) — fallback for missing live data
         ↓
Browser UI + REST API
```

### Live Data Status Check

```powershell
# Check all 5 machines in one view
@("filler820", "filler_rebuilt", "hmps", "vp1", "vp2") | ForEach-Object {
    $resp = Invoke-WebRequest -Uri "http://localhost:9000/api/machines/$_/dashboard" -UseBasicParsing -ErrorAction SilentlyContinue
    if ($resp) {
        $data = $resp.Content | ConvertFrom-Json
        $ts = [datetime]::Parse($data.last_updated).ToLocalTime()
        $age = [math]::Round(((Get-Date) - $ts).TotalSeconds, 0)
        $source = if ($age -lt 10) { "✓ LIVE" } else { "  DATABASE" }
        Write-Host "$source  $_`: $($data.status), Rate: $($data.rate), Updated: $age sec ago"
    }
}
```

**Expected output (after all publishers running 5+ seconds):**
```
✓ LIVE  filler820: HELD, Rate: 183, Updated: 2 sec ago
✓ LIVE  filler_rebuilt: STOPPED, Rate: 95.3, Updated: 0 sec ago
✓ LIVE  hmps: HELD, Rate: 110.2, Updated: 1 sec ago
✓ LIVE  vp1: RUNNING, Rate: 0.037, Updated: 1 sec ago
✓ LIVE  vp2: RUNNING, Rate: 0.075, Updated: 3 sec ago
```

### Shutdown

```powershell
# Stop all publishers (Ctrl+C in each terminal)

# Stop dashboard (Ctrl+C)

# Stop Docker services
docker-compose -f docker-compose.local.yml down
```

---

## Plant Dashboard — Unified Monitor

The Plant Dashboard (`plant_dashboard`) is a single unified web UI that proxies data from all machine services. It does **not** connect to NATS or PostgreSQL directly — it forwards requests to each machine's API.

```
http://localhost:8090
```

### Startup (all local services)

Start each in its own terminal, in order:

```powershell
# 1 — Filler 820 Publisher (reads OPC UA → publishes to NATS)
& "d:\PCH01_Production\source\filler820_publisher\filler820_publisher.exe"

# 2 — Filler 820 Monitor (subscribes NATS → PostgreSQL → serves :8086)
& "d:\PCH01_Production\source\filler820_monitor\filler820_monitor.exe" -config "d:\PCH01_Production\source\filler820_monitor\config\config.json"

# 3 — Filler Rebuilt Publisher (reads OPC UA → publishes to NATS)
& "d:\PCH01_Production\source\filler_rebuilt_publisher\filler_rebuilt_publisher.exe" -tags "d:\PCH01_Production\source\filler_rebuilt_publisher\config\tags.csv"

# 4 — Filler Rebuilt Monitor (subscribes NATS → PostgreSQL → serves :8087)
& "d:\PCH01_Production\source\filler_rebuilt_monitor\filler_rebuilt_monitor.exe" -config "d:\PCH01_Production\source\filler_rebuilt_monitor\config\config.json"

# 5 — HMPS Downtime Tracker (subscribes NATS → PostgreSQL → serves :8085)
& "d:\PCH01_Production\source\downtime_tracker\downtime_tracker_hmps.exe" -config "d:\PCH01_Production\source\downtime_tracker\hmps_config.json"

# 6 — Plant Dashboard proxy (serves :8090, proxies → :8086, :8087, :8085)
& "d:\PCH01_Production\source\plant_dashboard\plant_dashboard.exe" -config "d:\PCH01_Production\source\plant_dashboard\config.json"
```

Open browser: **http://localhost:8090**

### Startup (dashboard only — read from live server services)

If the HMPS downtime tracker is already running on the server (port 8085), update `config.json` to point at the server IP, then start only the dashboard:

```powershell
# Edit config.json target for hmps:
#   "hmps": "http://10.109.10.8:8085"
cd "d:\PCH01_Production\source\plant_dashboard" ; .\plant_dashboard.exe
```

### proxy_targets (config.json)

```json
{
  "port": 8090,
  "proxy_targets": {
    "f820":    "http://localhost:8086",
    "frb":     "http://localhost:8087",
    "hmps":    "http://localhost:8085",
    "pch01":   "http://localhost:8083",
    "reports": "http://localhost:8084"
  }
}
```

### API status check

```powershell
Invoke-WebRequest http://localhost:8090/api/status -UseBasicParsing | Select-Object Content
```

Returns `{"services":{"f820":"online","hmps":"online",...}}`

---

## Running Locally (dev machine)

NATS and PostgreSQL stay on the server (`10.109.10.8`). These commands run the executables directly on your dev machine.

### Filler 820 — OPC UA Publisher

Reads 33 tags from the Filler 820 CompactLogix 5300 via Kepware OPC UA on the server, publishes to NATS every second.

```powershell
cd "d:\PCH01_Production\source\filler820_publisher"
.\filler820_publisher.exe
```

All defaults already point to the server — no flags needed:
- OPC UA: `opc.tcp://10.109.10.8:49320` (Kepware, channel `Filler_820`)
- NATS:    `nats://10.109.10.8:4222`
- Topic:   `plc.Filler820`
- Tags:    `config/tags.csv` (33 tags)

**Expected output:**
```
Filler820 Publisher starting
OPC UA endpoint : opc.tcp://10.109.10.8:49320
NATS URL        : nats://10.109.10.8:4222
Loaded 33 tags (32 enabled)
Connected. Starting publish loop...
Publishing plc.Filler820 every 1s
```

---

### Filler 820 — Monitor + Dashboard

Subscribes to `plc.Filler820`, accumulates shift time, records downtime events in PostgreSQL (`filler820_production` DB on server), generates shift reports, and serves the web dashboard.

```powershell
cd "d:\PCH01_Production\source\filler820_monitor"
.\filler820_monitor.exe
```

Config is read from `config/config.json` (no flags needed). Key settings:
- NATS:      `nats://10.109.10.8:4222`
- PostgreSQL: `host=10.109.10.8 port=5432 user=postgres dbname=filler820_production`
- API port:  `:8086`
- Shifts:    DAY 07:00–19:00 / NIGHT 19:00–07:00 (Africa/Johannesburg)

**Expected output:**
```
Filler820 Monitor starting
NATS    : nats://10.109.10.8:4222  topic: plc.Filler820
Postgres: host=10.109.10.8 ... dbname=filler820_production
API     : :8086
Shifts  : day=07:00  night=19:00  timezone=Africa/Johannesburg
Startup cleanup: closed 0 orphaned open downtime event(s) from previous run (duration set to 0)
PostgreSQL connected and schema ready
NATS connected to nats://10.109.10.8:4222
Fault codes loaded: 48 entries from config/fault_codes.csv
Startup backfill: updated N downtime event(s)
HTTP API listening on :8086
Subscribed to NATS topic plc.Filler820
Shift opened: 2026-06-24 DAY id=1 cansAtStart=...
```

> **Note:** "Startup cleanup" and "Startup backfill" lines only appear when there is something to fix.
> - Cleanup: closes any downtime events left open from a previous crash/restart (sets duration = 0).
> - Backfill: fills in fault descriptions for any historical events that had NULL description.

**Dashboard:** http://localhost:8086  
**Health:**    http://localhost:8086/health

**Note:** The standalone F820 dashboard at :8086 still works, but the unified Plant Dashboard at http://localhost:8090 is now the primary UI. The Plant Dashboard proxies all F820 API calls through `/proxy/f820/`.

**Dashboard layout:** Three-tab interface (Stoppages / Shift Reports / Fault Codes).
Top section: Machine State card (left) + KPI cards + Time Distribution card.

**Dashboard backup/revert:** The previous single-card layout is preserved as `web/index_v1.html`.
To revert:
```powershell
Copy-Item "d:\PCH01_Production\source\filler820_monitor\web\index_v1.html" `
          "d:\PCH01_Production\source\filler820_monitor\web\index.html"
```

---

### Startup Order (both together)

```powershell
# Terminal 1 — Publisher
cd "d:\PCH01_Production\source\filler820_publisher" ; .\filler820_publisher.exe

# Terminal 2 — Monitor (start after publisher is up)
cd "d:\PCH01_Production\source\filler820_monitor"  ; .\filler820_monitor.exe
```

---

### HMPS Publisher (if needed)

```powershell
cd "d:\PCH01_Production\source\hmps_publisher_recovered"
.\hmps_publisher.exe
```

- OPC UA: `opc.tcp://10.109.10.8:49320` (KEPServer, channel `HMPS`, device `HMPS`)
- NATS:   `nats://10.109.10.8:4222`
- Topic:  `plc.HMPS`
- Tags:   `config/tags.csv` (425 enabled, read in 100-tag chunks per request)
- Payload format: `{ "plc": "HMPS", "tags": { "CYCLE_STOPPED": false, ... }, "timestamp": "..." }`

> **Note:** Always use `source\hmps_publisher_recovered\` — not `source\hmps_publisher\` (rebuilt version has wrong payload format).

> **Note:** The Python `plc_nats_service_python` previously published `plc.HMPS` by reading `Shift_Log_Info` directly from the HMPS PLC via EtherNet/IP. That service is superseded by this Go publisher and should be discontinued on the server.

**OPC UA node ID format:** `ns=2;s=HMPS.HMPS.Global.<TagName>`  
Example: `ns=2;s=HMPS.HMPS.Global.Cycle_Stopped`

**KEPServer channel list (confirmed 2026-07-02 via OPC UA browse):**
CanWasher, Demo Filler, Filler_820, Filler_Rebuilt, HMPS, KS_Line_01, KS_Line_02,
Main_Line, Pouch_Line_01, Pouch_Line_02, POWER, Rebuilt Filler, Ref_Compressor1-3,
Refrigiration, Retorts, SLC_ETH_PRC1, SLC_ETH_PRC2, VOLPAK, Water_Cooling, Water_Treatment

**If tags return StatusBad — diagnose HMPS PLC connection in Kepware:**

```powershell
# Check if HMPS PLC is connected in Kepware (run from dev machine)
cd "d:\PCH01_Production\source\opc_browser"
.\opc_browser.exe -node "ns=2;s=HMPS.HMPS._System" 2>&1 | Select-String "_Error|_NoError|_SecondsInError|_FailedConnection"
```

| System tag | Healthy | Problem |
|---|---|---|
| `_NoError` | `true` | `false` = device in error |
| `_Error` | `false` | `true` = device in error |
| `_FailedConnection` | `false` | `true` = PLC unreachable |
| `_SecondsInError` | `0` | >0 = seconds since last good comms |

> **Known issue (2026-07-02):** HMPS PLC has been offline in Kepware for ~10 hours (`_SecondsInError=37075`). Publisher connects and publishes but all tag reads return StatusBad → empty `tags: {}`. Will recover automatically when Kepware reconnects to the PLC. Also: stale open stoppage in `hmps_production` DB (id=33, opened 2026-03-30) — close it after HMPS PLC comes back online.

---

### HMPS Downtime Tracker (if needed)

```powershell
cd "d:\PCH01_Production\source\downtime_tracker"
.\downtime_tracker_hmps.exe -config hmps_config.json
```

- Subscribes to `plc.HMPS`
- PostgreSQL DB: `hmps_production` on `10.109.10.8`
- API port: `:8085`
- Config:  `hmps_config.json` (pass explicitly with `-config` flag)
- Fault map: `config/HMPS_category_mapping.csv`

> **Live server instance:** `HMPS_DowntimeTracker` is running on the server at `http://10.109.10.8:8085`. Do **not** start a local instance while the server service is running — both would subscribe to `plc.HMPS` and write duplicate events to `hmps_production`. Swap the binary on the server during a maintenance window only.

---

### Filler Rebuilt Publisher (if needed)

```powershell
& "d:\PCH01_Production\source\filler_rebuilt_publisher\filler_rebuilt_publisher.exe" `
  -tags "d:\PCH01_Production\source\filler_rebuilt_publisher\config\tags.csv"
```

- OPC UA: `opc.tcp://10.109.10.8:49320` (KEPServer, channel `Filler_Rebuilt`, device `Device1`)
- NATS:   `nats://10.109.10.8:4222`
- Topic:  `plc.FillerRebuilt`
- Tags:   `config/tags.csv` (33 enabled tags)
- OPC UA node root: `ns=2;s=Filler_Rebuilt.Device1.Global`

> **Note:** Use `-tags` with an absolute path when running from outside the publisher directory. NSSM on the server sets `AppDirectory` so the relative path works there.

> **Shared chassis:** `Filler_Rebuilt.Device1` hosts both `SEQ_FillerRebuilt` AND `SEQ_Filler820` — both fillers run on the same CompactLogix controller. The Filler_820 publisher reads through the `Filler_820` channel; no conflict.

---

### Filler Rebuilt Monitor + Dashboard

Subscribes to `plc.FillerRebuilt`, tracks shift state, records downtime events in PostgreSQL (`filler_rebuilt_production`), and serves the web dashboard.

```powershell
& "d:\PCH01_Production\source\filler_rebuilt_monitor\filler_rebuilt_monitor.exe" `
  -config "d:\PCH01_Production\source\filler_rebuilt_monitor\config\config.json"
```

- NATS:      `nats://10.109.10.8:4222`
- PostgreSQL: `host=10.109.10.8 port=5432 user=postgres dbname=filler_rebuilt_production`
- API port:  `:8087`
- Shifts:    DAY 07:00–19:00 / NIGHT 19:00–07:00 (Africa/Johannesburg)

**Dashboard:** http://localhost:8087  
**Health:**    http://localhost:8087/health  
**Live API:**  http://localhost:8087/api/frb/live

**State machine:** identical to Filler_820 — uses `SEQ_FillerRebuilt.*` and `FREBUILT_EM.*` PackML tags.

**Plant Dashboard proxy key:** `frb` → `/proxy/frb/api/frb/*`

> **Fault codes:** `config/fault_codes.csv` was seeded from Filler_820's CSV as a starting point. SEQ fault codes 60+ are machine-specific — update from observed faults or by exporting the `SEQ_FillerRebuilt` routine L5X.

---

## Quick Checks

```powershell
# Is NATS reachable?
Test-NetConnection 10.109.10.8 -Port 4222

# Is PostgreSQL reachable?
Test-NetConnection 10.109.10.8 -Port 5432

# Is Filler 820 monitor up?
Invoke-WebRequest http://localhost:8086/health -UseBasicParsing | Select-Object StatusCode, Content

# Is Filler Rebuilt monitor up?
Invoke-WebRequest http://localhost:8087/health -UseBasicParsing | Select-Object StatusCode, Content

# Is Plant Dashboard up?
Invoke-WebRequest http://localhost:8090/api/status -UseBasicParsing | Select-Object -Expand Content

# Does the filler820_production DB exist on the server?
# Run in pgAdmin or psql: \l
```

---

## Filler 820 Monitor — Live API Fields (2026-07-01)

`GET http://localhost:8086/api/filler820/live` returns:

| Field | Type | Notes |
|---|---|---|
| `seq_run/stopped/held/holding/ready/…` | bool | PackML state booleans |
| `seq_st_code` | int | PackML numeric state (50=RUN, 60=HELD, 80=STOPPED, 100=IDLE) |
| `seq_step` | int | Sequencer step number (0=Idle, 10-40=Starting, 3000-3010=Holding, etc.) |
| `seq_fault_code` | int | SEQ fault code (0=none) |
| `em_step` | int | EM module step (0=inactive) |
| `em_fault_code` | int | EM fault code |
| `em_automan` | bool | true=AUTO, false=MANUAL |
| `build_back_en` | bool | Downstream accumulation active |
| `build_back_acc_ms` | int | Build-back timer accumulated ms |
| `can_production_cnt` | int | Production counter (resets on shift start) |
| `can_total_cnt` | int | Lifetime total counter |
| `cans_per_min` | int | Live rate |
| `recipe_type_id` | int | Active recipe integer ID from PLC |
| `recipe_name` | string | Recipe name string (empty if not loaded or path wrong) |
| `at` | string | ISO timestamp of last message |

**SEQ Step reference (from L5X SEQ_F820, exported 2026-06-24):**

| Step | Description |
|---|---|
| 0 | Idle — awaiting START |
| 10 | Starting — enable infeed conveyor (MOT11019) |
| 20 | Starting — enable main drive (MOT11018) + MOT11026 |
| 30 | Starting — open filling valve (VY11022) |
| 40+ | Running |
| 3000 | Holding — de-energise drives |
| 3010 | Holding complete |
| 4000 | Restarting — resume from held |
| 4010 | Restarting complete |
| 5000 | Stopping — de-energise drives |
| 5010 | Stopping complete |
| 6000 | Aborting — set safe state |
| 6010 | Aborting complete |

**Time distribution fix (2026-07-01):** Prior to this date, the monitor's state time accumulation used overlapping `if` blocks, causing `heldSeconds`, `stoppedSeconds`, `buildBackSeconds`, and `faultSeconds` to increment simultaneously. This inflated totals by ~1.6×. Fixed in source and binary: now uses an exclusive `switch` (priority: fault > held > build-back > running > stopped). Any shift data before this fix will have inflated counters.

---

## Fault Code Management

Fault descriptions are stored in `source\filler820_monitor\config\fault_codes.csv`.  
**Current state: 48 entries** — all SEQ codes (60-65), all EM codes (1-40), plus observed codes 41 and 45 as placeholders.

The monitor also has **built-in fallback descriptions** for every stop-reason category (no CSV edit needed):

| Stop Reason | Built-in description |
|---|---|
| `HELD` | Machine paused mid-cycle — new device fault/alarm, or operator Hold. Press RESTART once fault cleared. |
| `BUILD_BACK` | Downstream accumulation full — filler paused waiting for downstream conveyor to clear. |
| `STOPPED` | Machine stopped — operator Stop command from HMI or SCADA. |
| `ESTOP` | Emergency stop activated — ZSI11010 (820 E-STOP) circuit active. Release all E-stops then Reset. |
| `INTERLOCK` | Interlock active — safety gate or process interlock preventing run. |
| `ABORTED` | Machine aborted — critical fault during operation. Reset to IDLE before restart. |

**CSV format:**
```
# Lines starting with # are comments
code,description
60,E-Stop activated — ZSI11010 (820 E-STOP) circuit is ON.
61,VFD fault — MOT11018 (infeed/main drive VFD) FLT_Gen active. Check VFD display.
```

**To add/update a code without restarting the service (in-memory only):**
```powershell
Invoke-WebRequest http://localhost:8086/api/filler820/fault-codes `
  -Method POST `
  -Body '{"code":41,"description":"Infeed jam — check can gate at position 3"}' `
  -ContentType 'application/json' | Select-Object Content
```

> Edit the CSV **and** restart the service to persist permanently.
> On restart, the monitor automatically **backfills** any historical downtime events that still have a NULL description using the updated CSV + built-in fallbacks.

**To view all current codes:**
```powershell
Invoke-WebRequest http://localhost:8086/api/filler820/fault-codes | Select-Object Content
```

**To identify unknown codes 41 and 45:** Export the `F820_EM` routine from Studio 5000 as an L5X file and share it — the MOV instructions will reveal the exact fault meanings.

---

## Machine State Reference

These are the PackML-based states reported by the Filler 820 SEQ controller (`SEQ_Filler820`).

| Dashboard state | SEQ ST_Code | Cause | Action |
|---|---|---|---|
| **IDLE** | 100 (ST_READY) | PLC startup/restart, or RESET command after STOPPED/DONE/ABORTED. Step=0. | Press START when ready to run. |
| **RUNNING** | 50 (ST_RUN) | Machine is executing normally. | — |
| **HOLDING** | 20 (transitioning) | New fault detected while running (`New_Phase_Fault`), device alarm, or operator Hold. | Wait for transition to HELD. |
| **HELD** | 60 (ST_HELD) | Hold complete — machine paused mid-cycle waiting for restart. | Clear fault, then press **RESTART** on HMI (resumes without full re-start). |
| **BUILD_BACK** | — | `BUILD_BACK.EN=true` — downstream conveyor/accumulation is full; filler paused. Timer PRE=1s. If downstream clears in <1s: resumes automatically (no fault). If >1s: fault code **65** raised → machine enters HELD. | Wait for downstream to clear, or investigate downstream blockage. |
| **STOPPED** | 80 (ST_STOPPED) | Operator Stop command from HMI/SCADA. | Press START to resume. |
| **ESTOP** | — | `ZSI11010.ON` (820 E-STOP circuit) active. | Locate and release all E-stop buttons. Reset to IDLE. |
| **INTERLOCK** | — | Safety gate or process interlock condition preventing run. | Check all safety gate contacts and interlock inputs. |
| **FAULT** | — | `FLT_GEN` or `EM_ST_FLT` active. Check SEQ/EM fault code column. | See fault code table in dashboard Fault Codes tab. |
| **ABORTED** | 90 (ST_ABRTD) | E-stop or critical fault during operation. Full stop. | Reset to IDLE before attempting restart. |

**HELD vs FAULT distinction:** When a new fault code fires while running, the machine goes to HELD (not FAULT). The badge shows `HELD` but the fault code and description will be populated. FAULT badge appears only when `FLT_GEN` is actively set.

**BUILD_BACK source:** The `BUILD_BACK` TON timer is enabled by a condition in the main PLC routine (not in the exported SEQ_F820.L5X). To identify the exact trigger, export the main program routine from Studio 5000.

---

## Shift Reports

Reports are written automatically at each shift boundary (07:00 and 19:00 SAST) to:
```
source\filler820_monitor\reports\YYYY-MM-DD_DAY.txt
source\filler820_monitor\reports\YYYY-MM-DD_NIGHT.txt
```

View the last completed shift report:
```powershell
Get-ChildItem "d:\PCH01_Production\source\filler820_monitor\reports" | Sort-Object LastWriteTime -Descending | Select-Object -First 3
```

---

## Server Services (existing, via NSSM)

These are already running on the server — do not restart unless needed.

```powershell
# Status of all PCH01 services (run on server via RDP or Enter-PSSession)
Get-Service PCH01_PLCMonitor_v2, PCH01_ProductionMonitor_v2, PCH01_ReportingAPI_v2, PCH01_DowntimeTracker_v2

# Quick NSSM status check (run on server)
nssm status PCH01_PLCMonitor_v2
nssm status PCH01_ProductionMonitor_v2
nssm status PCH01_ReportingAPI_v2
nssm status PCH01_DowntimeTracker_v2
nssm status HMPS_DowntimeTracker

# Server-side logs (tail via RDP)
Get-Content "D:\Services\plc_monitor\logs\service_stderr.log" -Tail 30 -Wait
Get-Content "D:\Services\production_monitor\logs\service_stderr.log" -Tail 30 -Wait
```

**Server endpoints:**
- Production Monitor API:  `http://10.109.10.8:8082`
- Downtime Tracker API:    `http://10.109.10.8:8083`
- Reporting API:           `http://10.109.10.8:8084`
- Filler820 Dashboard:     `http://10.109.10.8:8086` *(after deployment)*

---

## Filler 820 — Server Deployment Steps

Follow this procedure to deploy the Filler 820 services to the production server as NSSM-managed Windows services. Do this once; after that the services auto-start with the server.

### Step 1 — Create PostgreSQL database

Connect to PostgreSQL on the server (pgAdmin or psql) and run:

```sql
CREATE DATABASE filler820_production;
GRANT ALL ON DATABASE filler820_production TO postgres;
```

> The tables (`shift_summaries`, `downtime_events`) are created automatically by the monitor on first start.

---

### Step 2 — Copy publisher files

From this dev machine, copy to the server share:

```powershell
# Adjust \\10.109.10.8\d$ to the actual admin share path
$pub = "\\10.109.10.8\d$\Services\filler820_publisher"

New-Item -ItemType Directory -Force -Path "$pub\config" | Out-Null
New-Item -ItemType Directory -Force -Path "$pub\logs"   | Out-Null

Copy-Item "d:\PCH01_Production\source\filler820_publisher\filler820_publisher.exe" "$pub\"
Copy-Item "d:\PCH01_Production\source\filler820_publisher\config\tags.csv"         "$pub\config\"
```

---

### Step 3 — Copy monitor files

```powershell
$mon = "\\10.109.10.8\d$\Services\filler820_monitor"

New-Item -ItemType Directory -Force -Path "$mon\config"  | Out-Null
New-Item -ItemType Directory -Force -Path "$mon\logs"    | Out-Null
New-Item -ItemType Directory -Force -Path "$mon\web"     | Out-Null
New-Item -ItemType Directory -Force -Path "$mon\reports" | Out-Null

Copy-Item "d:\PCH01_Production\source\filler820_monitor\filler820_monitor.exe"        "$mon\"
Copy-Item "d:\PCH01_Production\source\filler820_monitor\config\config.json"           "$mon\config\"
Copy-Item "d:\PCH01_Production\source\filler820_monitor\config\fault_codes.csv"       "$mon\config\"
Copy-Item "d:\PCH01_Production\source\filler820_monitor\web\index.html"               "$mon\web\"
```

---

### Step 4 — Run the NSSM install script on the server

Open an **Administrator** PowerShell on the server (via RDP or Enter-PSSession) and run:

```powershell
cd "D:\Services"   # or wherever you place the script

# Option A — copy the script first, then run it:
Copy-Item "\\<dev-pc>\d$\PCH01_Production\scripts\install_filler820_services.ps1" "D:\"
powershell -ExecutionPolicy Bypass -File "D:\install_filler820_services.ps1"

# Option B — run directly from dev machine share (if admin share accessible from server):
powershell -ExecutionPolicy Bypass -File "\\<dev-pc>\d$\PCH01_Production\scripts\install_filler820_services.ps1"
```

The script will:
- Verify both executables exist
- Install `Filler820_Publisher` and `Filler820_Monitor` as auto-start NSSM services
- Set up log rotation (append mode)
- Start both services and show their status

---

### Step 5 — Verify

```powershell
# Service status (run on server)
Get-Service Filler820_Publisher, Filler820_Monitor

# Dashboard health
Invoke-WebRequest http://10.109.10.8:8086/health -UseBasicParsing

# Tail monitor log for startup errors
Get-Content "D:\Services\filler820_monitor\logs\service_stderr.log" -Tail 40 -Wait

# Check a shift was opened in PostgreSQL (run in pgAdmin)
# SELECT * FROM shift_summaries ORDER BY started_at DESC LIMIT 5;
```

---

### Step 6 — Firewall (if dashboard is blocked)

If port 8086 is not reachable from other machines on the network, add a firewall rule on the server:

```powershell
New-NetFirewallRule -DisplayName "Filler820 Monitor Dashboard" `
  -Direction Inbound -Protocol TCP -LocalPort 8086 -Action Allow
```

---

### Step 7 — Update fault_codes.csv after observing faults

The CSV is already populated with **48 entries** (SEQ codes 60-65, EM codes 1-40, plus observed codes 41 and 45 as placeholders). To update after identifying unknown codes:

1. Edit `D:\Services\filler820_monitor\config\fault_codes.csv`
2. Restart the service: `nssm restart Filler820_Monitor`

On restart the monitor will:
- Load the updated CSV entries into memory
- Automatically **backfill** any historical `downtime_events` rows that have a NULL `fault_description` using the new descriptions

To identify codes 41 and 45: export the `F820_EM` routine from Studio 5000 as an L5X file.

> Built-in fallback descriptions (HELD, BUILD_BACK, STOPPED, ESTOP, INTERLOCK, ABORTED) are compiled into the service — no CSV entry needed for those.

---

## Build Commands (rebuild after source changes)

```powershell
# Filler 820 Publisher
cd "d:\PCH01_Production\source\filler820_publisher"
$env:GOOS="windows"; $env:GOARCH="amd64"
go build -ldflags="-s -w" -o filler820_publisher.exe .

# Filler 820 Monitor
cd "d:\PCH01_Production\source\filler820_monitor"
$env:GOOS="windows"; $env:GOARCH="amd64"
go build -ldflags="-s -w" -o filler820_monitor.exe .

# Filler Rebuilt Publisher
cd "d:\PCH01_Production\source\filler_rebuilt_publisher"
$env:GOOS="windows"; $env:GOARCH="amd64"
go build -ldflags="-s -w" -o filler_rebuilt_publisher.exe .

# Filler Rebuilt Monitor
cd "d:\PCH01_Production\source\filler_rebuilt_monitor"
$env:GOOS="windows"; $env:GOARCH="amd64"
go build -ldflags="-s -w" -o filler_rebuilt_monitor.exe .
```

After rebuilding, stop the service on the server, copy the new exe, and restart:

```powershell
# On the server (Administrator PowerShell)
nssm stop Filler820_Monitor
Copy-Item "\\<dev-pc>\d$\PCH01_Production\source\filler820_monitor\filler820_monitor.exe" "D:\Services\filler820_monitor\"
nssm start Filler820_Monitor
```
