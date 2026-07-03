# Device Onboarding Blueprint
## Adding a New Machine to the Production Monitoring System

**Version:** 1.0  
**Based on:** Filler_820 implementation (2026-06-23)  
**System:** PCH01 Production Monitoring — Windows Server 2016 @ 10.109.10.8  

---

## Overview

This blueprint captures the exact procedure for onboarding any new PLC/machine into the monitoring system. Every device follows the same two-service pattern:

```
PLC (EtherNet/IP or OPC UA)
    ↓  TopServer 6 OPC UA gateway  (opc.tcp://10.109.10.8:49320)
    ↓
[DEVICE]_publisher   ← polls OPC UA every 1 s, publishes JSON to NATS
    ↓  NATS  (nats://10.109.10.8:4222)
    ↓
[DEVICE]_monitor     ← subscribes NATS, tracks shift state, writes to PostgreSQL, REST API
    ↓
PostgreSQL 15  (10.109.10.8:5432)  db: [device]_production
```

**Completed implementations to reference:**

| Device | Publisher | Monitor | DB | Port | NATS topic |
|---|---|---|---|---|---|
| HMPS Line | `hmps_publisher` | `hmps_downtime_tracker` | `hmps_production` | — | `plc.HMPS` |
| Filler 820 | `filler820_publisher` | `filler820_monitor` | `filler820_production` | 8086 | `plc.Filler820` |
| Filler Rebuilt | `filler_rebuilt_publisher` | `filler_rebuilt_monitor` | `filler_rebuilt_production` | 8087 | `plc.FillerRebuilt` |

---

## Prerequisites Checklist

Before writing a single line of code:

- [ ] PLC is reachable from the server (ping PLC IP from `10.109.10.8`)
- [ ] TopServer 6 has a channel and device configured for the PLC
- [ ] OPC UA endpoint is accessible: `opc.tcp://10.109.10.8:49320`
- [ ] You have exported the tag list from TopServer as a CSV (`File → Export → Tags`)
- [ ] NATS is running on the server (`nssm status NATS` or test port 4222)
- [ ] PostgreSQL 15 is running (`nssm status postgresql-x64-15` or test port 5432)
- [ ] You know the `postgres` user password
- [ ] Assigned port for the new monitor API (see Port Register below)
- [ ] Go toolchain installed on dev machine (`go version`)

---

## Step 1 — Analyse the Tag Export CSV

The TopServer tag export gives you every tag the OPC UA server exposes. This CSV is your raw material.

### CSV format (TopServer export)
```
"Tag Name","Address",DataType,RespectDataType,ClientAccess,ScanRate,...
"SEQ_Filler820.ST_RUN","SEQ_FILLER820.ST_RUN",Boolean,1,R/W,100,...
```

- **Column 1 (Tag Name)** → used in OPC UA node path: `ns=2;s=[Channel].[Device].Global.[Tag Name]`
- **Column 2 (Address)** → PLC tag address (for reference only, not used in code)
- **Column 3 (DataType)** → `Boolean`, `Long`, `Short`, `Float`, `String`

### OPC UA node ID pattern
```
ns=2;s=[TopServerChannel].[DeviceName].Global.[TagName]
```
Examples:
```
ns=2;s=Filler_820.Device1.Global.SEQ_Filler820.ST_RUN
ns=2;s=HMPS.HMPS.Global.Cycle_Running
```
Confirm the exact channel and device names in TopServer → Channel Properties.

### Tag selection strategy

Prioritise tags in this order:

**1. Machine state (mandatory)**  
Look for a PackML/Rockwell Sequencer block (`SEQ_[MachineName].*`). These are the authoritative state signals:

| Tag pattern | Meaning |
|---|---|
| `SEQ_xxx.ST_RUN` | **Running** — primary run signal |
| `SEQ_xxx.ST_STOPPED` | Stopped |
| `SEQ_xxx.ST_HELD` | Held/paused |
| `SEQ_xxx.ST_HOLDING` | Transitioning to held |
| `SEQ_xxx.ST_READY` | Idle/ready |
| `SEQ_xxx.ST_STOPPING` | Transitioning to stopped |
| `SEQ_xxx.ST_ABORTING` / `ST_ABRTD` | Aborting / Aborted |
| `SEQ_xxx.FLT_GEN` | General fault |
| `SEQ_xxx.EStop` | E-stop |
| `SEQ_xxx.Interlock` | Interlock |
| `SEQ_xxx.Alarm` | Alarm |
| `SEQ_xxx.ST_Code` | Numeric state code |
| `SEQ_xxx.STATUS` | Full status word (Long) |
| `SEQ_xxx.FAULT_Code` | Fault code |

