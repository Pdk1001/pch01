# Phase 3C: Generic Machine Onboarding Blueprint
**Document Version:** 2026-09-30 (SAST)  
**Status:** In Progress  
**Author:** PCH01 Engineering Team

---

## Executive Summary

This document provides a step-by-step **Add Machine** blueprint built on the Phase 3A-3B foundation:
- **Phase 3A:** Consolidated VP1/VP2 into unified_dashboard (5-machine aggregation complete)
- **Phase 3B:** Created generic gologix_publisher library (config-driven, 95% code deduplication)
- **Phase 3C:** Package the "Add Machine" process as repeatable, documented checklist + automation

**Outcome:** New machines can be added to the production platform with **no custom code**—only configuration + CSV.

---

## Part 1: Machine Onboarding Checklist

### Step 1: Planning Phase (Sync with Operations)
- [ ] Confirm machine name and ID (e.g., "KS_Line", "ks_line" in config)
- [ ] Confirm PLC tags available (via TopServer OPC UA or direct gologix)
- [ ] Confirm PLC IP address and OPC UA endpoint (default: opc.tcp://10.109.10.8:49320)
- [ ] Confirm NATS topic name (e.g., plc.KSLine, plc.KS_Line, etc.)
- [ ] Confirm unit of production (e.g., cans/min, pouches/min, bottles/hour)
- [ ] Define shift times (day shift start, night shift start—Africa/Johannesburg timezone)
- [ ] Define alert thresholds (efficiency, runtime, downtime targets)

### Step 2: Database Setup

**For pch01_production (VP1/VP2 style machines):**
```sql
-- Already exists; add new machine rows to shift_summaries / downtime_events
INSERT INTO shift_summaries 
  (shift_date, shift_type, machine, started_at, ended_at, pouches_produced, ...)
VALUES 
  (CURRENT_DATE, 'DAY', 'NEW_MACHINE_ID', NOW(), NULL, 0, ...);
```

**For dedicated databases (Filler820 style):**
```bash
# Create new database (replace "ks_line" with machine name)
createdb ks_line_production

# Run schema setup (from SQL template):
psql ks_line_production < /path/to/schema.sql
```

**Connection details in unified_dashboard aggregator:**
- Update `aggregator.go` DatabasePool → add connection for new database
- OR update machines.json → add entry with database name

### Step 3: Configure Publisher

**Create machine JSON config:**
```bash
cp source/gologix_publisher/config/filler820.json \
   source/gologix_publisher/config/ks_line.json
```

**Edit config file (example):**
```json
{
  "machine": {
    "id": "ks_line",
    "name": "KS Line"
  },
  "opc": {
    "endpoint": "opc.tcp://10.109.10.8:49320"
  },
  "nats": {
    "url": "nats://10.109.10.8:4222",
    "topic": "plc.KSLine"
  },
  "tags": {
    "file": "config/tags.csv"
  },
  "poll": {
    "interval": "1s"
  }
}
```

**Create tags CSV:**
```bash
cp source/gologix_publisher/config/tags.csv \
   source/gologix_publisher/config/ks_line_tags.csv
```

**Edit tags CSV format:**
```csv
tag_name,node_id,data_type,enabled
Running,KS_Line.Device1.Global.Running,Boolean,true
Stopped,KS_Line.Device1.Global.Stopped,Boolean,true
ProductionRate,KS_Line.Device1.Global.CurrentRate,Float,true
TotalProduced,KS_Line.Device1.Global.TotalCounter,Int64,true
# ... more tags
```

### Step 4: Configure Dashboard

**Update machines.json in unified_dashboard:**
```json
{
  "id": "ks_line",
  "name": "KS Line",
  "description": "KS Line Production Unit",
  "icon": "🏭",
  "color": "#FF5722",
  "database": {
    "name": "ks_line_production",
    "tables": {
      "metrics": "production_metrics",
      "downtime": "downtime_events",
      "shifts": "shift_summaries",
      "maintenance": "maintenance_logs",
      "faults": "fault_history",
      "spare_parts": "spare_parts_inventory"
    }
  },
  "nats_topic": "plc.KSLine",
  "unit": "cans/min",
  "sub_items": [ /* copy from existing machine */ ]
}
```

**Update aggregator.go (if using new database):**
```go
// In GetMachineDashboard():
if machine.Database.Name == "ks_line_production" {
  // Add custom query logic if schema differs from standard
}
```

### Step 5: NSSM Service Installation (Windows .11 Server)

**Deploy publisher service:**
```powershell
# Build generic publisher
cd source/gologix_publisher
go build -o gologix_publisher.exe

# Copy to .11 server
scp gologix_publisher.exe user@10.109.10.11:C:\Services\publishers\

# Copy config
scp config/ks_line.json user@10.109.10.11:C:\Services\publishers\

# Create NSSM service
nssm install KSLinePublisher "C:\Services\publishers\gologix_publisher.exe" -config "C:\Services\publishers\ks_line.json"
nssm set KSLinePublisher AppDirectory "C:\Services\publishers\"
nssm set KSLinePublisher AppStdout "C:\Services\logs\ks_line_publisher.log"
nssm set KSLinePublisher AppStderr "C:\Services\logs\ks_line_publisher_err.log"
nssm start KSLinePublisher
```

**Deploy dashboard update:**
```powershell
cd source/unified_dashboard
go build -o unified_dashboard.exe

# Copy binary to .11
scp unified_dashboard.exe user@10.109.10.11:C:\Services\

# Restart dashboard service (will pick up new machines.json)
nssm stop UnifiedDashboard
nssm start UnifiedDashboard
```

### Step 6: Testing & Validation

**Verify publisher is running:**
```bash
nssm status KSLinePublisher
# Output: SERVICE_RUNNING
```

**Check NATS topic:**
```bash
nats sub plc.KSLine
# Listen for messages (should see JSON every second)
```

**Verify in dashboard:**
- Open http://10.109.10.11:9000 (or localhost:9000 if testing locally)
- Check sidebar: Should show new machine
- Click machine name → Dashboard tab
- Verify 8 metrics display (status, rate, produced, runtime, downtime, efficiency, etc.)

**Check API endpoints:**
```bash
curl http://10.109.10.11:9000/api/machines/ks_line/dashboard
# Returns JSON with all 8 metrics
```

---

## Part 2: Automation Script (PowerShell)

**File: `scripts/deploy_new_machine.ps1`**

```powershell
param(
    [Parameter(Mandatory=$true)]
    [string]$MachineName,
    
    [Parameter(Mandatory=$true)]
    [string]$MachineID,
    
    [Parameter(Mandatory=$true)]
    [string]$OPCTopic,
    
    [Parameter(Mandatory=$true)]
    [string]$NATSTopic,
    
    [Parameter(Mandatory=$true)]
    [string]$Unit,
    
    [string]$OPCEndpoint = "opc.tcp://10.109.10.8:49320",
    [string]$NATSBroker = "nats://10.109.10.8:4222",
    [string]$TemplateTagsFile = "source/gologix_publisher/config/tags.csv"
)

# Validate inputs
if (-not (Test-Path $TemplateTagsFile)) {
    Write-Error "Template tags file not found: $TemplateTagsFile"
    exit 1
}

# Create config JSON
$configJson = @{
    machine = @{
        id = $MachineID
        name = $MachineName
    }
    opc = @{
        endpoint = $OPCEndpoint
    }
    nats = @{
        url = $NATSBroker
        topic = $NATSTopic
    }
    tags = @{
        file = "config/${MachineID}_tags.csv"
    }
    poll = @{
        interval = "1s"
    }
} | ConvertTo-Json

# Save config
$configPath = "source/gologix_publisher/config/${MachineID}.json"
$configJson | Out-File -FilePath $configPath -Encoding UTF8

Write-Host "Created config: $configPath"

# Copy tags file
$tagsPath = "source/gologix_publisher/config/${MachineID}_tags.csv"
Copy-Item $TemplateTagsFile $tagsPath
Write-Host "Created tags template: $tagsPath"
Write-Host "TODO: Edit $tagsPath to add machine-specific OPC tags"

# Create database setup SQL (template)
$dbSetupSql = @"
-- Create database for $MachineName
CREATE DATABASE ${MachineID}_production;

-- Switch to new database
\c ${MachineID}_production

-- Create schema (copy from template or Phase 1 historical_reporting_server)
CREATE TABLE IF NOT EXISTS production_metrics (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    status VARCHAR(20),
    rate FLOAT,
    produced_shift BIGINT,
    total_counter BIGINT
);

CREATE TABLE IF NOT EXISTS shift_summaries (
    id SERIAL PRIMARY KEY,
    shift_date DATE NOT NULL,
    shift_type VARCHAR(5) NOT NULL,
    machine VARCHAR(50) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    ended_at TIMESTAMPTZ,
    produced_count BIGINT,
    target_count BIGINT,
    uptime_percent FLOAT,
    downtime_minutes INT,
    stoppage_count INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(shift_date, shift_type, machine)
);

CREATE TABLE IF NOT EXISTS downtime_events (
    id SERIAL PRIMARY KEY,
    shift_id INT REFERENCES shift_summaries(id),
    machine VARCHAR(50) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    resolved_at TIMESTAMPTZ,
    duration_seconds INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
"@

$dbSetupPath = "source/gologix_publisher/config/${MachineID}_schema.sql"
$dbSetupSql | Out-File -FilePath $dbSetupPath -Encoding UTF8
Write-Host "Created database schema template: $dbSetupPath"

Write-Host ""
Write-Host "Machine Onboarding Complete! Next steps:"
Write-Host "1. Edit $tagsPath to add OPC UA tags for $MachineName"
Write-Host "2. Run SQL from $dbSetupPath to create database"
Write-Host "3. Update source/unified_dashboard/config/machines.json with new machine entry"
Write-Host "4. Deploy to .11: gologix_publisher.exe + config JSON + tags CSV"
Write-Host "5. Create NSSM service: nssm install ${MachineID}Publisher ..."
Write-Host "6. Verify in dashboard: http://10.109.10.11:9000"
```

**Usage:**
```powershell
.\scripts\deploy_new_machine.ps1 `
  -MachineName "KS Line" `
  -MachineID "ks_line" `
  -OPCTopic "KS_Line.Device1.Global" `
  -NATSTopic "plc.KSLine" `
  -Unit "cans/min"
```

---

## Part 3: Configuration Templates

### Machine Entry Template (machines.json)
See: [source/unified_dashboard/config/machines.json](../source/unified_dashboard/config/machines.json) — copy/paste existing machine block and update:
- `id` → new machine ID (lowercase, underscore-separated)
- `name` → display name
- `color` → hex color (unused current implementation, but useful for future UI themes)
- `database.name` → database name (e.g., `ks_line_production`)
- `nats_topic` → NATS topic (e.g., `plc.KSLine`)
- `unit` → production unit (e.g., `cans/min`, `pouches/min`)

### Tags CSV Template
See: [source/gologix_publisher/config/tags.csv](../source/gologix_publisher/config/tags.csv)

Format: `tag_name, node_id, data_type, enabled`
- **tag_name:** Local identifier for display/UI (e.g., `Running`, `ProductionRate`)
- **node_id:** OPC UA node ID path (e.g., `KS_Line.Device1.Global.Running`)
- **data_type:** Type hint (Boolean, Float, Int64, String, etc.)
- **enabled:** true/false (if false, tag is not polled)

### Config JSON Template
See: [source/gologix_publisher/config/filler820.json](../source/gologix_publisher/config/filler820.json)

---

## Part 4: Deployment Architecture Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│ Local Development (D:\PCH01_Production)                         │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  source/gologix_publisher/           NEW MACHINE FILES          │
│  ├── main.go (generic)               ├── config/ks_line.json    │
│  ├── gologix_publisher.exe ◄────────────── tags.csv            │
│  ├── pkg/                            └── schema.sql (optional)  │
│  └── config/                                                     │
│      ├── filler820.json (existing)                              │
│      ├── filler_rebuilt.json                                    │
│      ├── hmps.json                                              │
│      └── ks_line.json ◄────────────── NEW                       │
│                                                                  │
│  source/unified_dashboard/           UPDATED DASHBOARD          │
│  ├── config/machines.json ◄─────────── NEW: ks_line entry      │
│  └── gologix_publisher.exe (binary)                             │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
                            │
                            ↓ SCP Deploy
┌─────────────────────────────────────────────────────────────────┐
│ .11 Server (10.109.10.11:9000)                                  │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  C:\Services\                                                   │
│  ├── publishers/                                                │
│  │   ├── gologix_publisher.exe (single binary)                  │
│  │   ├── filler820.json ──────► NSSM Service                    │
│  │   ├── filler_rebuilt.json ──► NSSM Service                   │
│  │   ├── hmps.json ────────────► NSSM Service                   │
│  │   └── ks_line.json ─────────► NSSM Service (NEW)            │
│  │                                                               │
│  ├── unified_dashboard/                                         │
│  │   ├── unified_dashboard.exe                                  │
│  │   └── config/machines.json (includes ks_line entry)          │
│  │                                                               │
│  └── logs/ (service output redirected here)                     │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
                            │
                            ↓
┌─────────────────────────────────────────────────────────────────┐
│ Database (.8 or .11)                   NATS Broker (.8)         │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│ PostgreSQL 15                          NATS 2.10                │
│ ├── ks_line_production (NEW)           Topic: plc.KSLine (NEW)  │
│ │   ├── production_metrics             Subscribed by:            │
│ │   ├── shift_summaries                └─► unified_dashboard     │
│ │   └── downtime_events                                          │
│ │                                                               │
│ └─ [existing databases]                [existing topics]        │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## Part 5: Rollback Procedure

If new machine deployment fails:

1. **Stop publisher service:**
   ```powershell
   nssm stop ${MachineID}Publisher
   ```

2. **Stop dashboard (to prevent API errors):**
   ```powershell
   nssm stop UnifiedDashboard
   ```

3. **Restore previous machines.json:**
   ```powershell
   # Remove new machine entry from machines.json
   # Keep only existing machines (filler820, filler_rebuilt, hmps, vp1, vp2)
   ```

4. **Restart dashboard:**
   ```powershell
   nssm start UnifiedDashboard
   ```

5. **Verify previous machines:**
   - http://10.109.10.11:9000 should show 5 machines (not 6)
   - Each machine should have full metrics

6. **Troubleshoot:**
   - Check logs: `C:\Services\logs\${MachineID}_publisher_err.log`
   - Verify OPC tags and NATS topic are correct
   - Test NATS: `nats sub plc.KSLine` (should see messages or timeout)

---

## Part 6: Success Criteria

Machine is successfully onboarded when:

- [ ] Publisher service runs without errors: `nssm status ${MachineID}Publisher` = SERVICE_RUNNING
- [ ] NATS topic receives messages: `nats sub plc.${Topic}` shows JSON every 1-5 seconds
- [ ] Dashboard displays machine in sidebar
- [ ] Dashboard shows all 8 metrics for new machine (Status, Rate, Produced, Runtime, Downtime, Efficiency, etc.)
- [ ] API endpoint works: `curl http://10.109.10.11:9000/api/machines/${id}/dashboard` returns JSON
- [ ] Database (if new) has shift_summaries or production_metrics rows for current date
- [ ] Mock data fallback works if database unavailable (dashboard shows default values)

---

## Version History

| Date | Version | Change |
|------|---------|--------|
| 2026-09-30 | 1.0 | Initial Phase 3C blueprint (Phases 3A-3B complete) |

---

## Related Documents

- [GENERIC_MACHINE_ONBOARDING_ARCHITECTURE.md](./GENERIC_MACHINE_ONBOARDING_ARCHITECTURE.md) — Phase 3A-3C master architecture
- [source/unified_dashboard/config/machines.json](../source/unified_dashboard/config/machines.json) — Dashboard machine config template
- [source/gologix_publisher/config/filler820.json](../source/gologix_publisher/config/filler820.json) — Publisher config template
- [OPERATIONS_GUIDE.md](./OPERATIONS_GUIDE.md) — How to operate deployed services
- [DEPLOYMENT_INSTRUCTIONS.md](../DEPLOYMENT_INSTRUCTIONS.md) — Deployment procedures to .11
