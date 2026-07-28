# Migration & Upgrade Proposal: Moving Automation Services to `10.109.10.11`

> **Status:** Draft — awaiting decisions  
> **Created:** 2026-07-28  
> **Branch:** `feature/historical-reporting-server` (to be renamed)  
> **Scope change:** Server `10.109.10.11` will replace the automation workload currently running on `10.109.10.8`. This is not only a migration but an opportunity to upgrade, consolidate, and standardise every service.

---

## 1. Executive Summary

### Why move?

- `10.109.10.8` is running a mix of legacy and modern services, multiple versions of the same service, and has accumulated technical debt.
- `10.109.10.11` is a clean Windows Server 2016 host with ample disk space (~930 GB free) and no PostgreSQL installed yet.
- A greenfield deployment lets us:
  - Standardise on the proven **publisher → NATS → monitor → PostgreSQL** pattern.
  - Retire SQLite in favour of PostgreSQL for all production services.
  - Replace fragmented dashboards with the single `plant_dashboard` proxy.
  - Remove duplicate v1/v2 services and the legacy Python PLC NATS bridge.
  - Introduce service dependencies, structured logging, and a consistent deployment model.

### What this document proposes

1. A complete inventory of automation services currently on `10.109.10.8`.
2. A target architecture for `10.109.10.11` using upgraded service designs.
3. A phased migration plan that minimises risk and keeps `10.109.10.8` running until cutover.
4. A list of concrete upgrade opportunities per service.
5. Open decisions that must be resolved before implementation starts.

---

## 2. Current State Inventory (`10.109.10.8`)

### 2.1 Services discovered

| # | Service | Executable / Source | Role | DB | Port | Status |
|---|---|---|---|---|---|---|
| 1 | `PCH01_PLCMonitor_v2` | Go binary only | Reads Allen-Bradley PLC at `10.109.99.120`, publishes `plc.PCH01` to NATS | — | N/A | Live (had start errors historically) |
| 2 | `PCH01_ProductionMonitor_v2` | Source recovered (`source/production_monitor/`) | Event-driven shift summaries for VP1/VP2 | SQLite `production_v2.db`, `production_calendar.db` | 8082 | Live |
| 3 | `PCH01_DowntimeTracker` / `_v2` | Source recovered (`source/downtime_tracker/`) | VP1/VP2 stoppage tracking & reason entry | SQLite `downtime_tracker.db` + PostgreSQL `pch01_downtime` | 8083 | Live (v2 active) |
| 4 | `PCH01_ReportingAPI` / `_v2` | **Binary only** | Unified REST API merging calendar + downtime data | SQLite read-only | 8084 | Paused / live (two versions) |
| 5 | Alarm Manager | **Binary only** | Alarm conditions & notifications | SQLite `alarm_data.db` | — | NOT deployed yet (source recovered but needs refactor) |
| 6 | Dashboard (v1.1) | Source recovered (`source/dashboard/`) | Web UI for VP1/VP2/HMPS | SQLite direct read | 8081 | Live on dev machine historically |
| 7 | `HMPS_Publisher` | Source recovered (`source/hmps_publisher_recovered/`) | OPC UA → NATS for HMPS line | — | N/A | Live but HMPS PLC offline |
| 8 | `HMPS_DowntimeTracker` | Source recovered (`source/downtime_tracker/` HMPS mode) | HMPS stoppage tracking | PostgreSQL `hmps_production` | 8085 | Live & healthy |
| 9 | `Filler820_Publisher` | Source (`source/filler820_publisher/`) | OPC UA → NATS for Filler 820 | — | N/A | Running locally only |
| 10 | `Filler820_Monitor` | Source (`source/filler820_monitor/`) | Filler 820 shift & downtime tracking | PostgreSQL `filler820_production` | 8086 | Running locally only |
| 11 | `FillerRebuilt_Publisher` | Source (`source/filler_rebuilt_publisher/`) | OPC UA → NATS for Filler Rebuilt | — | N/A | Running locally only |
| 12 | `FillerRebuilt_Monitor` | Source (`source/filler_rebuilt_monitor/`) | Filler Rebuilt shift & downtime tracking | PostgreSQL `filler_rebuilt_production` | 8087 | Running locally only |
| 13 | `PLC NATS Service` (Python) | Source copied (`source/plc_nats_service_python/`) | Python PyInstaller publisher for PCH01/HMPS/KS_Line/Retort | — | N/A | Live — superseded by Go publishers |
| 14 | `PLC DataLogger` / `PLC Monitoring System` | Unknown | Retort / KS_Line related | PostgreSQL `plc_data` | — | Live — separate retort project |
| 15 | `postgresql-x64-15` | EDB install | PostgreSQL server | All PG databases | 5432 | Live |
| 16 | NATS Server | Binary | Message broker | — | 4222 | Live |

