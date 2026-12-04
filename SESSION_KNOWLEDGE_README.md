# PCH01 Session Knowledge Base

**Lightweight, dependency-free session knowledge retention for continuous project context**

*Created: 2026-11-02 07:16 SAST*

## Overview

The Session Knowledge Base (SKB) is a JSON-backed PowerShell system that preserves timestamped, queryable session information across multiple work sessions. Instead of losing context when moving between projects or sessions, you can:

- Record session objectives, findings, decisions, and blockers
- Organize work around **pivots** (major project workstreams)
- Query historical context by timeframe or pivot
- Auto-generate startup summaries to onboard yourself quickly
- Never lose knowledge again to context gaps

## Installation

The system is **built-in** and requires no installation:

```powershell
# Initialize the database (one-time)
.\session-knowledge-manager.ps1 init

# View help
.\session-knowledge-manager.ps1
```

The database stores to `session_knowledge.json` in the repository root. Backups are automatically created to `session_knowledge_archive/` on re-initialization.

## Quick Start

### 1. Create Project Pivots (one-time)

Define the major workstreams or areas of focus:

```powershell
.\session-knowledge-manager.ps1 pivot "Off-site Dashboard" "PHP shared hosting with Go relay"
.\session-knowledge-manager.ps1 pivot "Core Monitoring" "Stoppage and uptime metrics"
.\session-knowledge-manager.ps1 pivot "Utilities Tracking" "Water, steam, gas consumption"
```

### 2. Start a Session

At the beginning of each work session:

```powershell
.\session-knowledge-manager.ps1 start "2026-11-02-01" "Implement session persistence" "Off-site Dashboard"
```

Format: `start [session-id] [objective] [pivot-name]`

**Session ID**: Use format `YYYY-MM-DD-NN` (e.g., `2026-11-02-01`, `2026-11-02-02` for multiple sessions same day)

### 3. Log Findings During Work

Record decisions, blockers, and discoveries as you work:

```powershell
# Record a decision
.\session-knowledge-manager.ps1 finding "2026-11-02-01" decision "Use JSON instead of SQLite"

# Record a blocker
.\session-knowledge-manager.ps1 blocker "2026-11-02-01" high "Python not in PATH"

# Record a success or learning
.\session-knowledge-manager.ps1 finding "2026-11-02-01" success "All machines reporting correct metrics"
```

### 4. End Your Session

At the end of the day or work session:

```powershell
.\session-knowledge-manager.ps1 end "2026-11-02-01" completed "Successfully implemented v2 with PowerShell 5.1 fixes"
```

Format: `end [session-id] [status] [summary]`

**Status**: `completed`, `blocked`, `interrupted`, etc.

### 5. Quick Recap at Startup

Every new session, load the context:

```powershell
# Full summary (last 30 days)
.\session-knowledge-manager.ps1 summary 30

# Or just the critical pieces
.\session-knowledge-manager.ps1 blockers
.\session-knowledge-manager.ps1 findings 7
```

## Commands Reference

### Configuration & Lifecycle

| Command | Purpose |
|---------|---------|
| `init` | Initialize (or reset) the database |
| `pivot [name] [desc]` | Create/register a new project pivot |
| `start [id] [obj] [pivot]` | Begin a work session |
| `end [id] [status] [summary]` | Complete a work session |

### Logging

| Command | Purpose |
|---------|---------|
| `finding [id] [category] [title]` | Log a finding/decision/learning |
| `blocker [id] [severity] [title]` | Log a blocker or dependency |

**Finding categories**: `decision`, `finding`, `blocker`, `success`, `failure`, `learning`  
**Blocker severity**: `critical`, `high`, `medium`, `low`

### Querying

| Command | Purpose |
|---------|---------|
| `summary [days]` | Full startup summary (default: 30 days) |
| `pivots` | List all project pivots |
| `sessions [days]` | Recent sessions (default: 30 days) |
| `findings [days] [pivot]` | Recent findings, optionally filtered by pivot |
| `blockers [pivot]` | Active blockers, optionally filtered by pivot |

## Example Workflows

### Daily Startup Routine

```powershell
# Load yesterday's context
.\session-knowledge-manager.ps1 summary 1

# Check for blocking issues
.\session-knowledge-manager.ps1 blockers

# Start today's session
.\session-knowledge-manager.ps1 start "2026-11-03-01" "Continue off-site dashboard implementation" "Off-site Dashboard"
```

### Midweek Context Recovery

You've been working on Core Monitoring all week. You need to pivot to Utilities Tracking, but want to remember what you were doing:

```powershell
# See what you accomplished on Core Monitoring
.\session-knowledge-manager.ps1 findings 7 "Core Monitoring"
.\session-knowledge-manager.ps1 blockers "Core Monitoring"

# Now start Utilities Tracking
.\session-knowledge-manager.ps1 start "2026-11-03-02" "Set up gas consumption tracking" "Utilities Tracking"
```

