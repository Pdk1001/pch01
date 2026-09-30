# Migration Status Check for 10.109.10.11
# Run this script inside an RDP session on 10.109.10.11 as Administrator

Write-Host "`n========================================" -ForegroundColor Cyan
Write-Host "10.109.10.11 Migration Status Check" -ForegroundColor Cyan
Write-Host "========================================`n" -ForegroundColor Cyan

# Part 2 - PostgreSQL
Write-Host "[Part 2] PostgreSQL Installation" -ForegroundColor Yellow
$pgService = Get-Service postgresql-x64-15 -ErrorAction SilentlyContinue
if ($pgService) {
    Write-Host "  PostgreSQL service: " -NoNewline
    if ($pgService.Status -eq 'Running') {
        Write-Host "RUNNING" -ForegroundColor Green
    } else {
        Write-Host "$($pgService.Status)" -ForegroundColor Yellow
    }
} else {
    Write-Host "  PostgreSQL service: NOT INSTALLED" -ForegroundColor Red
}

$pgPath = 'C:\Program Files\PostgreSQL\15'
Write-Host "  PostgreSQL files: " -NoNewline
if (Test-Path $pgPath) {
    Write-Host "INSTALLED at $pgPath" -ForegroundColor Green
} else {
    Write-Host "NOT FOUND" -ForegroundColor Red
}

# Part 3 - Database
Write-Host "`n[Part 3] pch01_downtime Database" -ForegroundColor Yellow
if (Test-Path 'C:\Program Files\PostgreSQL\15\bin\psql.exe') {
    Write-Host "  Testing database connection..." -NoNewline
    $env:PGPASSWORD = 'pch01_2026'  # Replace with actual password
    $dbTest = & 'C:\Program Files\PostgreSQL\15\bin\psql.exe' -U pch01_dt -h localhost -d pch01_downtime -c 'SELECT current_database(), current_user;' -t 2>$null
    Remove-Item Env:\PGPASSWORD -ErrorAction SilentlyContinue
    if ($LASTEXITCODE -eq 0) {
        Write-Host " CONNECTED" -ForegroundColor Green
        Write-Host "  Database check: $($dbTest.Trim())" -ForegroundColor Gray
    } else {
        Write-Host " FAILED (check password or database doesn't exist)" -ForegroundColor Red
    }
} else {
    Write-Host "  psql.exe not found - cannot test database" -ForegroundColor Red
}

# Part 4 - Downtime Tracker
Write-Host "`n[Part 4] PCH01 Downtime Tracker" -ForegroundColor Yellow
$dtPath = 'C:\Services\pch01_downtime'
Write-Host "  Service directory: " -NoNewline
if (Test-Path $dtPath) {
    Write-Host "EXISTS" -ForegroundColor Green
    $exePath = Join-Path $dtPath 'downtime_tracker_pch01.exe'
    Write-Host "  Executable: " -NoNewline
    if (Test-Path $exePath) {
        Write-Host "FOUND" -ForegroundColor Green
    } else {
        Write-Host "MISSING" -ForegroundColor Red
    }
} else {
    Write-Host "NOT CREATED" -ForegroundColor Red
}

$dtService = Get-Service PCH01_DowntimeTracker_v2 -ErrorAction SilentlyContinue
Write-Host "  NSSM Service: " -NoNewline
if ($dtService) {
    Write-Host "$($dtService.Status)" -ForegroundColor $(if ($dtService.Status -eq 'Running') { 'Green' } else { 'Yellow' })
} else {
    Write-Host "NOT INSTALLED" -ForegroundColor Red
}

# Test NATS connectivity
Write-Host "  NATS connectivity: " -NoNewline
$natsTest = Test-NetConnection -ComputerName 10.109.10.8 -Port 4222 -WarningAction SilentlyContinue
if ($natsTest.TcpTestSucceeded) {
    Write-Host "OK (10.109.10.8:4222 reachable)" -ForegroundColor Green
} else {
    Write-Host "FAILED (cannot reach 10.109.10.8:4222)" -ForegroundColor Red
}

# Part 5 - Operator Dashboard
Write-Host "`n[Part 5] Operator Dashboard" -ForegroundColor Yellow
$dashPath = 'C:\Services\operator_dashboard'
Write-Host "  Service directory: " -NoNewline
if (Test-Path $dashPath) {
    Write-Host "EXISTS" -ForegroundColor Green
    $exePath = Join-Path $dashPath 'operator_dashboard.exe'
    Write-Host "  Executable: " -NoNewline
    if (Test-Path $exePath) {
        Write-Host "FOUND" -ForegroundColor Green
    } else {
        Write-Host "MISSING" -ForegroundColor Red
    }
} else {
    Write-Host "NOT CREATED" -ForegroundColor Red
}

$dashService = Get-Service PCH01_OperatorDashboard -ErrorAction SilentlyContinue
Write-Host "  NSSM Service: " -NoNewline
if ($dashService) {
    Write-Host "$($dashService.Status)" -ForegroundColor $(if ($dashService.Status -eq 'Running') { 'Green' } else { 'Yellow' })
} else {
    Write-Host "NOT INSTALLED" -ForegroundColor Red
}

# API Tests
Write-Host "`n[Part 6] API Health Checks" -ForegroundColor Yellow
if ($dtService -and $dtService.Status -eq 'Running') {
    Write-Host "  Downtime Tracker API: " -NoNewline
    try {
        $response = Invoke-RestMethod http://localhost:8083/api/health -TimeoutSec 3
        Write-Host "RESPONDING" -ForegroundColor Green
    } catch {
        Write-Host "NOT RESPONDING" -ForegroundColor Red
    }
} else {
    Write-Host "  Downtime Tracker API: SERVICE NOT RUNNING" -ForegroundColor Gray
}

if ($dashService -and $dashService.Status -eq 'Running') {
    Write-Host "  Operator Dashboard: " -NoNewline
    try {
        $response = Invoke-WebRequest http://localhost:8089 -UseBasicParsing -TimeoutSec 3
        Write-Host "RESPONDING (HTTP $($response.StatusCode))" -ForegroundColor Green
    } catch {
        Write-Host "NOT RESPONDING" -ForegroundColor Red
    }
} else {
    Write-Host "  Operator Dashboard: SERVICE NOT RUNNING" -ForegroundColor Gray
}

Write-Host "`n========================================" -ForegroundColor Cyan
Write-Host "Status check complete" -ForegroundColor Cyan
Write-Host "========================================`n" -ForegroundColor Cyan
