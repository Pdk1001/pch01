# HMPS Service Deployment — Windows Server 2016

## Contents

| File | Purpose |
|------|---------|
| `hmps_publisher.exe` | Reads HMPS OPC UA tags, publishes to NATS (`plc.HMPS`) |
| `downtime_tracker_hmps.exe` | Monitors NATS for HMPS stoppages, REST API on :8084 |
| `config/tags.csv` | OPC UA tag list for hmps_publisher |
| `hmps_config.json` | Configuration for downtime_tracker (NATS URL, DB path, API port) |
| `HMPS_category_mapping.csv` | Fault-to-category mapping for auto-reason classification |
| `install_services.bat` | NSSM installer — run once as Administrator |
| `uninstall_services.bat` | NSSM uninstaller |

## Prerequisites

- NSSM installed and on PATH: https://nssm.cc/download
- NATS Server running on `10.109.10.8:4222`
- KEPServer OPC UA on `opc.tcp://10.109.10.8:49320`

## Install Steps

1. Copy this entire `hmps` folder to `C:\Services\hmps\` on the server
2. Open a command prompt **as Administrator**
3. Run `install_services.bat`
4. Verify: `nssm status HMPS_Publisher` and `nssm status HMPS_DowntimeTracker`
5. Check API: `curl http://localhost:8084/api/health`

## Logs

Stored in `C:\Services\hmps\logs\`. Rotated at 10 MB automatically via NSSM.

## Data

SQLite database: `C:\Services\hmps\data\hmps_downtime.db`  
Created automatically on first run — back up periodically.

## Updating

1. Stop services: `nssm stop HMPS_Publisher` and `nssm stop HMPS_DowntimeTracker`
2. Overwrite the `.exe` files
3. Start services: `nssm start HMPS_Publisher` and `nssm start HMPS_DowntimeTracker`

## Service Start Order

NATS Server → HMPS_Publisher → HMPS_DowntimeTracker  
(downtime tracker subscribes to NATS; publisher must be up first for live data, but tracker will wait and reconnect automatically)

## Dashboard (runs on developer laptop)

The dashboard connects to this server on port 8084 for the Downtime API.  
It does not need to run on this server.
