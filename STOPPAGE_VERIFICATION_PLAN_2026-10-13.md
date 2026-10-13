# VP1/VP2 Stoppage Logging Verification Plan
**Created:** 2026-10-13 08:55 SAST  
**Status:** IN PROGRESS  
**Objective:** Verify that real VP1/VP2 machine stoppages are being captured and persisted

---

## Current Situation

✅ **Machine Events:** VP1 and VP2 have both gone into STOPPED state (as reported by user)

⏳ **Docker Status:** Docker Desktop crashed during verification. Attempting recovery. PostgreSQL and NATS services depend on Docker being online.

✅ **Application Services Running:**
- `unified_dashboard_local` (PID 28364) - Last started 2026-10-13 06:57:02
- `gologix_publisher` (PID 5852) - VP1 publisher
- `gologix_publisher` (PID 10580) - VP2 publisher  
- `gologix_publisher` (PID 11204) - Filler820 publisher

---

## Verification Strategy

Once Docker is back online, we need to verify the complete end-to-end stoppage flow:

### 1. **NATS Message Verification**
Check if stoppage messages were published to NATS:

```
Topic: pch01/vp1/status → Should contain STOPPED status with timestamp
Topic: pch01/vp2/status → Should contain STOPPED status with timestamp
```

**Dashboard subscribes to these topics** and caches the latest message in memory.

### 2. **Database Persistence Verification**
Query PostgreSQL `pch01_production` database for recent stoppage events:

```sql
-- Check VP1/VP2 downtime_events table
SELECT 
    machine,
    started_at,
    ended_at,
    duration_seconds,
    fault_code,
    fault_description
FROM downtime_events
WHERE started_at >= NOW() - INTERVAL '30 minutes'
ORDER BY started_at DESC;

-- Check shift_summaries for updated metrics
SELECT
    machine,
    shift_start,
    running_seconds,
    stopped_seconds,
    held_seconds,
    produced_count,
    efficiency_pct
FROM shift_summaries
WHERE shift_start >= NOW() - INTERVAL '1 day'
ORDER BY shift_start DESC;
```

### 3. **Dashboard API Verification**
Query the unified dashboard API endpoints:

```
GET http://localhost:9000/api/machines/vp1/reporting
GET http://localhost:9000/api/machines/vp2/reporting

Expected response: ReportingResponse with:
  - Current shift summary (produced_count, runtime, downtime)
  - Stoppages array containing recent stoppage events
  - Each stoppage with: started_at, ended_at, duration_min, reason/fault_code
```

### 4. **Browser UI Verification**
Open the dashboard at `http://localhost:9000` and check:

- VP1 dashboard: Should show STOPPED status and last stoppage details
- VP2 dashboard: Should show STOPPED status and last stoppage details
- Stoppage timeline: Should display stoppage event with start/end times
- Shift summary: Downtime minutes should be updated

---

## Queries to Execute When Docker is Online

**Connection String:**
```
Host: localhost
Port: 5432
Database: pch01_production
User: postgres
Password: postgres
```

**Quick Query (psql/DBeaver):**
```sql
-- Most recent stoppages
SELECT 'downtime_events' as table_name,
       started_at,
       ended_at,
       EXTRACT(EPOCH FROM (COALESCE(ended_at, NOW()) - started_at))::int as duration_sec,
       fault_code,
       fault_description
FROM downtime_events
WHERE started_at >= NOW() - INTERVAL '1 hour'
ORDER BY started_at DESC
LIMIT 20;
```

---

## Expected Findings

### Scenario A: Stoppage Captured (✅ Success)
- Downtime events exist with `started_at` timestamp matching stoppage occurrence
- If machine has resumed: `ended_at` timestamp is present
- If machine still stopped: `ended_at` is NULL
- Dashboard API returns stoppages in reporting response
- Browser UI displays stoppage timeline and updated metrics

### Scenario B: Partial Capture (⚠️ Issue)
- NATS received stoppage message (can check log timestamps)
- Dashboard service crashed or missed message
- Database has NO downtime event created
- **Action:** Check if gologix_publisher has downtime event creation logic
- **Action:** Verify database connectivity from publisher process

### Scenario C: No Capture (❌ Issue)
- NATS messages exist but publisher didn't process them
- Database tables empty for recent timestamps
- **Cause:** Publisher process crashed, lost connectivity, or logic not implemented
- **Action:** Check publisher logs (if any) for errors
- **Action:** Verify PLC connectivity (via NATS message timestamps)

---

## How Stoppages Should Be Captured

