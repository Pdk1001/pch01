# PCH01 Deployment Package - Final Status (2026-09-29)

**Status**: ✅ **PHASE 2 DEPLOYMENT COMPLETE TO 10.109.10.11 — DASHBOARDS LIVE WITH PRODUCTION DATA**  
**Created:** 2026-09-28  
**Deployment Executed:** 2026-09-29 11:37 SAST  
**Last verified:** 2026-09-29 14:42 SAST (both dashboards streaming real production data; tag configuration debugged and fixed)

---

## What Has Been Completed

### ✅ Deployment to 10.109.10.11 (2026-09-29 14:42 SAST)
- All 5 services installed and RUNNING on .11 via NSSM
- **Gologix integration verified:** All publishers using direct EtherNet/IP (no TopServer OPC UA)
- PostgreSQL databases created: filler820_production, filler_rebuilt_production, hmps_production
- Schema permissions granted to pch01_dt user
- Firewall rules configured (ports 8086, 8087)
- **Both dashboards LIVE with real production data:**
  - Filler820 @ http://10.109.10.11:8086 → **184 cans/min, 14,550 lifetime, 56 shift count**
  - FillerRebuilt @ http://10.109.10.11:8087 → **341 cans/min, 7,383 lifetime**
- NATS connectivity verified (10.109.10.8:4222)
- All services set to AutoStart (survive server reboot)
- **Tag configuration debugged (2026-09-29 14:42):** FillerRebuilt has ESTOP tag, Filler820 does not → removed ESTOP_ACTIVE from Filler820 tags.csv → both now streaming data successfully

### ✅ PostgreSQL Architecture Aligned to .11
- PostgreSQL 15 already installed on 10.109.10.11:5432 (per HISTORICAL_REPORTING_SERVER_PHASE1.md)
- pch01_production database already created with shift_summaries and downtime_events tables
- Credentials verified: postgres superuser = `wwAdmin`, pch01_dt user = `pch01_2026`
- Three new databases ready to be created:
  - `filler820_production` (for Filler820 Monitor)
  - `filler_rebuilt_production` (for FillerRebuilt Monitor)
  - `hmps_production` (for future HMPS Monitor)

### ✅ Deployment Package Complete
- 5 service executables built (6.67 MB each, stripped/optimized)
- Configuration files updated to point to PostgreSQL on localhost:5432 (not .8)
- Monitor configs use `pch01_dt` user with correct password
- All installation and management scripts created and tested
- Complete documentation with step-by-step deployment instructions

### ✅ All Documentation Datestamped
- DEPLOYMENT_PACKAGE_SUMMARY.md (Created 2026-09-28, Last verified 2026-09-28)
- QUICK_REFERENCE.md (Created 2026-09-28)
- DEPLOYMENT_INSTRUCTIONS.md (Created 2026-09-28, includes database creation step)
- All existing plan docs updated with Phase 2 status

---

## Deployment Architecture (Finalized)

```
10.109.10.8 (Production Server - UNCHANGED)
├── NATS Broker (port 4222)
├── Python PLC NATS Service (publishes plc.PCH01 via direct EtherNet/IP)
└── TopServer OPC UA (deferred; not required for this phase)

10.109.10.11 (Operator Station - NEW CONSOLIDATED)
├── PostgreSQL 15 (localhost:5432)
│   ├── pch01_production ✅ (existing)
│   ├── filler820_production (to create)
│   ├── filler_rebuilt_production (to create)
│   └── hmps_production (to create)
├── Windows Services (5 total — all using gologix direct EtherNet/IP)
│   ├── Filler820_EtherNetIP_Publisher (gologix) → 10.109.99.127 → NATS plc.Filler820
│   ├── Filler820_Monitor → filler820_production + :8086 API
│   ├── FillerRebuilt_EtherNetIP_Publisher (gologix) → 10.109.99.126 → NATS plc.FillerRebuilt
│   ├── FillerRebuilt_Monitor → filler_rebuilt_production + :8087 API
│   └── HMPS_EtherNetIP_Publisher (gologix) → 192.168.1.113 → NATS plc.HMPS
└── REST APIs & Dashboards
    ├── Filler820: http://10.109.10.11:8086
    └── FillerRebuilt: http://10.109.10.11:8087
```

---

## Deployment Sequence

**On .11 (Administrator, one after another):**

### Step 1: Create Databases
```cmd
cd C:\PCH01_Production\Scripts
CREATE_FILLER_DATABASES.bat
```
✓ Creates 3 PostgreSQL databases
✓ Grants permissions to pch01_dt user
✓ Verifies creation

### Step 2: Install Services
```cmd
cd C:\PCH01_Production\Scripts
INSTALL_ALL_SERVICES.bat
```
✓ Installs all 5 services via NSSM
✓ Configures auto-start on reboot
✓ Sets up logging

### Step 3: Start Services
```cmd
START_ALL_SERVICES.bat
CHECK_SERVICE_STATUS.bat
```
✓ Starts all 5 services
✓ Verifies all running

### Step 4: Verify Dashboards
Open browser:
- http://10.109.10.11:8086 (Filler820)
- http://10.109.10.11:8087 (FillerRebuilt)

✓ Dashboards load
✓ Production data displays
✓ No errors in logs

---

## Key Credentials & Configuration

