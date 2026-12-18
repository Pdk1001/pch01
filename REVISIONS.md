# PCH01 Production Monitoring — Codebase Revisions

> 📋 **READ THIS FIRST** at the start of each session to understand what changed, why, and where the details live.

---

## ⚡ Current Status
- **Latest verification:** Report shift picker and exports (2026-12-18 07:38 SAST)
- **Local changes:** Committed and pushed (`27caa8b`, `76a8803`, `f3b0ea6`, `35eeddf`, `809c396`, `9652d07`, `e74f3eb`). Not merged to `master`. Not deployed.
- **Dashboard:** Real data only. No mock fallback, no `production_metrics`; OFFLINE without live NATS. Analytics: availability and MTBF; OEE, performance, quality and targets null. Reporting: any past shift, CSV and PDF export.
- **Fillers:** Live over NATS; shift figures from the monitors. Filler 820 PLC accumulators still 0 (`LastACC` bug).
- **HMPS:** Live over NATS. Stoppages with fault reasons from a local HMPS DowntimeTracker (:8085). Production tracker on .8 has recorded nothing since 2026-09-04.
- **VP1/VP2:** Live over NATS. gologix_publisher reconnect crash fixed locally.
- **Ports:** pch01_monitor 8088; water_utilities_monitor moved to 8092.
- **Water:** Unchanged; STL not downloaded, pulse inputs held.

---

## 📅 2026-12-17 15:18 | Real-data dashboard and publisher fix

**Timestamp:** `[2026-12-17 15:18 SAST]`

### ⚡ Context
The dashboard fell back to mock data when a database was unreachable, Analytics and Reporting were mock, and fillers/HMPS without live NATS read `production_metrics`, which held only `init.sql` seed rows. The HMPS page showed STALE with a 98,700 counter from 2026-09-30. The VP1 publisher crashed after a short network drop.

### ✅ What changed

- Mock fallback removed; unreachable databases are errors.
- `production_metrics` no longer read; fillers and HMPS show OFFLINE without live NATS.
- Reporting reads the current plant shift; Analytics computes availability, MTBF and MTBF trend from real tables (new `reports.go`).
- VP database fallback lists stoppages, shows OFFLINE, and reports pouches/hr from the open shift row (`f3b0ea6`).
- `init.sql` seed `INSERT`s removed; 7 seed rows deleted from local databases.
- gologix_publisher reconnects before polling and no longer panics on a nil client (test added).
- HMPS page shows product type (`Recipe_Indicator`) and carton format (`Current_Product`, newly published); names in `machines.json` (`35eeddf`).
- HMPS publisher sends `HMPS_CURRENT_RECIPE` as an Integer, so tracker daily reports get the recipe name (`809c396`).
- HMPS Analytics includes the current production day from live timers; targets shown only with figures; header year 4 digits (`9652d07`).
- Reporting: date and Day/Night picker for any past shift, CSV export, print-to-PDF layout; stop lists include stops overlapping the shift, with stale open stops left out (`e74f3eb`).

### ⚠️ Remaining

- Page hides the rate of OFFLINE machines (VP fallback rate visible in the API only).
- Publisher fix not deployed; startup still exits if the PLC is unreachable.
- .8 HMPS publisher runs but publishes empty messages (read-only check 15:21); likely no route to 192.168.1.113. .8 tracker has no events since 2026-09-04.
- .8 VP feed is not the repo's gologix_publisher; .8 clock about 4 min fast.
- From 07:00 until the HMPS controller resets (about 07:08), its live timers still hold the previous day; Analytics and the new day shift's report use them as the new day.

### 📁 Session Record

- [2026-12-17-01 Real-data dashboard and publisher fix](sessions/2026-12-17-01_real-data-dashboard-and-publisher-fix.md)

---

## 📅 2026-12-15 08:27 | HMPS stoppages and config fixes

**Timestamp:** `[2026-12-15 08:27 SAST]`

### ⚡ Context
The sidebar kept page-load statuses. pch01_monitor and the water history service both used port 8088, and `local.json` had a BOM. The HMPS stoppage list was empty: nothing recorded HMPS stops locally, the tracker could not read wrapped tag payloads, and the dashboard never queried HMPS stoppages.

### ✅ What changed

- Sidebar machine statuses refresh every 5 s.
- water_utilities_monitor on 8092 (plant_dashboard proxy updated); pch01_monitor stays on 8088; BOM removed.
- HMPS publisher reads BOOL arrays as packed words; publishes `FAULTS.F[0..159]`.
- Downtime tracker unwraps `{value, quality}` payloads; `hmps_config_local.json` added.
- Dashboard HMPS page lists the tracker's last 24 h of stoppages.

