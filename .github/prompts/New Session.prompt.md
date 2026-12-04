---
description: Start a PCH01 Production Monitoring session by loading the active ledger, recent session summaries, project memory, and relevant documentation.
---

Follow this workflow before proceeding with the user's task:

1. Read [`master.md`](../../master.md) first.
2. Read the current top section of [`REVISIONS.md`](../../REVISIONS.md).
3. Check the repository worktree status.
4. **Query the session knowledge database** (new approach):
   - Run: `.\session-knowledge-manager.ps1 summary` to display recent sessions, blockers, findings, and bookmarked pivots
   - Review any bookmarked documents (timestamped references for ongoing projects)
   - Check for active blockers that may affect current work
5. Read the compact summary sections of the last three meaningful records in [`sessions/`](../../sessions/), when they exist.
6. Gather relevant context from:
   - [`session_knowledge.json`](../../session_knowledge.json) — structured session data (findings, blockers, pivots, decisions)
   - /memories/repo/pch01-project-overview.md
   - any /memories/session/ notes
   - [`README.md`](../../README.md)
   - [`docs/README.md`](../../docs/README.md)
   - [`PROJECT_RECOVERY.md`](../../PROJECT_RECOVERY.md)
   - [`DOCUMENTATION_INDEX.md`](../../DOCUMENTATION_INDEX.md)
   - [`docs/OFFSITE_DASHBOARD_PLAN.md`](../../docs/OFFSITE_DASHBOARD_PLAN.md) — active off-site website workstream
   - any other nearby docs needed for the current task

7. Summarize before acting:
   - current project state
   - active objective
   - active workstream
   - blockers and assumptions (from session knowledge database)
   - bookmarked pivots and their status
   - live-server safety rules
   - exact next action
8. Only after the summary, proceed with the user's task.

Project safety:
- Treat the server at 10.109.10.8 as live production.
- Do not stop, restart, reconfigure, or deploy anything on the server without an explicit maintenance window.
- Work on the dev machine and local workspace only unless the user says otherwise.
- Do not treat Copilot memory as authoritative when it conflicts with repository-visible records or current verification.
