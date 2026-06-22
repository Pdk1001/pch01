# 🚀 PCH01 Production Monitoring System - Cheat Sheet V3
## Shift Summary Architecture (Event-Driven)

## 📋 System Overview
Complete real-time production monitoring system for PCH01 production line with web dashboard, automated **shift-based reporting**, and live PLC data integration. **Architecture rebalanced for event-driven operation with 99.7% reduction in database writes.**

---

## 🔧 System Components

| Component | Executable | Purpose |
|-----------|------------|---------|
| **PLC Monitor** | `plc_monitor_new.exe` | Reads live data from PCH01 PLC and publishes to NATS |
| **Alarm Manager** | `alarm_manager_production.exe` | Processes alarm conditions and manages notifications |
| **Shift Summary Service** | `production_monitor_v4_calendar.exe` | **Event-driven**: Generates daily production reports at shift boundaries + auto-backfills missing runtime data + calendar reconciliation (Port 8082) |
| **Production Reporting API** | `reporting_api.exe` | **NEW**: Unified REST API for production and downtime analytics - merges calendar DB + downtime tracker data (Port 8084) |
| **Downtime Tracker** | `downtime_tracker_v2.exe` | Tracks equipment stoppages with operator reasons (Port 8083) |
| **Web Dashboard** | `dashboard_v5_embedded_analytics.exe` | Web interface for monitoring, reporting, and downtime tracking with **embedded Analytics** page and dual-source data fetching |

---

## 🚀 Startup Sequence (Execute in Order)

### 1. Start PLC Monitor
```powershell
cd "d:\Software Projects\opc_server"
.\plc_monitor_new.exe
```
**Expected Output:**
- Connected to PCH01 PLC (10.109.99.120)
- Publishing 68 tags to NATS every second
- Live tag values: VP1_Running, VP2_Running, Shift_Day

### 2. Start Alarm Manager
```powershell
cd "d:\Software Projects\opc_server\alarm_manager"
.\alarm_manager_production.exe
```
**Expected Output:**
- Connected to NATS for alarm subscriptions
- Database initialized (alarm_data.db)
- Processing alarm conditions

### 3. Start Shift Summary Service (Production Monitor V4 with Calendar Array Fix)
```powershell
cd "d:\Software Projects\opc_server\production_monitor"
.\production_monitor_v4_calendar_fixed.exe -nats nats://10.109.10.8:4222 -port 8082 -verbose
```
**Expected Output:**
```
📋 Loaded configuration with 59 production tags from ../plc_data/PCH01.csv
📊 Database initialized at production_v2.db
🔌 Connected to NATS at nats://10.109.10.8:4222
📡 Subscribed to plc.PCH01 for production monitoring
🚀 Shift Summary Service started (event-driven - shift boundary triggered)
   📡 NATS subscription: plc.PCH01
   🔄 Backfill enabled - will auto-fill missing runtime data
   📅 Calendar reconciliation enabled
🌐 API server starting on port 8082
   🌐 API endpoints: http://localhost:8082/api/...
```

**Then SILENT until 07:00 shift boundary!**

**At 07:00 you'll see:**
```
🔄 SHIFT CHANGE DETECTED: X -> Y (07:00 boundary)
⏳ Scheduling report generation for 07:03 (3-minute PLC finalization buffer)...
```

**Then at 07:03:**
```
⏰ 3-minute buffer elapsed - generating report for Shift_Day X
📊 DAILY REPORT SAVED for Shift_Day X
```

**If PLC was offline during report generation:**
```
⚠️ INCOMPLETE DATA DETECTED: Runtime values are zero but pouches exist - marking for backfill
✅ DAILY REPORT SAVED (INCOMPLETE - NEEDS BACKFILL):
   Date: 2026-01-18 | Index: 3 | Efficiency: 0.0% | Total Pouches: 42686
```

**When PLC reconnects (auto-backfill):**
```
🔄 BACKFILLING report for Date=2026-01-18, Shift_Day=3
✅ BACKFILL SUCCESS: Date=2026-01-18, Runtime=72548s, Pouches=42686, Efficiency=79.2%
```

**Key Features:**
- ❌ **NO MORE**: "📊 PRODUCTION SNAPSHOT: Saved data for Shift_Day X" every 5 minutes
- ✅ **NEW**: Silent operation - only activates at 07:00 shift boundaries (once per day)
- ✅ **NEW**: Auto-backfill missing runtime data when PLC reconnects
- ✅ **NEW**: Calendar-based reconciliation for data validation
- ✅ **Efficiency**: 288 writes/day → 1 write/day (99.7% reduction)

### 4. Start Production Reporting API
```powershell
cd "d:\Software Projects\opc_server\production_monitor"
.\start_reporting_api.bat
```
**Expected Output:**
```
Production Reporting API Server
================================
Port: 8084
Calendar DB: production_calendar.db
Downtime DB: ..\downtime_tracker\data\downtime_tracker.db
CORS Enabled: true

✓ API Server running on http://localhost:8084
✓ Health check: http://localhost:8084/api/health
✓ API docs: http://localhost:8084/api

Endpoints:
  GET /api/production/daily?date=YYYY-MM-DD
  GET /api/production/shift?date=YYYY-MM-DD&shift=day|night&equipment=VP1|VP2
  GET /api/production/weekly?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD
  GET /api/production/monthly?year=YYYY&month=MM
  GET /api/production/latest
  GET /api/downtime/events?date=YYYY-MM-DD&equipment=VP1|VP2&...
  GET /api/downtime/summary?start_date=YYYY-MM-DD&end_date=YYYY-MM-DD
```

**Key Features:**
- ✅ Unified data model merging production calendar + downtime tracker
- ✅ 7 main endpoints for production and downtime analytics
- ✅ Data quality scoring (0-100 completeness)
- ✅ Hierarchical integration (calendar primary, downtime enrichment)
- ✅ Flexible filtering (equipment, shift, date ranges)
- ✅ Pagination support for event queries

### 5. Start Downtime Tracker
```powershell
cd "d:\Software Projects\opc_server\downtime_tracker"
.\downtime_tracker_v2.exe
```
**Expected Output:**
- Starting Downtime Tracker Service v1.0.0
- Database initialized successfully (downtime_tracker.db)
- Loaded 22 downtime reasons across 4 categories
- Connected to NATS server at nats://10.109.10.8:4222
- Stoppage monitoring started - watching VP1_Stopped and VP2_Stopped
- **Streamlined Policy**: Records all stoppages >1 min, requires acknowledgment only for >10 min
- API server starting on port 8083
- REST API available at http://localhost:8083

