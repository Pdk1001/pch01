# PCH01 Production Monitoring - Deployment Instructions (Phase 2)

**Target Server:** Windows Server 2016 at 10.109.10.11  
**Package:** deployment_package_10.109.10.11/ (Complete with databases)  
**Installation Time:** 20-40 minutes  
**Required:** Administrator privileges  
**Last Updated:** 2026-09-28 (Aligned to .11 architecture)

---

## 📋 Pre-Deployment Checklist

Before starting, verify on 10.109.10.11:

- [ ] NSSM (Non-Sucking Service Manager) is installed
- [ ] PostgreSQL 15 is running on localhost:5432
- [ ] postgres superuser password known (wwAdmin)
- [ ] pch01_dt user created with password pch01_2026
- [ ] You have Administrator credentials for Windows Server 2016
- [ ] Ports 8086, 8087 are not in use (Filler820, FillerRebuilt monitors)
- [ ] Remote Desktop access to 10.109.10.11 is available
- [ ] Network access to 10.109.10.8:4222 (NATS broker) verified
- [ ] Network access to PLCs verified:
  - [ ] 10.109.99.127 (Filler820)
  - [ ] 10.109.99.126 (FillerRebuilt)
  - [ ] 192.168.1.113 (HMPS)

---

## Step 1: Copy Package to Server

The deployment package is located in your workspace:
```
d:\PCH01_Production\deployment_package_10.109.10.11\
```

### Transfer to .11 (Administrator)

**Option A: Network Copy (Recommended)**
```powershell
# From your development machine, copy entire package
Copy-Item "d:\PCH01_Production\deployment_package_10.109.10.11" `
    -Destination "\\10.109.10.11\C$\PCH01_Production_Deployment" -Recurse -Force
```

**Option B: XCOPY (Alternative)**
```powershell
xcopy d:\PCH01_Production\deployment_package_10.109.10.11 \\10.109.10.11\C$\PCH01_Production_Deployment /E /Y
```

**Option C: Manual via Remote Desktop**
1. Connect to 10.109.10.11 via Remote Desktop
2. Use file explorer to copy entire deployment_package_10.109.10.11 folder to C:\PCH01_Production_Deployment

**Option D: Direct if already present on .11**
If package is already on .11, verify:
```powershell
Get-ChildItem C:\PCH01_Production_Deployment
# Should show: Services/, Scripts/, README.md, DEPLOYMENT_INSTRUCTIONS.md, etc.
```

---

## Step 2: Create PostgreSQL Databases

**On 10.109.10.11 (Administrator PowerShell):**

Navigate to scripts directory:
```powershell
cd C:\PCH01_Production_Deployment\Scripts
```

**Verify PostgreSQL is accessible:**
```powershell
# Test connection
psql.exe -U postgres -h localhost -d postgres -c "SELECT version();"
# When prompted, enter postgres superuser password: wwAdmin
```

**Run database creation:**
```cmd
CREATE_FILLER_DATABASES.bat
```

**Expected Output:**
```
=====================================================
PCH01 Filler Databases Creation
=====================================================

Checking PostgreSQL installation... ✓
Checking pch01_dt user... ✓
Creating databases...

Creating: filler820_production
  ✓ Database created
  ✓ Permissions granted to pch01_dt

Creating: filler_rebuilt_production
  ✓ Database created
  ✓ Permissions granted to pch01_dt

Creating: hmps_production
  ✓ Database created
  ✓ Permissions granted to pch01_dt

=====================================================
✓ All databases created successfully
=====================================================
```

**Verify databases were created:**
```powershell
psql.exe -U postgres -h localhost -d postgres -c "SELECT datname FROM pg_database WHERE datname LIKE 'filler%' OR datname LIKE 'hmps%';"
# Should return:
#  filler820_production
#  filler_rebuilt_production
#  hmps_production
```

---

## Step 3: Configure Firewall Rules

### Open PowerShell as Administrator
1. Press `Win + X`
2. Select "Windows PowerShell (Admin)"

### Add Firewall Rules for Monitor APIs
```powershell
# Add inbound rule for Filler820 Monitor API
netsh advfirewall firewall add rule name="PCH01 Filler820 Monitor" `
    dir=in action=allow protocol=TCP localport=8086

# Add inbound rule for FillerRebuilt Monitor API
netsh advfirewall firewall add rule name="PCH01 FillerRebuilt Monitor" `
    dir=in action=allow protocol=TCP localport=8087
```

### Verify Firewall Rules
```powershell
netsh advfirewall firewall show rule name="PCH01*"
```

**Expected Output:**
```
Rule Name:                            PCH01 Filler820 Monitor
Rule Name:                            PCH01 FillerRebuilt Monitor
```

---

## Step 4: Install Services via NSSM

**On 10.109.10.11 (Administrator Command Prompt):**

Navigate to scripts directory:
```cmd
cd C:\PCH01_Production_Deployment\Scripts
```

**Run service installation:**
```cmd
INSTALL_ALL_SERVICES.bat
```

**Expected Output:**
```
=====================================================
PCH01 Windows Services Installation (NSSM)
=====================================================

