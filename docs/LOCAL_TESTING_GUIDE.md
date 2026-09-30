# Local End-to-End Testing Guide
**Created:** 2026-09-30 14:45 SAST  
**Last verified:** 2026-09-30 14:45 SAST  
**Status:** Complete  
**Author:** PCH01 Engineering Team

---

## Overview

This guide sets up a **complete local testing environment** using Docker, so you can test the entire PCH01 system locally before deploying to .11.

**Benefits:**
- ✅ No risk to production data on .8 or .11
- ✅ Fast iteration (no network latency, instant rollback)
- ✅ Reproducible environment (everyone gets same setup)
- ✅ Test new features in isolation (new machines, publishers, etc.)
- ✅ Smoke test before deployment (confidence boost)

**What you'll have locally:**
- PostgreSQL 15 (5 databases: filler820, filler_rebuilt, hmps, pch01, pch01_downtime)
- NATS broker (4222)
- unified_dashboard (9000)
- gologix_publisher (configurable per machine)
- Optional: pgAdmin (5050) + NATS UI (8080)

---

## Prerequisites

```powershell
# Verify Docker is installed
docker --version
docker-compose --version

# Should output: Docker version X.X.X and Docker Compose version X.X.X
```

If Docker isn't installed, download **Docker Desktop** from https://www.docker.com/products/docker-desktop

---

## Step 1: Start Local Services

```powershell
cd d:\PCH01_Production

# Start PostgreSQL + NATS + optional UIs
docker-compose up -d

# Verify all containers are healthy
docker-compose ps
```

**Expected output:**
```
CONTAINER ID   IMAGE                STATUS              PORTS
xxx            postgres:15-alpine   Up (healthy)       0.0.0.0:5432->5432/tcp
xxx            nats:latest          Up (healthy)       0.0.0.0:4222->4222/tcp
xxx            dpage/pgadmin4       Up                 0.0.0.0:5050->80/tcp
xxx            natsio/nats-box      Up                 0.0.0.0:8080->8080/tcp
```

---

## Step 2: Verify PostgreSQL

```powershell
# Connect to local PostgreSQL
psql -h localhost -U pch01_user -d filler820_production -c "SELECT COUNT(*) FROM production_metrics;"

# Should output: count = 3 (seeded test data)
```

Or use **pgAdmin web UI:**
- URL: http://localhost:5050
- Email: admin@pch01.local
- Password: admin
- Add server: hostname=postgres, port=5432, user=pch01_user, password=pch01_password

---

## Step 3: Verify NATS

```powershell
# Check NATS is running
nats-cli sub "*" --server nats://localhost:4222

# Or use web UI (if container running):
# http://localhost:8080 (requires nats-box setup)
```

---

## Step 4: Configure unified_dashboard for Local Testing

**Current config uses production IPs (.8, .11). Update for localhost:**

Edit `source/unified_dashboard/config/machines.json`:

```json
{
  "server": {
    "port": 9000,
    "refresh_interval_ms": 5000,
    "timezone": "Africa/Johannesburg"
  },
  "databases": [
    {
      "name": "filler820_production",
      "host": "localhost",
      "port": 5432,
      "user": "pch01_user",
      "password": "pch01_password",
      "sslmode": "disable"
    },
    {
      "name": "filler_rebuilt_production",
      "host": "localhost",
      "port": 5432,
      "user": "pch01_user",
      "password": "pch01_password",
      "sslmode": "disable"
    },
    {
      "name": "hmps_production",
      "host": "localhost",
      "port": 5432,
      "user": "pch01_user",
      "password": "pch01_password",
      "sslmode": "disable"
    },
    {
      "name": "pch01_production",
      "host": "localhost",
      "port": 5432,
      "user": "pch01_user",
      "password": "pch01_password",
      "sslmode": "disable"
    }
  ],
  "machines": [
    { "id": "filler820", "name": "Filler 820", "database": { "name": "filler820_production" }, ... },
    { "id": "filler_rebuilt", "name": "Filler Rebuilt", "database": { "name": "filler_rebuilt_production" }, ... },
    { "id": "hmps", "name": "HMPS", "database": { "name": "hmps_production" }, ... },
    { "id": "vp1", "name": "VP1 Line", "database": { "name": "pch01_production" }, ... },
    { "id": "vp2", "name": "VP2 Line", "database": { "name": "pch01_production" }, ... }
  ]
}
```

---