### 6. Start Web Dashboard
```powershell
cd "d:\Software Projects\opc_server\dashboard"
.\dashboard_v5_embedded_analytics.exe
```
**Expected Output:**
- Connected to alarm database
- Connected to production database
- Web server starting on http://localhost:8081
- WebSocket endpoint available
- Dashboard includes Downtime Tracking page and **embedded Analytics** page
- **Features**: Dual-source data fetching (Dashboard API + Reporting API), VP2 unit conversion fix
- **Note**: Uses dynamic API URLs for network access

---

## 🌐 Access Points

### Web Dashboard
- **Local Access**: http://localhost:8081
- **Network Access**: http://10.109.10.197:8081
- **Alternative IPs**: 
  - http://192.168.0.199:8081
  - http://10.109.97.197:8081
  - http://10.109.99.197:8081
- **Pages**:
  - 📊 **Overview**: Equipment status overview
  - 🏭 **Production**: Real-time production monitoring
  - 📈 **Reports**: Daily/weekly production reports
  - � **Analytics**: Modern production analytics dashboard with charts and insights (opens in new tab)
  - �🚨 **Alarms**: Alarm management interface
  - 🏭 **Volpak 1/2**: Individual equipment details with shift performance
  - ⏸️ **Downtime Tracking**: Stoppage tracking with operator reason entry

### Production Reporting API
- **Local Access**: http://localhost:8084
- **Network Access**: http://10.109.10.197:8084
- **Health Check**: http://localhost:8084/api/health
- **API Documentation**: http://localhost:8084/api
- **Purpose**: Unified REST API for production and downtime analytics
- **Features**: 7 endpoints, data quality scoring, flexible filtering, pagination

---

## 🌐 API Endpoints

### Shift Summary Service API (Port 8082)

#### Health Check
```bash
GET http://localhost:8082/api/health
```
**Response**:
```json
{
  "status": "ok",
  "service": "shift_summary_service",
  "version": "3.0",
  "architecture": "event-driven",
  "database": "connected",
  "latest_shift_day": 3
}
```

#### Get Daily Production Reports
```bash
GET http://localhost:8082/api/production/days?limit=30
```
**Query Parameters**:
- `limit` (optional): Number of days to retrieve (default: 30, max: 365)

**Response**:
```json
{
  "limit": 30,
  "count": 15,
  "days": [
    {
      "date": "2026-01-12",
      "shift_day_index": 2,
      "vp1_day_shift_pouches": 24500,
      "vp1_night_shift_pouches": 29850,
      "vp1_total_pouches": 54350,
      "vp2_day_shift_pouches": 22100,
      "vp2_night_shift_pouches": 28983,
      "vp2_total_pouches": 51083,
      "total_pouches": 105433,
      "efficiency_percent": 79.1,
      "pouches_per_hour": 4393.0
    }
  ]
}
```

#### Get Latest Daily Report
```bash
GET http://localhost:8082/api/production/latest
```
**Returns**: Most recent shift summary report

**⚠️ REMOVED ENDPOINTS (No longer available in V3):**
- ~~`GET /api/production/current`~~ (no real-time snapshots)
- ~~`GET /api/production/snapshots`~~ (no snapshot table)

---

### Dashboard API (Port 8081)
```bash
# System Health
GET http://localhost:8081/api/v1/status

# Production Data (from production_days table only)
GET http://localhost:8081/api/v1/production/summary
GET http://localhost:8081/api/v1/production/days?limit=7

# Reports
GET http://localhost:8081/api/v1/production/reports/daily?date=2026-01-12
GET http://localhost:8081/api/v1/production/reports/weekly

# Alarms
GET http://localhost:8081/api/v1/alarms/active
GET http://localhost:8081/api/v1/alarms/history
```

**⚠️ Dashboard Changes:**
- Dashboard now gets real-time data directly from NATS WebSocket (not database)
- Database queries only for historical daily reports
- No more polling stale snapshot data

---

### Production Reporting API (Port 8084) ⭐ NEW

#### Health Check & Documentation
```bash
GET http://localhost:8084/api/health
GET http://localhost:8084/api                    # Self-documenting endpoint with examples
```

#### Daily Production Reports
```bash
# Complete daily report with all equipment
GET http://localhost:8084/api/production/daily?date=2026-01-27

# Filter by equipment
GET http://localhost:8084/api/production/daily?date=2026-01-27&equipment=VP1

# Exclude downtime events for smaller payload
GET http://localhost:8084/api/production/daily?date=2026-01-27&include_downtime=false
```

**Response includes:**
- Facility summary (total pouches, avg efficiency, runtime/downtime hours)
- Equipment breakdown (VP1, VP2)
- Shift-level metrics (day/night)
- Downtime details with events (when available)
- Data quality metrics (completeness score, coverage %)

#### Shift-Specific Reports
```bash
# Get day shift data for VP1
GET http://localhost:8084/api/production/shift?date=2026-01-27&shift=day&equipment=VP1

# Get night shift data for VP2
GET http://localhost:8084/api/production/shift?date=2026-01-27&shift=night&equipment=VP2
```

#### Aggregated Summaries
```bash
# Weekly summary
GET http://localhost:8084/api/production/weekly?start_date=2026-01-21&end_date=2026-01-27

# Monthly summary
GET http://localhost:8084/api/production/monthly?year=2026&month=1

# Latest available report
GET http://localhost:8084/api/production/latest
```

#### Downtime Events Query
```bash
# All events for a specific date and equipment
GET http://localhost:8084/api/downtime/events?date=2026-01-28&equipment=VP1

# Filter by shift with pagination
GET http://localhost:8084/api/downtime/events?date=2026-01-28&shift=day&limit=50&offset=0

# Filter by status and category
GET http://localhost:8084/api/downtime/events?date=2026-01-28&status=closed&category=Maintenance

# Events requiring acknowledgment
GET http://localhost:8084/api/downtime/events?requires_ack=true&equipment=VP2
```

**Query Parameters:**
- `date`: Single day filter (YYYY-MM-DD)
- `start_date`, `end_date`: Date range
- `equipment`: VP1 | VP2
- `shift`: day | night
- `status`: open | closed | acknowledged
- `category`: Filter by reason category
- `requires_ack`: true | false
- `limit`: Max results (default 100, max 1000)
- `offset`: Pagination offset

#### Downtime Summary by Category
```bash
# Daily downtime breakdown
GET http://localhost:8084/api/downtime/summary?start_date=2026-01-28&end_date=2026-01-28

# Weekly downtime analysis for VP1
GET http://localhost:8084/api/downtime/summary?start_date=2026-01-21&end_date=2026-01-27&equipment=VP1
```

