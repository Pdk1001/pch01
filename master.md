# Project Master Context Ledger

**Created:** 2026-10-12 08:55 SAST  
**Last verified:** 2026-12-18 07:38 SAST  
**Last updated:** 2026-12-18 12:30 SAST  
**Status:** Partial — real-data dashboard and publisher fix  
**Owner:** PCH01 Production Monitoring

---

## Active Context Anchor

- **Objective:** Show live, trustworthy data for every machine on the local unified dashboard (fillers, HMPS, VP1/VP2, water).
- **Current state:** Partial at 2026-12-17 15:18 SAST. The dashboard shows real data only: mock fallback removed, `production_metrics` (seed rows only) no longer read, and Analytics/Reporting built on `shift_summaries`, `downtime_events` and `hmps_daily_reports`. Machines without live NATS show OFFLINE, VP1/VP2 included, with real shift figures and a pouches/hr rate. The HMPS page shows product type and carton format from controller tags. HMPS Analytics includes the current production day from live timers; the first local HMPS daily report (2026-12-17) was written at 07:08 on 2026-12-18. Reporting has a shift picker for any past shift, CSV export and a print-to-PDF layout, and lists stops that run across a shift change. All `init.sql` seed rows removed from the file and the local databases. gologix_publisher no longer crashes after a failed PLC reconnect.
- **Immediate next action:** On .8, with someone who has access: read the HMPS publisher log for read errors, test the route from .8 to 192.168.1.113, and identify the program publishing `plc.PCH01`.
- **Active blockers:** The .8 HMPS publisher runs but publishes empty messages (`"tags":{}`), so the .8 tracker has recorded nothing since 2026-09-04; most likely no route from .8 to 192.168.1.113. The .8 tracker also needs the unwrap fix. Filler 820 shift accumulators stay 0 (PLC `LastACC` bug; RSLogix and a maintenance window). Publishers default to production NATS; run locally with `-nats nats://localhost:4222`. Water STL not downloaded; pulse inputs held. The HMPS controller needs the Talk2m eCatcher VPN. No controller writes and no production deployment.
- **Git state (2026-12-18 12:30 SAST):** `27caa8b`, `76a8803`, `f3b0ea6`, `35eeddf`, `809c396`, `9652d07`, `e74f3eb` and closeout docs on `feature/phase-3-consolidation`, pushed to `origin` and `pch01`. Not merged to `master`.
- **Safety constraints:** Treat `10.109.10.8` as live production. Reads only; no writes to STL or configuration.
- **Work scope:** Development machine and local Docker containers.
- **Relevant files:**
  - [unified_dashboard aggregator.go](./source/unified_dashboard/aggregator.go)
  - [unified_dashboard reports.go](./source/unified_dashboard/reports.go)
  - [gologix_publisher publisher.go](./source/gologix_publisher/pkg/engine/publisher.go)
  - [downtime_tracker stoppage_monitor.go](./source/downtime_tracker/monitor/stoppage_monitor.go)
  - [hmps_ethernetip_publisher main.go](./source/hmps_ethernetip_publisher/main.go)
  - [filler820_monitor main.go](./source/filler820_monitor/main.go)
  - [water_utilities_monitor main.go](./source/water_utilities_monitor/main.go)
  - [water-schema.sql](./docker/postgres/water-schema.sql)
  - [Docker compose](./docker-compose.yml)
- **Last session:** [2026-12-17-01 Real-data dashboard and publisher fix](./sessions/2026-12-17-01_real-data-dashboard-and-publisher-fix.md) (current)
- **Last code revision:** `e74f3eb` Report shift picker, CSV and PDF export (2026-12-18)

## Operating Rules

1. Read this ledger before starting work.
2. Read the current top section of [REVISIONS.md](./REVISIONS.md).
3. Read the project instructions and only the relevant project documents.
4. Read the compact summaries of the last three meaningful sessions, when they exist.
5. Do not automatically read all historical sessions or raw diagnostic output.
6. Update this ledger when the objective, status, blocker, safety boundary, or next action changes.
7. Create a session record at a meaningful transition, interruption, block, or closeout—not merely because a calendar day ended.
8. Keep detailed history in [sessions/](./sessions/); keep this ledger concise.
9. Verify operational claims with a timestamp and scope. Local verification is not production verification.
10. Do not use Copilot memory as authoritative when it conflicts with current repository-visible records or current verification.

