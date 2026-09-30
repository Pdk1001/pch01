@echo off
REM ============================================================================
REM PCH01 Production Monitoring - NSSM Service Installation
REM Target: Windows Server 2016 at 10.109.10.11
REM
REM This script installs all 5 EtherNet/IP Publisher and Monitor services
REM using NSSM (Non-Sucking Service Manager)
REM ============================================================================

setlocal enabledelayedexpansion

REM Verify running as Administrator
net session >nul 2>&1
if %errorlevel% neq 0 (
    echo.
    echo ERROR: This script requires Administrator privileges.
    echo Please run "Command Prompt as Administrator" and try again.
    echo.
    pause
    exit /b 1
)

REM Get the deployment directory (where this script is located)
set DEPLOY_DIR=%~dp0..
set SERVICES_DIR=%DEPLOY_DIR%\Services

REM Check if NSSM is installed
where nssm >nul 2>&1
if %errorlevel% neq 0 (
    echo.
    echo ERROR: NSSM not found in PATH
    echo Please install NSSM first:
    echo   1. Download from: https://nssm.cc/download
    echo   2. Extract to C:\Tools\nssm
    echo   3. Add C:\Tools\nssm to your System PATH
    echo   4. Reboot or restart cmd.exe
    echo.
    pause
    exit /b 1
)

echo.
echo ============================================================================
echo PCH01 Production Monitoring Service Installation
echo ============================================================================
echo.
echo Target Directory: %SERVICES_DIR%
echo.
echo This will install:
echo   1. Filler820_EtherNetIP_Publisher (reads PLC 10.109.99.127)
echo   2. Filler820_Monitor (writes to PostgreSQL, API port 8086)
echo   3. FillerRebuilt_EtherNetIP_Publisher (reads PLC 10.109.99.126)
echo   4. FillerRebuilt_Monitor (writes to PostgreSQL, API port 8087)
echo   5. HMPS_EtherNetIP_Publisher (reads PLC 192.168.1.113)
echo.
echo Press any key to continue, or Ctrl+C to cancel...
pause >nul

echo.
echo ============================================================================
echo Installing Services...
echo ============================================================================

REM Define service configurations
setlocal enabledelayedexpansion

REM Service 1: Filler820 Publisher
set SVC_NAME[1]=Filler820_EtherNetIP_Publisher
set SVC_EXE[1]=%SERVICES_DIR%\Filler820Publisher\filler820_ethernetip_publisher.exe
set SVC_ARGS[1]=
set SVC_DESC[1]=PCH01 Filler820 EtherNet/IP Publisher - Reads PLC tags, publishes to NATS

REM Service 2: Filler820 Monitor
set SVC_NAME[2]=Filler820_Monitor
set SVC_EXE[2]=%SERVICES_DIR%\Filler820Monitor\filler820_monitor.exe
set SVC_ARGS[2]=
set SVC_DESC[2]=PCH01 Filler820 Monitor - Consumes NATS messages, writes to PostgreSQL, API :8086

REM Service 3: FillerRebuilt Publisher
set SVC_NAME[3]=FillerRebuilt_EtherNetIP_Publisher
set SVC_EXE[3]=%SERVICES_DIR%\FillerRebuiltPublisher\filler_rebuilt_ethernetip_publisher.exe
set SVC_ARGS[3]=
set SVC_DESC[3]=PCH01 FillerRebuilt EtherNet/IP Publisher - Reads PLC tags, publishes to NATS

REM Service 4: FillerRebuilt Monitor
set SVC_NAME[4]=FillerRebuilt_Monitor
set SVC_EXE[4]=%SERVICES_DIR%\FillerRebuiltMonitor\filler_rebuilt_monitor.exe
set SVC_ARGS[4]=
set SVC_DESC[4]=PCH01 FillerRebuilt Monitor - Consumes NATS messages, writes to PostgreSQL, API :8087

REM Service 5: HMPS Publisher
set SVC_NAME[5]=HMPS_EtherNetIP_Publisher
set SVC_EXE[5]=%SERVICES_DIR%\HMPSPublisher\hmps_ethernetip_publisher.exe
set SVC_ARGS[5]=
set SVC_DESC[5]=PCH01 HMPS EtherNet/IP Publisher - Reads PLC tags, publishes to NATS

REM Install each service
for /L %%i in (1,1,5) do (
    call :InstallService !SVC_NAME[%%i]! !SVC_EXE[%%i]! !SVC_ARGS[%%i]! !SVC_DESC[%%i]!
)

echo.
echo ============================================================================
echo Service Installation Complete!
echo ============================================================================
echo.
echo Next steps:
echo   1. Verify NATS broker is running at 10.109.10.8:4222
echo   2. Verify PostgreSQL is running at localhost:5432 (.11)
echo   3. Start services manually or reboot server for automatic startup
echo.
echo To start services manually:
echo   sc start Filler820_EtherNetIP_Publisher
echo   sc start Filler820_Monitor
echo   sc start FillerRebuilt_EtherNetIP_Publisher
echo   sc start FillerRebuilt_Monitor
echo   sc start HMPS_EtherNetIP_Publisher
echo.
echo To view service status:
echo   sc query Filler820_EtherNetIP_Publisher
echo.
echo To access dashboards:
echo   http://10.109.10.11:8086  (Filler820)
echo   http://10.109.10.11:8087  (FillerRebuilt)
echo.
pause
exit /b 0

REM ============================================================================
REM SUBROUTINE: Install a single service
REM ============================================================================
:InstallService
setlocal

set NAME=%~1
set EXE=%~2
set ARGS=%~3
set DESC=%~4

REM Check if EXE exists
if not exist "%EXE%" (
    echo.
    echo ❌ ERROR: Service executable not found
    echo    Service: %NAME%
    echo    Path: %EXE%
    echo.
    exit /b 1
)

REM Check if service already exists
sc query "%NAME%" >nul 2>&1
if %errorlevel% equ 0 (
    echo [%%/5] Removing existing service: %NAME%
    nssm stop "%NAME%" >nul 2>&1
    nssm remove "%NAME%" confirm >nul 2>&1
)

REM Install service
echo [%%/5] Installing service: %NAME%
nssm install "%NAME%" "%EXE%" %ARGS%
if %errorlevel% neq 0 (
    echo ❌ FAILED to install %NAME%
    exit /b 1
)

REM Configure service
nssm set "%NAME%" Description "%DESC%"
nssm set "%NAME%" Start SERVICE_AUTO_START
nssm set "%NAME%" Type SERVICE_WIN32_OWN_PROCESS
nssm set "%NAME%" AppDirectory "%SERVICES_DIR%"
nssm set "%NAME%" AppPriority NORMAL_PRIORITY_CLASS

REM Set up logging
set LOG_DIR=%DEPLOY_DIR%\Logs
if not exist "%LOG_DIR%" mkdir "%LOG_DIR%"
nssm set "%NAME%" AppStdout "%LOG_DIR%\%NAME%.log"
nssm set "%NAME%" AppStderr "%LOG_DIR%\%NAME%.log"
nssm set "%NAME%" AppStdoutCreationDisposition 4
nssm set "%NAME%" AppStderrCreationDisposition 4

echo ✅ Installed: %NAME%

endlocal
exit /b 0
