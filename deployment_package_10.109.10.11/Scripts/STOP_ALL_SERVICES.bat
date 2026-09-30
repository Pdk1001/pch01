@echo off
REM Stop all PCH01 production monitoring services
REM Usage: STOP_ALL_SERVICES.bat

echo.
echo ============================================================================
echo Stopping all PCH01 Production Monitoring services...
echo ============================================================================
echo.

sc stop Filler820_EtherNetIP_Publisher
timeout /t 2 /nobreak
sc stop Filler820_Monitor
timeout /t 2 /nobreak
sc stop FillerRebuilt_EtherNetIP_Publisher
timeout /t 2 /nobreak
sc stop FillerRebuilt_Monitor
timeout /t 2 /nobreak
sc stop HMPS_EtherNetIP_Publisher

echo.
echo ============================================================================
echo Verifying service status...
echo ============================================================================
echo.

for %%S in (Filler820_EtherNetIP_Publisher Filler820_Monitor FillerRebuilt_EtherNetIP_Publisher FillerRebuilt_Monitor HMPS_EtherNetIP_Publisher) do (
    sc query %%S | find "STATE" | find "STOPPED" >nul
    if %errorlevel% equ 0 (
        echo ✅ %%S - STOPPED
    ) else (
        echo ⚠️  %%S - Check status
    )
)

echo.
echo ============================================================================
echo All services stopped.
echo ============================================================================
echo.
