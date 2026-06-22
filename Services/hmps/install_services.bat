@echo off
:: ============================================================================
:: HMPS Service Installer for Windows Server 2016
:: Uses NSSM (Non-Sucking Service Manager) to register both HMPS services.
::
:: Prerequisites:
::   - NSSM installed and on PATH  (https://nssm.cc)
::   - Run this script as Administrator
::   - Place this entire 'hmps' folder at the target install path first
::     e.g.  C:\Services\hmps\
::
:: Services installed:
::   HMPS_Publisher       - OPC UA -> NATS bridge  (hmps_publisher.exe)
::   HMPS_DowntimeTracker - Downtime API on :8084   (downtime_tracker_hmps.exe)
:: ============================================================================

:: ---- Edit this path to match where you copied the folder on the server ----
set INSTALL_DIR=C:\Services\hmps

:: ---- NSSM binary ----
set NSSM=nssm

echo.
echo Installing HMPS services from: %INSTALL_DIR%
echo.

:: ----------------------------------------------------------------------------
:: 1. HMPS Publisher
:: ----------------------------------------------------------------------------
echo [1/2] Installing HMPS_Publisher...

%NSSM% install HMPS_Publisher "%INSTALL_DIR%\hmps_publisher.exe"
%NSSM% set HMPS_Publisher AppDirectory "%INSTALL_DIR%"
%NSSM% set HMPS_Publisher AppParameters "-endpoint opc.tcp://10.109.10.8:49320 -nats nats://10.109.10.8:4222 -tags config/tags.csv -interval 1s"
%NSSM% set HMPS_Publisher DisplayName "HMPS Publisher"
%NSSM% set HMPS_Publisher Description "Reads HMPS PLC tags via OPC UA and publishes to NATS (plc.HMPS)"
%NSSM% set HMPS_Publisher Start SERVICE_AUTO_START
%NSSM% set HMPS_Publisher AppStdout "%INSTALL_DIR%\logs\hmps_publisher.log"
%NSSM% set HMPS_Publisher AppStderr "%INSTALL_DIR%\logs\hmps_publisher_err.log"
%NSSM% set HMPS_Publisher AppRotateFiles 1
%NSSM% set HMPS_Publisher AppRotateOnline 1
%NSSM% set HMPS_Publisher AppRotateBytes 10485760

if %errorlevel% neq 0 (
    echo ERROR: Failed to install HMPS_Publisher
    goto :error
)
echo    OK - HMPS_Publisher installed

:: ----------------------------------------------------------------------------
:: 2. HMPS Downtime Tracker
:: ----------------------------------------------------------------------------
echo [2/2] Installing HMPS_DowntimeTracker...

%NSSM% install HMPS_DowntimeTracker "%INSTALL_DIR%\downtime_tracker_hmps.exe"
%NSSM% set HMPS_DowntimeTracker AppDirectory "%INSTALL_DIR%"
%NSSM% set HMPS_DowntimeTracker AppParameters "-config ./hmps_config.json"
%NSSM% set HMPS_DowntimeTracker DisplayName "HMPS Downtime Tracker"
%NSSM% set HMPS_DowntimeTracker Description "Monitors HMPS stoppages via NATS, exposes REST API on :8084"
%NSSM% set HMPS_DowntimeTracker Start SERVICE_AUTO_START
%NSSM% set HMPS_DowntimeTracker AppStdout "%INSTALL_DIR%\logs\hmps_downtime.log"
%NSSM% set HMPS_DowntimeTracker AppStderr "%INSTALL_DIR%\logs\hmps_downtime_err.log"
%NSSM% set HMPS_DowntimeTracker AppRotateFiles 1
%NSSM% set HMPS_DowntimeTracker AppRotateOnline 1
%NSSM% set HMPS_DowntimeTracker AppRotateBytes 10485760

if %errorlevel% neq 0 (
    echo ERROR: Failed to install HMPS_DowntimeTracker
    goto :error
)
echo    OK - HMPS_DowntimeTracker installed

:: ----------------------------------------------------------------------------
:: Create logs directory
:: ----------------------------------------------------------------------------
if not exist "%INSTALL_DIR%\logs" mkdir "%INSTALL_DIR%\logs"

:: ----------------------------------------------------------------------------
:: Start services
:: ----------------------------------------------------------------------------
echo.
echo Starting services...
%NSSM% start HMPS_Publisher
%NSSM% start HMPS_DowntimeTracker

echo.
echo ============================================================
echo  Installation complete.
echo  Check status:    nssm status HMPS_Publisher
echo                   nssm status HMPS_DowntimeTracker
echo  Downtime API:    http://localhost:8084/api/health
echo ============================================================
goto :eof

:error
echo.
echo Installation failed. Check NSSM is installed and script is run as Administrator.
exit /b 1
