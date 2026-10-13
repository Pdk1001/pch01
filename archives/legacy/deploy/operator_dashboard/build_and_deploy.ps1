#Requires -Version 5.1
<#
.SYNOPSIS
    Builds the operator dashboard static-file server and prepares deployment package.
.DESCRIPTION
    Run on dev machine. Copies operator_station.html + required CSS/JS assets.
.NOTES
    Operator station page must already exist at source/dashboard/static/operator_station.html
#>

[CmdletBinding()]
param(
    [string]$SourceDir = 'd:\PCH01_Production\source\operator_dashboard',
    [string]$DashboardStaticDir = 'd:\PCH01_Production\source\dashboard\static',
    [string]$OutputDir = 'd:\PCH01_Production\deploy\operator_dashboard\package'
)

$ErrorActionPreference = 'Stop'

Write-Host "Building operator dashboard..." -ForegroundColor Cyan

Set-Location $SourceDir
go build -ldflags="-s -w" -o operator_dashboard.exe .
if (-not (Test-Path (Join-Path $SourceDir 'operator_dashboard.exe'))) {
    throw "Build failed: operator_dashboard.exe not found"
}
Write-Host "  Build OK" -ForegroundColor Green

# Prepare package
New-Item -ItemType Directory -Force -Path "$OutputDir\static\css" | Out-Null
New-Item -ItemType Directory -Force -Path "$OutputDir\static\js"  | Out-Null
New-Item -ItemType Directory -Force -Path "$OutputDir\logs"        | Out-Null

Copy-Item "$SourceDir\operator_dashboard.exe" "$OutputDir\" -Force
Copy-Item "$DashboardStaticDir\operator_station.html" "$OutputDir\static\index.html" -Force
Copy-Item "$DashboardStaticDir\css\*" "$OutputDir\static\css\" -Recurse -Force
Copy-Item "$DashboardStaticDir\js\utils.js" "$OutputDir\static\js\" -Force
Copy-Item "$DashboardStaticDir\js\websocket.js" "$OutputDir\static\js\" -Force
Copy-Item "$DashboardStaticDir\js\production.js" "$OutputDir\static\js\" -Force
Copy-Item "$DashboardStaticDir\js\dashboard.js" "$OutputDir\static\js\" -Force
Copy-Item "$DashboardStaticDir\js\downtime.js" "$OutputDir\static\js\" -Force

Write-Host ""
Write-Host "Deployment package ready at: $OutputDir" -ForegroundColor Green
Write-Host ""
Write-Host "Next steps:" -ForegroundColor Yellow
Write-Host "  1. Copy $OutputDir to \\10.109.10.11\d$\Services\operator_dashboard" -ForegroundColor White
Write-Host "  2. On 10.109.10.11, run install_service.ps1 as Administrator." -ForegroundColor White
