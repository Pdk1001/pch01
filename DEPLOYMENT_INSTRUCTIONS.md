# PCH01 Production Monitoring - Deployment Instructions

**Target Server:** Windows Server 2016 at 10.109.10.8  
**Package:** PCH01_Production_Deployment_2026-02-04.zip (16.66 MB)  
**Installation Time:** 15-30 minutes  
**Required:** Administrator privileges

---

## 📋 Pre-Deployment Checklist

Before starting, verify:

- [ ] NATS Server is running at 10.109.10.8:4222
- [ ] PCH01 PLC is accessible at 10.109.99.120
- [ ] You have Administrator credentials for Windows Server 2016
- [ ] Ports 8082, 8083, 8084 are not in use
- [ ] Remote Desktop access to 10.109.10.8 is available

---

## Step 1: Transfer Package to Server

### Option A: Network Share (Recommended)
```powershell
# From your development machine (10.109.10.197)
# Copy to server's C:\Temp directory
Copy-Item "D:\Software Projects\opc_server\PCH01_Production_Deployment_2026-02-04.zip" `
    -Destination "\\10.109.10.8\C$\Temp\" -Force
```

**If access denied:**
- Ensure you have network share permissions
- Use Administrator credentials when prompted
- Alternative: Map network drive first

### Option B: Remote Desktop Transfer
1. Connect to server via Remote Desktop (mstsc.exe)
2. Copy ZIP file to clipboard on your local machine
3. Paste into server's C:\Temp\ directory
4. Or use Remote Desktop's local drive mapping

### Option C: USB Drive
1. Copy ZIP to USB drive
2. Physically connect to server
3. Copy from USB to C:\Temp\

**Verify Transfer:**
```powershell
# On Windows Server 2016, check file exists:
Test-Path C:\Temp\PCH01_Production_Deployment_2026-02-04.zip
# Should return: True

# Check file size (should be ~17 MB):
(Get-Item C:\Temp\PCH01_Production_Deployment_2026-02-04.zip).Length / 1MB
```

---

## Step 2: Extract Package on Server

### Connect to Server
```powershell
# Option 1: Remote Desktop
mstsc /v:10.109.10.8

# Option 2: PowerShell Remoting (if enabled)
Enter-PSSession -ComputerName 10.109.10.8 -Credential Administrator
```

### Extract to Installation Directory
```powershell
# Create installation directory
New-Item -ItemType Directory -Path "C:\PCH01_Production" -Force

# Extract package
Expand-Archive -Path "C:\Temp\PCH01_Production_Deployment_2026-02-04.zip" `
    -DestinationPath "C:\PCH01_Production" -Force

# Verify extraction
Get-ChildItem C:\PCH01_Production
```

**Expected Output:**
```
Directory: C:\PCH01_Production

Mode                LastWriteTime         Length Name
----                -------------         ------ ----
d-----        2/4/2026   9:00 AM                plc_monitor
d-----        2/4/2026   9:00 AM                production_monitor
d-----        2/4/2026   9:00 AM                reporting_api
d-----        2/4/2026   9:00 AM                downtime_tracker
d-----        2/4/2026   9:00 AM                scripts
d-----        2/4/2026   9:00 AM                docs
-a----        2/4/2026   9:00 AM          12345 README.md
```

---

## Step 3: Configure Firewall Rules

### Open PowerShell as Administrator
1. Press `Win + X`
2. Select "Windows PowerShell (Admin)"

### Add Firewall Rules
```powershell
# Add inbound rules for all API ports
netsh advfirewall firewall add rule name="PCH01 Production Monitor" `
    dir=in action=allow protocol=TCP localport=8082

netsh advfirewall firewall add rule name="PCH01 Reporting API" `
    dir=in action=allow protocol=TCP localport=8084

netsh advfirewall firewall add rule name="PCH01 Downtime Tracker" `
    dir=in action=allow protocol=TCP localport=8083
```

### Verify Firewall Rules
```powershell
netsh advfirewall firewall show rule name=all | findstr "PCH01"
```

**Expected Output:**
```
Rule Name:                            PCH01 Production Monitor
Rule Name:                            PCH01 Reporting API
Rule Name:                            PCH01 Downtime Tracker
```

---

## Step 4: Test Services (Console Mode First)

Before installing as Windows Services, test that services start correctly.

### Navigate to Scripts Directory
```cmd
cd C:\PCH01_Production\scripts
```

### Start All Services
```cmd
start_all_services.bat
```

**This will open 4 console windows:**
1. PLC Monitor
2. Production Monitor
3. Reporting API
4. Downtime Tracker

**Wait 30 seconds**, then verify each service:

### Verify PLC Monitor
Check the PLC Monitor console window for:
```
Connected to PCH01 PLC (10.109.99.120)
Publishing 68 tags to NATS
```

**If you see connection errors:**
- Verify PLC IP: `ping 10.109.99.120`
- Check PLC is online
- Verify PCH01.csv has correct IP

### Verify Production Monitor
Check the Production Monitor console for:
```
Loaded configuration with 59 production tags
Database initialized at production_v2.db
Connected to NATS at nats://10.109.10.8:4222
Subscribed to plc.PCH01
API server starting on port 8082
```

### Verify Reporting API
Check the Reporting API console for:
```
Production Reporting API Server
Port: 8084
API Server running on http://localhost:8084
```

### Verify Downtime Tracker
Check the Downtime Tracker console for:
```
Starting Downtime Tracker Service
Connected to NATS server at nats://10.109.10.8:4222
API server starting on port 8083
```

### Test API Endpoints
Open PowerShell and run:
```powershell
# Test Production Monitor API
Invoke-WebRequest http://localhost:8082/api/health