### ⚠️ Remaining

- Dashboard mock-data fallback still present.
- .8 HMPS publisher/tracker: no events since 2026-09-04; .8 tracker needs the unwrap fix.
- Filler 820 `LastACC` fix needs RSLogix and a maintenance window.

### 📁 Session Record

- [2026-12-15-01 HMPS stoppages and config fixes](sessions/2026-12-15-01_hmps-stoppages-and-config-fixes.md)

---

## 📅 2026-12-08 14:49 | Live filler and HMPS dashboard

**Timestamp:** `[2026-12-08 14:49 SAST]`

### ⚡ Context
Filler and HMPS panels showed old seed rows or nothing. The dashboard dropped NATS messages without a `machine` field, and the filler monitors rejected "Good" quality, so shifts started with zero baselines.

### ✅ What changed

- Dashboard accepts filler/HMPS NATS messages; NATS data expires after 2 min; DB rows older than 15 min show STALE.
- Filler status from SEQ_* bits; HMPS metrics from controller shift tags.
- Filler shift figures and stoppages from monitor tables; "—" when no shift data.
- Monitors: case-insensitive quality check; snapshots older than 30 s ignored.
- Publisher tag lists: STRING and missing tags disabled; HMPS shift tags and F820 accumulators added.
- New L5K exports: Filler820, HMPS, KSL01, Rebuilt HMI.

### ⚠️ Remaining

- Filler 820 `F820_Report` `LastACC` fix needs RSLogix and a maintenance window.
- Publishers default to production NATS; change the default.
- Do not download STL or deploy to 10.109.10.8 without a maintenance window.

### 📁 Session Record

- [2026-12-08-01 Live filler and HMPS dashboard](sessions/2026-12-08-01_live-filler-hmps-dashboard.md)

---

## 📅 2026-11-03 14:50 | Mixing-tank monitor

**Timestamp:** `[2026-11-03 14:50 SAST]`

### ⚡ Context
The utility meter may not be the physical mixing-tank water. The HMI screens and a read-only tag browse identified the real counters, and the local Water page now displays them.

### ✅ What changed

- Main Line lifetime total and mixers 1–3 are read from MN02.
- KS Line lifetime total, pump, and mixers 1–2 are read from 10.109.99.124.
- Monitor is a compact table. Utility-meter details and raw tags moved to Technical.
- Water in the sidebar expands like Filler 820, with Monitor and Technical as sub-pages.

### ⚠️ Remaining

- Confirm a live fill before using these totals for cost history.
- KS Mixer 1 pulse was held on. Main Line shared pulse was also on, but its lifetime total still moved.
- Do not download STL or deploy to 10.109.10.8 without a maintenance window.

### 📁 Session Record

- [2026-11-03-03 Mixer water monitor](sessions/2026-11-03-03_mixer-water-monitor.md)
- **Prior machine-dashboard revision:** Remains the 2026-10-13 schema reconciliation below. It was not re-verified in this session.

---

## 📅 2026-11-03 07:02 | Water Dashboard Live Verification

**Timestamp:** `[2026-11-03 07:02 SAST]`

### ⚡ Context
Verified that the local Water page reads live MN02 data correctly, displays it in a clean card layout, and refreshes properly.

### ✅ What Was Verified

| Aspect | Result |
|--------|--------|
| Dashboard startup | ✅ Listening on `http://localhost:9000/` |
| Navigation | ✅ Plant → Water button active and accessible |
| Live connectivity | ✅ EtherNet/IP to MN02 at `10.109.99.100` successful |
| Card layout | ✅ Liters as main value (28px monospace), pulse count as subtitle |
| Data refresh | ✅ Updates every 5 seconds; timestamps advancing |
| No wrapping | ✅ CSS `word-break: keep-all` on values working |
| Controller tags | ✅ Full 25-tag table displaying correctly |

### ✅ Live Values at Verification (2026-11-03 07:02)

- **PLC Clock:** 2026-11-03 07:05:29 (advancing ✓)
- **Raw Pulses:** 363 counts
- **Pulse Input:** ON (held, not incrementing)
- **Today:** 0.000 L / 0 pulses
- **This Week:** 318.000 L / 318 pulses
- **This Month:** 45.000 L / 45 pulses
- **Rate:** 0.000 L/h (blocked because `Elapsed_Hours_Today` = 0)
- **Scale:** 1.000 L/pulse

