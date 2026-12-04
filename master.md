# Project Master Context Ledger

**Created:** 2026-10-12 08:55 SAST  
**Last verified:** 2026-11-03 14:50 SAST  
**Last updated:** 2026-11-03 14:50 SAST  
**Status:** Partial — local mixing-tank monitor  
**Owner:** PCH01 Production Monitoring

---

## Active Context Anchor

- **Objective:** Monitor KS Line and Main Line mixing-tank water counters on the local dashboard, instead of relying on the stuck utility meter.
- **Current state:** Partial at 2026-11-03 14:50 SAST. The local Water page reads Main Line MN02 at 10.109.99.100 and KS Line at 10.109.99.124. Monitor shows lifetime totals and one row per mixer. Technical holds the utility meter and raw tags. Sidebar navigation matches the machine pages. History service on port 8088 is unchanged and still rolls up the utility meter only.
- **Immediate next action:** Watch a live fill. If a dose counter advances, keep those tags. Do not add them to cost history until a fill is seen.
- **Active blockers:** KS Mixer 1 pulse is held on. Main Line shared pulse is also on, although `MixerWaterTotal` still moved during monitoring. `Elapsed_Hours_Today` remains 0. No controller writes and no production deployment.
- **Safety constraints:** Treat `10.109.10.8` as live production. Reads only; no writes to STL or configuration.
- **Work scope:** Development machine and local Docker containers.
- **Relevant files:**
  - [water_utilities_monitor main.go](./source/water_utilities_monitor/main.go)
  - [water-schema.sql](./docker/postgres/water-schema.sql)
  - [Docker compose](./docker-compose.yml)
- **Last session:** [2026-11-03-03 Mixer water monitor](./sessions/2026-11-03-03_mixer-water-monitor.md) (current)
- **Last code revision:** water_utilities_monitor service built, running, and persisting samples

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
- **2026-11-02:** Water STL uses a positional `AOI_DateTimeNow` call and `Date_Time_Structure` members `.Day` and `.Month`. The dashboard reads MN02; it does not write tags.

## Recent Session Summaries

- [2026-11-03-03 — Mixer water monitor](./sessions/2026-11-03-03_mixer-water-monitor.md)
- [2026-11-03-02 — Water history service](./sessions/2026-11-03-02_water-history-service.md)
- [2026-11-02-01 — Water Utilities STL and live dashboard page](./sessions/2026-11-02-01_water-utilities-dashboard.md)
- [2026-10-13-03 — Dashboard data validation](./sessions/2026-10-13-03_dashboard-data-validation.md)
- [2026-10-13-02 — Stoppage logging diagnostic (fixed pch01_monitor config)](./sessions/2026-10-13-02_stoppage-logging-fix.md)

## History Index

- [2026-11-02 15:20 SAST — Water Utilities STL and live dashboard page](./sessions/2026-11-02-01_water-utilities-dashboard.md)
- [2026-10-13 10:15 SAST — Dashboard Data Validation & Schema Fix](./DASHBOARD_DATA_VALIDATION_2026-10-13.md)
- [2026-10-13 06:57 SAST — Stoppage Logging Fix](./STOPPAGE_LOGGING_FIX_2026-10-13.md)
- [2026-10-13 04:00 SAST — Housekeeping Cleanup](./sessions/2026-10-13-01_housekeeping-cleanup.md)
