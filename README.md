# PCH01 Production Monitoring System - Deployment Package

> **🔖 [DOCUMENTATION INDEX](DOCUMENTATION_INDEX.md)** — Master bookmark for all date-stamped docs. Start here to navigate by task or timeline.

> **Created:** 2026-02-04
> **Last verified:** 2026-09-15 (header only; build facts reflect 2026-02-04)
> **Branch:** feature/production-cleanup
> **Commit:** 8aa6ce8
> **Package Contents:** Core Services (PLC Monitor, Production Monitor, Reporting API, Downtime Tracker)

> **Freshness rule:** Build/commit facts reflect the 2026-02-04 package. Confirm current branch/commit before relying on them.

---

## 📦 Package Contents

### Executables (4 Services)
| Service | Executable | Size | Port |
|---------|-----------|------|------|
| PLC Monitor | plc_monitor_production.exe | 6.43 MB | N/A |
| Production Monitor | production_monitor_production.exe | 11.42 MB | 8082 |
| Reporting API | reporting_api_production.exe | 12.04 MB | 8084 |
| Downtime Tracker | downtime_tracker_production.exe | 10.10 MB | 8083 |

### Folder Structure
```
deployment_package/
├── plc_monitor/
│   ├── plc_monitor_production.exe
│   ├── plc_data/
│   │   └── PCH01.csv
│   └── logs/
├── production_monitor/
│   ├── production_monitor_production.exe
│   ├── templates/
│   ├── exports/
│   └── logs/
├── reporting_api/
│   ├── reporting_api_production.exe
│   └── logs/
├── downtime_tracker/
│   ├── downtime_tracker_production.exe
│   ├── config/
│   ├── data/
│   └── logs/
├── scripts/
│   ├── start_all_services.bat
│   ├── stop_all_services.bat
│   ├── install_services.ps1
│   ├── start_services.ps1
│   └── stop_services.ps1
└── docs/
    ├── README.md (this file)
    ├── DEPLOYMENT_STRATEGY.md
    ├── PRE_DEPLOYMENT_CHECKLIST.md
    ├── PRODUCTION_BUILD_SUMMARY.md
    ├── CODE_CLEANUP_LIST.md
    └── OPERATIONS_GUIDE.md
```

---

## 🚀 Quick Start

### Prerequisites
- Windows Server 2016 or newer
- .NET Framework (for Go executables - runtime included)
- NATS Server accessible at 10.109.10.8:4222
- PCH01 PLC accessible at 10.109.99.120
- Network ports 8082, 8083, 8084 available

### Option 1: Run as Console Applications

1. **Start all services:**
   ```cmd
   cd scripts
   start_all_services.bat
   ```

2. **Stop all services:**
   ```cmd
   cd scripts
   stop_all_services.bat
   ```

### Option 2: Install as Windows Services (Recommended)

1. **Open PowerShell as Administrator**

2. **Install services:**
   ```powershell
   cd scripts
   .\install_services.ps1
   ```

3. **Start services:**
   ```powershell
   .\start_services.ps1
   ```

4. **Stop services:**
   ```powershell
   .\stop_services.ps1
   ```

---

## 🔧 Configuration

### PLC Monitor
- **Config:** `plc_monitor/plc_data/PCH01.csv`
- **PLC IP:** 10.109.99.120 (configured in CSV)
- **NATS:** Auto-connects to localhost:4222 (update in code if different)

### Production Monitor
- **NATS URL:** nats://10.109.10.8:4222 (command-line flag)
- **Port:** 8082
- **Database:** production_v2.db (auto-created)
- **Config:** Reads from plc_monitor/plc_data/PCH01.csv

### Reporting API
- **Port:** 8084
- **Database:** production_calendar.db + downtime_tracker.db
- **CORS:** Enabled for browser access

### Downtime Tracker
- **Port:** 8083
- **Database:** data/downtime_tracker.db (auto-created)
- **Config:** Auto-generated downtime reasons

---

## 🌐 API Endpoints

After starting services, verify:

```powershell
# Check health endpoints
Invoke-WebRequest http://localhost:8082/api/health
Invoke-WebRequest http://localhost:8084/api/health
Invoke-WebRequest http://localhost:8083/api/health
```

**Production Monitor API (8082):**
- GET /api/health
- GET /api/production/days?limit=30
- GET /api/production/latest

