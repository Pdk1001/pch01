# Local Test Environment for Operator Dashboard
# This runs the dashboard locally and connects to the API on 10.109.10.11:8083

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "  Local Operator Dashboard Test" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

# Build the dashboard
Write-Host "Building dashboard..." -ForegroundColor Yellow
cd "$PSScriptRoot\..\..\source\operator_dashboard"
go build -o "$PSScriptRoot\test_dashboard.exe" .

if ($LASTEXITCODE -ne 0) {
    Write-Host "❌ Build failed" -ForegroundColor Red
    exit 1
}

Write-Host "✅ Build OK" -ForegroundColor Green
Write-Host ""

# Copy static files to static directory (exe looks for ./static relative to itself)
Write-Host "Copying static files..." -ForegroundColor Yellow
$staticDir = "$PSScriptRoot\static"
if (Test-Path $staticDir) {
    Remove-Item $staticDir -Recurse -Force
}
New-Item -ItemType Directory -Path $staticDir | Out-Null

Copy-Item -Path "$PSScriptRoot\..\..\source\dashboard\static\*" -Destination $staticDir -Recurse -Force

Write-Host "✅ Static files copied" -ForegroundColor Green
Write-Host ""

# Start the dashboard on port 8090
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Starting dashboard on http://localhost:8090" -ForegroundColor Green
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "API endpoint: http://10.109.10.11:8083/api" -ForegroundColor Yellow
Write-Host "Press Ctrl+C to stop" -ForegroundColor Gray
Write-Host ""

$env:PORT = "8090"
& "$PSScriptRoot\test_dashboard.exe"
