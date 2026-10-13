# Restart Operator Dashboard Service on 10.109.10.11
# Run this after deploying new files

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  Restart Operator Dashboard Service" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

$serverName = "10.109.10.11"
$serviceName = "PCH01_OperatorDashboard"

Write-Host "Server: $serverName" -ForegroundColor Yellow
Write-Host "Service: $serviceName" -ForegroundColor Yellow
Write-Host ""

# Prompt for credentials
$cred = Get-Credential -Message "Enter credentials for $serverName"

if ($cred) {
    try {
        Write-Host "Connecting to $serverName..." -ForegroundColor Gray
        
        # Get current service status
        $service = Get-Service -ComputerName $serverName -Name $serviceName -Credential $cred -ErrorAction Stop
        Write-Host "Current status: $($service.Status)" -ForegroundColor Yellow
        Write-Host ""
        
        # Restart service
        Write-Host "Restarting service..." -ForegroundColor Gray
        Restart-Service -InputObject $service -Force
        
        # Wait for service to start
        Start-Sleep -Seconds 2
        
        # Verify service is running
        $service = Get-Service -ComputerName $serverName -Name $serviceName -Credential $cred
        Write-Host "New status: $($service.Status)" -ForegroundColor Green
        Write-Host ""
        
        if ($service.Status -eq "Running") {
            Write-Host "========================================" -ForegroundColor Cyan
            Write-Host "  ✅ Service Restarted Successfully!" -ForegroundColor Green
            Write-Host "========================================" -ForegroundColor Cyan
            Write-Host ""
            Write-Host "Dashboard is now using API polling for Live Status" -ForegroundColor Green
            Write-Host "Test at: http://10.109.10.11:8089" -ForegroundColor Yellow
            Write-Host ""
        } else {
            Write-Host "⚠️ WARNING: Service status is $($service.Status)" -ForegroundColor Yellow
        }
        
    } catch {
        Write-Host "❌ ERROR: $($_.Exception.Message)" -ForegroundColor Red
        exit 1
    }
} else {
    Write-Host "❌ Credentials required. Operation cancelled." -ForegroundColor Red
    exit 1
}