If no `SEQ_` block exists, look for an Equipment Module (`[Name]_EM.*`):
- `EM.STATUS` (Long) — primary state word  
- `EM.ST_FLT`, `EM.ST_HELD`, `EM.ST_CODE`

**2. Production counters (mandatory)**
- Total/lifetime counter — used for shift delta calculation (never resets)
- Session/production counter — resets daily or per batch
- Rate tag (units per minute)

**3. Accumulation/build-back signals (if applicable)**
- A timer structure (`BUILD_BACK.EN`, `BUILD_BACK.ACC`) indicates the machine pauses for downstream

**4. Recipe/product identity (optional)**
- Any `RECIPE`, `TypeID`, `CURRENT_PRODUCT` tag

**5. Skip these — they are command inputs, not status outputs:**
- `CMD_OPER`, `CMD_START`, `CMD_STOP`, `CMD_HOLD` — these write to the PLC. Read them for monitoring only if specifically needed.
- `CMD_Search.*`, `CTL[n]` arrays — internal AOI structures, not useful for monitoring.

---

## Step 2 — Browse Live Tags with opc_browser

Before committing to a tags list, verify node IDs are correct against the live OPC UA server:

```powershell
# Build the browser (one-time)
cd d:\PCH01_Production\source\opc_browser
go build -o opc_browser.exe .

# Browse the new device's Global tag group
.\opc_browser.exe -endpoint "opc.tcp://10.109.10.8:49320" -node "ns=2;s=[Channel].[Device].Global"

# Filter for a specific sub-folder
.\opc_browser.exe -node "ns=2;s=[Channel].[Device].Global.SEQ_[MachineName]" -filter "ST_"
```

This confirms:
- The node path is correct
- Tag names match the CSV (sometimes TopServer normalises capitalisation)
- The tag has a readable value (not BadNodeId)

---

## Step 3 — Create the Publisher

### Directory structure
```
source/[device]_publisher/
    main.go
    go.mod
    go.sum          ← copy from hmps_publisher (same dependency versions)
    config/
        tags.csv
```

### tags.csv format
```csv
tag_name,node_id,data_type,enabled,description
# ─── Section heading ─────────────────────────────────────────────────────────
SEQ_RUN,ns=2;s=[Channel].[Device].Global.SEQ_[Machine].ST_RUN,Boolean,true,Machine running state
SEQ_STOPPED,ns=2;s=[Channel].[Device].Global.SEQ_[Machine].ST_STOPPED,Boolean,true,Stopped
...
```

Rules:
- Lines starting with `#` are comments (skipped by the CSV reader)
- `enabled=false` tags are loaded into the file but not polled — useful for tags you want to add later
- `tag_name` is the key used in NATS JSON and in the monitor's `decodeSnapshot()` function
- Keep tag names UPPER_SNAKE_CASE

### main.go — copy from hmps_publisher, change 3 things

```bash
cp -r source/hmps_publisher source/[device]_publisher
```

Edit `main.go`, change only the defaults:

```go
// Line ~50 — change these three flag defaults:
endpoint := flag.String("endpoint", "opc.tcp://10.109.10.8:49320", "...")   // same
natsURL  := flag.String("nats",     "nats://10.109.10.8:4222",     "...")   // same
topic    := flag.String("topic",    "plc.[DeviceName]",             "...")   // ← change this
```

Log line:
```go
log.Printf("[Device] Publisher starting")  // ← change label
```

### go.mod — change module name only
```
module [device]_publisher

go 1.26.4

require (
    github.com/gopcua/opcua v0.9.0
    github.com/nats-io/nats.go v1.52.0
    ...
)
```

### Build and quick test
```powershell
cd source/[device]_publisher
go build -o [device]_publisher.exe .
.\[device]_publisher.exe   # should log "Loaded N enabled tags", "Connected to NATS", "Connected to OPC UA"
```

If tags come back with `Quality: Bad` — re-check the node ID in `tags.csv`.

---

## Step 4 — Create the Monitor

### Directory structure
```
source/[device]_monitor/
    main.go
    go.mod
    go.sum
    [device]_monitor.exe
    logs/
    config/
        config.json
```

### config/config.json
```json
{
    "nats_url":         "nats://10.109.10.8:4222",
    "nats_topic":       "plc.[DeviceName]",
    "postgres_dsn":     "host=10.109.10.8 port=5432 user=postgres password=CHANGE_ME dbname=[device]_production sslmode=disable",
    "api_port":         ":[PORT]",
    "day_shift_start":  "07:00",
    "night_shift_start":"19:00",
    "timezone":         "Africa/Johannesburg"
}
```

