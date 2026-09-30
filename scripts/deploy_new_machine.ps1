# Deploy a new machine to PCH01 production platform
# Usage: .\deploy_new_machine.ps1 -MachineName "KS Line" -MachineID "ks_line" -OPCTopic "KS_Line.Device1.Global" -NATSTopic "plc.KSLine" -Unit "cans/min"

param(
    [Parameter(Mandatory=$true, HelpMessage="Display name of the machine (e.g., 'KS Line')")]
    [string]$MachineName,
    
    [Parameter(Mandatory=$true, HelpMessage="Machine ID for configs (lowercase, e.g., 'ks_line')")]
    [string]$MachineID,
    
    [Parameter(Mandatory=$true, HelpMessage="OPC UA topic/path (e.g., 'KS_Line.Device1.Global')")]
    [string]$OPCTopic,
    
    [Parameter(Mandatory=$true, HelpMessage="NATS topic (e.g., 'plc.KSLine')")]
    [string]$NATSTopic,
    
    [Parameter(Mandatory=$true, HelpMessage="Production unit (e.g., 'cans/min', 'pouches/min')")]
    [string]$Unit,
    
    [string]$OPCEndpoint = "opc.tcp://10.109.10.8:49320",
    [string]$NATSBroker = "nats://10.109.10.8:4222",
    [string]$TemplateTagsFile = "source\gologix_publisher\config\tags.csv",
    [string]$DashboardColorHex = "#9C27B0"
)

$ErrorActionPreference = "Stop"

function Write-Step {
    param([string]$Message)
    Write-Host "━━━ $Message" -ForegroundColor Cyan
}

function Write-Success {
    param([string]$Message)
    Write-Host "✓ $Message" -ForegroundColor Green
}

function Write-Error-Custom {
    param([string]$Message)
    Write-Host "✗ ERROR: $Message" -ForegroundColor Red
}

function Write-TODO {
    param([string]$Message)
    Write-Host "TODO: $Message" -ForegroundColor Yellow
}

Write-Step "PCH01 Machine Onboarding Script"
Write-Host "Machine: $MachineName ($MachineID)"
Write-Host "Unit: $Unit"
Write-Host "NATS Topic: $NATSTopic"
Write-Host ""

# ====== VALIDATION ======
Write-Step "Validating inputs..."

if ($MachineID -match '[A-Z]') {
    Write-Error-Custom "MachineID must be lowercase (got: $MachineID)"
    exit 1
}

if (-not (Test-Path $TemplateTagsFile)) {
    Write-Error-Custom "Template tags file not found: $TemplateTagsFile"
    exit 1
}

Write-Success "Validation passed"

# ====== CREATE PUBLISHER CONFIG ======
Write-Step "Creating publisher configuration..."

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
} | ConvertTo-Json -Depth 3

$configPath = "source\gologix_publisher\config\${MachineID}.json"
$configJson | Out-File -FilePath $configPath -Encoding UTF8 -Force

Write-Success "Created publisher config: $configPath"

# ====== COPY TAGS TEMPLATE ======
Write-Step "Creating tags template..."

$tagsPath = "source\gologix_publisher\config\${MachineID}_tags.csv"
Copy-Item -Path $TemplateTagsFile -Destination $tagsPath -Force

Write-Success "Created tags template: $tagsPath"
Write-TODO "Edit $tagsPath to add machine-specific OPC tags (update node_id for each row)"

# ====== CREATE DATABASE SCHEMA TEMPLATE ======
Write-Step "Creating database schema template..."

$dbSetupSql = @"
-- PCH01 Production Database Setup for $MachineName
-- Machine ID: $MachineID
-- Created: $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')

-- Create database
CREATE DATABASE IF NOT EXISTS ${MachineID}_production;

-- Connect to new database
\c ${MachineID}_production

-- Production metrics table (latest status/performance)
CREATE TABLE IF NOT EXISTS production_metrics (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    status VARCHAR(20) NOT NULL DEFAULT 'UNKNOWN',
    rate FLOAT NOT NULL DEFAULT 0.0,
    produced_shift BIGINT NOT NULL DEFAULT 0,
    total_counter BIGINT NOT NULL DEFAULT 0,
    running_seconds INT DEFAULT 0,
    stopped_seconds INT DEFAULT 0,
    efficiency_pct FLOAT DEFAULT 0.0
);

-- Shift summaries (day/night aggregations)
CREATE TABLE IF NOT EXISTS shift_summaries (
    id SERIAL PRIMARY KEY,
    shift_date DATE NOT NULL,
    shift_type VARCHAR(5) NOT NULL DEFAULT 'DAY',
    machine VARCHAR(50) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    ended_at TIMESTAMPTZ,
    produced_count BIGINT DEFAULT 0,
    target_count BIGINT DEFAULT 0,
    uptime_percent FLOAT DEFAULT 0.0,
    downtime_minutes INT DEFAULT 0,
    running_seconds INT DEFAULT 0,
    stopped_seconds INT DEFAULT 0,
    efficiency_pct FLOAT DEFAULT 0.0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(shift_date, shift_type, machine)
);

