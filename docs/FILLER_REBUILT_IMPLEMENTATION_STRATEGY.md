# Filler Rebuilt — Implementation Strategy
> **Status:** ✅ Phases 0–3 complete — running locally on `feature/filler-rebuilt-monitor`  
> **Created:** 2026-07-03  
> **Updated:** 2026-07-03 (OPC UA browse complete, all services built and tested, commit `20b79ed`)  

---

## 1. Goal

Add production monitoring for the **Filler Rebuilt** machine (KEPServer channel: `Filler_Rebuilt`) following the same two-service pattern established for Filler_820. The end result will be:

- A `filler_rebuilt_publisher` service reading OPC UA tags every second and publishing to NATS
- A `filler_rebuilt_monitor` service that subscribes, tracks shift state, writes to PostgreSQL, and serves a dashboard
- The machine visible in the Plant Dashboard at port 8090 alongside Filler_820 and HMPS

---

## 2. What We Know From the KEPServer Screenshot

### 2.1 Channel / Device path

| Parameter | Value |
|---|---|
| KEPServer channel | `Filler_Rebuilt` |
| Device | `Device1` |
| OPC UA root | `ns=2;s=Filler_Rebuilt.Device1.Global` |

### 2.2 Visible tag inventory

| Tag Name | Address | Data Type | Notes |
|---|---|---|---|
| `always_off` | ALWAYS_OFF | Boolean | Constant FALSE utility bit |
| `AutoMan` | AUTOMAN | Long | Auto=1 / Manual=0 (probably) |
| `BLOWER` | BLOWER | Boolean | Blower active |
| `Bypass` | BYPASS | Boolean | Bypass mode active |
| `Can_exit_total` | CAN_EXIT_TOTAL | Long | Cans exited (alternative lifetime counter) |
| `Can_Infeed_Seamer` | CAN_INFEED_SEAMER | Long | Cans into seamer (another partial counter) |
| `CAN_STOP` | CAN_STOP | Boolean | **Key: machine stopped signal** |
| `can_up` | CAN_UP | Boolean | Can present / infeed active |
| `CanPerMin` | CANPERMIN | Long | Live rate — mirrors Filler_820 |
| `cans_once` | CANS_ONCE | Boolean | One-shot per can (pulse counter source?) |
| `Daily_Production` | DAILY_PRODUCTION | Long | Daily counter (resets at boundary) |
| `DailyCountStarted` | DAILYCOUNTSTARTED | Boolean | Flag — daily count active |
| `dummy_test_bit` / `_1` / `_2` | — | Boolean | Debug bits — skip |
| `Empty_Can_Production_Counter` | EMPTY_CAN_PRODUCTION_COUNTER | Long | Session counter (probably resets per shift) |
| `Empty_Can_Total_Counter` | EMPTY_CAN_TOTAL_COUNTER | Long | **Lifetime counter — use for shift delta** |
| `ESTOP` | ESTOP | Boolean | E-stop active |
| `FallenCanBotSens` | FALLENCANBOTSENS | Boolean | Fallen can — bottom sensor |
| `FallenCanTopSens` | FALLENCANTOPSENS | Boolean | Fallen can — top sensor |
| `Faulty_Can_Position_Pxy` | FAULTY_CAN_POSITION_PXY | Boolean | Can position fault proximity |
| `Faulty_Seamer_Exit_Pxy` | FAULTY_SEAMER_EXIT_PXY | Boolean | Seamer exit fault proximity |
| `Faulty_Turret_Seamer_Pxy` | FAULTY_TURRET_SEAMER_PXY | Boolean | Turret/seamer fault proximity |
| `Filler425_ESTOP` | FILLER425_ESTOP | **Short** | ⚠️ Non-Boolean — word with packed E-stop bits |
| `Filler425_ESTOP1` | FILLER425_ESTOP1 | Boolean | Single E-stop channel |
| `Filler820_Bits` | FILLER820_BITS | Long | Status word — from Filler_820 PLC? Cross-machine comms? |
| `FillerREBUILT_Bits` | FILLERREBUILT_BITS | Long | **Primary status bitmask — most important tag** |
| `FrbSpeedRef1` | FRBSPEEDREF1 | Float | VFD speed reference 1 |
| `FrbSpeedRef2` | FRBSPEEDREF2 | Float | VFD speed reference 2 |
| `FrbSpeedRef3` | FRBSPEEDREF3 | Float | VFD speed reference 3 |
| `GEN_ONE_SHOTS` | GEN_ONE_SHOTS | Long | General one-shot word |
| `HMI_FRB_Cmd_Checks` | HMI_FRB_CMD_CHECKS | Long | HMI command checks word |

