# PCH01 Session Knowledge Base Manager
# Purpose: Initialize, query, and maintain the SQLite session knowledge database
# Created: 2026-11-02 07:04 SAST

param(
    [Parameter(ValueFromRemainingArguments=$true)]
    [string[]]$Arguments
)

$ErrorActionPreference = 'Stop'
$dbPath = "$PSScriptRoot\session_knowledge.db"
$schemaPath = "$PSScriptRoot\session_knowledge_schema.sql"

# Ensure sqlite3 is available
function Test-SQLite {
    try {
        $result = sqlite3 --version
        if ($LASTEXITCODE -ne 0) {
            throw "SQLite3 not found in PATH"
        }
        return $true
    } catch {
        Write-Error "ERROR: SQLite3 is not installed or not in PATH. Please install SQLite3."
        return $false
    }
}

function Initialize-Database {
    Write-Host "Initializing session knowledge database..." -ForegroundColor Cyan
    
    if (-not (Test-SQLite)) { exit 1 }
    
    if (Test-Path $dbPath) {
        Write-Host "Database already exists at $dbPath" -ForegroundColor Yellow
    } else {
        Write-Host "Creating new database..." -ForegroundColor Green
    }
    
    # Load and execute schema
    if (-not (Test-Path $schemaPath)) {
        Write-Error "Schema file not found: $schemaPath"
        exit 1
    }
    
    $schema = Get-Content $schemaPath -Raw
    $schema | sqlite3 $dbPath
    
    Write-Host "✓ Database initialized successfully" -ForegroundColor Green
    Write-Host "  Location: $dbPath" -ForegroundColor Gray
}