## Recent Decisions

- **2026-10-12:** Use a tiered context model: active ledger, lightweight revision entries, recent compact session summaries, monthly archives, and on-demand detailed history.
- **2026-10-12:** Do not install a global Git hook or require special commit prefixes for context lifecycle management.
- **2026-10-13:** Dashboard schema issues resolved by reconciling SQL queries to match actual pch01_monitor schema (shift_summaries and downtime_events).
- **2026-12-17:** The dashboard never invents figures: no mock fallback, no seed data, OFFLINE without live NATS. Analytics reports availability and MTBF only; performance, quality, OEE and targets are null because no source records them. Plant shifts are 07:00/19:00 Africa/Johannesburg. HMPS product = product type `Recipe_Indicator` plus carton format `Current_Product`; names in `machines.json`.
- **2026-12-15:** pch01_monitor keeps 8088 (live on .11); water_utilities_monitor moves to 8092. BOOL arrays are read as packed words (gologix cannot read single BOOL elements). Downtime tracker unwraps `{value, quality}` payloads.
- **2026-12-08:** Dashboard accepts NATS messages without a `machine` field; NATS data expires after 2 min, DB rows after 15 min are STALE. STRING tags stay disabled in publisher tag lists (gologix limitation).
- **2026-11-02:** Water STL uses a positional `AOI_DateTimeNow` call and `Date_Time_Structure` members `.Day` and `.Month`. The dashboard reads MN02; it does not write tags.

## Recent Session Summaries

- [2026-12-17-01 — Real-data dashboard and publisher fix](./sessions/2026-12-17-01_real-data-dashboard-and-publisher-fix.md)
- [2026-12-15-01 — HMPS stoppages and config fixes](./sessions/2026-12-15-01_hmps-stoppages-and-config-fixes.md)
- [2026-12-08-01 — Live filler and HMPS dashboard](./sessions/2026-12-08-01_live-filler-hmps-dashboard.md)
- [2026-12-04-01 — Commit and push water work](./sessions/2026-12-04-01_commit-and-push-water-work.md)
- [2026-11-03-03 — Mixer water monitor](./sessions/2026-11-03-03_mixer-water-monitor.md)
- [2026-11-03-02 — Water history service](./sessions/2026-11-03-02_water-history-service.md)
- [2026-11-02-01 — Water Utilities STL and live dashboard page](./sessions/2026-11-02-01_water-utilities-dashboard.md)
- [2026-10-13-03 — Dashboard data validation](./sessions/2026-10-13-03_dashboard-data-validation.md)
- [2026-10-13-02 — Stoppage logging diagnostic (fixed pch01_monitor config)](./sessions/2026-10-13-02_stoppage-logging-fix.md)

## History Index

- [2026-12-17 15:12 SAST — Real-data dashboard and publisher fix](./sessions/2026-12-17-01_real-data-dashboard-and-publisher-fix.md)
- [2026-12-15 08:27 SAST — HMPS stoppages and config fixes](./sessions/2026-12-15-01_hmps-stoppages-and-config-fixes.md)
- [2026-12-08 14:49 SAST — Live filler and HMPS dashboard](./sessions/2026-12-08-01_live-filler-hmps-dashboard.md)
- [2026-12-04 17:19 SAST — Commit and push water work](./sessions/2026-12-04-01_commit-and-push-water-work.md)
- [2026-11-02 15:20 SAST — Water Utilities STL and live dashboard page](./sessions/2026-11-02-01_water-utilities-dashboard.md)
- [2026-10-13 10:15 SAST — Dashboard Data Validation & Schema Fix](./DASHBOARD_DATA_VALIDATION_2026-10-13.md)
- [2026-10-13 06:57 SAST — Stoppage Logging Fix](./STOPPAGE_LOGGING_FIX_2026-10-13.md)
- [2026-10-13 04:00 SAST — Housekeeping Cleanup](./sessions/2026-10-13-01_housekeeping-cleanup.md)
