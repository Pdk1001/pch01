# PCH01 Operator Station — Industrial PC Setup Guide

**Version:** 1.0  
**Date:** 2026-07-22  
**Purpose:** VP1/VP2 downtime reason entry station  

---

## 1. Overview

This package contains the **PCH01 Operator Station** — a dedicated downtime tracking interface for operators at the Volpak line.

**What it does:**
- Displays live status of VP1 and VP2 fillers
- Allows operators to enter downtime reasons (category, detail, operator name)
- Submits data to the server for reporting and analysis
- Works with or without network connectivity (local fallback via SQLite)

**Key ports:**
- **8083** — Downtime Tracker API (local service)
- **8089** — Operator Dashboard (browser UI)

---

## 2. System Requirements

- **OS:** Windows 10 or later (or Windows Server 2016+)
- **RAM:** 2 GB minimum
- **Network:** Ethernet connection to factory LAN (10.109.10.x subnet)
- **Display:** 1024×768 or higher
- **Browser:** Any modern browser (Chrome, Edge, Firefox)

---

## 3. File Structure

```
operator_station_deployment/
├── dashboard/
│   ├── dashboard.exe              (Web UI server)
│   ├── start_operator_dashboard.bat
│   └── static/                    (HTML, CSS, JavaScript)
│
├── downtime_tracker/
│   ├── downtime_tracker.exe       (API backend)
│   ├── industrial_pc_config.json  (Configuration)
│   ├── start_industrial_pc.bat
│   └── config/                    (Downtime reason categories)
│
└── README.md (this file)
```

---

## 4. Installation

### Step 1: Copy to Industrial PC

Copy the entire `operator_station_deployment` folder to the industrial PC. 
Recommended location: `C:\PCH01_Operator_Station\`

### Step 2: Test Network Connectivity

Open PowerShell and verify connection to the server:
```powershell
Test-NetConnection -ComputerName 10.109.10.8 -Port 5432
Test-NetConnection -ComputerName 10.109.10.8 -Port 4222
```

Expected output: `TcpTestSucceeded: True` for both

If either fails, consult your network administrator.

### Step 3: Configure (Optional)

The configuration file `downtime_tracker\industrial_pc_config.json` is pre-configured to:
- Connect to NATS at `10.109.10.8:4222`
- Write to PostgreSQL at `10.109.10.8:5432`
- Monitor tags: `VP1_Stopped`, `VP2_Stopped`

No changes needed unless directed by support.

---

## 5. Startup Procedure

**Two terminal windows are required** — one for each service.

### Terminal 1: Start Downtime Tracker API

```powershell
cd C:\PCH01_Operator_Station\downtime_tracker
.\start_industrial_pc.bat
```

Expected output:
```
PCH01 DOWNTIME TRACKER API
Starting downtime tracker on http://localhost:8083/api
Data destination: 10.109.10.8 (server PostgreSQL)

[INFO] Starting Downtime Tracker Service v1.0.0
[INFO] Database driver: postgres
...
[INFO] Starting REST API server...
```

Let this run in the background. Do **not** close this window.

### Terminal 2: Start Operator Dashboard

```powershell
cd C:\PCH01_Operator_Station\dashboard
.\start_operator_dashboard.bat
```

Expected output:
```
PCH01 OPERATOR STATION - Dashboard
Starting dashboard on http://localhost:8089
Press Ctrl+C to stop the service.