### ⚠️ Remaining

- Commit the water dashboard work
- Build PostgreSQL history service
- Re-paste and verify the STL in RSLogix during an explicit maintenance window (has not been done)
- Calculate `Elapsed_Hours_Today` to unblock rate computation

### 📁 Session Record

- [2026-11-03-01 Water Dashboard Verification](sessions/2026-11-03-01_water-dashboard-verification.md)

---

## 📅 2026-11-02 15:20 | Water Utilities STL and Local Water Page

**Timestamp:** `[2026-11-02 15:20 SAST]`

### ⚡ Context
MN02 water tracking needed an STL program that verifies in RSLogix 5000 v20, a matching taglist, and a local dashboard view of the live tags.

### ✅ What Changed

| Change | Location | Result |
|--------|----------|--------|
| Positional AOI call | `source/water_utilities_stl/utilities_program.st` | `AOI_DateTimeNow(Water_DateTimeNow, Water_Current_DateTime);` |
| Date members | same STL | `.Day` and `.Month`, not `.Da` or `.Mo` |
| Unit conversion | same STL | `DINT * REAL`; `INT_TO_REAL` removed from expressions |
| Live reader | `source/unified_dashboard/water.go` | Read-only gologix snapshot, 2-second cache, default `10.109.99.100` |
| API and page | handlers, `web/index.html`, `shell.js`, `utilities.js` | `GET /api/utilities/water`, sidebar Plant → Water |

### ✅ Verification

- **2026-11-02:** Read-only EtherNet/IP reads from this PC to `10.109.99.100` returned an advancing clock and increasing raw pulses. Scale was later 1. Pulse input was held on. Rate stayed 0 because `Elapsed_Hours_Today` was 0.
- Local dashboard was listening on port 9000 at closeout. Static card-layout edit was not visually rechecked.
- No production deployment. Controller was not downloaded to. `10.109.10.8` was not changed.

### ⚠️ Remaining

- Refresh Plant → Water and confirm the card layout.
- Re-paste and verify the STL in RSLogix only during an explicit maintenance window.
- Build history storage later. Do not treat the current week and month buckets as a clean baseline after the clock change from 1999-05-27 to 2026-11-02.

### 📁 Session Record

- [2026-11-02-01 Water Utilities STL and live dashboard page](sessions/2026-11-02-01_water-utilities-dashboard.md)

---

## 📅 2026-10-13 06:57 | Schema Reconciliation — Legacy Reporting Queries Fixed

**Timestamp:** `[2026-10-13 06:57 SAST]`

### ⚡ Context
The unified dashboard contained legacy reporting query references to non-existent schema fields (`pouches_produced`, `pouches_end`). These needed to be reconciled with the current unified schema used by Docker PostgreSQL initialization.

### ✅ What Was Reconciled

| Issue | Location | Legacy | Current | Status |
|-------|----------|--------|---------|--------|
| VP1/VP2 query fields | `aggregator.go` L378-389 | `pouches_produced`, `pouches_end` | `produced_count`, `running_seconds`, `stopped_seconds` | ✅ Fixed |
| VP1/VP2 machine filtering | `aggregator.go` L378-389 | Missing `WHERE machine = $1` | Added parameterized filter | ✅ Fixed |
| Schema uniformity | `docker/postgres/init.sql` + aggregator | Mixed old/new field names | Unified terminology across all 5 databases | ✅ Verified |

### ✅ Verification

- **Build:** unified_dashboard_local.exe rebuilt successfully (06:56:45 SAST)
- **Startup:** All services (NATS, PostgreSQL, publishers) verified running
- **Queries:** VP1/VP2 dashboard queries execute without errors
- **Live data:** VP1 RUNNING at 3,126 pouches/hr, VP2 RUNNING at 2,640+ pouches/hr
- **Stoppages:** Downtime events correctly retrieved (8 events for VP1)
- **API endpoints:** Health check, Filler820, VP1, VP2 all responding with correct data

### 📝 Documentation

- Added [SCHEMA_RECONCILIATION_2026-10-13.md](SCHEMA_RECONCILIATION_2026-10-13.md) with full reconciliation details, schema reference, and legacy monitor inventory

### ⚠️ Remaining Validation

- Observe a real running-to-stopped transition to verify stoppage event persistence through database → API → UI
- Test full stoppage lifecycle: event creation, reason codes, resolution

