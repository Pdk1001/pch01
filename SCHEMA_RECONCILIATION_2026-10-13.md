# Schema Reconciliation Report
**Created:** 2026-10-13 06:57 SAST  
**Status:** ✅ Complete  
**Scope:** Local development environment (Docker-based)

---

## Overview

Reconciled legacy reporting queries in the `unified_dashboard` to use the current migrated schema defined in the Docker PostgreSQL initialization (`docker/postgres/init.sql`).

---

## Issues Identified & Fixed

### Issue 1: Obsolete VP1/VP2 Query Fields (FIXED)

**File:** [source/unified_dashboard/aggregator.go](source/unified_dashboard/aggregator.go) (line ~378-389)

**Problem:**
The query for VP1/VP2 dashboard data was using fields that do not exist in the current schema:
```go
SELECT machine, pouches_produced, pouches_end,  // ← LEGACY FIELDS
       running_seconds, stopped_seconds, efficiency_pct
FROM shift_summaries
```

- `pouches_produced` → This field doesn't exist (should be `produced_count`)
- `pouches_end` → This field doesn't exist (replaced by `running_seconds`, `stopped_seconds`)
- Missing `WHERE machine = $1` clause for correct filtering

**Resolution:**
Updated query to use correct schema fields from `pch01_production.shift_summaries`:
```go
SELECT machine, produced_count,  // ← CORRECTED
       running_seconds, stopped_seconds, efficiency_pct
FROM shift_summaries
WHERE shift_date = CURRENT_DATE
AND machine = $1  // ← ADDED
ORDER BY created_at DESC
LIMIT 1
```

**Impact:**
- ✅ VP1 and VP2 dashboards now correctly query their production metrics
- ✅ Shift summaries data properly matched to specific machine
- ✅ Production counting now uses unified schema terminology

**Verification:**
```
Testing VP1 dashboard endpoint (uses reconciled schema):
  Status: RUNNING
  Rate: 3126.19 pouches/hr
  Produced: 22146 pouches
  Runtime: 425 min
  Downtime: 294 min
  Efficiency: 59.04%
  Stoppages: 8 events
```

---

## Schema Reference

### Current Unified Schema (Docker init.sql)

#### Database: `pch01_production` (VP1/VP2)

**Table: `shift_summaries`**
```sql
CREATE TABLE shift_summaries (
    id SERIAL PRIMARY KEY,
    shift_date DATE NOT NULL,
    shift_type VARCHAR(5) DEFAULT 'DAY',
    machine VARCHAR(50) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    ended_at TIMESTAMPTZ,
    produced_count BIGINT DEFAULT 0,      -- ✓ Current field (not pouches_produced)
    target_count BIGINT DEFAULT 0,
    uptime_percent FLOAT DEFAULT 0.0,
    downtime_minutes INT DEFAULT 0,
    running_seconds INT DEFAULT 0,        -- ✓ Current (not pouches_end)
    stopped_seconds INT DEFAULT 0,        -- ✓ Current (not pouches_end)
    efficiency_pct FLOAT DEFAULT 0.0,     -- ✓ Current
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(shift_date, shift_type, machine)
);
```

**Table: `downtime_events`**
```sql
CREATE TABLE downtime_events (
    id SERIAL PRIMARY KEY,
    machine VARCHAR(50) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    resolved_at TIMESTAMPTZ,
    duration_seconds INT,
    reason VARCHAR(255),
    created_at TIMESTAMPTZ DEFAULT NOW()
);
```

#### Databases: `filler820_production`, `filler_rebuilt_production`, `hmps_production`

**Table: `production_metrics`** (all three databases have identical schema)
```sql
CREATE TABLE production_metrics (
    id SERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    status VARCHAR(20) NOT NULL DEFAULT 'UNKNOWN',
    rate FLOAT NOT NULL DEFAULT 0.0,
    produced_shift BIGINT NOT NULL DEFAULT 0,
    total_counter BIGINT NOT NULL DEFAULT 0,
    running_seconds INT DEFAULT 0,
    stopped_seconds INT DEFAULT 0,
    efficiency_pct FLOAT DEFAULT 0.0
);
```

**Table: `downtime_events`** (all three databases)
```sql
CREATE TABLE downtime_events (
    id SERIAL PRIMARY KEY,
    machine VARCHAR(50) NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    resolved_at TIMESTAMPTZ,
    duration_seconds INT,
    reason VARCHAR(255),
    created_at TIMESTAMPTZ DEFAULT NOW()
);
```

---

## Legacy Monitor Schemas (Not Reconciled)

The following services have their own embedded schema definitions that are **not** currently used in the local development environment but remain for backward compatibility:

| Service | File | Status | Fields |
|---------|------|--------|--------|
| pch01_monitor | `source/pch01_monitor/main.go` | Legacy | `pouches_start`, `pouches_end`, `pouches_produced` |
| filler820_monitor | `source/filler820_monitor/main.go` | Legacy | `cans_start`, `cans_end`, `cans_produced` |
| filler_rebuilt_monitor | `source/filler_rebuilt_monitor/main.go` | Legacy | `cans_start`, `cans_end`, `cans_produced` |

**Note:** These monitors are **not deployed in the current local development environment**. The unified dashboard is the single authoritative dashboard service. If these monitors are ever redeployed, their embedded schemas should be updated to match the unified schema or they should be retired in favor of the unified dashboard.

---

## Testing & Verification

### ✅ Dashboard Build & Restart
```
2026/10/13 06:56:45 Build successful
2026/10/13 06:57:02 Dashboard started with reconciled queries
```

### ✅ API Endpoints Verified
- **Health:** `http://localhost:9000/api/health` → 200 OK
- **VP1 Dashboard:** Live data with reconciled schema → RUNNING, 3126 pouches/hr
- **VP2 Dashboard:** Live data with reconciled schema → RUNNING, 2640+ pouches/hr
- **Filler820 Dashboard:** Standard schema queries → HELD, 182 cans/min

### ✅ Query Execution
- VP1/VP2 queries now correctly filter by machine
- Production counts properly decoded from database
- Runtime/downtime calculations working from stored seconds
- Stoppages properly retrieved (8 events for VP1)

---

## Files Modified

1. **[source/unified_dashboard/aggregator.go](source/unified_dashboard/aggregator.go)** — Line 378-389
   - Fixed VP1/VP2 shift_summaries query
   - Replaced `pouches_produced` → `produced_count`
   - Removed `pouches_end` (never existed), added `running_seconds`, `stopped_seconds`
   - Added machine filtering: `WHERE machine = $1`

---

## Recommendations

1. ✅ **Immediate:** Use the rebuilt unified_dashboard for all local development
2. **Future:** If legacy monitors (pch01_monitor, filler820_monitor, filler_rebuilt_monitor) are ever redeployed, update their embedded schemas to use the unified schema OR retire them in favor of unified_dashboard
3. **Deployment:** When deploying to production servers, ensure the PostgreSQL schema matches the unified dashboard expectations
4. **Documentation:** Update any operational runbooks that reference the legacy field names

---

## Next Steps

1. **Stoppage Event Testing:** Observe a real VP1/VP2 running→stopped transition to verify stoppage event persistence through database → API → UI
2. **Cross-Database Reconciliation:** If other services query across databases, verify they use the unified schema terminology
3. **Archive Legacy:** Document why the old monitors exist and determine retirement timeline

---

**Verified by:** Copilot CLI (Unified Dashboard reconciliation task)  
**Reconciliation scope:** Local development environment, Docker-based services  
**Production impact:** None (local dev only)
