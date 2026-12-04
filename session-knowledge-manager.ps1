# PCH01 Session Knowledge Base Manager - JSON-based (v2)
# Lightweight session knowledge retention without external dependencies
# Created: 2026-11-02 07:04 SAST

param(
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$Arguments
)

$ErrorActionPreference = 'Stop'
$dbPath = Join-Path $PSScriptRoot "session_knowledge.json"
$archivePath = Join-Path $PSScriptRoot "session_knowledge_archive"

if (-not (Test-Path $archivePath)) {
    New-Item -ItemType Directory -Path $archivePath -Force | Out-Null
}

function Initialize-Database {
    Write-Host "Initializing session knowledge database..." -ForegroundColor Cyan
    
    if (Test-Path $dbPath) {
        Write-Host "Database already exists. Backing up to archive..." -ForegroundColor Yellow
        $backupName = "session_knowledge_$(Get-Date -Format 'yyyy-MM-dd_HHmmss').json"
        Copy-Item $dbPath (Join-Path $archivePath $backupName)
    }
    
    $initialDb = @{
        version = "1.0.0"
        created = (Get-Date -Format 'yyyy-MM-dd HH:mm:ss')
        pivots = @()
        sessions = @()
        findings = @()
        blockers = @()
    } | ConvertTo-Json -Depth 10
    
    Set-Content -Path $dbPath -Value $initialDb -Force
    Write-Host "OK Database initialized" -ForegroundColor Green
    Write-Host "   Location: $dbPath" -ForegroundColor Gray
}

function Get-KnowledgeBase {
    if (-not (Test-Path $dbPath)) {
        Initialize-Database
    }
    Get-Content $dbPath -Raw | ConvertFrom-Json
}

function Save-KnowledgeBase {
    param([object]$Kb)
    $Kb | ConvertTo-Json -Depth 10 | Set-Content -Path $dbPath -Force
}

function New-Pivot {
    param(
        [Parameter(Mandatory = $true)]
        [string]$Name,
        [string]$Description,
        [string]$Status = "active"
    )
    
    $kb = Get-KnowledgeBase
    
    if ($kb.pivots | Where-Object { $_.name -eq $Name }) {
        Write-Host "Pivot already exists: $Name" -ForegroundColor Yellow
        return
    }
    
    $pivot = @{
        id = [guid]::NewGuid().ToString()
        name = $Name
        description = $Description
        status = $Status
        started_at = Get-Date -Format 'yyyy-MM-dd HH:mm:ss'
        ended_at = $null
        created_at = Get-Date -Format 'yyyy-MM-dd HH:mm:ss'
    }
    
    $kb.pivots += $pivot
    Save-KnowledgeBase $kb
    Write-Host "OK Pivot created: $Name" -ForegroundColor Green
}

function Start-SessionRecord {
    param(
        [Parameter(Mandatory = $true)]
        [string]$SessionId,
        [Parameter(Mandatory = $true)]
        [string]$Objective,
        [string]$PivotName = "General",
        [string]$WorkspacePath = (Get-Location)
    )
    
    $kb = Get-KnowledgeBase
    
    $pivot = $kb.pivots | Where-Object { $_.name -eq $PivotName } | Select-Object -First 1
    if (-not $pivot) {
        New-Pivot -Name $PivotName
        $kb = Get-KnowledgeBase
    }
    
    if ($kb.sessions | Where-Object { $_.session_id -eq $SessionId }) {
        Write-Host "Session already exists: $SessionId" -ForegroundColor Yellow
        return
    }
    
    $session = @{
        id = [guid]::NewGuid().ToString()
        session_id = $SessionId
        objective = $Objective
        status = "in_progress"
        pivot_name = $PivotName
        workspace_path = $WorkspacePath
        started_at = Get-Date -Format 'yyyy-MM-dd HH:mm:ss'
        ended_at = $null
        summary = $null
        created_at = Get-Date -Format 'yyyy-MM-dd HH:mm:ss'
    }
    
    $kb.sessions += $session
    Save-KnowledgeBase $kb
    Write-Host "OK Session started: $SessionId at $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Green
}

