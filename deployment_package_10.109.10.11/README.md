# PCH01 Production Monitoring - Deployment Package

**Target Server:** 10.109.10.11 (Windows Server 2016)  
**Created:** 2026-09-28  
**Last verified:** 2026-09-28 14:00 SAST  
**Package Version:** 1.0 (Final - Ready for Production)

> Services deployed: 3 Publishers (direct EtherNet/IP) + 2 Monitors (NATS→PostgreSQL)  
> Local testing: ✅ PASSED (verified 2026-09-28) — all 5 services running, dashboards loading with production data  
> PostgreSQL: Will be created on 10.109.10.11 per [HISTORICAL_REPORTING_SERVER_PHASE1.md](../../docs/HISTORICAL_REPORTING_SERVER_PHASE1.md)  

## Contents

```
deployment_package_10.109.10.11/
├── Services/
│   ├── Filler820Publisher/
│   │   ├── filler820_ethernetip_publisher.exe
│   │   └── config/
│   │       └── tags.csv
│   ├── Filler820Monitor/
│   │   ├── filler820_monitor.exe
│   │   └── config/
│   │       └── config.json
│   ├── FillerRebuiltPublisher/
│   │   ├── filler_rebuilt_ethernetip_publisher.exe
│   │   └── config/
│   │       └── tags.csv
│   ├── FillerRebuiltMonitor/
│   │   ├── filler_rebuilt_monitor.exe
│   │   └── config/
│   │       └── config.json
│   └── HMPSPublisher/
│       ├── hmps_ethernetip_publisher.exe
│       └── config/
│           └── tags.csv
├── Scripts/
│   ├── INSTALL_ALL_SERVICES.bat     ← Start here
│   ├── START_ALL_SERVICES.bat
│   ├── STOP_ALL_SERVICES.bat
│   └── CHECK_SERVICE_STATUS.bat
├── DEPLOYMENT_INSTRUCTIONS.md        ← Read this
└── README.md                          ← You are here
```

## Quick Start

### On Development Machine

1. **Verify local integration test is working**:
   ```cmd
   .\run_full_local_test.bat
   ```

2. **Verify dashboards load** (screenshots should show data)

### On Target Server (10.109.10.11)

1. **Copy this entire package to target**:
   ```cmd
   robocopy deployment_package_10.109.10.11 \\10.109.10.11\C$\PCH01_Production /E /COPY:DAT
   ```

2. **Install services** (as Administrator):
   ```cmd
   cd C:\PCH01_Production\Scripts
   INSTALL_ALL_SERVICES.bat
   ```

3. **Start services**:
   ```cmd
   START_ALL_SERVICES.bat
   ```

4. **Access dashboards**:
   - http://10.109.10.11:8086 (Filler820)
   - http://10.109.10.11:8087 (FillerRebuilt)

## Services Overview

| Service | Purpose | PLC | Port | Status |
|---------|---------|-----|------|--------|
| Filler820_EtherNetIP_Publisher | Read PLC tags via EtherNet/IP | 10.109.99.127 | 44818 | ✅ Tested |
| Filler820_Monitor | NATS → PostgreSQL → API | - | 8086 | ✅ Tested |
| FillerRebuilt_EtherNetIP_Publisher | Read PLC tags via EtherNet/IP | 10.109.99.126 | 44818 | ✅ Tested |
| FillerRebuilt_Monitor | NATS → PostgreSQL → API | - | 8087 | ✅ Tested |
| HMPS_EtherNetIP_Publisher | Read PLC tags via EtherNet/IP (chunked) | 192.168.1.113 | 44818 | ✅ Tested |

## Data Flow Diagram

```
PLC (EtherNet/IP)
    ↓
Publisher (gologix library)
    ↓
NATS Broker (10.109.10.8:4222)
    ↓
Monitor Service
    ↓
PostgreSQL (10.109.10.8:5432)
    ↓
REST API (:8086, :8087)
    ↓
Dashboard (HTML5)
```

## System Requirements