### 📁 Session Record

- This task completes the reconciliation blockers identified in [2026-10-12-02 local VP1/VP2 monitoring and dashboard corrections](sessions/2026-10-12-02_local-vp-monitoring.md)

---

## 📅 2026-10-12 14:57 | Local VP1/VP2 Monitoring Corrections Verified

**Timestamp:** `[2026-10-12 14:57 SAST]`

### ⚡ Context
The local VP1/VP2 monitoring path needed reliable live values, correct pouch-specific units, shared-topic isolation, flicker-free refreshes, and stoppage response integration before any future deployment.

### ✅ What Was Verified

- VP1 and VP2 use pouches and pouches/hr presentation with millisecond timer conversion.
- Dashboard machine filtering prevents cross-machine payload contamination on `plc.PCH01`.
- Failed PLC reads no longer publish partial zero payloads.
- Background dashboard refreshes skip the loading overlay.
- Local `pch01_monitor` decodes current wrapped payloads, merges VP1/VP2 state, and migrates the local schema.
- Dashboard responses include stoppage records from `downtime_events`.
- Unified Dashboard, PCH01 monitor, and gologix publisher Go test suites pass locally.

### ⚠️ Remaining Local Validation

- Observe a real running-to-stopped transition and confirm the persisted event through PostgreSQL, the dashboard API, and the browser.
- ✅ Reconcile remaining legacy reporting-query fields with the migrated local monitor schema. → **COMPLETED 2026-10-13**

### 📁 Session Record

- [2026-10-12-02 local VP1/VP2 monitoring and dashboard corrections](sessions/2026-10-12-02_local-vp-monitoring.md)

---

## 📅 2026-10-12 08:55 | Context Preservation Workflow Established

**Timestamp:** `[2026-10-12 08:55 SAST]`

### ⚡ Context
The project needed a strict, bounded, repository-visible workflow for preserving active state and session continuity without relying on global Git hooks.

### ✅ What Was Done
| Component | Action | Impact |
|---|---|---|
| `master.md` | Added active context ledger | Establishes one compact current-state anchor |
| `sessions/` | Added session history policy | Defines meaningful closeouts, compact summaries, and monthly archives |
| `New Session.prompt.md` | Updated workspace and user prompts | Requires ledger-first startup and bounded recent-session reading |
| `Session Closeout.prompt.md` | Added workspace and user prompts | Standardizes state capture, verification, blockers, and next action |
| `.instructions.md` | Added mandatory workflow rules | Makes the context-preservation procedure part of project operating policy |

### 📁 Files Added or Modified
- **[master.md](master.md)** — Active objective, safety boundary, recent decisions, and history index
- **[sessions/README.md](sessions/README.md)** — Session naming, retention, and reading policy
- **[.instructions.md](.instructions.md)** — Mandatory context workflow
- **[New Session.prompt.md](.github/prompts/New%20Session.prompt.md)** — Ledger-first session bootstrap
- **[Session Closeout.prompt.md](.github/prompts/Session%20Closeout.prompt.md)** — Formal session conclusion workflow

### ✔️ Verification
- [x] Required repository and user-level prompt files exist
- [x] Timestamp headers added to new Markdown documents
- [x] `git diff --check` passed
- [x] No global or repository Git hook configured
- [x] No production systems contacted or modified

### 🎯 Next Steps
- [ ] Begin the day's engineering session through the New Session workflow
- [ ] Create the first detailed session record at the first meaningful closeout
- [ ] Review the workflow after several sessions before considering further automation

---

## 📅 2026-10-06 14:53 | Revision Tracking System Established

**Timestamp:** `[2026-10-06 14:53 SAST]`

### ⚡ Context
Need a robust method to preserve code change history across sessions with timestamps and cross-references to documentation.

### ✅ What Was Done
| Component | Action | Impact |
|-----------|--------|--------|
| **REVISIONS.md** | Created with scannable format | All future changes tracked here |
| **.instructions.md** | Updated Session Context section | REVISIONS.md now first in load order |
| **.instructions.md** | Added prominent banner link | ⚡ Lightning emoji highlights priority |
| **Session load order** | Modified to load REVISIONS.md first | Auto-reads revision history before any other context |

### 📁 Files Modified
- **[REVISIONS.md](/D:\PCH01_Production\REVISIONS.md)** — Created
  - Table-based format for easy scanning
  - Status banner at top (health check summary)
  - Template for future revisions
  - Quick reference section with important files
  