### main.go — copy from filler820_monitor, change 4 things

```bash
cp -r source/filler820_monitor source/[device]_monitor
```

Search and replace throughout `main.go`:

| Find | Replace with |
|---|---|
| `plc.Filler820` | `plc.[DeviceName]` |
| `/api/filler820/` | `/api/[device]/` |
| `Filler820 Monitor` | `[Device] Monitor` |
| `filler820_production` | `[device]_production` |

### Adapt decodeSnapshot()

This is the only function that is device-specific. Map your `tags.csv` tag names to the `PlcSnapshot` struct fields:

```go
func decodeSnapshot(msg *NATSMessage) *PlcSnapshot {
    t := msg.Tags
    return &PlcSnapshot{
        At:          msg.Timestamp,
        SeqRun:      boolVal(t, "SEQ_RUN"),       // must match tag_name in tags.csv exactly
        SeqStopped:  boolVal(t, "SEQ_STOPPED"),
        SeqHeld:     boolVal(t, "SEQ_HELD"),
        // ... add/remove fields to match your tag list
        CanTotalCnt: intVal(t, "CAN_TOTAL_COUNT"), // or YOUR counter tag name
        CansPerMin:  intVal(t, "CANS_PER_MIN"),
    }
}
```

If the machine has different state signals (e.g., no `SEQ_*` block), adjust `PlcSnapshot` fields and `stopReason()` accordingly.

### go.mod — change module name only
```
module [device]_monitor
```

### Build
```powershell
cd source/[device]_monitor
go get github.com/lib/pq@v1.10.9   # only needed first time
go build -o [device]_monitor.exe .
```

---

## Step 5 — Create the PostgreSQL Database

Run in pgAdmin Query Tool (connected to server `10.109.10.8`, database `postgres`):

```sql
CREATE DATABASE [device]_production
    OWNER postgres
    ENCODING 'UTF8'
    LC_COLLATE 'English_United States.1252'
    LC_CTYPE   'English_United States.1252';
```

The monitor creates its own tables (`shift_summaries`, `downtime_events`) on first startup via `initDB()`. No manual table creation needed.

**Verify tables after first monitor run:**
```sql
\c [device]_production
\dt
SELECT * FROM shift_summaries;
SELECT * FROM downtime_events;
```

---

## Step 6 — Local Testing Procedure

Run everything from dev machine, connecting to remote NATS and PostgreSQL on the server.

**Port connectivity check (run once):**
```powershell
Test-NetConnection 10.109.10.8 -Port 4222   # NATS
Test-NetConnection 10.109.10.8 -Port 5432   # PostgreSQL
Test-NetConnection 10.109.10.8 -Port 49320  # OPC UA / TopServer
```

**Terminal 1 — publisher:**
```powershell
cd source/[device]_publisher
.\[device]_publisher.exe
# Expected: "Loaded N enabled tags", "Connected to OPC UA", "Publishing to NATS..."
```

**Terminal 2 — monitor:**
```powershell
cd source/[device]_monitor
.\[device]_monitor.exe
# Expected: "PostgreSQL connected", "Subscribed to NATS topic", "Shift opened: YYYY-MM-DD DAY id=1"
```

**Terminal 3 — API verification:**
```powershell
# Live PLC values (arriving every second)
Invoke-RestMethod http://localhost:[PORT]/api/[device]/live | ConvertTo-Json

# Current shift accumulators
Invoke-RestMethod http://localhost:[PORT]/api/[device]/shifts/current | ConvertTo-Json

# Any downtime events so far
Invoke-RestMethod http://localhost:[PORT]/api/[device]/downtime/recent | ConvertTo-Json

# Health check
Invoke-RestMethod http://localhost:[PORT]/health
```

### What to verify before calling it done

- [ ] `/live` returns real tag values (not all zeros, quality is "Good")
- [ ] `seq_run` reflects actual machine state (verify against physical machine or HMI)
- [ ] `shifts/current` shows accumulating `running_seconds` or `stopped_seconds`
- [ ] `stoppage_count` increments when machine stops and restarts
- [ ] A downtime event appears in `downtime/recent` after a stop+start cycle
- [ ] The shift boundary fires correctly at 07:00 and 19:00 SAST (test by temporarily setting `day_shift_start` to a few minutes from now)
- [ ] After service restart, the shift resumes (`resumed=true` in log, accumulators continue from where they left off)
- [ ] pgAdmin shows rows in `shift_summaries` and `downtime_events`