### 2.2 Source code availability

| Service | Source available | Notes |
|---|---|---|
| `plc_monitor` (PCH01) | ⚠️ Partial | `source/plc_nats_service_python/` is the Python live service; original Go `plc_monitor` source may be in `source/` but unverified |
| `production_monitor` | ✅ Yes | Recovered Feb 2026 version; SQLite only, emoji/verbose logging still present |
| `downtime_tracker` | ✅ Yes | Dual SQLite/PostgreSQL mode; supports PCH01 and HMPS |
| `reporting_api` | ❌ **No** | Only `reporting_api_production.exe` exists in `reporting_api/` |
| `alarm_manager` | ✅ Recovered | Recovered Oct 2025 version; needs refactor before deployment |
| `dashboard` (port 8081) | ✅ Yes | Recovered Mar 2026 version; uses Gin, reads SQLite directly |
| `plant_dashboard` | ✅ Yes | New unified proxy dashboard (port 8090) |
| `filler820_publisher` | ✅ Yes | Modern pattern |
| `filler820_monitor` | ✅ Yes | Modern pattern |
| `filler_rebuilt_publisher` | ✅ Yes | Modern pattern |
| `filler_rebuilt_monitor` | ✅ Yes | Modern pattern |
| `hmps_publisher` (correct) | ✅ Yes | `source/hmps_publisher_recovered/` — correct flat payload |
| `hmps_downtime_tracker` | ✅ Yes | Same `source/downtime_tracker/` with HMPS config |
| `opc_browser` | ✅ Yes | Utility for tag browsing |

### 2.3 Current data stores on `10.109.10.8`

| Database | Engine | Status | Purpose |
|---|---|---|---|
| `plc_data` | PostgreSQL | 🟢 Active | Retort batch monitor (28M+ readings) |
| `hmps_production` | PostgreSQL | 🟢 Active | HMPS downtime + daily reports |
| `filler820_production` | PostgreSQL | 🟡 To create | Filler 820 shift/downtime (not yet on server) |
| `filler_rebuilt_production` | PostgreSQL | 🟡 To create | Filler Rebuilt shift/downtime (not yet on server) |
| `pch01_downtime` | PostgreSQL | 🟡 Stale | PCH01 VP1/VP2 downtime (last write 2026-04-14) |
| `pch01_production` | PostgreSQL | 🔴 Empty | Created but never populated |
| `pch01_alarms` | PostgreSQL | 🔴 Empty | Created but never populated |
| `production_v2.db` | SQLite | 🟡 Legacy | PCH01 production shift summaries |
| `production_calendar.db` | SQLite | 🟡 Legacy | Calendar reconciliation data |
| `downtime_tracker.db` | SQLite | 🟡 Legacy | PCH01 downtime events |
| `alarm_data.db` | SQLite | 🟡 Legacy | Alarm manager data |

---

## 3. Target Architecture for `10.109.10.11`

### 3.1 Design principles

