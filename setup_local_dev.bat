@echo off
REM PCH01 Local Development Environment Setup Script
REM Usage: .\setup_local_dev.bat

cd /d "%~dp0"

echo.
echo ========================================
echo PCH01 Local Development Setup
echo ========================================
echo.

REM Check Docker
echo Checking Docker installation...
docker --version >nul 2>&1
if %errorlevel% neq 0 (
    echo ERROR: Docker not found. Please install Docker Desktop.
    echo Download from: https://www.docker.com/products/docker-desktop
    exit /b 1
)
echo ✓ Docker found

REM Check Docker Compose
echo Checking Docker Compose...
docker-compose --version >nul 2>&1
if %errorlevel% neq 0 (
    echo ERROR: Docker Compose not found. Install Docker Desktop (includes Compose).
    exit /b 1
)
echo ✓ Docker Compose found

REM Start services
echo.
echo Starting Docker services (PostgreSQL, NATS, pgAdmin, NATS UI)...
docker-compose up -d

REM Wait for services to be healthy
echo Waiting for services to be healthy...
timeout /t 5

echo.
docker-compose ps

REM Build local binaries
echo.
echo Building unified_dashboard (local config)...
cd source\unified_dashboard
go build -o unified_dashboard_local.exe .
if %errorlevel% neq 0 (
    echo ERROR: Failed to build unified_dashboard
    cd ..\..\
    exit /b 1
)
cd ..\..\

echo ✓ unified_dashboard_local.exe built

echo.
echo Building gologix_publisher...
cd source\gologix_publisher
go build -o gologix_publisher.exe .
if %errorlevel% neq 0 (
    echo ERROR: Failed to build gologix_publisher
    cd ..\..\
    exit /b 1
)
cd ..\..\

echo ✓ gologix_publisher.exe built

echo.
echo ========================================
echo LOCAL DEVELOPMENT ENVIRONMENT READY
echo ========================================
echo.
echo Services running:
echo   PostgreSQL:     localhost:5432 (user: pch01_user, password: pch01_password)
echo   NATS:           localhost:4222
echo   pgAdmin:        http://localhost:5050 (admin@pch01.local / admin)
echo.
echo Next steps:
echo   1. Run unified_dashboard:
echo      cd source\unified_dashboard
echo      .\unified_dashboard_local.exe
echo.
echo   2. Open http://localhost:9000 in browser
echo.
echo   3. Test gologix_publisher:
echo      cd source\gologix_publisher
echo      .\gologix_publisher.exe -config config/filler820.json
echo.
echo To stop services:
echo   docker-compose down
echo.
echo To reset data (start fresh):
echo   docker-compose down -v
echo.
