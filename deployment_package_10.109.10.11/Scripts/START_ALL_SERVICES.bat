@echo off
REM Start all PCH01 production monitoring services
REM Usage: START_ALL_SERVICES.bat

echo.
echo ============================================================================
echo Starting all PCH01 Production Monitoring services...
echo ============================================================================
echo.

sc start Filler820_EtherNetIP_Publisher
timeout /t 1 /nobreak
sc start Filler820_Monitor
timeout /t 1 /nobreak
sc start FillerRebuilt_EtherNetIP_Publisher
timeout /t 1 /nobreak
sc start FillerRebuilt_Monitor
timeout /t 1 /nobreak
sc start HMPS_EtherNetIP_Publisher

echo.
echo Waiting 5 seconds for services to stabilize...
timeout /t 5 /nobreak

echo.
echo ============================================================================
echo Verifying service status...
echo ============================================================================
echo.

for %%S in (Filler820_EtherNetIP_Publisher Filler820_Monitor FillerRebuilt_EtherNetIP_Publisher FillerRebuilt_Monitor HMPS_EtherNetIP_Publisher) do (
    sc query %%S | find "STATE" | find "RUNNING" >nul
    if %errorlevel% equ 0 (
        echo ✅ %%S - RUNNING
    ) else (
        echo ⚠️  %%S - Check status
    )
)

echo.
echo ============================================================================
echo Services started. Monitor dashboards at:
echo   http://10.109.10.11:8086  (Filler820)
echo   http://10.109.10.11:8087  (FillerRebuilt)
echo ============================================================================
echo.