**Response includes:**
- Total downtime hours and event count
- Breakdown by category (Maintenance, Material, Breakdown, etc.)
- Top reasons by occurrence and duration
- Acknowledgment statistics
- Untracked downtime percentage

**PowerShell Test Examples:**
```powershell
# Health check
Invoke-WebRequest -Uri 'http://localhost:8084/api/health' -UseBasicParsing

# Daily production
(Invoke-WebRequest -Uri 'http://localhost:8084/api/production/daily?date=2026-01-27' -UseBasicParsing).Content | ConvertFrom-Json

# Latest report
(Invoke-WebRequest -Uri 'http://localhost:8084/api/production/latest' -UseBasicParsing).Content | ConvertFrom-Json

# Downtime events
(Invoke-WebRequest -Uri 'http://localhost:8084/api/downtime/events?date=2026-01-28&limit=10' -UseBasicParsing).Content | ConvertFrom-Json
```

**Key Features:**
- 📊 **Hierarchical Data Merging**: Calendar DB (primary) + Downtime Tracker (enrichment)
- ✅ **Data Quality Tracking**: Completeness scores, coverage %, validation warnings
- 🔍 **Flexible Filtering**: Equipment, shift, date ranges, status, category
- 📄 **Pagination**: Handle large result sets efficiently
- 🌐 **CORS Enabled**: Browser-friendly for dashboard integration
- 📝 **Self-Documenting**: GET /api returns full API specification

**See Also:** [API Quick Reference](../../production_monitor/docs/API_Quick_Reference.md)

---

### Excel Export API (Port 8084) 📊✨ NEW

#### Daily Excel Report
```bash
# Download today's report
GET http://localhost:8084/api/export/excel/daily

# Download specific date
GET http://localhost:8084/api/export/excel/daily?date=2026-02-03

# PowerShell download
Invoke-WebRequest -Uri 'http://localhost:8084/api/export/excel/daily?date=2026-02-03' -OutFile "report.xlsx"
```

**Response:**
- Content-Type: `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`
- File download: `Production_Report_YYYY-MM-DD.xlsx`
- **Professional pre-formatted Excel template with:**
  - Report header with date/shift/timestamp
  - Production summary table (VP1, VP2, Facility)
  - Efficiency metrics with conditional formatting
  - Equipment status section
  - Detailed downtime events table
  - Auto-width columns, professional styling

#### Weekly Excel Report
```bash
# Download last 7 days
GET http://localhost:8084/api/export/excel/weekly

# Download custom date range
GET http://localhost:8084/api/export/excel/weekly?start_date=2026-01-27&end_date=2026-02-02

# PowerShell download
Invoke-WebRequest -Uri 'http://localhost:8084/api/export/excel/weekly?start_date=2026-01-27&end_date=2026-02-02' -OutFile "weekly_report.xlsx"
```

**Response:**
- File download: `Weekly_Report_YYYY-MM-DD_to_YYYY-MM-DD.xlsx`
- **Includes:**
  - Weekly summary dashboard (total pouches, avg efficiency, rate)
  - Daily breakdown table (7 days)
  - Downtime analysis by category
  - Trend indicators

**Features:**
✅ **Template-Based**: Pre-formatted professional Excel layouts  
✅ **High Performance**: 130ms generation time (10x faster than Python)  
✅ **Auto-Population**: Preserves all formatting while filling data  
✅ **Browser Download**: Open URL directly to download report  
✅ **Customizable**: Edit templates with logos/colors without code changes  

**Template Locations:**
- Daily: `production_monitor/templates/daily_production_template.xlsx`
- Weekly: `production_monitor/templates/weekly_production_template.xlsx`

**Browser Access:**
```
http://localhost:8084/api/export/excel/daily?date=2026-02-03
http://localhost:8084/api/export/excel/weekly?start_date=2026-01-27&end_date=2026-02-02
```

**Batch Export (PowerShell):**
```powershell
# Export all January reports
1..31 | ForEach-Object {
    $date = "2026-01-$('{0:D2}' -f $_)"
    Invoke-WebRequest -Uri "http://localhost:8084/api/export/excel/daily?date=$date" `
        -OutFile "reports\Report_$date.xlsx" -ErrorAction SilentlyContinue
}
```

**See Also:** [Excel Export Guide](../../production_monitor/docs/Excel_Export_Guide.md)

---

### Downtime Tracker API (Port 8083)
```bash
# Health Check
GET http://localhost:8083/api/downtime/health

# Active Stoppages
GET http://localhost:8083/api/downtime/active

# Downtime Reasons (22 reasons across 4 categories)
GET http://localhost:8083/api/downtime/reasons

# Recent Downtime History
GET http://localhost:8083/api/downtime/recent?hours=24&equipment=VP1

# Acknowledge Stoppage (POST)
POST http://localhost:8083/api/downtime/acknowledge
Content-Type: application/json
{
  "event_id": 1,
  "reason_category": "Pouch Machine",
  "reason_detail": "Machine Jam",
  "operator_id": "OP-123",
  "comment": "Pouch stuck in sealing jaws - cleared"
}

# Current Shift Summary
GET http://localhost:8083/api/downtime/summary/shift

# Daily Downtime Report
GET http://localhost:8083/api/downtime/report/daily?date=2026-01-12
```

---

## � Backfill System (Auto-Recovery)

### Overview
The Shift Summary Service includes automatic backfill capability to handle scenarios where the PLC is temporarily offline during report generation. The system uses **calendar-based arrays** (Active_Index 1-31) for full month coverage.

### How It Works
1. **Report Generation at 07:00**: System attempts to read runtime data from PLC
2. **If PLC Offline**: Report saved with `needs_backfill = 1` flag, efficiency shows 0%
3. **Auto-Backfill**: Every hour, service checks for incomplete reports (within current month)
4. **When PLC Reconnects**: Missing runtime data automatically filled in from calendar arrays, efficiency recalculated

### Expected Log Messages

**Incomplete Report (PLC Offline):**
```
⚠️ INCOMPLETE DATA DETECTED: Runtime values are zero but pouches exist - marking for backfill
✅ DAILY REPORT SAVED (INCOMPLETE - NEEDS BACKFILL):
   Date: 2026-01-18 | Index: 3 | Efficiency: 0.0% | Total Pouches: 42686
