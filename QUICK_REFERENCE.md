# PCH01 Deployment Quick Reference Card

**Created:** 2026-09-28  
**Last verified:** 2026-09-29 09:00 SAST (gologix pivot verified; TopServer blocker eliminated)

## 🚀 DEPLOYMENT IN 4 STEPS

### Step 1: Copy Package to Target (Dev Machine)
```cmd
cd d:\PCH01_Production\deployment_package_10.109.10.11\Scripts
COPY_TO_TARGET.bat
```
→ Copies to `\\10.109.10.11\C$\PCH01_Production`

### Step 2: Install Services (Target Server - Administrator)
```cmd
cd C:\PCH01_Production\Scripts
INSTALL_ALL_SERVICES.bat
```
→ Installs all 5 services via NSSM

### Step 3: Start Services (Target Server)
```cmd
START_ALL_SERVICES.bat
CHECK_SERVICE_STATUS.bat
```
→ Verifies all services running

### Step 4: Access Dashboards (Any Browser)
```
http://10.109.10.11:8086  (Filler820)
http://10.109.10.11:8087  (FillerRebuilt)
```

---

## 📊 WHAT'S DEPLOYED

| Service | Role | Connection | Source | Destination | Status |
|---------|------|-----------|--------|-------------|--------|
| Filler820_EtherNetIP_Publisher | Read PLC | gologix (direct EtherNet/IP) | 10.109.99.127 | NATS plc.Filler820 | ✅ |
| Filler820_Monitor | NATS→DB→API | NATS | NATS | PostgreSQL + :8086 | ✅ |
| FillerRebuilt_EtherNetIP_Publisher | Read PLC | gologix (direct EtherNet/IP) | 10.109.99.126 | NATS plc.FillerRebuilt | ✅ |
| FillerRebuilt_Monitor | NATS→DB→API | NATS | NATS | PostgreSQL + :8087 | ✅ |
| HMPS_EtherNetIP_Publisher | Read PLC | gologix (direct EtherNet/IP) | 192.168.1.113 | NATS plc.HMPS | ✅ |

---

## 🔍 VERIFICATION COMMANDS

```cmd
REM Check all services installed and running
CHECK_SERVICE_STATUS.bat

REM Start services
START_ALL_SERVICES.bat

REM Stop services
STOP_ALL_SERVICES.bat

REM View specific service logs
type C:\PCH01_Production\Logs\Filler820_EtherNetIP_Publisher.log

REM Follow log in real-time (PowerShell)
Get-Content C:\PCH01_Production\Logs\Filler820_EtherNetIP_Publisher.log -Wait
```

---

## ⚙️ MANAGEMENT COMMANDS

```cmd
REM View service status
sc query Filler820_EtherNetIP_Publisher

REM Start single service
sc start Filler820_EtherNetIP_Publisher

REM Stop single service
sc stop Filler820_EtherNetIP_Publisher

REM Remove service (requires NSSM)
nssm remove Filler820_EtherNetIP_Publisher confirm
```

---

## 🐛 TROUBLESHOOTING

### Service Won't Start
```cmd
type C:\PCH01_Production\Logs\[ServiceName].log
```
Check for:
- PLC connection errors (wrong IP address)
- NATS connection errors (10.109.10.8:4222 unreachable)
- PostgreSQL connection errors (10.109.10.8:5432 unreachable)

### Dashboard Returns 404
```cmd
sc query Filler820_Monitor
```
If not running, check logs for database connection errors.

### No Data in Dashboard
1. Verify publisher is reading: Check publisher log
2. Verify monitor is receiving: Check monitor log
3. Verify database has data:
   ```sql
   SELECT COUNT(*) FROM filler820_production.shift_summaries;
   ```

---

## 📁 KEY FILE LOCATIONS

```
Executables:
  C:\PCH01_Production\Services\[ServiceName]\[name].exe

Configuration:
  C:\PCH01_Production\Services\[ServiceName]\config\

Logs:
  C:\PCH01_Production\Logs\

Scripts:
  C:\PCH01_Production\Scripts\
```

---

## 🔐 CREDENTIALS & CONNECTIVITY

| Component | Address | Port | User | Status |
|-----------|---------|------|------|--------|
| NATS | 10.109.10.8 | 4222 | - | ✅ |
| PostgreSQL | 10.109.10.8 | 5432 | postgres/wwAdmin | ✅ |
| Filler820 PLC | 10.109.99.127 | 44818 | - | ✅ |
| FillerRebuilt PLC | 10.109.99.126 | 44818 | - | ✅ |
| HMPS PLC | 192.168.1.113 | 44818 | - | ✅ |

---

## 📋 DEPLOYMENT CHECKLIST

- [ ] NSSM installed on target server
- [ ] Package copied to C:\PCH01_Production on .11
- [ ] INSTALL_ALL_SERVICES.bat executed successfully
- [ ] All 5 services installed
- [ ] START_ALL_SERVICES.bat executed
- [ ] All 5 services showing RUNNING status
- [ ] Dashboard :8086 loads successfully
- [ ] Dashboard :8087 loads successfully
- [ ] Production data visible in dashboards
- [ ] No errors in log files
- [ ] Services configured for auto-start

---

## 🔄 ROLLBACK (Remove Everything)

```cmd
REM On target server, as Administrator:
cd C:\PCH01_Production\Scripts
STOP_ALL_SERVICES.bat

REM Remove each service
for %%S in (Filler820_EtherNetIP_Publisher Filler820_Monitor FillerRebuilt_EtherNetIP_Publisher FillerRebuilt_Monitor HMPS_EtherNetIP_Publisher) do nssm remove %%S confirm

REM Delete deployment
rmdir /s /q C:\PCH01_Production
```

---

## 📖 COMPLETE DOCUMENTATION

- **DEPLOYMENT_PACKAGE_SUMMARY.md** - Executive overview
- **README.md** - Quick start and package contents
- **DEPLOYMENT_INSTRUCTIONS.md** - Complete step-by-step guide
- **This file** - Quick reference card

---

**Need Help?** Check DEPLOYMENT_INSTRUCTIONS.md for detailed troubleshooting and configuration options.

**Deployed**: 2026-09-28  
**Services**: 5 (3 Publishers + 2 Monitors)  
**Status**: ✅ Ready for Production
