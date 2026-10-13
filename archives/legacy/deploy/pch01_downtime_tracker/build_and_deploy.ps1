#Requires -Version 5.1
<#
.SYNOPSIS
    Builds the PCH01 downtime tracker and prepares the deployment package for 10.109.10.11.
.DESCRIPTION
    This script runs on the dev machine. It:
      1. Builds downtime_tracker_pch01.exe from source/downtime_tracker.
      2. Copies the exe, config, and downtime_reasons.csv to a deployment folder.
    It does NOT copy files to the server — that is done separately.
.NOTES
    Run from d:\PCH01_Production
#>

[CmdletBinding()]
param(
    [string]$SourceDir = 'd:\PCH01_Production\source\downtime_tracker',
    [string]$OutputDir = 'd:\PCH01_Production\deploy\pch01_downtime_tracker\package',
    [string]$ConfigTemplate = 'd:\PCH01_Production\deploy\pch01_downtime_tracker\pch01_config.json'
)

$ErrorActionPreference = 'Stop'

Write-Host "Building PCH01 downtime tracker..." -ForegroundColor Cyan

# Build
Set-Location $SourceDir
go build -ldflags="-s -w" -o downtime_tracker_pch01.exe .
if (-not (Test-Path (Join-Path $SourceDir 'downtime_tracker_pch01.exe'))) {
    throw "Build failed: downtime_tracker_pch01.exe not found"
}
Write-Host "  Build OK" -ForegroundColor Green

# Prepare package
New-Item -ItemType Directory -Force -Path "$OutputDir\data" | Out-Null
New-Item -ItemType Directory -Force -Path "$OutputDir\logs" | Out-Null
New-Item -ItemType Directory -Force -Path "$OutputDir\config" | Out-Null

Copy-Item "$SourceDir\downtime_tracker_pch01.exe" "$OutputDir\" -Force
Copy-Item "$ConfigTemplate" "$OutputDir\config\pch01_config.json" -Force
Copy-Item "$SourceDir\data\downtime_reasons.csv" "$OutputDir\data\" -Force

Write-Host ""
Write-Host "Deployment package ready at: $OutputDir" -ForegroundColor Green
Write-Host ""
Write-Host "Next steps:" -ForegroundColor Yellow
Write-Host "  1. Update $OutputDir\config\pch01_config.json with the real PostgreSQL password." -ForegroundColor White
Write-Host "  2. Copy $OutputDir to \\10.109.10.11\d$\Services\pch01_downtime" -ForegroundColor White
Write-Host "  3. On 10.109.10.11, run install_service.ps1 as Administrator." -ForegroundColor White
