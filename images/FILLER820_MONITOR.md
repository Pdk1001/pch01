# Filler_820 Production Monitor — Planning Document

**Started:** 2026-06-22  
**Last Updated:** 2026-06-23  
**Status:** ✅ Implemented — running locally; NSSM deployment to server pending  
**Machine:** Can filler (Filler_820) — CompactLogix 5300  

---

## Machine & Network Details

| Item | Value |
|---|---|
| PLC Model | Allen-Bradley CompactLogix 5300 |
| PLC IP | `10.109.99.127` |
| PLC Port | `44818` (EtherNet/IP) |
| PLC reachable from dev | ✅ Yes (after route added 2026-06-22) |
| Data path | TopServer 6 OPC UA → `opc.tcp://10.109.10.8:49320` |
| OPC node root | `Filler_820.Device1.Global` |
| TopServer channel | `Filler_820` |

---

## Shift Configuration

| Shift | Start | End |
|---|---|---|
| Day | 07:00 | 19:00 |
| Night | 19:00 | 07:00 |

---

## What We Want to Track (Per Shift)

| Metric | Description |
|---|---|
| Running time | Total seconds machine state = Running |
| Stopped / downtime | Total seconds machine stopped (> threshold) |
| Build-back time | Total seconds BUILD_BACK = true |
| Cans produced | Delta of can counter over shift |
| Cans per minute | Live rate tag |
| Shift start/end counts | Snapshot of counter at shift boundary |
| Downtime events | Individual stoppages with start/end time |

---

## Known Tags (from TopServer 6 screenshot — 2026-06-22)

Tags visible in `Filler_820.Device1.Global` browser:

| Tag Name | Data Type | Probable Use |
|---|---|---|
| `AutoMan` | Long | Auto/Manual mode selector |
| `BLOWER` | Boolean | Blower state |
| `BUILD_BACK` | Boolean | ⭐ Build-back / accumulation active |
| `CAN_STOP` | Boolean | ⭐ Machine stopped state (candidate) |
| `CanLog` | Long | Can logging value |
| `CanPerMin` | Long | ⭐ Live cans-per-minute rate |
| `ComponentTypeID` | Long | Recipe/component identifier |
| `Consumed_From` | Long | Feed source selector |
| `DailyCountStarted` | Boolean | Daily count active flag |
| `DailyStartUpTime` | — | Daily startup timestamp |
| `DailyResetTime` | — | Daily reset timestamp |
| `Dummy` | Boolean | Test/dummy bit |
| `Empty_Can_Production_Counter` | Long | ⭐ Can count (shift or session) |
| `Empty_Can_Total_Counter` | Long | ⭐ Accumulated total can count |
| `F820_Product_Counter_Reset` | Boolean | Resets production counter |
| `F820_Total_Counter_Reset` | Boolean | Resets total counter |
| `F820SpeedRef1/2/3` | Float | Speed references |
| `Filler425_ESTOP` | Boolean | E-stop state |
| `Filler820_Bits` | Long | ⭐ Bitmask — may contain Running/Fault bits |
| `FillerREBUILT_Bits` | Long | Rebuilt filler bitmask |
| `GEN_ONE_SHOTS` | Long | One-shot events |
| `InfeedCanCount` | Long | ⭐ Cans present at infeed |
| `InfeedCount` | Long | Infeed counter |
| `InterlockBypass` | Boolean | Interlock bypass active |
| `Jog` | Long | Jog mode |
| `Jog_Bool` | Boolean | Jog active |
| `Last_Batch` | Boolean | Last batch of run |
| `Last_Batch_Trigger_820` | Boolean | Last batch trigger |
| `LID_ADD/CLOSE/OPEN/WAIT` | Boolean | Lid seaming states |
| `Lid_on_Can_Bit` | Boolean | Lid present on can |
| `LogoStart` | Boolean | Start permissive / logo start |
| `CounterStartup` | Long | Counter startup value |
| `CURRENT_RECIPE` | — | Active recipe |

### Sub-folders seen in tree (tags not yet enumerated)
- `CanLogger` — likely logging structure
- `F820_DEVICEIF`, `F820_DIGITAL_OUTPUT`, `F820_EM`, `F820_INPUT` — device I/O
- `Filler_820`, `Filler_REBUILT`, `Filler425` — filler sub-assemblies
- `FILLERS_OUTPUT` — combined filler outputs
- `FREBUILT_DEVICEIF/DIGITAL_OUTPUT/EM/INPUT` — rebuilt filler I/O
- `GLB`, `glbDummyAOI_Analog_OP` — global AOI data
- `Gravy_Area_Lot`, `GravyAreaCheck` — fill area/lot tracking
- `InfeedCans` — infeed can tracking structure
- `LIDD_TIM` — lid timing
- `Local_1_I`, `Local_2_C`, `Local_2_I` — local I/O

---

## ⚠️ Open Questions — Needs Tag List

1. **Running state tag** — No explicit `Running` boolean visible yet.  
   Candidates to investigate:
   - `AutoMan` (Long) — is value 1 = Auto/Running?
   - `Filler820_Bits` — which bit indicates running?
   - Tags inside `F820_EM` or `Filler_820` sub-folder?
   - Any tag named `Run`, `Auto_Run`, `Machine_Running`?

