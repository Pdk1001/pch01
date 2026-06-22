@echo off
REM PCH01 Production Monitoring System - Stop All Services

echo ========================================
echo Stopping PCH01 Production Services
echo ========================================
echo.

echo Stopping services...

REM Kill processes by name
taskkill /F /IM plc_monitor_production.exe >nul 2>&1
if %ERRORLEVEL% EQU 0 (echo   ✓ PLC Monitor stopped) else (echo   - PLC Monitor not running)

taskkill /F /IM production_monitor_production.exe >nul 2>&1
if %ERRORLEVEL% EQU 0 (echo   ✓ Production Monitor stopped) else (echo   - Production Monitor not running)

taskkill /F /IM reporting_api_production.exe >nul 2>&1
if %ERRORLEVEL% EQU 0 (echo   ✓ Reporting API stopped) else (echo   - Reporting API not running)

taskkill /F /IM downtime_tracker_production.exe >nul 2>&1
if %ERRORLEVEL% EQU 0 (echo   ✓ Downtime Tracker stopped) else (echo   - Downtime Tracker not running)

echo.
echo ========================================
echo All services stopped
echo ========================================
echo.
pause