```

**Successful Backfill:**
```
🔄 BACKFILLING report for Date=2026-01-18, Shift_Day=3
✅ BACKFILL SUCCESS: Date=2026-01-18, Runtime=72548s, Pouches=42686, Efficiency=79.2%
```

**Hourly Status Check:**
```
📊 STATUS: Latest report - Date: 2026-01-18 | Shift_Day: 3 | Total Pouches: 42686 | Efficiency: 79.2%
🔄 BACKFILL: Found 0 incomplete reports within 7-day window
```

### Check Reports Needing Backfill
```powershell
# Using API endpoint (Recommended)
cd "d:\Software Projects\opc_server\production_monitor"
(Invoke-WebRequest -Uri 'http://localhost:8082/api/production/days?limit=30' -UseBasicParsing).Content | ConvertFrom-Json | Select-Object -ExpandProperty days | Where-Object {$_.needs_backfill -eq $true}

# Using existing migration tool
cd "d:\Software Projects\opc_server\production_monitor\tools"
go run migrate_backfill.go
```

### Manual Backfill Tool (For Historical Data Recovery)
If reports have zero runtime due to bugs or PLC issues, use the manual backfill tool:

```powershell
cd "d:\Software Projects\opc_server\production_monitor\tools"

# Backfill a specific date
go run manual_backfill.go -date 2026-02-01

# Custom database path
go run manual_backfill.go -date 2026-02-01 -db "../custom_path/production_v2.db"

# Custom NATS server
go run manual_backfill.go -date 2026-02-01 -nats "nats://custom-server:4222"
```

**What it does:**
- Connects to NATS to get current PLC data
- Reads calendar arrays for the specified date (using day-of-month as index)
- Recalculates runtime, downtime, efficiency, and pouches/hour
- Updates database with correct values
- Sets `needs_backfill = 0` to prevent auto-backfill loops

**Example output:**
```
📊 Found Report:
   Date:            2026-02-01
   Current Runtime: 0 seconds (0.0 hours)
   Total Pouches:   130142

📈 Calculated Metrics:
   Total Runtime:      132678 sec (36.9 hours)
   Efficiency:         76.79%
   
🎉 BACKFILL COMPLETE!
   Runtime:    36.9 hours (was: 0.0 hours)
   Efficiency: 76.79% (was: 0.0%)
```

**Use cases:**
- Recovering data after the scientific notation parsing bug (pre-v5.3)
- Filling in reports generated when PLC arrays were not yet populated
- Correcting reports with partial data due to PLC communication issues

### Troubleshooting Backfill

**Reports not backfilling:**
1. Verify PLC connectivity:
   ```powershell
   ping 10.109.99.120
   ```

2. Check NATS is receiving PLC data:
   ```powershell
   cd "d:\Software Projects\opc_server\clients\nats"
   go run nats_client.go -topic plc.PCH01
   ```
   (Should see continuous tag updates including runtime arrays)

3. Verify service is running and check logs for backfill attempts
4. **Note**: Reports use **calendar-based arrays** (Active_Index 1-31) for full month coverage - all days in current month can be backfilled

### Command-Line Flags
```powershell
# Standard operation (backfill and calendar reconciliation enabled by default)
.\production_monitor_v4_calendar.exe -nats nats://10.109.10.8:4222 -port 8082

# Verbose logging
.\production_monitor_v4_calendar.exe -nats nats://10.109.10.8:4222 -port 8082 -verbose

# Custom database paths
.\production_monitor_v4_calendar.exe -nats nats://10.109.10.8:4222 -port 8082 -db custom_production.db -calendar-db custom_calendar.db

# Disable calendar reconciliation (not recommended)
.\production_monitor_v4_calendar.exe -nats nats://10.109.10.8:4222 -port 8082 -calendar=false
```

**Available Flags:**
- `-nats`: NATS server URL (default: nats://localhost:4222)
- `-port`: API server port (default: 8082)
- `-db`: SQLite database path (default: production_v2.db)
- `-config`: PCH01.csv configuration path (default: ../plc_data/PCH01.csv)
- `-verbose`: Enable verbose logging (default: false)
- `-calendar`: Enable calendar-based reconciliation (default: true)
- `-calendar-db`: Calendar reconciliation database path (default: production_calendar.db)

---

## �🔍 Health Check Commands

### Verify PLC Data Flow
```powershell
cd "d:\Software Projects\opc_server\clients\nats"
go run nats_client.go -topic plc.PCH01
```
**Should Show**: Live NATS messages with 68 tags including Shift_Day

### Check Production Database (V3 Schema)

#### Quick Database Query (Pure Go)
```powershell
cd "d:\Software Projects\opc_server\production_monitor"

# View last 10 production reports (all columns)
go run production_log_query.go
```

#### Using API Endpoints (Recommended)
```powershell
# Get latest production report (JSON)
(Invoke-WebRequest -Uri 'http://localhost:8082/api/production/latest' -UseBasicParsing).Content | ConvertFrom-Json

# Get last 7 days
(Invoke-WebRequest -Uri 'http://localhost:8082/api/production/days?limit=7' -UseBasicParsing).Content | ConvertFrom-Json

# Get specific date from Reporting API
(Invoke-WebRequest -Uri 'http://localhost:8084/api/production/daily?date=2026-02-03' -UseBasicParsing).Content | ConvertFrom-Json
```

#### Advanced Queries (Create Custom Go Scripts)
```go
// Example: query_backfill.go - Check reports needing backfill
package main
import (
    "database/sql"
    "fmt"
    "log"
    _ "modernc.org/sqlite"
)
func main() {
    db, _ := sql.Open("sqlite", "production_v2.db")
    defer db.Close()
    rows, _ := db.Query(`SELECT date, total_pouches, efficiency_percent, needs_backfill 
                          FROM production_days WHERE needs_backfill = 1 ORDER BY date DESC`)
    defer rows.Close()
    for rows.Next() {
        var date string
        var pouches, efficiency int
        var needsBackfill bool
        rows.Scan(&date, &pouches, &efficiency, &needsBackfill)
        fmt.Printf("%s | Pouches: %d | Efficiency: %d%% | Needs Backfill: %v\n", 
                   date, pouches, efficiency, needsBackfill)
    }
}
```

```powershell
# Run custom query
go run query_backfill.go
```

**Should Show**: Daily production reports (NOT snapshots)

**⚠️ Removed Table:**
- `current_production` table no longer exists in V3

**💡 Tip**: For complex queries, use the API endpoints (ports 8082, 8084) which are already running and return clean JSON data.

### Test API Response
```powershell
# Dashboard API
(Invoke-WebRequest -Uri 'http://localhost:8081/api/v1/status' -UseBasicParsing).Content | ConvertFrom-Json