> **Scroll note:** The screenshot shows tags through the middle of the alphabet. A full export will reveal more tags (N–Z range). Export procedure in section 5 below.

---

## 3. ✅ Reconnaissance Complete — Full PackML SEQ Block Found

**OPC UA browse completed 2026-07-03.** The strategy document's initial assumption (no PackML) was wrong. The actual findings are much better than expected.

### 3.1 Key findings from browse

**`SEQ_FillerRebuilt` — full PackML sequencer, identical structure to Filler_820:**

| Tag | NodeID |
|---|---|
| `ST_RUN` | `...SEQ_FillerRebuilt.ST_RUN` |
| `ST_STOPPED` | `...SEQ_FillerRebuilt.ST_STOPPED` |
| `ST_HELD` | `...SEQ_FillerRebuilt.ST_HELD` |
| `ST_HOLDING` | `...SEQ_FillerRebuilt.ST_HOLDING` |
| `ST_READY` | `...SEQ_FillerRebuilt.ST_READY` |
| `ST_RESTARTING` | `...SEQ_FillerRebuilt.ST_RESTARTING` |
| `ST_STOPPING` | `...SEQ_FillerRebuilt.ST_STOPPING` |
| `ST_ABORTING` | `...SEQ_FillerRebuilt.ST_ABORTING` |
| `ST_ABRTD` | `...SEQ_FillerRebuilt.ST_ABRTD` |
| `ST_INTLK` | `...SEQ_FillerRebuilt.ST_INTLK` |
| `ST_DONE` | `...SEQ_FillerRebuilt.ST_DONE` |
| `ST_Code` | `...SEQ_FillerRebuilt.ST_Code` |
| `STATUS` | `...SEQ_FillerRebuilt.STATUS` |
| `STEP` | `...SEQ_FillerRebuilt.STEP` |
| `FAULT_Code` | `...SEQ_FillerRebuilt.FAULT_Code` |
| `FLT_GEN` | `...SEQ_FillerRebuilt.FLT_GEN` |
| `Alarm` | `...SEQ_FillerRebuilt.Alarm` |
| `EStop` | `...SEQ_FillerRebuilt.EStop` |
| `Interlock` | `...SEQ_FillerRebuilt.Interlock` |

**`FREBUILT_EM` — Equipment Module, identical structure to F820_EM:**

| Tag | NodeID |
|---|---|
| `ST_CODE` | `...FREBUILT_EM.ST_CODE` |
| `STATUS` | `...FREBUILT_EM.STATUS` |
| `STEP` | `...FREBUILT_EM.STEP` |
| `FAULT_Code` | `...FREBUILT_EM.FAULT_Code` |
| `FLT_GEN` | `...FREBUILT_EM.FLT_GEN` |
| `ST_FLT` | `...FREBUILT_EM.ST_FLT` |
| `ST_HELD` | `...FREBUILT_EM.ST_HELD` |
| `AutoMan` | `...FREBUILT_EM.AutoMan` |

**`BUILD_BACK`** — same TON timer structure as Filler_820 (`BUILD_BACK.EN`, `.ACC`, `.DN`, `.PRE`).

**`CURRENT_RECIPE`** — `TypeID` + `Name.DATA` — same recipe structure as Filler_820.

### 3.2 Shared chassis confirmed — both Filler_820 and Filler_Rebuilt in one PLC

