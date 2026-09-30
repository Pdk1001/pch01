@echo off
REM Start Downtime Tracker API on Port 8083
REM Writes to server PostgreSQL database at 10.109.10.8

echo.
echo ====================================
echo PCH01 DOWNTIME TRACKER API
echo ====================================
echo.
echo Starting downtime tracker on http://localhost:8083/api
echo Data destination: 10.109.10.8 (server PostgreSQL)
echo.
echo Press Ctrl+C to stop the service.
echo.

cd /d "%~dp0"
downtime_tracker.exe -config industrial_pc_config.json
pause