## Step 5: Start unified_dashboard Locally

```powershell
cd d:\PCH01_Production\source\unified_dashboard

# Rebuild with local config
go build -o unified_dashboard_local.exe .

# Run locally
.\unified_dashboard_local.exe
```

**Expected output:**
```
2026-09-30 14:45:00 Listening on :9000
2026-09-30 14:45:00 Connected to filler820_production
2026-09-30 14:45:00 Connected to filler_rebuilt_production
2026-09-30 14:45:00 Connected to hmps_production
2026-09-30 14:45:00 Connected to pch01_production
```

**Verify in browser:** http://localhost:9000
- Sidebar shows all 5 machines ✅
- Each machine displays dashboard with seeded metrics ✅
- Refresh every 5 seconds works ✅

---

## Step 6: Test gologix_publisher Locally (Without Real OPC)

### Option A: Mock OPC UA (Simple)

For testing the publisher **without physical PLCs**, create a mock tag file:

```csv
tag_name,node_id,data_type,enabled
Running,mock://Running,Boolean,true
Stopped,mock://Stopped,Boolean,true
ProductionRate,mock://ProductionRate,Float,true
TotalProduced,mock://TotalProduced,Int64,true
```

Then patch gologix_publisher to handle "mock://" tags (stub implementation returning random data).

### Option B: Use Simulation Mode (Better)

Update gologix_publisher config to detect `simulation_mode: true`:

```json
{
  "machine": { "id": "filler820_sim", "name": "Filler 820 (Simulation)" },
  "simulation_mode": true,
  "simulation": {
    "running_pct": 85,
    "rate": 48.5,
    "rate_variance": 2.0
  },
  "nats": { "url": "nats://localhost:4222", "topic": "plc.Filler820" },
  "poll": { "interval": "1s" }
}
```

**Publisher behavior in simulation mode:**
- Generate realistic NATS messages every second
- Rate varies ±variance%
- Realistic up/down cycles based on running_pct

### Option C: Connect to Real OPC (Full Test)

If you want to test against the real OPC UA at 10.109.10.8:49320:

```json
{
  "machine": { "id": "filler820", "name": "Filler 820" },
  "opc": { "endpoint": "opc.tcp://10.109.10.8:49320" },
  "nats": { "url": "nats://localhost:4222", "topic": "plc.Filler820" },
  "tags": { "file": "config/tags.csv" },
  "poll": { "interval": "1s" }
}
```

**Then run publisher:**
```powershell
cd source\gologix_publisher
.\gologix_publisher.exe -config config/filler820.json

# Watch NATS messages:
nats-cli sub "plc.Filler820" --server nats://localhost:4222
```

---

## Step 7: Verify NATS Data Flow

```powershell
# Terminal 1: Subscribe to all topics
nats-cli sub "plc.*" --server nats://localhost:4222

# Terminal 2: Run gologix_publisher
cd source\gologix_publisher
.\gologix_publisher.exe -config config/filler820.json

# Expected output in Terminal 1:
# plc.Filler820: {"topic": "plc.Filler820", "machine": "filler820", "timestamp": "...", "tags": {...}}
```

---

## Step 8: Test New Machine Addition Workflow (Locally)

**Scenario:** Add a 6th machine (test_machine) without touching production.

### Step 8a: Generate Config Using Script

```powershell
cd d:\PCH01_Production

.\scripts\deploy_new_machine.ps1 `
  -MachineName "Test Machine" `
  -MachineID "test_machine" `
  -OPCTopic "TestDevice.Global" `
  -NATSTopic "plc.TestMachine" `
  -Unit "units/min"
```

**Output:**
- config/test_machine.json ✅
- config/test_machine_tags.csv ✅
- config/test_machine_schema.sql ✅

### Step 8b: Create Database Locally

```powershell
# Copy schema to docker container
docker exec pch01_postgres_local psql -U pch01_user -d postgres -f - < source\gologix_publisher\config\test_machine_schema.sql

# Verify
psql -h localhost -U pch01_user -d test_machine_production -c "\dt"
```

### Step 8c: Add to Dashboard Config

Edit `machines.json`, add new entry:
```json
{
  "id": "test_machine",
  "name": "Test Machine",
  "database": { "name": "test_machine_production" },
  "nats_topic": "plc.TestMachine",
  "unit": "units/min"
}
```

### Step 8d: Restart Dashboard

Kill the running unified_dashboard, rebuild, and restart:
```powershell
# Kill existing
# Ctrl+C in terminal running dashboard

