# NEW SESSION / CLOSE SESSION WORKFLOW GUIDE
**Created:** 2026-11-02 07:23 SAST

## Overview

Two new user-friendly scripts automate the session lifecycle with prompts and context loading:

- **`new-session.ps1`** — Start a new session with automatic context loading from previous sessions
- **`close-session.ps1`** — Close and document the current session with prompts for findings, blockers, and summary

Together, these replace manual session management with a structured, interactive workflow.

---

## Quick Start

### Starting a New Session

```powershell
.\new-session.ps1
```

This will:
1. Display a summary of recent sessions and findings (last 30 days by default)
2. Prompt you to enter:
   - **Session objective** — What you're working on today
   - **Pivot** — Which workstream (Off-site Dashboard, Core Monitoring, Utilities Tracking, or new)
   - **Workspace path** — Where you're working (default: current directory)
3. Auto-generate a session ID (e.g., `2026-11-02-01`)
4. Start the session and display quick command reference

**Example:**
```
==============================================
 PCH01 PRODUCTION MONITORING - NEW SESSION
 2026-11-02 07:25:00

==============================================

Loading context from previous sessions (last 30 days)...

Recent Sessions (last 30 days): None yet

--- Start New Session ---

Session objective: Fix dashboard uptime calculations
Available pivots:
  - Off-site Dashboard
  - Core Monitoring
  - Utilities Tracking
Pivot (default: Core Monitoring): Core Monitoring
Workspace path (default: current):
Starting session...

OK Session started: 2026-11-02-01
Session started successfully!
```

### Closing a Session

```powershell
.\close-session.ps1 2026-11-02-01
```

This will:
1. Load the session details
2. Show activity summary (findings and blockers logged)
3. Prompt to add any final findings or blockers
4. Prompt for completion status (completed/partial/blocked/interrupted)
5. Prompt for a session summary
6. Close the session and log final statistics

**Example:**
```
==============================================
 PCH01 SESSION CLOSEOUT
 2026-11-02 07:28:15

==============================================

Session: 2026-11-02-01
Objective: Fix dashboard uptime calculations
Pivot: Core Monitoring
Started: 2026-11-02 07:25:30

Session Activity:
  Findings logged: 2
  Blockers logged: 0

--- Log Any Remaining Findings ---
Add a finding before closing? (yes/no) [no]: no

--- Session Completion ---
Completion status (completed/partial/blocked/interrupted) [completed]: completed
Session summary: Fixed aggregator.go SQL queries, dashboard now shows accurate uptime percentages

Session closed and logged successfully!

Session Summary:
  ID:       2026-11-02-01
  Status:   completed
  Duration: 0h 2m 45s
  Summary:  Fixed aggregator.go SQL queries, dashboard now shows accurate uptime percentages
  Findings: 2
  Blockers: 0
```

---

## Command Reference

### new-session.ps1

**Usage:**
```powershell
.\new-session.ps1 [-Days <int>] [-Quiet]
```

**Parameters:**

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `-Days` | int | 30 | How many days of history to load and display |
| `-Quiet` | switch | false | Skip context summary, go straight to prompts |

**Examples:**
```powershell
# Load 60 days of context
.\new-session.ps1 -Days 60

# Skip context, start session immediately
.\new-session.ps1 -Quiet

# Load 7 days (this week) and start
.\new-session.ps1 -Days 7
```

**Output:**
- Displays recent sessions and findings from the knowledge base
- Auto-generates session ID based on today's date and session count
- Prompts for objective, pivot, and workspace
- Calls `session-knowledge-manager.ps1 start` to record session

---

### close-session.ps1

**Usage:**
```powershell
.\close-session.ps1 <SessionId> [-Quiet]
```

**Parameters:**

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `SessionId` | string | Yes | Session ID to close (e.g., `2026-11-02-01`) |
| `-Quiet` | switch | No | Skip activity summary, go straight to prompts |

**Examples:**
```powershell
# Close the current session
.\close-session.ps1 2026-11-02-01

# Close quietly (no intermediate output)
.\close-session.ps1 2026-11-02-01 -Quiet

# See available sessions
.\session-knowledge-manager.ps1 sessions
```

**Output:**
- Shows session details (objective, pivot, start time)
- Displays activity summary (findings/blockers logged)
- Prompts to add final findings, blockers, status, and summary
- Calls `session-knowledge-manager.ps1 end` to record completion
- Shows final session statistics (duration, total findings/blockers)

---

## Integration with PowerShell Profile

To make these scripts easily accessible, add them to your PowerShell profile:

**Open PowerShell and run:**
```powershell
# Find your profile path
$PROFILE

# Open it in your editor (replace Notepad with your editor)
notepad $PROFILE

# Add these aliases
Set-Alias -Name newsession -Value "D:\PCH01_Production\new-session.ps1"
Set-Alias -Name closesession -Value "D:\PCH01_Production\close-session.ps1"
```

**Then use:**
```powershell
newsession                    # Start new session
closesession 2026-11-02-01   # Close a session
```

---

## Typical Daily Workflow

### Morning: Start Session

```powershell
cd D:\PCH01_Production
.\new-session.ps1 -Days 14    # Load last 2 weeks of context
```

**You see:**
- What you worked on recently
- Any open blockers from previous sessions
- Key findings and decisions made
- Auto-generates session ID (e.g., `2026-11-02-05`)

### During Session: Log Progress

