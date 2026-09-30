#Requires -RunAsAdministrator
<#
.SYNOPSIS
    Installs the PCH01 downtime tracker as an NSSM Windows service on 10.109.10.11.
.DESCRIPTION
    Run this script as Administrator on 10.109.10.11 after copying the deployment
    package to C:\Services\pch01_downtime.
.NOTES
    Requires NSSM (https://nssm.cc) on PATH.
#>

[CmdletBinding()]
param(
    [string]$ServiceName = 'PCH01_DowntimeTracker_v2',
    [string]$InstallDir = 'C:\Services\pch01_downtime',
    [string]$Executable = 'downtime_tracker_pch01.exe',
    [string]$ConfigFile = 'config\pch01_config.json'
)

$ErrorActionPreference = 'Stop'

# Verify admin
$isAdmin = ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
if (-not $isAdmin) {
    Write-Host 'ERROR: Run as Administrator' -ForegroundColor Red
    exit 1
}

# Verify NSSM
$nssm = (Get-Command nssm.exe -ErrorAction SilentlyContinue).Source
if (-not $nssm) {
    Write-Host 'ERROR: nssm.exe not found on PATH' -ForegroundColor Red
    Write-Host 'Download from https://nssm.cc and add to PATH' -ForegroundColor Yellow
    exit 1
}

# Verify install directory
if (-not (Test-Path $InstallDir)) {
    Write-Host "ERROR: Install directory not found: $InstallDir" -ForegroundColor Red
    exit 1
}

# Remove existing service if present
$existing = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
if ($existing) {
    Write-Host "Stopping and removing existing service $ServiceName..." -ForegroundColor Yellow
    & $nssm stop $ServiceName | Out-Null
    Start-Sleep -Seconds 2
    & $nssm remove $ServiceName confirm | Out-Null
    Start-Sleep -Seconds 2
}

# Create service
Write-Host "Installing $ServiceName..." -ForegroundColor Cyan
& $nssm install $ServiceName "$InstallDir\$Executable"
& $nssm set $ServiceName AppDirectory "$InstallDir"
& $nssm set $ServiceName AppParameters "-config $ConfigFile"
& $nssm set $ServiceName DisplayName 'PCH01 Downtime Tracker v2'
& $nssm set $ServiceName Description 'VP1/VP2 stoppage tracking and operator reason entry (Go) - subscribes to NATS on 10.109.10.8'
& $nssm set $ServiceName Start SERVICE_AUTO_START
& $nssm set $ServiceName ObjectName LocalSystem
& $nssm set $ServiceName AppStdout "$InstallDir\logs\service_stdout.log"
& $nssm set $ServiceName AppStderr "$InstallDir\logs\service_stderr.log"
& $nssm set $ServiceName AppStdoutCreationDisposition 4
& $nssm set $ServiceName AppStderrCreationDisposition 4
& $nssm set $ServiceName AppRotateFiles 1
& $nssm set $ServiceName AppRotateOnline 1
& $nssm set $ServiceName AppRotateBytes 10485760
& $nssm set $ServiceName AppThrottle 1500
& $nssm set $ServiceName AppExit Default Restart
& $nssm set $ServiceName AppRestartDelay 5000

# Start service
Write-Host "Starting $ServiceName..." -ForegroundColor Cyan
& $nssm start $ServiceName

Write-Host ""
Write-Host "Service installed and started." -ForegroundColor Green
Write-Host "Logs: $InstallDir\logs" -ForegroundColor White
Write-Host "Health check: http://localhost:8083/api/health" -ForegroundColor White