The OPC UA browse returned `SEQ_Filler820` AND `SEQ_FillerRebuilt` in the same namespace (`Filler_Rebuilt.Device1.Global`). This means:
- Both fillers run on the **same CompactLogix controller**
- KEPServer has one channel (`Filler_Rebuilt`) for the whole chassis, but exposes both machines
- The Filler_820 OPC UA publisher currently reads through the `Filler_820` channel — tags like `SEQ_Filler820.ST_RUN` are shared memory, accessible from both channels
- `Filler820_Bits` appearing in the KEPServer flat tag list is a cross-machine status word that was mapped by the PLC programmer

**Implication:** No new PLC connection is needed — Filler_Rebuilt tags are on a chassis already online.

### 3.3 `FillerREBUILT_Bits` and `Filler820_Bits` — now understood as convenience tags

These are almost certainly packed DINT status words computed by the PLC programmer as a convenience for HMI/SCADA. They contain the same state info as the SEQ/EM blocks but packed. **We do not need to decode them** — we use the SEQ/EM block directly, exactly like Filler_820.

### 3.4 State machine — identical to Filler_820

The `filler_rebuilt_monitor` will use the exact same state machine logic as `filler820_monitor`, driven by `SEQ_FillerRebuilt.*` fields. No custom inference needed.

---

## 4. Open Questions — Reduced to Three

The browse resolved most unknowns. Remaining questions are minor.

### 4.1 Fault code assignments — same AOI as Filler_820?
`FREBUILT_EM.FAULT_Code` will use the same `Error_Code_Structure` AOI as `F820_EM.FAULT_Code`. The code numbers (1–40) may be identical since both are the same AOI type. The SEQ fault codes (e.g. 60–65 on Filler_820) are machine-specific and will need their own `fault_codes.csv`. Worth asking the PLC programmer or exporting the `SEQ_FillerRebuilt` and `FREBUILT_EM` routines.

### 4.2 Counter reset behaviour for `Empty_Can_Total_Counter`
Still need to confirm this never resets (lifetime counter). If it does reset, use `Can_exit_total` as an alternative or handle rollover.

### 4.3 Shift times
Same 07:00/19:00 SAST as Filler_820? Almost certainly yes (same factory, same shift schedule), but confirm.

All Section 4 blockers from the original strategy are now resolved. ✅

---

## 5. Reconnaissance Steps — ✅ COMPLETE

Phase 0 is done. All critical information gathered.

| Step | Status | Finding |
|---|---|---|
| Export full tag list | ✅ OPC UA browse complete | 1.9MB browse file, all objects mapped |
| Check for SEQ block | ✅ Found | `SEQ_FillerRebuilt` — full PackML, all ST_ fields present |
| Check for EM block | ✅ Found | `FREBUILT_EM` — same structure as `F820_EM` |
| BUILD_BACK timer | ✅ Found | `BUILD_BACK.EN/.ACC/.DN/.PRE` — same as Filler_820 |
| CURRENT_RECIPE | ✅ Found | `CURRENT_RECIPE.TypeID` + `Name.DATA` |
| Shared chassis check | ✅ Confirmed | Both `SEQ_Filler820` and `SEQ_FillerRebuilt` in same namespace |
| `FillerREBUILT_Bits` decode | ✅ Not needed | SEQ block provides all state directly |

OPC UA node ID root: `ns=2;s=Filler_Rebuilt.Device1.Global`

---

## 6. Proposed Service Architecture

Following the established two-service pattern:

