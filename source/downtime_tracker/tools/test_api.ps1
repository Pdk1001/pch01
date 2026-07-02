# Test Downtime Tracker REST API Endpoints

Write-Host "Testing Downtime Tracker REST API..." -ForegroundColor Cyan
Write-Host ""

$baseUrl = "http://localhost:8083"

# Test 1: Health Check
Write-Host "1. Testing Health Check (GET /api/health)..." -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "$baseUrl/api/health" -Method Get
    Write-Host "   Status: " -NoNewline
    Write-Host $response.status -ForegroundColor Green
    Write-Host "   Service: $($response.service)"
    Write-Host "   Time: $($response.time)"
} catch {
    Write-Host "   ERROR: $_" -ForegroundColor Red
}
Write-Host ""

# Test 2: Get Downtime Reasons
Write-Host "2. Testing Get Reasons (GET /api/downtime/reasons)..." -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "$baseUrl/api/downtime/reasons" -Method Get
    $categories = $response.PSObject.Properties.Name
    Write-Host "   Categories found: $($categories.Count)" -ForegroundColor Green
    foreach ($category in $categories) {
        $reasonCount = $response.$category.Count
        Write-Host "   - $category`: $reasonCount reasons"
    }
} catch {
    Write-Host "   ERROR: $_" -ForegroundColor Red
}
Write-Host ""

# Test 3: Get Active Stoppages
Write-Host "3. Testing Get Active Stoppages (GET /api/downtime/active)..." -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "$baseUrl/api/downtime/active" -Method Get
    if ($response.Count -eq 0) {
        Write-Host "   No active stoppages (equipment running normally)" -ForegroundColor Green
    } else {
        Write-Host "   Active stoppages: $($response.Count)" -ForegroundColor Yellow
        foreach ($stoppage in $response) {
            Write-Host "   - $($stoppage.equipment) stopped at $($stoppage.start_time)"
        }
    }
} catch {
    Write-Host "   ERROR: $_" -ForegroundColor Red
}
Write-Host ""

# Test 4: Get Recent Downtime (last 24 hours)
Write-Host "4. Testing Get Recent Downtime (GET /api/downtime/recent?hours=24)..." -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "$baseUrl/api/downtime/recent?hours=24" -Method Get
    Write-Host "   Recent events (24h): $($response.Count)" -ForegroundColor Green
    if ($response.Count -gt 0) {
        foreach ($event in $response | Select-Object -First 5) {
            Write-Host "   - $($event.equipment_name) at $($event.stoppage_start_time) (duration: $($event.duration_seconds)s)"
        }
    }
} catch {
    Write-Host "   ERROR: $_" -ForegroundColor Red
}
Write-Host ""

# Test 5: Get Shift Summary
Write-Host "5. Testing Get Shift Summary (GET /api/downtime/summary/shift)..." -ForegroundColor Yellow
try {
    $response = Invoke-RestMethod -Uri "$baseUrl/api/downtime/summary/shift" -Method Get
    Write-Host "   Shift Date: $($response.shift_date)" -ForegroundColor Green
    Write-Host "   Shift Type: $($response.shift_type)"
    $equipStats = $response.equipment_stats.PSObject.Properties
    if ($equipStats.Count -eq 0) {
        Write-Host "   No downtime recorded for current shift"
    } else {
        foreach ($equip in $equipStats) {
            Write-Host "   - $($equip.Name): $($equip.Value.stoppage_count) stoppages, $($equip.Value.total_downtime_minutes) minutes"
        }
    }
} catch {
    Write-Host "   ERROR: $_" -ForegroundColor Red
}
Write-Host ""

Write-Host "API Testing Complete!" -ForegroundColor Cyan