1. **One pattern for every machine:** OPC UA publisher → NATS → monitor → PostgreSQL.
2. **No SQLite for production services:** All operational data in PostgreSQL 15.
3. **Single dashboard entry point:** `plant_dashboard` on port `8090` proxies all machine APIs.
4. **No duplicate services:** One version of each service only.
5. **No Python PLC bridge:** Retire `plc_nats_service_python` once PCH01 Go publisher is verified.
6. **NATS stays central:** All inter-service communication via NATS on `10.109.10.11:4222`.
7. **Consistent deployment:** Every service installed via NSSM with structured logs, restart policy, and service dependencies.
8. **Read-only reporting replica:** Optionally keep `10.109.10.8` PostgreSQL as a streaming replica source for historical data.

### 3.2 Target service map

```
[PLCs / OPC UA sources]
    │
    ├─ PCH01 Allen-Bradley 10.109.99.120  ──→ TopServer 6 OPC UA (10.109.10.8:49320)
    ├─ HMPS PLC                           ──→ TopServer 6 OPC UA
    ├─ Filler 820 Allen-Bradley 10.109.99.127 ──→ TopServer 6 OPC UA
    ├─ Filler Rebuilt                     ──→ TopServer 6 OPC UA
    └─ KS_Line / Retort / future devices  ──→ TopServer 6 OPC UA

[10.109.10.11 — New automation server]

    OPC UA endpoint: opc.tcp://10.109.10.8:49320 (reads still via TopServer on .8)
            │
    ┌───────▼────────────────────────────────────────────┐
    │  Publishers (one per PLC/device)                   │
    │  - pch01_publisher          → topic plc.PCH01      │
    │  - hmps_publisher           → topic plc.HMPS       │
    │  - filler820_publisher      → topic plc.Filler820  │
    │  - filler_rebuilt_publisher → topic plc.FillerRebuilt│
    │  - future: ks_line_publisher, retort_publisher     │
    └───────┬────────────────────────────────────────────┘
            │ NATS nats://10.109.10.11:4222
    ┌───────▼────────────────────────────────────────────┐
    │  Monitors (one per device)                         │
    │  - pch01_monitor         → db pch01_production     │
    │  - hmps_downtime_tracker → db hmps_production      │
    │  - filler820_monitor     → db filler820_production │
    │  - filler_rebuilt_monitor→ db filler_rebuilt_production│
    │  Each exposes REST API on assigned port            │
    └───────┬────────────────────────────────────────────┘
            │
    ┌───────▼────────────────────────────────────────────┐
    │  Unified Dashboard                                 │
    │  - plant_dashboard on port 8090                    │
    │  - Proxies /proxy/pch01, /proxy/hmps, /proxy/f820, │
    │    /proxy/frb, /proxy/reports                      │
    └────────────────────────────────────────────────────┘

    Supporting services:
    - postgresql-x64-15 on port 5432
    - NATS Server on port 4222
    - reporting_api_v2 (rebuilt) on port 8084 — reads PostgreSQL only
    - cloud_relay (future off-site relay) pushes to shared hosting
```

### 3.3 Port register (target)

| Port | Service | Device / Scope |
|---|---|---|
| 5432 | PostgreSQL 15 | All databases |
| 4222 | NATS Server | Messaging |
| 8082 | `pch01_monitor` | PCH01 VP1/VP2 shift summary |
| 8083 | `pch01_downtime_tracker` | PCH01 VP1/VP2 downtime & reasons |
| 8084 | `reporting_api_v2` | Unified reporting (PostgreSQL-backed) |
| 8085 | `hmps_downtime_tracker` | HMPS downtime |
| 8086 | `filler820_monitor` | Filler 820 |
| 8087 | `filler_rebuilt_monitor` | Filler Rebuilt |
| 8090 | `plant_dashboard` | Unified dashboard proxy |
| 8091 | *(reserved)* | Future internal reporting service or health aggregator |

