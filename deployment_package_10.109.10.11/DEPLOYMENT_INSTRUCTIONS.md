# PCH01 Production Monitoring - Deployment to 10.109.10.11

**Created:** 2026-09-28  
**Last verified:** 2026-09-28 14:00 SAST  
**Replaces:** docs/CONSOLIDATE_TO_10.109.10.11_PLAN.md (Phase 2 — Filler820/FillerRebuilt/HMPS publishers)

## Overview

This deployment package contains 5 services for PCH01 production monitoring:
- **3 EtherNet/IP Publishers** - Read PLC tags via direct EtherNet/IP (CIP protocol)
- **2 Monitor Services** - Consume NATS messages and write to PostgreSQL with REST APIs

## Prerequisites

### Target Server
- **Host**: 10.109.10.11 (Windows Server 2016)
- **User**: Administrator (or user with service installation rights)

### Required Components (Already Verified Locally)
1. **NATS Broker** at 10.109.10.8:4222 (production server - must be running)
2. **PostgreSQL 15** at localhost:5432 on 10.109.10.11 (already installed - see [HISTORICAL_REPORTING_SERVER_PHASE1.md](../../docs/HISTORICAL_REPORTING_SERVER_PHASE1.md))
3. **PostgreSQL Databases** (to be created):
   - `filler820_production` → Uses `pch01_dt` user (password: `pch01_2026`)
   - `filler_rebuilt_production` → Uses `pch01_dt` user
   - `hmps_production` → Uses `pch01_dt` user (for future HMPS monitor)
4. **NSSM** (Non-Sucking Service Manager) - Install if not present

### Network Connectivity
- 10.109.10.11 → 10.109.10.8:4222 (NATS Broker) ✅ Verified
- 10.109.10.11 → localhost:5432 (Local PostgreSQL) ✅ Will verify after install
- 10.109.10.11 → 10.109.99.127 (Filler820 PLC) ✅ Verified
- 10.109.10.11 → 10.109.99.126 (FillerRebuilt PLC) ✅ Verified
- 10.109.10.11 → 192.168.1.113 (HMPS PLC) ✅ Verified

## Deployment Steps

### Step 1: Install NSSM (if not present)

NSSM is required to run the services. If not already installed:

```powershell
# Download from: https://nssm.cc/download
# Extract to C:\Tools\nssm
# Add C:\Tools\nssm to System PATH
# Restart cmd.exe or reboot
```

Verify NSSM is installed:
```cmd
nssm -version
```

### Step 2: Create PostgreSQL Databases

On the target server (10.109.10.11), open **Command Prompt as Administrator** and run:

```cmd
cd C:\PCH01_Production\Scripts
CREATE_FILLER_DATABASES.bat
```

This script will:
1. Connect to PostgreSQL (localhost:5432) as postgres superuser
2. Create three databases:
   - `filler820_production`
   - `filler_rebuilt_production`
   - `hmps_production`
3. Grant permissions to `pch01_dt` user (password: `pch01_2026`)
4. Display verification output showing all three databases created

**Prerequisites for this step:**
- PostgreSQL 15 already installed on .11 per [HISTORICAL_REPORTING_SERVER_PHASE1.md](../../docs/HISTORICAL_REPORTING_SERVER_PHASE1.md)
- postgres superuser password = `wwAdmin`
- pch01_dt user already created (password: `pch01_2026`)

If prompted for password, enter the postgres superuser password.

### Step 3: Copy Deployment Package to Target Server

```powershell
# From deployment server (e.g., your dev machine):
# Copy the deployment_package_10.109.10.11 directory to target:

REM Via network share:
\\10.109.10.11\C$\PCH01_Production

REM Or via robocopy:
robocopy deployment_package_10.109.10.11 \\10.109.10.11\C$\PCH01_Production /E /COPY:DAT
```

### Step 4: Install Services

On the target server (10.109.10.11), open **Command Prompt as Administrator** and run:

```cmd
cd C:\PCH01_Production\Scripts
INSTALL_ALL_SERVICES.bat
```

This will:
1. Create all 5 services with NSSM
2. Configure auto-start on reboot
3. Set up log directories and files
4. Display confirmation messages

### Step 5: Verify Service Installation

```cmd
C:\PCH01_Production\Scripts\CHECK_SERVICE_STATUS.bat
```

You should see all 5 services listed as installed.

### Step 6: Start Services

```cmd
C:\PCH01_Production\Scripts\START_ALL_SERVICES.bat
```

Wait 10-15 seconds for services to stabilize.

### Step 7: Verify Services Running

```cmd
C:\PCH01_Production\Scripts\CHECK_SERVICE_STATUS.bat
```

All should show **RUNNING** status.

### Step 7: Access Dashboards

Once services are running, dashboards should be accessible:

- **Filler820 Dashboard**: http://10.109.10.11:8086
- **FillerRebuilt Dashboard**: http://10.109.10.11:8087

## Service Descriptions

### 1. Filler820_EtherNetIP_Publisher
- **Reads from**: PLC at 10.109.99.127 (CompactLogix 5300)
- **Tags**: 34 configured tags (config/tags.csv)
- **Publishes to**: NATS topic `plc.Filler820`
- **Poll interval**: 1 second
- **Memory**: ~13 MB

### 2. Filler820_Monitor
- **Consumes from**: NATS topic `plc.Filler820`
- **Writes to**: PostgreSQL `filler820_production`
- **Tables**: `shift_summaries`, `downtime_events`
- **API Port**: 8086
- **Endpoints**: `/api/health`, `/api/shift/current`, `/api/production/stats`
- **Memory**: ~50 MB
- **Config**: C:\PCH01_Production\Services\Filler820Monitor\config\config.json

