# Downtime Tracker Service

## Overview
Standalone service for tracking production stoppages with operator-provided reasons. Monitors VP1_Stopped and VP2_Stopped PLC tags to detect equipment downtime and enables root cause analysis.

## Version
**v1.0.0** - Phase 1 (Foundation) Complete

## Features
- ✅ SQLite database with complete schema
- ✅ Pre-populated downtime reason categories
- ✅ Equipment stoppage detection (VP1, VP2)
- ✅ Configurable via JSON or defaults
- ⏳ NATS tag monitoring (Phase 2)
- ⏳ REST API endpoints (Phase 3)
- ⏳ Daily report generation (Phase 5)

## Project Structure
```
downtime_tracker/
├── main.go                 # Service entry point
├── go.mod                  # Go dependencies
├── config/
│   └── config.go           # Configuration management
├── database/
│   └── database.go         # SQLite operations
├── models/
│   └── downtime.go         # Data structures
├── monitor/
│   └── (Phase 2)           # Tag monitoring logic
├── api/
│   └── (Phase 3)           # REST API handlers
├── reports/
│   └── (Phase 5)           # Daily report generation
└── data/
    ├── downtime_reasons.csv    # Master reason list
    └── downtime_tracker.db     # SQLite database (generated)
```

## Database Schema

### Tables
1. **downtime_events** - Stoppage records with operator reasons
2. **downtime_reasons** - Master list of selectable reasons (25 entries)
3. **daily_downtime_reports** - Aggregated daily statistics

### Downtime Reason Categories
- **Mechanical** (5 reasons): Jam/Blockage, Mechanical Failure, Sensor Malfunction, etc.
- **Material** (4 reasons): Raw Material Shortage, Quality Issue, Changeover, etc.
- **Operational** (5 reasons): Planned Maintenance, Batch Completion, Shift Change, etc.
- **Quality** (4 reasons): Product Quality Failure, Seal Integrity, Weight Variation, etc.
- **External** (4 reasons): Power Outage, Utility Failure, Upstream/Downstream issues
- **Other** (3 reasons): Emergency Stop, Safety Issue, Unknown/Other

## Configuration

### Default Settings
```json
{
  "nats_url": "nats://localhost:4222",
  "nats_topic": "PCH01",
  "database_path": "./data/downtime_tracker.db",
  "api_port": 8083,
  "api_host": "localhost",
  "min_stoppage_duration": 30,
  "acknowledgment_timeout": 5,
  "tag_flutter_window": 10,
  "report_generation_time": "07:05",
  "monitored_tags": ["VP1_Stopped", "VP2_Stopped"]
}
```

### Custom Configuration
Create `config.json` in the same directory as the executable to override defaults.

## Installation

### Prerequisites
- Go 1.21 or higher
- NATS server (for Phase 2+)
- Windows or Linux operating system

### Build from Source
```powershell
cd downtime_tracker
go mod download
go build -o downtime_tracker.exe
```

### Build with Version Info
```powershell
go build -ldflags "-X main.version=1.0.0" -o downtime_tracker.exe
```

## Usage

### Quick Start
```powershell
# Navigate to the downtime_tracker directory and run the service
Set-Location "D:\Software Projects\opc_server\downtime_tracker"; .\downtime_tracker.exe
```

### Run the Service
```powershell
# Run with default configuration
.\downtime_tracker.exe

# The service will:
# 1. Initialize SQLite database
# 2. Create schema if needed
# 3. Populate downtime reasons from CSV
# 4. Wait for interrupt signal (Ctrl+C)
```

### Verify Installation
When service starts, you should see:
```
Starting Downtime Tracker Service v1.0.0
Configuration loaded: NATS=nats://localhost:4222, Topic=PCH01, DB=./data/downtime_tracker.db, API Port=8083
Database initialized successfully
  Category 'Mechanical': 5 reasons
  Category 'Material': 4 reasons
  Category 'Operational': 5 reasons
  Category 'Quality': 4 reasons
  Category 'External': 4 reasons
  Category 'Other': 3 reasons
Loaded 25 downtime reasons across 6 categories
Downtime Tracker Service initialized successfully
Phase 1 (Foundation) Complete - Database ready
Press Ctrl+C to stop
```

## Database Access

### Query Downtime Reasons
```sql
sqlite3 data/downtime_tracker.db
SELECT category, COUNT(*) FROM downtime_reasons GROUP BY category;
SELECT * FROM downtime_reasons WHERE category = 'Mechanical';
```

### Check Schema
```sql
.schema downtime_events
.schema downtime_reasons
.schema daily_downtime_reports
```

## Development Roadmap

### ✅ Phase 1: Foundation (Days 1-3) - COMPLETE
- [x] Project structure
- [x] Database schema
- [x] Configuration system
- [x] Data models
- [x] Pre-populated reasons

### 🔄 Phase 2: Tag Monitoring (Days 4-6) - NEXT
- [ ] NATS client integration
- [ ] VP1_Stopped and VP2_Stopped monitoring
- [ ] Stoppage detection logic
- [ ] Create downtime_events records
- [ ] Handle edge cases (flutter, restart)

### ⏳ Phase 3: REST API (Days 7-9)
- [ ] HTTP server on port 8083
- [ ] GET /api/downtime/active
- [ ] GET /api/downtime/reasons
- [ ] POST /api/downtime/acknowledge
- [ ] GET /api/downtime/recent
- [ ] GET /api/downtime/summary/shift

### ⏳ Phase 4: Dashboard Integration (Days 10-14)
- [ ] Dashboard "Downtime" page
- [ ] Popup modal for reason entry
- [ ] Active stoppages display
- [ ] Recent history table

### ⏳ Phase 5: Reporting (Days 15-17)
- [ ] Daily report generation
- [ ] Top reasons analysis
- [ ] Shift comparison
- [ ] Report storage

### ⏳ Phase 6: Testing & Polish (Days 18-20)
- [ ] End-to-end testing
- [ ] Performance optimization
- [ ] Documentation
- [ ] Operator training

### ⏳ Phase 7: Deployment (Days 21-22)
- [ ] Production deployment
- [ ] Monitoring setup
- [ ] Go-live

## API Endpoints (Phase 3)

### Get Active Stoppages
```
GET http://localhost:8083/api/downtime/active
```

### Get Downtime Reasons
```
GET http://localhost:8083/api/downtime/reasons
```

### Acknowledge Stoppage
```
POST http://localhost:8083/api/downtime/acknowledge
Content-Type: application/json

{
  "event_id": 123,
  "reason_category": "Mechanical",
  "reason_detail": "Jam/Blockage",
  "reason_comment": "Pouch stuck in sealing area",
  "operator_name": "John Smith"
}
```

## Troubleshooting

### Database Issues
**Problem**: Database file not found  
**Solution**: Ensure `data/` directory exists, service will create database automatically

**Problem**: Schema errors  
**Solution**: Delete `data/downtime_tracker.db` and restart service to recreate

### Configuration Issues
**Problem**: Service using wrong settings  
**Solution**: Create `config.json` with desired settings in service directory

## Support
For issues or questions, refer to:
- `DOWNTIME_TRACKING_STRATEGY.md` - Overall strategy and design decisions
- `DOWNTIME_TRACKER_IMPLEMENTATION_PLAN.md` - Detailed implementation roadmap

## Version History
- **v1.0.0** (2025-11-05) - Phase 1 complete: Foundation with database and configuration

## License
Internal use - PCH01 Production Monitoring System

---

**Status**: Phase 1 Complete ✅  
**Next**: Phase 2 - Tag Monitoring Implementation