-- Downtime events (stoppage tracking)
CREATE TABLE IF NOT EXISTS downtime_events (
    id SERIAL PRIMARY KEY,
    shift_id INT REFERENCES shift_summaries(id) ON DELETE CASCADE,
    machine VARCHAR(50) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    resolved_at TIMESTAMPTZ,
    duration_seconds INT,
    reason VARCHAR(255),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Maintenance logs (preventive/corrective actions)
CREATE TABLE IF NOT EXISTS maintenance_logs (
    id SERIAL PRIMARY KEY,
    machine VARCHAR(50) NOT NULL,
    maintenance_type VARCHAR(20) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ,
    duration_minutes INT,
    performed_by VARCHAR(100),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Fault history (errors/warnings from PLC)
CREATE TABLE IF NOT EXISTS fault_history (
    id SERIAL PRIMARY KEY,
    machine VARCHAR(50) NOT NULL,
    fault_code VARCHAR(50),
    fault_text TEXT,
    triggered_at TIMESTAMPTZ NOT NULL,
    cleared_at TIMESTAMPTZ,
    severity VARCHAR(20),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_production_metrics_created ON production_metrics(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_shift_summaries_date ON shift_summaries(shift_date, machine);
CREATE INDEX IF NOT EXISTS idx_downtime_events_machine ON downtime_events(machine, started_at DESC);
CREATE INDEX IF NOT EXISTS idx_maintenance_logs_date ON maintenance_logs(started_at DESC);
CREATE INDEX IF NOT EXISTS idx_fault_history_date ON fault_history(triggered_at DESC);

-- Grant permissions (update username/password as needed)
-- GRANT ALL PRIVILEGES ON DATABASE ${MachineID}_production TO pch01_user;
-- GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO pch01_user;
"@

$dbSetupPath = "source\gologix_publisher\config\${MachineID}_schema.sql"
$dbSetupSql | Out-File -FilePath $dbSetupPath -Encoding UTF8 -Force

Write-Success "Created database schema template: $dbSetupPath"
Write-TODO "Run schema setup: psql -U postgres ${MachineID}_production < $dbSetupPath"

# ====== CREATE DASHBOARD MACHINE ENTRY ======
Write-Step "Creating dashboard machine entry template..."

$dashboardEntry = @{
    id = $MachineID
    name = $MachineName
    description = "$MachineName Production Unit"
    icon = "🏭"
    color = $DashboardColorHex
    database = @{
        name = "${MachineID}_production"
        tables = @{
            metrics = "production_metrics"
            downtime = "downtime_events"
            shifts = "shift_summaries"
            maintenance = "maintenance_logs"
            faults = "fault_history"
            spare_parts = "spare_parts_inventory"
        }
    }
    nats_topic = $NATSTopic
    unit = $Unit
    sub_items = @(
        @{ name = "Device 1"; tag_prefix = "Device1" }
    )
} | ConvertTo-Json -Depth 5

$machinesJsonPath = "source\unified_dashboard\config\machines.json"
Write-Host ""
Write-TODO "Add this entry to $machinesJsonPath (inside the machines array):"
Write-Host ""
Write-Host $dashboardEntry
Write-Host ""

# ====== SUMMARY ======
Write-Step "Machine Onboarding Package Complete!"
Write-Host ""
Write-Host "Files created:" -ForegroundColor White
Write-Host "  • $configPath (publisher config)"
Write-Host "  • $tagsPath (OPC tags template)"
Write-Host "  • $dbSetupPath (database schema)"
Write-Host ""
Write-Host "Next steps:" -ForegroundColor Yellow
Write-Host "  1. Edit $tagsPath"
Write-Host "     - Update each OPC tag's node_id for $MachineName"
Write-Host "     - Example: KS_Line.Device1.Global.Running → node_id for this machine"
Write-Host ""
Write-Host "  2. Setup database:"
Write-Host "     psql -U postgres -f '$dbSetupPath'"
Write-Host ""
Write-Host "  3. Update unified_dashboard config:"
Write-Host "     - Edit: $machinesJsonPath"
Write-Host "     - Add new entry (JSON provided above)"
Write-Host ""
Write-Host "  4. Recompile and deploy:"
Write-Host "     cd source\gologix_publisher"
Write-Host "     go build -o gologix_publisher.exe"
Write-Host "     scp gologix_publisher.exe user@10.109.10.11:C:\Services\publishers\"
Write-Host "     scp config\${MachineID}.json user@10.109.10.11:C:\Services\publishers\"
Write-Host "     scp config\${MachineID}_tags.csv user@10.109.10.11:C:\Services\publishers\config\"
Write-Host ""
Write-Host "  5. Create NSSM service on .11:"
Write-Host "     nssm install ${MachineID}Publisher `"
Write-Host "       C:\Services\publishers\gologix_publisher.exe`" -config `"
Write-Host "       C:\Services\publishers\config\${MachineID}.json`""
Write-Host "     nssm start ${MachineID}Publisher"
Write-Host ""
Write-Host "  6. Verify in dashboard:"
Write-Host "     http://10.109.10.11:9000 (sidebar should show new machine)"
Write-Host ""
Write-Host "  7. Monitor NATS:"
Write-Host "     nats sub $NATSTopic"
Write-Host ""
Write-Success "Ready for deployment!"
