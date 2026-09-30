@echo off
REM Start Operator Station Dashboard on Port 8089
REM This is the operator-facing UI for VP1/VP2 downtime tracking

echo.
echo ====================================
echo PCH01 OPERATOR STATION - Dashboard
echo ====================================
echo.
echo Starting dashboard on http://localhost:8089
echo.
echo Press Ctrl+C to stop the service.
echo.

cd /d "%~dp0"
dashboard.exe
pause
