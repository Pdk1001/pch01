@echo off
REM ============================================================================
REM PCH01 Deployment Package - Copy to Target Server
REM ============================================================================
REM
REM This script copies the deployment package from the development machine
REM to the target server (10.109.10.11)
REM
REM Usage: COPY_TO_TARGET.bat
REM ============================================================================

setlocal enabledelayedexpansion

echo.
echo ============================================================================
echo PCH01 Production Monitoring - Copy Package to 10.109.10.11
echo ============================================================================
echo.
echo This script will copy the deployment package to:
echo   \\10.109.10.11\C$\PCH01_Production
echo.
echo Prerequisites:
echo   - Target server 10.109.10.11 must be powered on
echo   - Target server must be reachable on network
echo   - You must have administrative access to target server
echo   - Network share C$ must be accessible
echo.
echo Press any key to continue, or Ctrl+C to cancel...
pause >nul

echo.
echo ============================================================================
echo Verifying network connectivity...
echo ============================================================================
echo.

REM Test connectivity to target server
ping -n 1 10.109.10.11 >nul 2>&1
if %errorlevel% neq 0 (
    echo ❌ ERROR: Cannot reach 10.109.10.11
    echo Please verify:
    echo   1. Target server is powered on
    echo   2. Network is connected
    echo   3. IP address is correct
    echo.
    pause
    exit /b 1
)

echo ✅ Target server 10.109.10.11 is reachable
echo.

REM Get package directory
set PACKAGE_DIR=%~dp0..

echo ============================================================================
echo Copying deployment package...
echo ============================================================================
echo.
echo Source: %PACKAGE_DIR%
echo Target: \\10.109.10.11\C$\PCH01_Production
echo.

REM Use robocopy for efficient file copying
robocopy "%PACKAGE_DIR%" "\\10.109.10.11\C$\PCH01_Production" /E /COPY:DAT /R:3 /W:5 /XD ".*" /XF "*.tmp" "*.log"

if %errorlevel% leq 1 (
    echo.
    echo ============================================================================
    echo ✅ Package copied successfully!
    echo ============================================================================
    echo.
    echo Next steps:
    echo   1. RDP to 10.109.10.11
    echo   2. Open Command Prompt as Administrator
    echo   3. Run: cd C:\PCH01_Production\Scripts
    echo   4. Run: INSTALL_ALL_SERVICES.bat
    echo.
    pause
    exit /b 0
) else (
    echo.
    echo ============================================================================
    echo ⚠️  Copy completed with warnings
    echo ============================================================================
    echo.
    echo Please verify the copy was successful before proceeding.
    echo.
    pause
    exit /b 1
)