# Shift Summary Service API
(Invoke-WebRequest -Uri 'http://localhost:8082/api/health' -UseBasicParsing).Content | ConvertFrom-Json
(Invoke-WebRequest -Uri 'http://localhost:8082/api/production/days?limit=7' -UseBasicParsing).Content | ConvertFrom-Json
(Invoke-WebRequest -Uri 'http://localhost:8082/api/production/latest' -UseBasicParsing).Content | ConvertFrom-Json

# Production Reporting API (NEW)
(Invoke-WebRequest -Uri 'http://localhost:8084/api/health' -UseBasicParsing).Content | ConvertFrom-Json
(Invoke-WebRequest -Uri 'http://localhost:8084/api/production/latest' -UseBasicParsing).Content | ConvertFrom-Json
(Invoke-WebRequest -Uri 'http://localhost:8084/api/production/daily?date=2026-02-03' -UseBasicParsing).Content | ConvertFrom-Json
(Invoke-WebRequest -Uri 'http://localhost:8084/api/downtime/events?date=2026-02-03&limit=10' -UseBasicParsing).Content | ConvertFrom-Json

# Downtime Tracker API
(Invoke-WebRequest -Uri 'http://localhost:8083/api/downtime/health' -UseBasicParsing).Content | ConvertFrom-Json
(Invoke-WebRequest -Uri 'http://localhost:8083/api/downtime/active' -UseBasicParsing).Content | ConvertFrom-Json

# Quick test without JSON parsing (shows HTTP status)
curl http://localhost:8082/api/health
curl http://localhost:8084/api/health
```

---

## 📁 Quick Build Commands

### Rebuild All Executables
```powershell
# PLC Monitor
cd "d:\Software Projects\opc_server"
go build -buildvcs=false -o plc_monitor_new.exe main.go

# Alarm Manager
cd "d:\Software Projects\opc_server\alarm_manager"
go build -buildvcs=false -o alarm_manager_production.exe .

# Shift Summary Service (Production Monitor V4 with Calendar Array Support)
cd "d:\Software Projects\opc_server\production_monitor"
go build -buildvcs=false -o production_monitor_v4_calendar_fixed.exe main.go

# Production Reporting API (NEW)
cd "d:\Software Projects\opc_server\production_monitor\cmd\reporting_api"
go build -buildvcs=false -o reporting_api.exe .

## 🏗️ Build and Inspect Production Logs (Quick Reference)

### Build Production Monitor V4 with Calendar Reconciliation
```powershell
cd "d:\Software Projects\opc_server\production_monitor"
go build -buildvcs=false -o production_monitor_v4_calendar.exe main.go
```

### Query Production Logs (SQLite)
```powershell
cd "d:\Software Projects\opc_server\production_monitor"
sqlite3 production_v2.db "SELECT * FROM production_days ORDER BY date DESC LIMIT 10;"
```

### Seed Database with Test Data 🌱

#### Production Data Seeding
```powershell
# Generate 30 days of realistic production data (for dashboard testing)
cd "d:\Software Projects\opc_server\production_monitor\tools"
go run seed_production_data.go -days 30

# Generate 90 days and clear existing data
go run seed_production_data.go -days 90 -clear

# Custom database path
go run seed_production_data.go -days 60 -db "C:\custom\path\production_v2.db"
```

**What it generates:**
- Realistic VP1 and VP2 production data (day/night shifts)
- Target efficiency: VP1 ~85%, VP2 ~80% (with variance)
- Production rates: VP1 ~35 pouches/min, VP2 ~32 pouches/min
- Random downtime events for realistic efficiency spreads
- 5% of records randomly marked as needing backfill
- Automatically skips dates that already exist in database

#### Downtime Data Seeding
```powershell
# Generate 30 days of realistic downtime events (for Analytics page testing)
cd "d:\Software Projects\opc_server\downtime_tracker\tools"
go run seed_downtime_data.go -days 30

# Generate 90 days and clear existing data
go run seed_downtime_data.go -days 90 -clear

# Custom database path
go run seed_downtime_data.go -days 60 -db "../custom/path/downtime_tracker.db"
```

**What it generates:**
- 3-8 downtime events per equipment per day (VP1 and VP2)
- 22 realistic downtime reasons across 4 categories
- Duration variance: 70% short (2-5min), 25% medium (6-15min), 5% long (16+min)
- Acknowledgment status: ~70% acknowledged for events >10min
- Mixed day/night shift distribution (07:00-19:00 / 19:00-07:00)
- Operator names and optional comments
- Automatically skips dates that already exist in database

#### Combined Workflow (Complete Analytics Testing)
```powershell
# Seed both production and downtime data together
cd "d:\Software Projects\opc_server\production_monitor\tools"
go run seed_production_data.go -days 30 -clear

cd "d:\Software Projects\opc_server\downtime_tracker\tools"
go run seed_downtime_data.go -days 30 -clear
```

**Use cases:**
- Test dashboard visualizations with historical data
- Verify weekly/monthly report aggregations
- Test efficiency trend charts and downtime breakdowns
- Validate production analytics calculations
- Test Analytics page with combined production + downtime data
- Demonstrate system capabilities to stakeholders

**See also**: [SEEDING_GUIDE.md](../../production_monitor/tools/SEEDING_GUIDE.md) for comprehensive documentation

# Downtime Tracker V2 (Streamlined Policy)
cd "d:\Software Projects\opc_server\downtime_tracker"
go build -buildvcs=false -o downtime_tracker_v2.exe .

# Dashboard V5 Embedded Analytics (Dual-source data + VP2 unit conversion fix)
cd "d:\Software Projects\opc_server\dashboard"
go build -buildvcs=false -o dashboard_v5_embedded_analytics.exe .
```

---

## 🛠️ Process Management

### Find Running Processes
```powershell
# Find all system components
Get-Process | Where-Object {$_.ProcessName -match "plc_monitor|alarm_manager|production_monitor|reporting_api|downtime_tracker|dashboard"} | Select-Object ProcessName, Id, StartTime, @{Name='Memory(MB)';Expression={[math]::Round($_.WorkingSet64/1MB,2)}}

# Find specific process
Get-Process | Where-Object {$_.ProcessName -eq "production_monitor"} | Select-Object ProcessName, Id, StartTime
Get-Process | Where-Object {$_.ProcessName -eq "reporting_api"} | Select-Object ProcessName, Id, StartTime
```

### Kill a Process
```powershell
# Kill by Process ID
Stop-Process -Id <PROCESS_ID> -Force

