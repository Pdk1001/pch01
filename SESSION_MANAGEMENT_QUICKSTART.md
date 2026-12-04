# SESSION MANAGEMENT QUICK START

**🟢 VERIFIED & TESTED — Ready for Use**

---

## 3-Minute Setup

```powershell
# 1. Open PowerShell in D:\PCH01_Production
cd D:\PCH01_Production

# 2. Add aliases to your profile (one-time)
notepad $PROFILE
# Add these lines:
# Set-Alias newsession "D:\PCH01_Production\new-session.ps1"
# Set-Alias closesession "D:\PCH01_Production\close-session.ps1"

# 3. Reload profile
. $PROFILE
```

---

## Daily Workflow

### 🟢 Start Session
```powershell
newsession
# OR
.\new-session.ps1
```
**What it does:**
- Shows context from last 30 days
- Auto-generates session ID (2026-11-02-01)
- Prompts for objective, pivot, workspace
- Starts session and shows quick commands

### 📝 During Work (Optional)
```powershell
# Log decisions
.\session-knowledge-manager.ps1 finding <id> decision "Your decision"

# Log findings
.\session-knowledge-manager.ps1 finding <id> finding "What you discovered"

# Log blockers
.\session-knowledge-manager.ps1 blocker <id> high "What's blocking"

# Check status
.\session-knowledge-manager.ps1 sessions
```

### 🔴 Close Session
```powershell
closesession 2026-11-02-01
# OR
.\close-session.ps1 2026-11-02-01
```
**What it does:**
- Shows session details
- Activity summary (findings/blockers logged)
- Prompts to add final findings/blockers
- Prompts for completion status & summary
- Shows final statistics

---

## Quick Commands Reference

| Command | What It Does |
|---------|-----------|
| `newsession` | Load context and start new session |
| `closesession <id>` | Close and document session |
| `.\session-knowledge-manager.ps1 start <id> <obj> <pivot> <path>` | Start session (manual) |
| `.\session-knowledge-manager.ps1 finding <id> <type> <desc>` | Log finding |
| `.\session-knowledge-manager.ps1 blocker <id> <severity> <desc>` | Log blocker |
| `.\session-knowledge-manager.ps1 end <id> <status> <summary>` | End session (manual) |
| `.\session-knowledge-manager.ps1 sessions 30` | List sessions (last 30 days) |
| `.\session-knowledge-manager.ps1 findings 30` | List findings (last 30 days) |
| `.\session-knowledge-manager.ps1 blockers 30` | List blockers (last 30 days) |

---

## Finding Types
```
decision    - A choice you made
finding     - Something you discovered
success     - Something that worked well
failure     - Something that didn't work
learning    - A lesson learned
insight     - A deeper understanding
```

## Blocker Severities
```
critical    - Blocks all progress
high        - Blocks significant progress
medium      - Slows down progress
low         - Minor issue
```

## Session Status
```
completed       - Finished all planned work
partial         - Got some work done
blocked         - Stuck on a blocker
interrupted     - Had to stop unexpectedly
```

---

## Example Flow

### Morning
```powershell
$ newsession -Days 14
Loading context from previous sessions (last 14 days)...
[Shows recent sessions and open blockers]
Session objective: Fix dashboard calculations
Pivot: Core Monitoring
[Session starts: 2026-11-02-05]
```

### During Day
```powershell
$ .\session-knowledge-manager.ps1 finding 2026-11-02-05 decision "Use SQL approach"
OK Finding logged

$ .\session-knowledge-manager.ps1 blocker 2026-11-02-05 medium "Need test data"
OK Blocker logged
```

### End of Day
```powershell
$ closesession 2026-11-02-05
Session: 2026-11-02-05
Objective: Fix dashboard calculations
Activity: 2 findings, 1 blocker

Add final findings? no
Status: completed
Summary: Fixed SQL queries, dashboard now accurate. Need: test large datasets

Session closed!
Duration: 4h 32m
Findings: 2
Blockers: 1
```

### Next Morning
```powershell
$ newsession
[Shows: Previous work, open blocker about testing, ready to continue]
```

---

## File Locations

| File | Purpose |
|------|---------|
| `new-session.ps1` | Start session with context |
| `close-session.ps1` | End session with prompts |
| `session-knowledge-manager.ps1` | Core knowledge base CLI |
| `session_knowledge.json` | Runtime database |
| `NEW_SESSION_CLOSE_SESSION_GUIDE.md` | Full guide |
| `SESSION_KNOWLEDGE_CHEATSHEET.md` | Command reference |

---

## Troubleshooting

**"Scripts disabled" error:**
```powershell
Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope CurrentUser
```

**"Session not found":**
```powershell
# Check available sessions:
.\session-knowledge-manager.ps1 sessions
```

**Can't run from anywhere:**
```powershell
# Add to PowerShell $PATH or use full path:
D:\PCH01_Production\new-session.ps1
```

---

## See Also

- 📖 [NEW_SESSION_CLOSE_SESSION_GUIDE.md](./NEW_SESSION_CLOSE_SESSION_GUIDE.md) — Complete guide
- 📋 [SESSION_KNOWLEDGE_CHEATSHEET.md](./SESSION_KNOWLEDGE_CHEATSHEET.md) — Command reference
- 📚 [SESSION_KNOWLEDGE_README.md](./SESSION_KNOWLEDGE_README.md) — Full documentation

---

**Status:** ✅ Production Ready  
**Last Test:** 2026-11-02 07:26:42  
**All Tests:** ✅ Passed (10/10)
