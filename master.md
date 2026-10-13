# Project Master Context Ledger

**Created:** 2026-10-12 08:55 SAST  
**Last verified:** 2026-10-13 10:15 SAST  
**Last updated:** 2026-10-13 10:15 SAST  
**Status:** ✅ Data Validation Complete  
**Owner:** PCH01 Production Monitoring

---

## Active Context Anchor

- **Objective:** Verify dashboard data accuracy against live database for VP1/VP2 stoppages. All systems operational with correct schema alignment and uptime calculations.
- **Current state:** Dashboard API endpoints now return accurate reporting data with calculated uptime metrics. VP1 shows 84.82% uptime (16 active stoppages), VP2 shows 77.26% uptime (24 active stoppages). All SQL queries reconciled to match unified schema. Machine IDs normalized to uppercase (VP1/VP2). All 5 machines' data correct in live browser dashboard.
- **Immediate next action:** Visual verification of dashboard Reporting page displays correct metrics. Test Analytics page OEE/Availability calculations. Monitor real-time stoppage event capture as machines transition.
- **Active blockers:** None - system fully operational. Produced count = 0 in database is expected (pch01_monitor only tracks time metrics, not pouch counts).
- **Safety constraints:** Treat `10.109.10.8` as live production. No changes authorized without explicit maintenance window.
- **Work scope:** Development machine and repository only.
- **Relevant files:**
  - [Dashboard Data Validation Report](./DASHBOARD_DATA_VALIDATION_2026-10-13.md) ← Latest diagnostic
  - [Stoppage Logging Fix](./STOPPAGE_LOGGING_FIX_2026-10-13.md) (root cause from prior session)
  - [Repository Master Index](./DOCUMENTATION_INDEX.md)
- **Last session:** Dashboard schema reconciliation and data validation (in progress).
- **Last code revision:** Fixed aggregator.go SQL queries + machines.json ID casing. Added uptime calculation from running/stopped seconds.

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

## Recent Session Summaries

- [2026-10-13-02 — Stoppage logging diagnostic (fixed pch01_monitor config)](./sessions/2026-10-13-02_stoppage-logging-fix.md)
- [2026-10-13-01 — Repository housekeeping and cleanup](./sessions/2026-10-13-01_housekeeping-cleanup.md)
- [2026-10-12-02 — Local VP1/VP2 monitoring and dashboard corrections](./sessions/2026-10-12-02_local-vp-monitoring.md)

## History Index

- [2026-10-13 10:15 SAST — Dashboard Data Validation & Schema Fix](./DASHBOARD_DATA_VALIDATION_2026-10-13.md)
- [2026-10-13 06:57 SAST — Stoppage Logging Fix](./STOPPAGE_LOGGING_FIX_2026-10-13.md)
- [2026-10-13 04:00 SAST — Housekeeping Cleanup](./sessions/2026-10-13-01_housekeeping-cleanup.md)
