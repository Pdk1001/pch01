# Flowmeter Publisher

**Created:** 2026-10-20 08:18 SAST

A lightweight utility to read water and gravy flowmeter data from the MN02 PLC, publish to NATS, and display on a web dashboard.

## Overview

This publisher follows the same architecture as `gologix_publisher`:

```
PLC (MN02) → Read Tags → Console Log → NATS Topic → Web Dashboard
```

**Currently in TEST phase:** Console logging only, with mock data for initial validation.

## Quick Start

### 1. Build the Publisher

```bash
cd d:\PCH01_Production\source\flowmeter_publisher
go build -o flowmeter_publisher.exe main.go
```

### 2. Run the Publisher

```bash
# From the flowmeter_publisher directory:
.\flowmeter_publisher.exe -config config\flowmeter.json

# Or specify custom NATS broker:
.\flowmeter_publisher.exe -config config\flowmeter.json -nats nats://10.109.10.11:4222
```

### 3. View Console Output

The publisher will output flowmeter data every poll interval (default: 5 seconds):

```
╔════════════════════════════════════════════════════════════════════════════╗
│ 📊 Flowmeter Data Snapshot (Publication #1)                                │
├────────────────────────────────────────────────────────────────────────────┤
│ Timestamp: 2026-10-20 08:20:15 SAST
│ PLC: MN02 (10.109.99.100)
│ Tags published: 27
├────────────────────────────────────────────────────────────────────────────┤
│ Main Line:
│   • Main_Line_Water_Pulse                          = 456
│   • BackUp_Gravy_Pulse                             = 123
│ Mixer 1:
│   • Mixer1_Water_CNT                               = 234
│   • Mixer1_Water_Complete                          = true
│   • Mixer1_Water_Final_setpoint                    = 285
...
└────────────────────────────────────────────────────────────────────────────┘
```

### 4. Open Web Dashboard

Open `flowmeter_dashboard.html` in a web browser to see real-time metrics:

```
file:///D:/PCH01_Production/source/flowmeter_publisher/flowmeter_dashboard.html
```

## Architecture

### Configuration Files

| File | Purpose |
|------|---------|
| `flowmeter.json` | Main configuration (PLC endpoint, NATS broker, polling interval) |
| `flowmeter_tags.csv` | Tag definitions (name, data type, enabled status) |

### Tag Categories

**Mixer Water (3 Mixers):**
- `Mixer1_Water_CNT` - Pulse counter
- `Mixer1_Water_Complete` - Dosing complete flag
- `Mixer1_Water_Final_setpoint` - Target pulse count

**Gravy Tank Water (2 Tanks):**
- `GravyTnk1_Water_CNT` - Pulse counter
- `GravyTnk1_Water_Complete` - Dosing complete flag
- `Gravy_Tank1_Water_Final_setpoint` - Target pulse count

**Main Line Monitoring:**
- `Main_Line_Water_Pulse` - Main water meter input
- `BackUp_Gravy_Pulse` - Backup gravy pulse input
- `MixerWaterTotal` / `MixerWaterUsage` - Aggregated mixer usage
- `GravyWaterUsage` - Aggregated gravy usage

**Manual Disable Flags:**
- `Mixer1_Man_Water_Disable`, `Mixer2_Man_Water_Disable`, `Mixer3_Man_Water_Disable`
- `Gravy_Tank1_Man_Disable`, `Gravy_Tank2_Man_Disable`

### Execution Flow

```
┌─────────────────────────────────────┐
│  flowmeter_publisher.exe            │
│  ├─ Load config (flowmeter.json)   │
│  ├─ Load tags (flowmeter_tags.csv) │
│  ├─ Connect to NATS                │
│  └─ Run polling loop               │
├─────────────────────────────────────┤
│  Every 5 seconds (configurable):   │
│  ├─ Read tags from PLC             │
│  ├─ Log to console                 │
│  ├─ Publish to NATS                │
│  └─ Update status                  │
└─────────────────────────────────────┘
                 ↓
        [NATS Broker]
                 ↓
        [Web Dashboard]
        [Other Subscribers]
```

## Configuration

### flowmeter.json

```json
{
  "plc": {
    "endpoint": "10.109.99.100",
    "name": "MN02"
  },
  "nats": {
    "url": "nats://localhost:4222",
    "topic": "plc.utilities.flowmeters"
  },
  "tags": {
    "file": "config/flowmeter_tags.csv"
  },
  "poll": {
    "interval": "5s"
  },
  "logging": {
    "level": "info"
  }
}
```

**Configurable options:**
- `plc.endpoint` - PLC IP address (must be reachable)
- `nats.url` - NATS broker URL (default: `nats://localhost:4222`)
- `nats.topic` - NATS topic to publish to (default: `plc.utilities.flowmeters`)
- `poll.interval` - Read interval (e.g., `5s`, `10s`, `1m`)
- `logging.level` - Console log level (`debug`, `info`, `warn`, `error`)