| Property | Value |
|---|---|
| Publisher service | `filler_rebuilt_publisher` |
| Monitor service | `filler_rebuilt_monitor` |
| NATS topic | `plc.FillerRebuilt` |
| API port | **8087** (next after 8086) |
| PostgreSQL DB | `filler_rebuilt_production` |
| Publisher source | `source/filler_rebuilt_publisher/` |
| Monitor source | `source/filler_rebuilt_monitor/` |
| Server service names | `FillerRebuilt_Publisher`, `FillerRebuilt_Monitor` |
| Server path | `D:\Services\filler_rebuilt\` |

### 6.1 Port register (current state)

| Port | Service |
|---|---|
| 8082 | PCH01 Production Monitor |
| 8083 | PCH01 Downtime Tracker |
| 8084 | PCH01 Reporting API |
| 8085 | HMPS Downtime Tracker |
| 8086 | Filler_820 Monitor |
| **8087** | **Filler_Rebuilt Monitor ← new** |
| 8090 | Plant Dashboard |

---

## 7. Deviations from Filler_820 Codebase — Minimal

The PackML structure is identical. Code changes are cosmetic/naming only.

### 7.1 Publisher — copy from `filler820_publisher`, not `hmps_publisher_recovered`

> **⚠️ Critical:** `hmps_publisher_recovered` uses a different JSON wire format (`plc` field, `map[string]interface{}` flat values). `filler820_monitor` — and therefore `filler_rebuilt_monitor` — expects the `filler820_publisher` format (`topic` field, `map[string]TagValue` with quality/timestamp per tag). Using the wrong template causes all tag reads to silently return defaults.

Copy `filler820_publisher` → `filler_rebuilt_publisher`, then change:

| What | Old | New |
|---|---|---|
| Topic default | `plc.Filler820` | `plc.FillerRebuilt` |
| Log label | `Filler820 Publisher` | `FillerRebuilt Publisher` |
| `go.mod` module | `filler820_publisher` | `filler_rebuilt_publisher` |
| All node IDs in `tags.csv` | `Filler_820.Device1.Global.SEQ_Filler820.*` | `Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.*` |

### 7.2 Monitor — tag name substitution only

Run a global search-and-replace in `main.go`:

| Find | Replace |
|---|---|
| `plc.Filler820` | `plc.FillerRebuilt` |
| `/api/filler820/` | `/api/frb/` |
| `Filler820 Monitor` | `FillerRebuilt Monitor` |
| `filler820_production` | `filler_rebuilt_production` |
| `SEQ_Filler820.` | `SEQ_FillerRebuilt.` |
| `F820_EM.` | `FREBUILT_EM.` |
| `Filler_820.Device1.Global` | `Filler_Rebuilt.Device1.Global` |

### 7.3 `tags.csv` — new file with Filler_Rebuilt node IDs

The tag names (column 1) stay the same (`SEQ_RUN`, `SEQ_HELD`, etc.). Only the node IDs (column 2) change to use `Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.*` paths.

### 7.4 Dashboard (`web/index.html`) — label/colour change only

- Page title: `Filler Rebuilt Monitor`
- Accent colour: suggest **teal** (`#0d9488`) to distinguish from Filler_820 amber
- All API paths change from `/api/filler820/` to `/api/frb/`

### 7.5 Fault codes — new `fault_codes.csv` needed

The EM fault codes (1–40) will likely be the same AOI values as Filler_820. Start by copying `filler820_monitor/config/fault_codes.csv` and renaming the SEQ-specific entries (codes 60–65 may differ). Update based on observed faults.

### 7.6 Plant Dashboard integration — add `frb` proxy target

`source/plant_dashboard/config.json`:
```json
"frb": "http://localhost:8087"
```
Add `page-frb.js` and sidebar nav entry.

---

## 8. Implementation Phases

### Phase 0 — Reconnaissance ✅ COMPLETE (2026-07-03)
All unknowns resolved via OPC UA browse. Both SEQ and EM blocks confirmed.

### Phase 1 — Publisher (½ day — ready to start)
- Copy `filler820_publisher` → `source/filler_rebuilt_publisher` (**not** hmps_publisher_recovered)
- Change 3 string defaults (topic, label, module name) in `main.go`
- Update `go.mod` module name
- Build `tags.csv`: copy from `filler820_publisher/config/tags.csv`, update node IDs to use `Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.*` and `FREBUILT_EM.*`
- Build: `go build -ldflags="-s -w" -o filler_rebuilt_publisher.exe .`
- Run, verify NATS messages arrive with Good quality on all SEQ/EM tags