---

## 4. Upgrade Opportunities Per Service

### 4.1 PCH01 Publisher & Monitor (biggest upgrade opportunity)

**Current state:**
- `PCH01_PLCMonitor_v2` reads EtherNet/IP directly from Allen-Bradley PLC and publishes to NATS.
- `PCH01_ProductionMonitor_v2` is SQLite-based, has emoji/verbose logging, and uses a custom event-driven shift boundary.
- `PCH01_DowntimeTracker_v2` supports dual SQLite/PostgreSQL but has accumulated config variants.

**Proposed upgrade:**
- Create a new `pch01_publisher` using the modern OPC UA publisher pattern (like `filler820_publisher`).
  - Reads PCH01 tags from TopServer 6 OPC UA (`opc.tcp://10.109.10.8:49320`) instead of direct EtherNet/IP.
  - Uses the same flat `plc`/`tags` payload contract.
  - CSV-driven tag list.
- Create a new `pch01_monitor` using the modern monitor pattern (like `filler820_monitor`).
  - PostgreSQL `pch01_production` database.
  - Standard shift tracking, downtime events, live API.
  - No SQLite.
- Merge downtime tracking into `pch01_monitor` (single service per device) OR keep a separate `pch01_downtime_tracker` if reason-entry UI needs separation.
  - Recommendation: **single `pch01_monitor`** because the modern pattern already handles downtime.

**Benefits:**
- Consistent with Filler 820 / Filler Rebuilt / HMPS.
- Easier to maintain (one codebase pattern).
- PostgreSQL enables better queries, replication, and reporting.
- Removes dependency on legacy direct PLC driver.

**Risks:**
- Need to verify all 68 PCH01 tags are available via TopServer OPC UA.
- Shift-boundary logic differs from old production monitor (07:00/19:00 vs PLC `Shift_Day` index).
- Need to migrate historical SQLite data if required.

### 4.2 HMPS Publisher & Downtime Tracker

**Current state:**
- `HMPS_Publisher` is live but HMPS PLC offline.
- `HMPS_DowntimeTracker` is live and healthy.
- Both use the modern pattern already.

**Proposed upgrade:**
- Redeploy unchanged on `10.109.10.11`.
- Update NATS URL from `10.109.10.8` to `10.109.10.11`.
- Update PostgreSQL DSN from `10.109.10.8` to `10.109.10.11`.
- Stop/remove the Python `plc_nats_service_python` HMPS publisher on `.8` once verified.

### 4.3 Filler 820 & Filler Rebuilt

**Current state:**
- Running locally on dev machine only.
- Modern pattern, PostgreSQL-backed.

**Proposed upgrade:**
- Deploy to `10.109.10.11` as-is.
- Create PostgreSQL databases `filler820_production` and `filler_rebuilt_production` on `.11`.
- Update NATS and PostgreSQL URLs.

### 4.4 Reporting API

**Current state:**
- Source code lost; only binary exists.
- Reads SQLite `production_calendar.db` + `downtime_tracker.db`.

**Proposed upgrade:**
- **Rebuild from scratch** as `reporting_api_v2`.
- Connect only to PostgreSQL on `10.109.10.11`.
- Provide endpoints:
  - `/api/production/daily` — shift summaries per machine
  - `/api/downtime/events` — downtime events per machine
  - `/api/downtime/summary` — aggregated downtime
  - `/api/reports/efficiency` — efficiency trends
  - `/api/health`
- Use the same flat JSON contract as monitors.
- Serve as data source for `plant_dashboard` analytics and the off-site dashboard relay.

### 4.5 Dashboard

**Current state:**
- `dashboard_production.exe` (port 8081) uses Gin and reads SQLite directly.
- `plant_dashboard` (port 8090) is a modern proxy dashboard but only covers F820/HMPS.

