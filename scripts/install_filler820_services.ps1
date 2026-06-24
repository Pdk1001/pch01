# Filler 820 — NSSM Service Installation
# Installs two services on the Windows Server 2016 production server:
#   Filler820_Publisher  — reads OPC UA tags from PLC, publishes to NATS
#   Filler820_Monitor    — monitors NATS data, writes to PostgreSQL, serves dashboard
#
# Prerequisites (must be done manually before running this script):
#   1. Copy \\<dev-pc>\d$\PCH01_Production\source\filler820_publisher\filler820_publisher.exe
#        → D:\Services\filler820_publisher\filler820_publisher.exe
#      Copy config\tags.csv
#        → D:\Services\filler820_publisher\config\tags.csv
#
#   2. Copy \\<dev-pc>\d$\PCH01_Production\source\filler820_monitor\filler820_monitor.exe
#        → D:\Services\filler820_monitor\filler820_monitor.exe
#      Copy config\config.json, config\fault_codes.csv
#        → D:\Services\filler820_monitor\config\
#      Copy web\index.html
#        → D:\Services\filler820_monitor\web\index.html
#
#   3. Create the filler820_production database in PostgreSQL 15:
#        CREATE DATABASE filler820_production;
#        GRANT ALL ON DATABASE filler820_production TO postgres;
#      (The service will create the tables automatically on first start.)
#
#   4. Ensure NSSM is in the system PATH (nssm.exe).
#      Download from https://nssm.cc/download if needed.
#
# Run as Administrator on the production server.

param(
    [string]$ServiceRoot = "D:\Services"
)

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Filler 820 — NSSM Service Installation" -ForegroundColor Cyan
Write-Host "========================================`n" -ForegroundColor Cyan

# ── Admin check ───────────────────────────────────────────────────────────────

$isAdmin = ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
if (-not $isAdmin) {
    Write-Host "ERROR: Must be run as Administrator." -ForegroundColor Red
    pause; exit 1
}

# ── NSSM check ────────────────────────────────────────────────────────────────

$nssmPath = (Get-Command nssm.exe -ErrorAction SilentlyContinue).Source
if (-not $nssmPath) {
    Write-Host "ERROR: NSSM not found in PATH." -ForegroundColor Red
    Write-Host "Download from https://nssm.cc/download and add to PATH." -ForegroundColor Yellow
    pause; exit 1
}
Write-Host "NSSM: $nssmPath`n" -ForegroundColor Green

# ── Service definitions ───────────────────────────────────────────────────────

$services = @(
    @{
        Name        = "Filler820_Publisher"
        DisplayName = "Filler 820 OPC-UA Publisher"
        Description = "Reads OPC UA tags from Filler 820 CompactLogix 5300 (10.109.99.127) and publishes to NATS topic plc.Filler820"
        Executable  = "$ServiceRoot\filler820_publisher\filler820_publisher.exe"
        WorkingDir  = "$ServiceRoot\filler820_publisher"
        Arguments   = ""
        StdoutLog   = "$ServiceRoot\filler820_publisher\logs\service_stdout.log"
        StderrLog   = "$ServiceRoot\filler820_publisher\logs\service_stderr.log"
    },
    @{
        Name        = "Filler820_Monitor"
        DisplayName = "Filler 820 Production Monitor"
        Description = "Monitors NATS topic plc.Filler820, tracks shifts and downtime in PostgreSQL filler820_production DB, serves dashboard on port 8086"
        Executable  = "$ServiceRoot\filler820_monitor\filler820_monitor.exe"
        WorkingDir  = "$ServiceRoot\filler820_monitor"
        Arguments   = ""
        StdoutLog   = "$ServiceRoot\filler820_monitor\logs\service_stdout.log"
        StderrLog   = "$ServiceRoot\filler820_monitor\logs\service_stderr.log"
    }
)

# ── Verify exe files exist before installing ──────────────────────────────────

$abort = $false
foreach ($svc in $services) {
    if (-not (Test-Path $svc.Executable)) {
        Write-Host "ERROR: Executable not found: $($svc.Executable)" -ForegroundColor Red
        Write-Host "       Copy the .exe to the target directory first (see Prerequisites)." -ForegroundColor Yellow
        $abort = $true
    }
}
if ($abort) { pause; exit 1 }

