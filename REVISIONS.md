# PCH01 Production Monitoring — Codebase Revisions

> 📋 **READ THIS FIRST** at the start of each session to understand what changed, why, and where the details live.

---

## ⚡ Current Status
- **All services running** ✓ (gologix publishers, unified_dashboard, Docker NATS/PostgreSQL)
- **Dashboard operational** ✓ (All 5 machines live data streaming)
- **Schema reconciled** ✓ (Removed legacy field references, unified schema verified)
- **Database schema stable** ✓ (downtime_events table correct, unified schema in use)
- **Revision tracking active** ✓ (REVISIONS.md auto-read at session start)
- **Ready for stoppage event testing** ✓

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
