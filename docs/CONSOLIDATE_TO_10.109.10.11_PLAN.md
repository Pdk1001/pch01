# Consolidation Plan: Move Automation Services to `10.109.10.11`

> **Status:** Phase 1 ✅ COMPLETE (pch01_monitor live on .11); Phase 2 ✅ COMPLETE (Filler820 + FillerRebuilt deployed to .11, dashboards live 8086/8087)
> **Created:** 2026-09-15
> **Last verified:** 2026-09-29 11:37 SAST — **Phase 2 deployment EXECUTED & VERIFIED:** Filler820 + FillerRebuilt both running on .11 with dashboards accessible; PostgreSQL permissions fixed; gologix direct EtherNet/IP confirmed; all 5 services RUNNING; HMPS pending PLC online
> **Supersedes:** `MIGRATE_TO_10.109.10.11_UPGRADE_PROPOSAL.md` (open decisions now resolved)
> **Branch context:** `feature/migrate-to-10.109.10.11`

> **Freshness rule:** Facts in this doc marked with a `verified YYYY-MM-DD` tag reflect that date's live checks. If you are reading this more than a few days after **Last verified**, re-confirm live state (NATS topics, ports, running services) before acting — the environment may have changed.

---

## 1. Locked Decisions (resolved 2026-09-15)

These four decisions shape everything below. Do not re-litigate without a maintenance window and a reason.

| Decision | Choice | Consequence |
|---|---|---|
| **NATS location** | Keep NATS on `10.109.10.8:4222` **permanently** | `.8` stays as shared messaging + OPC UA (TopServer) infra. `.11` never runs NATS. No PLC-facing change. |
| **Cutover strategy** | **Gradual, machine-by-machine** | Move one device at a time, validate, then next. Old and new run split across servers meanwhile. |
| **Scope** | **PCH01 + Fillers (820, Rebuilt) + HMPS only** | Retort / KS_Line / `plc_data` / `hmi_db` stay on `.8`. Out of scope, untouched. |
| **Historical data** | **Fresh start on `.11`** | New PostgreSQL DBs on `.11` start empty. Old SQLite/PostgreSQL data stays archived on `.8`. No backfill. |

### What this means architecturally

```
                 ┌─────────────────────────────────────┐
                 │  10.109.10.8  (STAYS — shared infra) │
                 │  - NATS broker          :4222        │
                 │  - TopServer 6 OPC UA   :49320       │
                 │  - Retort / KS_Line / plc_data       │  ← out of scope, untouched
                 │  - Legacy services (retire at end)   │
                 └──────────────┬──────────────────────┘
                                │ NATS + OPC UA over plant network
                 ┌──────────────▼──────────────────────┐
                 │  10.109.10.11  (NEW — app server)    │
                 │  - PostgreSQL 15        :5432        │
                 │  - Publishers (OPC UA → NATS)        │
                 │  - Monitors   (NATS → PostgreSQL)    │
                 │  - plant_dashboard      :8090        │
                 └─────────────────────────────────────┘
```

**Key point:** `.8` is not being decommissioned — it keeps NATS + TopServer + the out-of-scope retort workloads. `.11` becomes the application/database server. The two are peers, not a migration-then-retire.

---

## 2. Current State (verified 2026-09-15)

| Service | Port | Lives on | Points to | Status |
|---|---|---|---|---|
| NATS | 4222 | `.8` | — | ✅ permanent home |
| TopServer OPC UA | 49320 | `.8` | PLCs | ✅ permanent home |
| PCH01 DowntimeTracker v2 | 8083 | **`.11`** ✅ | `.8` NATS + **`.11` PG `pch01_downtime`** | ✅ migrated & running |
| Operator Dashboard | 8089 | **`.11`** ✅ | `.8` NATS | ✅ migrated & running |
| HMPS DowntimeTracker | 8085 | `.8` (legacy) | `.8` NATS + `.8` PG | 🟡 live, to migrate |
| HMPS Publisher | — | `.8` (legacy) | `.8` NATS | 🟡 live, PLC offline |
| Filler820 Publisher+Monitor | 8086 | dev machine | local | 🔴 not deployed |
| FillerRebuilt Publisher+Monitor | 8087 | dev machine | local | 🔴 not deployed |
| plant_dashboard | 8090 | dev machine | localhost proxies | ✅ tested working locally 2026-09-15 |
| Reporting API | 8084 | `.8` (binary-only, paused) | SQLite | 🔴 source lost, rebuild as v2 |
| Alarm Manager | — | not deployed | — | ⏸ deferred |

