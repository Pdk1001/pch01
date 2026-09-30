# Generic Machine Onboarding Architecture

**Created:** 2026-09-30 08:32 SAST  
**Last verified:** 2026-09-30 08:32 SAST  
**Status:** Planning phase (Phase 3A-3C design)

---

## Executive Summary

Current implementation requires **per-machine code duplication**: separate publisher binaries, separate monitor services, separate deployment scripts. This document proposes a **generic, config-driven architecture** where adding a new production machine requires only **configuration files and NSSM registry entries**, not code changes or recompilation.

---

## Problem Statement

### Current State (2026-09-30)

**Publisher Layer:**
- `filler820_publisher.exe` — hard-coded for PLC 10.109.99.127, tags in code
- `filler_rebuilt_publisher.exe` — fork of Filler820, hard-coded for PLC 10.109.99.126
- `hmps_publisher.exe` — separate fork, hard-coded for PLC 192.168.1.113
- Each is a separate Go main.go, compiled independently, deployed as separate NSSM service

**Monitor Layer:**
- `pch01_monitor.exe` — VP1/VP2 specific, queries pch01_production DB
- `filler820_monitor.exe` — Filler820 specific (local only, not yet deployed)
- `downtime_tracker_hmps.exe` — HMPS specific (on .8)

**Aggregation Layer:**
- `unified_dashboard.exe` — Generic aggregator (handles multiple DBs, but will consolidate pch01+filler820+filler_rebuilt+hmps into one service)

**Problem:** To add a 6th production machine (e.g., KS_Line, Retort, CanWasher):
1. Copy/fork existing publisher source code
2. Modify PLC IP, NATS topic, tag list
3. Write monitor for that machine (or extend unified_dashboard)
4. Compile new binaries
5. Write deployment scripts
6. Maintain multiple code branches

**Cost per new machine:** 6-8 hours (code duplication, testing, scripting)

### Why This Matters

- **Factory has 20+ Kepware channels** (CanWasher, Pouch_Line_01, Retorts, etc.) — potential future machines
- **Each addition multiplies maintenance burden** — more binaries, more services, more deployment scripting
- **Onboarding is tribal knowledge** — new engineer must understand 3 different publisher patterns
- **Scaling antipattern** — contradicts "write once, deploy many" principle

---

## Solution Architecture

### Three-Tier Refactor

#### **Tier 1: Generic Gologix Publisher** (single binary, config-driven)

**Current state:** 3 separate binaries (filler820_publisher, filler_rebuilt_publisher, hmps_publisher)

**Target state:** 1 binary deployed N times with different config files

**Implementation:**

```
source/
├── gologix_publisher/
│   ├── main.go             (generic entry point)
│   ├── publisher.go        (EtherNet/IP + NATS logic)
│   ├── config/
│   │   ├── schema.json     (config validation schema)
│   │   ├── filler820.json       (example: PLC IP, NATS topic, tag CSV)
│   │   ├── filler_rebuilt.json
│   │   ├── hmps.json
│   │   └── retort.json          (example: future machine)
│   ├── tags/
│   │   ├── filler820.csv        (tag list per machine)
│   │   ├── filler_rebuilt.csv
│   │   └── hmps.csv
│   └── go.mod
```

**Config file format (filler820.json):**
```json
{
  "machine_id": "filler820",
  "machine_name": "Filler 820",
  "plc": {
    "type": "ethernet_ip",
    "ip": "10.109.99.127",
    "port": 2222,
    "tags_csv": "tags/filler820.csv"
  },
  "nats": {
    "server": "nats://10.109.10.8:4222",
    "topic": "plc.Filler820",
    "publish_interval_ms": 1000
  },
  "logging": {
    "level": "info",
    "file": "logs/filler820_publisher.log"
  }
}
```

**Invocation (NSSM):**
```powershell
# Service: Filler820_Publisher
nssm install Filler820_Publisher "C:\Services\gologix_publisher\gologix_publisher.exe" "-config" "C:\Services\gologix_publisher\config\filler820.json"

# Service: FillerRebuilt_Publisher  
nssm install FillerRebuilt_Publisher "C:\Services\gologix_publisher\gologix_publisher.exe" "-config" "C:\Services\gologix_publisher\config\filler_rebuilt.json"

# Service: HMPS_Publisher
nssm install HMPS_Publisher "C:\Services\gologix_publisher\gologix_publisher.exe" "-config" "C:\Services\gologix_publisher\config\hmps.json"
```

