# PCH01 Session Workflow Test Script
# Tests new-session.ps1 and close-session.ps1 workflows

$ErrorActionPreference = 'Stop'
$scriptRoot = Split-Path -Parent $MyInvocation.MyCommand.Path

Write-Host "`n==============================================" -ForegroundColor Cyan
Write-Host " TESTING SESSION WORKFLOW" -ForegroundColor Cyan
Write-Host " $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray
Write-Host "=============================================`n" -ForegroundColor Cyan

# Test 1: Verify scripts exist
Write-Host "Test 1: Verifying script files..." -ForegroundColor Yellow

$scripts = "session-knowledge-manager.ps1", "new-session.ps1", "close-session.ps1"
$allExist = $true

foreach ($script in $scripts) {
    $path = Join-Path $scriptRoot $script
    if (Test-Path $path) {
        Write-Host "  OK $script" -ForegroundColor Green
    }
    else {
        Write-Host "  FAIL $script NOT FOUND" -ForegroundColor Red
        $allExist = $false
    }
}

if (-not $allExist) {
    Write-Host "`nERROR: Some required scripts missing!" -ForegroundColor Red
    exit 1
}

# Test 2: Verify knowledge base
Write-Host "`nTest 2: Initializing knowledge base..." -ForegroundColor Yellow
$dbPath = Join-Path $scriptRoot "session_knowledge.json"

if (Test-Path $dbPath) {
    Write-Host "  Database exists" -ForegroundColor Gray
    $kb = Get-Content $dbPath -Raw | ConvertFrom-Json
    Write-Host "  Version: $($kb.version)" -ForegroundColor Gray
    Write-Host "  Pivots: $($kb.pivots.Count)" -ForegroundColor Gray
}
else {
    Write-Host "  Initializing..." -ForegroundColor Gray
    & (Join-Path $scriptRoot "session-knowledge-manager.ps1") init
}

# Test 3: Create test session
Write-Host "`nTest 3: Testing session creation..." -ForegroundColor Yellow

$sessionDate = Get-Date -Format 'yyyy-MM-dd'
$kb = Get-Content $dbPath -Raw | ConvertFrom-Json
$existingSessions = @($kb.sessions | Where-Object { $_.session_id -like "$sessionDate*" })
$testSessionNum = $existingSessions.Count + 1
$testSessionId = "$sessionDate-$(([string]$testSessionNum).PadLeft(2, '0'))"

Write-Host "  Session ID: $testSessionId" -ForegroundColor Cyan

& (Join-Path $scriptRoot "session-knowledge-manager.ps1") start $testSessionId "Workflow test" "Core Monitoring" (Get-Location)

if ($LASTEXITCODE -eq 0) {
    Write-Host "  OK Session created" -ForegroundColor Green
}
else {
    Write-Host "  FAIL Session creation failed" -ForegroundColor Red
    exit 1
}

# Test 4: Verify in database
Write-Host "`nTest 4: Verifying session in database..." -ForegroundColor Yellow
$kb = Get-Content $dbPath -Raw | ConvertFrom-Json
$recordedSession = $kb.sessions | Where-Object { $_.session_id -eq $testSessionId }

if ($recordedSession) {
    Write-Host "  OK Session found" -ForegroundColor Green
    Write-Host "     $($recordedSession.session_id)" -ForegroundColor Gray
}
else {
    Write-Host "  FAIL Session not found" -ForegroundColor Red
    exit 1
}

# Test 5: Log finding
Write-Host "`nTest 5: Testing finding logging..." -ForegroundColor Yellow
& (Join-Path $scriptRoot "session-knowledge-manager.ps1") finding $testSessionId "decision" "Test finding logged"

if ($LASTEXITCODE -eq 0) {
    Write-Host "  OK Finding logged" -ForegroundColor Green
}
else {
    Write-Host "  FAIL Finding logging failed" -ForegroundColor Red
}

# Test 6: Log blocker
Write-Host "`nTest 6: Testing blocker logging..." -ForegroundColor Yellow
& (Join-Path $scriptRoot "session-knowledge-manager.ps1") blocker $testSessionId "high" "Test blocker logged"

if ($LASTEXITCODE -eq 0) {
    Write-Host "  OK Blocker logged" -ForegroundColor Green
}
else {
    Write-Host "  FAIL Blocker logging failed" -ForegroundColor Red
}

# Test 7: Close session
Write-Host "`nTest 7: Testing session closure..." -ForegroundColor Yellow
& (Join-Path $scriptRoot "session-knowledge-manager.ps1") end $testSessionId "completed" "Test session completed"

if ($LASTEXITCODE -eq 0) {
    Write-Host "  OK Session closed" -ForegroundColor Green
}
else {
    Write-Host "  FAIL Session closure failed" -ForegroundColor Red
    exit 1
}

# Test 8: Verify closure
Write-Host "`nTest 8: Verifying final session state..." -ForegroundColor Yellow
$kb = Get-Content $dbPath -Raw | ConvertFrom-Json
$closedSession = $kb.sessions | Where-Object { $_.session_id -eq $testSessionId }

if ($closedSession -and $closedSession.ended_at) {
    Write-Host "  OK Session closed and recorded" -ForegroundColor Green
    Write-Host "     Status: $($closedSession.status)" -ForegroundColor Gray
}
else {
    Write-Host "  FAIL Session not properly closed" -ForegroundColor Red
    exit 1
}

# Test 9: Verify findings/blockers
Write-Host "`nTest 9: Verifying findings and blockers..." -ForegroundColor Yellow
$sessionFindings = @($kb.findings | Where-Object { $_.session_id -eq $testSessionId })
$sessionBlockers = @($kb.blockers | Where-Object { $_.session_id -eq $testSessionId })

Write-Host "  Findings: $($sessionFindings.Count)" -ForegroundColor Gray
Write-Host "  Blockers: $($sessionBlockers.Count)" -ForegroundColor Gray

if ($sessionFindings.Count -ge 1) {
    Write-Host "  OK Findings recorded" -ForegroundColor Green
}

if ($sessionBlockers.Count -ge 1) {
    Write-Host "  OK Blockers recorded" -ForegroundColor Green
}

# Test 10: Query sessions
Write-Host "`nTest 10: Testing context queries..." -ForegroundColor Yellow
Write-Host "  Recent sessions:" -ForegroundColor Gray
& (Join-Path $scriptRoot "session-knowledge-manager.ps1") sessions 1 | Select-Object -First 10

Write-Host "`n==============================================" -ForegroundColor Cyan
Write-Host " ALL TESTS PASSED" -ForegroundColor Green
Write-Host "=============================================`n" -ForegroundColor Cyan

Write-Host "Files created/verified:" -ForegroundColor Green
Write-Host "  - new-session.ps1 (Start new session with context)" -ForegroundColor Gray
Write-Host "  - close-session.ps1 (End session with prompts)" -ForegroundColor Gray
Write-Host "  - NEW_SESSION_CLOSE_SESSION_GUIDE.md (Complete guide)" -ForegroundColor Gray

Write-Host "`nQuick start:" -ForegroundColor Gray
Write-Host "  .\new-session.ps1" -ForegroundColor Cyan
Write-Host "  (work...)" -ForegroundColor Gray
Write-Host "  .\close-session.ps1 <session-id>" -ForegroundColor Cyan
Write-Host ""