### 3. FillerRebuilt_EtherNetIP_Publisher
- **Reads from**: PLC at 10.109.99.126 (CompactLogix 5300)
- **Tags**: 30+ configured tags (config/tags.csv)
- **Publishes to**: NATS topic `plc.FillerRebuilt`
- **Poll interval**: 1 second
- **Memory**: ~13 MB

### 4. FillerRebuilt_Monitor
- **Consumes from**: NATS topic `plc.FillerRebuilt`
- **Writes to**: PostgreSQL `filler_rebuilt_production`
- **API Port**: 8087
- **Memory**: ~50 MB
- **Config**: C:\PCH01_Production\Services\FillerRebuiltMonitor\config\config.json

### 5. HMPS_EtherNetIP_Publisher
- **Reads from**: PLC at 192.168.1.113 (ControlLogix 5500)
- **Tags**: ~18 configured tags (config/tags.csv)
- **Publishes to**: NATS topic `plc.HMPS`
- **Special handling**: Chunked reads (100 tags per batch) to prevent timeouts
- **Poll interval**: 1 second
- **Memory**: ~12 MB
- **Note**: No monitor service deployed yet (data available via NATS for future use)

## Troubleshooting

### Service won't start

Check the logs:
```cmd
C:\PCH01_Production\Logs\Filler820_EtherNetIP_Publisher.log
```

Common issues:
- **PLC connection failure**: Check PLC IP address and network connectivity
- **NATS connection failure**: Verify 10.109.10.8:4222 is reachable
- **PostgreSQL connection failure**: Verify localhost:5432 on .11 is reachable and credentials are correct

### Dashboard returns 404

1. Verify monitor service is running:
   ```cmd
   sc query Filler820_Monitor
   ```

2. Check monitor log for errors:
   ```cmd
   type C:\PCH01_Production\Logs\Filler820_Monitor.log
   ```

3. Verify PostgreSQL connectivity:
   ```powershell
   psql.exe -U pch01_dt -h localhost -d filler820_production -c "SELECT 1;"
   ```

### No data appearing in dashboard

1. Check if publisher is reading tags:
   ```cmd
   type C:\PCH01_Production\Logs\Filler820_EtherNetIP_Publisher.log
   ```

2. Verify NATS is receiving messages (requires NATS CLI):
   ```cmd
   nats sub plc.Filler820
   ```

3. Check PostgreSQL for data:
   ```sql
   SELECT COUNT(*) FROM filler820_production.shift_summaries;
   SELECT COUNT(*) FROM filler820_production.downtime_events;
   ```

## Configuration Files

Each service has a `config/` directory with JSON configuration:

### Publisher Config
File: `Services/[PublisherName]/config/tags.csv`
- Format: tag_name, controllogix_path, data_type, enabled, description
- Example: `SEQ_RUN,SEQ_Filler820.ST_RUN,Boolean,true,Machine running`

### Monitor Config
File: `Services/[MonitorName]/config/config.json`
```json
{
    "nats_url": "nats://10.109.10.8:4222",
    "nats_topic": "plc.Filler820",
    "postgres_dsn": "host=localhost port=5432 user=pch01_dt password=pch01_2026 dbname=filler820_production sslmode=disable",
    "api_port": ":8086",
    "day_shift_start": "07:00",
    "night_shift_start": "19:00",
    "timezone": "Africa/Johannesburg"
}
```

## Management Commands

### View Service Status
```cmd
sc query Filler820_EtherNetIP_Publisher
```

### Manually Start Service
```cmd
sc start Filler820_EtherNetIP_Publisher
```

### Manually Stop Service
```cmd
sc stop Filler820_EtherNetIP_Publisher
```

### Remove Service
```cmd
nssm remove Filler820_EtherNetIP_Publisher confirm
```

### View Service Logs
```cmd
type C:\PCH01_Production\Logs\Filler820_EtherNetIP_Publisher.log
```

### Follow Log File (Real-time)
```powershell
Get-Content C:\PCH01_Production\Logs\Filler820_EtherNetIP_Publisher.log -Wait
```

## Rollback

If you need to remove services:

```cmd
REM Stop all services
C:\PCH01_Production\Scripts\STOP_ALL_SERVICES.bat

REM Remove services (run as Administrator)
nssm remove Filler820_EtherNetIP_Publisher confirm
nssm remove Filler820_Monitor confirm
nssm remove FillerRebuilt_EtherNetIP_Publisher confirm
nssm remove FillerRebuilt_Monitor confirm
nssm remove HMPS_EtherNetIP_Publisher confirm

REM Delete deployment directory
rmdir /s /q C:\PCH01_Production
```

## Performance Monitoring

Monitor service health on target server:

```powershell
# Memory usage
Get-Process | Where-Object {$_.Name -like "*filler*" -or $_.Name -like "*hmps*"} | Select-Object ProcessName, @{N="Memory(MB)"; E={[math]::Round($_.WorkingSet/1MB, 1)}}

# CPU usage (requires Performance Monitor)
typeperf "\\10.109.10.11\Process(*)\% Processor Time" -sc 5
```

## Success Criteria

✅ All 5 services installed and running
✅ Dashboards accessible at http://10.109.10.11:8086 and :8087
✅ Real-time production data displaying
✅ No errors in log files
✅ API endpoints responding (test: curl http://10.109.10.11:8086/api/health)
✅ PostgreSQL tables populating with data

## Support

For issues or questions:
1. Check the logs in `C:\PCH01_Production\Logs\`
2. Verify network connectivity to all PLCs and NATS broker
3. Review PostgreSQL credentials in monitor config files
4. Consult the troubleshooting section above
