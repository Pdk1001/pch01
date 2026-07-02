# State Transition Logging System

## Overview

The enhanced alarm manager now includes comprehensive state transition logging for all digital alarm tags. This system tracks complete ON/OFF cycles and logs detailed information to CSV files.

## How It Works

### 1. State Tracking
- **Monitored Tags**: All digital alarm tags (`digital_high` and `digital_low` types)
- **State Detection**: Automatically detects when tags go HIGH (1/true) or LOW (0/false)
- **Complete Cycles**: Tracks full ON→OFF transitions with duration calculation

### 2. Logging Workflow

#### Complete Event Logging (Current Implementation)
Our system uses a **complete event logging approach** to ensure clean, comprehensive records:

**Phase 1: Tag Goes HIGH**
- **In-Memory Storage**: Event stored in pending state (not written to CSV)
- **Console Log**: Shows "🔄 STATE ON" message
- **Tracking**: Start time recorded for duration calculation

**Phase 2: Tag Goes LOW** 
- **Duration Calculate**: Measures total HIGH duration
- **Complete CSV Entry**: Writes single record with all information:
  - ON timestamp, OFF timestamp, total duration, alarm message
- **Memory Cleanup**: Removes pending event from memory
- **Console Log**: Shows completion with calculated duration

**Benefits of This Approach:**
- ✅ **No Incomplete Records**: Every CSV entry represents a complete event cycle
- ✅ **Clean Data**: No partial entries or missing duration information  
- ✅ **Audit Trail**: Each row shows the full lifecycle of an event
- ✅ **Easy Analysis**: Duration always available for every logged event

### 3. CSV File Structure

#### File Naming Convention
```
{PLC_NAME}_state_transitions_{YYYY-MM-DD}.csv
```
Examples:
- `PCH01_state_transitions_2025-10-08.csv`
- `Retort1_state_transitions_2025-10-08.csv`

#### CSV Columns
| Column | Description | Example |
|--------|-------------|---------|
| date | Event date | 2025-10-08 |
| time | Event time | 14:25:30 |
| plc | PLC name | PCH01 |
| tag_name | Tag identifier | VP2_Running |
| event | ON or OFF | ON/OFF |
| message | Alarm description | Volpak 2 Filler Running |
| on_time | Time when went HIGH | 14:25:30 |
| off_time | Time when went LOW | 14:27:45 |
| duration_seconds | How long HIGH | 135.00 |

#### Sample CSV Content (Complete Event Format)
```csv
date,time,plc,tag_name,event,message,on_time,off_time,duration_seconds
2025-10-08,05:35:22,PCH01,VP2_Running,OFF,Volpak 2 Filler Running,05:32:05,05:35:22,197.00
2025-10-08,05:42:33,PCH01,VP2_Stopped,OFF,Volpak 2 Filler Stopped,05:40:10,05:42:33,143.00
2025-10-08,06:15:44,PCH01,VP1_Running,OFF,Volpak 1 Filler Running,06:10:12,06:15:44,332.00
2025-10-08,07:22:10,PCH01,VP2_Running,OFF,Volpak 2 Filler Running,07:18:45,07:22:10,205.00
```

**Note**: Only complete events (OFF transitions) are written to CSV. Each entry contains the full event lifecycle with ON time, OFF time, and calculated duration.

### 4. Real-World Examples

#### VP2_Running Machine Cycle
1. **Machine Starts**: VP2_Running goes HIGH → Stored in memory (pending state)
2. **Machine Runs**: Continues HIGH for 15 minutes (tracked internally)
3. **Machine Stops**: VP2_Running goes LOW → **Complete CSV entry written** with:
   - Start time: 14:30:00, End time: 14:45:00, Duration: 900 seconds

#### VP2_Stopped Maintenance Cycle  
1. **Maintenance Mode**: VP2_Stopped goes HIGH → Stored in memory (pending state)
2. **Maintenance Period**: Remains HIGH for 2 hours (tracked internally)  
3. **Resume Production**: VP2_Stopped goes LOW → **Complete CSV entry written** with:
   - Start time: 09:00:00, End time: 11:00:00, Duration: 7200 seconds

### 5. File Management

#### Daily Files
- **New File**: Created automatically each day per PLC
- **Automatic Headers**: CSV headers added to new files
- **Thread Safe**: Multiple PLCs can log simultaneously
- **Location**: `./logs/` directory (configurable with `-logs` flag)

#### Log Directory Structure
```
logs/
├── PCH01_state_transitions_2025-10-08.csv
├── Retort1_state_transitions_2025-10-08.csv  
├── Retort2_state_transitions_2025-10-08.csv
└── ...
```

### 6. Usage Examples

#### Running the Alarm Manager
```bash
cd alarm_manager
go run main.go -logs ./production_logs -verbose true
```

#### Command Line Options
- `-logs ./logs`: Set log directory (default: ./logs)
- `-verbose true`: Enable detailed console output
- `-config ../alarm_config`: Alarm configuration directory
- `-nats nats://10.109.10.8:4222`: NATS server URL

#### Graceful Shutdown
The alarm manager supports **graceful shutdown** with proper signal handling:
- **Ctrl+C**: Stops the process cleanly with proper NATS disconnection
- **Shutdown Sequence**: Closes connections, saves pending states, displays confirmation
- **Signal Support**: Handles SIGINT and SIGTERM signals properly
- **Clean Exit**: No orphaned processes or incomplete transactions

