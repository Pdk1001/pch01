@echo off
REM Phase 2 Test Script - Publisher + Subscriber
REM Created: 2026-10-20 08:46 SAST

setlocal enabledelayedexpansion

echo.
echo ╔════════════════════════════════════════════════════════════════════════╗
echo ║           Flowmeter Publisher - Phase 2 NATS Integration Test         ║
echo ╚════════════════════════════════════════════════════════════════════════╝
echo.

REM Verify Docker containers are running
echo Checking Docker containers...
docker ps --filter "name=pch01_nats" --format "table {{.Names}}\t{{.Status}}" | findstr pch01_nats >nul
if %errorlevel% neq 0 (
    echo ERROR: NATS Docker container not running
    echo Run: docker start pch01_nats_local
    exit /b 1
)
echo ✓ NATS Docker container is running

REM Build the publisher and subscriber
echo.
echo Building executables...
go build -o flowmeter_publisher.exe main.go
if %errorlevel% neq 0 (
    echo ERROR: Failed to build publisher
    exit /b 1
)
echo ✓ Publisher built

go build -o test_subscriber.exe test_subscriber.go
if %errorlevel% neq 0 (
    echo ERROR: Failed to build subscriber
    exit /b 1
)
echo ✓ Subscriber built

REM Start publisher in background
echo.
echo Starting publisher...
start "Publisher" /min /wait cmd /c ".\flowmeter_publisher.exe -config config\flowmeter.json -nats nats://localhost:4222 > publisher_output.log 2>&1"

REM Start subscriber in a new window
echo Starting subscriber (you will see this in a new window)...
start "Subscriber" cmd /k ".\test_subscriber.exe"

echo.
echo Phase 2 test in progress...
echo.
echo To stop:
echo  1. Press Ctrl+C in the Subscriber window
echo  2. Close the Subscriber window
echo.
