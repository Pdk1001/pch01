# Documentation

> **🔖 [DOCUMENTATION INDEX](../DOCUMENTATION_INDEX.md)** — Master bookmark for all date-stamped docs. Start here to navigate by task or timeline.

---

# PLC Monitor

> **Created:** 2026-02-04 (approx.)
> **Last verified:** 2026-09-15 (header only)

A Go-based monitoring system for Allen-Bradley PLCs with NATS integration and alarm management.

## Features

- Reads data from multiple Allen-Bradley PLCs using the gologix library
- Configures PLC connections and tags via CSV files
- Handles multiple PLCs asynchronously with automatic reconnection
- Publishes real-time data to NATS messaging system
- Supports variable update rates per tag
- Automatically detects data types based on tag names
- Independent alarm management with production analytics

## System Architecture

```
PLCs → PLC Monitor → NATS Server → Alarm Manager → Database
                         ↓              ↓
                   NATS Clients    Alarm Display/Reports
```

## Building

### PLC Monitor
```bash
go build -o plc_monitor main.go
```

### Alarm Manager
```bash
cd alarm_manager
go build -o alarm_manager main.go
```

### NATS Client
```bash
cd clients/nats
go build -o nats_client main.go
```

## Running

### PLC Monitor
```bash
# Run with default configuration
./plc_monitor

# Specify custom configuration directory
./plc_monitor -config /path/to/config

# Disable NATS publishing
./plc_monitor -use-nats=false

# Add verbose flag to disable console output of PLC data
./plc_monitor -verbose=false
```

### Alarm Manager
```bash
# Run with default settings
cd alarm_manager
./alarm_manager

# Specify custom database path
./alarm_manager -db /path/to/alarms.db

# Custom NATS server
./alarm_manager -nats nats://your-server:4222

# Verbose logging
./alarm_manager -verbose=true
```

### NATS Client
```bash
cd clients/nats
go run nats_client.go

# You can specify which topics to subscribe to:
go run nats_client.go -topic plc.Retort1
```

## Alarm Manager

The alarm manager is a standalone service that processes alarms independently of other system components.

### Features
- Real-time alarm detection from NATS topics
- Production availability tracking and OEE calculations
- Historical alarm analysis for maintenance insights
- Persistent alarm logging to SQLite database
- Independent operation - no impact from other service restarts
- Configurable alarm thresholds via CSV files

### Database Schema
- **alarm_events**: All alarm occurrences with timestamps
- **alarm_states**: Current active alarms and acknowledgments
- **production_runs**: Batch/shift tracking for availability reports
- **alarm_config**: Dynamic alarm threshold management

### Production Analytics
The alarm manager provides key production metrics:

**Machine Availability**: Percentage of scheduled production time that equipment is operational and ready to produce. Calculated as (Total Time - Downtime) / Total Time × 100. This directly shows how much planned production capacity is being utilized.

**Mean Time Between Failures (MTBF)**: Average operating time between equipment failures or alarm events. Higher MTBF indicates more reliable equipment. Used to predict when maintenance will be needed and plan spare parts inventory.

**Mean Time To Repair (MTTR)**: Average time from when an alarm occurs until it's resolved and production resumes. Lower MTTR indicates faster response and better maintenance efficiency. Helps identify training needs and maintenance process improvements.

**Most Frequent Alarms**: Ranking of alarms by occurrence frequency across PLCs and tags. Identifies chronic issues that repeatedly impact production. These are prime candidates for root cause analysis and permanent fixes.

**OEE (Overall Equipment Effectiveness)**: World-class manufacturing metric combining Availability × Performance × Quality. Shows overall equipment productivity compared to theoretical maximum. Industry benchmark is 85% for world-class performance.

**For Production Management:**
These metrics directly translate to business value by identifying production losses and improvement opportunities. Machine availability shows actual vs. planned production time, helping calculate lost revenue from downtime. MTBF and MTTR data pinpoint equipment reliability issues and maintenance efficiency, enabling proactive maintenance scheduling. The most frequent alarms highlight recurring problems that impact throughput and quality. Together, these metrics support data-driven decisions to:
- Reduce unplanned downtime costs
- Optimize maintenance schedules and inventory
- Identify training opportunities for operators and technicians
- Justify capital equipment investments
- Benchmark performance across shifts and equipment

## Service Management

### PLC Monitor Service
```bash
net start PLCMonitor
net stop PLCMonitor
```

### Alarm Manager Service
```bash
net start AlarmManager
net stop AlarmManager
```

## Testing NATS
```bash
cd C:\plc_monitor\clients\nats
nats_client.exe -topic plc.Retort1
```

## Development Workflow

1. **PLC Monitor**: Handles PLC communication and data publishing
2. **Alarm Manager**: Processes alarms independently - can restart displays/reports without affecting alarm logging
3. **Display/Reports**: Can be developed and restarted without disrupting core alarm processing
4. **NATS Clients**: Monitor real-time data for debugging and development

This separation ensures that critical alarm logging continues uninterrupted during development or maintenance of user interfaces and reporting components.