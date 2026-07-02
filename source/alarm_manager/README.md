# PLC Alarm Manager

A comprehensive industrial alarm monitoring and state transition logging system for Allen-Bradley PLCs via NATS messaging.

## 🎯 Overview

The PLC Alarm Manager is a production-ready Go application that monitors industrial equipment states, tracks alarm conditions, and logs comprehensive state transition data for production analysis and shift reporting.

### Key Features

- 🚨 **Real-time Alarm Monitoring** - Monitor digital and analog alarm conditions
- 📊 **State Transition Logging** - Complete ON/OFF cycle tracking with duration calculation
- 🕐 **Local Timezone Support** - GMT+2 timestamps for regional compliance
- 📝 **CSV Data Export** - Standard format for analysis and reporting
- 🛡️ **Production Ready** - Graceful shutdown, signal handling, thread-safe operations
- 🔧 **Configurable** - CSV-based alarm configuration system
- 📡 **NATS Integration** - Real-time PLC data subscription
- 🏭 **Multi-PLC Support** - Monitor multiple PLCs simultaneously

## 🚀 Quick Start

### Prerequisites
- Go 1.21 or later
- Access to NATS server (default: `nats://10.109.10.8:4222`)
- PLC data being published to NATS topics

### Installation
```bash
cd alarm_manager
go mod tidy
go build -o alarm_manager.exe
```

### Basic Usage
```bash
# Run with default settings
./alarm_manager.exe

# Run with custom configuration
./alarm_manager.exe -nats nats://your-nats-server:4222 -config ./config -logs ./production_logs -verbose true
```

### Command Line Options
| Flag | Default | Description |
|------|---------|-------------|
| `-nats` | `nats://10.109.10.8:4222` | NATS server URL |
| `-config` | `../alarm_config` | Alarm configuration directory |
| `-logs` | `./logs` | State transition log directory |
| `-verbose` | `true` | Enable detailed console output |

## 📋 Configuration

### Alarm Configuration Files
Create CSV files in the configuration directory following this format:

**`PCH01_alarms.csv`**:
```csv
topic_name,tag_name,alarm_type,alarm_condition,alarm_value,delay_seconds,priority,message,enabled
PCH01,VP1_Running,digital_high,equals,1,5,high,"Volpak 1 Filler Running",true
PCH01,VP1_Stopped,digital_high,equals,1,5,high,"Volpak 1 Filler Stopped",true
PCH01,VP2_Running,digital_high,equals,1,5,high,"Volpak 2 Filler Running",true
```

### Supported Alarm Types
- **`digital_high`** - Triggers when digital value equals 1/true
- **`digital_low`** - Triggers when digital value equals 0/false
- **`analog_high`** - Triggers when analog value exceeds threshold
- **`analog_low`** - Triggers when analog value falls below threshold

### Configuration Fields
- **`topic_name`** - PLC name (matches NATS subject `plc.{topic_name}`)
- **`tag_name`** - PLC tag identifier
- **`alarm_type`** - Type of alarm condition
- **`alarm_condition`** - Condition logic (currently `equals`)
- **`alarm_value`** - Threshold value for analog alarms
- **`delay_seconds`** - Alarm delay before triggering
- **`priority`** - Alarm priority (`high`, `medium`, `low`)
- **`message`** - Human-readable alarm description
- **`enabled`** - Enable/disable alarm monitoring

## 📊 State Transition Logging

### Complete Event Logging
The system uses a **complete event logging approach** that only writes finished HIGH→LOW cycles to ensure clean, comprehensive records.

**Workflow:**
1. **Tag Goes HIGH** → Stored in memory (pending state)
2. **Tag Remains HIGH** → Duration tracked internally
3. **Tag Goes LOW** → Complete CSV entry written with full lifecycle data

### CSV Output Format
Daily log files are created with the naming convention: `{PLC}_state_transitions_{YYYY-MM-DD}.csv`

**File Structure:**
```csv
date,on_time,off_time,duration_seconds,plc,tag_name,message
2025-10-08,07:15:26,07:51:34,2168.00,PCH01,VP2_Running,"Volpak 2 Filler Running"
2025-10-08,07:51:34,07:55:31,237.00,PCH01,VP2_Stopped,"Volpak 2 Filler Stopped"
```

### Real Production Data Example
Current logs show:
- **Production runs**: 36+ minute cycles (2,168 seconds)
- **Quick restarts**: 7-second state changes
- **Maintenance windows**: 4-minute stopped periods
- **Live equipment**: Real Volpak filler operations

## 🏭 Production Deployment

### Windows Server 2016 Service
```bash
# Install as Windows service using NSSM
nssm install "PLC Alarm Manager" "C:\path\to\alarm_manager.exe"
nssm set "PLC Alarm Manager" AppDirectory "C:\ProgramData\PLCAlarmManager"
nssm set "PLC Alarm Manager" AppParameters "-config C:\ProgramData\PLCAlarmManager\config -logs C:\ProgramData\PLCAlarmManager\logs"
nssm start "PLC Alarm Manager"
```

