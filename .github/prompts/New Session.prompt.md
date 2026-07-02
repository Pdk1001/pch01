---
description: Bootstrap a new PCH01 Production Monitoring session by loading repo memory, session memory, and core project docs.
---
When this prompt is used, first gather context from:
- /memories/repo/pch01-project-overview.md
- any /memories/session/ notes
- README.md
- docs/README.md
- PROJECT_RECOVERY.md
- docs/OFFSITE_DASHBOARD_PLAN.md  ← active workstream: off-site website (PHP shared hosting + Go relay)
- any other nearby docs needed for the current task

Then:
- summarize the current project state, active workstream, and constraints
- call out live-server safety rules and any deployment risks
- only after that, proceed with the user's task

Project safety:
- Treat the server at 10.109.10.8 as live production.
- Do not stop, restart, reconfigure, or deploy anything on the server without an explicit maintenance window.
- Work on the dev machine and local workspace only unless the user says otherwise.
