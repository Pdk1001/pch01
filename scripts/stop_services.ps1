# PCH01 Production Monitoring - Stop Windows Services
# Run this script as Administrator

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Stopping PCH01 Windows Services" -ForegroundColor Cyan
Write-Host "========================================`n" -ForegroundColor Cyan

# Check if running as administrator
$isAdmin = ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
if (-not $isAdmin) {
    Write-Host "ERROR: This script must be run as Administrator" -ForegroundColor Red
    pause
    exit 1
}

# Stop in reverse order
$services = @("PCH01_DowntimeTracker", "PCH01_ReportingAPI", "PCH01_ProductionMonitor", "PCH01_PLCMonitor")

foreach ($svcName in $services) {
    Write-Host "Stopping: $svcName" -ForegroundColor Cyan
    
    $svc = Get-Service -Name $svcName -ErrorAction SilentlyContinue
    if ($svc) {
        if ($svc.Status -eq 'Stopped') {
            Write-Host "  Already stopped" -ForegroundColor Yellow
        } else {
            Stop-Service -Name $svcName -Force -ErrorAction Stop
            Start-Sleep -Seconds 2
            $svc = Get-Service -Name $svcName
            if ($svc.Status -eq 'Stopped') {
                Write-Host "  ✓ Stopped" -ForegroundColor Green
            } else {
                Write-Host "  ✗ Failed to stop" -ForegroundColor Red
            }
        }
    } else {
        Write-Host "  Service not found" -ForegroundColor Red
    }
    Write-Host ""
}

Write-Host "`n========================================" -ForegroundColor Cyan
Write-Host "All services stopped" -ForegroundColor Green
Write-Host "========================================`n" -ForegroundColor Cyan

pause
