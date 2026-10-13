---
description: Start a PCH01 Production Monitoring session by loading the active ledger, recent session summaries, project memory, and relevant documentation.
---

Follow this workflow before proceeding with the user's task:

1. Read [`master.md`](../../master.md) first.
2. Read the current top section of [`REVISIONS.md`](../../REVISIONS.md).
3. Check the repository worktree status.
4. Read the compact summary sections of the last three meaningful records in [`sessions/`](../../sessions/), when they exist.
5. Gather relevant context from:
- /memories/repo/pch01-project-overview.md
- any /memories/session/ notes
- [`README.md`](../../README.md)
- [`docs/README.md`](../../docs/README.md)
- [`PROJECT_RECOVERY.md`](../../PROJECT_RECOVERY.md)
- [`DOCUMENTATION_INDEX.md`](../../DOCUMENTATION_INDEX.md)
- [`docs/OFFSITE_DASHBOARD_PLAN.md`](../../docs/OFFSITE_DASHBOARD_PLAN.md) — active off-site website workstream
- any other nearby docs needed for the current task

6. Summarize before acting:
   - current project state
   - active objective
   - active workstream
   - blockers and assumptions
   - live-server safety rules
   - exact next action
7. Only after the summary, proceed with the user's task.

Project safety:
- Treat the server at 10.109.10.8 as live production.
- Do not stop, restart, reconfigure, or deploy anything on the server without an explicit maintenance window.
- Work on the dev machine and local workspace only unless the user says otherwise.
- Do not treat Copilot memory as authoritative when it conflicts with repository-visible records or current verification.
