#Requires -RunAsAdministrator
<#
.SYNOPSIS
    Installs and hardens PostgreSQL 15 on 10.109.10.11 for historical reporting.
.DESCRIPTION
    This script downloads the PostgreSQL 15 EDB installer, runs an unattended
    install, applies the project postgresql.conf and pg_hba.conf templates,
    restarts the service, and creates the initial historical database + users.
.NOTES
    Run on: 10.109.10.11
    Branch: feature/historical-reporting-server
#>

[CmdletBinding(SupportsShouldProcess = $true)]
param(
    [string]$InstallerUrl = 'https://get.enterprisedb.com/postgresql/postgresql-15.12-1-windows-x64.exe',
    [string]$InstallerPath = '',
    [string]$PgData = 'C:\Program Files\PostgreSQL\15\data',
    [string]$PlantSubnet = '10.109.10.0/24',
    [string]$ProductionServerIp = '10.109.10.8'
)

$ErrorActionPreference = 'Stop'

# Resolve installer path: default to the folder containing this script.
if ([string]::IsNullOrWhiteSpace($InstallerPath)) {
    $scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Definition
    $InstallerPath = Join-Path $scriptDir 'postgresql-15.12-1-windows-x64.exe'
}

# ---------------------------------------------------------------------------
# 1. Download installer (skip if already present for offline installs)
# ---------------------------------------------------------------------------
Write-Host 'STEP 1: PostgreSQL 15 installer...' -ForegroundColor Cyan
New-Item -ItemType Directory -Force -Path (Split-Path $InstallerPath) | Out-Null
if (Test-Path $InstallerPath) {
    Write-Host "  Using existing installer: $InstallerPath" -ForegroundColor Green
} else {
    Write-Host "  Downloading from $InstallerUrl ..." -ForegroundColor Yellow
    try {
        Invoke-WebRequest -Uri $InstallerUrl -OutFile $InstallerPath -UseBasicParsing
        Write-Host "  Download complete." -ForegroundColor Green
    } catch {
        Write-Host "  ERROR: Download failed: $_" -ForegroundColor Red
        Write-Host "  To install offline, place the EDB installer at:" -ForegroundColor Yellow
        Write-Host "    $InstallerPath" -ForegroundColor Yellow
        exit 1
    }
}

# ---------------------------------------------------------------------------
# 2. Prompt for passwords
# ---------------------------------------------------------------------------
Write-Host 'STEP 2: Collecting secure passwords...' -ForegroundColor Cyan
$postgresPassword = Read-Host -Prompt 'Enter password for postgres superuser' -AsSecureString
$reportingPassword = Read-Host -Prompt 'Enter password for reporting user' -AsSecureString
$replicatorPassword = Read-Host -Prompt 'Enter password for replicator user (future logical replication)' -AsSecureString

$plainPostgres = [Runtime.InteropServices.Marshal]::PtrToStringAuto([Runtime.InteropServices.Marshal]::SecureStringToBSTR($postgresPassword))
$plainReporting = [Runtime.InteropServices.Marshal]::PtrToStringAuto([Runtime.InteropServices.Marshal]::SecureStringToBSTR($reportingPassword))
$plainReplicator = [Runtime.InteropServices.Marshal]::PtrToStringAuto([Runtime.InteropServices.Marshal]::SecureStringToBSTR($replicatorPassword))