# Test Reporting API
Invoke-WebRequest http://localhost:8084/api/health

# Test Downtime Tracker API
Invoke-WebRequest http://localhost:8083/api/health
```

**All should return HTTP 200 OK**

### Stop Test Services
```cmd
cd C:\PCH01_Production\scripts
stop_all_services.bat
```

**If any service failed to start, see Troubleshooting section below.**

---

## Step 5: Install as Windows Services

### Open PowerShell as Administrator
```powershell
cd C:\PCH01_Production\scripts
```

### Run Installation Script
```powershell
.\install_services.ps1
```

**Expected Output:**
```
========================================
PCH01 Windows Services Installation
========================================

Installing Windows Services...

Installing: PCH01 PLC Monitor
  ✓ Service created
  ✓ Auto-restart configured

Installing: PCH01 Production Monitor
  ✓ Service created
  ✓ Auto-restart configured

Installing: PCH01 Reporting API
  ✓ Service created
  ✓ Auto-restart configured

Installing: PCH01 Downtime Tracker
  ✓ Service created
  ✓ Auto-restart configured

========================================
Installation Complete!
========================================
```

### Verify Services are Installed
```powershell
Get-Service -Name "PCH01_*"
```

**Expected Output:**
```
Status   Name                    DisplayName
------   ----                    -----------
Stopped  PCH01_DowntimeTracker   PCH01 Downtime Tracker
Stopped  PCH01_PLCMonitor        PCH01 PLC Monitor
Stopped  PCH01_ProductionMonitor PCH01 Production Monitor
Stopped  PCH01_ReportingAPI      PCH01 Reporting API
```

---

## Step 6: Configure Service Dependencies (Optional but Recommended)

```powershell
# Production Monitor depends on PLC Monitor
sc.exe config PCH01_ProductionMonitor depend= PCH01_PLCMonitor

# Downtime Tracker depends on PLC Monitor
sc.exe config PCH01_DowntimeTracker depend= PCH01_PLCMonitor
```

This ensures PLC Monitor starts first, then the other services.

---

## Step 7: Start Services

### Start All Services
```powershell
.\start_services.ps1
```

**Expected Output:**
```
========================================
Starting PCH01 Windows Services
========================================

Starting: PCH01_PLCMonitor
  ✓ Started

Starting: PCH01_ProductionMonitor
  ✓ Started

Starting: PCH01_ReportingAPI
  ✓ Started

Starting: PCH01_DowntimeTracker
  ✓ Started

========================================
Service Status:
========================================

