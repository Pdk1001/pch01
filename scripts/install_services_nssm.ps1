@'
# PCH01 Production Monitoring - NSSM Service Installation
# Requires NSSM (Non-Sucking Service Manager) to be installed

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "PCH01 Windows Services Installation (NSSM)" -ForegroundColor Cyan
Write-Host "========================================`n" -ForegroundColor Cyan

$isAdmin = ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
if (-not $isAdmin) {
    Write-Host "ERROR: This script must be run as Administrator" -ForegroundColor Red
    pause
    exit 1
}

$nssmPath = (Get-Command nssm.exe -ErrorAction SilentlyContinue).Source
if (-not $nssmPath) {
    Write-Host "ERROR: NSSM not found in PATH" -ForegroundColor Red
    pause
    exit 1
}

Write-Host "Using NSSM: $nssmPath`n" -ForegroundColor Green
$deployRoot = "C:\PCH01_Production"

$services = @(
    @{
        Name = "PCH01_PLCMonitor"
        DisplayName = "PCH01 PLC Monitor"
        Executable = "$deployRoot\plc_monitor\plc_monitor_production.exe"
        WorkingDir = "$deployRoot\plc_monitor"
        Arguments = "-config plc_data"
        StdoutLog = "$deployRoot\plc_monitor\logs\service_stdout.log"
        StderrLog = "$deployRoot\plc_monitor\logs\service_stderr.log"
    },
    @{
        Name = "PCH01_ProductionMonitor"
        DisplayName = "PCH01 Production Monitor"
        Executable = "$deployRoot\production_monitor\production_monitor_production.exe"
        WorkingDir = "$deployRoot\production_monitor"
        Arguments = "-nats nats://10.109.10.8:4222 -port 8082 -config `"$deployRoot\plc_monitor\plc_data\PCH01.csv`" -db production_v2.db -calendar-db production_calendar.db"
        StdoutLog = "$deployRoot\production_monitor\logs\service_stdout.log"
        StderrLog = "$deployRoot\production_monitor\logs\service_stderr.log"
    },
    @{
        Name = "PCH01_ReportingAPI"
        DisplayName = "PCH01 Reporting API"
        Executable = "$deployRoot\reporting_api\reporting_api_production.exe"
        WorkingDir = "$deployRoot\reporting_api"
        Arguments = "-port 8084 -calendar-db `"$deployRoot\production_monitor\production_calendar.db`" -downtime-db `"$deployRoot\downtime_tracker\data\downtime_tracker.db`" -template-path templates -export-path exports"
        StdoutLog = "$deployRoot\reporting_api\logs\service_stdout.log"
        StderrLog = "$deployRoot\reporting_api\logs\service_stderr.log"
    },
    @{
        Name = "PCH01_DowntimeTracker"
        DisplayName = "PCH01 Downtime Tracker"
        Executable = "$deployRoot\downtime_tracker\downtime_tracker_production.exe"
        WorkingDir = "$deployRoot\downtime_tracker"
        Arguments = "-nats nats://10.109.10.8:4222 -db data\downtime_tracker.db -config data"
        StdoutLog = "$deployRoot\downtime_tracker\logs\service_stdout.log"
        StderrLog = "$deployRoot\downtime_tracker\logs\service_stderr.log"
    }
)

Write-Host "Installing Windows Services using NSSM...`n" -ForegroundColor Green

foreach ($svc in $services) {
    Write-Host "Installing: $($svc.DisplayName)" -ForegroundColor Cyan
    
    $existing = Get-Service -Name $svc.Name -ErrorAction SilentlyContinue
    if ($existing) {
        Write-Host "  Removing existing service..." -ForegroundColor Yellow
        nssm stop $svc.Name | Out-Null
        Start-Sleep -Seconds 2
        nssm remove $svc.Name confirm | Out-Null
        Start-Sleep -Seconds 2
    }
    
    nssm install $svc.Name $svc.Executable $svc.Arguments | Out-Null
    nssm set $svc.Name AppDirectory $svc.WorkingDir | Out-Null
    nssm set $svc.Name DisplayName $svc.DisplayName | Out-Null
    nssm set $svc.Name Start SERVICE_AUTO_START | Out-Null
    nssm set $svc.Name AppStdout $svc.StdoutLog | Out-Null
    nssm set $svc.Name AppStderr $svc.StderrLog | Out-Null
    nssm set $svc.Name AppStdoutCreationDisposition 4 | Out-Null
    nssm set $svc.Name AppStderrCreationDisposition 4 | Out-Null
    nssm set $svc.Name AppThrottle 1500 | Out-Null
    nssm set $svc.Name AppExit Default Restart | Out-Null
    nssm set $svc.Name AppRestartDelay 5000 | Out-Null
    
    Write-Host "  Service installed" -ForegroundColor Green
    Write-Host ""
}