function End-SessionRecord {
    param(
        [Parameter(Mandatory = $true)]
        [string]$SessionId,
        [string]$Status = "completed",
        [string]$Summary
    )
    
    $kb = Get-KnowledgeBase
    $session = $kb.sessions | Where-Object { $_.session_id -eq $SessionId }
    
    if (-not $session) {
        Write-Host "Session not found: $SessionId" -ForegroundColor Red
        return
    }
    
    $session.status = $Status
    $session.ended_at = Get-Date -Format 'yyyy-MM-dd HH:mm:ss'
    if ($Summary) { $session.summary = $Summary }
    
    Save-KnowledgeBase $kb
    Write-Host "OK Session ended: $SessionId at $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Green
}

function Add-Finding {
    param(
        [Parameter(Mandatory = $true)]
        [string]$SessionId,
        [Parameter(Mandatory = $true)]
        [ValidateSet('decision', 'finding', 'blocker', 'success', 'failure', 'learning')]
        [string]$Category,
        [Parameter(Mandatory = $true)]
        [string]$Title,
        [string]$Description,
        [string]$PivotName,
        [string]$Context
    )
    
    $kb = Get-KnowledgeBase
    $session = $kb.sessions | Where-Object { $_.session_id -eq $SessionId }
    
    if (-not $session) {
        Write-Host "Session not found: $SessionId" -ForegroundColor Red
        return
    }
    
    $finding = @{
        id = [guid]::NewGuid().ToString()
        session_id = $SessionId
        pivot_name = $PivotName
        category = $Category
        title = $Title
        description = $Description
        context = $Context
        is_resolved = $false
        resolution_notes = $null
        timestamp = Get-Date -Format 'yyyy-MM-dd HH:mm:ss'
        created_at = Get-Date -Format 'yyyy-MM-dd HH:mm:ss'
    }
    
    $kb.findings += $finding
    Save-KnowledgeBase $kb
    Write-Host "OK Finding logged: [$Category] $Title" -ForegroundColor Green
}

function Add-Blocker {
    param(
        [Parameter(Mandatory = $true)]
        [string]$SessionId,
        [Parameter(Mandatory = $true)]
        [string]$Title,
        [Parameter(Mandatory = $true)]
        [ValidateSet('critical', 'high', 'medium', 'low')]
        [string]$Severity,
        [string]$Description,
        [string]$PivotName
    )
    
    $kb = Get-KnowledgeBase
    $session = $kb.sessions | Where-Object { $_.session_id -eq $SessionId }
    
    if (-not $session) {
        Write-Host "Session not found: $SessionId" -ForegroundColor Red
        return
    }
    
    $blocker = @{
        id = [guid]::NewGuid().ToString()
        session_id = $SessionId
        pivot_name = $PivotName
        title = $Title
        description = $Description
        severity = $Severity
        status = "active"
        blocked_until_date = $null
        resolution = $null
        resolved_at = $null
        created_at = Get-Date -Format 'yyyy-MM-dd HH:mm:ss'
    }
    
    $kb.blockers += $blocker
    Save-KnowledgeBase $kb
    Write-Host "OK Blocker logged: [$Severity] $Title" -ForegroundColor Green
}

function Get-Pivots {
    $kb = Get-KnowledgeBase
    Write-Host ""
    Write-Host "Project Pivots:" -ForegroundColor Cyan
    
    $pivots = @($kb.pivots) | Sort-Object started_at -Descending
    
    if ($pivots.Count -eq 0) {
        Write-Host "(No pivots yet)"
    } else {
        foreach ($pivot in $pivots) {
            $ended = if ($pivot.ended_at) { $pivot.ended_at } else { "Active" }
            Write-Host "  $($pivot.name) [$($pivot.status)] Started: $($pivot.started_at)"
        }
    }
}