### Phase 2 — Monitor (1 day)
- Copy `filler820_monitor` → `source/filler_rebuilt_monitor`
- Apply the 7 search-and-replace substitutions listed in §7.2
- Change API port to `8087` in `config/config.json`
- Copy `fault_codes.csv` from Filler_820 as starting point, adapt SEQ codes
- Build and run locally
- Verify: shift opens, stoppages record, API returns correct data at `/api/frb/live`

### Phase 3 — Plant Dashboard integration (½ day)
- Add `"frb": "http://localhost:8087"` to `plant_dashboard/config.json`
- Create `source/plant_dashboard/web/pages/page-frb.js` (copy from `page-f820.js`, update paths/labels)
- Add nav entry to `web/index.html` sidebar
- Rebuild plant_dashboard and test

### Phase 4 — Server deployment (maintenance window)
- Create `filler_rebuilt_production` DB on server PostgreSQL
- Copy exe + config + web to `D:\Services\filler_rebuilt\`
- Write NSSM install script (copy from `install_filler820_services.ps1`, substitute names)
- Run on server, verify both services running and dashboard reachable at `:8087`

---

## 9. Tags to Include in `tags.csv`

Mirror the Filler_820 `tags.csv`, substituting node IDs. Use the same `tag_name` keys so `decodeSnapshot()` in the monitor needs only node ID changes.

### Core state tags (from SEQ_FillerRebuilt)

Format matches `filler820_publisher/config/tags.csv` exactly — same columns, same tag_name keys, only node IDs differ.

| CSV tag_name | data_type | OPC UA node ID |
|---|---|---|
| `SEQ_RUN` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.ST_RUN` |
| `SEQ_STOPPED` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.ST_STOPPED` |
| `SEQ_HELD` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.ST_HELD` |
| `SEQ_HOLDING` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.ST_HOLDING` |
| `SEQ_READY` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.ST_READY` |
| `SEQ_STOPPING` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.ST_STOPPING` |
| `SEQ_ABORTING` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.ST_ABORTING` |
| `SEQ_ABORTED` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.ST_ABRTD` |
| `SEQ_RESTARTING` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.ST_RESTARTING` |
| `SEQ_FLT_GEN` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.FLT_GEN` |
| `SEQ_ESTOP` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.EStop` |
| `SEQ_INTERLOCK` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.Interlock` |
| `SEQ_ALARM` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.Alarm` |
| `SEQ_ST_CODE` | Short | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.ST_Code` |
| `SEQ_STATUS` | Long | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.STATUS` |
| `SEQ_STEP` | Short | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.STEP` |
| `SEQ_FAULT_CODE` | Short | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.FAULT_Code` |
| `SEQ_INTLK` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.SEQ_FillerRebuilt.ST_INTLK` |

### EM tags (from FREBUILT_EM)

| CSV tag_name | data_type | OPC UA node ID |
|---|---|---|
| `EM_STATUS` | Long | `ns=2;s=Filler_Rebuilt.Device1.Global.FREBUILT_EM.STATUS` |
| `EM_ST_CODE` | Short | `ns=2;s=Filler_Rebuilt.Device1.Global.FREBUILT_EM.ST_CODE` |
| `EM_ST_FLT` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.FREBUILT_EM.ST_FLT` |
| `EM_ST_HELD` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.FREBUILT_EM.ST_HELD` |
| `EM_STEP` | Short | `ns=2;s=Filler_Rebuilt.Device1.Global.FREBUILT_EM.STEP` |
| `EM_FAULT_CODE` | Short | `ns=2;s=Filler_Rebuilt.Device1.Global.FREBUILT_EM.FAULT_Code` |
| `EM_AUTOMAN` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.FREBUILT_EM.AutoMan` |

### Build-back, counters, and other signals