# Kill by name (kills all matching)
Stop-Process -Name "production_monitor" -Force

# Example: Kill old production monitor before starting V3
Get-Process | Where-Object {$_.ProcessName -eq "production_monitor"} | Stop-Process -Force
```

### Kill All System Processes
```powershell
# Stop all PCH01 system components
Get-Process | Where-Object {$_.ProcessName -match "plc_monitor|alarm_manager|production_monitor|reporting_api|downtime_tracker|dashboard"} | Stop-Process -Force
```

### Restart Shift Summary Service
```powershell
# Stop old version
Get-Process | Where-Object {$_.ProcessName -match "production_monitor"} | Stop-Process -Force -ErrorAction SilentlyContinue
# Start new V4 Fixed version with calendar array support
cd "d:\Software Projects\opc_server\production_monitor"
Start-Process powershell -ArgumentList "-NoExit", "-Command", "cd 'd:\Software Projects\opc_server\production_monitor' ; .\production_monitor_v4_calendar_fixed.exe -nats nats://10.109.10.8:4222 -port 8082 -verbose"
```
## Stop Dashboard process
Get-Process | Where-Object {$_.ProcessName -match "dashboard"} | Stop-Process -Force ; Write-Host "✅ Dashboard processes stopped"

---

## 🚨 Troubleshooting

### Connection Issues
```powershell
# Check NATS server connectivity
ping 10.109.10.8

# Check PLC connectivity  
ping 10.109.99.120

# Check if ports are listening
netstat -ano | findstr :8081  # Dashboard
netstat -ano | findstr :8082  # Shift Summary Service
netstat -ano | findstr :8083  # Downtime Tracker
netstat -ano | findstr :8084  # Production Reporting API

# Test network access from another PC
curl http://10.109.10.197:8081/api/v1/status
curl http://10.109.10.197:8082/api/health
curl http://10.109.10.197:8084/api/health
```

### Firewall Configuration
```powershell
# Add Windows Firewall rules for all services
netsh advfirewall firewall add rule name="PCH01 Dashboard" dir=in action=allow protocol=TCP localport=8081
netsh advfirewall firewall add rule name="PCH01 Shift Summary" dir=in action=allow protocol=TCP localport=8082
netsh advfirewall firewall add rule name="PCH01 Downtime Tracker" dir=in action=allow protocol=TCP localport=8083
netsh advfirewall firewall add rule name="PCH01 Reporting API" dir=in action=allow protocol=TCP localport=8084

# Verify firewall rules
netsh advfirewall firewall show rule name=all | findstr "PCH01"
```

### Database Issues
```powershell
# Reset production database (V3) - safe because no continuous snapshots
cd "d:\Software Projects\opc_server\production_monitor"
rm production_v2.db
# Restart shift summary service to recreate (will only write at next 07:00 shift boundary)
```

### Common Error Solutions
| Error | Solution |
|-------|----------|
| `NATS connection refused` | Verify NATS server running on 10.109.10.8:4222 |
| `PLC connection timeout` | Check PCH01 PLC accessibility at 10.109.99.120 |
| `Port 8082 in use` | Kill existing production_monitor process |
| `Database locked` | Stop shift summary service, delete .db file, restart |
| `Shift_Day not changing` | Verify PLC Shift_Day tag updates at 07:00 daily |
| `No daily reports generated` | Check logs for "SHIFT CHANGE DETECTED" at 07:00 |
| `Reports showing 0% efficiency` | PLC may have been offline - service will auto-backfill when PLC reconnects |
| `Pouches exist but runtime=0` | **FIXED in V5.3**: Was scientific notation parsing bug. Use manual_backfill.go to recover historical data. See [TAG_MISMATCH_ANALYSIS.md](../../production_monitor/TAG_MISMATCH_ANALYSIS.md) and [TROUBLESHOOTING_ZERO_RUNTIME.md](../../production_monitor/TROUBLESHOOTING_ZERO_RUNTIME.md) |
| `Backfill not working` | Verify PLC accessibility (ping 10.109.99.120) and check for backfill logs |
| `Active_Index tag not found` | Verify PLC is populating calendar arrays (VP1_DS_Runtime[1-31]) instead of old Shift_Day arrays |
| `Old V2 still running` | Use `Get-Process` to find old production_monitor and kill with `-Force` |
| `Scientific notation parse error` | **FIXED in V5.3**: Large runtime values (31M+ ms) failed ParseInt. Now using ParseFloat. Rebuild with latest code |

### Troubleshooting Resources

**Production Reports with Missing Data:**
- 📘 [TROUBLESHOOTING_ZERO_RUNTIME.md](../../production_monitor/TROUBLESHOOTING_ZERO_RUNTIME.md) - Comprehensive guide for reports with pouches but zero runtime/efficiency
- 📘 [README_Backfill_System.md](../../production_monitor/README_Backfill_System.md) - How automatic backfill works and limitations

**Key Diagnostics:**
```powershell
# Check for incomplete reports
Invoke-WebRequest -Uri "http://localhost:8082/api/production/days?limit=7" | 
  Select-Object -ExpandProperty Content | ConvertFrom-Json | 
  Select-Object -ExpandProperty data | 
  Where-Object {$_.total_runtime -eq 0 -and $_.total_pouches -gt 0}

# View backfill queue
# (requires SQLite tool or Go query program)
```

---

## 📊 System Status Indicators

### Healthy System ✅ (V3 Event-Driven)
- **PLC Monitor**: 68 tags streaming every second to NATS
- **Shift Summary Service**: Idle, monitoring for Shift_Day changes, API server on port 8082
- **Dashboard**: Web interface loads at localhost:8081, WebSocket shows live NATS data
- **Live Data**: VP1/VP2 status showing correctly (direct from NATS, not database)
- **Database**: Production reports accumulating in production_days table (1 per day)
- **APIs**: Shift Summary API responding with historical daily reports

### Data Flow Verification (V3)
1. **PLC → NATS**: Check with NATS client (`go run nats_client.go`)
2. **NATS → Shift Summary Service**: Look for "🔄 SHIFT CHANGE DETECTED" at 07:00
3. **Shift Summary → Database**: Look for "📊 DAILY REPORT SAVED" at 07:03 (3-min buffer)
4. **NATS → Dashboard**: Real-time WebSocket updates (bypasses database for live data)
5. **Database → Dashboard**: Historical reports only (daily/weekly summaries)

### What's Different in V3:
- ❌ **NO MORE**: Continuous snapshot processing
- ❌ **NO MORE**: 5-minute database writes
- ❌ **NO MORE**: `current_production` table
- ✅ **NEW**: Event-driven activation (only at shift boundaries)
- ✅ **NEW**: 99.7% reduction in database activity
- ✅ **NEW**: Dashboard gets real-time data from NATS WebSocket

---

## ⚡ One-Click Startup Script V3

Create `start_production_system_v3.bat`:
```batch
@echo off
echo Starting PCH01 Production Monitoring System V3 (Shift Summary Architecture)...
echo.

