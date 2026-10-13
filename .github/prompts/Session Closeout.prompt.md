---
description: Close a PCH01 Production Monitoring session by recording verified state, decisions, blockers, changed files, and the exact next action.
---

**Created:** 2026-10-12 08:55 SAST  
**Last verified:** 2026-10-12 08:55 SAST  

---

Follow this workflow exactly. Do not modify production systems.

1. Read [`master.md`](../../master.md).
2. Read the current top section of [`REVISIONS.md`](../../REVISIONS.md).
3. Inspect the current repository worktree status.
4. Identify the next available session filename using `sessions/YYYY-MM-DD-01_topic.md` numbering.
5. Create a session record with:
   - `Created`, `Last verified`, `Status`, and `Author` metadata
   - Executive summary
   - Operational status: Complete, Interrupted, or Blocked
   - Objective and outcome
   - Decisions made
   - Files changed
   - Tests and verification, including scope and timestamp
   - Open issues and blockers
   - Exact next action
   - Worktree status
   - Detailed notes only where they are useful for future work
6. Update [`master.md`](../../master.md):
   - Refresh `Last updated`
   - Update the active objective and status
   - Record blockers and the exact next action
   - Link the new session in `Last session`
   - Add the new session to `History Index`
7. Update [`REVISIONS.md`](../../REVISIONS.md) only when implementation or configuration changes occurred. Do not create a revision entry for a documentation-only session unless it materially changes project behavior or process.
8. Verify that all new Markdown has the required timestamp header and that links are valid.

Do not:

- Automatically stage or commit files.
- Rewrite or delete historical session records.
- Treat Copilot memory as authoritative over current repository-visible records.
- Claim that local verification proves production deployment.
