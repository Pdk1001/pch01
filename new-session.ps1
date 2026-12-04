# PCH01 New Session Prompt - Load Context from Knowledge Base
# Automatically displays recent session summary and prompts to start a new session
# Usage: .\new-session.ps1 [-days 30] [-quiet]

param(
    [int]$Days = 30,
    [switch]$Quiet
)

$ErrorActionPreference = 'Stop'
$scriptRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$skbPath = Join-Path $scriptRoot "session-knowledge-manager.ps1"

if (-not (Test-Path $skbPath)) {
    Write-Host "ERROR: session-knowledge-manager.ps1 not found at $skbPath" -ForegroundColor Red
    exit 1
}

Write-Host "`n" -NoNewline
Write-Host "==============================================`n" -ForegroundColor Cyan
Write-Host " PCH01 PRODUCTION MONITORING - NEW SESSION" -ForegroundColor Cyan
Write-Host " $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray
Write-Host "`n==============================================`n" -ForegroundColor Cyan

# Load context from knowledge base
if (-not $Quiet) {
    Write-Host "Loading context from previous sessions (last $Days days)...`n" -ForegroundColor Yellow
    & $skbPath summary $Days 2>$null
}

# Prompt for session details
Write-Host "`n" -ForegroundColor Cyan
Write-Host "--- Start New Session ---" -ForegroundColor Cyan
Write-Host ""

$sessionDate = Get-Date -Format 'yyyy-MM-dd'
$defaultPivot = "Core Monitoring"

# Count existing sessions today to generate session number
$kb = Get-Content (Join-Path $scriptRoot "session_knowledge.json") -Raw | ConvertFrom-Json -ErrorAction SilentlyContinue
$todaySessions = @()
if ($kb) {
    $todaySessions = @($kb.sessions | Where-Object { $_.session_id -like "$sessionDate*" })
}
$sessionNum = $todaySessions.Count + 1
$sessionId = "$sessionDate-$(([string]$sessionNum).PadLeft(2, '0'))"

# Get user input
$objective = Read-Host "Session objective"
if ([string]::IsNullOrWhiteSpace($objective)) {
    Write-Host "Cancelled - no objective provided" -ForegroundColor Yellow
    exit 0
}

# Show available pivots
Write-Host "`nAvailable pivots:" -ForegroundColor Gray
$pivots = $kb.pivots | Where-Object { $_.status -eq "active" } | Select-Object -ExpandProperty name
$pivots | ForEach-Object { Write-Host "  - $_" -ForegroundColor Gray }

$pivot = Read-Host "Pivot (default: $defaultPivot)"
if ([string]::IsNullOrWhiteSpace($pivot)) {
    $pivot = $defaultPivot
}

$workspacePath = Get-Location
$workspaceInput = Read-Host "Workspace path (default: current) "
if (-not [string]::IsNullOrWhiteSpace($workspaceInput)) {
    $workspacePath = $workspaceInput
}

# Start the session
Write-Host "`nStarting session..." -ForegroundColor Yellow
& $skbPath start $sessionId $objective $pivot $workspacePath

if ($LASTEXITCODE -eq 0) {
    Write-Host "`nSession started successfully!" -ForegroundColor Green
    Write-Host "Session ID: $sessionId" -ForegroundColor Cyan
    Write-Host "Objective: $objective" -ForegroundColor Cyan
    Write-Host "Pivot: $pivot" -ForegroundColor Cyan
    Write-Host "`nTip: Use these commands during your session:" -ForegroundColor Gray
    Write-Host "  - Log a finding: .\session-knowledge-manager.ps1 finding $sessionId <type> <description>" -ForegroundColor Gray
    Write-Host "  - Log a blocker: .\session-knowledge-manager.ps1 blocker $sessionId <severity> <description>" -ForegroundColor Gray
    Write-Host "  - End session:   .\session-knowledge-manager.ps1 end $sessionId <status> <summary>" -ForegroundColor Gray
    Write-Host "  - Close session: .\close-session.ps1 $sessionId" -ForegroundColor Gray
    Write-Host "`n"
}
else {
    Write-Host "ERROR: Failed to start session" -ForegroundColor Red
    exit 1
}