**Benefits:**
- Single codebase to maintain
- New machine = new config file + tags CSV + NSSM entry (no coding)
- Config validation at startup
- Consistent NATS output format for all machines

---

#### **Tier 2: Unified Dashboard** (config-driven aggregator, already generic)

**Current state:** Aggregates Filler820, FillerRebuilt, HMPS from 3 PostgreSQL DBs via config.json

**Target state:** Add VP1/VP2, ready for any future machine

**Configuration (machines.json):**
```json
{
  "machines": [
    {
      "id": "filler820",
      "name": "Filler 820",
      "database": {
        "name": "filler820_production",
        "tables": {
          "metrics": "production_metrics",
          "downtime": "downtime_events",
          "shifts": "shift_summaries"
        }
      }
    },
    {
      "id": "vp1",
      "name": "VP1 Volpak",
      "database": {
        "name": "pch01_production",
        "tables": {
          "metrics": "production_metrics",
          "downtime": "downtime_events",
          "shifts": "shift_summaries"
        }
      }
    },
    {
      "id": "future_machine",
      "name": "Future Device",
      "database": {
        "name": "future_production",
        "tables": { /* same schema */ }
      }
    }
  ]
}
```

**How it works:**
1. Load machines.json at startup
2. Create PostgreSQL connection pool for each machine's database
3. For each API call: /api/machines/{id}/dashboard → query that machine's DB
4. Consistent API response schema across all machines

**Deployment path:** C:\Services\unified_dashboard\machines.json

**New machine steps:**
1. Create PostgreSQL database (future_production) with standard schema
2. Add entry to machines.json
3. Restart unified_dashboard service
4. Dashboard auto-renders new sidebar entry

---

#### **Tier 3: Deployment Automation** (PowerShell blueprint)

**Target:** Single script template to add any machine

```powershell
# deploy_machine.ps1
param(
    [string]$MachineName = "filler820",
    [string]$MachineType = "filler",  # filler, hmps, retort, etc.
    [string]$PlcIp,
    [string]$PlcPort = 2222,
    [string]$NatsTopic = "plc.Filler820",
    [string]$DbName = "filler820_production",
    [string]$ServicePort = 8086
)

# Step 1: Create PostgreSQL database
Create-PchPostgresDb -DbName $DbName

# Step 2: Generate gologix_publisher config
$config = @{
    machine_id = $MachineName
    plc = @{
        ip = $PlcIp
        port = $PlcPort
        tags_csv = "tags/$MachineName.csv"
    }
    nats = @{
        topic = $NatsTopic
    }
}
$config | ConvertTo-Json | Out-File "config/$MachineName.json"

# Step 3: Install NSSM service
nssm install "${MachineName}_Publisher" ...

# Step 4: Add to unified_dashboard machines.json
Add-MachineToConfig -MachineId $MachineName -DbName $DbName

# Step 5: Restart unified_dashboard
Restart-Service PCH01_UnifiedDashboard
```

---

## Implementation Roadmap

### Phase 3A: Consolidate VP1/VP2 (1 hour)

**Objective:** Extend unified_dashboard to include VP1/VP2 from pch01_production

**Scope:**
- Add pch01_production DB to DatabasePool (aggregator.go)
- Add vp1/vp2 entries to machines.json
- Test: all 5 machines render in sidebar + dashboard
- Retire pch01_monitor service

**Deliverables:**
- unified_dashboard.exe updated binary
- Updated machines.json with VP1/VP2 entries
- Session notes on test results

---

### Phase 3B: Generic Publisher (4-6 hours)

**Objective:** Refactor 3 machine-specific publishers → 1 generic gologix_publisher

**Scope:**
- Create source/gologix_publisher/ structure
- Extract common logic (PLC connect, tag read, NATS publish, config loading)
- Implement config validation schema
- Test: deploy gologix_publisher.exe with filler820.json, filler_rebuilt.json, hmps.json configs
- Verify NATS output format matches current behavior
- Update deployment scripts to reference new binary

**Deliverables:**
- gologix_publisher.exe binary (single, deployed 3x via NSSM with different configs)
- 3 config files (filler820.json, filler_rebuilt.json, hmps.json)
- Tag CSV files (unchanged)
- NSSM registry backup (before swap)
- Rollback plan (old binaries kept)

**Risk mitigation:**
- Parallel-run for 1 week: gologix_publisher + old publishers running simultaneously
- Compare NATS message streams (should be identical)
- Rollback procedure if divergence detected

