# PCH01 Production Monitor - Code Cleanup List
## Production Deployment Preparation

**Target Server:** Windows Server 2016 at 10.109.10.8  
**Deployment Phase:** Phase 1 (PLC Monitor, Shift Summary, Reporting API, Downtime Tracker)  
**Objective:** Remove development artifacts, verbose logging, and ensure production-ready code

---

## Table of Contents
1. [Files to Delete](#1-files-to-delete)
2. [Diagnostic Code to Remove](#2-diagnostic-code-to-remove)
3. [Verbose Logging Cleanup](#3-verbose-logging-cleanup)
4. [Emoji Removal (Windows Services Compatibility)](#4-emoji-removal-windows-services-compatibility)
5. [NATS URL Updates](#5-nats-url-updates)
6. [HTML Test Files](#6-html-test-files)
7. [Configuration Changes](#7-configuration-changes)
8. [Quick Reference Commands](#8-quick-reference-commands)

---

## 1. Files to Delete

### Root Directory Test Files
These are diagnostic test programs used during development:

| File Path | Purpose | Action |
|-----------|---------|--------|
| `test_alarm_publisher.go` | Test alarm publishing to NATS | **DELETE** |
| `test_production_tags.go` | Test production tag availability | **DELETE** |
| `test_single_vp2_tag.go` | Test VP2 single tag reading | **DELETE** |
| `test_vp2_array_tags.go` | Test VP2 array tag implementation | **DELETE** |

**PowerShell Command:**
```powershell
cd "d:\Software Projects\opc_server"
Remove-Item test_alarm_publisher.go, test_production_tags.go, test_single_vp2_tag.go, test_vp2_array_tags.go -ErrorAction SilentlyContinue
```

### Production Monitor Diagnostic Files
Development tools for calendar array debugging:

| File Path | Purpose | Action |
|-----------|---------|--------|
| `production_monitor/diagnose_calendar_reading.go` | Calendar array diagnostic tool | **DELETE** |
| `production_monitor/test_array_reading.go` | Array reading test program | **DELETE** |

**PowerShell Command:**
```powershell
cd "d:\Software Projects\opc_server\production_monitor"
Remove-Item diagnose_calendar_reading.go, test_array_reading.go -ErrorAction SilentlyContinue
```

### Production Monitor Tools (Keep Selectively)
These are operational tools - keep for maintenance:

| File Path | Purpose | Action |
|-----------|---------|--------|
| `production_monitor/tools/test_production.go` | Test production data insertion | **DELETE** |
| `production_monitor/tools/debug_nats.go` | NATS message debugging | **DELETE** |
| `production_monitor/tools/manual_backfill.go` | Manual data recovery tool | **KEEP** ⚠️ |
| `production_monitor/tools/seed_production_data.go` | Database seeding for testing | **DELETE** |
| `production_monitor/tools/migrate_backfill.go` | Database migration utility | **KEEP** ⚠️ |

**PowerShell Command (Delete Only):**
```powershell
cd "d:\Software Projects\opc_server\production_monitor\tools"
Remove-Item test_production.go, debug_nats.go, seed_production_data.go -ErrorAction SilentlyContinue
```

### Downtime Tracker Tools
Testing utilities:

| File Path | Purpose | Action |
|-----------|---------|--------|
| `downtime_tracker/tools/seed_downtime_data.go` | Seed test downtime events | **DELETE** |
| `downtime_tracker/tools/cleanup_short_stoppages.go` | Database cleanup utility | **KEEP** ⚠️ |

**PowerShell Command (Delete Only):**
```powershell
cd "d:\Software Projects\opc_server\downtime_tracker\tools"
Remove-Item seed_downtime_data.go -ErrorAction SilentlyContinue
```

---

## 2. Diagnostic Code to Remove

### Production Monitor Main.go - Verbose Logging

**File:** `production_monitor/main.go`

#### Line 38: Remove verbose field declaration
```go
// BEFORE (Lines 36-39)
type ProductionMonitor struct {
	natsConn           *nats.Conn
	db                 *database.DB
	config             *config.ProductionConfig
	lastShiftDay       int
	verbose            bool  // ❌ DELETE THIS LINE
	lastPLCData        *PLCData
	pendingReportTimer *time.Timer
}

// AFTER
type ProductionMonitor struct {
	natsConn           *nats.Conn
	db                 *database.DB
	config             *config.ProductionConfig
	lastShiftDay       int
	lastPLCData        *PLCData
	pendingReportTimer *time.Timer
}
```

#### Line 49: Remove verbose flag
```go
// BEFORE (Lines 45-51)
var (
	natsURL             = flag.String("nats", "nats://localhost:4222", "NATS server URL")
	dbPath              = flag.String("db", "production_v2.db", "SQLite database path")
	configPath          = flag.String("config", "../plc_data/PCH01.csv", "Path to PCH01.csv configuration")
	apiPort             = flag.String("port", "8082", "API server port")
	verbose             = flag.Bool("verbose", false, "Enable verbose logging")  // ❌ DELETE THIS LINE
	enableCalendarRecon = flag.Bool("calendar", true, "Enable calendar-based reconciliation")
	calendarDB          = flag.String("calendar-db", "production_calendar.db", "Calendar reconciliation database path")
)

// AFTER
var (
	natsURL             = flag.String("nats", "nats://localhost:4222", "NATS server URL")
	dbPath              = flag.String("db", "production_v2.db", "SQLite database path")
	configPath          = flag.String("config", "../plc_data/PCH01.csv", "Path to PCH01.csv configuration")
	apiPort             = flag.String("port", "8082", "API server port")
	enableCalendarRecon = flag.Bool("calendar", true, "Enable calendar-based reconciliation")
	calendarDB          = flag.String("calendar-db", "production_calendar.db", "Calendar reconciliation database path")
)
```

#### Lines 62-64: Remove verbose logging configuration
```go
// BEFORE
if *verbose {
	log.Printf("Production tags: %v", cfg.ProductionTags)
}

// AFTER
// ❌ DELETE entire if block
```

#### Line 88: Remove verbose assignment
```go
// BEFORE (Lines 84-89)
monitor := &ProductionMonitor{
	natsConn:     nc,
	db:           db,
	config:       cfg,
	lastShiftDay: -1,
	verbose:      *verbose,  // ❌ DELETE THIS LINE
}

// AFTER
monitor := &ProductionMonitor{
	natsConn:     nc,
	db:           db,
	config:       cfg,
	lastShiftDay: -1,
}
```

#### Lines 161-172: Remove verbose debug logging
```go
// BEFORE (Lines 161-172)
func (pm *ProductionMonitor) handlePLCData(msg *nats.Msg) {
	// Debug: Log raw message
	if pm.verbose {
		log.Printf("🔍 Raw NATS message: %s", string(msg.Data))
	}

	var plcData PLCData
	if err := json.Unmarshal(msg.Data, &plcData); err != nil {
		if pm.verbose {
			log.Printf("❌ Failed to unmarshal PLC data: %v", err)
		}
		return
	}

// AFTER
func (pm *ProductionMonitor) handlePLCData(msg *nats.Msg) {
	var plcData PLCData
	if err := json.Unmarshal(msg.Data, &plcData); err != nil {
		log.Printf("Failed to unmarshal PLC data: %v", err)
		return
	}
```

#### Lines 175-182: Remove verbose parsed structure logging
```go
// BEFORE (Lines 174-182)
	// Debug: Show parsed structure
	if pm.verbose {
		log.Printf("🔍 Parsed PLCData - PLC: %s, Timestamp: %s, Tags: %d items", plcData.PLC, plcData.Timestamp, len(plcData.Tags))
		for k, v := range plcData.Tags {
			log.Printf("   Tag %s: %v", k, v)
		}
	}

// AFTER
// ❌ DELETE entire block
```

#### Line 187: Remove verbose logging
```go
// BEFORE
	if pm.verbose {
		log.Printf("📥 Received PCH01 data with %d tags at %s", len(plcData.Tags), plcData.Timestamp)
	}

// AFTER
// ❌ DELETE entire if block
```

#### Lines 202-206: Remove verbose shift day warning
```go
// BEFORE (Lines 200-206)
func (pm *ProductionMonitor) processProductionData(plcData PLCData) {
	shiftDayVal, hasShiftDay := plcData.Tags[pm.config.ShiftDayTag]
	if !hasShiftDay {
		if pm.verbose {
			log.Printf("⚠️ Shift_Day tag not found in data - skipping production processing")
		}
		return
	}

// AFTER
func (pm *ProductionMonitor) processProductionData(plcData PLCData) {
	shiftDayVal, hasShiftDay := plcData.Tags[pm.config.ShiftDayTag]
	if !hasShiftDay {
		return
	}
```

#### Lines 211-215: Remove verbose invalid shift day logging
```go
// BEFORE (Lines 209-215)
	shiftDayStr := fmt.Sprintf("%v", shiftDayVal)
	shiftDay, err := strconv.Atoi(shiftDayStr)
	if err != nil {
		if pm.verbose {
			log.Printf("❌ Invalid Shift_Day value: %s", shiftDayStr)
		}
		return
	}

// AFTER
	shiftDayStr := fmt.Sprintf("%v", shiftDayVal)
	shiftDay, err := strconv.Atoi(shiftDayStr)
	if err != nil {
		log.Printf("Invalid Shift_Day value: %s", shiftDayStr)
		return
	}
```

#### Line 276: Remove verbose Active_Index warning
```go
// BEFORE (Lines 271-277)
func (pm *ProductionMonitor) getActiveIndex(tags map[string]interface{}) int {
	if val, exists := tags["Active_Index"]; exists {
		valStr := fmt.Sprintf("%v", val)
		if intVal, err := strconv.Atoi(valStr); err == nil {
			return intVal
		}
	}
	if pm.verbose {
		log.Printf("⚠️ TAG READ WARNING: Active_Index tag not found or invalid - using fallback")
	}
	return 0
}

// AFTER
func (pm *ProductionMonitor) getActiveIndex(tags map[string]interface{}) int {
	if val, exists := tags["Active_Index"]; exists {
		valStr := fmt.Sprintf("%v", val)
		if intVal, err := strconv.Atoi(valStr); err == nil {
			return intVal
		}
	}
	// Active_Index missing - fallback to 0
	return 0
}
```

#### Line 297: Remove verbose parse warning
```go
// BEFORE (Lines 285-301)
func (pm *ProductionMonitor) getCalendarArrayValue(tags map[string]interface{}, baseTag string, index int) int64 {
	tagName := fmt.Sprintf("%s[%d]", baseTag, index)
	if val, exists := tags[tagName]; exists {
		valStr := fmt.Sprintf("%v", val)
		if floatVal, err := strconv.ParseFloat(valStr, 64); err == nil {
			intVal := int64(floatVal)
			if strings.Contains(baseTag, "Runtime") || strings.Contains(baseTag, "Downtime") {
				return intVal / 1000
			}
			return intVal
		} else {
			if pm.verbose {
				log.Printf("⚠️ TAG READ WARNING: Failed to parse %s='%s' as number: %v", tagName, valStr, err)
			}
		}
	}
	return 0
}

// AFTER
func (pm *ProductionMonitor) getCalendarArrayValue(tags map[string]interface{}, baseTag string, index int) int64 {
	tagName := fmt.Sprintf("%s[%d]", baseTag, index)
	if val, exists := tags[tagName]; exists {
		valStr := fmt.Sprintf("%v", val)
		if floatVal, err := strconv.ParseFloat(valStr, 64); err == nil {
			intVal := int64(floatVal)
			if strings.Contains(baseTag, "Runtime") || strings.Contains(baseTag, "Downtime") {
				return intVal / 1000
			}
			return intVal
		}
	}
	return 0
}
```

**SUMMARY:** Approximately **15 occurrences** of verbose-related code to remove from `production_monitor/main.go`.

---

## 3. Verbose Logging Cleanup

### Additional Files to Check for Verbose Logging

#### Reconciliation Package
**File:** `production_monitor/reconciliation/*.go`

Search for:
- `if verbose` blocks
- Debug log statements
- Emoji characters in logs

**Command:**
```powershell
cd "d:\Software Projects\opc_server\production_monitor"
Select-String -Path "reconciliation\*.go" -Pattern "verbose|debug|fmt\.Print" -CaseSensitive
```

#### API Package
**File:** `production_monitor/api/*.go`

Check for verbose logging in API handlers.

**Command:**
```powershell
Select-String -Path "api\*.go" -Pattern "verbose|debug|fmt\.Print" -CaseSensitive
```

#### Database Package
**File:** `production_monitor/database/*.go`

Minimal logging - verify no debug statements.

---

## 4. Emoji Removal (Windows Services Compatibility)

**Issue:** Emoji characters are incompatible with Windows Services Event Log and can cause encoding errors.

**Location:** `production_monitor/main.go` (and potentially other service main files)

### Emoji Characters to Remove

| Line(s) | Current Log Statement | Replacement |
|---------|----------------------|-------------|
| 61 | `log.Printf("📋 Loaded configuration...")` | `log.Printf("Loaded configuration...")` |
| 77 | `log.Printf("📊 Database initialized...")` | `log.Printf("Database initialized...")` |
| 83 | `log.Printf("🔌 Connected to NATS...")` | `log.Printf("Connected to NATS...")` |
| 95 | `log.Printf("📡 Subscribed to %s...")` | `log.Printf("Subscribed to %s...")` |
| 109 | `log.Printf("🌐 API server starting...")` | `log.Printf("API server starting...")` |
| 116 | `log.Printf("🚀 Shift Summary Service...")` | `log.Printf("Shift Summary Service started")` |
| 117 | `log.Printf("   📡 NATS subscription...")` | `log.Printf("NATS subscription: plc.PCH01")` |
| 118 | `log.Printf("   🌐 API endpoints...")` | `log.Printf("API endpoints: http://localhost:%s/api/...", *apiPort)` |
| 119 | `log.Printf("   📅 Daily reports...")` | `log.Printf("Daily reports generated at 07:00-07:15")` |
| 141 | `log.Println("✅ Calendar Reconciliation...")` | `log.Println("Calendar Reconciliation Service started")` |
| 151 | `log.Printf("👋 Shutting down...")` | `log.Printf("Shutting down Production Monitor Services...")` |
| 163 | `log.Printf("🔍 Raw NATS message...")` | `log.Printf("Raw NATS message: %s", ...)` (if keeping verbose) |
| 168 | `log.Printf("❌ Failed to unmarshal...")` | `log.Printf("Failed to unmarshal PLC data: %v", err)` |
| 176 | `log.Printf("🔍 Parsed PLCData...")` | `log.Printf("Parsed PLCData...")` (if keeping verbose) |
| 188 | `log.Printf("📥 Received PCH01 data...")` | `log.Printf("Received PCH01 data...")` (if keeping verbose) |
| 205 | `log.Printf("⚠️ Shift_Day tag not found...")` | `log.Printf("Shift_Day tag not found...")` (if keeping verbose) |
| 214 | `log.Printf("❌ Invalid Shift_Day...")` | `log.Printf("Invalid Shift_Day value...")` (if keeping verbose) |
| 220 | `log.Printf("🔄 SHIFT CHANGE DETECTED...")` | `log.Printf("SHIFT CHANGE DETECTED: %d -> %d", ...)` |
| 221 | `log.Printf("⏳ Scheduling report...")` | `log.Printf("Scheduling report generation for 07:03...")` |
| 231 | `log.Printf("⏰ 3-minute buffer elapsed...")` | `log.Printf("3-minute buffer elapsed - generating report...")` |
| 237 | `log.Printf("⚠️ No PLC data available...")` | `log.Printf("No PLC data available for report generation")` |
| 277 | `log.Printf("⚠️ TAG READ WARNING...")` | (Remove - verbose only) |

**Batch Find/Replace Commands:**
```powershell
# Use VS Code Search & Replace (Ctrl+H) with Regex enabled:
# Find: log\.Printf?\("[\x{1F300}-\x{1F9FF}]+ (.+)")
# Replace: log.Printf("$1")

# Or use PowerShell script (careful - test first!)
$file = "production_monitor/main.go"
$content = Get-Content $file -Raw
$content = $content -replace '📋', ''
$content = $content -replace '📊', ''
$content = $content -replace '🔌', ''
$content = $content -replace '📡', ''
$content = $content -replace '🌐', ''
$content = $content -replace '🚀', ''
$content = $content -replace '📅', ''
$content = $content -replace '✅', ''
$content = $content -replace '👋', ''
$content = $content -replace '🔍', ''
$content = $content -replace '❌', ''
$content = $content -replace '📥', ''
$content = $content -replace '⚠️', 'WARNING:'
$content = $content -replace '🔄', ''
$content = $content -replace '⏳', ''
$content = $content -replace '⏰', ''
Set-Content $file -Value $content
```

### Downtime Tracker Emoji Removal

**File:** `downtime_tracker/main.go`

| Line | Current | Replacement |
|------|---------|-------------|
| 70 | `log.Printf("✅ Phase 3 (REST API) Active...")` | `log.Printf("Phase 3 (REST API) Active - API available on port %d", cfg.APIPort)` |
| 83 | `log.Println("✅ Phase 2 (Tag Monitoring)...")` | `log.Println("Phase 2 (Tag Monitoring) Active")` |

### Downtime Monitor Emoji Removal

**File:** `downtime_tracker/monitor/stoppage_monitor.go`

| Line | Current | Replacement |
|------|---------|-------------|
| 172 | `log.Printf("⚠️ Detected %s already stopped...")` | `log.Printf("Detected %s already stopped on startup...", equipmentName)` |
| 181 | `log.Printf("✅ Restored existing stoppage...")` | `log.Printf("Restored existing stoppage for %s...", equipmentName)` |
| 289 | `log.Printf("✅ STOPPAGE ENDED...")` | `log.Printf("STOPPAGE ENDED: %s at %s...", ...)` |

### Downtime API Handler Emoji Removal

**File:** `downtime_tracker/api/handlers.go`

| Line | Current | Replacement |
|------|---------|-------------|
| 176 | `log.Printf("✅ Downtime event #%d acknowledged...")` | `log.Printf("Downtime event #%d acknowledged by %s...", ...)` |

---

## 5. NATS URL Updates

**Issue:** Services currently default to `nats://localhost:4222`, need to use production server IP.

### Files Requiring NATS URL Changes

| File | Line | Current Default | New Default |
|------|------|----------------|-------------|
| `production_monitor/main.go` | 45 | `nats://localhost:4222` | `nats://10.109.10.8:4222` |
| `downtime_tracker/config/config.go` | ~15-20 | `localhost:4222` | `10.109.10.8:4222` |
| `alarm_manager/main.go` | ~30-40 | `localhost:4222` | `10.109.10.8:4222` |
| `dashboard/main.go` | ~50-60 | `localhost:4222` | `10.109.10.8:4222` |

### Production Monitor NATS URL Update

**File:** `production_monitor/main.go`, Line 45

```go
// BEFORE
natsURL = flag.String("nats", "nats://localhost:4222", "NATS server URL")

// AFTER
natsURL = flag.String("nats", "nats://10.109.10.8:4222", "NATS server URL")
```

### Downtime Tracker Config

**File:** `downtime_tracker/config/config.go`

Search for `DefaultConfig()` function:

```go
// BEFORE
func DefaultConfig() *Config {
	return &Config{
		NATSUrl:         "nats://localhost:4222",
		// ...
	}
}

// AFTER
func DefaultConfig() *Config {
	return &Config{
		NATSUrl:         "nats://10.109.10.8:4222",
		// ...
	}
}
```

### Find All localhost NATS References

**PowerShell Command:**
```powershell
cd "d:\Software Projects\opc_server"
Select-String -Path "**\*.go" -Pattern "localhost:4222" -Exclude "test_*.go","diagnose_*.go"
```

**Expected Results:** Should find 4-6 occurrences in production code.

---

## 6. HTML Test Files

**Issue:** Test HTML files are not needed in production deployment.

| File Path | Purpose | Action |
|-----------|---------|--------|
| `test_websocket.html` | WebSocket testing | **DELETE** |
| `test_websocket_connection.html` | WebSocket connection testing | **DELETE** |
| `dashboard/test_analytics_link.html` | Analytics page link testing | **DELETE** |
| `dashboard/static/debug.html` | Debug page | **DELETE** |
| `dashboard/static/test.html` | General testing | **DELETE** |

**Keep:**
- `dashboard/static/index.html` (main dashboard)
- `dashboard/static/analytics.html` (production analytics page)

**PowerShell Command:**
```powershell
cd "d:\Software Projects\opc_server"
Remove-Item test_websocket.html, test_websocket_connection.html -ErrorAction SilentlyContinue

cd dashboard
Remove-Item test_analytics_link.html -ErrorAction SilentlyContinue

cd static
Remove-Item debug.html, test.html -ErrorAction SilentlyContinue
```

---

## 7. Configuration Changes

### Database Paths (Production)

Ensure all services use production-relative paths:

| Service | Current Default | Production Path |
|---------|----------------|-----------------|
| Production Monitor | `production_v2.db` | `./data/production_v2.db` |
| Production Calendar | `production_calendar.db` | `./data/production_calendar.db` |
| Downtime Tracker | `./data/downtime_tracker.db` | `C:\PCH01_Production\data\downtime_tracker.db` |
| Alarm Manager | `alarm_data.db` | `./data/alarm_data.db` |

**Note:** Data directories will be created during service installation per DEPLOYMENT_STRATEGY.md.

### Logging Configuration

Update all services to use Windows Event Log compatible logging:

1. **Remove color codes** (ANSI escape sequences)
2. **Remove emoji** characters
3. **Set log level to INFO** (not DEBUG/VERBOSE)
4. **Use structured logging** format

---

## 8. Quick Reference Commands

### Complete Cleanup Script

```powershell
# Navigate to project root
cd "d:\Software Projects\opc_server"

# ========================================
# 1. DELETE ROOT LEVEL TEST FILES
# ========================================
Write-Host "Deleting root level test files..." -ForegroundColor Yellow
Remove-Item test_alarm_publisher.go, test_production_tags.go, test_single_vp2_tag.go, test_vp2_array_tags.go -ErrorAction SilentlyContinue
Write-Host "✓ Root test files removed" -ForegroundColor Green

# ========================================
# 2. DELETE PRODUCTION MONITOR DIAGNOSTICS
# ========================================
Write-Host "`nDeleting production monitor diagnostic files..." -ForegroundColor Yellow
cd production_monitor
Remove-Item diagnose_calendar_reading.go, test_array_reading.go -ErrorAction SilentlyContinue
Write-Host "✓ Production monitor diagnostics removed" -ForegroundColor Green

# ========================================
# 3. DELETE PRODUCTION MONITOR TOOLS (TEST ONLY)
# ========================================
Write-Host "`nDeleting production monitor test tools..." -ForegroundColor Yellow
cd tools
Remove-Item test_production.go, debug_nats.go, seed_production_data.go -ErrorAction SilentlyContinue
Write-Host "✓ Production monitor test tools removed" -ForegroundColor Green
Write-Host "⚠️  Keeping: manual_backfill.go, migrate_backfill.go (operational tools)" -ForegroundColor Cyan

# ========================================
# 4. DELETE DOWNTIME TRACKER TEST TOOLS
# ========================================
Write-Host "`nDeleting downtime tracker test tools..." -ForegroundColor Yellow
cd ..\..\downtime_tracker\tools
Remove-Item seed_downtime_data.go -ErrorAction SilentlyContinue
Write-Host "✓ Downtime tracker test tools removed" -ForegroundColor Green
Write-Host "⚠️  Keeping: cleanup_short_stoppages.go (operational tool)" -ForegroundColor Cyan

# ========================================
# 5. DELETE HTML TEST FILES
# ========================================
Write-Host "`nDeleting HTML test files..." -ForegroundColor Yellow
cd ..\..
Remove-Item test_websocket.html, test_websocket_connection.html -ErrorAction SilentlyContinue

cd dashboard
Remove-Item test_analytics_link.html -ErrorAction SilentlyContinue

cd static
Remove-Item debug.html, test.html -ErrorAction SilentlyContinue
Write-Host "✓ HTML test files removed" -ForegroundColor Green

# ========================================
# 6. SUMMARY
# ========================================
cd ..\..
Write-Host "`n========================================" -ForegroundColor Cyan
Write-Host "CLEANUP SUMMARY" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "✓ Deleted 4 root test files" -ForegroundColor Green
Write-Host "✓ Deleted 2 production monitor diagnostic files" -ForegroundColor Green
Write-Host "✓ Deleted 3 production monitor test tools" -ForegroundColor Green
Write-Host "✓ Deleted 1 downtime tracker test tool" -ForegroundColor Green
Write-Host "✓ Deleted 5 HTML test files" -ForegroundColor Green
Write-Host "`n⚠️  MANUAL STEPS REMAINING:" -ForegroundColor Yellow
Write-Host "  1. Remove verbose logging from production_monitor/main.go (~15 occurrences)" -ForegroundColor White
Write-Host "  2. Remove emoji characters from all main.go files" -ForegroundColor White
Write-Host "  3. Update NATS URLs from localhost to 10.109.10.8" -ForegroundColor White
Write-Host "  4. Build production executables with -ldflags='-s -w'" -ForegroundColor White
Write-Host "`nSee CODE_CLEANUP_LIST.md sections 2-5 for detailed line-by-line instructions" -ForegroundColor Cyan
```

### Verify Cleanup

```powershell
# Check for remaining test files
Get-ChildItem -Recurse -Filter "test_*.go" | Where-Object {$_.FullName -notmatch "\\vendor\\"}

# Check for remaining diagnostic files
Get-ChildItem -Recurse -Filter "diagnose_*.go"

# Check for emoji usage
Select-String -Path "**\*.go" -Pattern "[\x{1F300}-\x{1F9FF}]" -Exclude "vendor\*"

# Check for localhost NATS URLs
Select-String -Path "**\*.go" -Pattern "localhost:4222" -Exclude "vendor\*"

# Check for verbose flags
Select-String -Path "**\main.go" -Pattern "verbose.*flag\.Bool|if.*verbose"
```

---

## Next Steps After Cleanup

1. **Test Locally:** Run all services with production configuration to ensure no errors
2. **Build Production Executables:** Use `build_production.bat` with optimization flags
3. **Create Deployment Package:** Follow [DEPLOYMENT_STRATEGY.md](./DEPLOYMENT_STRATEGY.md) Section 6
4. **Execute Pre-Deployment Checklist:** Follow [PRE_DEPLOYMENT_CHECKLIST.md](./PRE_DEPLOYMENT_CHECKLIST.md)

---

**Document Version:** 1.0  
**Created:** February 4, 2026  
**Last Updated:** February 4, 2026  
**Status:** Ready for Implementation  
**Estimated Cleanup Time:** 2-3 hours (including testing)