### 7. Data Analysis Applications

#### Production Metrics
- **Machine Utilization**: Calculate percentage uptime from duration logs
- **Cycle Analysis**: Average cycle times, shortest/longest runs
- **Downtime Tracking**: Periods when machines are stopped

#### Maintenance Scheduling
- **Pattern Recognition**: Identify optimal maintenance windows
- **Failure Prediction**: Track decreasing run times before failures
- **Performance Trends**: Monitor efficiency over time

#### Quality Control
- **Batch Correlation**: Link production runs to quality metrics
- **Process Verification**: Ensure minimum/maximum run times
- **Compliance Reporting**: Generate regulatory documentation

### 8. Integration with Existing Systems

#### Database Import
```sql
-- Example MySQL import
LOAD DATA INFILE 'PCH01_state_transitions_2025-10-08.csv'
INTO TABLE machine_states
FIELDS TERMINATED BY ','
LINES TERMINATED BY '\n'
IGNORE 1 ROWS;
```

#### Excel Analysis
- Import CSV files directly into Excel
- Create pivot tables for summary analysis
- Generate charts for visualization

#### Business Intelligence Tools
- Power BI, Tableau integration
- Real-time dashboards
- KPI monitoring

## Enhanced Features (Latest Updates)

### ✨ **Complete Event Logging Workflow**
Completely redesigned logging approach for cleaner, more reliable data:
- **No Incomplete Records**: Only complete HIGH→LOW cycles are written to CSV
- **In-Memory Pending States**: HIGH events tracked internally until completion
- **Atomic Transactions**: Each CSV entry represents one complete event lifecycle
- **Data Integrity**: Prevents partial records and ensures duration is always available

### 📅 **Local Timezone Support (GMT+2)**
All timestamps now use **local timezone (GMT+2)** for accurate regional time tracking:
- **Accurate Local Time**: All logs reflect actual local time instead of UTC
- **Consistent Timestamps**: File names, CSV entries, and console output all use GMT+2  
- **Regional Compliance**: Matches local business hours and operational schedules
- **Easy Correlation**: Times align with operator schedules and maintenance windows

### 🛡️ **Signal Handling & Process Management**
Robust process control for production environments:
- **Graceful Shutdown**: Ctrl+C properly terminates with cleanup sequence
- **Connection Management**: NATS connections closed cleanly on exit
- **No Orphaned Processes**: Prevents stuck background processes
- **Production Ready**: Suitable for service deployment and automation

### ✨ **Alarm Message Integration**
Each state transition log entry includes descriptive alarm messages:
- **Meaningful Descriptions**: Instead of just tag names, see "Volpak 2 Filler Running"
- **User-Friendly Reports**: CSV entries are self-documenting with clear messages
- **Better Analysis**: Easily understand what each event represents
- **Consistent Messaging**: Uses the same messages as real-time alarm notifications

### 📋 **Final CSV Format**
```csv
date,time,plc,tag_name,event,message,on_time,off_time,duration_seconds
2025-10-08,05:35:22,PCH01,VP2_Running,OFF,Volpak 2 Filler Running,05:32:05,05:35:22,197.00
```

**Key Changes:**
- Only OFF events written to CSV (complete records only)
- All timestamps in GMT+2 local timezone
- Graceful process control with signal handling
- Descriptive alarm messages included

## Benefits

✅ **Complete Audit Trail**: Every machine state change recorded  
✅ **Duration Tracking**: Precise timing for all operations  
✅ **Historical Analysis**: Long-term trend identification  
✅ **Automated Logging**: No manual intervention required  
✅ **Standard Format**: CSV files for easy integration  
✅ **Descriptive Messages**: Human-readable alarm descriptions included  
✅ **Scalable**: Handles multiple PLCs and tags  
✅ **Thread Safe**: Concurrent logging without conflicts  
✅ **Daily Organization**: Automatic file management  

## Troubleshooting

### Common Issues

1. **No Log Files Created**
   - Check logs directory permissions
   - Verify PLC data is being received via NATS
   - Ensure digital alarm tags are configured correctly
   - Check NATS connection to server at nats://10.109.10.8:4222

2. **Missing Complete Events**
   - CSV entries only created on HIGH→LOW transitions (complete cycles)
   - If tag remains HIGH, no CSV entry until it goes LOW
   - Check for stuck HIGH states that never complete

3. **File Access Errors**
   - Ensure write permissions to logs directory
   - Check disk space availability
   - Verify no other processes locking CSV files

4. **Process Won't Stop**
   - Use Ctrl+C for graceful shutdown (signal handling implemented)
   - If stuck, use `tasklist` and `taskkill` to terminate orphaned processes
   - Check for multiple running instances

5. **Timezone Issues**
   - All timestamps should show GMT+2 local time
   - If seeing UTC times, check timezone configuration
   - File names use local date (GMT+2)

### Log Messages

- `� STATE ON: PCH01.VP2_Running` - Tag transitioned to HIGH (stored in memory)
- `🕒 DURATION: VP2_Running was HIGH for 5m30s` - Complete event logged to CSV
- `📝 Complete event logged to CSV` - Successful OFF event with duration
- `Received signal interrupt, shutting down gracefully...` - Ctrl+C shutdown initiated
- `Error opening log file: permission denied` - File permission issue
- `NATS connection failed` - Network connectivity problem