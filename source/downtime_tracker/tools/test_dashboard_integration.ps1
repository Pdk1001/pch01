# Test Dashboard Downtime Integration
# This script tests the downtime tracking API endpoints used by the dashboard

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Testing Dashboard Downtime Integration" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""

$baseUrl = "http://localhost:8083/api/downtime"

# Test 1: Health Check
Write-Host "1. Testing Health Check..." -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "$baseUrl/../health" -Method Get
    Write-Host "   ✓ Service Status: $($response.status)" -ForegroundColor Green
    Write-Host "   ✓ Service Name: $($response.service)" -ForegroundColor Green
    Write-Host ""
} catch {
    Write-Host "   ✗ Health check failed: $_" -ForegroundColor Red
    Write-Host ""
}

# Test 2: Get Downtime Reasons
Write-Host "2. Testing Get Downtime Reasons..." -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "$baseUrl/reasons" -Method Get
    $categories = $response.reasons | Get-Member -MemberType NoteProperty | Select-Object -ExpandProperty Name
    Write-Host "   ✓ Categories found: $($categories.Count)" -ForegroundColor Green
    foreach ($category in $categories) {
        $count = $response.reasons.$category.Count
        Write-Host "     - $category`: $count reasons" -ForegroundColor Gray
    }
    Write-Host ""
} catch {
    Write-Host "   ✗ Failed to get reasons: $_" -ForegroundColor Red
    Write-Host ""
}

# Test 3: Get Active Stoppages
Write-Host "3. Testing Get Active Stoppages..." -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "$baseUrl/active" -Method Get
    $count = $response.stoppages.Count
    Write-Host "   ✓ Active/Unacknowledged stoppages: $count" -ForegroundColor Green
    
    if ($count -gt 0) {
        Write-Host "   Active Stoppages:" -ForegroundColor Gray
        foreach ($stoppage in $response.stoppages | Select-Object -First 5) {
            $status = if ($stoppage.status -eq "open") { "ONGOING" } else { "NEEDS REASON" }
            $duration = [math]::Floor($stoppage.duration_seconds / 60)
            Write-Host "     - $($stoppage.equipment_name): $status, ${duration}m (Shift: $($stoppage.shift_type) Day $($stoppage.shift_day))" -ForegroundColor Gray
        }
    }
    Write-Host ""
} catch {
    Write-Host "   ✗ Failed to get active stoppages: $_" -ForegroundColor Red
    Write-Host ""
}

# Test 4: Get Recent Downtime (Last 24 hours)
Write-Host "4. Testing Get Recent Downtime (24h)..." -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "$baseUrl/recent?hours=24" -Method Get
    $count = $response.events.Count
    Write-Host "   ✓ Recent events (24h): $count" -ForegroundColor Green
    
    if ($count -gt 0) {
        Write-Host "   Recent Events (last 5):" -ForegroundColor Gray
        foreach ($event in $response.events | Select-Object -First 5) {
            $duration = [math]::Floor($event.duration_seconds / 60)
            $ack = if ($event.acknowledged) { "✓" } else { "✗" }
            $category = if ($event.reason_category) { $event.reason_category } else { "-" }
            Write-Host "     $ack $($event.equipment_name): ${duration}m, Category: $category" -ForegroundColor Gray
        }
    }
    Write-Host ""
} catch {
    Write-Host "   ✗ Failed to get recent downtime: $_" -ForegroundColor Red
    Write-Host ""
}

# Test 5: Get Shift Summary
Write-Host "5. Testing Get Shift Summary..." -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "$baseUrl/summary/shift" -Method Get
    Write-Host "   ✓ Shift Date: $($response.shift_date)" -ForegroundColor Green
    Write-Host "   ✓ Shift Type: $($response.shift_type) Shift" -ForegroundColor Green
    Write-Host "   ✓ Shift Day: $($response.shift_day)" -ForegroundColor Green
    
    Write-Host "   Equipment Summary:" -ForegroundColor Gray
    foreach ($equipment in $response.equipment_summary) {
        $downtime_min = [math]::Floor($equipment.total_downtime_seconds / 60)
        Write-Host "     - $($equipment.equipment_name): $($equipment.stoppage_count) stoppages, ${downtime_min} minutes" -ForegroundColor Gray
    }
    Write-Host ""
} catch {
    Write-Host "   ✗ Failed to get shift summary: $_" -ForegroundColor Red
    Write-Host ""
}

# Test 6: Test CORS Headers (important for browser)
Write-Host "6. Testing CORS Headers..." -ForegroundColor Yellow
try {
    $headers = @{
        "Origin" = "http://localhost:8081"
    }
    $response = Invoke-WebRequest -Uri "$baseUrl/reasons" -Method Get -Headers $headers
    $corsHeader = $response.Headers["Access-Control-Allow-Origin"]
    if ($corsHeader) {
        Write-Host "   ✓ CORS enabled: $corsHeader" -ForegroundColor Green
    } else {
        Write-Host "   ⚠ CORS header not found (may cause browser issues)" -ForegroundColor Yellow
    }
    Write-Host ""
} catch {
    Write-Host "   ✗ CORS test failed: $_" -ForegroundColor Red
    Write-Host ""
}

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "Dashboard Integration Test Complete" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "Next Steps:" -ForegroundColor Yellow
Write-Host "1. Open dashboard at http://localhost:8081" -ForegroundColor White
Write-Host "2. Click 'Downtime Tracking' in the sidebar" -ForegroundColor White
Write-Host "3. Verify active stoppages are displayed" -ForegroundColor White
Write-Host "4. Click 'Enter Reason' button to test modal" -ForegroundColor White
Write-Host "5. Select category and specific reason from dropdowns" -ForegroundColor White
Write-Host "6. Enter operator name and submit" -ForegroundColor White
Write-Host ""
