# Project Master Context Ledger

**Created:** 2026-10-12 08:55 SAST  
**Last verified:** 2026-10-13 07:52 SAST  
**Last updated:** 2026-10-13 07:52 SAST  
**Status:** Ready  
**Owner:** PCH01 Production Monitoring

---

## Active Context Anchor

- **Objective:** Run and validate the complete local VP1/VP2 monitoring path, including persisted stoppages and reconciled reporting queries. Repository cleaned of legacy artifacts and clutter.
- **Current state:** `unified_dashboard_local.exe` (rebuilt 2026-10-13 06:56), Filler820/VP1/VP2 gologix publishers, Docker NATS, and Docker PostgreSQL all running locally. Dashboard uses correct unified schema for all 5 machines, decodes live NATS payloads, serves dashboards at `http://localhost:9000`, and correctly queries the migrated schema. Repository cleaned: 366+ MB of backup executables, logs, and obsolete code archived to `/archives/`. All active services verified operational post-cleanup. Commit: `bfdc1f4`.
- **Immediate next action:** Observe a real VP1 or VP2 running-to-stopped transition and verify database persistence, dashboard API output, and browser rendering. Test stoppage event creation, database storage, and UI display.
- **Active blockers:** No downtime row has been generated yet because all publishers started while machines were already running or stopped; event creation is transition-based and requires a running→stopped transition to be observed in real-time.
- **Safety constraints:** Treat `10.109.10.8` as live production. Do not stop, restart, reconfigure, deploy to, or overwrite production services, executables, databases, or configuration without explicit authorization and a maintenance window.
- **Work scope:** Development machine and repository only. No production-server changes are authorized by this ledger.
- **Relevant files:**
  - [Workspace instructions](./.instructions.md)
  - [Revision ledger](./REVISIONS.md)
  - [Documentation index](./DOCUMENTATION_INDEX.md)
  - [Context preservation assessment](./docs/CONTEXT_PRESERVATION_CAPABILITY_ASSESSMENT.md)
  - [Session-start prompt](./.github/prompts/New%20Session.prompt.md)
  - [Session-closeout prompt](./.github/prompts/Session%20Closeout.prompt.md)
- **Last session:** [Repository housekeeping and cleanup](./sessions/2026-10-13-01_housekeeping-cleanup.md), completed 2026-10-13 07:52 SAST.
- **Last code revision:** Added local `pch01_monitor` compatibility for wrapped VP1/VP2 payloads, shared-topic message merging, local schema migration, and local configuration; dashboard stoppage wiring and VP1/VP2 presentation fixes remain in place. Unified Dashboard and monitor tests pass.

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
- **2026-10-12:** Keep VP1/VP2 monitoring and stoppage validation local until reporting schema reconciliation and a real transition test are complete; no production deployment has been authorized.

## Recent Session Summaries

- [2026-10-12-01 — Context workflow setup](./sessions/2026-10-12-01_context-workflow-setup.md)
- [2026-10-12-02 — Local VP1/VP2 monitoring and dashboard corrections](./sessions/2026-10-12-02_local-vp-monitoring.md)

## History Index

- [2026-10-12 09:00 SAST — Context workflow setup](./sessions/2026-10-12-01_context-workflow-setup.md)
- [2026-10-12 14:57 SAST — Local VP1/VP2 monitoring and dashboard corrections](./sessions/2026-10-12-02_local-vp-monitoring.md)
