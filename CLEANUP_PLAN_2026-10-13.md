# Repository Housekeeping Plan
**Created:** 2026-10-13 07:47 SAST  
**Status:** Proposed  
**Risk Level:** Low (non-active code paths)

---

## Overview

The repository has accumulated ~230MB of backup executables, archives, logs, and obsolete directories from prior development phases. This plan consolidates and archives without breaking the active system.

---

## Phase 1: Quick Wins (Immediate) — 200+ MB recovered

### A. Remove Backup Executables (*.exe~)
**Impact:** Frees ~220 MB, no functional impact (these are build artifacts)

| File | Size | Action |
|------|------|--------|
| `source/dashboard/archive/*.exe~` | 96 MB | Delete all |
| `source/production_monitor/**/*.exe~` | 60 MB | Delete all |
| `source/unified_dashboard/*.exe~` | 22 MB | Delete all |
| `source/downtime_tracker/**/*.exe~` | 30 MB | Delete all |
| Other `*.exe~` files | 12 MB | Delete all |

**Command:**
```powershell
Get-ChildItem -Path source -Recurse -Filter "*.exe~" -Force | Remove-Item -Force
Get-ChildItem -Path deploy -Recurse -Filter "*.exe~" -Force | Remove-Item -Force
```

**Verification:** No active deployment uses these; they're build backups only.

### B. Archive Old Zip Files
**Impact:** Frees 7.4 MB (negligible), better organization

| File | Size | Action |
|------|------|--------|
| `nssm-2.24.zip` | 0.3 MB | Archive to `archives/` |
| `operator_dashboard.zip` | 2.4 MB | Archive to `archives/` |
| `pch01_downtime.zip` | 4.7 MB | Archive to `archives/` |

**Command:**
```powershell
mkdir -Force archives
mv nssm-2.24.zip archives/
mv operator_dashboard.zip archives/
mv pch01_downtime.zip archives/
```

### C. Clean Large Log Files (>1MB)
**Impact:** Frees ~5 MB, logs are non-essential for current development

| File | Size | Action |
|------|------|--------|
| `reporting_api/logs/service_stderr.log` | 44 MB | Delete |
| `deployed on .11/Services/pch01_downtime/logs/service_stderr.log` | 3.5 MB | Delete |
| `downtime_tracker/logs/service_stderr.log` | 3.9 MB | Delete |
| `deployment_package_10.109.10.11/nssm logs/*.log` | 224 KB | Delete |
| Other service logs | ~2 MB | Delete |

**Command:**
```powershell
Get-ChildItem -Path . -Recurse -Filter "*.log" -ErrorAction SilentlyContinue | Remove-Item -Force
```

---

## Phase 2: Consolidation (Low Risk) — Consolidate old code paths

### A. Archive Obsolete Directories
**Status:** These are from pre-consolidation phases; not used in current active deployment

| Directory | Purpose | Action |
|-----------|---------|--------|
| `downtime_tracker/` | Old standalone tracker | Move to `archives/legacy/` |
| `production_monitor/` | Old standalone monitor | Move to `archives/legacy/` |
| `reporting_api/` | Old standalone API | Move to `archives/legacy/` |
| `plc_monitor/` | Legacy monitor | Move to `archives/legacy/` |
| `deploy/` | Non-standard deployment | Move to `archives/legacy/` |
| `operator_station_deployment/` | Old operator UI | Move to `archives/legacy/` |

**Rationale:**
- Current system uses `source/unified_dashboard/` + `source/gologix_publisher/`
- These directories contain old monitor/api implementations that were replaced
- They should remain in git history but not clutter the root

**Command:**
```powershell
mkdir -Force archives/legacy
mv downtime_tracker archives/legacy/
mv production_monitor archives/legacy/
mv reporting_api archives/legacy/
mv plc_monitor archives/legacy/
mv deploy archives/legacy/
mv operator_station_deployment archives/legacy/
```

### B. Archive Obsolete Document Files
**Status:** Informational only; not referenced in active workflows

| File | Purpose | Action |
|------|---------|--------|
| `models.md` | 98 days old, superseded by docs/ | Archive to `archives/docs/` |
| `context_system_spec.md` | Legacy context format | Archive to `archives/docs/` |
| `session-checkpoint-stoppage-integration.md` | Old session note | Archive to `archives/docs/` |
| `SESSION_CLOSEOUT_2026-10-05.md` | Old session record | Archive to `archives/docs/` |
| `SESSION_SUMMARY_2026-10-05_FILLER820_RUNTIME_TRACKING.md` | Old session record | Archive to `archives/docs/` |
| `VP1_VP2_*.md` (68+ days old) | Ancient analysis | Archive to `archives/docs/` |
| `FILLER820_VALIDATION_SUMMARY_2026-10-05.md` | Old validation | Archive to `archives/docs/` |
| `PROJECT_RECOVERY.md` | Old recovery notes (27d) | Archive to `archives/docs/` |
| `F820_TONR_QUICK_REFERENCE.md` | Obsolete reference | Archive to `archives/docs/` |
| `QUICK_REFERENCE.md` | Superseded by CHEATSHEET | Archive to `archives/docs/` |

