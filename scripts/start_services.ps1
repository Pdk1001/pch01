# PCH01 Production Monitoring - Start Windows Services
# Run this script as Administrator

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Starting PCH01 Windows Services" -ForegroundColor Cyan
Write-Host "========================================`n" -ForegroundColor Cyan

# Check if running as administrator
$isAdmin = ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
if (-not $isAdmin) {
    Write-Host "ERROR: This script must be run as Administrator" -ForegroundColor Red
    pause
    exit 1
}

$services = @("PCH01_PLCMonitor", "PCH01_ProductionMonitor", "PCH01_ReportingAPI", "PCH01_DowntimeTracker")

foreach ($svcName in $services) {
    Write-Host "Starting: $svcName" -ForegroundColor Cyan
    
    $svc = Get-Service -Name $svcName -ErrorAction SilentlyContinue
    if ($svc) {
        if ($svc.Status -eq 'Running') {
            Write-Host "  Already running" -ForegroundColor Yellow
        } else {
            Start-Service -Name $svcName -ErrorAction Stop
            Start-Sleep -Seconds 3
            $svc = Get-Service -Name $svcName
            if ($svc.Status -eq 'Running') {
                Write-Host "  ✓ Started" -ForegroundColor Green
            } else {
                Write-Host "  ✗ Failed to start" -ForegroundColor Red
            }
        }
    } else {
        Write-Host "  Service not found - run install_services.ps1 first" -ForegroundColor Red
    }
    Write-Host ""
}

Write-Host "`n========================================" -ForegroundColor Cyan
Write-Host "Service Status:" -ForegroundColor Cyan
Write-Host "========================================`n" -ForegroundColor Cyan

Get-Service -Name "PCH01_*" | Select-Object Name, Status, StartType | Format-Table -AutoSize

Write-Host "`nAPI Endpoints:" -ForegroundColor Yellow
Write-Host "  Production Monitor:  http://localhost:8082/api/health" -ForegroundColor White
Write-Host "  Reporting API:       http://localhost:8084/api/health" -ForegroundColor White
Write-Host "  Downtime Tracker:    http://localhost:8083/api/health" -ForegroundColor White
Write-Host ""

pause