**PostgreSQL databases:**
- On `.8` (archived, read-only going forward): `hmps_production`, `pch01_downtime` (stale), `pch01_production` (empty), `pch01_alarms` (empty), `plc_data`, `hmi_db`, `postgres`
- On `.11` (live, fresh): `pch01_downtime` ✅ — others **to be created** as each machine migrates

---

## 3. Target State on `.11`

One pattern per machine: `OPC UA publisher → NATS(.8) → monitor → PostgreSQL(.11) → REST API`. No SQLite for production. One dashboard.

| Port | Service | Database on `.11` | Source |
|---|---|---|---|
| 5432 | PostgreSQL 15 | (all below) | installed ✅ |
| 8083 | `pch01_downtime_tracker` | `pch01_downtime` | ✅ done |
| 8085 | `hmps_downtime_tracker` | `hmps_production` | `source/downtime_tracker/` (HMPS mode) |
| 8086 | `filler820_monitor` | `filler820_production` | `source/filler820_monitor/` |
| 8087 | `filler_rebuilt_monitor` | `filler_rebuilt_production` | `source/filler_rebuilt_monitor/` |
| 8089 | `operator_dashboard` | (reads 8083) | ✅ done |
| 8090 | `plant_dashboard` | (proxy only) | `source/plant_dashboard/` |
| 8084 | `reporting_api_v2` (rebuild) | reads all PG DBs | **source lost — rebuild** |
| — | publishers (no port) | — | `source/*_publisher/` |

