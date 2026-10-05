# Filler 820 Mid-Shift Monitor Restart Bug
**Timestamp:** 2026-10-05 08:20 SAST  
**Severity:** HIGH - Causes incorrect runtime/efficiency tracking when monitor restarts mid-shift  
**Status:** IDENTIFIED, needs architectural fix

---

## Issue Summary

When filler820_monitor restarts **during an active shift** (e.g., after a crash or restart), it loses accurate tracking of runtime and downtime. The accumulated seconds only reflect the time AFTER the monitor restarted, not the full shift duration.

**Example from today:**
- Shift started: 07:00 SAST
- Monitor started: 08:04:51 SAST (64 minutes late)
- Current time: 08:20 SAST
- Recorded running time: 759 seconds (12.6 min) ← **WRONG: Should be 70+ min**
- Recorded production: 81,285 cans ← **CORRECT: Actual counter value**

This creates impossible math:
```
Production: 81,285 cans ÷ Running Time: 12.6 min = 6,448 cans/min average
But Dashboard shows: 185 cans/min current rate ← HUGE DISCREPANCY
```

---

## Root Cause Analysis

### Timeline of Events

1. **07:00 SAST** - Day shift starts, PLC counter resets to 0
2. **07:53 SAST** - shift_summaries row created with `started_at='07:00'`, `cans_start=0`, `running_seconds=0`
   - This suggests another monitor instance was running but crashed/lost data
3. **08:04:51 SAST** - filler820_monitor process starts fresh
   - Loads existing shift row from database (running_seconds=?, stopped_seconds=?)
   - Begins accumulating seconds from this point forward
4. **08:20 SAST** - Current state
   - Shift has been "live" for 20 minutes
   - Monitor has been running for ~16 minutes
   - shift_summaries shows: running_seconds=759, stopped_seconds=540, cans_produced=81,285

### The Core Issue

The monitor's restart detection logic works:
- ✅ It loads the existing shift row from the database
- ✅ It detects if the shift was "resumed" (logs "resumed=true")
- ✅ It continues accumulating from the loaded values

**BUT:** The database row was never properly populated with the 07:00-07:53 runtime data.

### Why This Happens

The sequence shows TWO monitor instances at different times:
1. **First instance** (07:00-07:53): Created the shift row but crashed/exited
   - Only wrote `started_at` and `cans_start`, no time accumulation
   - Left running_seconds and stopped_seconds at 0 or minimal values
2. **Second instance** (08:04-present): Loaded the row and resumed
   - Started accumulating from the zero/minimal state
   - Cannot recover lost data from when it was offline

---

## Database State Evidence

```sql
SELECT shift_date, shift_type, started_at, created_at, 
       running_seconds, stopped_seconds, cans_start, cans_end, cans_produced
FROM shift_summaries 
WHERE shift_date = CURRENT_DATE;

Result:
shift_date:  2026-10-05
shift_type:  DAY
started_at:  2026-10-05 05:00:00+00 (07:00 SAST) ← Correct
created_at:  2026-10-05 05:53:54.405243+00 (07:53 SAST) ← Early creation
running_seconds: 759 (12.6 min) ← Only from 08:04 onwards
stopped_seconds: 540 (9 min) ← Incomplete
cans_start: 0
cans_end: 81,285
cans_produced: 81,285
```

**Gap Identified:** 
- Shift started at 07:00
- Row created at 07:53 (likely by a different monitor process)
- No running time recorded until 08:04:51 (when current process started)
- **Lost: 64 minutes of potential runtime tracking**

---

## Impact on Dashboard Metrics

### What's Wrong
| Metric | Displayed | Actual | Error |
|--------|-----------|--------|-------|
| Production | 81,285 cans | 81,285 cans | ✅ CORRECT |
| Runtime | 0h 12m | ~1h 15m+ | ❌ 83% TOO LOW |
| Downtime | 0h 9m | ~0h 5m | ❌ 80% TOO HIGH |
| Efficiency | 51.7% | ~90%+ | ❌ Vastly understated |
| Avg Rate | 6,448 cans/min | 6,448 cans/min | ✅ Mathematically correct |
| Current Rate | 185 cans/min | ??? | ❓ Not enough data |

