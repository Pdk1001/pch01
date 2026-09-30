# PCH01 Dashboard — Local Dev Machine Setup

## Requirements
- Windows machine with network access to `10.109.10.8`
- No Go installation needed — pre-built binaries included

## Folder Structure
```
local_deployment_package/
├── alarm_config/              ← alarm CSV configs (read by alarm manager)
├── alarm_manager/
│       alarm_manager_production.exe
└── dashboard_deployment_package/
        dashboard.exe
        hmps_shift_state.json
        start_dashboard.bat
        static/
```

## Starting Services

### 1. Alarm Manager
Open a terminal and run:
```powershell
cd alarm_manager
.\alarm_manager_production.exe
```
Expected output: `Connected to NATS server` and alarm data flowing.

### 2. Dashboard
Either double-click `start_dashboard.bat` inside `dashboard_deployment_package\`,
or open a terminal:
```powershell
cd dashboard_deployment_package
.\dashboard.exe
```
Expected output: `Dashboard server starting on http://0.0.0.0:8081`

Open browser: **http://localhost:8081**

## Server Connections (pre-configured, no changes needed)
| Service | Address |
|---------|---------|
| NATS | `nats://10.109.10.8:4222` |
| PCH01 Downtime API | `http://10.109.10.8:8083` |
| Reporting API | `http://10.109.10.8:8084` |
| HMPS Downtime API | `http://10.109.10.8:8085` |

## Port Conflict?
If port 8081 is already in use:
```powershell
netstat -ano | findstr :8081
```
Kill the process using that PID before restarting the dashboard.