```powershell
# Log a decision
.\session-knowledge-manager.ps1 finding 2026-11-02-05 decision "Chose to fix SQL queries first, defer schema changes"

# Log a finding
.\session-knowledge-manager.ps1 finding 2026-11-02-05 finding "Dashboard shows VP1 uptime incorrectly calculated"

# Log a blocker
.\session-knowledge-manager.ps1 blocker 2026-11-02-05 high "Aggregator.go queries don't match schema changes"

# Quick status check
.\session-knowledge-manager.ps1 sessions
```

### End of Session: Close & Document

```powershell
.\close-session.ps1 2026-11-02-05
```

**You enter:**
- Any final findings
- Any open blockers
- Completion status (completed / partial / blocked / interrupted)
- Session summary of what was accomplished

---

## Data Capture

Each session captures:

**Session Record:**
- `session_id` — Auto-generated ID (YYYY-MM-DD-NN)
- `objective` — Your stated goal
- `pivot_name` — Which workstream
- `workspace_path` — Where you were working
- `started_at` — Timestamp when session started
- `ended_at` — Timestamp when session closed
- `status` — completed / partial / blocked / interrupted
- `summary` — Your summary of what happened

**Findings (per session):**
- `type` — decision / finding / success / failure / learning / insight
- `description` — What you found or decided
- `category` — (optional) additional categorization
- `is_resolved` — open / resolved flag

**Blockers (per session):**
- `severity` — critical / high / medium / low
- `description` — What's blocking progress
- `status` — open / resolved / workaround-applied

---

## Context Loading: How It Works

**When you run `new-session.ps1`:**

1. Loads the JSON knowledge base (`session_knowledge.json`)
2. Filters sessions by the last N days (default 30)
3. Displays:
   - Summary of recent sessions
   - Key findings and decisions made
   - Open blockers from previous work
   - Timeline of what was accomplished
4. Prompts you to start a new session with that context in mind

This is your **"jump into the session with full context"** moment.

---

## Context Saving: How It Works

**When you run `close-session.ps1`:**

1. Loads the session from the knowledge base
2. Shows what was logged during the session
3. Prompts for final findings, blockers, status, and summary
4. Saves all data to the JSON knowledge base with timestamps
5. Displays final statistics (duration, total items logged)

This is your **"wrap up and make sure nothing is lost"** moment.

---

## FAQ

### Q: What if I forgot my session ID?
**A:** Run `.\session-knowledge-manager.ps1 sessions` to list all sessions with IDs and start times.

### Q: Can I add findings/blockers after the session is closed?
**A:** Yes, but it won't be attributed to the original session. Best practice is to use `close-session.ps1` to add any final items before closing.

### Q: What's the difference between "finding" and "learning"?
**A:** 
- **finding** — An observation or discovery about the code/system
- **learning** — A lesson or insight for future work
- **decision** — A choice made about how to proceed
- **success** — Something that went well
- **failure** — Something that didn't work
- **insight** — A deeper understanding gained

### Q: How far back can I query?
**A:** Default is 30 days. You can specify `-Days 60` (or any number) when running `new-session.ps1`.

### Q: What if the scripts are in a different folder?
**A:** Either:
1. Run them from `D:\PCH01_Production` directly
2. Add the path to PowerShell `$env:PATH`
3. Create aliases in your PowerShell profile

### Q: Can I have multiple sessions running at once?
**A:** Technically yes, but not recommended. The close-session script will prompt to log findings/blockers for a specific session ID, so you could work on multiple sessions sequentially.

### Q: What happens if I close a session twice?
**A:** The second close will fail with "Session not found" if you use the same ID. Session IDs are unique.

---

## Troubleshooting

### Script won't run
**Error:** `.\new-session.ps1 : File cannot be loaded because running scripts is disabled`

**Solution:** Set execution policy:
```powershell
Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope CurrentUser
```

### Session not found
**Error:** `ERROR: Session not found: 2026-11-02-01`

**Solution:** Check available sessions:
```powershell
.\session-knowledge-manager.ps1 sessions
```

### Knowledge base won't initialize
**Error:** `ERROR: session-knowledge-manager.ps1 not found`

**Solution:** Ensure both scripts are in `D:\PCH01_Production`:
```powershell
Get-ChildItem D:\PCH01_Production\*.ps1
```

---

## Files Involved

| File | Purpose | Dependency |
|------|---------|-----------|
| `new-session.ps1` | Start session workflow with context | `session-knowledge-manager.ps1` |
| `close-session.ps1` | End session workflow with prompts | `session-knowledge-manager.ps1` |
| `session-knowledge-manager.ps1` | Core knowledge base CLI (already exists) | `session_knowledge.json` |
| `session_knowledge.json` | Runtime database (auto-created) | None |

---

## Next Steps

1. **Test the workflows:**
   ```powershell
   .\new-session.ps1 -Quiet    # Skip context, start immediately
   .\close-session.ps1 2026-11-02-01
   ```

2. **Add to PowerShell profile** for quick access:
   ```powershell
   Set-Alias newsession "D:\PCH01_Production\new-session.ps1"
   Set-Alias closesession "D:\PCH01_Production\close-session.ps1"
   ```

3. **Use at session boundaries:**
   - Start with `newsession` when beginning work
   - End with `closesession <id>` before stopping for the day

---

## See Also

- [SESSION_KNOWLEDGE_README.md](./SESSION_KNOWLEDGE_README.md) — Full knowledge base guide
- [SESSION_KNOWLEDGE_CHEATSHEET.md](./SESSION_KNOWLEDGE_CHEATSHEET.md) — Quick command reference
- [SESSION_KNOWLEDGE_INTEGRATION_GUIDE.md](./SESSION_KNOWLEDGE_INTEGRATION_GUIDE.md) — Integration setup

