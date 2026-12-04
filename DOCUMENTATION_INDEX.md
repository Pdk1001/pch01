# PCH01 Documentation Index

> **⚠️ CRITICAL REQUIREMENT**  
> **ALL new documents MUST include timestamp headers:** `Created: YYYY-MM-DD HH:MM TZ` and `Last verified: YYYY-MM-DD HH:MM TZ`  
> See [docs/DOCUMENTATION_STANDARDS.md](docs/DOCUMENTATION_STANDARDS.md) for complete enforcement rules, templates, and examples.  
> This requirement is non-negotiable for auditing, timeline tracking, and document quality.

> **Master Reference for Date-Stamped Documents**  
> Use this index to navigate documentation by topic and verify freshness via timestamps.  
> All entries show `Last verified: YYYY-MM-DD HH:MM TZ` so you can walk back timelines and confirm which facts are current.

---

## 🚀 **Quick Links by Task**

### ⚡ **SESSION STARTUP — READ FIRST**
**[REVISIONS.md](REVISIONS.md)** — Latest code changes, what was fixed, system status, and next steps (Last verified: 2026-10-06 14:53 SAST — **Auto-reads at session start**)

### ⭐ LOCAL DEVELOPMENT STARTUP (2026-09-30 — Modern System)
1. **START HERE (4 steps):** [CHEATSHEET.md → "⭐ NEW: Local Development Startup"](CHEATSHEET.md#-new-local-development-startup-2026-09-30) — Docker Compose + gologix_publisher + unified_dashboard (Last verified: 2026-09-30 14:10 SAST)

### Deploying Phase 2 (Filler820 + FillerRebuilt + HMPS) to .11
1. **START HERE:** [QUICK_REFERENCE.md](QUICK_REFERENCE.md) — 4-step card (Last verified: 2026-09-29 09:00 SAST)
2. **Detailed walkthrough:** [deployment_package_10.109.10.11/DEPLOYMENT_INSTRUCTIONS.md](deployment_package_10.109.10.11/DEPLOYMENT_INSTRUCTIONS.md) (Created: 2026-09-28, Last verified: 2026-09-28 14:00 SAST)
3. **What's in the package:** [DEPLOYMENT_PACKAGE_SUMMARY.md](DEPLOYMENT_PACKAGE_SUMMARY.md) (Created: 2026-09-28, Last verified: 2026-09-28 14:00 SAST)

### Understanding the Architecture
1. **Consolidation strategy (active plan):** [docs/CONSOLIDATE_TO_10.109.10.11_PLAN.md](docs/CONSOLIDATE_TO_10.109.10.11_PLAN.md) (Created: 2026-09-15, Last verified: 2026-09-29 09:00 SAST — **gologix pivot verified; TopServer blocker eliminated**)
2. **Phase 2 deployment status (just completed):** [deployment_package_10.109.10.11/FINAL_DEPLOYMENT_STATUS.md](deployment_package_10.109.10.11/FINAL_DEPLOYMENT_STATUS.md) (Created: 2026-09-28, Last verified: 2026-09-29 14:42 SAST — **both dashboards live with production data**)
3. **Go-only migration path:** [docs/GO_ONLY_MIGRATION_PLAN.md](docs/GO_ONLY_MIGRATION_PLAN.md) (Last verified: 2026-09-28 14:00 SAST)

### Unified Production Monitoring Hub (Phase 3A-3C Initiative) — ✅ COMPLETE
1. **Generic machine onboarding (scaling architecture):** [docs/GENERIC_MACHINE_ONBOARDING_ARCHITECTURE.md](docs/GENERIC_MACHINE_ONBOARDING_ARCHITECTURE.md) (Last verified: 2026-09-30 10:15 SAST — **✅ Phases 3A-3B COMPLETE; Phase 3C COMPLETE; 5-machine dashboard live with generic publisher library**)
2. **Add Machine Blueprint (Step-by-Step):** [docs/ADD_MACHINE_BLUEPRINT.md](docs/ADD_MACHINE_BLUEPRINT.md) (Created: 2026-09-30 10:15 SAST — **✅ Phase 3C COMPLETE; 6-step checklist + automation script for new machine deployment**)
3. **Unified dashboard architecture & plan:** [docs/UNIFIED_DASHBOARD_AGGREGATOR_PLAN.md](docs/UNIFIED_DASHBOARD_AGGREGATOR_PLAN.md) (Created: 2026-09-29 14:45 SAST — **ISA-95 Level 2 compliant; Phase 3A foundation; 5-machine aggregation complete**)

### Database & Infrastructure Setup
1. **PostgreSQL on .11 provisioning:** [docs/HISTORICAL_REPORTING_SERVER_PHASE1.md](docs/HISTORICAL_REPORTING_SERVER_PHASE1.md) (Last verified: 2026-09-28 14:00 SAST)
2. **Deployment work instruction:** [docs/DEPLOY_TO_10.109.10.11_WORK_INSTRUCTION.md](docs/DEPLOY_TO_10.109.10.11_WORK_INSTRUCTION.md) (Last verified: 2026-09-28 14:00 SAST)

### Automation Scripts (Phase 3C)
1. **Machine deployment automation:** [scripts/deploy_new_machine.ps1](scripts/deploy_new_machine.ps1) (Created: 2026-09-30 10:15 SAST — **Parameterized PowerShell; auto-generates config JSON + schema SQL + NSSM entry**)

### Off-Site / Remote Dashboard (Future Workstream)
1. **Active workstream plan:** [docs/OFFSITE_DASHBOARD_PLAN.md](docs/OFFSITE_DASHBOARD_PLAN.md) — PHP shared hosting + Go relay server (in planning phase)

### Utilities & Resource Monitoring (Water/Steam/Gas Tracking) — NEW
**Folder:** [docs/utilities/](docs/utilities/) — **Complete utilities documentation package**
1. **Folder overview & navigation:** [docs/utilities/README.md](docs/utilities/README.md) (Created: 2026-10-20 08:10 SAST — Quick-start guide for engineers, operations, technicians, and management)
2. **Project overview & executive summary:** [docs/utilities/UTILITIES_WATER_PROJECT_SUMMARY.md](docs/utilities/UTILITIES_WATER_PROJECT_SUMMARY.md) (Created: 2026-10-20 07:53 SAST — Complete analysis of water usage tracking system for MN02, ready for Phase 1 implementation)
3. **Technical deep-dive & design:** [docs/utilities/WATER_USAGE_ANALYSIS.md](docs/utilities/WATER_USAGE_ANALYSIS.md) (Created: 2026-10-20 07:53 SAST — Current water dosing patterns in MN02_High_Speed_Tasks.L5X, proposed STL architecture, edge cases, testing procedures)
4. **Implementation guide with STL code:** [docs/utilities/UTILITIES_STL_IMPLEMENTATION_GUIDE.md](docs/utilities/UTILITIES_STL_IMPLEMENTATION_GUIDE.md) (Created: 2026-10-20 07:53 SAST — Step-by-step RSLogix 5000 instructions, copy-paste ready STL routines, meter calibration walkthrough, HMI integration examples)
5. **System architecture & diagrams:** [docs/utilities/UTILITIES_SYSTEM_DIAGRAM.md](docs/utilities/UTILITIES_SYSTEM_DIAGRAM.md) (Created: 2026-10-20 07:53 SAST — Data flow diagrams, tag hierarchy, routine execution order, state machine examples, error scenarios with recovery)
6. **Quick reference card:** [docs/utilities/UTILITIES_QUICK_REFERENCE.md](docs/utilities/UTILITIES_QUICK_REFERENCE.md) (Created: 2026-10-20 07:53 SAST — Operators guide, calibration procedure, testing checklist, troubleshooting table, common scale factors)
7. **Implementation checklist:** [docs/utilities/UTILITIES_WATER_IMPLEMENTATION_CHECKLIST.md](docs/utilities/UTILITIES_WATER_IMPLEMENTATION_CHECKLIST.md) (Created: 2026-10-20 07:53 SAST — Phase-by-phase checklist with sign-offs, task tracking, success criteria, post-deployment monitoring)
8. **Flowmeter Publisher Phase 1-2 Testing Checkpoint:** [docs/utilities/CHECKPOINT_FLOWMETER_PHASE1_2.md](docs/utilities/CHECKPOINT_FLOWMETER_PHASE1_2.md) (Created: 2025-01-30 14:30 SAST — ✅ Phase 1 & 2 PASSED; Go service built and tested with console logging and NATS integration; Phase 3 ready for real PLC connection)
9. **Dashboard Integration Complete:** [docs/utilities/INTEGRATION_COMPLETE.md](docs/utilities/INTEGRATION_COMPLETE.md) (Created: 2025-01-31 14:20 SAST — ✅ INTEGRATION COMPLETE; All 18 integration checks passed; Water Consumption module integrated into plant_dashboard with CSS styling, tabs, KPI cards, charts)
10. **Quick Start Guide:** [docs/utilities/QUICK_START.md](docs/utilities/QUICK_START.md) (Created: 2025-01-31 14:20 SAST — Reference card for local testing; dashboard URLs, API endpoints, troubleshooting, file manifest, deployment checklist)

### Context Preservation & Session Continuity
1. **Capability assessment:** [docs/CONTEXT_PRESERVATION_CAPABILITY_ASSESSMENT.md](docs/CONTEXT_PRESERVATION_CAPABILITY_ASSESSMENT.md) (Created: 2026-10-12 08:09 SAST — evaluates the proposed context-preservation system against the current workspace)
2. **Latest session closeout:** [sessions/2026-11-03-03_mixer-water-monitor.md](sessions/2026-11-03-03_mixer-water-monitor.md) (Created: 2026-11-03 14:50 SAST — local mixing-tank monitor; Main Line 10.109.99.100, KS Line 10.109.99.124; not deployed)

### Recovery & Historical Context
1. **Project recovery summary:** [PROJECT_RECOVERY.md](PROJECT_RECOVERY.md)
2. **Archived legacy details:** [docs/README.md](docs/README.md)

---

## 📋 **All Date-Stamped Documents (by Freshness)**

### Most Recently Verified (2026-11-03 14:50 SAST)
| Document | Created | Key Updates |
|----------|---------|-------------|
| [sessions/2026-11-03-03_mixer-water-monitor.md](sessions/2026-11-03-03_mixer-water-monitor.md) | 2026-11-03 14:50 SAST | Partial closeout — mixing-tank monitor on the local Water page. Not deployed. |
| [master.md](master.md) | 2026-10-12 08:55 SAST | Context anchor moved to the mixing-tank monitor. |
| [REVISIONS.md](REVISIONS.md) | 2026-11-03 14:50 SAST | Latest revision is the local mixer-water page. |

### Most Recently Verified (2026-11-02 15:20 SAST)
| Document | Created | Key Updates |
|----------|---------|-------------|
| [sessions/2026-11-02-01_water-utilities-dashboard.md](sessions/2026-11-02-01_water-utilities-dashboard.md) | 2026-11-02 15:20 SAST | Interrupted closeout — v20 STL corrections, taglist, local read-only Plant → Water page. Not deployed. |
| [master.md](master.md) | 2026-10-12 08:55 SAST | Context anchor moved to the water-utilities workstream. |
| [REVISIONS.md](REVISIONS.md) | 2026-11-02 15:20 SAST | Latest revision is the local Water page and STL corrections. |

### Most Recently Verified (2026-10-13 15:00 SAST)
| Document | Created | Key Updates |
|----------|---------|-------------|
| [DASHBOARD_DATA_VALIDATION_2026-10-13.md](DASHBOARD_DATA_VALIDATION_2026-10-13.md) | 2026-10-13 14:45 SAST | ✅ **DASHBOARD DATA VALIDATION COMPLETE** — Root cause analysis of schema mismatches, SQL query fixes, machine ID normalization, uptime calculation (84.82% VP1, 77.26% VP2), full technical documentation |
| [sessions/2026-10-13-03_dashboard-data-validation.md](sessions/2026-10-13-03_dashboard-data-validation.md) | 2026-10-13 15:00 SAST | ✅ **SESSION RECORD** — Comprehensive handoff documentation; what was fixed, validation results, technical details, files changed, pending tests, next steps |
| [master.md](master.md) | 2026-10-13 10:15 SAST | ✅ **Context anchor** — Updated to reflect data validation completion; no blockers remaining |

### Verified 2026-10-13 (Earlier Today)
| Document | Created | Key Updates |
|----------|---------|-------------|
| [STOPPAGE_LOGGING_FIX_2026-10-13.md](STOPPAGE_LOGGING_FIX_2026-10-13.md) | 2026-10-13 06:57 SAST | ✅ **STOPPAGE LOGGING DIAGNOSTIC** — Diagnosed and fixed pch01_monitor configuration (NATS URL, DB credentials, JSON encoding), verified database connectivity and event capture |
| [sessions/2026-10-13-02_stoppage-logging-fix.md](sessions/2026-10-13-02_stoppage-logging-fix.md) | 2026-10-13 06:57 SAST | ✅ **SESSION RECORD** — Root cause of 18-hour logging gap; pch01_monitor was not running due to production config |
| [sessions/2026-10-13-01_housekeeping-cleanup.md](sessions/2026-10-13-01_housekeeping-cleanup.md) | 2026-10-13 04:00 SAST | ✅ **CLEANUP SESSION** — Archived 366+ MB of backup files, logs, obsolete code; verified all services remained operational |

### Verified 2026-10-06 14:53 SAST
| Document | Last Verified | Key Updates |
|----------|---------------|-------------|
| [REVISIONS.md](REVISIONS.md) | 2026-10-06 14:53 SAST | ✅ **REVISION TRACKING SYSTEM LIVE** — Auto-reads at session start; tracks code changes with timestamps, impact analysis, and cross-references to checkpoint docs |
| [.instructions.md](.instructions.md) | 2026-10-06 14:53 SAST | ✅ **UPDATED SESSION CONTEXT** — REVISIONS.md now first in load order; prominent banner link added |

### Verified 2026-09-30 10:15 SAST
| Document | Last Verified | Key Updates |
|----------|---------------|-------------|
| [docs/ADD_MACHINE_BLUEPRINT.md](docs/ADD_MACHINE_BLUEPRINT.md) | 2026-09-30 10:15 SAST | ✅ **PHASE 3C COMPLETE** — Step-by-step onboarding checklist (6 parts); automation script (PowerShell deploy_new_machine.ps1); config templates; rollback procedures; success criteria |
| [docs/GENERIC_MACHINE_ONBOARDING_ARCHITECTURE.md](docs/GENERIC_MACHINE_ONBOARDING_ARCHITECTURE.md) | 2026-09-30 10:15 SAST | ✅ **PHASES 3A-3C COMPLETE** — 5-machine unified dashboard (vp1, vp2, filler820, filler_rebuilt, hmps) live; generic gologix_publisher (10.2 MB binary); config-driven deployment |

### Verified 2026-09-29
| Document | Last Verified | Key Updates |
|----------|---------------|-------------|
| [docs/UNIFIED_DASHBOARD_AGGREGATOR_PLAN.md](docs/UNIFIED_DASHBOARD_AGGREGATOR_PLAN.md) | 2026-09-29 14:45 SAST | 🔵 **PLANNING PHASE** — ISA-95 Level 2 unified dashboard spec; sliding menu/tabbed UI; detailed architecture, data flow, implementation roadmap |
| [deployment_package_10.109.10.11/FINAL_DEPLOYMENT_STATUS.md](deployment_package_10.109.10.11/FINAL_DEPLOYMENT_STATUS.md) | 2026-09-29 14:42 SAST | ✅ **PHASE 2 DEPLOYMENT COMPLETE** — Filler820 + FillerRebuilt live on .11; both dashboards streaming production data; tag config debugged and fixed |

### Verified 2026-09-28
| Document | Last Verified | Purpose |
|----------|---------------|---------|
| [DEPLOYMENT_PACKAGE_SUMMARY.md](DEPLOYMENT_PACKAGE_SUMMARY.md) | 2026-09-28 14:00 SAST | ✅ Phase 2 package ready; all services locally tested |
| [deployment_package_10.109.10.11/DEPLOYMENT_INSTRUCTIONS.md](deployment_package_10.109.10.11/DEPLOYMENT_INSTRUCTIONS.md) | 2026-09-28 14:00 SAST | ✅ Step-by-step deployment walkthrough for .11 |
| [deployment_package_10.109.10.11/README.md](deployment_package_10.109.10.11/README.md) | 2026-09-28 14:00 SAST | ✅ Deployment package overview; quick start guide |
| [docs/HISTORICAL_REPORTING_SERVER_PHASE1.md](docs/HISTORICAL_REPORTING_SERVER_PHASE1.md) | 2026-09-28 14:00 SAST | ✅ PostgreSQL 15 on .11 confirmed; credentials verified |
| [docs/DEPLOY_TO_10.109.10.11_WORK_INSTRUCTION.md](docs/DEPLOY_TO_10.109.10.11_WORK_INSTRUCTION.md) | 2026-09-28 14:00 SAST | ✅ DB provisioning + service installation checklist |
| [docs/GO_ONLY_MIGRATION_PLAN.md](docs/GO_ONLY_MIGRATION_PLAN.md) | 2026-09-28 14:00 SAST | ✅ Phase 1 verified live; Phase 2 ready for deployment |

### Verified 2026-09-15
| Document | Last Verified | Purpose |
|----------|---------------|---------|
| [docs/CONSOLIDATE_TO_10.109.10.11_PLAN.md](docs/CONSOLIDATE_TO_10.109.10.11_PLAN.md) | 2026-09-15 14:00 SAST (header only; body facts superseded by 2026-09-29 gologix pivot) | ⚠️ See 2026-09-29 update above |

---

## 🔍 **How to Use This Index**

### To Walk Back a Timeline
1. **Identify the decision or fact** you're investigating (e.g., "Were toppers blocked as of X date?")
2. **Check the "Last verified" timestamp** in the relevant doc
3. **If older than 3-4 days**, re-confirm the live state (NATS topics, ports, running services) before acting

### To Understand Current State
1. **Start with the most recently verified docs** (top of the "All Date-Stamped Documents" section)
2. **Cross-reference related docs** (e.g., architecture plan + deployment instructions)
3. **Follow the "Quick Links by Task"** section for a specific job

### To Track Changes Session-by-Session
1. **Check session notes in `/memories/repo/migration-decisions-10-109-10-11.md`** for narrative summary
2. **Compare "Last verified" dates** across docs to find what changed
3. **Look for `verified YYYY-MM-DD` tags** within doc sections for fact-level timestamps

---

## 📝 **Timestamp Convention**

All date-stamped documents follow this format:

```markdown
**Created:** YYYY-MM-DD
**Last verified:** YYYY-MM-DD HH:MM TZ
```

Within docs, live facts are tagged: `verified YYYY-MM-DD` (e.g., "verified 2026-09-29")

This allows you to:
- Know when info was last confirmed
- Distinguish between old docs (created long ago, never updated) and recently refreshed ones
- Walk back decisions to specific dates
- Identify stale sections that need re-verification

---

## 🎯 **Current Status at a Glance** (Updated 2026-09-30 14:10 SAST)

| Phase | Status | Key Docs | Decision Date |
|-------|--------|----------|---------------|
| **Phase 0** | ✅ Complete | pch01_production DB created; DowntimeTracker v2 + Operator Dashboard on .11 | 2026-09-15 |
| **Phase 0.5** | ✅ RESOLVED | TopServer OPC UA outage; **gologix direct EtherNet/IP pivot** eliminates dependency | 2026-09-29 |
| **Phase 1** | ✅ Complete | PCH01_ProductionMonitor_v3 live on .11:8088; VP1/VP2 dashboard wired | 2026-09-15 |
| **Phase 2** | ✅ Complete | Filler820 + FillerRebuilt dashboards live on .11:8086 & :8087; both streaming production data | 2026-09-29 14:42 |
| **Phase 3A** | ✅ **COMPLETE** | **Unified dashboard (http://localhost:9000) + 5-machine aggregation LIVE** with NATS-driven metrics | 2026-09-30 14:10 |
| **Phase 3B** | ✅ **COMPLETE** | **Generic gologix_publisher deployed** (Filler820, VP1, VP2 active; FillerRebuilt, HMPS ready) | 2026-09-30 14:10 |
| **Phase 3C** | ✅ **COMPLETE** | **Add Machine Blueprint + automation script** documented in docs/ADD_MACHINE_BLUEPRINT.md | 2026-09-30 10:15 |
| **Phase 4** | 🔴 Pending | plant_dashboard deployment to .11 as service | TBD |

**⭐ MODERN LOCAL DEV SYSTEM READY FOR NEXT SESSION** — See CHEATSHEET.md "Local Development Startup" (4 steps)