2. **Stopped vs Idle vs Fault** — Are these separate states or one tag?

3. **Counter reset behaviour** — Does `Empty_Can_Production_Counter` reset at shift change, or do we need to snapshot it at 07:00 and 19:00?

4. **BUILD_BACK meaning** — Confirm: is this "accumulation table full, machine paused but not in fault"?

5. **Recipe / product ID** — Is `CURRENT_RECIPE` / `ComponentTypeID` a useful tag for reporting which product was being run?

---

## Planned Architecture

```
TopServer 6 OPC UA (opc.tcp://10.109.10.8:49320)
    ↓  polls every 1s
source/filler820_publisher/
    publishes to NATS: plc.Filler820
    ↓
source/filler820_monitor/
    subscribes plc.Filler820
    tracks shift state machine
    writes to PostgreSQL: filler820_production
    REST API on :8086
```

### PostgreSQL tables (planned)
- `shift_summaries` — one row per completed shift (start, end, cans, runtime, downtime, build_back_time)
- `downtime_events` — individual stoppages (start, end, duration, state at stop)
- `production_readings` — optional 1-min snapshots for trending

---

## Action Items

- [x] Get full tag list from TopServer 6 tag export (Filler_820_g.csv — 2026-06-23)
- [x] Identify definitive Running / Stopped / Held / Fault tags (SEQ_Filler820 PackML block)
- [x] Confirm counter reset behaviour — `Empty_Can_Total_Counter` does NOT reset (lifetime), snapshot delta per shift
- [x] Create `filler820_production` PostgreSQL database on server
- [x] Build `filler820_publisher` (OPC UA → NATS, 33 tags, 1s poll)
- [x] Build `filler820_monitor` (NATS consumer, shift tracker, REST API :8086, PostgreSQL writer)
- [x] Fix MarshalJSON on unexported currentShift struct fields
- [x] Fix shift timezone to Africa/Johannesburg (embedded IANA tzdata for Windows Server)
- [x] Create self-contained HTML dashboard (`web/index.html`) — dark industrial theme
- [x] Fix static file server to use exe directory (not cwd) — `os.Args[0]` path
- [x] Fix distribution bar percentages (all 5 categories as denominator)
- [x] Test locally against live PLC — DAY shift confirmed, cansAtStart=122,019
- [x] Create `docs/DEVICE_ONBOARDING_BLUEPRINT.md` as reusable template
- [ ] Investigate fault code 60 meaning (check Studio 5000 ACD program or ArchestrA Galaxy scripts)
- [ ] Add `F820_EM.EVENT_Code` + `SEQ_Filler820.Buffer_Fault_Code` to tags for more fault context
- [ ] Add fault code lookup table (`fault_codes.csv`) once PLC programmer's fault table obtained
- [ ] Deploy to server via NSSM (`Filler820_Publisher`, `Filler820_Monitor`)
- [ ] Historical shifts page on dashboard

---

## Implementation Summary

### Publisher (`source/filler820_publisher/`)
- Cloned from `hmps_publisher`, 3 changes: module name, NATS topic (`plc.Filler820`), log prefix
- Reads 33 OPC UA tags every 1s from `opc.tcp://10.109.10.8:49320`
- Node ID pattern: `ns=2;s=Filler_820.Device1.Global.<tag_path>`
- Disabled: `RECIPE_NAME` (String array type needs special handling)

### Monitor (`source/filler820_monitor/`)
- Full shift state machine: DAY(07:00)/NIGHT(19:00) boundary detection
- Accumulators: runSeconds, stoppedSeconds, heldSeconds, buildBackSeconds, faultSeconds
- State priority: ESTOP > FAULT > ABORTED > INTERLOCK > BUILD_BACK > HELD > RUNNING > IDLE > STOPPED
- Restart-safe shift open: INSERT ON CONFLICT DO NOTHING + SELECT
- REST endpoints on :8086: `/api/filler820/live`, `/shifts`, `/shifts/current`, `/downtime/current`, `/downtime/recent`, `/health`
- Static dashboard at `/` served from `web/` (relative to exe, not cwd)

### Dashboard (`source/filler820_monitor/web/index.html`)
- No CDN dependencies — fully self-contained HTML/CSS/JS
- Dark theme, responsive 2-col layout
- Live state badge, 5-bar time distribution (% of total accounted time), stoppages table
- Tested live: FAULT/code 60 visible, 12,240 cans produced, 12 stoppages in 4h26m shift

### Fault Description Investigation
- Fault code 60 observed live — numeric only, no string tag available in OPC UA
- `SEQ_Filler820.INFO_Msg` is a single Char (SINT byte), not a message string
- Fault descriptions likely stored in:
  1. PLC programmer's fault code table in Studio 5000 project (ACD file — not yet located)
  2. ArchestrA System Platform Galaxy — object attribute scripts map code → string
- **Next step:** Open Studio 5000 or ArchestrA IDE and locate Filler_820 fault table