**Reporting API (8084):**
- GET /api/health
- GET /api/production/daily?date=YYYY-MM-DD
- GET /api/production/weekly?start_date=...&end_date=...
- GET /api/downtime/events?date=YYYY-MM-DD
- GET /api/export/excel/daily?date=YYYY-MM-DD

**Downtime Tracker API (8083):**
- GET /api/downtime/health
- GET /api/downtime/active
- GET /api/downtime/recent?hours=24

---

## 🔥 Firewall Configuration

Run as Administrator:

```powershell
# Add firewall rules for all services
netsh advfirewall firewall add rule name="PCH01 Production Monitor" dir=in action=allow protocol=TCP localport=8082
netsh advfirewall firewall add rule name="PCH01 Reporting API" dir=in action=allow protocol=TCP localport=8084
netsh advfirewall firewall add rule name="PCH01 Downtime Tracker" dir=in action=allow protocol=TCP localport=8083
```

---

## 📋 Pre-Deployment Checklist

Before deploying, verify:

- [ ] NATS Server running at 10.109.10.8:4222
- [ ] PCH01 PLC accessible at 10.109.99.120
- [ ] Ports 8082, 8083, 8084 available
- [ ] Windows Server 2016 or newer
- [ ] Administrator privileges for service installation
- [ ] Firewall rules configured

See [PRE_DEPLOYMENT_CHECKLIST.md](PRE_DEPLOYMENT_CHECKLIST.md) for complete checklist.

---

## 📊 System Architecture

```
PLCs → PLC Monitor → NATS Server → [Production Monitor, Downtime Tracker]
                         ↓              ↓
                   SQLite DBs    Reporting API
```

**Data Flow:**
1. PLC Monitor reads Allen-Bradley PLCs via gologix
2. Publishes tag data to NATS (topic: plc.PCH01)
3. Production Monitor subscribes to NATS, generates shift reports at 07:00
4. Downtime Tracker monitors VP1_Stopped/VP2_Stopped tags
5. Reporting API merges production and downtime data for analytics

---

## 🛠️ Troubleshooting

### Service won't start
```powershell
# Check service status
Get-Service -Name "PCH01_*"

# Check Windows Event Log
Get-EventLog -LogName Application -Source "PCH01_*" -Newest 20
```

### Database locked
```powershell
# Stop all services
.\stop_services.ps1

# Delete database files (will be recreated)
Remove-Item ..\production_monitor\production_v2.db
Remove-Item ..\downtime_tracker\data\downtime_tracker.db

# Restart services
.\start_services.ps1
```

### NATS connection refused
- Verify NATS server: `ping 10.109.10.8`
- Check NATS is running on port 4222
- Update NATS URL in Production Monitor startup command

### PLC connection timeout
- Verify PLC accessibility: `ping 10.109.99.120`
- Check PLC is online and network accessible
- Verify PCH01.csv has correct IP address

---

## 📚 Documentation

- **DEPLOYMENT_STRATEGY.md** - Complete deployment guide (600+ lines)
- **PRE_DEPLOYMENT_CHECKLIST.md** - Step-by-step deployment verification
- **PRODUCTION_BUILD_SUMMARY.md** - Build details and code cleanup summary
- **OPERATIONS_GUIDE.md** - Daily operations and API reference
- **CODE_CLEANUP_LIST.md** - Code cleanup changes applied

---

## 🔐 Production Configuration

All services are configured for production:
- ✅ No verbose logging
- ✅ No emoji characters (Windows Services compatible)
- ✅ INFO-level logging only
- ✅ Production NATS URLs (10.109.10.8:4222)
- ✅ Stripped debug symbols (-ldflags="-s -w")
- ✅ Auto-restart on failure (60-second delay)

---

## 📞 Support

For issues or questions, refer to:
- Operations Guide: `docs/OPERATIONS_GUIDE.md`
- Deployment Checklist: `docs/PRE_DEPLOYMENT_CHECKLIST.md`
- GitHub Repository: (internal)

---

## 🔄 Updates & Maintenance

### To update services:
1. Stop all services: `.\stop_services.ps1`
2. Replace executables with new builds
3. Restart services: `.\start_services.ps1`

### Database backups:
```powershell
# Backup production databases
Copy-Item ..\production_monitor\production_v2.db backups\production_v2_YYYY-MM-DD.db
Copy-Item ..\downtime_tracker\data\downtime_tracker.db backups\downtime_tracker_YYYY-MM-DD.db
```

---

**Last Updated:** February 4, 2026  
**Version:** 1.0  
**Status:** Production-Ready ✅
