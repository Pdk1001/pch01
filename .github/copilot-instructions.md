# PCH01 Production Monitoring Workspace Instructions

⚠️ **DOCUMENTATION REQUIREMENT** — [Read DOCUMENTATION_STANDARDS.md](../docs/DOCUMENTATION_STANDARDS.md)  
**ALL new markdown documents MUST include timestamp headers.** See linked file for enforcement rules and examples.

**🔖 [DOCUMENTATION INDEX](../DOCUMENTATION_INDEX.md)** — Master bookmark for all date-stamped docs. Use this to navigate by task, timeline, or freshness.

Before starting any task, load project context from:
- /memories/repo/pch01-project-overview.md
- any /memories/session/ notes
- DOCUMENTATION_INDEX.md (date-stamped document guide)
- README.md
- docs/README.md
- PROJECT_RECOVERY.md
- docs/OFFSITE_DASHBOARD_PLAN.md  ← active workstream: off-site website (PHP shared hosting + Go relay)
- any nearby docs needed for the current task

Use that context to:
- summarize the current project state, active workstream, and constraints
- identify any live-server safety rules or deployment risks before making changes
- stay focused on the dev machine and local workspace unless the user explicitly authorizes server work

Project safety:
- Treat the server at 10.109.10.8 as live production.
- Do not stop, restart, reconfigure, or deploy anything on the server without an explicit maintenance window.
- Do not overwrite server executables, service configs, or databases without explicit authorization.