# Rebuild
cd source\unified_dashboard
go build -o unified_dashboard_local.exe .

# Run
.\unified_dashboard_local.exe
```

**Verify:** http://localhost:9000 shows 6th machine in sidebar ✅

### Step 8e: Simulate Publisher for Test Machine

```powershell
cd source\gologix_publisher

# Edit config/test_machine.json to enable simulation_mode:
# "simulation_mode": true

.\gologix_publisher.exe -config config/test_machine.json

# Watch NATS:
nats-cli sub "plc.TestMachine" --server nats://localhost:4222
```

**Result:**
- Dashboard receives plc.TestMachine messages ✅
- Test machine metrics update in real-time ✅
- No code changes needed (config-only addition) ✅

---

## Step 9: Complete End-to-End Scenario

**Test the full workflow locally:**

1. ✅ Docker services running (PostgreSQL + NATS)
2. ✅ unified_dashboard connected to local DBs
3. ✅ Dashboard displaying 5 machines (with seeded data)
4. ✅ gologix_publisher running (simulation mode or real OPC)
5. ✅ NATS messages flowing to dashboard
6. ✅ Add new test machine via script
7. ✅ New machine appears in dashboard
8. ✅ Test machine metrics update

**Time to completion:** ~30 minutes (vs. 2-3 hours deploy-test-fix cycle)

---

## Step 10: Reset / Clean Up

```powershell
# Stop all services
docker-compose down

# Remove volumes (data) — starts fresh next time
docker-compose down -v

# Remove images (if you want to rebuild)
docker-compose down --rmi all
```

---

## Troubleshooting

### PostgreSQL won't start
```powershell
docker-compose logs postgres

# Check if port 5432 is already in use
netstat -an | findstr 5432

# Kill existing process or map to different port
# Edit docker-compose.yml: ports: ["5433:5432"]
```

### NATS not receiving messages
```powershell
# Check NATS is running
docker-compose ps nats

# Check publisher is connecting
# Look for error logs in publisher console

# Verify topic is correct (case-sensitive)
nats-cli sub "plc.Filler820" --server nats://localhost:4222
```

### Dashboard not loading
```powershell
# Check database connectivity
psql -h localhost -U pch01_user -d filler820_production -c "SELECT 1;"

# Check dashboard logs
# Run with verbose logging: ./unified_dashboard_local.exe -v

# Verify machines.json localhost IPs
```

### Can't connect to localhost databases from dashboard
Make sure machines.json has:
```json
"host": "localhost",  (not "127.0.0.1" which may bypass network)
"sslmode": "disable"  (important for local testing)
```

---

## Next Steps After Local Testing

Once everything works locally:

1. **Commit changes to feature branch**
   ```powershell
   git add docker-compose.yml docker/postgres/init.sql docs/LOCAL_TESTING_GUIDE.md
   git commit -m "Local E2E testing: docker-compose + postgres + nats setup"
   ```

2. **Prepare for .11 deployment**
   - Revert machines.json to production IPs (10.109.10.8)
   - Test one machine on .11 first (Filler820)
   - Parallel-run old + new for 1 week
   - Full cutover after verification

3. **Document any issues found**
   - Add troubleshooting notes to OPERATIONS_GUIDE.md
   - Update ADD_MACHINE_BLUEPRINT.md with lessons learned

---

## Local vs. Production Testing Comparison

| Aspect | Local | Production (.11) |
|--------|-------|------------------|
| **Speed** | Fast (5-10 min per test) | Slow (30 min deploy cycle) |
| **Risk** | None (isolated) | Medium (live data) |
| **Repeatability** | Perfect (docker-compose) | Good (NSSM services) |
| **OPC UA connection** | Simulation/mock | Real PLCs (10.109.99.x) |
| **NSSM services** | Not tested locally | Tested on .11 only |
| **Database schema** | Seeded test data | Real production data |

**Recommendation:** Use local for 80% of testing, .11 for final 20% (NSSM, network, real OPC).

---

## Files Reference

- **docker-compose.yml** — Container orchestration (PostgreSQL + NATS + UIs)
- **docker/postgres/init.sql** — Schema + seeded data
- **machines.json (local)** — Updated to use localhost:5432
- **gologix_publisher config** — Simulation mode for testing without real OPC
- **This guide** — Complete end-to-end testing workflow