### Directory Structure
```
C:\ProgramData\PLCAlarmManager\
├── alarm_manager.exe
├── config\
│   ├── PCH01_alarms.csv
│   └── Retort_alarms.csv
└── logs\
    ├── PCH01_state_transitions_2025-10-20.csv
    └── Retort1_state_transitions_2025-10-20.csv
```

### Graceful Shutdown
The service supports proper shutdown with **Ctrl+C** or Windows service stop:
- Closes NATS connections cleanly
- Saves pending state transitions
- Prevents data loss or corruption

## 📈 Data Analysis & Reporting

### Production Metrics
- **Equipment Utilization**: Calculate uptime percentage from duration logs
- **Cycle Analysis**: Average cycle times, production efficiency
- **Downtime Tracking**: Identify maintenance windows and equipment issues

### Shift Reports
```sql
-- Example queries for imported CSV data
SELECT 
    plc,
    tag_name,
    COUNT(*) as cycles,
    SUM(duration_seconds) as total_runtime,
    AVG(duration_seconds) as avg_cycle_time
FROM state_transitions 
WHERE date = '2025-10-20'
GROUP BY plc, tag_name;
```

### Integration Options
- **Database Import**: Load CSV data into SQL databases
- **Excel Analysis**: Direct CSV import for pivot tables and charts  
- **BI Tools**: Power BI, Tableau integration for dashboards
- **Custom Reports**: Automated shift handover documentation

## 🛠️ Development

### Project Structure
```
alarm_manager/
├── main.go                               # Main application
├── go.mod                               # Go module dependencies
├── README.md                            # This file
├── README_State_Transition_Logging.md  # Detailed feature documentation
├── logs/                               # Generated log files
└── ../alarm_config/                    # Configuration files
    ├── PCH01_alarms.csv
    └── Retort_alarms.csv
```

### Dependencies
- **NATS**: `github.com/nats-io/nats.go v1.31.0` - Real-time messaging
- **Standard Library**: CSV, JSON, time, signal handling

### Building
```bash
# Development build
go run main.go

# Production build
go build -ldflags="-s -w" -o alarm_manager.exe

# Cross-platform build for Windows
GOOS=windows GOARCH=amd64 go build -o alarm_manager.exe
```

## 🔧 Troubleshooting

### Common Issues

**No Log Files Created**
- Verify logs directory permissions
- Check NATS connection to `nats://10.109.10.8:4222`
- Ensure PLC data is being published to NATS topics
- Validate alarm configuration files

**Missing State Transitions**
- CSV entries only written on complete HIGH→LOW cycles
- Check for tags stuck in HIGH state
- Verify tag names match PLC data exactly

**Process Won't Stop**
- Use **Ctrl+C** for graceful shutdown
- Check for multiple running instances with `tasklist`
- Force terminate with `taskkill /F /IM alarm_manager.exe`

**NATS Connection Issues**
- Verify NATS server is running and accessible
- Check network connectivity to NATS server
- Validate NATS URL format

### Log Messages
- `🔄 STATE ON: PCH01.VP2_Running` - Tag went HIGH (stored in memory)
- `🕒 COMPLETE EVENT: VP2_Running was HIGH for 5m30s` - Full cycle logged
- `📝 COMPLETE LOG: PCH01 VP2_Running complete event logged` - CSV write successful
- `Received signal interrupt, shutting down gracefully...` - Clean shutdown initiated

## 📚 Documentation

### Detailed Guides
- **[State Transition Logging](README_State_Transition_Logging.md)** - Comprehensive logging system documentation
- **[Alarm Configuration Guide](../alarm_config/)** - Configuration file examples

### Future Enhancements
- **SQLite Database Integration** - Structured data storage for dashboard integration
- **REST API** - Web interface for alarm management
- **Real-time Dashboard** - Live alarm display and acknowledgment
- **Email Notifications** - Automated alarm escalation
- **Historical Analytics** - Long-term trend analysis

## 🚨 Current Status

**Production Ready** ✅
- Real equipment monitoring active
- Live state transition logging  
- Robust error handling and graceful shutdown
- Windows service deployment ready

**Live Data Examples:**
- Volpak 2 production runs: 36+ minutes
- Equipment state changes tracked in real-time
- Daily CSV files with complete event records
- GMT+2 timezone compliance for local operations

## 🤝 Support

For issues, questions, or feature requests:
1. Check the troubleshooting section above
2. Review detailed documentation in `README_State_Transition_Logging.md`
3. Examine log files in `./logs/` directory
4. Verify alarm configurations in `../alarm_config/`

---

**PLC Alarm Manager** - Industrial-grade monitoring for production environments