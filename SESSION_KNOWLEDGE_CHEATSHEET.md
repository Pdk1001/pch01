# PCH01 Session Knowledge Base - Quick Reference

**One-page cheatsheet for common operations**

*Version: 1.0.0 | Last Updated: 2026-11-02 07:18 SAST*

## Essential Commands

```powershell
# Initialize (one-time, or to reset)
.\session-knowledge-manager.ps1 init

# Start today's work session
.\session-knowledge-manager.ps1 start "2026-11-03-01" "Your objective here" "Pivot Name"

# Log a decision/finding
.\session-knowledge-manager.ps1 finding "2026-11-03-01" decision "Brief summary of decision"

# Log a blocker
.\session-knowledge-manager.ps1 blocker "2026-11-03-01" high "Issue preventing progress"

# End your session
.\session-knowledge-manager.ps1 end "2026-11-03-01" completed "What you accomplished"

# Load context at session start
.\session-knowledge-manager.ps1 summary 30
```

## Session ID Format

Use: **`YYYY-MM-DD-NN`**
- `2026-11-02-01` ← first session on 2026-11-02
- `2026-11-02-02` ← second session on 2026-11-02
- `2026-11-03-01` ← next day

## Finding Categories

| Category | When to Use |
|----------|------------|
| `decision` | Architecture choice, technology pick, design decision |
| `finding` | Observation, discovery, investigation result |
| `success` | Feature completed, bug fixed, milestone reached |
| `failure` | Test failed, approach didn't work, what you learned from it |
| `learning` | New skill learned, pattern discovered, best practice noted |
| `blocker` | Dependency, missing tool, blocked person (use `blocker` command instead) |

## Blocker Severity

| Level | Meaning |
|-------|---------|
| `critical` | Stops all work immediately (e.g., server down) |
| `high` | Blocks this sprint/pivot (e.g., missing dependency) |
| `medium` | Slows work but workaround exists |
| `low` | Minor inconvenience |

## Project Pivots (Current)

```
Off-site Dashboard    → PHP shared hosting + Go relay
Core Monitoring       → Stoppage & uptime metrics
Utilities Tracking    → Water, steam, gas consumption
```

## Query Commands

```powershell
# Startup summary (last 30 days)
.\session-knowledge-manager.ps1 summary 30

# Just the blockers
.\session-knowledge-manager.ps1 blockers

# Findings from last week only
.\session-knowledge-manager.ps1 findings 7

# Sessions from specific pivot
.\session-knowledge-manager.ps1 sessions 14 | ? { $_ -match "Off-site Dashboard" }

# List all pivots
.\session-knowledge-manager.ps1 pivots
```

## Typical Day

### Morning (Start)
```powershell
# Load yesterday's context
.\session-knowledge-manager.ps1 summary 1

# Check what's blocking you
.\session-knowledge-manager.ps1 blockers

# Start today's session
.\session-knowledge-manager.ps1 start "2026-11-03-01" "Complete off-site dashboard UI" "Off-site Dashboard"
```

### Throughout Day (Log)
```powershell
# Decision made
.\session-knowledge-manager.ps1 finding "2026-11-03-01" decision "Use Bootstrap for responsive design"

# Blocker hit
.\session-knowledge-manager.ps1 blocker "2026-11-03-01" high "Waiting for SSL certificate"

# Success
.\session-knowledge-manager.ps1 finding "2026-11-03-01" success "Mobile menu responsive on all breakpoints"
```

### End of Day (Wrap)
```powershell
# Final findings
.\session-knowledge-manager.ps1 finding "2026-11-03-01" decision "Next: integrate Go relay server"

# Close session
.\session-knowledge-manager.ps1 end "2026-11-03-01" completed "UI framework integrated; relay next"

# Quick review
.\session-knowledge-manager.ps1 sessions 1
```

## Switching Pivots Mid-Week

```powershell
# Review what you were doing on the old pivot
.\session-knowledge-manager.ps1 findings 7 "Core Monitoring"
.\session-knowledge-manager.ps1 blockers "Core Monitoring"

# Start new pivot session
.\session-knowledge-manager.ps1 start "2026-11-03-02" "Set up gas consumption tracking API" "Utilities Tracking"
```

## File Locations

| File | Purpose |
|------|---------|
| `session_knowledge.json` | Current database |
| `session_knowledge_archive/` | Timestamped backups |
| `SESSION_KNOWLEDGE_README.md` | Full documentation |
| `SESSION_KNOWLEDGE_CHEATSHEET.md` | This file |
| `session-knowledge-manager.ps1` | CLI tool |

## Common Tasks

### View all sessions from this week
```powershell
.\session-knowledge-manager.ps1 sessions 7
```

### See what decisions were made recently
```powershell
$kb = Get-Content session_knowledge.json | ConvertFrom-Json
$kb.findings | Where-Object { $_.category -eq "decision" } | Sort-Object timestamp -Descending | Select-Object -First 10
```

### Find all blockers (resolved + active)
```powershell
$kb = Get-Content session_knowledge.json | ConvertFrom-Json
$kb.blockers | Sort-Object severity | Format-Table title,severity,status
```

### Restore from archive
```powershell
# List backups
ls session_knowledge_archive\

# Restore specific backup
cp session_knowledge_archive\session_knowledge_2026-11-02_071611.json session_knowledge.json -Force
```

## Keyboard Shortcuts (for PowerShell)

```
F7              → Show PowerShell command history
Ctrl+R          → Search command history (reverse)
Up/Down         → Navigate history
Tab             → Auto-complete command names
```

## Need More Help?

```powershell
# View full documentation
Get-Content SESSION_KNOWLEDGE_README.md

# Show command help
.\session-knowledge-manager.ps1
```

---

**Tip**: Add an alias to your PowerShell profile for faster access:

```powershell
# In your $PROFILE
Set-Alias -Name skb -Value "D:\PCH01_Production\session-knowledge-manager.ps1"

# Then use: skb summary 30
```

**Last Updated**: 2026-11-02 07:18 SAST