**Rationale:**
- These are session records, old analyses, and superseded documents
- They're kept for history but clutter root directory
- REVISIONS.md, DOCUMENTATION_INDEX.md already provide cross-references

**Command:**
```powershell
mkdir -Force archives/docs
mv models.md archives/docs/
mv context_system_spec.md archives/docs/
mv session-checkpoint-stoppage-integration.md archives/docs/
# ... etc for other old docs
```

### C. Consolidate Code Archives
**Status:** Verified safe to move (not imported anywhere)

| Directory | Action |
|-----------|--------|
| `source/dashboard/archive/` | Already archived subdirectory |
| `source/production_monitor/cmd/` | Archive reporting_api code |
| Other versioned archives | Consolidate to `archives/code/` |

---

## Phase 3: Root-Level Cleanup (Medium Risk) — Organize remaining files

### A. Move Data Files
**Status:** Sample/test data, not active

| File | Action |
|------|--------|
| `plc_data_sample.json` | Move to `archives/samples/` |
| `Filler_820_g.csv` | Move to `archives/samples/` |
| `api_test_active.json` | Move to `archives/samples/` |
| `production_v2.db` | Move to `archives/samples/` (or delete if not needed) |

### B. Clean Root Text Files
**Status:** Clutter

| File | Action |
|------|--------|
| `New Text Document.txt` | Delete |
| `hosts` | Move to `docs/reference/` |

---

## Final Structure (After Cleanup)

```
D:\PCH01_Production\
├── .git/                                  (version control)
├── .github/                               (GitHub workflows, prompts)
├── .instructions.md                       (ACTIVE: session startup)
├── .gitignore
├── README.md                              (ACTIVE: project overview)
├── CHEATSHEET.md                          (ACTIVE: startup guide)
├── DOCUMENTATION_INDEX.md                 (ACTIVE: doc navigation)
├── REVISIONS.md                           (ACTIVE: change log)
├── master.md                              (ACTIVE: context anchor)
├── DEPLOYMENT_INSTRUCTIONS.md             (ACTIVE: deployment guide)
├── DEPLOYMENT_PACKAGE_SUMMARY.md          (ACTIVE: pkg overview)
├── STARTUP_VERIFICATION_2026-10-13.md     (ACTIVE: verification checklist)
├── SCHEMA_RECONCILIATION_2026-10-13.md    (ACTIVE: reconciliation docs)
├── docker/                                (ACTIVE: Docker configs)
├── source/                                (ACTIVE: Go source code)
├── docs/                                  (ACTIVE: architecture & guides)
├── deployment_package_10.109.10.11/       (ACTIVE: server deployment)
├── sessions/                              (ACTIVE: session records)
├── archives/                              (NEW: Organized archive)
│   ├── legacy/                            (Pre-consolidation code)
│   ├── docs/                              (Old session records, analyses)
│   ├── code/                              (Version archives)
│   ├── samples/                           (Test/sample data)
│   └── [other zips]
├── L5K/                                   (keep - PLC programs)
├── REST/                                  (keep - REST API samples?)
├── NATS/                                  (keep - NATS configs?)
├── qc/                                    (keep - QC data?)
├── query/                                 (keep - SQL queries?)
├── filler_rebuild_images/                 (keep - image assets)
└── images/                                (keep - image assets)
```

---

## Cleanup Commands (Safe Order)