- **[.instructions.md](/D:\PCH01_Production\.instructions.md)** — Lines 1-8, 33-45
  - Added `⚡ [📋 READ REVISIONS.md FIRST]` at top
  - Moved REVISIONS.md to position 1 in Session Context load order
  - Numbered load order for clarity

### 🔗 Related Docs
**👉 [DOCUMENTATION_STANDARDS.md](/D:\PCH01_Production\docs\DOCUMENTATION_STANDARDS.md)** — Timestamp standards enforced in all new docs

### ✔️ Verification
- [x] REVISIONS.md created and formatted
- [x] Auto-read configured in .instructions.md
- [x] Session Context updated with REVISIONS.md priority
- [x] Links tested (all relative paths work)
- [x] Status banner summarizes system health
- [x] Template included for future entries

### 🎯 Next Steps
- [ ] **On next session start:** Verify REVISIONS.md loads first
- [ ] **After natural stoppage:** Add revision entry with stoppage event details
- [ ] **Template established:** All future code changes follow this pattern

---

## 📅 2026-10-06 14:51 | Stoppage Events Integration Fixed

**Timestamp:** `[2026-10-06 14:51 SAST]`

### ⚡ The Problem
Recent Stoppages section on dashboard was empty despite machine accumulating downtime.

### ✅ What Was Fixed
| Component | Issue | Fix |
|-----------|-------|-----|
| **filler820_monitor** | Not running | Started service (PID: 25792) |
| **downtime_events table** | Wrong schema | Dropped & recreated with correct columns |
| **aggregator.go query** | Wrong column names | Updated to use `ended_at`, `seq_fault_code`, `em_fault_code` |

### 📁 Files Changed
- **[aggregator.go](/D:\PCH01_Production\source\unified_dashboard\aggregator.go)** — Lines ~450-480
  - Changed fault_code scan from `sql.NullString` → `sql.NullInt32`
  - Fixed column mappings in stoppage query
  - Added proper type conversion for display

### 🔗 Full Documentation
**👉 [session-checkpoint-stoppage-integration.md](/D:\PCH01_Production\session-checkpoint-stoppage-integration.md)** — Complete root-cause analysis with workflow diagram

### ✔️ How to Verify
1. Dashboard API is live: `curl http://localhost:9000/api/health`
2. Recent Stoppages query works: Check [unified_dashboard logs]
3. Both services healthy: `Get-Process unified_dashboard, filler820_monitor`

### 🎯 Next Steps
- [ ] Manual test: Stop F820 → verify stoppage in dashboard (5 sec latency expected)
- [ ] Test fault code population during a fault
- [ ] Verify shift boundary handling at 19:00 today

---

## 📝 How to Add Revisions

When making code/config changes:

```
## 📅 YYYY-MM-DD | Brief Title

**Timestamp:** `[YYYY-MM-DD HH:MM SAST]`

### ⚡ The Problem / Context
One sentence explaining what was wrong or what we're adding.

### ✅ What Changed
| Component | Change | Impact |
|-----------|--------|--------|
| file.go | Line 42 | Affects service startup |

### 📁 Files Modified
- **[file.go](/path/to/file.go)** — What changed and why

### 🔗 Related Docs
**👉 [checkpoint file](/path/to/checkpoint.md)** — Full details

### ✔️ Testing
- [x] Unit test passed
- [x] Service restarted
- [x] Verified with curl

### 🎯 What's Next
- [ ] Deploy to server
- [ ] Monitor for 24 hours
```

---

## 📚 Quick Reference

### Important Files
- **[L5K/F820_Report.L5X](/D:\PCH01_Production\L5K\F820_Report.L5X)** — PLC program (running on 10.109.99.127)
- **[README.md](/D:\PCH01_Production\README.md)** — Project overview
- **[docs/OFFSITE_DASHBOARD_PLAN.md](/D:\PCH01_Production\docs\OFFSITE_DASHBOARD_PLAN.md)** — Active workstream: off-site website

### Current Session State
- **Checkpoint:** [006-stoppage-events-integration-ro.md](c:/Users/peter/.copilot/session-state/66a2e169-4fbb-450b-9b7b-f9c220bfee2b/checkpoints/006-stoppage-events-integration-ro.md)
- **Session folder:** `c:/Users/peter/.copilot/session-state/66a2e169-4fbb-450b-9b7b-f9c220bfee2b/`

---

**Last updated:** 2026-10-06 14:51 SAST
