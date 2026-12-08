# Session 2026-12-08-01: Live Filler and HMPS Dashboard Data

**Created:** 2026-12-08 10:00 SAST  
**Last verified:** 2026-12-08 14:49 SAST  
**Status:** Partial. The local stack is live. Nothing was deployed.  
**Author:** PCH01 Engineering Team

---

## Executive summary

The full stack was started locally: Docker PostgreSQL and NATS, the publishers, the monitors, the water history service and the unified dashboard. All machine panels now show live data. Filler 820, Filler Rebuilt and HMPS had been showing old seed rows or nothing at all. The dashboard now reads their NATS data, shows real shift figures, and marks old data as STALE. Four new controller exports (L5K) were analysed and committed. No controller writes. Nothing on 10.109.10.8 was touched.

## Objective and outcome

- **Objective:** Start the system, review it, and fix the units that showed offline or misleading data.
- **Outcome:** Done locally. Committed as `48caea1` (code) and `56729ae` (L5K exports), with closeout docs in `237d7c1`. Pushed to `origin` and `pch01`.

## Decisions

- Accept NATS messages with no `machine` field. The filler and HMPS publishers don't send one.
- NATS data expires after 2 minutes. Database rows older than 15 minutes are marked STALE.
- Filler status is derived from the SEQ_* bits: RUNNING, HELD, FAULT, STOPPED, READY.
- HMPS shift figures come straight from the controller's shift tags (`HMPS_MACHINE_STATE`, `HMPS_CURRENT_SHIFT`, `HMPS_CURRENT_CASE_RATE`, `HMPS_DS/NS_*`).
- Filler shift figures come from the monitors' `shift_summaries` and `downtime_events`. With no shift data, the dashboard shows "—" instead of zeros.
- KS Line water uses one shared meter pulse, `VY21007_Pulses` (14W1). `VY21012_Pulses` is declared but unused.
- STRING tags are disabled in all publisher tag lists, because one STRING tag fails the whole gologix multi-tag read.
- With the user's approval, the bad local shift rows (`filler820` id 6, `filler_rebuilt` id 1, both `cans_start = 0`) were deleted and Rebuilt's empty old `downtime_events` table was dropped. Local Docker database only.

## Files changed

- `source/unified_dashboard/`: aggregator.go, models.go, mixers.go, main_test.go, web/css/dashboard.css, web/js/dashboard.js, web/js/utilities.js
- `source/filler820_monitor/main.go`, `source/filler_rebuilt_monitor/main.go`: case-insensitive quality check; snapshots older than 30 s are ignored.
- `source/{filler820,filler_rebuilt,hmps}_ethernetip_publisher/config/tags.csv`
- `L5K/Filler820.L5K`, `L5K/HMPS.L5K`, `L5K/KSL01_081226.L5K`, `L5K/Rebuilt_HMI.L5K`

## Tests and verification

- `go test` for unified_dashboard: all 18 tests pass, 8 of them new.
- 2026-12-08 12:54 SAST: both monitors opened new shift rows with real baselines. Filler 820: 185,425 cans. Rebuilt: 173,648 cans. Rebuilt logged 345 cans in its first minute, matching its ~344 cans/min rate. The dashboard reported `shift_data_available=true` for both fillers.
- Live states: Filler 820 FAULT (SEQ_READY with fault code 60), Filler Rebuilt RUNNING, HMPS with real shift figures, VP1/VP2 live.
- KS and Main Line water lifetime totals both advanced between 10:22 and 12:11.

## Open issues and blockers

- **Filler 820 PLC bug:** in the `F820_Report` routine, `F820_*_LastACC` (about 43.2M) is at or above the 12 h timer preset (43,200,000), so the shift accumulators stay at 0. The fix is to clear `LastACC` unconditionally at shift reset. That needs RSLogix and a maintenance window.
- Filler Rebuilt has no shift accumulators in its controller, so the monitor's counter baseline is the only source.
- The publishers default to the production broker `nats://10.109.10.8:4222`, so locally they must be run with `-nats nats://localhost:4222`.
- The dashboard still has a mock-data fallback.
- `pch01_monitor/config.json` has a byte-order mark (BOM) and its port clashes with the water history service on 8088. Locally, a scratch copy is used on port 8089.
- Not merged to `master`. Not deployed.

## Exact next action

After the 19:00 night shift, check that the filler runtime, downtime, efficiency and stoppages cover a whole shift. Then prepare the F820_Report ST change for a maintenance window.