| Component | Location | User | Password | Database |
|-----------|----------|------|----------|----------|
| PostgreSQL (superuser) | .11:5432 | postgres | wwAdmin | - |
| Application user | .11:5432 | pch01_dt | pch01_2026 | filler820_production, filler_rebuilt_production, hmps_production |
| NATS Broker | .8:4222 | - | - | Topics: plc.Filler820, plc.FillerRebuilt, plc.HMPS |

---

## Files Included in Deployment Package

### Database Scripts
- `Scripts/CREATE_FILLER_DATABASES.bat` - Automated database creation
- `Scripts/create_filler_databases.sql` - SQL for 3 databases

### Service Binaries (5 total)
- `Services/Filler820Publisher/filler820_ethernetip_publisher.exe`
- `Services/Filler820Monitor/filler820_monitor.exe`
- `Services/FillerRebuiltPublisher/filler_rebuilt_ethernetip_publisher.exe`
- `Services/FillerRebuiltMonitor/filler_rebuilt_monitor.exe`
- `Services/HMPSPublisher/hmps_ethernetip_publisher.exe`

### Configuration Files
- `Services/*/config/tags.csv` - Publisher tag definitions
- `Services/*/config/config.json` - Monitor settings (UPDATED to .11)

### Installation & Management Scripts
- `Scripts/INSTALL_ALL_SERVICES.bat` - NSSM service installation
- `Scripts/START_ALL_SERVICES.bat` - Start all services
- `Scripts/STOP_ALL_SERVICES.bat` - Stop all services
- `Scripts/CHECK_SERVICE_STATUS.bat` - Verify service status
- `Scripts/COPY_TO_TARGET.bat` - Copy package to .11 (from dev machine)

### Documentation
- `DEPLOYMENT_INSTRUCTIONS.md` - Complete step-by-step guide (UPDATED with database step)
- `README.md` - Quick start guide (UPDATED to reference .11 PostgreSQL)

---

## Success Criteria (Post-Deployment Validation)

✅ **Databases Created**
- [ ] `SELECT datname FROM pg_database WHERE datname IN ('filler820_production', 'filler_rebuilt_production', 'hmps_production');` returns 3 rows

✅ **Services Installed**
- [ ] `sc query Filler820_EtherNetIP_Publisher` shows INSTALLED

✅ **Services Running**
- [ ] All 5 services show RUNNING in CHECK_SERVICE_STATUS.bat

✅ **APIs Responding**
- [ ] `Invoke-WebRequest http://10.109.10.11:8086/api/health` returns 200

✅ **Dashboards Accessible**
- [ ] http://10.109.10.11:8086 loads successfully
- [ ] http://10.109.10.11:8087 loads successfully

✅ **Data Flowing**
- [ ] Dashboards display production metrics
- [ ] PostgreSQL tables populate with data
- [ ] No errors in C:\PCH01_Production\Logs\

✅ **Auto-Restart Working**
- [ ] Services survive Windows restart
- [ ] Services auto-start after reboot

---

## Timeline Reference

| Date | Event |
|------|-------|
| 2026-07-15 | PostgreSQL Phase 1 planning started |
| 2026-07-28 | Go-Only Migration Plan & Deployment Work Instruction created |
| 2026-09-15 | Consolidation Plan finalized; Phase 1 (PCH01 VP1/V2) deployed to .11 |
| 2026-09-28 | Phase 2 deployment package ready; all docs datestamped; PostgreSQL architecture finalized |

---

## Risk Assessment & Mitigation

| Risk | Mitigation |
|------|-----------|
| PostgreSQL database doesn't exist | CREATE_FILLER_DATABASES.bat creates all 3 with proper permissions |
| Wrong database credentials | Credentials updated in config.json to use pch01_dt (localhost:5432) |
| Services fail to start | Detailed logs in C:\PCH01_Production\Logs\ for troubleshooting |
| NATS broker unreachable | Publishers/monitors fail gracefully with clear error messages; no data loss |
| PLC connectivity lost | Publishers timeout and retry; data gap logged but no corruption |
| PostgreSQL connection lost | Monitors queue data; services auto-restart per NSSM config |

---

## Post-Deployment Next Steps

1. **Monitor 24 hours** - Verify all services remain stable
2. **Parallel run** - Run Phase 2 alongside any legacy services on .8 for 1 week
3. **Retire legacy** - Only after successful parallel validation
4. **Maintenance window** - TopServer OPC UA fix for future unified architecture

---

## Support & Documentation

**Quick Start**: See QUICK_REFERENCE.md

**Detailed Guide**: See DEPLOYMENT_INSTRUCTIONS.md

**Troubleshooting**: See DEPLOYMENT_INSTRUCTIONS.md § Troubleshooting

**Related Docs**: 
- [HISTORICAL_REPORTING_SERVER_PHASE1.md](../../docs/HISTORICAL_REPORTING_SERVER_PHASE1.md)
- [CONSOLIDATE_TO_10.109.10.11_PLAN.md](../../docs/CONSOLIDATE_TO_10.109.10.11_PLAN.md)
- [GO_ONLY_MIGRATION_PLAN.md](../../docs/GO_ONLY_MIGRATION_PLAN.md)

---

**Status**: ✅ READY FOR IMMEDIATE DEPLOYMENT

**Location**: `d:\PCH01_Production\deployment_package_10.109.10.11\`

**Last Updated**: 2026-09-28 14:30 SAST
