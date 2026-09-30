# Documentation Standards & Requirements

> **⚠️ MANDATORY REQUIREMENT**  
> All new documents MUST follow the timestamp convention below. This is non-negotiable for documentation quality, auditing, and timeline tracking.

---

## Timestamp Format (REQUIRED for ALL New Documents)

### Header Format
Every new document must include this header block **immediately after the title**:

```markdown
# Document Title

**Created:** YYYY-MM-DD HH:MM TZ  
**Last verified:** YYYY-MM-DD HH:MM TZ  
**Status:** [Draft | In Progress | Complete | Active | Archived]  
**Author:** [Name/Team]

---
```

### Example
```markdown
# Phase 3C: Generic Machine Onboarding Blueprint

**Created:** 2026-09-30 10:15 SAST  
**Last verified:** 2026-09-30 10:15 SAST  
**Status:** ✅ Complete  
**Author:** PCH01 Engineering Team

---
```

### Timezone Convention
- **SAST** = South African Standard Time (UTC+2) — use for all PCH01 factory documents
- **UTC** = for system-level or cross-region docs
- Always include timezone abbreviation; **never omit**

---

## Internal Section Timestamps (RECOMMENDED)

For long documents with multiple dated sections, tag facts within the doc:

```markdown
### Database Setup

**Last verified:** 2026-09-30 14:30 SAST

PostgreSQL 15 installed and confirmed running on 10.109.10.11.
```

This allows readers to:
- Walk back timelines when facts change
- Know which section is stale without reading entire document
- Track changes incrementally

---

## Update Protocol

### When to Update "Last verified"
1. **You read/execute/test the document content and it's still accurate:** Update `Last verified` to today's date + time
2. **You make substantive changes:** Update both `Created` (keep original) and `Last verified` (update to today)
3. **You add/clarify sections without changing facts:** Update only `Last verified`

### Example: Lifecycle of a Document

**Day 1 — Creation:**
```markdown
**Created:** 2026-09-30 10:15 SAST  
**Last verified:** 2026-09-30 10:15 SAST  
```

**Day 3 — Minor update (typo fix, clarification):**
```markdown
**Created:** 2026-09-30 10:15 SAST  
**Last verified:** 2026-10-02 09:30 SAST  
```

**Day 10 — Substantive revision:**
```markdown
**Created:** 2026-09-30 10:15 SAST  
**Last verified:** 2026-10-10 14:00 SAST  
(Note in git commit: "Revised deployment procedures; tested with new NSSM config")
```

---

## Document Categories & Where to Store

### Type 1: Architecture/Planning Documents
**Location:** `docs/`  
**Examples:**
- GENERIC_MACHINE_ONBOARDING_ARCHITECTURE.md
- UNIFIED_DASHBOARD_AGGREGATOR_PLAN.md
- GO_ONLY_MIGRATION_PLAN.md

**Timestamp requirement:** ✅ **REQUIRED**  
**Update frequency:** Whenever facts change or every 2-4 weeks if in active use

### Type 2: Deployment Instructions / Step-by-Step Guides
**Location:** `docs/` or deployment package folders  
**Examples:**
- DEPLOYMENT_INSTRUCTIONS.md
- ADD_MACHINE_BLUEPRINT.md
- QUICK_REFERENCE.md

**Timestamp requirement:** ✅ **REQUIRED**  
**Update frequency:** Before each deployment, or immediately after deployment verification

### Type 3: Code Comments / Inline Documentation
**Location:** Source code files (*.go, *.ps1, etc.)  
**Examples:** Function comments, README.md in source folders

**Timestamp requirement:** ❌ **NOT REQUIRED** (use git commit dates instead)  
**Note:** Source code changes are tracked via git; markdown docs need manual timestamps

### Type 4: Configuration Files
**Location:** `config/`, `./config.json`, `.env` templates  
**Examples:** machines.json, filler820.json

**Timestamp requirement:** ❌ **NOT REQUIRED** (configuration evolves via git + file last-modified)  
**Note:** Can add comment block if version is critical:
```json
{
  "_timestamp": "2026-09-30 10:15 SAST",
  "_note": "Updated for Phase 3B generic publisher",
  "machine": { ... }
}
```

---

## Enforcement: Checklist for Document Authors

Before committing a new markdown document:

- [ ] **Title present** at top of file (# Document Title)
- [ ] **Created timestamp** in header (YYYY-MM-DD HH:MM TZ)
- [ ] **Last verified timestamp** in header (YYYY-MM-DD HH:MM TZ)
- [ ] **Status field** present (Draft, In Progress, Complete, Active, Archived)
- [ ] **Author field** present (Name or Team)
- [ ] **Timezone included** (SAST or UTC) — never omit
- [ ] **Separator line** (`---`) after header block
- [ ] **Internal timestamps** added for multi-section docs (recommended, not required)
- [ ] **Git commit message** references which document section(s) changed

### Git Commit Message Template

```
docs: Add [Document Name] with Phase [X] updates

Content: Brief summary of what this doc covers
Created: 2026-09-30 10:15 SAST
Status: [Draft | Complete]
Relates to: [Phase 3B, Off-site Dashboard Plan, etc.]

Details:
- Point 1
- Point 2
```

---

## Special Cases

### Updating Existing Documents

**If you fix a typo in an old doc:**
```markdown
**Created:** 2026-09-15 08:00 SAST  (← keep original)
**Last verified:** 2026-09-30 14:30 SAST  (← update to today)
```

**If you completely rewrite a section:**
```markdown
**Created:** 2026-09-15 08:00 SAST  (← keep original creation date)
**Last verified:** 2026-09-30 14:30 SAST  (← update to today)
# Updated in git: Rewrote Architecture section (2026-09-30 14:30 SAST)
```

### Documents Tracking Multiple Projects

If a doc covers multiple phases (e.g., CONSOLIDATE_TO_10.109.10.11_PLAN.md covers Phases 1-5):
```markdown
**Created:** 2026-09-15 08:00 SAST  
**Last verified:** 2026-09-30 10:15 SAST  
**Phases covered:** 1 ✅ Complete | 2 ✅ Complete | 3 🔵 In Progress | 4-5 ⏳ Planned

**Section timestamps:**
- Phase 1 verified: 2026-09-15
- Phase 2 verified: 2026-09-29
- Phase 3 verified: 2026-09-30
- Phase 4 planned: TBD
```

---

## Quality Assurance: How to Spot Stale Docs

| Red Flag | What It Means | Action |
|----------|--------------|--------|
| Last verified > 30 days ago | Content may be outdated | Re-verify facts before using |
| Created date ≠ Last verified date (month different) | Document hasn't been checked in weeks | Re-test/verify before acting on it |
| No timestamps | Document predates this standard | Add timestamps immediately (backfill with git commit date) |
| Status = "Archived" | Document is superseded | Check DOCUMENTATION_INDEX.md for replacement |

---

## Integration with DOCUMENTATION_INDEX.md

The master index displays all documents with their timestamps:

```markdown
| Document | Last Verified | Status |
|----------|---------------|--------|
| ADD_MACHINE_BLUEPRINT.md | 2026-09-30 10:15 SAST | ✅ Complete |
| GENERIC_MACHINE_ONBOARDING_ARCHITECTURE.md | 2026-09-30 10:15 SAST | ✅ Complete |
```

This allows anyone to:
1. Scan for freshness at a glance
2. Walk back timelines ("What was the state on 2026-09-28?")
3. Prioritize which docs to update

---

## Tools & Automation

### PowerShell Function (Optional Helper)

```powershell
function New-PCH01Document {
    param(
        [string]$Title,
        [string]$FilePath,
        [string]$Status = "Draft",
        [string]$Author = "PCH01 Engineering"
    )
    
    $timestamp = Get-Date -Format "yyyy-MM-dd HH:mm"
    $content = @"
# $Title

**Created:** $timestamp SAST  
**Last verified:** $timestamp SAST  
**Status:** $Status  
**Author:** $Author

---

## Overview

[Document content here]

"@
    
    $content | Out-File -FilePath $FilePath -Encoding UTF8
    Write-Host "✓ Created: $FilePath with timestamp $timestamp SAST"
}

# Usage:
# New-PCH01Document -Title "My New Guide" -FilePath "docs/my_guide.md" -Status "In Progress"
```

### Git Pre-Commit Hook (Future)

Could implement a hook to:
1. Check for timestamp in new *.md files
2. Warn if Created/Last verified missing
3. Block commit if Author field empty

---

## FAQ

**Q: What if I'm updating a document 10 times per day?**  
A: Update `Last verified` each time. This is the cost of maintaining living documentation. Consider if the doc should be a wiki (live-updated) vs. static checkpoint (frozen at releases).

**Q: Can I use a different timestamp format?**  
A: No. Consistency across all PCH01 docs is critical for timeline tracking and auditing. Always use `YYYY-MM-DD HH:MM TZ`.

**Q: What about documents I didn't create?**  
A: If you make changes, update `Last verified` to today. Respect the original `Created` date (preserve history).

**Q: Can I backfill timestamps on old docs?**  
A: Yes. Use git log to find creation date:
```bash
git log --format="%ai" -- docs/old_document.md | tail -1
```
Then use that as `Created`, and today as `Last verified`.

**Q: What if a document becomes obsolete?**  
A: Change Status to `Archived`, don't delete. Update `Last verified` to today. Add note:
```markdown
**Status:** ⚠️ Archived  
**Archived on:** 2026-09-30 (superseded by GENERIC_MACHINE_ONBOARDING_ARCHITECTURE.md)
```

---

## Implementation Checklist

- [ ] All authors aware of timestamp requirement
- [ ] DOCUMENTATION_INDEX.md references this standard
- [ ] copilot-instructions.md enforces this rule in agent instructions
- [ ] Template created for future documents
- [ ] Old documents backfilled with timestamps (in separate commit)
- [ ] Git commit messages include phase/doc context

---

## Related Documents

- [DOCUMENTATION_INDEX.md](./DOCUMENTATION_INDEX.md) — Master index with all timestamps
- [copilot-instructions.md](../copilot-instructions.md) — Workspace instructions for this project
- [README.md](../README.md) — Project overview
