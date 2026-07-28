#Requires -RunAsAdministrator
<#
.SYNOPSIS
    Installs the operator dashboard as an NSSM Windows service on 10.109.10.11.
#>

[CmdletBinding()]
param(
    [string]$ServiceName = 'PCH01_OperatorDashboard',
    [string]$InstallDir = 'D:\Services\operator_dashboard'
)

$ErrorActionPreference = 'Stop'

$isAdmin = ([Security.Principal.WindowsPrincipal] [Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
if (-not $isAdmin) {
    Write-Host 'ERROR: Run as Administrator' -ForegroundColor Red
    exit 1
}

$nssm = (Get-Command nssm.exe -ErrorAction SilentlyContinue).Source
if (-not $nssm) {
    Write-Host 'ERROR: nssm.exe not found on PATH' -ForegroundColor Red
    exit 1
}

if (-not (Test-Path $InstallDir)) {
    Write-Host "ERROR: Install directory not found: $InstallDir" -ForegroundColor Red
    exit 1
}

$existing = Get-Service -Name $ServiceName -ErrorAction SilentlyContinue
if ($existing) {
    Write-Host "Stopping and removing existing service $ServiceName..." -ForegroundColor Yellow
    & $nssm stop $ServiceName | Out-Null
    Start-Sleep -Seconds 2
    & $nssm remove $ServiceName confirm | Out-Null
    Start-Sleep -Seconds 2
}

Write-Host "Installing $ServiceName..." -ForegroundColor Cyan
& $nssm install $ServiceName "$InstallDir\operator_dashboard.exe"
& $nssm set $ServiceName AppDirectory "$InstallDir"
& $nssm set $ServiceName DisplayName 'PCH01 Operator Dashboard'
& $nssm set $ServiceName Description 'Operator-facing downtime reason entry UI for VP1/VP2'
& $nssm set $ServiceName Start SERVICE_AUTO_START
& $nssm set $ServiceName ObjectName LocalSystem
& $nssm set $ServiceName AppStdout "$InstallDir\logs\service_stdout.log"
& $nssm set $ServiceName AppStderr "$InstallDir\logs\service_stderr.log"
& $nssm set $ServiceName AppStdoutCreationDisposition 4
& $nssm set $ServiceName AppStderrCreationDisposition 4
& $nssm set $ServiceName AppRotateFiles 1
& $nssm set $ServiceName AppRotateOnline 1
& $nssm set $ServiceName AppRotateBytes 10485760

Write-Host "Starting $ServiceName..." -ForegroundColor Cyan
& $nssm start $ServiceName

Write-Host ""
Write-Host "Service installed and started." -ForegroundColor Green
Write-Host "Open: http://10.109.10.11:8089/#downtime" -ForegroundColor White