Installing all 5 services...

[1/5] Installing Filler820_EtherNetIP_Publisher
  ✓ Service installed
  ✓ Auto-start enabled

[2/5] Installing Filler820_Monitor
  ✓ Service installed
  ✓ Auto-start enabled

[3/5] Installing FillerRebuilt_EtherNetIP_Publisher
  ✓ Service installed
  ✓ Auto-start enabled

[4/5] Installing FillerRebuilt_Monitor
  ✓ Service installed
  ✓ Auto-start enabled

[5/5] Installing HMPS_EtherNetIP_Publisher
  ✓ Service installed
  ✓ Auto-start enabled

=====================================================
✓ All services installed successfully
=====================================================
```

**Verify services are installed:**
```powershell
# List all PCH01 services
Get-Service | Where-Object {$_.Name -like "Filler*" -or $_.Name -like "HMPS*"}
```

**Expected Output:**
```
Status   Name                                 DisplayName
------   ----                                 -----------
Stopped  Filler820_EtherNetIP_Publisher       Filler820 EtherNet/IP Publisher
Stopped  Filler820_Monitor                    Filler820 Production Monitor
Stopped  FillerRebuilt_EtherNetIP_Publisher   FillerRebuilt EtherNet/IP Publisher
Stopped  FillerRebuilt_Monitor                FillerRebuilt Production Monitor
Stopped  HMPS_EtherNetIP_Publisher            HMPS EtherNet/IP Publisher
```

---

## Step 5: Start All Services

**On 10.109.10.11 (Administrator Command Prompt):**

```cmd
cd C:\PCH01_Production_Deployment\Scripts
START_ALL_SERVICES.bat
```

**Wait 15-20 seconds for services to start**, then verify:

```cmd
CHECK_SERVICE_STATUS.bat
```

**Expected Output:**
```
=====================================================
PCH01 Services Status
=====================================================

Filler820_EtherNetIP_Publisher    RUNNING
Filler820_Monitor                 RUNNING
FillerRebuilt_EtherNetIP_Publisher RUNNING
FillerRebuilt_Monitor              RUNNING
HMPS_EtherNetIP_Publisher          RUNNING