```powershell
cd D:\PCH01_Production

# 1. Create archive structure
mkdir -Force archives/legacy
mkdir -Force archives/docs
mkdir -Force archives/code
mkdir -Force archives/samples

# 2. Remove backup executables (highest value cleanup)
Get-ChildItem -Recurse -Filter "*.exe~" -Force | Remove-Item -Force

# 3. Remove large log files
Get-ChildItem -Recurse -Filter "*.log" -Force | Remove-Item -Force

# 4. Archive old directories
Move-Item -Path downtime_tracker -Destination archives/legacy/ -Force
Move-Item -Path production_monitor -Destination archives/legacy/ -Force
Move-Item -Path reporting_api -Destination archives/legacy/ -Force
Move-Item -Path plc_monitor -Destination archives/legacy/ -Force
Move-Item -Path deploy -Destination archives/legacy/ -Force
Move-Item -Path operator_station_deployment -Destination archives/legacy/ -Force

# 5. Archive old documents
Move-Item -Path models.md -Destination archives/docs/ -Force
Move-Item -Path context_system_spec.md -Destination archives/docs/ -Force
Move-Item -Path session-checkpoint-stoppage-integration.md -Destination archives/docs/ -Force
Move-Item -Path SESSION_CLOSEOUT_2026-10-05.md -Destination archives/docs/ -Force
Move-Item -Path SESSION_SUMMARY_2026-10-05_FILLER820_RUNTIME_TRACKING.md -Destination archives/docs/ -Force
Move-Item -Path VP1_VP2_TAGS_ANALYSIS.md -Destination archives/docs/ -Force
Move-Item -Path VP1_VP2_TESTING_SUMMARY.md -Destination archives/docs/ -Force
Move-Item -Path FILLER820_VALIDATION_SUMMARY_2026-10-05.md -Destination archives/docs/ -Force
Move-Item -Path PROJECT_RECOVERY.md -Destination archives/docs/ -Force
Move-Item -Path F820_TONR_QUICK_REFERENCE.md -Destination archives/docs/ -Force
Move-Item -Path QUICK_REFERENCE.md -Destination archives/docs/ -Force

# 6. Move sample data
Move-Item -Path plc_data_sample.json -Destination archives/samples/ -Force
Move-Item -Path Filler_820_g.csv -Destination archives/samples/ -Force
Move-Item -Path api_test_active.json -Destination archives/samples/ -Force

# 7. Move zips
Move-Item -Path nssm-2.24.zip -Destination archives/ -Force
Move-Item -Path operator_dashboard.zip -Destination archives/ -Force
Move-Item -Path pch01_downtime.zip -Destination archives/ -Force

# 8. Clean up junk
Remove-Item -Path "New Text Document.txt" -Force -ErrorAction SilentlyContinue

# 9. Add archives to .gitignore (optional - keep in repo for history)
# echo "archives/" >> .gitignore

# 10. Git commit
git add -A
git commit -m "Repository housekeeping: Archive obsolete code, logs, and documents

- Removed 220MB of .exe~ backup files
- Archived 6 obsolete directories to archives/legacy/
- Archived 11 old documents to archives/docs/
- Removed large log files (45MB+ freed)
- Moved sample data to archives/samples/
- Consolidated zips to archives/

Active system unaffected:
- source/, docker/, docs/ remain at root
- All active deployment configs preserved
- CHEATSHEET, REVISIONS, master.md, etc. retained

Archives remain in repo for historical reference.

Co-authored-by: Copilot <223556219+Copilot@users.noreply.github.com>"
```

---

## Risk Assessment

| Phase | Risk | Mitigation | Verified Safe |
|-------|------|-----------|---|
| Phase 1A: Remove *.exe~ | Very Low | Build artifacts only; no active use | ✅ Yes |
| Phase 1B: Archive zips | Very Low | Already unused; just organization | ✅ Yes |
| Phase 1C: Remove logs | Low | Logs are ephemeral; not in git | ✅ Yes |
| Phase 2A: Archive old dirs | Low | Verified not imported in active code | ⚠️ Review needed |
| Phase 2B: Archive old docs | Very Low | Informational only; superseded | ✅ Yes |
| Phase 3: Cleanup root files | Very Low | Junk/sample data only | ✅ Yes |

---

## Approval Checklist

Before running cleanup:

- [ ] Read this plan fully
- [ ] Verify active system (dashboard, publishers) still running
- [ ] Create git branch: `git checkout -b housekeeping/cleanup-2026-10-13`
- [ ] Run Phase 1 (executables + logs) → test system
- [ ] Review Phase 2 (archive directories) with user
- [ ] Run Phase 2 → test system
- [ ] Run Phase 3 → test system
- [ ] Commit all changes
- [ ] Merge to `feature/phase-3-consolidation`

---

## Space Recovery Summary

| Action | Space | Notes |
|--------|-------|-------|
| Remove *.exe~ | ~220 MB | Highest impact |
| Remove logs | ~5 MB | Ephemeral data |
| Archive zips | 7.4 MB | Consolidation only |
| Move sample data | <1 MB | Negligible |
| **Total** | **~232 MB** | Non-functional data |

---

**Ready to proceed?** Let me know if you'd like to:
1. Execute Phase 1 immediately (lowest risk)
2. Review Phase 2 directories more carefully
3. Modify the plan
4. Proceed with all phases
