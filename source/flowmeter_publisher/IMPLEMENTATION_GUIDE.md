# Flowmeter Publisher - Implementation & Testing Guide

**Created:** 2026-10-20 08:18 SAST  
**Status:** Phase 1 - Console Logging Test

## Quick Start (5 minutes)

### Step 1: Build the Publisher

```bash
cd D:\PCH01_Production\source\flowmeter_publisher
.\build.bat
```

Expected output:
```
╔════════════════════════════════════════════════════════════════════════╗
║           Flowmeter Publisher Build Script                            ║
╚════════════════════════════════════════════════════════════════════════╝

✓ Go compiler found

Building flowmeter_publisher.exe...
✓ Build successful!
```

### Step 2: Run with Default Configuration

```bash
.\flowmeter_publisher.exe -config config\flowmeter.json
```

Expected startup output:
```
═══════════════════════════════════════════════════════════════════════════
Flowmeter Publisher starting
Timestamp         : 2026-10-20 08:20:15 MST
PLC Endpoint      : 10.109.99.100
PLC Name          : MN02
NATS Broker       : nats://localhost:4222
NATS Topic        : plc.utilities.flowmeters
Tags File         : D:\PCH01_Production\source\flowmeter_publisher\config\flowmeter_tags.csv
Poll Interval     : 5s
Console Log Level : info
═══════════════════════════════════════════════════════════════════════════

✓ Connected to NATS at nats://localhost:4222
✓ Loaded 27 tags from flowmeter_tags.csv
  • Main_Line_Water_Pulse (BOOL)
  • BackUp_Gravy_Pulse (BOOL)
  • Mixer1_Water_CNT (DINT)
  ...

╔════════════════════════════════════════════════════════════════════════╗
║  Publisher running - polling every 5s                                 ║
║  Publishing to topic: plc.utilities.flowmeters                        ║
╚════════════════════════════════════════════════════════════════════════╝
```

Then watch for data snapshots:

```
┌────────────────────────────────────────────────────────────────────────┐
│ 📊 Flowmeter Data Snapshot (Publication #1)                            │
├────────────────────────────────────────────────────────────────────────┤
│ Timestamp: 2026-10-20 08:20:20 SAST
│ PLC: MN02 (10.109.99.100)
│ Tags published: 27
├────────────────────────────────────────────────────────────────────────┤
│ Main Line:
│   • Main_Line_Water_Pulse                    = 456
│   • BackUp_Gravy_Pulse                       = 123
│ Mixer 1:
│   • Mixer1_Water_CNT                         = 234
│   • Mixer1_Water_Complete                    = true
│   • Mixer1_Water_Final_setpoint              = 285
│ Mixer 2:
│   • Mixer2_Water_CNT                         = 412
│   • Mixer2_Water_Complete                    = false
│   • Mixer2_Water_Final_setpoint              = 267
│ Mixer 3:
│   • Mixer3_Water_CNT                         = 189
│   • Mixer3_Water_Complete                    = true
│   • Mixer3_Water_Final_setpoint              = 218
│ Gravy Tank 1:
│   • GravyTnk1_Water_CNT                      = 356
│   • GravyTnk1_Water_Complete                 = true
│   • Gravy_Tank1_Water_Final_setpoint         = 167
│ Gravy Tank 2:
│   • GravyTnk2_Water_CNT                      = 321
│   • GravyTnk2_Water_Complete                 = false
│   • Gravy_Tank2_Water_Final_setpoint         = 181
├────────────────────────────────────────────────────────────────────────┤
│ Total publications: 1 | Errors: 0
└────────────────────────────────────────────────────────────────────────┘
```

### Step 3: View the Dashboard

Open the web dashboard in your browser:

```
file:///D:/PCH01_Production/source/flowmeter_publisher/flowmeter_dashboard.html
```

You should see:
- Real-time flowmeter readings
- Organized by category (Mixer 1, Mixer 2, Gravy Tank 1, etc.)
- Status indicators (ON/OFF for booleans, numeric values for counters)
- Last update timestamp
- Connection status

