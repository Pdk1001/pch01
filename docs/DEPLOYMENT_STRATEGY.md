# PCH01 Production Monitor - Deployment Strategy
## Phase 1: Core Services Deployment to Windows Server 2016

**Document Version:** 1.0  
**Created:** February 4, 2026  
**Target Environment:** Windows Server 2016 Standard (10.109.10.8)  
**Deployment Phase:** Phase 1 - Core Services Only

---

## Table of Contents
1. [Deployment Overview](#deployment-overview)
2. [Pre-Deployment Requirements](#pre-deployment-requirements)
3. [Code Preparation](#code-preparation)
4. [Build Process](#build-process)
5. [Server File Structure](#server-file-structure)
6. [Deployment Steps](#deployment-steps)
7. [Windows Service Configuration](#windows-service-configuration)
8. [Verification & Testing](#verification--testing)
9. [Monitoring & Maintenance](#monitoring--maintenance)
10. [Rollback Procedures](#rollback-procedures)

---

## Deployment Overview

### Phase 1 Scope (Current)
✅ **Deploy Now:**
- PLC Monitor (`plc_monitor_new.exe`)
- Shift Summary Service (`production_monitor_v4_calendar_fixed.exe`)
- Production Reporting API (`reporting_api.exe`)
- Downtime Tracker (`downtime_tracker_v2.exe`)

❌ **NOT Deploying (Future Phases):**
- Alarm Manager (requires refactoring)
- Dashboard (requires alarm manager cleanup)

### Target Architecture
```
                    ┌──────────────────┐
                    │   PCH01 PLC      │
                    │ 10.109.99.120    │
                    └────────┬─────────┘
                             │
                    ┌────────▼─────────┐
                    │  PLC Monitor     │
                    │  (Port: N/A)     │
                    └────────┬─────────┘
                             │
                ┌────────────▼────────────┐
                │   NATS Message Broker   │
                │   10.109.10.8:4222      │
                └─────────────┬───────────┘
                              │
        ┌─────────────────────┼─────────────────────┐
        │                     │                     │
┌───────▼───────┐   ┌────────▼────────┐   ┌───────▼──────┐
│ Shift Summary │   │ Downtime        │   │ Reporting    │
│ Service       │   │ Tracker         │   │ API          │
│ Port: 8082    │   │ Port: 8083      │   │ Port: 8084   │
└───────┬───────┘   └────────┬────────┘   └───────┬──────┘
        │                    │                    │
        │ SQLite DBs         │ SQLite DB          │
        └────────────────────┴────────────────────┘
```

### Deployment Objectives
1. **Zero downtime:** Deploy without disrupting existing operations
2. **Production-ready:** Remove all verbose logging and diagnostic code
3. **Reliable:** Windows Services with automatic restart
4. **Maintainable:** Clear logging, health checks, monitoring
5. **Recoverable:** Database backups, rollback procedures

---

## Pre-Deployment Requirements

### Server Environment Verification

#### 1. Server Access
```powershell
# Verify remote access to server
Test-NetConnection -ComputerName 10.109.10.8 -Port 3389  # RDP
Test-NetConnection -ComputerName 10.109.10.8 -Port 4222  # NATS
```

**Required:**
- Administrator access to Windows Server 2016
- RDP or physical access for installation
- Network connectivity from server to PLC (10.109.99.120)

#### 2. Prerequisites Check
```powershell
# Run on target server 10.109.10.8

# Check Windows version
Get-ComputerInfo | Select-Object WindowsProductName, WindowsVersion

# Check available ports
netstat -ano | findstr ":8082"  # Should be free
netstat -ano | findstr ":8083"  # Should be free
netstat -ano | findstr ":8084"  # Should be free

# Verify NATS is running
netstat -ano | findstr ":4222"  # Should show LISTENING

# Check disk space (need at least 10GB free)
Get-PSDrive C | Select-Object Used,Free

# Verify .NET Framework (Go apps don't need it, but good to check)
Get-ChildItem 'HKLM:\SOFTWARE\Microsoft\NET Framework Setup\NDP' -Recurse
```

**Expected Results:**
- Windows Server 2016 Standard
- Ports 8082, 8083, 8084 available (not in use)
- NATS running on port 4222
- At least 10GB free disk space on C:\
- Network connectivity to 10.109.99.120 (PLC)

#### 3. Network Verification
```powershell
# Verify PLC connectivity from server
Test-NetConnection -ComputerName 10.109.99.120 -Port 44818  # Allen-Bradley default

# Verify NATS connectivity (should already be local)
Test-NetConnection -ComputerName localhost -Port 4222
```

#### 4. Create Service Account (Optional but Recommended)
```powershell
# Create dedicated service account
$Password = ConvertTo-SecureString "YourSecurePassword123!" -AsPlainText -Force
New-LocalUser "PCH01Service" -Password $Password -FullName "PCH01 Production Service" -Description "Service account for PCH01 production monitoring"

# Grant "Log on as a service" right
# This requires Group Policy or secpol.msc configuration
# Navigate to: Local Policies -> User Rights Assignment -> Log on as a service
```

**Recommendation:** Use LocalSystem for initial deployment, migrate to dedicated service account in Phase 2.

---

## Code Preparation

### Files to Remove (Cleanup)

#### 1. Diagnostic Files (Delete Before Build)
```powershell
cd "d:\Software Projects\opc_server"

# Remove diagnostic tools
Remove-Item "production_monitor\diagnose_calendar_reading.go" -ErrorAction SilentlyContinue
Remove-Item "production_monitor\test_array_reading.go" -ErrorAction SilentlyContinue
Remove-Item "production_monitor\test_production_tags.go" -ErrorAction SilentlyContinue
Remove-Item "production_monitor\test_single_vp2_tag.go" -ErrorAction SilentlyContinue
Remove-Item "production_monitor\test_vp2_array_tags.go" -ErrorAction SilentlyContinue

# Remove test HTML files
Remove-Item "test_websocket*.html" -ErrorAction SilentlyContinue
Remove-Item "test_alarm_publisher.go" -ErrorAction SilentlyContinue
```

#### 2. Remove Verbose Logging Code

**Files requiring modification:**

**A. production_monitor/main.go**
- Remove `-verbose` flag handling
- Change default log level from DEBUG to INFO
- Remove emoji logging (incompatible with Windows Services)
- Remove color formatting (ANSI codes don't work in Windows Event Log)

**B. downtime_tracker/main.go**
- Remove debug logging statements
- Simplify startup messages
- Remove console color codes

**C. plc_monitor/main.go** (if exists)
- Remove excessive tag logging
- Keep only error and critical messages
- Remove debug print statements

**D. reporting_api/main.go**
- Remove request/response body logging
- Keep only error logging
- Remove development middleware

### Configuration Changes Required

#### 1. NATS Connection String
Change from `localhost` to server IP:

```go
// OLD (Development)
defaultNatsURL = "nats://localhost:4222"

// NEW (Production)
defaultNatsURL = "nats://10.109.10.8:4222"
```

**Files to update:**
- `production_monitor/main.go`
- `downtime_tracker/main.go`
- Any other NATS clients

#### 2. Database Paths
Use absolute Windows paths:

```go
// OLD (Development)
dbPath := "./production_v2.db"

// NEW (Production)
dbPath := "C:\\PCH01_Production\\production_monitor\\data\\production_v2.db"
```

#### 3. Logging Configuration
```go
// Production logging - write to file, not console
logFile, err := os.OpenFile(
    "C:\\PCH01_Production\\logs\\production_monitor.log",
    os.O_APPEND|os.O_CREATE|os.O_WRONLY,
    0644,
)
if err != nil {
    // Fallback to Windows Event Log
}

// Set log output
log.SetOutput(logFile)
log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
```

#### 4. Remove Emoji and Color Codes
```go
// OLD (Development with emoji)
log.Println("🚀 Shift Summary Service started")
log.Println("📊 Database initialized")

// NEW (Production - plain text)
log.Println("Shift Summary Service started")
log.Println("Database initialized successfully")
```

---

## Build Process

### Production Build Commands

#### 1. Clean Previous Builds
```powershell
cd "d:\Software Projects\opc_server"

# Remove old executables
Remove-Item "plc_monitor_new.exe" -ErrorAction SilentlyContinue
Remove-Item "production_monitor\production_monitor_*.exe" -ErrorAction SilentlyContinue
Remove-Item "production_monitor\cmd\reporting_api\reporting_api*.exe" -ErrorAction SilentlyContinue
Remove-Item "downtime_tracker\downtime_tracker*.exe" -ErrorAction SilentlyContinue
```

#### 2. Build All Services

**A. PLC Monitor**
```powershell
cd "d:\Software Projects\opc_server"

go build -buildvcs=false `
    -ldflags="-s -w" `
    -o plc_monitor_production.exe `
    main.go
```

**B. Shift Summary Service**
```powershell
cd "d:\Software Projects\opc_server\production_monitor"

go build -buildvcs=false `
    -ldflags="-s -w -X main.Version=5.3.0 -X main.BuildDate=$(Get-Date -Format 'yyyy-MM-dd')" `
    -o production_monitor_production.exe `
    main.go
```

**C. Production Reporting API**
```powershell
cd "d:\Software Projects\opc_server\production_monitor\cmd\reporting_api"

go build -buildvcs=false `
    -ldflags="-s -w" `
    -o reporting_api_production.exe `
    .
```

**D. Downtime Tracker**
```powershell
cd "d:\Software Projects\opc_server\downtime_tracker"

go build -buildvcs=false `
    -ldflags="-s -w" `
    -o downtime_tracker_production.exe `
    main.go
```

**Build Flags Explained:**
- `-buildvcs=false`: Don't embed VCS info (cleaner binaries)
- `-ldflags="-s -w"`: Strip debug info, reduce binary size (~30% smaller)
- `-X main.Version`: Embed version information

#### 3. Verify Builds
```powershell
# Check all executables exist and are recent
Get-ChildItem -Path . -Include "*_production.exe" -Recurse | 
    Select-Object Name, Length, LastWriteTime |
    Format-Table -AutoSize
```

**Expected Output:**
```
Name                                Length LastWriteTime
----                                ------ -------------
plc_monitor_production.exe          ~15MB  2026-02-04 10:30:15
production_monitor_production.exe   ~12MB  2026-02-04 10:30:22
reporting_api_production.exe        ~11MB  2026-02-04 10:30:28
downtime_tracker_production.exe      ~9MB  2026-02-04 10:30:35
```

---

## Server File Structure

### Directory Layout on Production Server

```
C:\PCH01_Production\
│
├── bin\                              # All executables
│   ├── plc_monitor_production.exe
│   ├── production_monitor_production.exe
│   ├── reporting_api_production.exe
│   └── downtime_tracker_production.exe
│
├── config\                           # Configuration files
│   ├── PCH01.csv                     # PLC tag configuration
│   ├── pch_downtime_cat_reasons.txt  # Downtime reasons
│   └── service_config.json           # Service parameters
│
├── data\                             # Databases
│   ├── production_v2.db              # Main production database
│   ├── production_calendar.db        # Calendar reconciliation
│   └── downtime_tracker.db           # Downtime events
│
├── templates\                        # Excel report templates
│   ├── daily_production_template.xlsx
│   └── weekly_production_template.xlsx
│
├── exports\                          # Generated Excel reports
│   └── [Date-based Excel files]
│
├── logs\                             # Log files
│   ├── plc_monitor.log
│   ├── production_monitor.log
│   ├── reporting_api.log
│   └── downtime_tracker.log
│
├── scripts\                          # PowerShell management scripts
│   ├── deploy.ps1
│   ├── install_services.ps1
│   ├── start_all.ps1
│   ├── stop_all.ps1
│   └── health_check.ps1
│
└── backups\                          # Database backups
    └── [Date-based backup files]
```

### File Ownership and Permissions

```powershell
# Set proper permissions on production folder
$acl = Get-Acl "C:\PCH01_Production"

# Allow SYSTEM full control (for services)
$permission = "NT AUTHORITY\SYSTEM","FullControl","ContainerInherit,ObjectInherit","None","Allow"
$accessRule = New-Object System.Security.AccessControl.FileSystemAccessRule $permission
$acl.SetAccessRule($accessRule)

# Allow Administrators full control
$permission = "BUILTIN\Administrators","FullControl","ContainerInherit,ObjectInherit","None","Allow"
$accessRule = New-Object System.Security.AccessControl.FileSystemAccessRule $permission
$acl.SetAccessRule($accessRule)

Set-Acl "C:\PCH01_Production" $acl
```

---

## Deployment Steps

### Step-by-Step Deployment Process

#### Step 1: Create Deployment Package (Development Machine)

```powershell
# Create deployment folder
$deployDate = Get-Date -Format "yyyyMMdd_HHmmss"
$deployPath = "C:\Temp\PCH01_Deploy_$deployDate"
New-Item -ItemType Directory -Path $deployPath

# Create subdirectories
@('bin', 'config', 'templates', 'scripts') | ForEach-Object {
    New-Item -ItemType Directory -Path "$deployPath\$_"
}

# Copy executables
Copy-Item "d:\Software Projects\opc_server\plc_monitor_production.exe" "$deployPath\bin\"
Copy-Item "d:\Software Projects\opc_server\production_monitor\production_monitor_production.exe" "$deployPath\bin\"
Copy-Item "d:\Software Projects\opc_server\production_monitor\cmd\reporting_api\reporting_api_production.exe" "$deployPath\bin\"
Copy-Item "d:\Software Projects\opc_server\downtime_tracker\downtime_tracker_production.exe" "$deployPath\bin\"

# Copy configuration
Copy-Item "d:\Software Projects\opc_server\plc_data\PCH01.csv" "$deployPath\config\"
Copy-Item "d:\Software Projects\opc_server\downtime_tracker\config\pch_downtime_cat_reasons.txt" "$deployPath\config\"

# Copy templates
Copy-Item "d:\Software Projects\opc_server\production_monitor\templates\*.xlsx" "$deployPath\templates\"

# Create archive
Compress-Archive -Path $deployPath -DestinationPath "C:\Temp\PCH01_Deploy_$deployDate.zip"

Write-Host "Deployment package created: C:\Temp\PCH01_Deploy_$deployDate.zip"
```

#### Step 2: Transfer to Server

```powershell
# Option A: Network copy (if mapped drive exists)
Copy-Item "C:\Temp\PCH01_Deploy_*.zip" "\\10.109.10.8\C$\Temp\"

# Option B: RDP - Copy/paste through clipboard

# Option C: USB drive (if physical access)
```

#### Step 3: Extract on Server (Run on 10.109.10.8)

```powershell
# Run as Administrator on server

# Extract deployment package
$latestDeploy = Get-ChildItem "C:\Temp\PCH01_Deploy_*.zip" | Sort-Object LastWriteTime -Descending | Select-Object -First 1
Expand-Archive -Path $latestDeploy.FullName -DestinationPath "C:\Temp\PCH01_Extract" -Force

# Create production directory structure
New-Item -ItemType Directory -Path "C:\PCH01_Production" -Force
@('bin', 'config', 'data', 'templates', 'exports', 'logs', 'scripts', 'backups') | ForEach-Object {
    New-Item -ItemType Directory -Path "C:\PCH01_Production\$_" -Force
}

# Copy files to production location
Copy-Item "C:\Temp\PCH01_Extract\bin\*" "C:\PCH01_Production\bin\" -Force
Copy-Item "C:\Temp\PCH01_Extract\config\*" "C:\PCH01_Production\config\" -Force
Copy-Item "C:\Temp\PCH01_Extract\templates\*" "C:\PCH01_Production\templates\" -Force

Write-Host "✅ Files deployed to C:\PCH01_Production"
```

#### Step 4: Configure Services

See [Windows Service Configuration](#windows-service-configuration) section below.

#### Step 5: Start Services in Order

```powershell
# Start in dependency order
Start-Service "PCH01_PLCMonitor"
Start-Sleep -Seconds 5

Start-Service "PCH01_ShiftSummary"
Start-Sleep -Seconds 3

Start-Service "PCH01_ReportingAPI"
Start-Sleep -Seconds 3

Start-Service "PCH01_DowntimeTracker"
Start-Sleep -Seconds 3

# Verify all running
Get-Service | Where-Object {$_.Name -like "PCH01_*"} | Format-Table -AutoSize
```

---

## Windows Service Configuration

### Service Installation Script

Create `C:\PCH01_Production\scripts\install_services.ps1`:

```powershell
# PCH01 Production Monitor - Service Installation Script
# Run as Administrator

param(
    [switch]$Uninstall
)

$servicePath = "C:\PCH01_Production\bin"
$logPath = "C:\PCH01_Production\logs"

function Install-PCH01Service {
    param(
        [string]$ServiceName,
        [string]$DisplayName,
        [string]$ExePath,
        [string]$Arguments = "",
        [string[]]$DependsOn = @()
    )
    
    Write-Host "Installing $DisplayName..." -ForegroundColor Cyan
    
    # Check if service exists
    $existingService = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
    if ($existingService) {
        Write-Host "  Service already exists. Removing..." -ForegroundColor Yellow
        Stop-Service -Name $ServiceName -Force -ErrorAction SilentlyContinue
        Start-Sleep -Seconds 2
        sc.exe delete $ServiceName
        Start-Sleep -Seconds 2
    }
    
    # Create service with NSSM (Non-Sucking Service Manager) or sc.exe
    # Using sc.exe for simplicity (built-in)
    
    $fullPath = Join-Path $servicePath $ExePath
    $binPath = if ($Arguments) { "`"$fullPath`" $Arguments" } else { "`"$fullPath`"" }
    
    sc.exe create $ServiceName `
        binPath= $binPath `
        start= auto `
        DisplayName= $DisplayName `
        obj= "LocalSystem"
    
    # Set description
    sc.exe description $ServiceName "PCH01 Production Monitoring System - $DisplayName"
    
    # Configure failure actions (restart on failure)
    sc.exe failure $ServiceName reset= 86400 actions= restart/60000/restart/60000/restart/60000
    
    # Set dependencies
    if ($DependsOn.Count -gt 0) {
        $depString = $DependsOn -join "/"
        sc.exe config $ServiceName depend= $depString
    }
    
    Write-Host "  ✅ $DisplayName installed successfully" -ForegroundColor Green
}

function Uninstall-PCH01Service {
    param([string]$ServiceName)
    
    $service = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
    if ($service) {
        Write-Host "Uninstalling $ServiceName..." -ForegroundColor Yellow
        Stop-Service -Name $ServiceName -Force -ErrorAction SilentlyContinue
        Start-Sleep -Seconds 2
        sc.exe delete $ServiceName
        Write-Host "  ✅ $ServiceName uninstalled" -ForegroundColor Green
    } else {
        Write-Host "  Service $ServiceName not found" -ForegroundColor Gray
    }
}

# Main execution
if ($Uninstall) {
    Write-Host "`n🗑️  Uninstalling PCH01 Services..." -ForegroundColor Red
    Uninstall-PCH01Service "PCH01_DowntimeTracker"
    Uninstall-PCH01Service "PCH01_ReportingAPI"
    Uninstall-PCH01Service "PCH01_ShiftSummary"
    Uninstall-PCH01Service "PCH01_PLCMonitor"
    Write-Host "`n✅ All services uninstalled`n" -ForegroundColor Green
    exit
}

Write-Host "`n🚀 Installing PCH01 Production Monitoring Services...`n" -ForegroundColor Cyan

# Install services in dependency order
# Note: NATS service should already be installed (dependency not set here)

# 1. PLC Monitor (no dependencies)
Install-PCH01Service `
    -ServiceName "PCH01_PLCMonitor" `
    -DisplayName "PCH01 PLC Monitor" `
    -ExePath "plc_monitor_production.exe" `
    -Arguments "-config C:\PCH01_Production\config\PCH01.csv"

# 2. Shift Summary Service (depends on PLC Monitor)
Install-PCH01Service `
    -ServiceName "PCH01_ShiftSummary" `
    -DisplayName "PCH01 Shift Summary Service" `
    -ExePath "production_monitor_production.exe" `
    -Arguments "-nats nats://10.109.10.8:4222 -port 8082 -config C:\PCH01_Production\config\PCH01.csv -db C:\PCH01_Production\data\production_v2.db -calendar-db C:\PCH01_Production\data\production_calendar.db"

# 3. Production Reporting API (depends on Shift Summary)
Install-PCH01Service `
    -ServiceName "PCH01_ReportingAPI" `
    -DisplayName "PCH01 Production Reporting API" `
    -ExePath "reporting_api_production.exe" `
    -Arguments "-port 8084 -calendar-db C:\PCH01_Production\data\production_calendar.db -downtime-db C:\PCH01_Production\data\downtime_tracker.db -template-path C:\PCH01_Production\templates -export-path C:\PCH01_Production\exports"

# 4. Downtime Tracker (depends on PLC Monitor)
Install-PCH01Service `
    -ServiceName "PCH01_DowntimeTracker" `
    -DisplayName "PCH01 Downtime Tracker" `
    -ExePath "downtime_tracker_production.exe" `
    -Arguments "-nats nats://10.109.10.8:4222 -port 8083 -db C:\PCH01_Production\data\downtime_tracker.db -config C:\PCH01_Production\config\pch_downtime_cat_reasons.txt"

Write-Host "`n✅ All services installed successfully!`n" -ForegroundColor Green
Write-Host "To start services, run:" -ForegroundColor Yellow
Write-Host "  .\start_all.ps1`n" -ForegroundColor White
```

### Service Management Scripts

**start_all.ps1:**
```powershell
# Start all PCH01 services in correct order
Write-Host "Starting PCH01 services..." -ForegroundColor Cyan

$services = @(
    "PCH01_PLCMonitor",
    "PCH01_ShiftSummary",
    "PCH01_ReportingAPI",
    "PCH01_DowntimeTracker"
)

foreach ($service in $services) {
    Write-Host "  Starting $service..." -ForegroundColor Yellow
    Start-Service $service -ErrorAction SilentlyContinue
    Start-Sleep -Seconds 3
    
    $status = (Get-Service $service).Status
    if ($status -eq "Running") {
        Write-Host "    ✅ $service running" -ForegroundColor Green
    } else {
        Write-Host "    ❌ $service failed to start (Status: $status)" -ForegroundColor Red
    }
}

Write-Host "`nService Status:" -ForegroundColor Cyan
Get-Service | Where-Object {$_.Name -like "PCH01_*"} | Format-Table Name, Status, StartType -AutoSize
```

**stop_all.ps1:**
```powershell
# Stop all PCH01 services in reverse order
Write-Host "Stopping PCH01 services..." -ForegroundColor Yellow

$services = @(
    "PCH01_DowntimeTracker",
    "PCH01_ReportingAPI",
    "PCH01_ShiftSummary",
    "PCH01_PLCMonitor"
)

foreach ($service in $services) {
    Write-Host "  Stopping $service..." -ForegroundColor Yellow
    Stop-Service $service -Force -ErrorAction SilentlyContinue
    Start-Sleep -Seconds 2
}

Write-Host "`n✅ All services stopped`n" -ForegroundColor Green
```

---

## Verification & Testing

### Post-Deployment Verification Checklist

#### 1. Service Status Check
```powershell
# Run on production server
Get-Service | Where-Object {$_.Name -like "PCH01_*"} | 
    Select-Object Name, Status, StartType |
    Format-Table -AutoSize
```

**Expected Output:**
```
Name                      Status  StartType
----                      ------  ---------
PCH01_DowntimeTracker    Running  Automatic
PCH01_PLCMonitor         Running  Automatic
PCH01_ReportingAPI       Running  Automatic
PCH01_ShiftSummary       Running  Automatic
```

#### 2. Port Listening Check
```powershell
# Verify services are listening on correct ports
netstat -ano | findstr ":8082"  # Shift Summary
netstat -ano | findstr ":8083"  # Downtime Tracker
netstat -ano | findstr ":8084"  # Reporting API
```

#### 3. API Health Checks
```powershell
# Test all API endpoints
$endpoints = @(
    "http://10.109.10.8:8082/api/health",
    "http://10.109.10.8:8083/api/downtime/health",
    "http://10.109.10.8:8084/api/health"
)

foreach ($endpoint in $endpoints) {
    Write-Host "Testing $endpoint..." -ForegroundColor Cyan
    try {
        $response = Invoke-WebRequest -Uri $endpoint -UseBasicParsing -TimeoutSec 5
        $json = $response.Content | ConvertFrom-Json
        Write-Host "  ✅ Status: $($json.status)" -ForegroundColor Green
    } catch {
        Write-Host "  ❌ Failed: $($_.Exception.Message)" -ForegroundColor Red
    }
}
```

**Expected JSON Responses:**
```json
// Shift Summary (8082)
{"status":"ok","service":"shift_summary_service","version":"5.3.0"}

// Downtime Tracker (8083)
{"status":"ok","service":"downtime_tracker","version":"1.0.0"}

// Reporting API (8084)
{"status":"ok","service":"production-reporting-api"}
```

#### 4. Database Verification
```powershell
# Check databases exist and have correct permissions
Get-ChildItem "C:\PCH01_Production\data\*.db" | 
    Select-Object Name, Length, LastWriteTime |
    Format-Table -AutoSize
```

#### 5. Log File Check
```powershell
# Verify logs are being written
Get-ChildItem "C:\PCH01_Production\logs\*.log" | 
    Select-Object Name, Length, LastWriteTime |
    Format-Table -AutoSize

# View recent log entries
Get-Content "C:\PCH01_Production\logs\production_monitor.log" -Tail 20
```

#### 6. PLC Connectivity Test
```powershell
# Verify PLC is reachable from server
Test-NetConnection -ComputerName 10.109.99.120 -Port 44818

# Check PLC Monitor logs for successful connection
Select-String -Path "C:\PCH01_Production\logs\plc_monitor.log" -Pattern "Connected to" | Select-Object -Last 5
```

#### 7. NATS Message Flow Test
```powershell
# Should see NATS messages being published
# Check PLC Monitor logs
Select-String -Path "C:\PCH01_Production\logs\plc_monitor.log" -Pattern "Published to NATS" | Select-Object -Last 10
```

#### 8. Production Data Collection Test
```powershell
# Query latest production data via API
$latest = (Invoke-WebRequest -Uri 'http://10.109.10.8:8082/api/production/latest' -UseBasicParsing).Content | ConvertFrom-Json
$latest | Format-List

# Should show most recent shift summary
```

#### 9. Network Access Test (From Another PC)
```powershell
# Run from another machine on network
Invoke-WebRequest -Uri 'http://10.109.10.8:8082/api/health' -UseBasicParsing
Invoke-WebRequest -Uri 'http://10.109.10.8:8084/api/production/latest' -UseBasicParsing
```

#### 10. Windows Event Log Check
```powershell
# Check for service-related errors
Get-EventLog -LogName Application -Source "PCH01*" -Newest 20 |
    Select-Object TimeGenerated, EntryType, Source, Message |
    Format-Table -AutoSize
```

### Load Testing (Optional)

```powershell
# Simulate multiple API requests
1..100 | ForEach-Object -Parallel {
    Invoke-WebRequest -Uri 'http://10.109.10.8:8082/api/health' -UseBasicParsing
} -ThrottleLimit 10

# Monitor service memory usage
Get-Process | Where-Object {$_.ProcessName -match "production_monitor|reporting_api|downtime_tracker|plc_monitor"} |
    Select-Object ProcessName, @{Name='Memory(MB)';Expression={[math]::Round($_.WorkingSet64/1MB,2)}} |
    Format-Table -AutoSize
```

---

## Monitoring & Maintenance

### Daily Health Check Script

Create `C:\PCH01_Production\scripts\health_check.ps1`:

```powershell
# PCH01 Daily Health Check
# Schedule this to run every 6 hours via Task Scheduler

$logFile = "C:\PCH01_Production\logs\health_check_$(Get-Date -Format 'yyyyMMdd').log"
$alertThreshold = 500  # MB memory threshold

function Write-Log {
    param([string]$Message, [string]$Level = "INFO")
    $timestamp = Get-Date -Format "yyyy-MM-dd HH:mm:ss"
    $logMessage = "[$timestamp] [$Level] $Message"
    Add-Content -Path $logFile -Value $logMessage
    Write-Host $logMessage
}

Write-Log "=== PCH01 Health Check Started ===" "INFO"

# 1. Check all services are running
$services = @("PCH01_PLCMonitor", "PCH01_ShiftSummary", "PCH01_ReportingAPI", "PCH01_DowntimeTracker")
foreach ($serviceName in $services) {
    $service = Get-Service -Name $serviceName -ErrorAction SilentlyContinue
    if ($service.Status -ne "Running") {
        Write-Log "Service $serviceName is $($service.Status) - attempting restart" "ERROR"
        Restart-Service $serviceName -ErrorAction SilentlyContinue
    } else {
        Write-Log "Service $serviceName: Running" "INFO"
    }
}

# 2. Check API endpoints
$endpoints = @{
    "Shift Summary" = "http://localhost:8082/api/health"
    "Downtime Tracker" = "http://localhost:8083/api/downtime/health"
    "Reporting API" = "http://localhost:8084/api/health"
}

foreach ($name in $endpoints.Keys) {
    try {
        $response = Invoke-WebRequest -Uri $endpoints[$name] -UseBasicParsing -TimeoutSec 5
        Write-Log "$name API: Healthy (HTTP $($response.StatusCode))" "INFO"
    } catch {
        Write-Log "$name API: Failed - $($_.Exception.Message)" "ERROR"
    }
}

# 3. Check disk space
$drive = Get-PSDrive C
$freeSpaceGB = [math]::Round($drive.Free / 1GB, 2)
if ($freeSpaceGB -lt 5) {
    Write-Log "Low disk space: $freeSpaceGB GB remaining" "WARN"
} else {
    Write-Log "Disk space: $freeSpaceGB GB free" "INFO"
}

# 4. Check memory usage
$processes = Get-Process | Where-Object {$_.ProcessName -match "production_monitor|reporting_api|downtime_tracker|plc_monitor"}
foreach ($proc in $processes) {
    $memMB = [math]::Round($proc.WorkingSet64 / 1MB, 2)
    if ($memMB -gt $alertThreshold) {
        Write-Log "High memory usage: $($proc.ProcessName) using $memMB MB" "WARN"
    } else {
        Write-Log "Memory usage: $($proc.ProcessName) = $memMB MB" "INFO"
    }
}

# 5. Check database sizes
$databases = Get-ChildItem "C:\PCH01_Production\data\*.db"
foreach ($db in $databases) {
    $sizeMB = [math]::Round($db.Length / 1MB, 2)
    Write-Log "Database $($db.Name): $sizeMB MB" "INFO"
}

# 6. Check log file sizes (rotate if > 50MB)
$logs = Get-ChildItem "C:\PCH01_Production\logs\*.log"
foreach ($log in $logs) {
    $sizeMB = [math]::Round($log.Length / 1MB, 2)
    if ($sizeMB -gt 50) {
        Write-Log "Log file $($log.Name) is large ($sizeMB MB) - consider rotation" "WARN"
    }
}

# 7. Check PLC connectivity
$plcReachable = Test-NetConnection -ComputerName 10.109.99.120 -Port 44818 -WarningAction SilentlyContinue
if ($plcReachable.TcpTestSucceeded) {
    Write-Log "PLC connectivity: OK" "INFO"
} else {
    Write-Log "PLC connectivity: FAILED" "ERROR"
}

Write-Log "=== PCH01 Health Check Completed ===`n" "INFO"
```

### Automated Database Backup Script

Create `C:\PCH01_Production\scripts\backup_databases.ps1`:

```powershell
# PCH01 Database Backup Script
# Schedule via Task Scheduler: Daily at 00:30

$backupPath = "C:\PCH01_Production\backups"
$timestamp = Get-Date -Format "yyyyMMdd_HHmmss"
$retention = 30  # Keep backups for 30 days

# Create backup directory if not exists
if (-not (Test-Path $backupPath)) {
    New-Item -ItemType Directory -Path $backupPath
}

# Stop services temporarily (optional - SQLite can backup while running)
# Uncomment if you want to ensure no writes during backup
# Get-Service | Where-Object {$_.Name -like "PCH01_*"} | Stop-Service -Force

# Backup all databases
$databases = Get-ChildItem "C:\PCH01_Production\data\*.db"
foreach ($db in $databases) {
    $backupName = "$($db.BaseName)_$timestamp.db"
    $backupFile = Join-Path $backupPath $backupName
    Copy-Item $db.FullName $backupFile
    Write-Host "✅ Backed up: $backupName"
}

# Restart services (if stopped above)
# Get-Service | Where-Object {$_.Name -like "PCH01_*"} | Start-Service

# Cleanup old backups (keep last 30 days)
$oldBackups = Get-ChildItem $backupPath -Filter "*.db" |
    Where-Object { $_.LastWriteTime -lt (Get-Date).AddDays(-$retention) }

foreach ($old in $oldBackups) {
    Remove-Item $old.FullName -Force
    Write-Host "🗑️  Removed old backup: $($old.Name)"
}

Write-Host "`n✅ Database backup completed: $timestamp"
```

### Schedule Tasks via Task Scheduler

```powershell
# Register health check task (every 6 hours)
$action = New-ScheduledTaskAction -Execute "PowerShell.exe" `
    -Argument "-ExecutionPolicy Bypass -File C:\PCH01_Production\scripts\health_check.ps1"
$trigger = New-ScheduledTaskTrigger -Daily -At "00:00" -RepetitionInterval (New-TimeSpan -Hours 6)
$principal = New-ScheduledTaskPrincipal -UserId "SYSTEM" -RunLevel Highest
Register-ScheduledTask -TaskName "PCH01_HealthCheck" -Action $action -Trigger $trigger -Principal $principal

# Register backup task (daily at 00:30)
$action = New-ScheduledTaskAction -Execute "PowerShell.exe" `
    -Argument "-ExecutionPolicy Bypass -File C:\PCH01_Production\scripts\backup_databases.ps1"
$trigger = New-ScheduledTaskTrigger -Daily -At "00:30"
$principal = New-ScheduledTaskPrincipal -UserId "SYSTEM" -RunLevel Highest
Register-ScheduledTask -TaskName "PCH01_DatabaseBackup" -Action $action -Trigger $trigger -Principal $principal

Write-Host "✅ Scheduled tasks created"
```

---

## Rollback Procedures

### Emergency Rollback Plan

#### Scenario 1: Service Failure After Deployment

```powershell
# Stop all PCH01 services
Get-Service | Where-Object {$_.Name -like "PCH01_*"} | Stop-Service -Force

# Uninstall services
cd C:\PCH01_Production\scripts
.\install_services.ps1 -Uninstall

# Restore from backup (if databases corrupted)
$latestBackup = Get-ChildItem "C:\PCH01_Production\backups\production_v2_*.db" |
    Sort-Object LastWriteTime -Descending | Select-Object -First 1
Copy-Item $latestBackup.FullName "C:\PCH01_Production\data\production_v2.db" -Force

# Restore previous executables (if saved)
# Copy from C:\PCH01_Production\backups\executables_old\
```

#### Scenario 2: Database Corruption

```powershell
# Stop services
.\stop_all.ps1

# Restore database from most recent backup
$dbBackups = @{
    "production_v2.db" = "production_v2_*"
    "production_calendar.db" = "production_calendar_*"
    "downtime_tracker.db" = "downtime_tracker_*"
}

foreach ($db in $dbBackups.Keys) {
    $pattern = $dbBackups[$db]
    $latest = Get-ChildItem "C:\PCH01_Production\backups\$pattern.db" |
        Sort-Object LastWriteTime -Descending | Select-Object -First 1
    
    if ($latest) {
        Copy-Item $latest.FullName "C:\PCH01_Production\data\$db" -Force
        Write-Host "✅ Restored $db from $($latest.Name)"
    }
}

# Restart services
.\start_all.ps1
```

#### Scenario 3: Complete System Rollback

```powershell
# 1. Stop all services
.\stop_all.ps1

# 2. Uninstall services
.\install_services.ps1 -Uninstall

# 3. Archive current deployment
$archiveName = "PCH01_Failed_$(Get-Date -Format 'yyyyMMdd_HHmmss')"
Rename-Item "C:\PCH01_Production" "C:\PCH01_Production_$archiveName"

# 4. Restore from previous deployment archive
# (Requires previous deployment package saved)
Expand-Archive -Path "C:\Backups\PCH01_Deploy_Previous.zip" -DestinationPath "C:\PCH01_Production"

# 5. Reinstall services
cd C:\PCH01_Production\scripts
.\install_services.ps1

# 6. Start services
.\start_all.ps1
```

### Pre-Rollback Checklist

Before initiating rollback:
1. ☐ Document the failure symptoms
2. ☐ Capture log files from all services
3. ☐ Check Windows Event Log for errors
4. ☐ Verify backups are available and recent
5. ☐ Notify relevant stakeholders
6. ☐ Take screenshots of error messages
7. ☐ Export current database state (if accessible)

---

## Appendix

### A. Firewall Configuration

```powershell
# Add firewall rules for PCH01 services
netsh advfirewall firewall add rule name="PCH01 Shift Summary API" dir=in action=allow protocol=TCP localport=8082
netsh advfirewall firewall add rule name="PCH01 Downtime Tracker API" dir=in action=allow protocol=TCP localport=8083
netsh advfirewall firewall add rule name="PCH01 Reporting API" dir=in action=allow protocol=TCP localport=8084

# Verify rules
netsh advfirewall firewall show rule name=all | findstr "PCH01"
```

### B. Performance Tuning

```powershell
# Increase file handle limits (if needed)
Set-ItemProperty -Path "HKLM:\SYSTEM\CurrentControlSet\Services\Tcpip\Parameters" -Name "TcpTimedWaitDelay" -Value 30

# Enable high-performance power plan
powercfg /setactive 8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c
```

### C. Troubleshooting Commands

```powershell
# View service logs in real-time
Get-Content "C:\PCH01_Production\logs\production_monitor.log" -Wait

# Check service dependencies
sc.exe qc PCH01_ShiftSummary

# Test API with detailed error
Invoke-WebRequest -Uri 'http://localhost:8082/api/health' -Verbose

# Monitor process CPU usage
Get-Process | Where-Object {$_.ProcessName -match "production|downtime|plc_monitor"} |
    Select-Object ProcessName, CPU, @{Name='Memory(MB)';Expression={[math]::Round($_.WorkingSet64/1MB,2)}} |
    Format-Table -AutoSize

# Check network connections
netstat -ano | findstr "10.109.99.120"  # PLC connection
netstat -ano | findstr "4222"           # NATS connection
```

---

## Document Revision History

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 1.0 | 2026-02-04 | System | Initial deployment strategy document |

---

**END OF DOCUMENT**
