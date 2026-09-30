@echo off
REM Comprehensive local test for all three EtherNet/IP Publishers + Monitors
REM Tests complete pipeline: PLC -> Publisher -> NATS -> Monitor -> PostgreSQL -> API

setlocal enabledelayedexpansion

echo.
echo ============================================================================
echo PCH01 Production Monitoring - Full Local Integration Test
echo ============================================================================
echo.
echo This test will start:
echo   [Publisher] Filler820 EtherNet/IP -> NATS plc.Filler820 (port 8086)
echo   [Publisher] FillerRebuilt EtherNet/IP -> NATS plc.FillerRebuilt (port 8087)
echo   [Publisher] HMPS EtherNet/IP -> NATS plc.HMPS (no monitor yet)
echo.
echo   [Monitor] Filler820 Monitor (reads NATS, writes to PostgreSQL)
echo   [Monitor] FillerRebuilt Monitor (reads NATS, writes to PostgreSQL)
echo.
echo Data flow verification:
echo   PLC (EtherNet/IP) -> Publisher -> NATS (10.109.10.8:4222) -> Monitor -> PostgreSQL -> REST API
echo.
echo Press any key to start...
pause >nul

echo.
echo Cleaning up old logs...
if exist filler820_publisher.log del filler820_publisher.log
if exist filler820_monitor.log del filler820_monitor.log
if exist filler_rebuilt_publisher.log del filler_rebuilt_publisher.log
if exist filler_rebuilt_monitor.log del filler_rebuilt_monitor.log
if exist hmps_publisher.log del hmps_publisher.log

echo.
echo ============================================================================
echo Starting Publishers...
echo ============================================================================

echo [1/5] Starting Filler820 Publisher (PLC 10.109.99.127)...
cd /d "%~dp0\source\filler820_ethernetip_publisher"
start "F820 Publisher" cmd /k ".\filler820_ethernetip_publisher.exe 1>..\..\..\filler820_publisher.log 2>&1"
timeout /t 2 /nobreak

echo [2/5] Starting FillerRebuilt Publisher (PLC 10.109.99.126)...
cd /d "%~dp0\source\filler_rebuilt_ethernetip_publisher"
start "FR Publisher" cmd /k ".\filler_rebuilt_ethernetip_publisher.exe 1>..\..\..\filler_rebuilt_publisher.log 2>&1"
timeout /t 2 /nobreak

echo [3/5] Starting HMPS Publisher (PLC 192.168.1.113)...
cd /d "%~dp0\source\hmps_ethernetip_publisher"
start "HMPS Publisher" cmd /k ".\hmps_ethernetip_publisher.exe 1>..\..\..\hmps_publisher.log 2>&1"
timeout /t 2 /nobreak

echo.
echo ============================================================================
echo Starting Monitors...
echo ============================================================================

echo [4/5] Starting Filler820 Monitor (port 8086)...
cd /d "%~dp0\source\filler820_monitor"
start "F820 Monitor" cmd /k ".\filler820_monitor.exe 1>..\..\..\filler820_monitor.log 2>&1"
timeout /t 2 /nobreak

echo [5/5] Starting FillerRebuilt Monitor (port 8087)...
cd /d "%~dp0\source\filler_rebuilt_monitor"
start "FR Monitor" cmd /k ".\filler_rebuilt_monitor.exe 1>..\..\..\filler_rebuilt_monitor.log 2>&1"
timeout /t 3 /nobreak

echo.
echo ============================================================================
echo Opening Dashboards...
echo ============================================================================

echo Opening Filler820 Monitor...
start "" "http://localhost:8086"
timeout /t 1 /nobreak

echo Opening FillerRebuilt Monitor...
start "" "http://localhost:8087"
timeout /t 1 /nobreak

cd /d "%~dp0"

echo.
echo ============================================================================
echo Local Integration Test Started!
echo ============================================================================
echo.
echo Services status:
echo   Publisher output  -> filler820_publisher.log, filler_rebuilt_publisher.log, hmps_publisher.log
echo   Monitor output    -> filler820_monitor.log, filler_rebuilt_monitor.log
echo.
echo Dashboards:
echo   Filler820   -> http://localhost:8086
echo   FillerRebuilt -> http://localhost:8087
echo.
echo Health checks:
echo   curl http://localhost:8086/api/health
echo   curl http://localhost:8087/api/health
echo.
echo Key test points:
echo   1. Check dashboards load without errors
echo   2. Verify "Connected" status in titles (confirms NATS connection)
echo   3. Check API endpoints return 200 OK
echo   4. Look for live tag data in production_stats
echo.
echo Logs location: d:\PCH01_Production\
echo.
echo To stop services: Close each command window individually
echo.
pause

endlocal