# ── Install services ──────────────────────────────────────────────────────────

foreach ($svc in $services) {
    Write-Host "Installing: $($svc.DisplayName)" -ForegroundColor Cyan

    # Create log directory
    New-Item -ItemType Directory -Force -Path (Split-Path $svc.StdoutLog) | Out-Null

    # Remove existing service if present
    $existing = Get-Service -Name $svc.Name -ErrorAction SilentlyContinue
    if ($existing) {
        Write-Host "  Stopping and removing existing service..." -ForegroundColor Yellow
        nssm stop  $svc.Name | Out-Null
        Start-Sleep -Seconds 2
        nssm remove $svc.Name confirm | Out-Null
        Start-Sleep -Seconds 2
    }

    # Install
    if ($svc.Arguments -ne "") {
        nssm install $svc.Name $svc.Executable $svc.Arguments | Out-Null
    } else {
        nssm install $svc.Name $svc.Executable | Out-Null
    }

    # Configure
    nssm set $svc.Name AppDirectory  $svc.WorkingDir   | Out-Null
    nssm set $svc.Name DisplayName   $svc.DisplayName  | Out-Null
    nssm set $svc.Name Description   $svc.Description  | Out-Null
    nssm set $svc.Name Start         SERVICE_AUTO_START | Out-Null

    # Logging — append mode (4 = OPEN_ALWAYS)
    nssm set $svc.Name AppStdout     $svc.StdoutLog    | Out-Null
    nssm set $svc.Name AppStderr     $svc.StderrLog    | Out-Null
    nssm set $svc.Name AppStdoutCreationDisposition 4  | Out-Null
    nssm set $svc.Name AppStderrCreationDisposition 4  | Out-Null

    # Restart policy — restart after 5 s, throttle at 1.5 s
    nssm set $svc.Name AppThrottle      1500            | Out-Null
    nssm set $svc.Name AppExit          Default Restart | Out-Null
    nssm set $svc.Name AppRestartDelay  5000            | Out-Null

    Write-Host "  OK — $($svc.Name) installed" -ForegroundColor Green
    Write-Host ""
}

# ── Start services ────────────────────────────────────────────────────────────

Write-Host "Starting services..." -ForegroundColor Cyan
Write-Host "  Starting Filler820_Publisher first (publisher must be up before monitor)" -ForegroundColor Yellow

nssm start Filler820_Publisher | Out-Null
Start-Sleep -Seconds 3

nssm start Filler820_Monitor | Out-Null
Start-Sleep -Seconds 2

# ── Status check ──────────────────────────────────────────────────────────────

Write-Host ""
Write-Host "Service status:" -ForegroundColor Cyan
foreach ($svc in $services) {
    $s = Get-Service -Name $svc.Name -ErrorAction SilentlyContinue
    if ($s) {
        $color = if ($s.Status -eq 'Running') { 'Green' } else { 'Red' }
        Write-Host ("  {0,-30} {1}" -f $svc.Name, $s.Status) -ForegroundColor $color
    }
}

Write-Host ""
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Installation complete!" -ForegroundColor Green
Write-Host ""
Write-Host "Dashboard:  http://10.109.10.8:8086" -ForegroundColor Yellow
Write-Host "Health:     http://10.109.10.8:8086/health" -ForegroundColor Yellow
Write-Host "Shifts API: http://10.109.10.8:8086/api/filler820/shifts" -ForegroundColor Yellow
Write-Host ""
Write-Host "Logs:" -ForegroundColor Yellow
Write-Host "  $ServiceRoot\filler820_publisher\logs\service_stderr.log" -ForegroundColor White
Write-Host "  $ServiceRoot\filler820_monitor\logs\service_stderr.log" -ForegroundColor White
Write-Host ""
Write-Host "Shift reports are written to:" -ForegroundColor Yellow
Write-Host "  $ServiceRoot\filler820_monitor\reports\" -ForegroundColor White
Write-Host "========================================`n" -ForegroundColor Cyan