start "PLC Monitor" cmd /k "cd /d "d:\Software Projects\opc_server" && .\plc_monitor_new.exe"
echo [1/5] PLC Monitor started
timeout /t 5

start "Alarm Manager" cmd /k "cd /d "d:\Software Projects\opc_server\alarm_manager" && .\alarm_manager_production.exe"
echo [2/5] Alarm Manager started
timeout /t 5

start "Shift Summary Service" cmd /k "cd /d "d:\Software Projects\opc_server\production_monitor" && .\production_monitor_v4_calendar_fixed.exe -nats nats://10.109.10.8:4222 -port 8082 -verbose"
echo [3/6] Shift Summary Service started (event-driven mode with calendar array support)
timeout /t 5

start "Production Reporting API" cmd /k "cd /d "d:\Software Projects\opc_server\production_monitor" && .\start_reporting_api.bat"
echo [4/6] Production Reporting API started (unified production and downtime analytics)
timeout /t 5

start "Downtime Tracker" cmd /k "cd /d "d:\Software Projects\opc_server\downtime_tracker" && .\downtime_tracker_v2.exe"
echo [5/6] Downtime Tracker started (Streamlined Policy: >1min recorded, >10min requires reason)
timeout /t 5

start "Dashboard" cmd /k "cd /d "d:\Software Projects\opc_server\dashboard" && .\dashboard_v5_embedded_analytics.exe"
echo [6/6] Dashboard started (Dual-source data + Embedded Analytics)
echo.