function Get-RecentSessions {
    param([int]$Days = 30)
    
    $kb = Get-KnowledgeBase
    $cutoff = (Get-Date).AddDays(-$Days)
    
    Write-Host ""
    Write-Host "Recent Sessions (Last $Days days):" -ForegroundColor Cyan
    
    $sessions = @($kb.sessions) | Where-Object { [datetime]$_.started_at -ge $cutoff } | Sort-Object started_at -Descending
    
    if ($sessions.Count -eq 0) {
        Write-Host "(No sessions in this period)"
    } else {
        foreach ($s in $sessions) {
            $endStr = if ($s.ended_at) { "ended" } else { "in progress" }
            Write-Host "  $($s.started_at) | Pivot: $($s.pivot_name) | Status: $($s.status) ($endStr)"
            Write-Host "    Objective: $($s.objective)"
        }
    }
}

function Get-RecentFindings {
    param(
        [int]$Days = 30,
        [string]$PivotName
    )
    
    $kb = Get-KnowledgeBase
    $cutoff = (Get-Date).AddDays(-$Days)
    
    $findings = @($kb.findings) | Where-Object { [datetime]$_.timestamp -ge $cutoff }
    if ($PivotName) {
        $findings = $findings | Where-Object { $_.pivot_name -eq $PivotName }
    }
    $findings = $findings | Sort-Object timestamp -Descending
    
    Write-Host ""
    Write-Host "Recent Findings (Last $Days days):" -ForegroundColor Cyan
    
    if ($findings.Count -eq 0) {
        Write-Host "(No findings in this period)"
    } else {
        foreach ($f in $findings) {
            $status = if ($f.is_resolved) { "RESOLVED" } else { "OPEN" }
            Write-Host "  $($f.timestamp) | [$($f.category)] $($f.title) [$status]"
            if ($f.description) {
                Write-Host "    $($f.description)"
            }
        }
    }
}

function Get-ActiveBlockers {
    param([string]$PivotName)
    
    $kb = Get-KnowledgeBase
    
    $blockers = @($kb.blockers) | Where-Object { $_.status -in ('active', 'waiting') }
    if ($PivotName) {
        $blockers = $blockers | Where-Object { $_.pivot_name -eq $PivotName }
    }
    
    $severityOrder = @{ 'critical' = 0; 'high' = 1; 'medium' = 2; 'low' = 3 }
    $blockers = $blockers | Sort-Object { $severityOrder[$_.severity] }, created_at -Descending
    
    Write-Host ""
    Write-Host "Active Blockers:" -ForegroundColor Yellow
    
    if ($blockers.Count -eq 0) {
        Write-Host "(No active blockers)"
    } else {
        foreach ($b in $blockers) {
            Write-Host "  [$($b.severity.ToUpper())] $($b.title)"
            if ($b.description) {
                Write-Host "    $($b.description)"
            }
        }
    }
}

function Show-StartupSummary {
    param([int]$Days = 30)
    
    Write-Host ""
    Write-Host "============================================================================" -ForegroundColor Cyan
    Write-Host "PCH01 SESSION KNOWLEDGE BASE - STARTUP SUMMARY" -ForegroundColor Cyan
    Write-Host "Last $Days days | $(Get-Date -Format 'yyyy-MM-dd HH:mm:ss')" -ForegroundColor Gray
    Write-Host "============================================================================" -ForegroundColor Cyan
    
    Get-Pivots
    Get-RecentSessions -Days $Days
    Get-ActiveBlockers
    Get-RecentFindings -Days $Days
    
    Write-Host ""
    Write-Host "============================================================================" -ForegroundColor Cyan
    Write-Host ""
}

# Command dispatcher
$command = if ($Arguments.Count -gt 0) { $Arguments[0] } else { $null }

