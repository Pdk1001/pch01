@echo off
REM Local test script for EtherNet/IP Publishers and Monitors
REM Tests complete pipeline: PLC -> Publisher -> NATS -> Monitor -> PostgreSQL -> API

setlocal enabledelayedexpansion

echo.
echo ============================================================================
echo PCH01 EtherNet/IP Publishers - Local Integration Test
echo ============================================================================
echo.
echo This test will:
echo   1. Start Filler820 EtherNet/IP Publisher (reads PLC, publishes to NATS)
echo   2. Start Filler820 Monitor (reads NATS, writes to PostgreSQL)
echo   3. Open Filler820 Monitor API dashboard in browser
echo.
echo Press any key to start the test...
pause >nul

REM Clean up old log files
if exist filler820_publisher.log del filler820_publisher.log
if exist filler820_monitor.log del filler820_monitor.log

REM Start Filler820 Publisher
echo [1/2] Starting Filler820 EtherNet/IP Publisher (reading from PLC 10.109.99.127)...
cd /d "%~dp0\source\filler820_ethernetip_publisher"
start "Filler820 Publisher" cmd /k ".\filler820_ethernetip_publisher.exe 1>..\..\filler820_publisher.log 2>&1"
timeout /t 2 /nobreak

REM Start Filler820 Monitor
echo [2/2] Starting Filler820 Monitor (consuming NATS plc.Filler820, writing to PostgreSQL)...
cd /d "%~dp0\source\filler820_monitor"
start "Filler820 Monitor" cmd /k ".\filler820_monitor.exe 1>..\..\filler820_monitor.log 2>&1"
timeout /t 3 /nobreak

REM Open browser to Monitor API
echo.
echo [3/3] Opening Filler820 Monitor dashboard at http://localhost:8086
timeout /t 2 /nobreak
start "" "http://localhost:8086"

echo.
echo ============================================================================
echo Local test started!
echo ============================================================================
echo.
echo Logs will be saved to:
echo   - filler820_publisher.log
echo   - filler820_monitor.log
echo.
echo Monitor API endpoints:
echo   - http://localhost:8086/api/health
echo   - http://localhost:8086/api/shift/current
echo   - http://localhost:8086/api/production/stats
echo.
echo Press Ctrl+C in either window to stop a service.
echo.

endlocal
