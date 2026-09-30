@echo off
REM Build script for EtherNet/IP publishers
REM Builds: Filler820, FillerRebuilt, HMPS

setlocal enabledelayedexpansion

set ROOT=d:\PCH01_Production\source

echo.
echo ============================================================================
echo Building EtherNet/IP Publishers (Direct PLC Reading)
echo ============================================================================
echo.

REM Build Filler820 Publisher
echo [1/3] Building Filler820 EtherNet/IP Publisher...
cd /d "%ROOT%\filler820_ethernetip_publisher"
if not exist go.mod (
    echo ERROR: go.mod not found in %CD%
    exit /b 1
)
REM Fetch the latest gologix
go get -u github.com/danomagnum/gologix@latest
if errorlevel 1 (
    echo WARNING: Failed to fetch latest gologix, trying with go mod tidy
)
go mod tidy
if errorlevel 1 (
    echo ERROR: go mod tidy failed for Filler820
    exit /b 1
)
go build -ldflags="-s -w" -o filler820_ethernetip_publisher.exe .
if errorlevel 1 (
    echo ERROR: Build failed for Filler820
    exit /b 1
)
echo [✓] Filler820 EtherNet/IP Publisher built successfully
echo.

REM Build FillerRebuilt Publisher
echo [2/3] Building FillerRebuilt EtherNet/IP Publisher...
cd /d "%ROOT%\filler_rebuilt_ethernetip_publisher"
if not exist go.mod (
    echo ERROR: go.mod not found in %CD%
    exit /b 1
)
go mod tidy
if errorlevel 1 (
    echo ERROR: go mod tidy failed for FillerRebuilt
    exit /b 1
)
go build -ldflags="-s -w" -o filler_rebuilt_ethernetip_publisher.exe .
if errorlevel 1 (
    echo ERROR: Build failed for FillerRebuilt
    exit /b 1
)
echo [✓] FillerRebuilt EtherNet/IP Publisher built successfully
echo.

REM Build HMPS Publisher
echo [3/3] Building HMPS EtherNet/IP Publisher...
cd /d "%ROOT%\hmps_ethernetip_publisher"
if not exist go.mod (
    echo ERROR: go.mod not found in %CD%
    exit /b 1
)
go mod tidy
if errorlevel 1 (
    echo ERROR: go mod tidy failed for HMPS
    exit /b 1
)
go build -ldflags="-s -w" -o hmps_ethernetip_publisher.exe .
if errorlevel 1 (
    echo ERROR: Build failed for HMPS
    exit /b 1
)
echo [✓] HMPS EtherNet/IP Publisher built successfully
echo.

echo ============================================================================
echo Build Complete!
echo ============================================================================
echo.
echo Executables created:
echo   - %ROOT%\filler820_ethernetip_publisher\filler820_ethernetip_publisher.exe
echo   - %ROOT%\filler_rebuilt_ethernetip_publisher\filler_rebuilt_ethernetip_publisher.exe
echo   - %ROOT%\hmps_ethernetip_publisher\hmps_ethernetip_publisher.exe
echo.
echo Next: Test locally by running each publisher with --nats and --tags flags
echo.