# ---------------------------------------------------------------------------
# 3. Run installer
# ---------------------------------------------------------------------------
Write-Host 'STEP 3: Installing PostgreSQL 15...' -ForegroundColor Cyan
$installArgs = @(
    '--mode unattended',
    '--unattendedmodeui minimal',
    '--superaccount postgres',
    "--superpassword `"$plainPostgres`"",
    '--serverport 5432',
    '--install_runtimes 0'
) -join ' '

if ($PSCmdlet.ShouldProcess($InstallerPath, 'Run PostgreSQL installer')) {
    Start-Process -FilePath $InstallerPath -ArgumentList $installArgs -Wait -NoNewWindow
}

# ---------------------------------------------------------------------------
# 4. Apply configuration templates
# ---------------------------------------------------------------------------
Write-Host 'STEP 4: Applying configuration templates...' -ForegroundColor Cyan
$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Definition
$templatePgConf = Join-Path $scriptDir 'postgresql.conf'
$templatePgHba = Join-Path $scriptDir 'pg_hba.conf'

if (-not (Test-Path $templatePgConf) -or -not (Test-Path $templatePgHba)) {
    throw 'Configuration templates postgresql.conf and pg_hba.conf must be in the same folder as this script.'
}

# Backup originals
Copy-Item "$PgData\postgresql.conf" "$PgData\postgresql.conf.original" -Force -ErrorAction SilentlyContinue
Copy-Item "$PgData\pg_hba.conf" "$PgData\pg_hba.conf.original" -Force -ErrorAction SilentlyContinue

# Copy templates
Copy-Item $templatePgConf "$PgData\postgresql.conf" -Force
Copy-Item $templatePgHba "$PgData\pg_hba.conf" -Force

# ---------------------------------------------------------------------------
# 5. Restart service
# ---------------------------------------------------------------------------
Write-Host 'STEP 5: Restarting PostgreSQL service...' -ForegroundColor Cyan
Restart-Service postgresql-x64-15

# ---------------------------------------------------------------------------
# 6. Create database and users
# ---------------------------------------------------------------------------
Write-Host 'STEP 6: Creating historical database and users...' -ForegroundColor Cyan
$env:PGPASSWORD = $plainPostgres
$psql = 'C:\Program Files\PostgreSQL\15\bin\psql.exe'

$sql = @"
CREATE DATABASE historical OWNER postgres ENCODING 'UTF8' LC_COLLATE 'English_United States.1252' LC_CTYPE 'English_United States.1252' TEMPLATE template0;
CREATE USER reporting WITH PASSWORD '$plainReporting' LOGIN;
GRANT CONNECT ON DATABASE historical TO reporting;
\c historical
CREATE SCHEMA IF NOT EXISTS reporting AUTHORIZATION postgres;
GRANT USAGE ON SCHEMA reporting TO reporting;
ALTER DEFAULT PRIVILEGES IN SCHEMA reporting GRANT SELECT ON TABLES TO reporting;
ALTER DEFAULT PRIVILEGES IN SCHEMA reporting GRANT SELECT ON SEQUENCES TO reporting;
CREATE USER replicator WITH PASSWORD '$plainReplicator' LOGIN REPLICATION;
"@

if ($PSCmdlet.ShouldProcess('historical database', 'Create database and users')) {
    $sql | & $psql -U postgres -h localhost -p 5432 -v ON_ERROR_STOP=1
}

# Clear env password
Remove-Item Env:\PGPASSWORD

# ---------------------------------------------------------------------------
# 7. Configure Windows Firewall
# ---------------------------------------------------------------------------
Write-Host 'STEP 7: Configuring Windows Firewall...' -ForegroundColor Cyan
$ruleName = 'PostgreSQL 15 - Plant Subnet Only'
$existing = Get-NetFirewallRule -DisplayName $ruleName -ErrorAction SilentlyContinue
if ($existing) {
    Remove-NetFirewallRule -DisplayName $ruleName
}

New-NetFirewallRule `
    -DisplayName $ruleName `
    -Direction Inbound `
    -Protocol TCP `
    -LocalPort 5432 `
    -RemoteAddress $PlantSubnet `
    -Action Allow `
    -Profile Any `
    -Group 'PostgreSQL' | Out-Null

# ---------------------------------------------------------------------------
# 8. Verify
# ---------------------------------------------------------------------------
Write-Host 'STEP 8: Verifying local connection...' -ForegroundColor Cyan
$env:PGPASSWORD = $plainReporting
& $psql -U reporting -h localhost -d historical -c 'SELECT version();'
Remove-Item Env:\PGPASSWORD

Write-Host 'Installation complete.' -ForegroundColor Green
Write-Host "Verify remote connectivity from $ProductionServerIp with: Test-NetConnection -ComputerName 10.109.10.11 -Port 5432"