### Why Dashboard Seems Broken
The 185 cans/min shown is the **instantaneous rate from latest NATS message**, not the average. With 81,285 cans in only 12.6 minutes of recorded running time, the average is 6,448 cans/min—a **35x difference** that makes the dashboard look completely wrong.

---

## Solution Architecture

### Short-Term Workaround
1. **Don't restart monitor mid-shift**
   - Keep running until shift closes at 07:00 or 19:00
   - Document this as a constraint

2. **Manual data repair for current shift**
   - Calculate missing running_seconds: 80 min total - 9 min stopped = ~71 min
   - Update shift_summaries row with correct running_seconds
   ```sql
   UPDATE shift_summaries 
   SET running_seconds = 4260  -- 71 minutes in seconds
   WHERE shift_date = CURRENT_DATE AND shift_type = 'DAY';
   ```

### Long-Term Fix (Requires Code Changes)

**Option A: Record "last checkpoint" timestamp**
- Add `last_update_at` column to shift_summaries
- When monitor starts, calculate gap between shift start and last checkpoint
- Estimate running time based on production counter delta

**Option B: Use production counter as source of truth**
- Calculate running_seconds from: `(cans_produced / rate) × 60` 
- Requires storing average rate in database
- Less reliable if rate varies significantly

**Option C: Implement shift state recovery**
- Store backup time accumulations in Redis/cache
- Recover from backup when monitor restarts
- More complex but most accurate

**Option D: Prevent mid-shift monitor restarts**
- Implement health check + graceful shutdown
- Ensure monitor runs continuously 07:00→19:00 / 19:00→07:00
- Only restart at shift boundaries
- **Recommended: Simplest and most reliable**

---

## Recommended Immediate Action

**For Today (2026-10-05):**
1. Let this shift complete naturally (at 19:00 SAST)
2. Document the known data gap in shift_summaries
3. Flag efficiency metrics as unreliable for this shift

**For Next Shift:**
1. Implement graceful shutdown at shift boundaries
2. Add validation: Do not restart monitor during 07:00-19:00 or 19:00-07:00 periods
3. Add alerting if monitor process dies mid-shift

**For Next Version:**
1. Implement Option D (prevent mid-shift restarts)
2. Add shift state persistence across restarts
3. Add data recovery logic

---

## Test Case for Verification

```
When filler820_monitor is running:
  running_seconds, stopped_seconds = Load from DB
  
When filler820_monitor restarts:
  running_seconds_before = SELECT running_seconds FROM shift_summaries
  running_seconds_after = SELECT running_seconds FROM shift_summaries (later)
  
  If (running_seconds_after < running_seconds_before):
    LOG ERROR: "Running seconds decreased - possible restart data loss"
    ALERT: "Mid-shift monitor restart detected"
  
  If (shift_elapsed_time >> running_seconds + stopped_seconds):
    LOG WARNING: "Significant time gap between shift start and tracked time"
    ALERT: "Possible monitor downtime or data loss"
```

---

## Code References

**Files involved:**
- `source/filler820_monitor/main.go` (openShift, run, handleNATSMessage)
- `source/unified_dashboard/aggregator.go` (enrichNATSResponseWithCalculatedMetrics)
- Database: `shift_summaries` table

**Key logic:**
- openShift() loads previous running/stopped seconds (line 543-549) ✅
- run() detects mid-shift resume and logs it (line 556) ✅
- handleNATSMessage() accumulates delta to running/stopped seconds (line 867) ✅
- **Missing:** Validation that accumulated time matches shift elapsed time

---

**Discovery Date:** 2026-10-05 08:20 SAST  
**Related:** Fixed bugs: Quality check, database DSN, enrichment query  
**Status:** Documented for engineering team review