---

### Phase 3C: Documentation + Blueprint (2 hours)

**Objective:** Package "Add a New Machine" as repeatable process

**Deliverables:**
1. **docs/ADD_MACHINE_BLUEPRINT.md**
   - Step-by-step checklist
   - Config file template
   - NSSM registry commands
   - Database setup SQL

2. **deploy/machine_template/**
   - config/machine_template.json (template)
   - tags/machine_template.csv (example structure)

3. **scripts/deploy_new_machine.ps1**
   - Parameterized PowerShell
   - Prompts for machine details
   - Auto-generates config
   - Creates DB
   - Installs NSSM service
   - Updates machines.json

4. **Progress tracking** in this document (see below)

---

## Key Design Principles

1. **Configuration, not Code**
   - Machine-specific details (IP, NATS topic, tag list) in config files
   - Common logic in source code (publish once, deploy many)

2. **Idempotent Deployment**
   - Adding same machine twice = safe (config file overwrites, NSSM updates)
   - Operator doesn't need to care about internal registry state

3. **Consistent Schema Across Machines**
   - All PostgreSQL databases have same table structure
   - unified_dashboard queries are machine-agnostic
   - Adding new machine schema = only update machines.json

4. **Backwards Compatibility**
   - Old machine-specific publishers can coexist during rollover
   - NATS output format unchanged
   - Dashboard API endpoints unchanged

5. **Observability + Rollback**
   - Config validation logged at startup
   - Service health checks: /health endpoint per machine
   - Binary swaps backed up with date stamps
   - Rollback = restore previous binary, restart NSSM

---

## Success Criteria

By end of Phase 3C:

✅ **Tier 1:** Single gologix_publisher.exe deployed 3+ times (filler820, filler_rebuilt, hmps) with different configs  
✅ **Tier 2:** unified_dashboard serves 5 machines (vp1, vp2, f820, frb, hmps) from machines.json  
✅ **Tier 3:** "Add new machine" script automates: config gen → DB creation → NSSM install → machines.json update  

**Verification:**
- Dashboard renders all 5 machines correctly ✅
- NATS topics publishing correct data ✅
- API endpoints consistent across all machines ✅
- Script successfully deploys new machine (test machine or KS_Line) ✅

---

## Session Progress Tracking

### Session 2026-09-30 — Architecture Planning

**Time: 08:32 SAST**

**Completed:**
- [x] Analyzed current publisher duplication (3 binaries, 3 main.go files)
- [x] Analyzed unified_dashboard scalability (already generic for monitors)
- [x] Designed generic gologix_publisher config-driven approach
- [x] Documented 3-phase implementation roadmap
- [x] Created this architecture document

**Decisions Made:**
- ✅ Proceed with Phase 3A (VP1/VP2 consolidation) first
- ✅ Then Phase 3B (generic publisher refactor)
- ✅ Document as we go with this file as master reference

**Next Session Tasks:**
1. Phase 3A implementation (1 hour):
   - Extend unified_dashboard DatabasePool for pch01_production
   - Add vp1/vp2 to machines.json
   - Test + retire pch01_monitor

2. Phase 3B implementation (4-6 hours):
   - Create gologix_publisher skeleton
   - Refactor filler820_publisher logic
   - Config validation
   - Test with all 3 machines

**Blockers:** None identified

**Questions for Next Session:** None

---

## Appendix: Related Documents

- **CONSOLIDATE_TO_10.109.10.11_PLAN.md** — Migration phases (Phases 1-5)
- **UNIFIED_DASHBOARD_AGGREGATOR_PLAN.md** — Dashboard Phase 3A details
- **QUICK_REFERENCE.md** — Service table (to be updated with generic publisher)
- **ADD_MACHINE_BLUEPRINT.md** — (to be created in Phase 3C)

---

## Glossary

| Term | Definition |
|------|-----------|
| **gologix_publisher** | Generic EtherNet/IP publisher, config-driven, replaces 3 machine-specific binaries |
| **machines.json** | Configuration for unified_dashboard aggregator; lists all machines + their DB connections |
| **DatabasePool** | Go pattern in unified_dashboard for managing multiple PostgreSQL connections |
| **NSSM** | Non-Sucking Service Manager; Windows service wrapper (using C:\Services\) |
| **Tier** | Layer of architecture: Publisher (1), Monitor (2), Dashboard (3) |
| **Config validation** | At startup, gologix_publisher checks config.json for required fields + valid NATS server |