### flowmeter_tags.csv

Format:
```
tag_name,data_type,enabled,description
Main_Line_Water_Pulse,BOOL,true,Main water meter pulse
...
```

- `tag_name` - PLC tag name
- `data_type` - BOOL, INT, DINT, REAL (for reference)
- `enabled` - `true` or `false` (only enabled tags are polled)
- `description` - Human-readable description

## Testing

### Test Phase 1: Console Logging (Current)

The publisher generates mock data and logs to console to validate:
- ✅ Tag loading from CSV
- ✅ Configuration parsing
- ✅ Polling loop operation
- ✅ NATS connection
- ✅ Console output formatting

**Start here:** Run with default config and observe console output.

```bash
.\flowmeter_publisher.exe -config config\flowmeter.json
```

Expected output:
- Configuration logged
- "Publisher running..." message
- Data snapshots every 5 seconds
- Status bar updates

### Test Phase 2: NATS Publishing (Next)

Once console logging is validated:
1. Ensure NATS broker is running (`nats-server` or docker)
2. Run publisher with real NATS URL:
   ```bash
   .\flowmeter_publisher.exe -nats nats://10.109.10.11:4222
   ```
3. Subscribe to the topic:
   ```bash
   nats sub plc.utilities.flowmeters
   ```

### Test Phase 3: Real PLC Data (Final)

Once NATS publishing works:
1. Verify PLC IP reachable:
   ```bash
   ping 10.109.99.100
   ```
2. Modify publisher to read real tags (replace mock data generation)
3. Run publisher against real PLC:
   ```bash
   .\flowmeter_publisher.exe -config config\flowmeter.json
   ```
4. Validate tag values match PLC Studio readings

## Troubleshooting

| Issue | Solution |
|-------|----------|
| "Failed to connect to NATS" | Ensure NATS broker is running and URL is correct |
| "Cannot open tags file" | Verify CSV file path is correct in flowmeter.json |
| No console output | Check logging level in config; increase to "debug" |
| Dashboard shows no data | Ensure publisher is running and NATS is connected |
| Tags show as disabled | Edit flowmeter_tags.csv and set enabled=true |

## Next Steps

1. **Validate Console Output** (Phase 1)
   - [ ] Run publisher with default config
   - [ ] Observe mock data output
   - [ ] Confirm all 27 tags are present
   - [ ] Verify formatting and grouping

2. **Connect to NATS** (Phase 2)
   - [ ] Ensure NATS broker is running
   - [ ] Update flowmeter.json with correct NATS URL
   - [ ] Subscribe to `plc.utilities.flowmeters` topic
   - [ ] Confirm data is publishing

3. **Connect to Real PLC** (Phase 3)
   - [ ] Verify PLC reachability
   - [ ] Replace mock data with real OPC UA/EtherNet/IP reads
   - [ ] Validate tag values against PLC Studio
   - [ ] Calibrate water meter scale factor

4. **Deploy Dashboard** (Phase 4)
   - [ ] Integrate with plant_dashboard or standalone
   - [ ] Add NATS WebSocket connection
   - [ ] Real-time metric updates
   - [ ] Alert thresholds

## Files

```
flowmeter_publisher/
├── main.go                           (Entry point)
├── go.mod                            (Dependencies)
├── flowmeter_dashboard.html          (Web UI)
├── config/
│   ├── flowmeter.json               (Main config)
│   └── flowmeter_tags.csv           (Tag definitions)
└── pkg/
    ├── config/
    │   └── config.go                (Configuration loading)
    └── engine/
        └── publisher.go             (Publishing logic)
```

## Related Documentation

- [UTILITIES_WATER_PROJECT_SUMMARY.md](../../docs/utilities/UTILITIES_WATER_PROJECT_SUMMARY.md) - Project overview
- [WATER_USAGE_ANALYSIS.md](../../docs/utilities/WATER_USAGE_ANALYSIS.md) - Technical design
- [UTILITIES_SYSTEM_DIAGRAM.md](../../docs/utilities/UTILITIES_SYSTEM_DIAGRAM.md) - Architecture diagrams
- [DOCUMENTATION_INDEX.md](../../DOCUMENTATION_INDEX.md) - Master documentation index

## Support

For issues or questions:
1. Check the Troubleshooting section above
2. Review console logs with `logging.level: debug`
3. Verify PLC connectivity with `ping 10.109.99.100`
4. Ensure NATS is running: `nats status`

---

**Status:** Test Phase 1 - Console Logging  
**Next:** Phase 2 - NATS Integration  
**Created:** 2026-10-20 08:18 SAST