---

## Step 7 — Deploy to Production Server

### Copy files to server

```powershell
# Create service directory on server (adjust UNC path)
$dest = "\\10.109.10.8\d$\Services\[device]"
New-Item -ItemType Directory $dest -Force
New-Item -ItemType Directory "$dest\config" -Force
New-Item -ItemType Directory "$dest\logs" -Force

# Copy executables and config
Copy-Item "source\[device]_publisher\[device]_publisher.exe" "$dest\"
Copy-Item "source\[device]_publisher\config\tags.csv"        "$dest\config\"
Copy-Item "source\[device]_monitor\[device]_monitor.exe"     "$dest\"
Copy-Item "source\[device]_monitor\config\config.json"        "$dest\config\"
```

### Install as NSSM services (run on server or via remote PS)

```powershell
$nssm = "C:\nssm\nssm.exe"   # adjust path to nssm on server
$base = "D:\Services\[device]"

# Publisher service
& $nssm install [Device]_Publisher "$base\[device]_publisher.exe"
& $nssm set     [Device]_Publisher AppDirectory "$base"
& $nssm set     [Device]_Publisher AppStdout    "$base\logs\publisher_stdout.log"
& $nssm set     [Device]_Publisher AppStderr    "$base\logs\publisher_stderr.log"
& $nssm set     [Device]_Publisher AppRotateFiles 1
& $nssm set     [Device]_Publisher AppRotateBytes 10485760
& $nssm set     [Device]_Publisher Start SERVICE_AUTO_START
& $nssm set     [Device]_Publisher ObjectName   LocalSystem

# Monitor service
& $nssm install [Device]_Monitor "$base\[device]_monitor.exe"
& $nssm set     [Device]_Monitor AppDirectory "$base"
& $nssm set     [Device]_Monitor AppStdout    "$base\logs\monitor_stdout.log"
& $nssm set     [Device]_Monitor AppStderr    "$base\logs\monitor_stderr.log"
& $nssm set     [Device]_Monitor AppRotateFiles 1
& $nssm set     [Device]_Monitor AppRotateBytes 10485760
& $nssm set     [Device]_Monitor Start SERVICE_AUTO_START
& $nssm set     [Device]_Monitor ObjectName   LocalSystem
& $nssm set     [Device]_Monitor DependOnService [Device]_Publisher

# Start both
& $nssm start [Device]_Publisher
Start-Sleep -Seconds 3
& $nssm start [Device]_Monitor
```

### Verify on server
```powershell
# Check service status
Get-Service [Device]_Publisher, [Device]_Monitor

# Tail the logs
Get-Content "D:\Services\[device]\logs\monitor_stdout.log" -Tail 30
```

---

## Port Register

Track assigned API ports here to avoid conflicts:

| Port | Service | Device |
|---|---|---|
| 8082 | PCH01_ProductionMonitor_v2 | PCH01 |
| 8083 | PCH01_DowntimeTracker_v2 | PCH01 VP1/VP2 |
| 8084 | PCH01_ReportingAPI_v2 | PCH01 unified |
| 8085 | *(reserved)* | — |
| 8086 | filler820_monitor | Filler 820 |
| 8087 | *(next available)* | — |

---

## Naming Conventions

| Element | Pattern | Example |
|---|---|---|
| Source folder | `source/[device]_publisher` | `source/filler820_publisher` |
| Source folder | `source/[device]_monitor` | `source/filler820_monitor` |
| Services folder | `Services/[device]` | `Services/filler820` |
| Go module name | `[device]_publisher` | `filler820_publisher` |
| NATS topic | `plc.[DeviceName]` | `plc.Filler820` |
| PostgreSQL DB | `[device]_production` | `filler820_production` |
| NSSM service | `[Device]_Publisher` | `Filler820_Publisher` |
| NSSM service | `[Device]_Monitor` | `Filler820_Monitor` |
| REST base path | `/api/[device]/` | `/api/filler820/` |
| tag_name prefix (SEQ) | `SEQ_` + standard name | `SEQ_RUN`, `SEQ_HELD` |
| tag_name prefix (EM) | `EM_` + field | `EM_STATUS`, `EM_FAULT_CODE` |

Keep `[device]` all-lowercase-no-spaces. Keep `[DeviceName]` in PascalCase for NATS topics and NSSM service names.

---

## REST API Endpoints (Standard Set)

