# PCH01 Production Monitor - Pre-Deployment Checklist
## Phase 1: Core Services Deployment

**Document Version:** 1.0  
**Deployment Date:** ________________  
**Technician:** ________________  
**Server:** 10.109.10.8 (Windows Server 2016 Standard)

---

## 📋 Checklist Instructions

- Print this document before starting deployment
- Check each box ☐ as you complete tasks
- Record any issues in the Notes section
- Keep this document for audit trail

---

## Section 1: Pre-Deployment Preparation (Development Machine)

### 1.1 Code Cleanup
☐ Remove diagnostic files from project:
  - `production_monitor/diagnose_calendar_reading.go`
  - `production_monitor/test_array_reading.go`
  - `production_monitor/test_production_tags.go`
  - `production_monitor/test_single_vp2_tag.go`
  - `production_monitor/test_vp2_array_tags.go`
  - `test_websocket*.html`
  - `test_alarm_publisher.go`

☐ Remove verbose logging from production_monitor/main.go:
  - Remove `-verbose` flag handler
  - Change log level to INFO (not DEBUG)
  - Remove emoji characters (🚀, 📊, etc.)
  - Remove ANSI color codes

☐ Remove verbose logging from downtime_tracker/main.go:
  - Remove debug statements
  - Simplify startup messages
  - Remove console colors

☐ Update NATS connection strings:
  - Change `localhost` to `10.109.10.8` in all services
  - Verify in: production_monitor/main.go, downtime_tracker/main.go

