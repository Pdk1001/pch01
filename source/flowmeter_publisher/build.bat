@echo off
REM Build script for flowmeter_publisher
REM Created: 2026-10-20 08:18 SAST

setlocal enabledelayedexpansion

cd /d "%~dp0"

echo.
echo ╔════════════════════════════════════════════════════════════════════════╗
echo ║           Flowmeter Publisher Build Script                            ║
echo ╚════════════════════════════════════════════════════════════════════════╝
echo.

REM Check if Go is installed
where go >nul 2>nul
if %errorlevel% neq 0 (
    echo ERROR: Go is not installed or not in PATH
    echo Please install Go from https://golang.org/dl/
    exit /b 1
)

echo ✓ Go compiler found
echo.

REM Build the executable
echo Building flowmeter_publisher.exe...
go build -o flowmeter_publisher.exe main.go

if %errorlevel% neq 0 (
    echo ERROR: Build failed
    exit /b 1
)

echo ✓ Build successful!
echo.

echo ╔════════════════════════════════════════════════════════════════════════╗
echo ║                          Build Complete                               ║
echo ╚════════════════════════════════════════════════════════════════════════╝
echo.

echo To run the publisher:
echo.
echo   .\flowmeter_publisher.exe -config config\flowmeter.json
echo.
echo Optional flags:
echo   -endpoint <ip>           Override PLC endpoint
echo   -nats <url>              Override NATS broker URL
echo   -tags <file>             Override tags CSV file
echo   -topic <topic>           Override NATS topic
echo   -interval <duration>     Override poll interval (e.g., 10s)
echo.

echo Example with custom NATS broker:
echo   .\flowmeter_publisher.exe -nats nats://10.109.10.11:4222
echo.