function Start-Session {
    param(
        [Parameter(Mandatory=$true)]
        [string]$SessionId,
        
        [Parameter(Mandatory=$true)]
        [string]$Objective,
        
        [string]$ActivePivot = "General",
        [string]$WorkspacePath = (Get-Location)
    )
    
    $startedAt = Get-Date -Format 'yyyy-MM-dd HH:mm:ss'
    $objEscaped = $Objective -replace """", """"""
    
    $query = @"
INSERT INTO sessions (session_id, started_at, objective, status, active_pivot, workspace_path)
VALUES ('$SessionId', '$startedAt', '$objEscaped', 'in_progress', '$ActivePivot', '$WorkspacePath');
SELECT 'Session started: ' || session_id || ' at ' || started_at as result FROM sessions WHERE session_id = '$SessionId';
"@
    
    $query | sqlite3 $dbPath
}

function End-Session {
    param(
        [Parameter(Mandatory=$true)]
        [string]$SessionId,
        
        [string]$Status = "completed",
        [string]$Summary
    )
    
    $endedAt = Get-Date -Format 'yyyy-MM-dd HH:mm:ss'
    $summaryStr = if ($Summary) { "'$($Summary -replace "'", "''")'" } else { "NULL" }
    
    $query = @"
UPDATE sessions 
SET ended_at = '$endedAt', status = '$Status', summary = $summaryStr
WHERE session_id = '$SessionId';
SELECT 'Session ended: ' || session_id || ' at ' || ended_at as result FROM sessions WHERE session_id = '$SessionId';
"@
    
    $query | sqlite3 $dbPath
}

function Add-Finding {
    param(
        [Parameter(Mandatory=$true)]
        [string]$SessionId,
        
        [Parameter(Mandatory=$true)]
        [string]$Title,
        
        [Parameter(Mandatory=$true)]
        [ValidateSet('decision', 'finding', 'blocker', 'success', 'failure', 'learning')]
        [string]$Category,
        
        [string]$Description,
        [string]$PivotName,
        [string]$Context,
        [string]$RelatedFiles
    )
    
    $timestamp = Get-Date -Format 'yyyy-MM-dd HH:mm:ss'
    $sessionQuery = "SELECT id FROM sessions WHERE session_id = '$SessionId' LIMIT 1"
    $sessionId = $($sessionQuery | sqlite3 $dbPath)
    
    if (-not $sessionId) {
        Write-Error "Session not found: $SessionId"
        return
    }
    
    $pivotId = if ($PivotName) {
        "SELECT id FROM pivots WHERE name = '$PivotName' LIMIT 1" | sqlite3 $dbPath
    } else {
        "NULL"
    }
    
    $descStr = if ($Description) { "'$($Description -replace "'", "''")'" } else { "NULL" }
    $contextStr = if ($Context) { "'$($Context -replace "'", "''")'" } else { "NULL" }
    $filesStr = if ($RelatedFiles) { "'$($RelatedFiles -replace "'", "''")'" } else { "NULL" }
    
    $query = @"
INSERT INTO findings (session_id, pivot_id, category, title, description, context, related_files, timestamp)
VALUES ($sessionId, $pivotId, '$Category', '$($Title -replace "'", "''")' , $descStr, $contextStr, $filesStr, '$timestamp');
SELECT 'Finding added: ' || '$Category' || ' - ' || '$Title' as result;
"@
    
    $query | sqlite3 $dbPath
}

function Add-Blocker {
    param(
        [Parameter(Mandatory=$true)]
        [string]$SessionId,
        
        [Parameter(Mandatory=$true)]
        [string]$Title,
        
        [Parameter(Mandatory=$true)]
        [ValidateSet('critical', 'high', 'medium', 'low')]
        [string]$Severity,
        
        [string]$Description,
        [string]$PivotName
    )
    
    $sessionId_num = "SELECT id FROM sessions WHERE session_id = '$SessionId' LIMIT 1" | sqlite3 $dbPath
    
    if (-not $sessionId_num) {
        Write-Error "Session not found: $SessionId"
        return
    }
    
    $pivotId = if ($PivotName) {
        "SELECT id FROM pivots WHERE name = '$PivotName' LIMIT 1" | sqlite3 $dbPath
    } else {
        "NULL"
    }
    
    $descStr = if ($Description) { "'$($Description -replace "'", "''")'" } else { "NULL" }
    
    $query = @"
INSERT INTO blockers (session_id, pivot_id, title, description, severity, status)
VALUES ($sessionId_num, $pivotId, '$($Title -replace "'", "''")' , $descStr, '$Severity', 'active');
SELECT 'Blocker added: [' || '$Severity' || '] ' || '$Title' as result;
"@
    
    $query | sqlite3 $dbPath
}

function Get-RecentFindings {
    param(
        [string]$PivotName,
        [int]$Days = 30
    )
    
    $whereClause = "WHERE f.timestamp >= datetime('now', '-$Days days')"
    if ($PivotName) {
        $whereClause += " AND p.name = '$PivotName'"
    }
    
    $query = @"
SELECT 
  datetime(f.timestamp) as 'When',
  p.name as 'Pivot',
  f.category as 'Type',
  f.title as 'Title',
  CASE WHEN f.is_resolved = 1 THEN 'RESOLVED' ELSE 'OPEN' END as 'Status'
FROM findings f
LEFT JOIN pivots p ON f.pivot_id = p.id
$whereClause
ORDER BY f.timestamp DESC;
"@
    
    Write-Host "`n📚 Recent Findings (Last $Days days):" -ForegroundColor Cyan
    $query | sqlite3 $dbPath
}

function Get-ActiveBlockers {
    param(
        [string]$PivotName
    )
    
    $whereClause = "WHERE b.status IN ('active', 'waiting')"
    if ($PivotName) {
        $whereClause += " AND p.name = '$PivotName'"
    }
    
    $query = @"
SELECT 
  b.severity as 'Severity',
  p.name as 'Pivot',
  b.title as 'Title',
  b.status as 'Status'
FROM blockers b
LEFT JOIN pivots p ON b.pivot_id = p.id
$whereClause
ORDER BY 
  CASE b.severity WHEN 'critical' THEN 1 WHEN 'high' THEN 2 WHEN 'medium' THEN 3 ELSE 4 END,
  b.created_at DESC;
"@
    
    Write-Host "`n🚧 Active Blockers:" -ForegroundColor Yellow
    $query | sqlite3 $dbPath
}

function Get-SessionSummary {
    param(
        [int]$Days = 30
    )
    
    $query = @"
SELECT 
  datetime(s.started_at) as 'Session Started',
  s.active_pivot as 'Pivot',
  s.objective as 'Objective',
  s.status as 'Status',
  CASE WHEN s.ended_at IS NOT NULL THEN datetime(s.ended_at) ELSE 'In Progress' END as 'Ended'
FROM sessions s
WHERE s.started_at >= datetime('now', '-$Days days')
ORDER BY s.started_at DESC;
"@
    
    Write-Host "`n📋 Recent Sessions (Last $Days days):" -ForegroundColor Cyan
    $query | sqlite3 $dbPath
}

function New-Pivot {
    param(
        [Parameter(Mandatory=$true)]
        [string]$Name,
        
        [string]$Description,
        [string]$Status = "active"
    )
    
    $startedAt = Get-Date -Format 'yyyy-MM-dd HH:mm:ss'
    $descStr = if ($Description) { "'$($Description -replace "'", "''")'" } else { "NULL" }
    
    $query = @"
INSERT INTO pivots (name, description, started_at, status)
VALUES ('$Name', $descStr, '$startedAt', '$Status');
SELECT 'Pivot created: ' || '$Name' as result;
"@
    
    $query | sqlite3 $dbPath
}

function Get-Pivots {
    $query = @"
SELECT 
  name as 'Pivot Name',
  status as 'Status',
  datetime(started_at) as 'Started',
  CASE WHEN ended_at IS NOT NULL THEN datetime(ended_at) ELSE 'Active' END as 'Ended'
FROM pivots
ORDER BY started_at DESC;
"@
    
    Write-Host "`n🎯 Project Pivots:" -ForegroundColor Cyan
    $query | sqlite3 $dbPath
}

function Show-SessionStartupSummary {
    param(
        [int]$Days = 30
    )
    
    Write-Host "`n$('='*80)" -ForegroundColor Cyan
    Write-Host "PCH01 SESSION KNOWLEDGE BASE — STARTUP SUMMARY" -ForegroundColor Cyan
    Write-Host "Last $Days days" -ForegroundColor Gray
    Write-Host "$('='*80)`n" -ForegroundColor Cyan
    
    Get-Pivots
    Get-SessionSummary -Days $Days
    Get-ActiveBlockers
    Get-RecentFindings -Days $Days
    
    Write-Host "`n$('='*80)`n" -ForegroundColor Cyan
}

# Command dispatcher
$command = $Arguments[0]

switch ($command) {
    'init' {
        Initialize-Database
    }
    'start' {
        if ($Arguments.Count -lt 3) {
            Write-Error "Usage: knowledge-base.ps1 start <sessionId> <objective> [pivot]"
            exit 1
        }
        Start-Session -SessionId $Arguments[1] -Objective $Arguments[2] -ActivePivot ($Arguments[3] ?? "General")
    }
    'end' {
        if ($Arguments.Count -lt 2) {
            Write-Error "Usage: knowledge-base.ps1 end <sessionId> [status] [summary]"
            exit 1
        }
        End-Session -SessionId $Arguments[1] -Status ($Arguments[2] ?? "completed") -Summary ($Arguments[3] ?? $null)
    }
    'finding' {
        if ($Arguments.Count -lt 4) {
            Write-Error "Usage: knowledge-base.ps1 finding <sessionId> <category> <title> [description]"
            exit 1
        }
        Add-Finding -SessionId $Arguments[1] -Category $Arguments[2] -Title $Arguments[3] -Description ($Arguments[4] ?? $null)
    }
    'blocker' {
        if ($Arguments.Count -lt 4) {
            Write-Error "Usage: knowledge-base.ps1 blocker <sessionId> <severity> <title> [description]"
            exit 1
        }
        Add-Blocker -SessionId $Arguments[1] -Severity $Arguments[2] -Title $Arguments[3] -Description ($Arguments[4] ?? $null)
    }
    'findings' {
        Get-RecentFindings -PivotName ($Arguments[1] ?? $null)
    }
    'blockers' {
        Get-ActiveBlockers -PivotName ($Arguments[1] ?? $null)
    }
    'sessions' {
        Get-SessionSummary -Days ($Arguments[1] -as [int] ?? 30)
    }
    'pivots' {
        Get-Pivots
    }
    'new-pivot' {
        if ($Arguments.Count -lt 2) {
            Write-Error "Usage: knowledge-base.ps1 new-pivot <name> [description]"
            exit 1
        }
        New-Pivot -Name $Arguments[1] -Description ($Arguments[2] ?? $null)
    }
    'summary' {
        Show-SessionStartupSummary -Days ($Arguments[1] -as [int] ?? 30)
    }
    default {
        Write-Host "PCH01 Session Knowledge Base Manager" -ForegroundColor Cyan
        Write-Host "Usage: knowledge-base.ps1 <command> [options]`n" -ForegroundColor Gray
        Write-Host "Commands:" -ForegroundColor Green
        Write-Host "  init                          Initialize the database"
        Write-Host "  start <id> <objective> [pv]   Start a session"
        Write-Host "  end <id> [status] [summary]   End a session"
        Write-Host "  finding <id> <cat> <title>    Log a finding/decision"
        Write-Host "  blocker <id> <sev> <title>    Log a blocker"
        Write-Host "  findings [pivot]              Show recent findings"
        Write-Host "  blockers [pivot]              Show active blockers"
        Write-Host "  sessions [days]               Show recent sessions (default: 30)"
        Write-Host "  pivots                        Show all project pivots"
        Write-Host "  new-pivot <name> [desc]       Create a new pivot"
        Write-Host "  summary [days]                Full startup summary (default: 30)"
    }
}