echo ========================================
echo System startup complete!
echo ========================================
echo Dashboard:              http://localhost:8081
echo Shift Summary API:      http://localhost:8082
echo Downtime Tracker:       http://localhost:8083
echo Production Reports API: http://localhost:8084  (NEW)
echo.
echo Architecture: Event-Driven (Shift Boundary Reporting)
echo Daily reports generated at 07:00 shift boundaries
echo Production Reporting API: Unified analytics endpoint
echo.
pause
```

---

## 📈 Production Data Structure (V3)

### Key Tags Monitored
- **Equipment Status**: VP1_Running, VP1_Stopped, VP2_Running, VP2_Stopped
- **Production Counts**: VP1/VP2 Day/Night shift pouch arrays (indexed by Shift_Day)
- **Timing**: Runtime and downtime accumulators
- **Shift Control**: **Shift_Day** index (0-6) for production cycles - **critical trigger**

### Database Tables (V3 Schema)
- **production_days**: Daily shift summaries (1 record per day, written at 07:00)
- **downtime_events**: Equipment downtime tracking
- **downtime_reasons**: 22 predefined stoppage reasons
- **downtime_acknowledgments**: Operator reason entries

**🗑️ REMOVED in V3:**
- ~~`current_production`~~ - No longer needed (no snapshots)

### Report Generation Logic
```
07:00:00 - Shift_Day changes from X to Y (PLC controlled)
07:00:01 - Shift Summary Service detects change
07:00:02 - Service schedules report for 07:03 (3-min PLC buffer)
07:03:00 - Service reads array data for completed Shift_Day (X)
07:03:01 - Calculates efficiency metrics
07:03:02 - Writes single production_days record
07:03:03 - Goes back to sleep until next shift boundary
```

### Report Types Available
- **Daily Reports**: Generated automatically at 07:00, stored in production_days table
- **Weekly Reports**: Aggregation of daily reports for trend analysis
- **Real-time**: Live equipment status from NATS WebSocket (not database)

---

## 🎯 Quick Verification Checklist (V3)

- [ ] PLC Monitor: Connected to PCH01, streaming 68 tags to NATS
- [ ] Alarm Manager: Processing alarms, database active
- [ ] Shift Summary Service: Subscribed to NATS, monitoring Shift_Day, API on port 8082
- [ ] **Production Reporting API**: Health check responds, 7 endpoints operational, port 8084 ⭐ NEW
- [ ] Downtime Tracker: Monitoring VP1/VP2 stoppages, API on port 8083
- [ ] Dashboard: Web interface accessible, WebSocket receiving live NATS data
- [ ] Production Page: VP1/VP2 status updates in real-time (from NATS, not DB)
- [ ] Downtime Page: Stoppage tracking, reason entry modal working
- [ ] Reports Page: Displaying historical daily reports from production_days table
- [ ] API Endpoints: All services returning valid JSON responses
- [ ] **Reporting API Data Quality**: Completeness scores calculated, coverage % tracked ⭐ NEW
- [ ] No continuous snapshot logs (should be quiet except at 07:00)

**System Ready (V3)**: All components operational, minimal database activity! 🟢

---

## � Downtime Tracker - Streamlined Policy

### Recording Rules (Reduces Operator Burden)

| Stoppage Duration | Recorded in DB? | Requires Acknowledgment? | Dashboard Alert? |
|-------------------|-----------------|--------------------------|------------------|
| < 1 minute | ❌ No | ❌ No | ❌ No |
| 1-10 minutes | ✅ Yes | ❌ No | ❌ No |
| > 10 minutes | ✅ Yes | ✅ Yes | 🔴 Yes |

### Key Benefits
- **All stoppages >1 minute**: Automatically recorded for production analytics
- **Only stoppages >10 minutes**: Require operator reason entry (reduces interruptions)
- **Under 1 minute**: Ignored (normal operation, prevents database clutter)

### Operator Workflow
1. **Short Stoppage (3 min)**: Equipment stops → Automatically recorded → No action needed ✅
2. **Medium Stoppage (8 min)**: Equipment stops → Recorded → No action needed ✅  
3. **Long Stoppage (15 min)**: Equipment stops → Recorded → 🔴 Alert appears → Operator enters reason

### Configuration Thresholds
```json
{
  "min_stoppage_duration": 60,        // 1 minute - minimum to record
  "acknowledgment_threshold": 600,    // 10 minutes - requires reason entry
  "acknowledgment_timeout": 5         // 5 minutes - warning threshold
}
```

### Dashboard Changes (V4)
- **Alert Banner**: "X Stoppages Over 10 Minutes Require Acknowledgment"
- **Active Table**: Shows only stoppages >10 minutes without reasons
- **History Table**: Shows all recorded stoppages (including 1-10 minute events)

See [STREAMLINED_POLICY.md](../../downtime_tracker/STREAMLINED_POLICY.md) for complete documentation.

---

## �📞 Support Information

### File Locations
- **Config**: `plc_monitor/bin/plc_data/PCH01.csv`
- **Production DB**: `production_monitor/production_v2.db` (V3 schema: production_days only)
- **Alarm DB**: `alarm_manager/alarm_data.db`
- **Downtime DB**: `downtime_tracker/data/downtime_tracker.db`
- **Web Files**: `dashboard/static/`

### Log Files & Monitoring
- **PLC Monitor**: Continuous tag streaming logs
- **Shift Summary Service**: 
  - Quiet operation (no continuous logging)
  - "🔄 SHIFT CHANGE DETECTED" at 07:00
  - "⏳ Waiting 10 seconds for PLC to finalize arrays..."
  - "📊 DAILY REPORT SAVED for Shift_Day X" at 07:00:10
- **Downtime Tracker**: Stoppage detections and acknowledgments
- **Dashboard**: WebSocket connection status, API requests

### Network Requirements
- **NATS Server**: 10.109.10.8:4222 (critical for all services)
- **PCH01 PLC**: 10.109.99.120 (must be accessible)
- **Dashboard Server**: Binds to 0.0.0.0:8081 (accessible from network)
- **Shift Summary API**: Binds to 0.0.0.0:8082
- **Downtime Tracker API**: Binds to 0.0.0.0:8083
- **Recommended Network Access**: http://10.109.10.197:808x

---

## 🔄 Migration from V2 to V3

### Key Changes
1. **Production Monitor → Shift Summary Service** (conceptual rename)
2. **Removed**: `current_production` table and all snapshot logic
3. **Changed**: Event-driven operation (shift boundaries only)
4. **Impact**: 99.7% reduction in database writes (288/day → 1/day)

### Migration Steps
1. Stop all V2 services
2. Backup existing `production_v2.db`
3. Delete `production_v2.db` (or let V3 auto-migrate)
4. Start V3 services
5. Verify Shift_Day monitoring at next 07:00 boundary

### Backward Compatibility
- API endpoints for daily reports unchanged
- Database name unchanged (production_v2.db)
- Dashboard displays remain functional (now uses NATS WebSocket for live data)

---

## 🏗️ Architecture Comparison

| Feature | V2 (Old) | V3 (New) |
|---------|----------|----------|
| **Database Writes** | 288/day (every 5 min) | 1/day (at 07:00) |
| **Current Production Table** | ✅ Exists | ❌ Removed |
| **Operation Mode** | Continuous polling | Event-driven |
| **Real-time Dashboard Data** | Stale DB queries | Live NATS WebSocket |
| **Efficiency** | Over-engineered | Optimized |
| **Primary Purpose** | Snapshot collection | Shift reporting |

---

**Last Updated**: February 4, 2026  
**Branch**: main  
**Version**: 5.3 (Shift Summary + Auto-Backfill + **Calendar Array Fix** + **Scientific Notation Fix** + Calendar Reconciliation + Unified Reporting API + **Dual-Source Dashboard** + **Analytics Fix**)  
**Executables**: 
- `production_monitor_v4_calendar_fixed.exe` (Built: Feb 4, 2026 08:10) ⭐ **FIXED: Scientific notation parsing bug**
- `reporting_api.exe` (Built: Feb 4, 2026) ⭐ **FIXED: Equipment field in downtime events**
- `dashboard_v5_embedded_analytics.exe` (Built: Feb 3, 2026) ⭐ UPDATED with analytics.js v13
**Status**: Production-Ready ✅  
**Critical Fixes**: 
- ✅ **NEW**: Fixed JSON scientific notation parsing (3.1170404e+07) - was causing zero runtime in reports
- ✅ Production Monitor now reads calendar arrays (VP1_DS_Runtime[1-31]) instead of deprecated Shift_Day arrays
- ✅ Changed ParseInt to ParseFloat for handling large runtime values (31+ million milliseconds)
- ✅ Reporting API now includes equipment name in downtime events JSON response
- ✅ Analytics page downtime table now displays VP1/VP2 correctly with all fields populated
- ✅ Manual backfill tool created for historical data recovery ([manual_backfill.go](../../production_monitor/tools/manual_backfill.go))  

**Key Architecture Changes**: 
- ✅ Event-driven shift boundary reporting (Phase 1 complete)
- ✅ Removed current_production table (Phase 1b complete)
- ✅ 99.7% reduction in database writes
- ✅ Dashboard uses NATS WebSocket for real-time data
- ✅ Auto-backfill system - recovers missing runtime data when PLC reconnects (handles laptop mobility)
- ✅ Calendar-based reconciliation for data validation
- ✅ Streamlined downtime policy - records all >1min, requires acknowledgment only >10min
- ✅ Downtime Tracker V2 with configurable thresholds
- ✅ Dashboard V4 with updated downtime UI
- ✅ Robust offline operation - reports generated without PLC, backfilled automatically
- ✅ **NEW: Production Reporting API** - Unified REST API merging calendar DB + downtime tracker (Port 8084)
  - ✅ 7 main endpoints (daily, shift, weekly, monthly, latest, events, summary)
  - ✅ Data quality scoring and validation
  - ✅ Hierarchical data integration (calendar primary, downtime enrichment)
  - ✅ Flexible filtering and pagination
  - ✅ 1,600+ lines of Go code (models, utils, transform, DB clients, service, handlers)
- ✅ **Dashboard V5 Updates** (Feb 2-3, 2026):
  - ✅ Dual-source data fetching (Dashboard API + Reporting API for Production page)
  - ✅ Fixed VP2 unit conversion bug (milliseconds → seconds for previous day data)
  - ✅ Fixed Production page efficiency display (0% → correct values from Reporting API)
  - ✅ Fixed VP2 runtime display (19041h → 19h with proper unit conversion)
  - ✅ Combined Daily Production metrics from Reporting API
  - ✅ Cache-busting system (v=12) for JavaScript files
- ⏳ Phase 2: Complete dashboard integration with Reporting API (in progress)
- ⏳ Phase 3: Report generation and email delivery (pending)
- ⏳ Phase 4: Dashboard as thin API consumer (pending)

**Downtime Policy**: Records stoppages >1 minute, requires acknowledgment only for stoppages >10 minutes (reduces operator burden)

**Backfill System**: Automatically recovers missing runtime data for reports generated when PLC is offline (current month coverage via calendar arrays, hourly retry)