[INFO] Starting PCH01 Dashboard Service on 0.0.0.0:8089
[INFO] Running in OPERATOR STATION mode (port 8089)
...
```

### Step 3: Open in Browser

On the industrial PC, open a web browser and navigate to:
```
http://localhost:8089
```

You should see:
- **Live Status** tab (default) — shows VP1 and VP2 current state
- **Downtime Tracking** tab — where operators enter reason codes
- **Shift Summary** tab — shift metrics (runtime, downtime, efficiency)
- **Machine Detail** tabs — VP1 and VP2 individual pages

---

## 6. Using the Operator Station

### 6.1 Live Status View

Shows current state of both fillers:
- **Status:** RUNNING, STOPPED, or FAULT
- **Pouches This Shift:** cumulative count
- **Runtime:** hours:minutes
- **Downtime:** hours:minutes

### 6.2 Entering Downtime Reasons

When a stoppage occurs:

1. Click **Downtime Tracking** tab
2. Pending stoppages appear in the **Pending Reasons** section
3. Click **Enter Reason** on the relevant row
4. A modal form opens — fill in:
   - **Category:** Select from dropdown (e.g., "Mechanical", "Electrical")
   - **Reason:** Select the specific reason (e.g., "Valve stuck")
   - **Operator Name:** Type your name
5. Click **Submit**
6. The row moves to **Acknowledged** section — reason is now recorded

### 6.3 Shift Summary

Shows VP1 and VP2 shift metrics:
- Total runtime and downtime
- Efficiency percentage
- Recent stoppages with reasons
- Shift start/end times

---

## 7. Troubleshooting

### Dashboard won't start (port 8089 already in use)

```powershell
# Find what's using port 8089
netstat -ano | findstr :8089

# Kill the process (replace PID with the number shown)
taskkill /PID <PID> /F

# Try starting again
```

### Downtime tracker fails to connect

**Error:** `Failed to connect to database`

Check network connectivity:
```powershell
# Ping server
ping 10.109.10.8

# Test PostgreSQL port
Test-NetConnection -ComputerName 10.109.10.8 -Port 5432
```

If network is OK, the server database may be down. Contact IT support.

### UI shows "UNKNOWN" for all machines

**This is normal if:**
- The system just started (wait 30 seconds for data to flow)
- NATS server on the main server (10.109.10.8) is not running

**Check:**
- Is the downtime tracker API showing errors? (See Terminal 1)
- Are there any RED status indicators in the browser console (F12 → Console)?

### Browser doesn't auto-refresh

**Solution:** Press F5 to refresh manually.

---

## 8. Daily Shift Startup

Each day when the operator station comes online:

1. **Start Terminal 1:** Downtime Tracker (`start_industrial_pc.bat`)
   - Wait for the message: `REST API server started on :8083`
   - Leave running

2. **Start Terminal 2:** Dashboard (`start_operator_dashboard.bat`)
   - Wait for the message: `Listening on 0.0.0.0:8089`
   - Leave running

3. **Open browser:** `http://localhost:8089`
   - Bookmark this for quick access
   - Can set as browser startup page

4. **Monitor:**
   - Keep both terminal windows visible or in taskbar for quick reference
   - Check connection status dot (green = connected, red = no connection)

---

## 9. Shutdown

### Graceful Shutdown

1. Close the browser
2. In Terminal 1: Press `Ctrl+C`
3. In Terminal 2: Press `Ctrl+C`
4. Wait for both to exit

### Emergency Shutdown

If needed immediately:
```powershell
taskkill /IM downtime_tracker.exe /F
taskkill /IM dashboard.exe /F
```

---

## 10. Data Flow & Offline Behavior

### Normal (Connected)

```
Factory PLC → NATS (server) → Downtime Tracker (industrial PC) → PostgreSQL (server)
                                                               → Browser UI (industrial PC)
```

**Result:** Reasons are recorded in real-time on the server and available for immediate reporting.

### Offline (Network Down)

**Current behavior:** 
- Dashboard continues showing cached data
- Downtime tracker pauses writes to PostgreSQL
- When network returns, data syncs to server

**Future improvement (Phase 2):**
- Add local SQLite database for queuing
- Auto-sync reasons when network returns

---

## 11. Support & Contact

**For issues or questions:**
- Check the troubleshooting section above
- Contact the development team with:
  - Exact error message (copy from terminal)
  - What you were doing when it happened
  - Screenshot of the error (if on screen)

**Server status:** If unsure if the server is running, ask your shift supervisor to check the main monitoring PC.

---

## 12. Version History

| Version | Date | Changes |
|---------|------|---------|
| 1.0 | 2026-07-22 | Initial release |

---

**Thank you for using the PCH01 Operator Station!**