☐ Update default database paths to production paths:
  - Use `C:\PCH01_Production\data\` prefix
  - Configure via command-line flags

**Notes:** _________________________________________________________________
_________________________________________________________________

### 1.2 Build Executables

☐ Clean old builds:
```powershell
cd "d:\Software Projects\opc_server"
Remove-Item "*_production.exe" -Recurse -Force
```

☐ Build PLC Monitor:
```powershell
cd "d:\Software Projects\opc_server"
go build -buildvcs=false -ldflags="-s -w" -o plc_monitor_production.exe main.go
```
  - File size: _______ MB
  - Build time: _____________

☐ Build Shift Summary Service:
```powershell
cd "d:\Software Projects\opc_server\production_monitor"
go build -buildvcs=false -ldflags="-s -w" -o production_monitor_production.exe main.go
```
  - File size: _______ MB
  - Build time: _____________

☐ Build Production Reporting API:
```powershell
cd "d:\Software Projects\opc_server\production_monitor\cmd\reporting_api"
go build -buildvcs=false -ldflags="-s -w" -o reporting_api_production.exe .
```
  - File size: _______ MB
  - Build time: _____________

☐ Build Downtime Tracker:
```powershell
cd "d:\Software Projects\opc_server\downtime_tracker"
go build -buildvcs=false -ldflags="-s -w" -o downtime_tracker_production.exe main.go
```
  - File size: _______ MB
  - Build time: _____________

☐ Verify all executables exist:
```powershell
Get-ChildItem -Path . -Include "*_production.exe" -Recurse | Format-Table Name, Length
```

**Build Notes:** _________________________________________________________________
_________________________________________________________________

### 1.3 Create Deployment Package

☐ Create deployment folder:
  - Path: `C:\Temp\PCH01_Deploy_<timestamp>`

☐ Copy executables to `bin\` folder

☐ Copy configuration files to `config\` folder:
  - `PCH01.csv`
  - `pch_downtime_cat_reasons.txt`

☐ Copy Excel templates to `templates\` folder:
  - `daily_production_template.xlsx`
  - `weekly_production_template.xlsx`

☐ Copy PowerShell scripts to `scripts\` folder:
  - `install_services.ps1`
  - `start_all.ps1`
  - `stop_all.ps1`
  - `health_check.ps1`
  - `backup_databases.ps1`

☐ Create deployment archive:
  - Archive name: PCH01_Deploy_<timestamp>.zip
  - Archive size: _______ MB

**Package Notes:** _________________________________________________________________
_________________________________________________________________

---

## Section 2: Server Environment Verification

### 2.1 Server Access

☐ Connect to server 10.109.10.8 via RDP
  - Username: ___________________________
  - Connection successful: YES / NO

☐ Verify administrator privileges:
```powershell
whoami /groups | findstr "S-1-5-32-544"
```
  - Admin access confirmed: YES / NO

**Access Notes:** _________________________________________________________________

### 2.2 Prerequisites Check

☐ Check Windows version:
```powershell
Get-ComputerInfo | Select-Object WindowsProductName, WindowsVersion
```
  - OS: ___________________________
  - Version: ___________________________

☐ Check available disk space:
```powershell
Get-PSDrive C | Select-Object Used,Free
```
  - Free space: _______ GB (Minimum required: 10 GB)
  - Sufficient space: YES / NO

☐ Verify NATS is running:
```powershell
netstat -ano | findstr ":4222"
```
  - NATS port 4222 LISTENING: YES / NO

☐ Verify required ports are available:
```powershell
netstat -ano | findstr ":8082"  # Should return nothing
netstat -ano | findstr ":8083"  # Should return nothing
netstat -ano | findstr ":8084"  # Should return nothing
```
  - Port 8082 available: YES / NO
  - Port 8083 available: YES / NO
  - Port 8084 available: YES / NO

**Prerequisites Notes:** _________________________________________________________________
_________________________________________________________________

### 2.3 Network Connectivity

☐ Test PLC connectivity:
```powershell
Test-NetConnection -ComputerName 10.109.99.120 -Port 44818
```
  - PLC reachable: YES / NO
  - Ping time: _______ ms

☐ Test NATS connectivity (local):
```powershell
Test-NetConnection -ComputerName localhost -Port 4222
```
  - NATS accessible: YES / NO

☐ Verify network adapter configuration:
  - IP Address: ___________________________
  - Subnet: ___________________________
  - Gateway: ___________________________

**Network Notes:** _________________________________________________________________
_________________________________________________________________

---

## Section 3: Deployment Execution

### 3.1 File Transfer

☐ Copy deployment archive to server:
  - Source: `C:\Temp\PCH01_Deploy_<timestamp>.zip`
  - Destination: `\\10.109.10.8\C$\Temp\`
  - Transfer method: Network Copy / RDP / USB
  - Transfer complete: YES / NO

☐ Verify file integrity on server:
  - Archive size matches: YES / NO

**Transfer Notes:** _________________________________________________________________

### 3.2 Extract and Deploy Files

☐ Extract deployment package on server:
```powershell
$latest = Get-ChildItem "C:\Temp\PCH01_Deploy_*.zip" | Sort-Object LastWriteTime -Descending | Select-Object -First 1
Expand-Archive -Path $latest.FullName -DestinationPath "C:\Temp\PCH01_Extract" -Force
```
  - Extraction successful: YES / NO

☐ Create production directory structure:
```powershell
New-Item -ItemType Directory -Path "C:\PCH01_Production" -Force
@('bin', 'config', 'data', 'templates', 'exports', 'logs', 'scripts', 'backups') | ForEach-Object {
    New-Item -ItemType Directory -Path "C:\PCH01_Production\$_" -Force
}
```
  - Directories created: YES / NO

☐ Copy files to production location:
```powershell
Copy-Item "C:\Temp\PCH01_Extract\bin\*" "C:\PCH01_Production\bin\" -Force
Copy-Item "C:\Temp\PCH01_Extract\config\*" "C:\PCH01_Production\config\" -Force
Copy-Item "C:\Temp\PCH01_Extract\templates\*" "C:\PCH01_Production\templates\" -Force
Copy-Item "C:\Temp\PCH01_Extract\scripts\*" "C:\PCH01_Production\scripts\" -Force
```
  - Files copied: YES / NO

☐ Verify all files present:
```powershell
Get-ChildItem "C:\PCH01_Production" -Recurse | Measure-Object
```
  - File count: _______

**Deployment Notes:** _________________________________________________________________
_________________________________________________________________

---

## Section 4: Service Installation

### 4.1 Windows Service Creation

☐ Navigate to scripts directory:
```powershell
cd "C:\PCH01_Production\scripts"
```

☐ Run service installation script:
```powershell
.\install_services.ps1
```
  - Script execution successful: YES / NO
  - PCH01_PLCMonitor installed: YES / NO
  - PCH01_ShiftSummary installed: YES / NO
  - PCH01_ReportingAPI installed: YES / NO
  - PCH01_DowntimeTracker installed: YES / NO

☐ Verify services created:
```powershell
Get-Service | Where-Object {$_.Name -like "PCH01_*"} | Format-Table Name, Status, StartType
```
  - All services listed: YES / NO
  - StartType = Automatic: YES / NO

☐ Check service recovery settings:
```powershell
sc.exe qfailure PCH01_ShiftSummary
```
  - Restart on failure configured: YES / NO

**Service Installation Notes:** _________________________________________________________________
_________________________________________________________________

### 4.2 Firewall Configuration

☐ Add firewall rules:
```powershell
netsh advfirewall firewall add rule name="PCH01 Shift Summary" dir=in action=allow protocol=TCP localport=8082
netsh advfirewall firewall add rule name="PCH01 Downtime Tracker" dir=in action=allow protocol=TCP localport=8083
netsh advfirewall firewall add rule name="PCH01 Reporting API" dir=in action=allow protocol=TCP localport=8084
```
  - Rules added successfully: YES / NO

☐ Verify firewall rules:
```powershell
netsh advfirewall firewall show rule name=all | findstr "PCH01"
```
  - 3 rules found: YES / NO

**Firewall Notes:** _________________________________________________________________

---

## Section 5: Service Startup and Verification

### 5.1 Start Services

☐ Start services in correct order:
```powershell
cd "C:\PCH01_Production\scripts"
.\start_all.ps1
```
  - Start script executed: YES / NO

☐ Wait 30 seconds for services to initialize
  - Wait completed: YES / NO

☐ Check service status:
```powershell
Get-Service | Where-Object {$_.Name -like "PCH01_*"} | Format-Table Name, Status
```
  - PCH01_PLCMonitor: Running / Stopped / Error
  - PCH01_ShiftSummary: Running / Stopped / Error
  - PCH01_ReportingAPI: Running / Stopped / Error
  - PCH01_DowntimeTracker: Running / Stopped / Error

**If any service failed to start, check Event Viewer:**
```powershell
Get-EventLog -LogName Application -Source "PCH01*" -Newest 20
```

**Startup Notes:** _________________________________________________________________
_________________________________________________________________

### 5.2 Port Verification

☐ Verify services are listening on correct ports:
```powershell
netstat -ano | findstr ":8082"  # Should show LISTENING
netstat -ano | findstr ":8083"  # Should show LISTENING
netstat -ano | findstr ":8084"  # Should show LISTENING
```
  - Port 8082 listening: YES / NO (PID: _______)
  - Port 8083 listening: YES / NO (PID: _______)
  - Port 8084 listening: YES / NO (PID: _______)

**Port Notes:** _________________________________________________________________

### 5.3 API Health Checks

☐ Test Shift Summary API:
```powershell
(Invoke-WebRequest -Uri 'http://localhost:8082/api/health' -UseBasicParsing).Content
```
  - Response: {"status":"ok"} - YES / NO
  - Response time: _______ ms

☐ Test Downtime Tracker API:
```powershell
(Invoke-WebRequest -Uri 'http://localhost:8083/api/downtime/health' -UseBasicParsing).Content
```
  - Response: {"status":"ok"} - YES / NO
  - Response time: _______ ms

☐ Test Production Reporting API:
```powershell
(Invoke-WebRequest -Uri 'http://localhost:8084/api/health' -UseBasicParsing).Content
```
  - Response: {"status":"ok"} - YES / NO
  - Response time: _______ ms

**API Health Notes:** _________________________________________________________________
_________________________________________________________________

### 5.4 Database Verification

☐ Check databases were created:
```powershell
Get-ChildItem "C:\PCH01_Production\data\*.db" | Select-Object Name, Length, LastWriteTime
```
  - production_v2.db exists: YES / NO (Size: _______ KB)
  - production_calendar.db exists: YES / NO (Size: _______ KB)
  - downtime_tracker.db exists: YES / NO (Size: _______ KB)

☐ Verify database permissions:
  - Files writable by SYSTEM: YES / NO

**Database Notes:** _________________________________________________________________

### 5.5 Log File Verification

☐ Check log files are being written:
```powershell
Get-ChildItem "C:\PCH01_Production\logs\*.log" | Select-Object Name, Length, LastWriteTime
```
  - plc_monitor.log exists: YES / NO
  - production_monitor.log exists: YES / NO
  - reporting_api.log exists: YES / NO
  - downtime_tracker.log exists: YES / NO

☐ Review recent log entries for errors:
```powershell
Get-Content "C:\PCH01_Production\logs\production_monitor.log" -Tail 20
```
  - No ERROR messages: YES / NO
  - Connection successful messages found: YES / NO

**Log Notes:** _________________________________________________________________
_________________________________________________________________

---

## Section 6: Network Access Testing

### 6.1 Test from Another Computer

☐ From another PC on network, test API access:
  - Computer name/IP used: ___________________________

☐ Test Shift Summary API:
```powershell
Invoke-WebRequest -Uri 'http://10.109.10.8:8082/api/health' -UseBasicParsing
```
  - Accessible from network: YES / NO

☐ Test Downtime Tracker API:
```powershell
Invoke-WebRequest -Uri 'http://10.109.10.8:8083/api/downtime/health' -UseBasicParsing
```
  - Accessible from network: YES / NO

☐ Test Production Reporting API:
```powershell
Invoke-WebRequest -Uri 'http://10.109.10.8:8084/api/health' -UseBasicParsing
```
  - Accessible from network: YES / NO

☐ Test Excel report download:
```powershell
Invoke-WebRequest -Uri 'http://10.109.10.8:8084/api/export/excel/daily' -OutFile "test_report.xlsx"
```
  - File downloaded: YES / NO
  - File opens correctly: YES / NO

**Network Access Notes:** _________________________________________________________________
_________________________________________________________________

---

## Section 7: Functional Testing

### 7.1 PLC Data Collection

☐ Verify PLC Monitor is publishing to NATS:
  - Check logs for "Published to NATS" messages
  - Messages found: YES / NO

☐ Test production data query:
```powershell
(Invoke-WebRequest -Uri 'http://localhost:8082/api/production/latest' -UseBasicParsing).Content | ConvertFrom-Json
```
  - Data returned: YES / NO
  - Date field populated: YES / NO
  - Pouch counts > 0: YES / NO

**PLC Data Notes:** _________________________________________________________________

### 7.2 Downtime Tracking

☐ Query active downtime events:
```powershell
(Invoke-WebRequest -Uri 'http://localhost:8083/api/downtime/active' -UseBasicParsing).Content | ConvertFrom-Json
```
  - API responds: YES / NO
  - Returns valid JSON: YES / NO

☐ Query downtime reasons:
```powershell
(Invoke-WebRequest -Uri 'http://localhost:8083/api/downtime/reasons' -UseBasicParsing).Content | ConvertFrom-Json
```
  - 22 reasons loaded: YES / NO

**Downtime Notes:** _________________________________________________________________

### 7.3 Production Reporting

☐ Test daily production report:
```powershell
$today = Get-Date -Format "yyyy-MM-dd"
(Invoke-WebRequest -Uri "http://localhost:8084/api/production/daily?date=$today" -UseBasicParsing).Content | ConvertFrom-Json
```
  - Report generated: YES / NO
  - Contains equipment data: YES / NO
  - Data quality score present: YES / NO

**Reporting Notes:** _________________________________________________________________

---

## Section 8: Monitoring Setup

### 8.1 Schedule Health Check Task

☐ Register health check scheduled task:
```powershell
cd "C:\PCH01_Production\scripts"
$action = New-ScheduledTaskAction -Execute "PowerShell.exe" -Argument "-ExecutionPolicy Bypass -File C:\PCH01_Production\scripts\health_check.ps1"
$trigger = New-ScheduledTaskTrigger -Daily -At "00:00" -RepetitionInterval (New-TimeSpan -Hours 6)
$principal = New-ScheduledTaskPrincipal -UserId "SYSTEM" -RunLevel Highest
Register-ScheduledTask -TaskName "PCH01_HealthCheck" -Action $action -Trigger $trigger -Principal $principal
```
  - Task created: YES / NO

☐ Verify task registration:
```powershell
Get-ScheduledTask -TaskName "PCH01_HealthCheck"
```
  - Task found: YES / NO
  - Trigger: Every 6 hours
  - Next run time: ___________________________

**Health Check Notes:** _________________________________________________________________

### 8.2 Schedule Database Backup Task

☐ Register backup scheduled task:
```powershell
$action = New-ScheduledTaskAction -Execute "PowerShell.exe" -Argument "-ExecutionPolicy Bypass -File C:\PCH01_Production\scripts\backup_databases.ps1"
$trigger = New-ScheduledTaskTrigger -Daily -At "00:30"
$principal = New-ScheduledTaskPrincipal -UserId "SYSTEM" -RunLevel Highest
Register-ScheduledTask -TaskName "PCH01_DatabaseBackup" -Action $action -Trigger $trigger -Principal $principal
```
  - Task created: YES / NO

☐ Verify task registration:
```powershell
Get-ScheduledTask -TaskName "PCH01_DatabaseBackup"
```
  - Task found: YES / NO
  - Trigger: Daily at 00:30
  - Next run time: ___________________________

**Backup Task Notes:** _________________________________________________________________

---

## Section 9: Documentation and Handover

### 9.1 Documentation

☐ Create deployment documentation folder:
  - Location: `C:\PCH01_Production\docs`

☐ Copy documentation files to server:
  - DEPLOYMENT_STRATEGY.md
  - PRE_DEPLOYMENT_CHECKLIST.md (this file)
  - Service account credentials (if applicable)

☐ Document server configuration:
  - Service URLs recorded: YES / NO
  - Firewall rules documented: YES / NO
  - Database paths documented: YES / NO

**Documentation Notes:** _________________________________________________________________

### 9.2 Training and Handover

☐ Demonstrate service management:
  - Start services: `.\start_all.ps1`
  - Stop services: `.\stop_all.ps1`
  - Check status: `Get-Service | Where-Object {$_.Name -like "PCH01_*"}`

☐ Demonstrate log viewing:
  - Log locations explained: YES / NO
  - How to tail logs: YES / NO

☐ Demonstrate health checks:
  - API health endpoints: YES / NO
  - Windows Event Viewer: YES / NO

☐ Provide emergency contacts:
  - Support contact: ___________________________
  - Escalation contact: ___________________________

**Training Notes:** _________________________________________________________________

---

## Section 10: Post-Deployment Monitoring

### 10.1 24-Hour Monitoring

☐ Check service status after 1 hour:
  - Time checked: _______________
  - All services running: YES / NO

☐ Check service status after 8 hours:
  - Time checked: _______________
  - All services running: YES / NO

☐ Check service status after 24 hours:
  - Time checked: _______________
  - All services running: YES / NO

☐ Review logs for any errors:
  - Errors found: YES / NO
  - Action taken: ___________________________

**Monitoring Notes:** _________________________________________________________________
_________________________________________________________________

### 10.2 Production Data Validation

☐ Wait for next shift boundary (07:00):
  - Date monitored: _______________

☐ Verify shift summary report generated:
  - Report created in database: YES / NO
  - Efficiency calculated correctly: YES / NO

☐ Verify downtime events recorded:
  - Events captured: YES / NO
  - Timestamps correct: YES / NO

**Validation Notes:** _________________________________________________________________
_________________________________________________________________

---

## Section 11: Sign-Off

### 11.1 Deployment Completion

☐ All services installed and running: YES / NO

☐ All API endpoints responding: YES / NO

☐ Network access confirmed: YES / NO

☐ Monitoring tasks configured: YES / NO

☐ Documentation complete: YES / NO

☐ Training provided: YES / NO

### 11.2 Approvals

**Deployed By:**
- Name: ___________________________
- Signature: ___________________________
- Date: _______________  Time: _______________

**Verified By:**
- Name: ___________________________
- Signature: ___________________________
- Date: _______________  Time: _______________

**Accepted By (Operations):**
- Name: ___________________________
- Signature: ___________________________
- Date: _______________  Time: _______________

---

## Appendix A: Rollback Procedure

**If deployment fails, follow these steps:**

1. ☐ Stop all services:
   ```powershell
   cd "C:\PCH01_Production\scripts"
   .\stop_all.ps1
   ```

2. ☐ Uninstall services:
   ```powershell
   .\install_services.ps1 -Uninstall
   ```

3. ☐ Archive failed deployment:
   ```powershell
   $timestamp = Get-Date -Format "yyyyMMdd_HHmmss"
   Rename-Item "C:\PCH01_Production" "C:\PCH01_Production_Failed_$timestamp"
   ```

4. ☐ Contact support:
   - Support Email: ___________________________
   - Support Phone: ___________________________

5. ☐ Document failure reason:
   _________________________________________________________________
   _________________________________________________________________
   _________________________________________________________________

---

## Appendix B: Common Issues and Solutions

| Issue | Solution | Reference |
|-------|----------|-----------|
| Service won't start | Check Event Viewer for errors, verify file paths | Section 5.1 |
| Port already in use | Kill conflicting process: `Stop-Process -Id <PID> -Force` | Section 5.2 |
| API not responding | Check firewall rules, verify service is running | Section 6.1 |
| Database locked | Stop services, restart one at a time | Section 5.4 |
| PLC connection failed | Verify PLC IP address, check network connectivity | Section 2.3 |

---

## Appendix C: Quick Reference Commands

**Service Management:**
```powershell
# Start all services
cd "C:\PCH01_Production\scripts"
.\start_all.ps1

# Stop all services
.\stop_all.ps1

# Check service status
Get-Service | Where-Object {$_.Name -like "PCH01_*"}

# Restart a specific service
Restart-Service PCH01_ShiftSummary
```

**Health Checks:**
```powershell
# Test all APIs
Invoke-WebRequest -Uri 'http://localhost:8082/api/health' -UseBasicParsing
Invoke-WebRequest -Uri 'http://localhost:8083/api/downtime/health' -UseBasicParsing
Invoke-WebRequest -Uri 'http://localhost:8084/api/health' -UseBasicParsing

# View recent logs
Get-Content "C:\PCH01_Production\logs\production_monitor.log" -Tail 50

# Check process memory usage
Get-Process | Where-Object {$_.ProcessName -match "production_monitor|reporting_api|downtime_tracker|plc_monitor"} | Select ProcessName, @{N='Memory(MB)';E={[math]::Round($_.WS/1MB,2)}}
```

---

**END OF CHECKLIST**

_Print this document and keep with deployment records_