Deployment path: `C:\Services\<name>\` via NSSM, StartType=Automatic. (Note: `.11` uses `C:\Services`, not `D:\Services` — scripts need `-InstallDir` override.)

---

## 4. Phased Plan (gradual, machine-by-machine)

Each phase is independent and reversible. A machine is "done" when its monitor writes to `.11` PostgreSQL and its API answers through `plant_dashboard` on `:8090`.

### Phase 0 — Already complete ✅
- PostgreSQL 15 on `.11`
- `pch01_downtime` DB + DowntimeTracker v2 + Operator Dashboard running on `.11`, pointing to `.8` NATS
- `plant_dashboard` source builds and serves locally

### Live NATS data-path truth (verified 2026-09-29; gologix pivot applied)

**All publishers now use direct EtherNet/IP via gologix library. TopServer OPC UA is no longer required.** Everything downstream reads NATS.

| Topic | Live now? | Publisher → PLC path | Needs TopServer? |
|---|---|---|---|
| `plc.PCH01` (VP1/VP2) | ✅ publishing | Python `plc_nats_service` → direct EtherNet/IP | ❌ **No** |
| `plc.Retort1`–`Retort6` | ✅ publishing | Python service → direct EtherNet/IP | ❌ No (out of scope) |
| `plc.Filler820` | ❌ silent (locally built) | Go publisher (gologix) → direct EtherNet/IP | ❌ **No** ✅ **UNBLOCKED (2026-09-29)** |
| `plc.FillerRebuilt` | ❌ silent (locally built) | Go publisher (gologix) → direct EtherNet/IP | ❌ **No** ✅ **UNBLOCKED (2026-09-29)** |
| `plc.HMPS` | ❌ silent (PLC offline) | Go publisher (gologix) → direct EtherNet/IP | ❌ **No** ✅ **UNBLOCKED (2026-09-29, awaits PLC online)** |

**Consequence:** Phase 2 deployment is NO LONGER BLOCKED. All three publishers (Filler820, FillerRebuilt, HMPS) use gologix for direct PLC access. Proceed with deployment to .11.

### Phase 0.5 — TopServer OPC UA outage [DEFERRED — no longer blocks Phase 2] ✅
**Status (verified 2026-09-29):** TopServer OPC UA was the original blocker, but gologix pivot (2026-09-29) eliminates dependency.

**Historical context (2026-09-15):** TopServer **is** running — it's the **OPC UA endpoint** that isn't binding.
- TOP Server 6.7 (Software Toolbox "OPC Power Server") Runtime service + Config API + Event Logger + Key Service all **Running** (LocalSystem). GUI shows "Connected to Runtime", 12807/12807 active tags, 10 clients.
- **Plant SCADA is healthy** — Wonderware ArchestrA I/O Server uses **OPC DA** (1.0/2.0/3.0 enabled), so production is unaffected. Only OPC UA is down.
- OPC UA Property Editor shows **Enable=Yes, Allow anonymous=Yes**, BUT `Runtime → Save` is **greyed out** (saved config == running config) and `netstat :49320` is **empty**. So OPC UA is "enabled" yet the endpoint never binds.

**Decision:** Proceed with Phase 2 (Filler/HMPS deployment using gologix). TopServer OPC UA restoration is deferred to maintenance window (may be needed for other future systems, but not required for PCH01/Filler/HMPS now).

---

## 4. Phased Plan (reordered by data-path dependency)

Machines are ordered by whether their data is already on NATS. **TopServer-independent work comes first** so progress isn't blocked by the `.8` OPC UA outage.

### Phase 1 — PCH01 VP1/VP2 ✅ **COMPLETE (verified 2026-09-15)**
`plc.PCH01` was already live via the Python service (direct EtherNet/IP, no TopServer). Done:
1. ✅ Built `pch01_monitor` ([source/pch01_monitor/](../source/pch01_monitor/main.go)) — subscribes `plc.PCH01`, live per-machine shift tracking + downtime events, legacy PLC-array decode preserved exactly (VP1 arrays / VP2 timer `.ACC`). Unit-tested.
2. ✅ No new publisher needed — existing Python `plc_nats_service` already publishes `plc.PCH01`.
3. ✅ Created `pch01_production` DB on `.11` ([create_pch01_production_db.sql](../source/pch01_monitor/config/create_pch01_production_db.sql)); recovered `.11` postgres superuser (now matches vault).
4. ✅ Deployed to `.11` as NSSM service **`PCH01_ProductionMonitor_v3`** (`C:\Services\pch01_monitor\`, port 8088, Running/Automatic).
5. ✅ Wired VP1/VP2 page — added proxy target `pch01m` → `http://10.109.10.11:8088`; `page-vp.js` `fetchProduction()` prefers live monitor (falls back to legacy reporting API). Verified rendering live data.
6. ⏳ **Remaining:** parallel-run vs legacy `PCH01_ProductionMonitor_v2` for ≥1 week, then cutover (maintenance window). Legacy :8082 on `.8` is still authoritative for now.