**Proposed upgrade:**
- **Retire `dashboard_production.exe`.**
- Extend `plant_dashboard` to cover PCH01 VP1/VP2, Filler 820, Filler Rebuilt, HMPS.
- Add VP1/VP2 page module (`page-vp.js`) and connect via `/proxy/pch01`.
- Add analytics/trends page using Reporting API v2.

### 4.6 Alarm Manager

**Current state:**
- Source recovered but not deployed.
- Original design used SQLite.

**Proposed upgrade:**
- Refactor to use PostgreSQL `pch01_alarms`.
- Subscribe to NATS topics and generate alarm events.
- Provide alarm API consumed by `plant_dashboard` for badge/notifications.
- Defer to Phase 3 unless alarms are urgently needed.

### 4.7 NATS Server

**Current state:**
- Runs on `10.109.10.8:4222`.

**Proposed upgrade:**
- Install NATS Server on `10.109.10.11:4222`.
- Cluster with `.8` only if high availability is required (otherwise migrate cleanly).
- Use NATS configuration file with JetStream disabled unless needed.

### 4.8 PostgreSQL

**Current state:**
- Not installed on `10.109.10.11`.

**Proposed upgrade:**
- Install PostgreSQL 15 as documented in `HISTORICAL_REPORTING_SERVER_PHASE1.md`.
- Create databases:
  - `pch01_production`
  - `hmps_production`
  - `filler820_production`
  - `filler_rebuilt_production`
  - `pch01_alarms` (Phase 3)
  - `reporting_api` (Phase 3, optional)
- Configure logical replication or scheduled ETL from `10.109.10.8` for historical backfill.

---

## 5. Phased Migration Plan

### Phase 0 — Foundation on `10.109.10.11` (no impact on `.8`)

1. Install PostgreSQL 15 on `10.109.10.11` per `HISTORICAL_REPORTING_SERVER_PHASE1.md`.
2. Install NATS Server on `10.109.10.11:4222`.
3. Create empty target databases.
4. Configure firewall: allow plant subnet to 5432 and 4222; block external.
5. Verify connectivity from dev machine and from `10.109.10.8`.

**Deliverable:** `10.109.10.11` is a ready automation platform.

### Phase 1 — Modern services that already exist (low risk)

1. Deploy `filler820_publisher` + `filler820_monitor` to `.11`.
2. Deploy `filler_rebuilt_publisher` + `filler_rebuilt_monitor` to `.11`.
3. Deploy `hmps_publisher` + `hmps_downtime_tracker` to `.11`.
4. Update configs to point at `.11` NATS and PostgreSQL.
5. Run side-by-side with `.8` services (no cutover yet).
6. Validate data flows and API endpoints.

**Deliverable:** All modern device services running on `.11`, writing to local PostgreSQL.

### Phase 2 — Rebuild PCH01 services (medium risk)

1. Build new `pch01_publisher` using TopServer OPC UA.
   - Reuse `filler820_publisher` skeleton.
   - Create `config/tags.csv` from `plc_monitor/plc_data/PCH01.csv`.
2. Build new `pch01_monitor` using `filler820_monitor` skeleton.
   - Adapt `decodeSnapshot()` for VP1/VP2 tags.
   - Preserve critical legacy logic: shift boundary, pouch counters, efficiency calculation.
3. Build or adapt downtime tracking into `pch01_monitor`.
4. Migrate historical VP1/VP2 downtime from SQLite `downtime_tracker.db` to PostgreSQL `pch01_downtime`.
5. Test thoroughly against live PLC data while `.8` services remain authoritative.

**Deliverable:** PCH01 automation fully rebuilt on `.11`, ready for cutover.

### Phase 3 — Reporting API & Unified Dashboard (medium risk)

1. Rebuild `reporting_api_v2` in Go.
2. Extend `plant_dashboard` with VP1/VP2 page and analytics.
3. Configure `plant_dashboard` proxy targets to `.11` services.
4. Add health aggregator / service status page.