---

## Testing Phases

### ✅ Phase 1: Console Logging (Current)

**Objective:** Validate publisher structure and console output without PLC/NATS dependencies

**Requirements:**
- [ ] Go 1.21+ installed
- [ ] `config\flowmeter.json` configured
- [ ] `config\flowmeter_tags.csv` with tag definitions

**Test Steps:**
1. Build: `.\build.bat`
2. Run: `.\flowmeter_publisher.exe`
3. Observe console output for 30 seconds
4. Verify all 27 tags appear in output
5. Check formatting (categories grouped logically)
6. Press Ctrl+C to stop

**Success Criteria:**
- ✓ No build errors
- ✓ Startup completes successfully
- ✓ Data snapshots appear every 5 seconds
- ✓ All tag categories displayed (Main Line, Mixer 1-3, Gravy Tank 1-2)
- ✓ Publication count increments
- ✓ Clean shutdown on Ctrl+C

**Troubleshooting:**
| Issue | Solution |
|-------|----------|
| Build fails - "go: command not found" | Install Go from https://golang.org/dl/ |
| "Cannot open tags file" | Verify `flowmeter_tags.csv` path in `flowmeter.json` |
| No data output | Check console logging level in config |
| Crashes after startup | Review error messages; check file permissions |

---

### ⏳ Phase 2: NATS Publishing (Next)

**Objective:** Validate NATS broker connection and publish real data

**Prerequisites:**
- Phase 1 complete and validated

**Setup:**
1. Start NATS broker:
   ```bash
   # Option 1: Use docker
   docker run -p 4222:4222 nats:latest
   
   # Option 2: Download from https://nats.io/download/nats-io/gnatsd/
   nats-server
   ```

2. Start flowmeter publisher with correct NATS URL:
   ```bash
   # Local NATS (default):
   .\flowmeter_publisher.exe
   
   # Remote NATS on .11:
   .\flowmeter_publisher.exe -nats nats://10.109.10.11:4222
   ```

3. In another terminal, subscribe to the topic:
   ```bash
   nats sub plc.utilities.flowmeters
   ```

**Success Criteria:**
- ✓ Publisher starts without NATS connection errors
- ✓ Subscriber receives JSON messages
- ✓ Messages include all tags and timestamps
- ✓ Data updates every 5 seconds

**Example Message:**
```json
{
  "timestamp": 1697869215,
  "plc_name": "MN02",
  "plc_endpoint": "10.109.99.100",
  "flowmeters": {
    "Main_Line_Water_Pulse": 456,
    "Mixer1_Water_CNT": 234,
    ...
  }
}
```

---

### ⏳ Phase 3: Real PLC Connection (Final)

**Objective:** Read actual water meter data from MN02 PLC

**Prerequisites:**
- Phase 2 complete and validated
- PLC is operational and reachable

**Setup:**
1. Verify PLC reachability:
   ```bash
   ping 10.109.99.100
   ```

2. In publisher code (`pkg/engine/publisher.go`), replace the mock data generation with real OPC UA/EtherNet/IP reads:
   ```go
   // TODO: Replace generateTestValue() with actual PLC tag reads
   // Use gologix library or similar for EtherNet/IP communication
   ```

3. Run against real PLC:
   ```bash
   .\flowmeter_publisher.exe -endpoint 10.109.99.100
   ```

4. Validate against PLC Studio:
   - Read same tag in Studio
   - Compare value shown in dashboard
   - Verify they match

**Success Criteria:**
- ✓ Publisher connects to PLC without errors
- ✓ Tag values match PLC Studio readings
- ✓ Data updates in real-time
- ✓ No connection drops or errors in log

---

## File Structure

