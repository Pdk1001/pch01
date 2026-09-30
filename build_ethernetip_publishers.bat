@echo off
REM Build all three EtherNet/IP publishers

echo.
echo ===== Building Filler820 EtherNet/IP Publisher =====
cd d:\PCH01_Production\source\filler820_ethernetip_publisher
go mod tidy
go build -ldflags="-s -w" -o filler820_ethernetip_publisher.exe .
if errorlevel 1 (
    echo ERROR: Filler820 build failed
    exit /b 1
)
echo Build successful: filler820_ethernetip_publisher.exe

echo.
echo ===== Building FillerRebuilt EtherNet/IP Publisher =====
cd d:\PCH01_Production\source\filler_rebuilt_ethernetip_publisher
go mod tidy
go build -ldflags="-s -w" -o filler_rebuilt_ethernetip_publisher.exe .
if errorlevel 1 (
    echo ERROR: FillerRebuilt build failed
    exit /b 1
)
echo Build successful: filler_rebuilt_ethernetip_publisher.exe

echo.
echo ===== Building HMPS EtherNet/IP Publisher =====
cd d:\PCH01_Production\source\hmps_ethernetip_publisher
go mod tidy
go build -ldflags="-s -w" -o hmps_ethernetip_publisher.exe .
if errorlevel 1 (
    echo ERROR: HMPS build failed
    exit /b 1
)
echo Build successful: hmps_ethernetip_publisher.exe

echo.
echo ===== All builds completed successfully =====
echo.
echo Next steps:
echo 1. Verify PLCs are online and reachable
echo 2. Test publishers in order: Filler820, FillerRebuilt, HMPS
echo 3. Monitor NATS topics: plc.Filler820, plc.FillerRebuilt, plc.HMPS
echo.
