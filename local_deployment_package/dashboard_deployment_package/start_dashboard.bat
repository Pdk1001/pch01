@echo off
REM PCH01 Dashboard Startup Script
REM Version: v8 (Production Page Removed)

echo ========================================
echo   PCH01 Dashboard Starting...
echo ========================================
echo.
echo Dashboard will be available at:
echo   Local:   http://localhost:8081
echo   Network: http://%COMPUTERNAME%:8081
echo.
echo Press Ctrl+C to stop the dashboard
echo ========================================
echo.

REM Check if port 8081 is already in use
netstat -ano | findstr ":8081" >nul
if %errorlevel% equ 0 (
    echo WARNING: Port 8081 is already in use!
    echo Another dashboard instance may be running.
    echo.
    pause
    exit /b 1
)

REM Start the dashboard
dashboard.exe

REM If dashboard exits with error
if %errorlevel% neq 0 (
    echo.
    echo ========================================
    echo   Dashboard stopped with error!
    echo   Check the error message above.
    echo ========================================
    echo.
    pause
)