switch ($command) {
    'init' {
        Initialize-Database
    }
    'start' {
        if ($Arguments.Count -lt 3) {
            Write-Host "ERROR: Usage: session-knowledge-manager.ps1 start [sessionId] [objective] [pivot]" -ForegroundColor Red
            exit 1
        }
        $pivot = if ($Arguments[3]) { $Arguments[3] } else { "General" }
        Start-SessionRecord -SessionId $Arguments[1] -Objective $Arguments[2] -PivotName $pivot
    }
    'end' {
        if ($Arguments.Count -lt 2) {
            Write-Host "ERROR: Usage: session-knowledge-manager.ps1 end [sessionId] [status] [summary]" -ForegroundColor Red
            exit 1
        }
        $status = if ($Arguments[2]) { $Arguments[2] } else { "completed" }
        $summary = if ($Arguments[3]) { $Arguments[3] } else { $null }
        End-SessionRecord -SessionId $Arguments[1] -Status $status -Summary $summary
    }
    'finding' {
        if ($Arguments.Count -lt 4) {
            Write-Host "ERROR: Usage: session-knowledge-manager.ps1 finding [sessionId] [category] [title] [description]" -ForegroundColor Red
            exit 1
        }
        $desc = if ($Arguments[4]) { $Arguments[4] } else { $null }
        Add-Finding -SessionId $Arguments[1] -Category $Arguments[2] -Title $Arguments[3] -Description $desc
    }
    'blocker' {
        if ($Arguments.Count -lt 4) {
            Write-Host "ERROR: Usage: session-knowledge-manager.ps1 blocker [sessionId] [severity] [title] [description]" -ForegroundColor Red
            exit 1
        }
        $desc = if ($Arguments[4]) { $Arguments[4] } else { $null }
        Add-Blocker -SessionId $Arguments[1] -Severity $Arguments[2] -Title $Arguments[3] -Description $desc
    }
    'pivot' {
        if ($Arguments.Count -lt 2) {
            Write-Host "ERROR: Usage: session-knowledge-manager.ps1 pivot [name] [description]" -ForegroundColor Red
            exit 1
        }
        $desc = if ($Arguments[2]) { $Arguments[2] } else { $null }
        New-Pivot -Name $Arguments[1] -Description $desc
    }
    'findings' {
        $days = if ($Arguments[1] -as [int]) { $Arguments[1] -as [int] } else { 30 }
        $pivot = if ($Arguments[2]) { $Arguments[2] } else { $null }
        Get-RecentFindings -Days $days -PivotName $pivot
    }
    'blockers' {
        $pivot = if ($Arguments[1]) { $Arguments[1] } else { $null }
        Get-ActiveBlockers -PivotName $pivot
    }
    'sessions' {
        $days = if ($Arguments[1] -as [int]) { $Arguments[1] -as [int] } else { 30 }
        Get-RecentSessions -Days $days
    }
    'pivots' {
        Get-Pivots
    }
    'summary' {
        $days = if ($Arguments[1] -as [int]) { $Arguments[1] -as [int] } else { 30 }
        Show-StartupSummary -Days $days
    }
    default {
        Write-Host "PCH01 Session Knowledge Base Manager v2" -ForegroundColor Cyan
        Write-Host "Lightweight JSON-based session retention system" -ForegroundColor Gray
        Write-Host ""
        Write-Host "Usage: session-knowledge-manager.ps1 [command] [options]" -ForegroundColor Gray
        Write-Host ""
        Write-Host "Commands:" -ForegroundColor Green
        Write-Host "  init                          Initialize the database"
        Write-Host "  start [id] [obj] [pv]         Start a session"
        Write-Host "  end [id] [status] [summary]   End a session"
        Write-Host "  finding [id] [cat] [title]    Log a finding/decision"
        Write-Host "  blocker [id] [sev] [title]    Log a blocker"
        Write-Host "  pivot [name] [desc]           Create a new pivot"
        Write-Host "  findings [days] [pivot]       Show recent findings"
        Write-Host "  blockers [pivot]              Show active blockers"
        Write-Host "  sessions [days]               Show recent sessions"
        Write-Host "  pivots                        Show all pivots"
        Write-Host "  summary [days]                Full startup summary (default: 30)" -ForegroundColor Gray
        Write-Host ""
        Write-Host "Examples:" -ForegroundColor Green
        Write-Host "  .\session-knowledge-manager.ps1 init"
        Write-Host "  .\session-knowledge-manager.ps1 start my-session 'Implement off-site dashboard' 'Off-site Dashboard'"
        Write-Host "  .\session-knowledge-manager.ps1 finding my-session decision 'Use Go for relay'"
        Write-Host "  .\session-knowledge-manager.ps1 summary 30" -ForegroundColor Gray
    }
}