Name                     Status  StartType
----                     ------  ---------
PCH01_PLCMonitor         Running Automatic
PCH01_ProductionMonitor  Running Automatic
PCH01_ReportingAPI       Running Automatic
PCH01_DowntimeTracker    Running Automatic
```

---

## Step 8: Verify Deployment

### Check Service Status
```powershell
Get-Service -Name "PCH01_*" | Select-Object Name, Status, StartType
```

All services should show:
- **Status:** Running
- **StartType:** Automatic

### Test API Endpoints from Server
```powershell
# Production Monitor Health Check
(Invoke-WebRequest http://localhost:8082/api/health).Content | ConvertFrom-Json

# Expected: {"status":"ok","service":"shift_summary_service",...}

# Reporting API Health Check
(Invoke-WebRequest http://localhost:8084/api/health).Content | ConvertFrom-Json

# Expected: {"status":"ok","version":"1.0.0",...}

# Downtime Tracker Health Check
(Invoke-WebRequest http://localhost:8083/api/health).Content | ConvertFrom-Json

# Expected: {"status":"ok","service":"downtime_tracker",...}
```

### Test API Endpoints from Network
From your development machine (10.109.10.197):
```powershell
# Test Production Monitor API (network access)
Invoke-WebRequest http://10.109.10.8:8082/api/health

# Test Reporting API
Invoke-WebRequest http://10.109.10.8:8084/api/health

# Test Downtime Tracker
Invoke-WebRequest http://10.109.10.8:8083/api/health
```

**All should return HTTP 200 OK**

### Check Logs
Services create logs in their respective directories:
```powershell
# PLC Monitor logs
Get-ChildItem C:\PCH01_Production\plc_monitor\logs

# Production Monitor logs
Get-ChildItem C:\PCH01_Production\production_monitor\logs

# Reporting API logs
Get-ChildItem C:\PCH01_Production\reporting_api\logs

# Downtime Tracker logs
Get-ChildItem C:\PCH01_Production\downtime_tracker\logs
```

### Verify PLC Data Flow
```powershell
# Check latest production report (after services run for 5 minutes)
(Invoke-WebRequest http://localhost:8082/api/production/latest).Content | ConvertFrom-Json

# If no report exists yet, wait until 07:00 next day for first shift report
```

---

## Step 9: Configure Automatic Startup

Services are already configured to start automatically on boot (StartType: Automatic).

### Test Automatic Startup (Optional)
```powershell
# Restart server to verify services auto-start
Restart-Computer -Force
```

After reboot:
```powershell
Get-Service -Name "PCH01_*"
# All should show Status: Running
```

---

## 🎉 Deployment Complete!

Your PCH01 Production Monitoring System is now deployed and running.

### Access Points

**From Server (localhost):**
- Production Monitor API: http://localhost:8082/api/health
- Reporting API: http://localhost:8084/api/health
- Downtime Tracker: http://localhost:8083/api/health

**From Network:**
- Production Monitor API: http://10.109.10.8:8082/api/health
- Reporting API: http://10.109.10.8:8084/api/health
- Downtime Tracker: http://10.109.10.8:8083/api/health

### Next Steps

1. **Wait for 07:00** - First shift report will be generated automatically
2. **Monitor logs** - Check service logs for any errors
3. **Test backfill** - If reports have zero runtime, they will auto-backfill when PLC reconnects
4. **Access APIs** - Use Reporting API endpoints for production analytics

---

## 🚨 Troubleshooting

### Service won't start

**Check service status:**
```powershell
Get-Service -Name PCH01_PLCMonitor
sc.exe query PCH01_PLCMonitor
```

**Check Windows Event Log:**
```powershell
Get-EventLog -LogName Application -Source "PCH01*" -Newest 20
```

**Common issues:**
- **NATS connection refused** - Verify NATS server: `Test-NetConnection 10.109.10.8 -Port 4222`
- **PLC connection timeout** - Verify PLC: `Test-NetConnection 10.109.99.120`
- **Port already in use** - Check: `netstat -ano | findstr "8082"`

### NATS Connection Failed

```powershell
# Verify NATS server is running
Test-NetConnection -ComputerName 10.109.10.8 -Port 4222

# If connection fails:
# 1. Check NATS server is running on 10.109.10.8
# 2. Check firewall allows port 4222
# 3. Verify network connectivity
```

### PLC Connection Failed

```powershell
# Verify PLC is accessible
Test-NetConnection -ComputerName 10.109.99.120

# If connection fails:
# 1. Check PLC is powered on
# 2. Check network connectivity
# 3. Verify PLC IP hasn't changed
```

### Service crashes on startup

1. **Check executable permissions:**
   ```powershell
   icacls C:\PCH01_Production\plc_monitor\plc_monitor_production.exe
   ```

2. **Run service manually to see error:**
   ```cmd
   cd C:\PCH01_Production\plc_monitor
   plc_monitor_production.exe
   ```

3. **Check dependencies:**
   ```powershell
   sc.exe qc PCH01_PLCMonitor
   ```

### Database locked error

```powershell
# Stop all services
.\stop_services.ps1

# Delete databases (will be recreated)
Remove-Item C:\PCH01_Production\production_monitor\production_v2.db
Remove-Item C:\PCH01_Production\downtime_tracker\data\downtime_tracker.db

# Restart services
.\start_services.ps1
```

### Reset Everything

```powershell
# Stop and remove all services
.\stop_services.ps1

Get-Service -Name "PCH01_*" | ForEach-Object {
    sc.exe delete $_.Name
}

# Delete installation directory
Remove-Item C:\PCH01_Production -Recurse -Force

# Start from Step 2 (Extract Package)
```

---

## 📚 Documentation Reference

All documentation is in `C:\PCH01_Production\docs\`:

- **README.md** - Quick start guide
- **DEPLOYMENT_STRATEGY.md** - Comprehensive deployment guide
- **PRE_DEPLOYMENT_CHECKLIST.md** - Verification steps
- **OPERATIONS_GUIDE.md** - Daily operations and API reference
- **PRODUCTION_BUILD_SUMMARY.md** - Build details

---

## 📞 Support

For issues or questions:
1. Check logs in service directories
2. Review troubleshooting section above
3. Consult OPERATIONS_GUIDE.md
4. Check Windows Event Viewer (Application log)

---

**Deployment Date:** February 4, 2026  
**Package Version:** 1.0  
**Target Server:** Windows Server 2016 (10.109.10.8)  
**Status:** Production-Ready ✅
