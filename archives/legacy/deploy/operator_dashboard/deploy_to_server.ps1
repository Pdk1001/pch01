# Deploy Updated Operator Dashboard to 10.109.10.11
# Run this script to deploy the new API polling version

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  Deploy Operator Dashboard (API Polling)" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# Source and destination
$sourcePath = "d:\PCH01_Production\deploy\operator_dashboard\package"
$destPath = "\\10.109.10.11\C$\Services\operator_dashboard"

Write-Host "Source: $sourcePath" -ForegroundColor Yellow
Write-Host "Destination: $destPath" -ForegroundColor Yellow
Write-Host ""

# Prompt for credentials
$cred = Get-Credential -Message "Enter credentials for 10.109.10.11"

if ($cred) {
    try {
        Write-Host "Mapping network path..." -ForegroundColor Gray
        New-PSDrive -Name "Deploy" -PSProvider FileSystem -Root $destPath -Credential $cred -ErrorAction Stop | Out-Null
        Write-Host "✅ Connected successfully" -ForegroundColor Green
        Write-Host ""
        
        Write-Host "Copying files..." -ForegroundColor Gray
        Copy-Item -Path "$sourcePath\*" -Destination "Deploy:\" -Recurse -Force
        Write-Host "✅ Files copied" -ForegroundColor Green
        Write-Host ""
        
        Remove-PSDrive -Name "Deploy" -ErrorAction SilentlyContinue
        
        Write-Host "========================================" -ForegroundColor Cyan
        Write-Host "  Deployment Complete!" -ForegroundColor Green
        Write-Host "========================================" -ForegroundColor Cyan
        Write-Host ""
        Write-Host "Next step: Restart the PCH01_OperatorDashboard service on 10.109.10.11" -ForegroundColor Yellow
        Write-Host ""
        Write-Host "Run this command on 10.109.10.11:" -ForegroundColor Yellow
        Write-Host "  Restart-Service PCH01_OperatorDashboard" -ForegroundColor White
        Write-Host ""
        
    } catch {
        Write-Host "❌ ERROR: $($_.Exception.Message)" -ForegroundColor Red
        Remove-PSDrive -Name "Deploy" -ErrorAction SilentlyContinue
        exit 1
    }
} else {
    Write-Host "❌ Credentials required. Deployment cancelled." -ForegroundColor Red
    exit 1
}
