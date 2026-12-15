# Session 2026-12-15-01: HMPS Stoppages and Config Fixes
**Created:** 2026-12-15 06:42 SAST  
**Last verified:** 2026-12-15 08:27 SAST  
**Status:** Partial. Local fixes committed and pushed. The mock-data fallback is still in the dashboard. Nothing was deployed.  
**Author:** PCH01 Engineering Team

---

## Executive summary

The full stack was restarted locally. Three things were fixed. The dashboard sidebar now refreshes machine status. The port 8088 clash between pch01_monitor and the water history service is resolved, and the BOM is gone from `pch01_monitor/config/local.json`. HMPS stoppages are recorded and shown again: a local HMPS DowntimeTracker now runs, it gets real fault reasons from the controller's `Faults.F` bits, and the HMPS page lists the stops. The production tracker on 10.109.10.8 was found to have recorded no HMPS stoppage since 2026-09-04. No controller writes. Nothing on 10.109.10.8 was changed.

## Objective and outcome

- **Objective:** Remove the dashboard mock-data fallback and fix the pch01_monitor config.
- **Outcome:** Config fixed (`92e4e80`). HMPS stoppages fixed (`0606838`). Sidebar status fixed (`4d5d854`). All are pushed to `origin` and `pch01`. The mock-data fallback was not started.

## Decisions

- pch01_monitor keeps port 8088, because it is live there on .11 and plant_dashboard proxies to `10.109.10.11:8088`. water_utilities_monitor moves to **8092**: 8089 is operator_dashboard on .11, 8090 is plant_dashboard, and 8091 is reserved for reporting.
- gologix cannot read single BOOL array elements. BOOL arrays are therefore read as packed 32-bit words (new `BoolArrayN` tag type) and published bit by bit. HMPS `Faults.F` is published as `FAULTS.F[0..159]` to match `HMPS_category_mapping.csv`.
- The downtime tracker unwraps `{value, quality}` tag payloads and drops tags whose quality is not Good. Bare values still work.
- The HMPS DowntimeTracker stores plant-local wall-clock time in zone-less TIMESTAMP columns. The dashboard reads them in the configured `Africa/Johannesburg` zone.
- Local Docker only: the empty (0 rows) old-layout `hmps_production.downtime_events` table was renamed to `downtime_events_old_layout_empty` so the tracker could create its own table.

## Files changed

- `source/unified_dashboard/web/js/shell.js`: sidebar statuses refresh every 5 s (`4d5d854`)
- `source/pch01_monitor/config/local.json` (BOM removed), `source/water_utilities_monitor/config.json`, `source/plant_dashboard/config.json`, `docs/utilities/QUICK_START.md` (`92e4e80`)
- `source/hmps_ethernetip_publisher/main.go` and `config/tags.csv`; `source/downtime_tracker/monitor/stoppage_monitor.go`, `monitor/unwrap_test.go` and `hmps_config_local.json`; `source/unified_dashboard/aggregator.go` (`0606838`)

## Tests and verification

- `go test` passes for `unified_dashboard` and `downtime_tracker/monitor`. A new unwrap test was added.
- 2026-12-15 07:34 SAST: pch01_monitor `/api/health` on 8088 returned 200 with `local.json`. Water `/api/water/current` on 8092 returned 200.
- 2026-12-15 08:22 SAST: local `plc.HMPS` carries 160 `FAULTS.F` tags. F[0] and F[1] were on, and `CYCLE_STOPPED` was true.
- 2026-12-15 08:25 SAST: the tracker logged event 1, "01: Station 1 Carton Hold Cylinders Fault" (Pneumatics and Cylinders). The dashboard's HMPS API returned it as active.
- Read-only on .8: the HMPS DowntimeTracker on :8085 is healthy and holds 10,675 events from 2026-03-30 to 2026-09-04 06:23, with none since. Event 33 (2026-03-30) is still open.
- 10.109.10.15: pch01_monitor for VP1/VP2 only on :8088. Its PostgreSQL rejected both known users (no `pg_hba.conf` entry). The client was seen as .15 itself, so 5432 is probably forwarded.

## Open issues and blockers

- The dashboard mock-data fallback is still present. This was today's objective and was not started.
- Production HMPS stoppages have not been recorded on .8 since 2026-09-04. The .8 HMPS publisher probably cannot reach 192.168.1.113. The .8 tracker also needs the unwrap fix if it receives current publisher payloads.
- The local tracker only knows about stops since it started (08:25). HMPS downtime before that is in the controller timers only.
- pch01_monitor resolves a relative `-config` path next to the exe. Pass an absolute path when running a scratch build.
- Local filler and VP shift rows were reopened at 06:50, and VP rows again at 07:34, because of restarts.
- Carried forward: Filler 820 `LastACC` PLC bug; publishers default to production NATS; the water STL is not downloaded and pulse inputs are held.

## Exact next action

Remove the dashboard mock-data fallback (`getMockDashboard` in `source/unified_dashboard/aggregator.go`). Then check on .8 whether the HMPS publisher service runs and can reach 192.168.1.113 (read-only).
