@echo off
REM Check status of all PCH01 production monitoring services
REM Usage: CHECK_SERVICE_STATUS.bat

echo.
echo ============================================================================
echo PCH01 Production Monitoring Service Status
echo ============================================================================
echo.
echo Time: %date% %time%
echo.

setlocal enabledelayedexpansion

set "services[1]=Filler820_EtherNetIP_Publisher"
set "services[2]=Filler820_Monitor"
set "services[3]=FillerRebuilt_EtherNetIP_Publisher"
set "services[4]=FillerRebuilt_Monitor"
set "services[5]=HMPS_EtherNetIP_Publisher"

set "ports[1]=EtherNet/IP - PLC 10.109.99.127"
set "ports[2]=API port :8086"
set "ports[3]=EtherNet/IP - PLC 10.109.99.126"
set "ports[4]=API port :8087"
set "ports[5]=EtherNet/IP - PLC 192.168.1.113"

for /L %%i in (1,1,5) do (
    sc query !services[%%i]! >nul 2>&1
    if !errorlevel! equ 0 (
        for /f "tokens=3" %%s in ('sc query !services[%%i]! ^| find "STATE"') do (
            if "%%s"=="RUNNING" (
                echo ✅ !services[%%i]!
                echo    Status: RUNNING  ^(!ports[%%i]!^)
            ) else (
                echo ⚠️  !services[%%i]!
                echo    Status: %%s
            )
        )
    ) else (
        echo ❌ !services[%%i]!
        echo    Status: NOT INSTALLED
    )
    echo.
)

echo ============================================================================
echo Dashboard Access
echo ============================================================================
echo   Filler820:   http://10.109.10.11:8086
echo   FillerRebuilt: http://10.109.10.11:8087
echo.
echo ============================================================================
echo Logs Location
echo ============================================================================
echo   C:\PCH01_Production\Logs\*.log
echo.
