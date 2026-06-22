@echo off
REM PCH01 Production Monitoring System - Start All Services
REM Core Services: PLC Monitor, Production Monitor, Reporting API, Downtime Tracker

echo ========================================
echo PCH01 Production Monitoring System
echo Starting Core Services...
echo ========================================
echo.

REM Get the script directory
set DEPLOY_ROOT=%~dp0..

echo Starting services in order...
echo.

REM 1. PLC Monitor
echo [1/4] Starting PLC Monitor...
start "PLC Monitor" cmd /k "cd /d "%DEPLOY_ROOT%\plc_monitor" && plc_monitor_production.exe -config plc_data"
timeout /t 5 /nobreak >nul
echo       Started

REM 2. Production Monitor (Shift Summary Service)
echo [2/4] Starting Production Monitor...
start "Production Monitor" cmd /k "cd /d "%DEPLOY_ROOT%\production_monitor" && production_monitor_production.exe -nats nats://10.109.10.8:4222 -port 8082 -config ..\plc_monitor\plc_data\PCH01.csv -db production_v2.db -calendar-db production_calendar.db"
timeout /t 5 /nobreak >nul
echo       Started

REM 3. Reporting API
echo [3/4] Starting Reporting API...
start "Reporting API" cmd /k "cd /d "%DEPLOY_ROOT%\reporting_api" && reporting_api_production.exe -port 8084 -calendar-db ..\production_monitor\production_calendar.db -downtime-db ..\downtime_tracker\data\downtime_tracker.db -template-path templates -export-path exports"
timeout /t 5 /nobreak >nul
echo       Started

REM 4. Downtime Tracker
echo [4/4] Starting Downtime Tracker...
start "Downtime Tracker" cmd /k "cd /d "%DEPLOY_ROOT%\downtime_tracker" && downtime_tracker_production.exe -nats nats://10.109.10.8:4222 -db data\downtime_tracker.db -config data"
timeout /t 5 /nobreak >nul
echo       Started

echo.
echo ========================================
echo All services started!
echo ========================================
echo.
echo API Endpoints:
echo   Production Monitor API:  http://localhost:8082/api/health
echo   Reporting API:           http://localhost:8084/api/health
echo   Downtime Tracker API:    http://localhost:8083/api/downtime/health
echo.
echo Press any key to exit...
pause >nul