| CSV tag_name | data_type | OPC UA node ID |
|---|---|---|
| `CAN_STOP` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.CAN_STOP` |
| `BUILD_BACK_EN` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.BUILD_BACK.EN` |
| `BUILD_BACK_ACC` | Long | `ns=2;s=Filler_Rebuilt.Device1.Global.BUILD_BACK.ACC` |
| `BUILD_BACK_DN` | Boolean | `ns=2;s=Filler_Rebuilt.Device1.Global.BUILD_BACK.DN` |
| `CAN_PRODUCTION_COUNT` | Long | `ns=2;s=Filler_Rebuilt.Device1.Global.Empty_Can_Production_Counter` |
| `CAN_TOTAL_COUNT` | Long | `ns=2;s=Filler_Rebuilt.Device1.Global.Empty_Can_Total_Counter` |
| `INFEED_CAN_COUNT` | Long | `ns=2;s=Filler_Rebuilt.Device1.Global.InfeedCans` ¹ |
| `CANS_PER_MIN` | Long | `ns=2;s=Filler_Rebuilt.Device1.Global.CanPerMin` |
| `RECIPE_TYPE_ID` | Short | `ns=2;s=Filler_Rebuilt.Device1.Global.CURRENT_RECIPE.TypeID` |
| `RECIPE_NAME` | String | `ns=2;s=Filler_Rebuilt.Device1.Global.CURRENT_RECIPE.Name.DATA` |

> ¹ `InfeedCans` is an OBJ (counter) in the browse — the readable scalar may be `InfeedCans.ACC` or `InfeedCans.PRE`. Verify live with `opc_browser.exe -node "ns=2;s=Filler_Rebuilt.Device1.Global.InfeedCans"` before committing to this node ID. If unreachable, omit — `CAN_TOTAL_COUNT` is sufficient.

---

## 10. Risks and Mitigations — Updated

| Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|
| Shared chassis load — both publishers polling same PLC | Low | Low | Both publishers read independent memory addresses. KEPServer handles the OPC UA polling; adding one more subscriber is negligible load on a ControlLogix controller. |
| SEQ_FillerRebuilt step numbers differ from SEQ_Filler820 | Medium | Low | Step reference table will need to be built fresh (no L5X exported yet). Use observed STEP values during testing. |
| `Empty_Can_Total_Counter` resets unexpectedly | Low | Medium | Monitor for unexpected drops in monitor's `CAN_TOTAL_COUNT`; treat as new shift if counter rolls back. |
| Fault code numbers differ from Filler_820 | Medium | Low | Start with copied CSV as best guess; update after observing faults or exporting the AOI L5X. |
| Port 8087 already in use | Low | Low | `netstat -ano \| findstr 8087` before starting. |

Most of the original high-risk items are eliminated by the confirmed PackML structure.

---

## 11. What We Need From the PLC Programmer / Site Staff

Reduced to nice-to-have items only. Nothing here blocks Phase 1 or 2.

1. **`SEQ_FillerRebuilt` STEP number table** — what does each STEP value mean? (Same format as the Filler_820 step reference table in the CHEATSHEET). Needed for dashboard step decode, not for state machine.
2. **SEQ fault code assignments** (codes 60–65 range) — same question as Filler_820's fault_codes.csv. Can be populated incrementally from observed faults.
3. **`Empty_Can_Total_Counter` reset policy** — confirm it never resets, or document when it does.

---

## 12. Ready to Build — Summary

The reconnaissance is complete. Implementation can start immediately.

**Total estimated effort:** 2–2.5 days of development  
**Complexity:** Low — this is a near-identical copy of a working implementation

```
Phase 1 (Publisher)     ½ day   → copy, rename, build tags.csv, test
Phase 2 (Monitor)       1 day   → copy, 7 substitutions, test end-to-end
Phase 3 (Dashboard)     ½ day   → add frb page to plant_dashboard
Phase 4 (Deploy)        ½ day   → maintenance window, NSSM services
```

**First command when ready to start:**
```powershell
# Copy filler820_publisher as the template (NOT hmps_publisher_recovered — different JSON format)
Copy-Item -Recurse "d:\PCH01_Production\source\filler820_publisher" `
                   "d:\PCH01_Production\source\filler_rebuilt_publisher"
```
