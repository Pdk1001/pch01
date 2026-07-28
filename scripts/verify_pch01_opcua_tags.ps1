#Requires -Version 5.1
<#
.SYNOPSIS
    Verifies PCH01 OPC UA tag availability from TopServer 6 on 10.109.10.8.
.DESCRIPTION
    Builds (if needed) and runs the existing opc_browser tool against the PCH01
    channel/device, then checks whether the critical VP1/VP2 downtime tags are
    present. This script can be run from the dev machine, from 10.109.10.11, or
    from any Windows host that can reach opc.tcp://10.109.10.8:49320.
.NOTES
    Run without elevation unless you need to install Go.
#>

[CmdletBinding()]
param(
    [string]$Endpoint = 'opc.tcp://10.109.10.8:49320',
    [string]$OPCBrowserPath = 'd:\PCH01_Production\source\opc_browser',
    [string]$ChannelName = 'VOLPAK',
    [string]$DeviceName = 'C200H'
)

$ErrorActionPreference = 'Stop'

Write-Host "PCH01 OPC UA Tag Verification" -ForegroundColor Cyan
Write-Host "Endpoint: $Endpoint"
Write-Host "Channel : $ChannelName"
Write-Host "Device  : $DeviceName"
Write-Host ""

# ---------------------------------------------------------------------------
# 1. Network sanity checks
# ---------------------------------------------------------------------------
Write-Host "STEP 1: Network checks..." -ForegroundColor Cyan
$opcUaPort = 49320
$opcTest = Test-NetConnection -ComputerName 10.109.10.8 -Port $opcUaPort -WarningAction SilentlyContinue
if (-not $opcTest.TcpTestSucceeded) {
    Write-Host "ERROR: Cannot reach $Endpoint (TCP $opcUaPort)." -ForegroundColor Red
    Write-Host "Check firewall and that TopServer 6 OPC UA endpoint is enabled." -ForegroundColor Yellow
    exit 1
}
Write-Host "  OK: TCP $opcUaPort is reachable." -ForegroundColor Green

# ---------------------------------------------------------------------------
# 2. Ensure opc_browser executable is available
# ---------------------------------------------------------------------------
Write-Host ""
Write-Host "STEP 2: Ensure opc_browser executable..." -ForegroundColor Cyan
Set-Location $OPCBrowserPath
$exe = Join-Path $OPCBrowserPath 'opc_browser.exe'
if (-not (Test-Path $exe)) {
    Write-Host "  Building opc_browser.exe from main.go only..." -ForegroundColor Yellow
    # The source folder contains multiple main packages; build only main.go
    go build -o opc_browser.exe main.go
    if (-not (Test-Path $exe)) {
        Write-Host "ERROR: Build failed. Is Go installed and on PATH?" -ForegroundColor Red
        exit 1
    }
} else {
    Write-Host "  Using existing opc_browser.exe" -ForegroundColor Green
}

# ---------------------------------------------------------------------------
# 3. Browse root device node
# ---------------------------------------------------------------------------
Write-Host ""
Write-Host "STEP 3: Browse PCH01 device root..." -ForegroundColor Cyan
$rootNode = "ns=2;s=$ChannelName.$DeviceName.Global"
& $exe -endpoint $Endpoint -node $rootNode | Tee-Object -FilePath 'pch01_opcua_browse_root.log'

# ---------------------------------------------------------------------------
# 4. Filter for critical downtime tags
# ---------------------------------------------------------------------------
Write-Host ""
Write-Host "STEP 4: Check for critical VP1/VP2 tags..." -ForegroundColor Cyan
$criticalTags = @(
    'VP1_Stopped',
    'VP2_Stopped',
    'VP1_Running',
    'VP2_Running',
    'Shift_Day',
    'Morning_Shift_Flag',
    'Active_Index',
    'VP1_Downtime_Acknowledged',
    'VP2_Downtime_Acknowledged',
    'VP1_HMI_Popup_Trigger',
    'VP2_HMI_Popup_Trigger'
)

$missingTags = @()
foreach ($tag in $criticalTags) {
    $result = & $exe -endpoint $Endpoint -node $rootNode -filter $tag
    if ($result -match '\[VAR\]') {
        Write-Host "  FOUND : $tag" -ForegroundColor Green
    } else {
        Write-Host "  MISSING: $tag" -ForegroundColor Red
        $missingTags += $tag
    }
}

# ---------------------------------------------------------------------------
# 5. Summary
# ---------------------------------------------------------------------------
Write-Host ""
Write-Host "STEP 5: Summary" -ForegroundColor Cyan
if ($missingTags.Count -eq 0) {
    Write-Host "All critical PCH01 tags are available via OPC UA." -ForegroundColor Green
    exit 0
} else {
    Write-Host "WARNING: $($missingTags.Count) critical tag(s) were not found:" -ForegroundColor Yellow
    $missingTags | ForEach-Object { Write-Host "  - $_" -ForegroundColor Yellow }
    Write-Host ""
    Write-Host "Possible causes:" -ForegroundColor Yellow
    Write-Host "  - TopServer channel/device name is not exactly '$ChannelName.$DeviceName'" -ForegroundColor Yellow
    Write-Host "  - Tag names differ in capitalisation or spelling" -ForegroundColor Yellow
    Write-Host "  - TopServer device is offline or not exposing tags" -ForegroundColor Yellow
    exit 2
}
