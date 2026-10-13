@echo off
title Filler 820 — Startup
color 0A

echo.
echo  =========================================
echo   Filler 820 Production Monitor — Startup
echo  =========================================
echo.

REM --- Check both executables exist ---
if not exist "%~dp0filler820_publisher\filler820_publisher.exe" (
    echo  [ERROR] filler820_publisher.exe not found.
    pause
    exit /b 1
)
if not exist "%~dp0filler820_monitor\filler820_monitor.exe" (
    echo  [ERROR] filler820_monitor.exe not found.
    pause
    exit /b 1
)

echo  Starting Filler 820 Publisher...
start "Filler820 Publisher" cmd /k "cd /d %~dp0filler820_publisher && filler820_publisher.exe"

echo  Waiting 3 seconds for publisher to connect...
timeout /t 3 /nobreak >nul

echo  Starting Filler 820 Monitor...
start "Filler820 Monitor" cmd /k "cd /d %~dp0filler820_monitor && filler820_monitor.exe"

echo  Waiting 4 seconds for monitor to initialise...
timeout /t 4 /nobreak >nul

echo  Opening dashboard in browser...
start http://localhost:8086

echo.
echo  =========================================
echo   Both services are running.
echo   Dashboard: http://localhost:8086
echo.
echo   Close the Publisher and Monitor windows
echo   to stop the services.
echo  =========================================
echo.
pause
