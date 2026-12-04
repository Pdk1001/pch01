# PCH01 Session Knowledge Base - Integration Guide

**How to integrate SKB into your Copilot and development workflow**

*Version: 1.0.0 | Created: 2026-11-02 07:22 SAST*

---

## Table of Contents

1. [Quick Start](#quick-start)
2. [Daily Workflow](#daily-workflow)
3. [PowerShell Profile Setup](#powershell-profile-setup)
4. [Integration with .instructions.md](#integration-with-instructionsmd)
5. [Git Integration (Optional)](#git-integration-optional)
6. [Troubleshooting](#troubleshooting)

---

## Quick Start

### First Time Setup (5 minutes)

```powershell
# 1. Open PowerShell in D:\PCH01_Production
cd D:\PCH01_Production

# 2. Initialize the database
.\session-knowledge-manager.ps1 init

# 3. Create the project pivots
.\session-knowledge-manager.ps1 pivot "Off-site Dashboard" "PHP shared hosting with Go relay"
.\session-knowledge-manager.ps1 pivot "Core Monitoring" "Stoppage and uptime metrics for 5 machines"
.\session-knowledge-manager.ps1 pivot "Utilities Tracking" "Water, steam, gas consumption tracking"

# 4. Verify everything works
.\session-knowledge-manager.ps1 summary 30
# Should show 3 empty pivots
```

**Done!** The SKB is ready to use.

---

## Daily Workflow

### Recommended Sequence

#### 1. **Session Start** (Morning or start of work)

```powershell
# Navigate to repo
cd D:\PCH01_Production

# Load yesterday's context
.\session-knowledge-manager.ps1 summary 1  # Just last day
# or for a weekly view:
.\session-knowledge-manager.ps1 summary 7  # Last week

# Check active blockers
.\session-knowledge-manager.ps1 blockers
```

**What you gain**: Immediate awareness of where things stood, blockers to resolve

#### 2. **Start Session Recording**

```powershell
# Replace date/time and objective with today's work
.\session-knowledge-manager.ps1 start "2026-11-03-01" "Implement Go relay server for off-site dashboard" "Off-site Dashboard"
```

**Format**: `YYYY-MM-DD-NN` where NN is session number that day (01, 02, etc.)

#### 3. **During Work: Log Decisions & Blockers**

As you work, record key moments:

```powershell
# You made a decision
.\session-knowledge-manager.ps1 finding "2026-11-03-01" decision "Use goroutines for concurrent request handling"

# You hit a blocker
.\session-knowledge-manager.ps1 blocker "2026-11-03-01" high "SSL certificate renewal needed; expires in 2 weeks"

# You achieved something
.\session-knowledge-manager.ps1 finding "2026-11-03-01" success "Relay server responds to 1000 concurrent requests"

# You learned something
.\session-knowledge-manager.ps1 finding "2026-11-03-01" learning "Go's http package handles connection pooling automatically"
```

#### 4. **Session End** (End of day or work session)

```powershell
# Log final findings
.\session-knowledge-manager.ps1 finding "2026-11-03-01" decision "Next step: integrate with PHP frontend"

# End the session
.\session-knowledge-manager.ps1 end "2026-11-03-01" completed "Relay server handling 1000 req/s; ready for PHP integration"
```

---

## PowerShell Profile Setup

### Add an Alias (Optional but Recommended)

Edit your PowerShell profile to add a shortcut:

```powershell
# Find your profile location
$PROFILE

# Open it in an editor (or create if it doesn't exist)
notepad $PROFILE

# Add these lines:
Set-Alias -Name skb -Value "D:\PCH01_Production\session-knowledge-manager.ps1"
Set-Alias -Name skb-summary -Value { .\session-knowledge-manager.ps1 summary 30 }
Set-Alias -Name skb-blockers -Value { .\session-knowledge-manager.ps1 blockers }

# Save and reload profile
. $PROFILE
```

### After Setup

Instead of:
```powershell
.\session-knowledge-manager.ps1 summary 30
```

Use:
```powershell
skb summary 30
```

---

## Integration with .instructions.md

### Copilot Session Startup

If you have a `.instructions.md` or `.prompt.md` file, add this section to guide Copilot on loading context:

```markdown
## Session Knowledge Base Integration

At the start of each Copilot session, run:

\`\`\`powershell
.\session-knowledge-manager.ps1 summary 30
\`\`\`

This loads:
- Recent sessions and their objectives
- Active blockers (may block this session)
- Key decisions made in the last 30 days
- Successes and learnings

**Use this to**:
1. Understand current project state
2. Identify work pivots that are active
3. See what decisions have been made and why
4. Avoid repeating failed approaches
```

### Starting a New Copilot Session

When you launch Copilot, create a new session with the prompt:

```
Load project context for today's work:

.\session-knowledge-manager.ps1 summary 30
.\session-knowledge-manager.ps1 start "2026-11-03-01" "Objective of this session" "Pivot Name"
```

### Ending a Copilot Session

Before closing VS Code, record what happened:

```powershell
.\session-knowledge-manager.ps1 end "2026-11-03-01" completed "Summary of what was accomplished"
```

---

## Git Integration (Optional)

### Correlating Commits with Sessions

You can manually correlate commits with sessions by including the session ID in commit messages:

```powershell
# At end of session, note the commits
git log --oneline -10
# Copy relevant commit hashes

# Record them manually in a finding
.\session-knowledge-manager.ps1 finding "2026-11-03-01" success "Implemented relay server - see commits abc1234..def5678"
```

**Future Enhancement** (v2.0): Could auto-extract commit hashes and associate them

### Example Workflow

```bash
# During session 2026-11-03-01
git add .
git commit -m "Implement Go relay server for off-site dashboard"

# Later, after session end
.\session-knowledge-manager.ps1 finding "2026-11-03-01" success "Relay server complete"
# Manually note: commit abc1234
```

---

## Troubleshooting

### "Database keeps resetting"

**Problem**: You call `init` and lose all your data

**Solution**: Don't call `init` after the first time. Use other commands:
- `start` to begin sessions
- `finding` to log discoveries
- `end` to close sessions

**To restore**: Check `session_knowledge_archive/` folder for backups

```powershell
ls session_knowledge_archive\
# Restore the most recent backup
cp session_knowledge_archive\session_knowledge_2026-11-02_071611.json session_knowledge.json -Force
```

### "I can't find my old sessions"

**Problem**: Queries default to 30 days

**Solution**: Specify a longer lookback:

```powershell
# Look back 90 days
.\session-knowledge-manager.ps1 sessions 90

# Look back a year
.\session-knowledge-manager.ps1 sessions 365
```

### "The JSON file is too large"

**Problem**: After months of use, `session_knowledge.json` grows large (>10MB)

**Solution**: 
1. Check how many records you have:
   ```powershell
   $kb = Get-Content session_knowledge.json | ConvertFrom-Json
   $kb.sessions.Count
   ```

2. Archive old records (manual for now):
   - Move sessions older than 90 days to `session_knowledge_archive/`
   - Or compress the entire JSON file (zips very well)

3. Future v1.1: Auto-archiving of records >90 days old

### "Permission denied when writing to JSON"

**Problem**: File is locked or you don't have write permissions

**Solution**:
1. Close any other process reading `session_knowledge.json`
2. Ensure you're running PowerShell as Administrator
3. Check file permissions:
   ```powershell
   icacls D:\PCH01_Production\session_knowledge.json
   ```

### "I made a typo in a session ID"

**Problem**: You started session "2026-11-03-01" but meant "2026-11-03-02"

**Solution** (manual):
```powershell
# Edit the JSON directly
notepad session_knowledge.json

# Find the session with wrong ID
# Change "session_id": "2026-11-03-01" to "2026-11-03-02"
# Save and close
```

### "I want to delete a session"

**Solution** (manual):
```powershell
# Edit the JSON
notepad session_knowledge.json

# Find the session in the "sessions" array
# Delete the entire object { ... }
# (Don't leave a trailing comma)
# Save
```

---

## Common Patterns

### Switching Between Pivots Mid-Sprint

```powershell
# You were working on "Core Monitoring", now pivoting to "Utilities Tracking"

# End your Core Monitoring session
.\session-knowledge-manager.ps1 end "2026-11-03-01" completed "Dashboard metrics collected"

# Review what you were working on (in case you return to it)
.\session-knowledge-manager.ps1 findings 7 "Core Monitoring"
.\session-knowledge-manager.ps1 blockers "Core Monitoring"

# Start your new session
.\session-knowledge-manager.ps1 start "2026-11-03-02" "Implement gas consumption API" "Utilities Tracking"
```

### Handling Interrupted Sessions

```powershell
# You started but didn't finish
.\session-knowledge-manager.ps1 end "2026-11-03-01" interrupted "Waiting for deployment window; resuming tomorrow"

# Next day
.\session-knowledge-manager.ps1 start "2026-11-04-01" "Resume Go relay implementation" "Off-site Dashboard"
.\session-knowledge-manager.ps1 finding "2026-11-04-01" context "Continuing from 2026-11-03-01; was working on connection pooling"
```

### Blocker Resolution

```powershell
# You logged a blocker on 2026-11-02
# SKB doesn't have "resolve blocker" yet, so manually update JSON:

notepad session_knowledge.json

# Find the blocker:
# "status": "active" → "status": "resolved"
# Add: "resolved_at": "2026-11-03 10:30:00"
# Add: "resolution": "Renewed SSL certificate; expires 2027-11-03"

# Save
```

---

## Best Practices

### 1. **Log Immediately**

Don't wait until end-of-day. Log findings as they happen:
- **Decision made**: Record it
- **Blocker hit**: Log it
- **Success**: Celebrate in SKB

This ensures memories are accurate and discoverable.

### 2. **Use Clear Titles**

```powershell
# ✗ Vague
.\session-knowledge-manager.ps1 finding "2026-11-03-01" decision "Use async"

# ✓ Clear
.\session-knowledge-manager.ps1 finding "2026-11-03-01" decision "Use Go goroutines for concurrent request handling in relay server"
```

### 3. **Link Related Sessions**

If one session depends on another, note it:

```powershell
.\session-knowledge-manager.ps1 finding "2026-11-04-01" context "Continuing from session 2026-11-03-02; relay server now needs PHP integration"
```

### 4. **Mark Blockers by Severity**

Be honest about blocking severity:

| Use `critical` if | Use `high` if | Use `medium` if |
|-------------------|---------------|-----------------|
| All work stops | Blocks this sprint/pivot | Slows progress but workaround exists |
| Server down | Missing key dependency | Documentation gap |
| Data corruption | Waiting on external team | Performance optimization needed |

### 5. **Review Weekly**

End of every Friday:

```powershell
.\session-knowledge-manager.ps1 summary 7

# Ask yourself:
# - How many blockers are still active?
# - What key decisions did we make?
# - What should carry over to next week?
```

---

## Next Steps After Setup

1. **Run initialization** (if not done):
   ```powershell
   .\session-knowledge-manager.ps1 init
   ```

2. **Create your pivots**:
   ```powershell
   .\session-knowledge-manager.ps1 pivot "Your Pivot 1" "Description"
   .\session-knowledge-manager.ps1 pivot "Your Pivot 2" "Description"
   ```

3. **Set up PowerShell alias** (recommended):
   - Edit `$PROFILE`
   - Add `Set-Alias -Name skb -Value "D:\PCH01_Production\session-knowledge-manager.ps1"`

4. **Start using**:
   - Begin each session with `.\session-knowledge-manager.ps1 summary 30`
   - Log work with `finding`, `blocker`, `pivot` commands
   - End with `end` command

5. **Review after 1 week**:
   - Does SKB help your workflow?
   - Any suggestions for improvement?

---

## Support & Questions

For detailed information, see:
- [SESSION_KNOWLEDGE_README.md](SESSION_KNOWLEDGE_README.md) — Full user guide
- [SESSION_KNOWLEDGE_CHEATSHEET.md](SESSION_KNOWLEDGE_CHEATSHEET.md) — Quick reference
- [SESSION_KNOWLEDGE_SPECIFICATION.md](SESSION_KNOWLEDGE_SPECIFICATION.md) — Technical deep dive

For bugs or feature requests, check the "Future Enhancements" section in the Specification.

---

**Last Updated**: 2026-11-02 07:22 SAST  
**Status**: Ready for production use  
**Version**: 1.0.0