### Flow 1: Publisher → Database (Direct)
```
gologix_publisher reads PLC data
  ↓
Detects running→stopped transition
  ↓
Creates downtime_events row in PostgreSQL
  ↓
Publishes NATS message with status=STOPPED
```

### Flow 2: Publisher → NATS → Dashboard → UI (Real-time)
```
gologix_publisher publishes to NATS
  ↓
Dashboard subscribes and caches latest message
  ↓
Browser polls /api/machines/{id}/dashboard
  ↓
Returns current status from NATS cache
  ↓
UI updates in real-time (refresh every 5-10 sec)
```

### Flow 3: Dashboard → API → Database (Historical)
```
Browser requests /api/machines/{id}/reporting
  ↓
Dashboard queries shift_summaries and downtime_events
  ↓
Returns historical stoppage data for shift
  ↓
Browser renders stoppage timeline
```

---

## Critical Components to Verify

1. **gologix_publisher** - Does it detect machine transitions and create downtime records?
   - Look for downtime event creation in source code
   - Check if it has direct database write capability

2. **unified_dashboard** - Does it query downtime_events correctly?
   - Verified: `GetMachineReporting()` queries `downtime_events` table
   - Verified: Query filters by `started_at >= NOW() - INTERVAL '1 day'`
   - Verified: Returns stoppages in API response

3. **PostgreSQL** - Are downtime_events being created?
   - Table exists in init.sql schema
   - Columns: machine, started_at, ended_at, duration_seconds, fault_code, fault_description

4. **NATS** - Are stoppage messages being published?
   - Topics: `pch01/vp1/status`, `pch01/vp2/status`
   - Should include state and timestamp in payload

---

## Next Action Steps

### Immediate (Once Docker Recovers):
1. Restart Docker daemon completely: `wsl --shutdown` + Docker Desktop restart
2. Wait for PostgreSQL and NATS to come online
3. Run the SQL queries above to check for downtime_events
4. Query dashboard API to verify stoppages appear in reporting

### If Stoppages Not Found:
1. Check gologix_publisher code for downtime creation logic
2. Verify publisher has database connection (check for connection errors)
3. Check if publisher is detecting state transitions
4. Verify downtime_events table schema matches query expectations
5. Check if shift_summaries are being updated

### If Dashboard API Returns No Data:
1. Verify database connectivity from dashboard
2. Check dashboard logs for query errors
3. Verify GetMachineReporting query is reaching database
4. Test database connection manually from dashboard host

---

## Testing Timeline

- **Current:** User reported VP1/VP2 stoppages at 2026-10-13 08:55 SAST
- **Duration:** Exact stoppage duration unknown (still ongoing or already resumed?)
- **Verification window:** While stoppages are recent/fresh in system

If machines resume before we can verify, downtime_events will show:
- `started_at`: Stoppage start time
- `ended_at`: Resume time
- `duration_seconds`: Calculated difference

This will still allow verification even if machines are running again.

---

## Success Criteria

✅ **Complete Success:**
- Downtime events exist in PostgreSQL with correct timestamps
- Dashboard API returns stoppage data in /reporting endpoint
- Browser UI displays stoppages on machine dashboard
- All three flows (Publisher→DB, Publisher→NATS, Dashboard→API) working

⚠️ **Partial Success:**
- Some data captured but not all flows working
- May indicate missing component or partial implementation

❌ **Failure:**
- No downtime events in database
- No stoppages in API response
- UI shows stoppages as RUNNING
- Indicates logic gap in capture or persistence

---

## Recovery Plan if Docker Fails Again

If Docker becomes unavailable during testing:

1. **Last known good state:** 2026-10-12 14:57 SAST (previous session)
2. **Backup verification:** Can check application process status without Docker
3. **Alternative:** Query local NATS cache from publisher (if accessible)
4. **Ultimate fallback:** Create mock downtime data to test UI without database

---

## Files to Monitor

- [aggregator.go](../source/unified_dashboard/aggregator.go) - Line 560-605 contains downtime query logic
- [models.go](../source/unified_dashboard/models.go) - StoppageInfo struct definition
- [handlers.go](../source/unified_dashboard/handlers.go) - Line ~100-120 getMachineReporting endpoint
- docker/postgres/init.sql - downtime_events table schema
- [master.md](../master.md) - Context anchor (update when verification complete)

---

## Related Sessions

- [2026-10-13-01 Housekeeping and cleanup](./2026-10-13-01_housekeeping-cleanup.md) - Cleanup completed just before this stoppage event
- [SCHEMA_RECONCILIATION_2026-10-13.md](../SCHEMA_RECONCILIATION_2026-10-13.md) - Schema reconciliation and field mapping