**Deliverable:** Single dashboard and API for all machines on `.11`.

### Phase 4 — Cutover from `.8` to `.11` (high risk, maintenance window required)

1. Schedule maintenance window.
2. Stop old services on `.8`:
   - `PCH01_PLCMonitor_v2`
   - `PCH01_ProductionMonitor_v2`
   - `PCH01_DowntimeTracker_v2`
   - `PCH01_ReportingAPI_v2`
   - `HMPS_Publisher`, `HMPS_DowntimeTracker`
   - Optionally `PLC NATS Service` Python bridge.
3. Ensure all OPC UA/PLC connections are picked up by `.11` publishers.
4. Switch dashboard URLs / DNS to `.11`.
5. Monitor for 24–48 hours with rollback plan ready.

**Deliverable:** `10.109.10.11` is the live automation server.

### Phase 5 — Historical backfill & decommission `.8` automation (low risk)

1. Backfill historical SQLite/PostgreSQL data from `.8` into `.11`.
2. Keep `.8` PostgreSQL as a warm standby or reporting replica if desired.
3. Remove retired Windows services from `.8`.
4. Document final architecture.

**Deliverable:** Clean, upgraded, single-version deployment.

---

## 6. Risks & Mitigations

| Risk | Impact | Mitigation |
|---|---|---|
| TopServer OPC UA on `.8` cannot serve all PCH01 tags | High | Browse tags with `opc_browser` before building `pch01_publisher`; keep legacy PLC monitor as fallback |
| New PCH01 monitor efficiency/shift logic differs from legacy | High | Run both in parallel for 1+ weeks; compare reports before cutover |
| Downtime reason entry UI regression | Medium | Port the validated downtime.js workflow; test operator station thoroughly |
| Reporting API source lost | Medium | Rebuild a simpler, PostgreSQL-only API; not a 1:1 port |
| NATS/PostgreSQL on `.11` unavailable during cutover | High | Set services to auto-restart; keep `.8` services stopped but configured for rapid rollback |
| Plant floor operators confused by new dashboard URL | Low | Use DNS alias; keep old URL redirect during transition |
| Retort/KS_Line services still on `.8` | Medium | Keep Python PLC service or migrate retort separately; do not mix scopes |

---

## 7. Open Decisions

Before implementation, please confirm:

1. **Cutover strategy:** Big-bang maintenance window, or gradual machine-by-machine cutover?
2. **TopServer OPC UA:** Can all PCH01 tags be browsed at `opc.tcp://10.109.10.8:49320`? Should I run `opc_browser` against it now?
3. **Historical data:** Must all SQLite/PostgreSQL history be migrated, or is a fresh start acceptable?
4. **PCH01 downtime UI:** Should downtime reason entry be part of `pch01_monitor`, or a separate `pch01_downtime_tracker` service?
5. **Alarm manager:** Required in Phase 2, or defer to Phase 3/4?
6. **Off-site dashboard:** Should the new `cloud_relay` source from `.11` instead of `.8`?
7. **Retort / KS_Line:** Out of scope, or should `.11` also take over `plc_data`/`hmi_db` workloads?
8. **Service account:** LocalSystem for NSSM services, or dedicated `PCH01Service` account?
9. **Backup/DR:** Should `.8` remain a warm standby PostgreSQL replica after cutover?

---

## 8. Recommended Next Steps

1. **Approve this proposal** (or comment on decisions above).
2. **Rename branch** from `feature/historical-reporting-server` to `feature/migrate-to-10.109.10.11`.
3. **Execute Phase 0:** Install PostgreSQL + NATS on `10.109.10.11`.
4. **Verify OPC UA tag availability** for PCH01 using `opc_browser`.
5. **Begin Phase 1** by deploying the modern device services that already have source code.

---

## 9. Change Log

| Date | Change |
|---|---|
| 2026-07-28 | Document created after scope changed from historical-only server to full automation replacement |