=====================================================
✓ All 5 services are RUNNING
=====================================================
```

**If any services are STOPPED or ERROR:**
- Check logs in C:\PCH01_Production_Deployment\Logs\
- See Troubleshooting section below
- Verify database creation completed successfully
- Verify PostgreSQL is running on localhost:5432

## Step 6: Verify Deployment

### Check Service Status
```powershell
Get-Service | Where-Object {$_.Name -like "Filler*" -or $_.Name -like "HMPS*"} | Select-Object Name, Status, StartType
```

All services should show:
- **Status:** Running
- **StartType:** Automatic

### Test Monitor APIs from Server
```powershell
# Filler820 Monitor Health Check
(Invoke-WebRequest http://localhost:8086/api/health).Content | ConvertFrom-Json
# Expected: {"status":"ok","service":"filler820_monitor",...}

# FillerRebuilt Monitor Health Check
(Invoke-WebRequest http://localhost:8087/api/health).Content | ConvertFrom-Json
# Expected: {"status":"ok","service":"filler_rebuilt_monitor",...}
```

### Test Monitor APIs from Network
From your development machine or another workstation:
```powershell
# Test Filler820 Monitor API
Invoke-WebRequest http://10.109.10.11:8086/api/health

# Test FillerRebuilt Monitor API
Invoke-WebRequest http://10.109.10.11:8087/api/health
```

**All should return HTTP 200 OK**

### Check Service Logs
Services create logs in C:\PCH01_Production_Deployment\Logs\
```powershell
Get-ChildItem C:\PCH01_Production_Deployment\Logs\ | Sort-Object LastWriteTime -Descending | Select-Object Name, LastWriteTime | Head -20
```

Look for recent log entries confirming:
- Publishers connecting to PLCs successfully
- Publishers publishing to NATS
- Monitors connecting to PostgreSQL
- Monitors consuming NATS messages

### Verify Data in PostgreSQL
```powershell
# Connect and check Filler820 data
psql.exe -U pch01_dt -h localhost -d filler820_production -c "SELECT COUNT(*) FROM filler820_tag_values;" 
# Should return > 0 rows

# Check FillerRebuilt data
psql.exe -U pch01_dt -h localhost -d filler_rebuilt_production -c "SELECT COUNT(*) FROM filler_rebuilt_tag_values;"
# Should return > 0 rows
```

When prompted for password, enter: **pch01_2026**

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

---

## Step 7: Access Dashboards

Once all services are running and data is flowing, open these URLs:

**Filler820 Monitor Dashboard:**
```
http://10.109.10.11:8086
```

**FillerRebuilt Monitor Dashboard:**
```
http://10.109.10.11:8087
```

**Expected Display:**
- Real-time production metrics
- Tag values from connected PLCs
- Historical stoppage data
- Production rate calculations

---

## 🚨 Troubleshooting

### Service won't start

**Check service status:**
```powershell
Get-Service | Where-Object {$_.Name -like "Filler*" -or $_.Name -like "HMPS*"}
```

**Check Windows Event Log:**
```powershell
Get-EventLog -LogName Application -Newest 20 | Where-Object {$_.Message -like "*Filler*" -or $_.Message -like "*HMPS*"}
```

**Check service logs:**
```powershell
Get-ChildItem C:\PCH01_Production_Deployment\Logs\
```

### PostgreSQL Connection Failed

**Verify PostgreSQL is running:**
```powershell
# Test connection
psql.exe -U pch01_dt -h localhost -d filler820_production -c "SELECT 1;"
# Should return: 1
```

**If connection fails:**
1. Verify PostgreSQL 15 is running: `Get-Service postgresql-x64-15`
2. Check credentials: postgres user = `postgres`, password = `wwAdmin`; pch01_dt user = `pch01_dt`, password = `pch01_2026`
3. Verify databases exist: `psql -U postgres -c "SELECT datname FROM pg_database WHERE datname LIKE 'filler%';"`

### NATS Connection Failed

**Verify NATS broker:**
```powershell
# Test connection to .8
Test-NetConnection -ComputerName 10.109.10.8 -Port 4222

# Should show: TcpTestSucceeded = True
```

**If connection fails:**
1. Verify NATS is running on 10.109.10.8:4222
2. Check network connectivity to .8
3. Verify firewall rules on .8 allow port 4222

### PLC Connection Failed

**Verify PLCs are accessible:**
```powershell
# Test Filler820 (10.109.99.127)
Test-NetConnection -ComputerName 10.109.99.127

# Test FillerRebuilt (10.109.99.126)
Test-NetConnection -ComputerName 10.109.99.126

# Test HMPS (192.168.1.113)
Test-NetConnection -ComputerName 192.168.1.113
```

**If PLCs unreachable:**
1. Check PLC power and online status
2. Verify network connectivity to PLC
3. Check tag configuration in `config/tags.csv` files
4. Check PLC EtherNet/IP port (should be 44818)

### Services Starting Then Stopping

**Check service logs for errors:**
```powershell
Get-Content C:\PCH01_Production_Deployment\Logs\Filler820_Publisher_*.log -Tail 50
```

**Common causes:**
- Database connection failure → Verify PostgreSQL and credentials
- NATS connection failure → Verify NATS broker on .8:4222
- PLC connection failure → Verify PLC connectivity and configuration
- Tag path errors → Check `config/tags.csv` for valid ControlLogix paths

### No Data Appearing in Dashboards

1. **Verify services are running:**
   ```cmd
   CHECK_SERVICE_STATUS.bat
   ```

2. **Check publishers are reading PLCs:**
   ```powershell
   Get-Content C:\PCH01_Production_Deployment\Logs\Filler820_Publisher_*.log -Tail 20
   # Should show: "Published N tags to NATS"
   ```

3. **Check monitors are consuming data:**
   ```powershell
   Get-Content C:\PCH01_Production_Deployment\Logs\Filler820_Monitor_*.log -Tail 20
   # Should show: "Received message from NATS" and "Inserted tags into database"
   ```

4. **Verify data in PostgreSQL:**
   ```powershell
   psql.exe -U pch01_dt -h localhost -d filler820_production `
      -c "SELECT COUNT(*) FROM filler820_tag_values;" -t
   # Should return > 0
   ```

### Reset Everything

```powershell
# Stop all services
cd C:\PCH01_Production_Deployment\Scripts
STOP_ALL_SERVICES.bat

# Remove all services from Windows
Get-Service | Where-Object {$_.Name -like "Filler*" -or $_.Name -like "HMPS*"} | ForEach-Object {
    Remove-Service -Name $_.Name -Force
}

# Optional: Delete databases (they'll be recreated on next run)
# psql.exe -U postgres -c "DROP DATABASE filler820_production, filler_rebuilt_production, hmps_production;"

# Start from Step 4 (Install Services)
```

---

## 📚 Documentation Reference

All documentation is in `C:\PCH01_Production_Deployment\`:

- **README.md** - Quick start guide
- **DEPLOYMENT_INSTRUCTIONS.md** - This file
- **FINAL_DEPLOYMENT_STATUS.md** - Architecture and status summary
- **QUICK_REFERENCE.md** - 4-step quick reference
- Related docs in `d:\PCH01_Production\docs\`:
  - CONSOLIDATE_TO_10.109.10.11_PLAN.md
  - GO_ONLY_MIGRATION_PLAN.md
  - HISTORICAL_REPORTING_SERVER_PHASE1.md

---

## 📞 Support

For issues or questions:
1. Check service logs in C:\PCH01_Production_Deployment\Logs\
2. Review troubleshooting section above
3. Verify checklist in Step 1 (all prerequisites met)
4. Check Windows Event Viewer (Application log)
5. Verify PostgreSQL, NATS, and PLC connectivity

---

**Deployment Date:** September 28, 2026  
**Package Version:** 2.0 (Phase 2)  
**Target Server:** Windows Server 2016 (10.109.10.11)  
**Architecture:** Direct EtherNet/IP + PostgreSQL + Go services  
**Status:** Production-Ready ✅