```
flowmeter_publisher/
├── README.md                         (User guide)
├── IMPLEMENTATION_GUIDE.md           (This file)
├── main.go                           (Entry point)
├── go.mod                            (Go dependencies)
├── build.bat                         (Build script)
├── flowmeter_publisher.exe           (Compiled binary - after build.bat)
├── flowmeter_dashboard.html          (Web UI - open in browser)
├── config/
│   ├── flowmeter.json               (Configuration)
│   └── flowmeter_tags.csv           (Tag definitions)
└── pkg/
    ├── config/
    │   └── config.go                (Config loading)
    └── engine/
        └── publisher.go             (Core publisher logic)
```

---

## Configuration Options

### flowmeter.json

```json
{
  "plc": {
    "endpoint": "10.109.99.100",     // PLC IP address
    "name": "MN02"                    // Display name
  },
  "nats": {
    "url": "nats://localhost:4222",   // NATS broker URL
    "topic": "plc.utilities.flowmeters" // NATS topic
  },
  "tags": {
    "file": "config/flowmeter_tags.csv"  // Tag CSV file
  },
  "poll": {
    "interval": "5s"                  // Poll interval (5s, 10s, 1m, etc.)
  },
  "logging": {
    "level": "info"                   // Log level: debug, info, warn, error
  }
}
```

### Command-line Overrides

```bash
# Override NATS broker
.\flowmeter_publisher.exe -nats nats://10.109.10.11:4222

# Override PLC endpoint
.\flowmeter_publisher.exe -endpoint 10.109.99.150

# Override polling interval
.\flowmeter_publisher.exe -interval 10s

# Combine options
.\flowmeter_publisher.exe -endpoint 10.109.99.100 -interval 2s -nats nats://10.109.10.11:4222
```

---

## Monitoring & Debugging

### Console Output Log Levels

**Info (default):**
```
Publisher running - polling every 5s
📊 Flowmeter Data Snapshot (Publication #3)
Total publications: 3 | Errors: 0
```

**Debug (verbose):**
```
Connecting to NATS broker at nats://localhost:4222
Successfully connected to NATS
Loaded 27 tags from flowmeter_tags.csv
Polling started with interval 5s
Read tag: Main_Line_Water_Pulse = 456
...
```

To enable debug logging:
```bash
.\flowmeter_publisher.exe -config config\flowmeter.json
# Then modify flowmeter.json logging.level to "debug"
```

### Health Checks

**Check NATS connectivity:**
```bash
nats status
# or
nats server info
```

**Check PLC reachability:**
```bash
ping 10.109.99.100
```

**Subscribe to topic to see published messages:**
```bash
nats sub plc.utilities.flowmeters
```

---

## Next Steps After Phase 1

1. **Verify Console Output** (Now)
   - Run publisher
   - Observe 3-5 data snapshots
   - Confirm all tags present
   - Note any errors

2. **Enable NATS Publishing** (Tomorrow)
   - Start NATS broker
   - Update flowmeter.json with correct URL
   - Subscribe and verify messages

3. **Connect to Real PLC** (This Week)
   - Implement OPC UA/EtherNet/IP reads
   - Test against live PLC
   - Validate water meter scaling

4. **Deploy Dashboard** (Next Week)
   - Integrate with plant_dashboard
   - Add real-time updates
   - Configure alerting

---

## Related Documentation

- **[UTILITIES_WATER_PROJECT_SUMMARY.md](../../docs/utilities/UTILITIES_WATER_PROJECT_SUMMARY.md)** - Project overview
- **[WATER_USAGE_ANALYSIS.md](../../docs/utilities/WATER_USAGE_ANALYSIS.md)** - Technical analysis
- **[README.md](./README.md)** - Quick reference

## Support

For issues:
1. Check console output - look for error messages
2. Verify configuration files exist and are readable
3. Ensure Go 1.21+ is installed: `go version`
4. Review troubleshooting section above
5. Check NATS connectivity: `nats status`

---

**Test Phase 1 Status:** Ready to start  
**Next Phase:** NATS Integration  
**Estimated Time to Phase 3:** 1 week