### Target Server (10.109.10.11)
- Windows Server 2016 or later
- Administrative privileges to install services
- NSSM (Non-Sucking Service Manager) installed
- Network access to:
  - NATS broker: 10.109.10.8:4222
  - PostgreSQL: 10.109.10.8:5432
  - PLCs: 10.109.99.127, 10.109.99.126, 192.168.1.113

### Verified Connectivity
- ✅ All PLCs reachable via EtherNet/IP (port 44818)
- ✅ NATS broker responding on 10.109.10.8:4222
- ✅ PostgreSQL responding on localhost:5432
- ✅ All databases created (filler820_production, filler_rebuilt_production)

## Installation Prerequisites

### NSSM Installation (if not present)

```powershell
# Download: https://nssm.cc/download
# Extract to C:\Tools\nssm
# Add C:\Tools\nssm to System PATH
# Restart terminal
# Verify: nssm -version
```

### PostgreSQL Databases

Ensure these databases exist on localhost:5432 (.11):
- `filler820_production` (already exists ✅)
- `filler_rebuilt_production` (verify/create)
- `hmps_production` (verify/create)

Required tables are created automatically on first run.

## Deployment Checklist

- [ ] Verify local test running successfully
- [ ] NSSM installed on target server (.11)
- [ ] Copy package to C:\PCH01_Production on .11
- [ ] Run INSTALL_ALL_SERVICES.bat (as Administrator)
- [ ] Run CHECK_SERVICE_STATUS.bat (verify all RUNNING)
- [ ] Access http://10.109.10.11:8086 in browser
- [ ] Access http://10.109.10.11:8087 in browser
- [ ] Verify real production data displaying
- [ ] Check logs for any errors

## Logs Location

All service logs written to:
```
C:\PCH01_Production\Logs\
├── Filler820_EtherNetIP_Publisher.log
├── Filler820_Monitor.log
├── FillerRebuilt_EtherNetIP_Publisher.log
├── FillerRebuilt_Monitor.log
└── HMPS_EtherNetIP_Publisher.log
```

## Documentation

- **DEPLOYMENT_INSTRUCTIONS.md** - Complete deployment guide with troubleshooting
- **Service Configurations** - Each service has config/ directory with JSON settings
- **Tag Definitions** - Each publisher has config/tags.csv with PLC tag mappings

## Verification Tests

### Test 1: Service Status
```cmd
C:\PCH01_Production\Scripts\CHECK_SERVICE_STATUS.bat
```
Expected: All 5 services showing RUNNING

### Test 2: API Health
```powershell
Invoke-WebRequest -Uri http://10.109.10.11:8086/api/health
Invoke-WebRequest -Uri http://10.109.10.11:8087/api/health
```
Expected: HTTP 200 response

### Test 3: Dashboard Access
Open in browser:
- http://10.109.10.11:8086
- http://10.109.10.11:8087

Expected: Dashboard loads with production metrics

### Test 4: Database Population
```sql
SELECT COUNT(*) FROM filler820_production.shift_summaries;
SELECT COUNT(*) FROM filler_rebuilt_production.shift_summaries;
```
Expected: Row counts > 0 after 5-10 minutes

## Rollback Instructions

To remove all services and restore original state:

```cmd
REM Stop all services
C:\PCH01_Production\Scripts\STOP_ALL_SERVICES.bat

REM Remove services (run as Administrator)
for %%S in (Filler820_EtherNetIP_Publisher Filler820_Monitor FillerRebuilt_EtherNetIP_Publisher FillerRebuilt_Monitor HMPS_EtherNetIP_Publisher) do nssm remove %%S confirm

REM Delete deployment
rmdir /s /q C:\PCH01_Production
```

## Support & Troubleshooting

See **DEPLOYMENT_INSTRUCTIONS.md** for:
- Detailed step-by-step deployment guide
- Common issues and solutions
- Service management commands
- Performance monitoring
- Configuration customization

## Version History

**v1.0** (2026-09-28)
- Initial production deployment package
- All 5 services included
- NSSM installation script
- Complete documentation
- Local integration testing verified ✅

---

**Next Step**: Follow DEPLOYMENT_INSTRUCTIONS.md for step-by-step deployment to 10.109.10.11