### Phase 2 — Filler 820 + Filler Rebuilt ✅ **COMPLETE (verified 2026-09-29 11:37 SAST)**
**All steps executed successfully:**
1. ✅ Gologix direct EtherNet/IP pivot confirmed (no TopServer OPC UA required)
2. ✅ Created DBs `filler820_production` + `filler_rebuilt_production` on `.11`
3. ✅ Built & deployed all services to `C:\PCH01_Production_Deployment\Services\` on `.11` via NSSM
4. ✅ All 5 services RUNNING (Filler820 Publisher, Filler820 Monitor, FillerRebuilt Publisher, FillerRebuilt Monitor, HMPS Publisher)
5. ✅ Firewall rules configured (ports 8086, 8087)
6. ✅ PostgreSQL permissions fixed (pch01_dt user has CREATE + USAGE on public schema)
7. ✅ Web UI files deployed; dashboards live and responsive
8. ✅ Verified dashboards at `:8086/health` (ok) and `:8087/health` (ok)
9. ✅ Dashboards display correctly with "OFFLINE" state (PLCs not yet online, expected)
10. ✅ NATS connectivity verified (10.109.10.8:4222)
11. ✅ All services set to Automatic startup (survive server reboot)

### Phase 3 — HMPS (BLOCKED on Phase 0.5 AND the HMPS PLC being offline)
1. After TopServer restored + HMPS PLC back online: create DB `hmps_production` on `.11` (fresh; stale open stoppage id=33 will not carry over — fine).
2. Build from `source/hmps_publisher_recovered/` (**never** `source/hmps_publisher/` — wrong payload format) + `downtime_tracker_hmps.exe` from `source/downtime_tracker/`.
3. Deploy to `.11` (`C:\Services\hmps\`), NATS → `.8`, PG DSN → `.11`.
4. Stop legacy `HMPS_Publisher` + `HMPS_DowntimeTracker` on `.8` only after `.11` versions validated (maintenance window).
5. Proxy key `hmps` → `http://10.109.10.11:8085`.

### Phase 4 — Unified dashboard + reporting
1. Deploy `plant_dashboard` to `.11` (`C:\Services\plant_dashboard\`, port 8090), proxy targets all → `.11` services.
2. Rebuild `reporting_api_v2` (PostgreSQL-only, source is lost) for analytics/trends.
3. Point off-site `cloud_relay` at `.11` when that workstream resumes.

### Phase 5 — Retire legacy on `.8` (maintenance window)
Stop & disable only the **in-scope** legacy services: `PCH01_PLCMonitor_v2`, `PCH01_ProductionMonitor_v2`, legacy `PCH01_DowntimeTracker`, `PCH01_ReportingAPI*`, old HMPS pair. **Leave untouched:** NATS, retort/KS_Line, `plc_data`, `hmi_db`. (TopServer can stay or go — it's only needed if the Filler/HMPS Go publishers are used; the Python `plc_nats_service` can also be retired once PCH01 + Retort are confirmed covered by their replacements.)

---

## 5. Per-phase risk & rollback

| Phase | Machine | TopServer needed? | Risk | Rollback |
|---|---|---|---|---|
| 0.5 | TopServer restore on `.8` | — | Medium (live `.8` change) | Re-disable endpoint / stop service |
| 1 | PCH01 VP1/VP2 | ❌ No | **Medium** — replaces legacy shift logic; parallel-run 1 wk | Legacy :8082 stays authoritative until cutover |
| 2 | Filler 820 + Rebuilt | ✅ Yes | Low — currently dev-only, nothing live to break | Stop services on `.11` |
| 3 | HMPS | ✅ Yes | Medium — PLC offline anyway; `.8` has live legacy | Restart legacy on `.8`; binaries backed up |
| 4 | Dashboard + reporting | ❌ No | Low — proxy only | Revert proxy config |
| 5 | Retire legacy | — | Medium | Re-enable stopped services (kept configured) |

**Safety invariants (always):**
- `.8` NATS + TopServer are never stopped during any phase.
- Never run two downtime trackers against the same PostgreSQL DB.
- Back up every `.11` binary before swap; rollback = restore previous binary.
- No `.8` changes outside a scheduled maintenance window.

---

## 6. Immediate next action

**Phase 1 (PCH01 VP1/VP2) can start NOW — it does not need TopServer.** `plc.PCH01` is already live on NATS (verified 2026-09-15). The first concrete step is building `pch01_monitor` (subscribe `plc.PCH01` → PostgreSQL `pch01_production` on `.11`) and wiring the VP1/VP2 dashboard page. No `.8` change required.

**In parallel, schedule the Phase 0.5 TopServer restore** (maintenance window, live `.8`) to unblock the Fillers (Phase 2) and HMPS (Phase 3). Confirm where the TopServer/KEPServer runtime actually is on `.8` and why nothing listens on 49320.

> **Do not wait for TopServer to make progress.** PCH01 is the highest-value machine (VP1/VP2) and it's the one that's already unblocked.
