@echo off
title Filler 820 — Stop Services
color 0C

echo.
echo  Stopping Filler 820 services...
echo.

taskkill /FI "WINDOWTITLE eq Filler820 Publisher*" /T /F >nul 2>&1
taskkill /FI "WINDOWTITLE eq Filler820 Monitor*"   /T /F >nul 2>&1

REM Fallback: kill by exe name if window title didn't match
taskkill /IM filler820_publisher.exe /F >nul 2>&1
taskkill /IM filler820_monitor.exe   /F >nul 2>&1

echo  Done. All Filler 820 processes stopped.
echo.
pause