### End-of-Session Cleanup

```powershell
# Log any last-minute discoveries
.\session-knowledge-manager.ps1 finding "2026-11-02-01" decision "Next: migrate to Go relay server"

# Record any new blockers
.\session-knowledge-manager.ps1 blocker "2026-11-02-01" medium "SSL certificate renewal needed in 2 weeks"

# Wrap up the session
.\session-knowledge-manager.ps1 end "2026-11-02-01" completed "Dashboard schema reconciliation complete; ready for UI implementation"
```

## Data Storage

### Location
- **Main database**: `D:\PCH01_Production\session_knowledge.json`
- **Archives**: `D:\PCH01_Production\session_knowledge_archive/` (timestamped backups)

### Structure (JSON)

```json
{
  "version": "1.0.0",
  "created": "2026-11-02 07:15:11",
  "pivots": [
    {
      "id": "uuid",
      "name": "Off-site Dashboard",
      "description": "PHP shared hosting with Go relay",
      "status": "active",
      "started_at": "2026-11-02 07:15:19",
      "ended_at": null,
      "created_at": "2026-11-02 07:15:19"
    }
  ],
  "sessions": [
    {
      "id": "uuid",
      "session_id": "2026-11-02-01",
      "objective": "Implement session knowledge base",
      "status": "completed",
      "pivot_name": "Off-site Dashboard",
      "workspace_path": "D:\\PCH01_Production",
      "started_at": "2026-11-02 07:15:24",
      "ended_at": "2026-11-02 07:15:37",
      "summary": "Successfully implemented v2...",
      "created_at": "2026-11-02 07:15:24"
    }
  ],
  "findings": [...],
  "blockers": [...]
}
```

## Query Examples

### Find all decisions from the last week
```powershell
.\session-knowledge-manager.ps1 findings 7
# Grep for "decision" category
```

### List only high/critical blockers
```powershell
.\session-knowledge-manager.ps1 blockers | Select-String "\[HIGH\]|\[CRITICAL\]"
```

### Export session data for reporting
```powershell
$kb = Get-Content session_knowledge.json | ConvertFrom-Json
$kb.sessions | Where-Object { $_.pivot_name -eq "Off-site Dashboard" } | ConvertTo-Json
```

## Design & Architecture

### Why JSON?

- **Zero dependencies**: No SQLite3 CLI, no Python, no external tools
- **PowerShell native**: Works with built-in `ConvertFrom-Json`/`ConvertTo-Json`
- **Human-readable**: Easy to inspect, edit, or audit manually
- **Git-friendly**: Can be version-controlled; diffs are clear
- **Portable**: Runs on any Windows system with PowerShell 5.1+

### How Does It Compare to SQLite?

| Aspect | JSON | SQLite |
|--------|------|--------|
| Dependencies | None | sqlite3 CLI (unavailable in this environment) |
| File size | Small-medium | Efficient even at scale |
| Query language | PowerShell filtering | SQL |
| Backups | Auto-timestamped | Manual |
| Learning curve | None (it's JSON) | SQL required |
| Lookback | Fixed (30 days configurable) | No limit |

**Limitation**: JSON queries are done via PowerShell object filtering rather than SQL, so complex queries require scripting. For most session knowledge use cases (lookups within last 30 days), this is sufficient.

### Archive Strategy

Every time `init` is called, the current database is backed up with a timestamp:
```
session_knowledge_2026-11-02_071611.json
session_knowledge_2026-11-03_082201.json
```

This prevents accidental data loss when resetting. Old archives can be manually deleted or compressed after 90 days.

## Future Enhancements

- **Git integration**: Auto-tag commits with session ID
- **Search**: Full-text search across findings
- **Export**: Generate weekly/monthly reports in Markdown
- **Metrics**: Session duration, findings per session, blocker resolution time
- **Compression**: Archive records older than 90 days to keep JSON file small

## Troubleshooting

### "Cannot index into a null array"
Ensure you're passing at least one argument, or call with no arguments to see help.

### Database keeps resetting
If you call `init`, the database is wiped and a backup is created. Use `start`, `end`, `finding`, etc. without calling `init` again.

### Can't find old sessions
By default, queries look back 30 days. Use `.\session-knowledge-manager.ps1 summary 90` to see older records, or check the archive folder.

### JSON file grows too large
Archives older records when needed. For now, manually delete archives from `session_knowledge_archive/` if space is a concern.

## Getting Help

```powershell
# Show usage
.\session-knowledge-manager.ps1

# Show specific command examples
Get-Help .\session-knowledge-manager.ps1 -Examples
```

---

**Last Updated**: 2026-11-02 07:16 SAST  
**Version**: 1.0.0 (JSON-based, PowerShell 5.1 compatible)
