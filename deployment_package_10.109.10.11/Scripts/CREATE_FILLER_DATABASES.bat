@echo off
REM ============================================================================
REM PCH01 Production Monitoring - Create PostgreSQL Databases on 10.109.10.11
REM ============================================================================
REM
REM This script creates three PostgreSQL databases:
REM   - filler820_production
REM   - filler_rebuilt_production
REM   - hmps_production
REM
REM Run this on: 10.109.10.11 (as Administrator)
REM Requires: PostgreSQL 15 installed with psql.exe in PATH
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

echo.
echo ============================================================================
echo PCH01 Production Monitoring - PostgreSQL Database Creation
echo ============================================================================
echo.
echo This script will create three databases on localhost:5432:
echo   - filler820_production
echo   - filler_rebuilt_production
echo   - hmps_production
echo.
echo Prerequisites:
echo   - PostgreSQL 15 installed on this server
echo   - postgres superuser password ready (should be: wwAdmin)
echo   - pch01_dt user already created (password: pch01_2026)
echo.
echo Press any key to continue, or Ctrl+C to cancel...
pause >nul

REM Get the script directory
set SCRIPT_DIR=%~dp0
set SQL_FILE=%SCRIPT_DIR%create_filler_databases.sql

REM Verify SQL file exists
if not exist "%SQL_FILE%" (
    echo.
    echo ERROR: SQL script not found at:
    echo   %SQL_FILE%
    echo.
    pause
    exit /b 1
)

REM Set PostgreSQL path - check common installation locations
set PSQL_PATH=
if exist "C:\Program Files\PostgreSQL\15\bin\psql.exe" (
    set PSQL_PATH=C:\Program Files\PostgreSQL\15\bin\psql.exe
) else if exist "C:\Program Files\PostgreSQL\14\bin\psql.exe" (
    set PSQL_PATH=C:\Program Files\PostgreSQL\14\bin\psql.exe
)

REM If still not found, try PATH
if "!PSQL_PATH!"=="" (
    where psql.exe >nul 2>&1
    if %errorlevel% neq 0 (
        echo.
        echo ERROR: psql.exe not found
        echo Please ensure PostgreSQL 15 is installed at:
        echo   C:\Program Files\PostgreSQL\15\bin\psql.exe
        echo.
        pause
        exit /b 1
    )
    set PSQL_PATH=psql.exe
)

echo.
echo ============================================================================
echo Executing SQL script...
echo Using: !PSQL_PATH!
echo ============================================================================
echo.

REM Execute the SQL script
REM Note: psql will prompt for password if needed
"!PSQL_PATH!" -h localhost -U postgres -d postgres -f "%SQL_FILE%"

if %errorlevel% neq 0 (
    echo.
    echo ============================================================================
    echo ERROR: Database creation failed
    echo ============================================================================
    echo.
    echo Check the error messages above. Common issues:
    echo   - Incorrect postgres superuser password
    echo   - PostgreSQL service not running
    echo   - pch01_dt user does not exist
    echo.
    pause
    exit /b 1
)

echo.
echo ============================================================================
echo Database creation successful!
echo ============================================================================
echo.

REM Verify databases were created
echo Verifying database creation...
echo.

psql.exe -h localhost -U postgres -d postgres -c "SELECT datname, pg_size_pretty(pg_database_size(datname)) FROM pg_database WHERE datname IN ('filler820_production', 'filler_rebuilt_production', 'hmps_production') ORDER BY datname;"

echo.
echo ============================================================================
echo Next Steps
echo ============================================================================
echo.
echo 1. Verify the three databases appear above
echo.
echo 2. Monitor services will create tables automatically on first run:
echo    - Filler820_Monitor will create tables in filler820_production
echo    - FillerRebuilt_Monitor will create tables in filler_rebuilt_production
echo    - HMPS monitor (if deployed) will create tables in hmps_production
echo.
echo 3. Start the deployment services:
echo    C:\PCH01_Production\Scripts\INSTALL_ALL_SERVICES.bat
echo    C:\PCH01_Production\Scripts\START_ALL_SERVICES.bat
echo.
echo 4. Access dashboards:
echo    http://10.109.10.11:8086  (Filler820)
echo    http://10.109.10.11:8087  (FillerRebuilt)
echo.
echo ============================================================================
echo.

pause