Write-Host "`nInstallation Complete!" -ForegroundColor Green
Write-Host "Run: .\start_services.ps1`n" -ForegroundColor Yellow
pause
'@ | Out-File -FilePath "C:\PCH01_Production\scripts\install_services_nssm.ps1" -Encoding UTF8 -Force

Write-Host "Script recreated. Now run it:" -ForegroundColor Green
.\install_services_nssm.ps1

Write-Host "Installing Windows Services using NSSM...`n" -ForegroundColor Green

foreach ($svc in $services) {
    Write-Host "Installing: $($svc.DisplayName)" -ForegroundColor Cyan
    
    # Check if service already exists
    $existing = Get-Service -Name $svc.Name -ErrorAction SilentlyContinue
    if ($existing) {
        Write-Host "  Service already exists - stopping and removing..." -ForegroundColor Yellow
        nssm stop $svc.Name | Out-Null
        Start-Sleep -Seconds 2
        nssm remove $svc.Name confirm | Out-Null
        Start-Sleep -Seconds 2
    }
    
    # Install service with NSSM
    nssm install $svc.Name $svc.Executable $svc.Arguments | Out-Null
    
    # Configure service parameters
    nssm set $svc.Name AppDirectory $svc.WorkingDir | Out-Null
    nssm set $svc.Name DisplayName $svc.DisplayName | Out-Null
    nssm set $svc.Name Description $svc.Description | Out-Null
    nssm set $svc.Name Start SERVICE_AUTO_START | Out-Null
    
    # Configure logging
    nssm set $svc.Name AppStdout $svc.StdoutLog | Out-Null
    nssm set $svc.Name AppStderr $svc.StderrLog | Out-Null
    nssm set $svc.Name AppStdoutCreationDisposition 4 | Out-Null  # Append
    nssm set $svc.Name AppStderrCreationDisposition 4 | Out-Null  # Append
    
    # Configure restart behavior
    nssm set $svc.Name AppThrottle 1500 | Out-Null  # Restart throttle (ms)
    nssm set $svc.Name AppExit Default Restart | Out-Null  # Restart on exit
    nssm set $svc.Name AppRestartDelay 5000 | Out-Null  # Restart delay (ms)
    
    Write-Host "  ✓ Service installed and configured" -ForegroundColor Green
    Write-Host ""
}

Write-Host "`n========================================" -ForegroundColor Cyan
Write-Host "Installation Complete!" -ForegroundColor Green
Write-Host "========================================`n" -ForegroundColor Cyan

Write-Host "Service startup order (automatic on boot):" -ForegroundColor Yellow
Write-Host "  1. PCH01_PLCMonitor" -ForegroundColor White
Write-Host "  2. PCH01_ProductionMonitor" -ForegroundColor White
Write-Host "  3. PCH01_ReportingAPI" -ForegroundColor White
Write-Host "  4. PCH01_DowntimeTracker" -ForegroundColor White

Write-Host "`nTo start services now, run:" -ForegroundColor Yellow
Write-Host "  .\start_services.ps1`n" -ForegroundColor White

Write-Host "To configure service dependencies (optional):" -ForegroundColor Yellow
Write-Host "  sc.exe config PCH01_ProductionMonitor depend= PCH01_PLCMonitor" -ForegroundColor White
Write-Host "  sc.exe config PCH01_DowntimeTracker depend= PCH01_PLCMonitor`n" -ForegroundColor White

Write-Host "To view service logs:" -ForegroundColor Yellow
Write-Host "  Get-Content C:\PCH01_Production\plc_monitor\logs\service_stdout.log -Tail 50" -ForegroundColor White
Write-Host ""

pause