Every monitor exposes the same set of endpoints. Replace `[device]` with the device name:

| Endpoint | Returns |
|---|---|
| `GET /health` | `ok` — liveness check |
| `GET /api/[device]/live` | Latest decoded PLC snapshot (all tag values) |
| `GET /api/[device]/shifts` | Last 20 completed + current shifts |
| `GET /api/[device]/shifts/current` | Current in-progress shift accumulators |
| `GET /api/[device]/downtime/current` | Active downtime event (if any) |
| `GET /api/[device]/downtime/recent` | Last 50 downtime events |

---

## Database Schema (Standard)

Created automatically by `initDB()` on first monitor startup.

```sql
-- One row per completed or in-progress shift
CREATE TABLE shift_summaries (
    id                 SERIAL PRIMARY KEY,
    shift_date         DATE        NOT NULL,
    shift_type         VARCHAR(5)  NOT NULL,   -- 'DAY' or 'NIGHT'
    started_at         TIMESTAMPTZ NOT NULL,
    ended_at           TIMESTAMPTZ,            -- NULL = in progress
    cans_start         BIGINT,                 -- counter snapshot at shift open
    cans_end           BIGINT,                 -- counter snapshot at shift close
    cans_produced      BIGINT,                 -- cans_end - cans_start
    running_seconds    INT NOT NULL DEFAULT 0,
    stopped_seconds    INT NOT NULL DEFAULT 0,
    held_seconds       INT NOT NULL DEFAULT 0,
    build_back_seconds INT NOT NULL DEFAULT 0,
    fault_seconds      INT NOT NULL DEFAULT 0,
    stoppage_count     INT NOT NULL DEFAULT 0,
    recipe_type_id     SMALLINT,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(shift_date, shift_type)
);

-- One row per individual stoppage event
CREATE TABLE downtime_events (
    id               SERIAL PRIMARY KEY,
    shift_id         INT REFERENCES shift_summaries(id),
    started_at       TIMESTAMPTZ NOT NULL,
    ended_at         TIMESTAMPTZ,            -- NULL = ongoing
    duration_seconds INT,                    -- NULL = ongoing
    stop_reason      VARCHAR(20),            -- STOPPED|HELD|FAULT|ESTOP|INTERLOCK|BUILD_BACK|ABORTED|UNKNOWN
    seq_fault_code   SMALLINT,
    em_fault_code    SMALLINT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

---

## Troubleshooting

| Symptom | Likely cause | Fix |
|---|---|---|
| Publisher: `Failed to load tags` | Wrong path to `tags.csv` | Check `AppDirectory` in NSSM matches where `config/` folder is |
| Publisher: tags quality `Bad` | Wrong OPC UA node ID | Use `opc_browser.exe` to verify the exact node path; check TopServer channel/device names |
| Publisher: `Connect: connection refused` | OPC UA port blocked or TopServer not running | Check TopServer service; test port 49320 |
| Monitor: `db.Ping: connection refused` | PostgreSQL not reachable or wrong password | Test port 5432; verify DSN password |
| Monitor: `Shift opened` but wrong time | Server timezone ≠ `Africa/Johannesburg` | Confirm `timezone` in `config.json`; `_ "time/tzdata"` embed handles IANA DB on Windows |
| Monitor: shift opens at wrong boundary | `day_shift_start`/`night_shift_start` wrong | Adjust config.json; times are LOCAL (SAST) |
| Monitor: `stoppage_count` never increments | `SEQ_RUN` tag always false (bad quality) | Check publisher `/live` — is `seq_run` ever `true`? Verify tag node ID |
| Monitor: all seconds in `stopped_seconds` | Machine is in fault/held, never runs | Normal if machine is down; check `fault_seconds` and `held_seconds` |
| Downtime event never closes | Machine went from stopped → held (not → running) | Only a `SEQ_RUN` true transition closes an event; check `stopReason()` logic |
| Monitor: `GET /` returns 404 | `web/` folder not found relative to working dir | Monitor uses `os.Args[0]` directory for `web/` path — ensure `web/` folder is alongside the exe |
| Monitor: `GET /shifts/current` returns `{}` | Unexported struct fields not serialised | Add `MarshalJSON()` method to the shift struct mapping all fields to exported names |
| Fault description shows only a number | No string tag in OPC UA for fault text | Check Studio 5000 ACD for fault code table, or ArchestrA Galaxy object scripts |
| Distribution bar % sum > 100% | `total` denominator only included run+stop | Denominator must include all 5 categories: run+stop+held+buildback+fault |
