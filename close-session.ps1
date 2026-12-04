# PCH01 Close Session Prompt - Save Session Information to Knowledge Base
# Prompts user to document findings, blockers, and session completion details
# Usage: .\close-session.ps1 <SessionId> [-quiet]

param(
    [Parameter(Mandatory = $true)]
    [string]$SessionId,
    [switch]$Quiet
)

$ErrorActionPreference = 'Stop'
$scriptRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$skbPath = Join-Path $scriptRoot "session-knowledge-manager.ps1"
$dbPath = Join-Path $scriptRoot "session_knowledge.json"

if (-not (Test-Path $skbPath)) {
    Write-Host "ERROR: session-knowledge-manager.ps1 not found at $skbPath" -ForegroundColor Red
    exit 1
}

# Verify session exists
$kb = Get-Content $dbPath -Raw | ConvertFrom-Json
$session = $kb.sessions | Where-Object { $_.session_id -eq $SessionId } | Select-Object -First 1

if (-not $session) {
    Write-Host "ERROR: Session not found: $SessionId" -ForegroundColor Red
    Write-Host "Available sessions:" -ForegroundColor Gray
    $kb.sessions | Sort-Object -Property started_at -Descending | Select-Object -First 5 | ForEach-Object {
        $duration = if ($_.ended_at) { 
            $start = [datetime]::ParseExact($_.started_at, 'yyyy-MM-dd HH:mm:ss', $null)
            $end = [datetime]::ParseExact($_.ended_at, 'yyyy-MM-dd HH:mm:ss', $null)
            ($end - $start).TotalMinutes.ToString("N0") + " min"
        } else {
            "in progress"
        }
        Write-Host "  $($_.session_id) - $($_.objective) [$duration]" -ForegroundColor Gray
    }
    exit 1
}

Write-Host "`n" -NoNewline
Write-Host "==============================================`n" -ForegroundColor Cyan
Write-Host " PCH01 SESSION CLOSEOUT" -ForegroundColor Cyan
Write-Host " $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray
Write-Host "`n==============================================`n" -ForegroundColor Cyan

Write-Host "Session: $SessionId" -ForegroundColor Cyan
Write-Host "Objective: $($session.objective)" -ForegroundColor Cyan
Write-Host "Pivot: $($session.pivot_name)" -ForegroundColor Cyan
Write-Host "Started: $($session.started_at)" -ForegroundColor Cyan
Write-Host ""

# Check for unsaved findings and blockers
$sessionFindings = @($kb.findings | Where-Object { $_.session_id -eq $SessionId })
$sessionBlockers = @($kb.blockers | Where-Object { $_.session_id -eq $SessionId })

Write-Host "Session Activity:" -ForegroundColor Gray
Write-Host "  Findings logged: $($sessionFindings.Count)" -ForegroundColor Gray
Write-Host "  Blockers logged: $($sessionBlockers.Count)" -ForegroundColor Gray
Write-Host ""

# Prompt for any final findings
Write-Host "--- Log Any Remaining Findings ---" -ForegroundColor Cyan
$addFinding = Read-Host "Add a finding before closing? (yes/no) [no]"

if ($addFinding -eq "yes" -or $addFinding -eq "y") {
    Write-Host "`nFinding types: decision, finding, success, failure, learning, insight" -ForegroundColor Gray
    $findingType = Read-Host "Finding type"
    $findingDesc = Read-Host "Finding description"
    
    if (-not [string]::IsNullOrWhiteSpace($findingType) -and -not [string]::IsNullOrWhiteSpace($findingDesc)) {
        & $skbPath finding $SessionId $findingType $findingDesc
    }
}

# Prompt for any remaining blockers
$addBlocker = Read-Host "`nAdd a blocker before closing? (yes/no) [no]"

if ($addBlocker -eq "yes" -or $addBlocker -eq "y") {
    Write-Host "`nBlocker severities: critical, high, medium, low" -ForegroundColor Gray
    $blockerSeverity = Read-Host "Blocker severity"
    $blockerDesc = Read-Host "Blocker description"
    
    if (-not [string]::IsNullOrWhiteSpace($blockerSeverity) -and -not [string]::IsNullOrWhiteSpace($blockerDesc)) {
        & $skbPath blocker $SessionId $blockerSeverity $blockerDesc
    }
}

# Session completion
Write-Host "`n--- Session Completion ---" -ForegroundColor Cyan

$completionStatus = Read-Host "Completion status (completed/partial/blocked/interrupted) [completed]"
if ([string]::IsNullOrWhiteSpace($completionStatus)) {
    $completionStatus = "completed"
}

$sessionSummary = Read-Host "Session summary (key achievements/learnings)"

if (-not [string]::IsNullOrWhiteSpace($sessionSummary)) {
    & $skbPath end $SessionId $completionStatus $sessionSummary
} else {
    # Minimal summary to close session
    $minSummary = "Session $completionStatus at $(Get-Date -Format 'HH:mm:ss')"
    & $skbPath end $SessionId $completionStatus $minSummary
}

# Report
Write-Host "`n" -ForegroundColor Cyan
Write-Host "Session closed and logged successfully!" -ForegroundColor Green
Write-Host ""

# Reload session to show final state
$kbFinal = Get-Content $dbPath -Raw | ConvertFrom-Json
$sessionFinal = $kbFinal.sessions | Where-Object { $_.session_id -eq $SessionId } | Select-Object -First 1

if ($sessionFinal) {
    $startTime = [datetime]::ParseExact($sessionFinal.started_at, 'yyyy-MM-dd HH:mm:ss', $null)
    $endTime = [datetime]::ParseExact($sessionFinal.ended_at, 'yyyy-MM-dd HH:mm:ss', $null)
    $duration = ($endTime - $startTime)
    
    Write-Host "Session Summary:" -ForegroundColor Cyan
    Write-Host "  ID:       $($sessionFinal.session_id)" -ForegroundColor Gray
    Write-Host "  Status:   $($sessionFinal.status)" -ForegroundColor Gray
    Write-Host "  Duration: $($duration.Hours)h $($duration.Minutes)m $($duration.Seconds)s" -ForegroundColor Gray
    Write-Host "  Summary:  $($sessionFinal.summary)" -ForegroundColor Gray
    
    # Count final findings/blockers for this session
    $finalFindings = @($kbFinal.findings | Where-Object { $_.session_id -eq $SessionId })
    $finalBlockers = @($kbFinal.blockers | Where-Object { $_.session_id -eq $SessionId })
    
    Write-Host "  Findings: $($finalFindings.Count)" -ForegroundColor Gray
    Write-Host "  Blockers: $($finalBlockers.Count)" -ForegroundColor Gray
}

Write-Host "`nNext session: .\new-session.ps1" -ForegroundColor Gray
Write-Host ""
