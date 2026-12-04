# Water Usage Tracking & Utilities Dashboard Analysis

**Created:** 2026-10-20 07:53 SAST  
**Last verified:** 2026-10-20 07:53 SAST  
**Status:** Analysis Complete - Ready for Implementation

---

## Executive Summary

This document analyzes the existing water usage calculation methods in **MN02_High_Speed_Tasks.L5X** and provides a design pattern for creating a comprehensive **Utilities** section that tracks Daily, Weekly, and Monthly water consumption totals.

---

## Current Water Usage Implementation (MN02_High_Speed_Tasks.L5X)

### Architecture Overview

The system currently uses **pulse-count based water dosing** across multiple process areas:

#### 1. **Mixer Water Dosing** (3 Mixers)
- **Tags Involved:**
  - `ABK02_MN02_Mixer1_Water_Dosing.Setpoint` — Target water weight in lbs
  - `Mixer1_Water_CNT` — Counter tracking pulse accumulation
  - `Main_Line_Water_Pulse` — Input pulse from water meter

- **Logic Pattern (Rung Example):**
  ```
  [XIC(ABK02_MN02_Mixer1_Water_Dosing.Start) 
      [ONS(Mixer_ONS.1) 
          [ADD(ABK02_MN02_Mixer1_Water_Dosing.Setpoint, 1, Mixer1_Water_Final_setpoint)
          ,RES(Mixer1_Water_CNT)
          ,MOV(0, ABK02_MN02_Mixer1_Water_Dosing.Actual)
      ]
      ,MOV(Mixer1_Water_CNT.ACC, ABK02_MN02_Mixer1_Water_Dosing.Actual)
      ,MOV(Mixer1_Water_Final_setpoint, Mixer1_Water_CNT.PRE)
      ,XIC(Main_Line_Water_Pulse) CTU(Mixer1_Water_CNT,?,?)
      ,XIO(ABK02_MN02_Mixer1_Water_Dosing.Hold) OTL(V51002.ProgCommand)
      ,GEQ(Mixer1_Water_CNT.ACC, Mixer1_Water_Final_setpoint) OTE(Mixer1_Water_Complete)
      ,[XIC(Mixer1_Water_CNT.DN) ,XIC(Mixer1_Water_Complete)]
          [OTU(ABK02_MN02_Mixer1_Water_Dosing.Start)
          ,RES(Mixer1_Water_CNT)
      ]
  ]
  ```

- **Key Points:**
  - Counter-Up (CTU) increments on each `Main_Line_Water_Pulse` pulse
  - Accumulator (`Mixer1_Water_CNT.ACC`) tracks total pulses for this dose
  - Preset (`Mixer1_Water_CNT.PRE`) is set from calculated setpoint
  - When `ACC >= PRE`, the dose is complete and valve closes

#### 2. **Gravy Tank Water Dosing** (2 Tanks)
- **Tags Involved:**
  - `GravyTnk1_Water_CNT` / `GravyTnk2_Water_CNT` — Counters
  - `BackUp_Gravy_Pulse` — Fallback pulse source
  - Same pulse-count accumulation logic

#### 3. **Water Pulse Sources**
- `Main_Line_Water_Pulse` — Primary water meter pulse input (used by Mixers, Gravy Tanks)
- `BackUp_Gravy_Pulse` — Backup pulse for Gravy tanks if primary fails
- **Assumption:** Each pulse = 1 unit (liters, gallons, or ounces — scaling constant needed)

---

## Current Limitations

1. **Per-Dose Tracking Only** — Individual `*.ACC` values reset after each dose; no running totals
2. **No Historical Retention** — Counters reset; no memory of what was used today/this week/month
3. **No Scheduled Rollover** — No automatic reset at day/week/month boundaries
4. **No Persistence** — If PLC reboots, totals are lost
5. **No Audit Trail** — Cannot trace usage back to specific recipes or time windows

---

## Proposed Solution: Utilities STL Program

### Architecture

A dedicated **STL routine** will:
1. **Accumulate** water from pulse sources into persistent storage
2. **Aggregate** by time window (Daily, Weekly, Monthly)
3. **Snapshot** at boundaries (midnight, week-end, month-end)
4. **Calculate** usage rates and summary statistics
5. **Display** via HMI/Dashboard sections

### Data Structure

#### A. Pulse Input Tags (Read from existing system)
```
Main_Line_Water_Pulse       [BOOL]  — Primary water meter pulse
BackUp_Gravy_Pulse         [BOOL]  — Gravy tank backup pulse
```

#### B. Real-Time Accumulators (Per-routine cycle)
```
Water_Raw_Pulse_Count       [DINT]  — Raw pulse counter
Water_Last_State            [BOOL]  — Previous pulse state (for edge detection)
Water_Pulse_Latch           [BIT]   — One-shot per pulse
```

#### C. Daily/Weekly/Monthly Storage
```
Water_Usage_Daily           [DINT]  — Accumulated pulses for current day
Water_Usage_Weekly          [DINT]  — Accumulated pulses for current week
Water_Usage_Monthly         [DINT]  — Accumulated pulses for current month
Water_Usage_Daily_Last      [DINT]  — Previous day total (for day-end snapshot)
Water_Usage_Weekly_Last     [DINT]  — Previous week total
Water_Usage_Monthly_Last    [DINT]  — Previous month total
```

#### D. Time Reference Tags
```
Current_Day_of_Month        [INT]   — Updated by controller clock
Current_Week_of_Year        [INT]   — Updated by controller clock
Current_Month               [INT]   — Updated by controller clock
Last_Day_Snapshot           [INT]   — Day when last snapshot taken
Last_Week_Snapshot          [INT]   — Week when last snapshot taken
Last_Month_Snapshot         [INT]   — Month when last snapshot taken
```

#### E. Converted Output Tags (for display, assumes 1 pulse = 1 liter)
```
Water_Daily_Liters          [REAL]  — Daily total in liters
Water_Weekly_Liters         [REAL]  — Weekly total in liters
Water_Monthly_Liters        [REAL]  — Monthly total in liters
Water_Daily_Rate_LPH        [REAL]  — Liters per hour (for rate trending)
Water_Last_Day_Liters       [REAL]  — Yesterday's total
Water_Last_Week_Liters      [REAL]  — Last week's total
Water_Last_Month_Liters     [REAL]  — Last month's total
```

---

## Proposed STL Program Structure

### File: `Utilities.L5X` (New)

```structured text
(* Water Usage Tracking Routine *)
(* Purpose: Accumulate and snapshot water consumption by time window *)

PROGRAM Utilities
(* Main routine signature *)
END_PROGRAM

ROUTINE Water_Usage_Accumulation
(* Purpose: Count pulses and accumulate into current-period buckets *)
(* Called: Every scan (or every 100ms via timer) *)

VAR
    Current_Day_Cache       : INT;
    Current_Week_Cache      : INT;
    Current_Month_Cache     : INT;
END_VAR

(* =================================================== *)
(* RUNG 1: Edge-detect water pulse (one-shot per pulse) *)
(* =================================================== *)
(* IF pulse changed 0→1, set latch to count once *)
IF (Main_Line_Water_Pulse AND NOT Water_Last_State) THEN
    Water_Pulse_Latch := TRUE;
    Water_Last_State := Main_Line_Water_Pulse;
ELSIF NOT Main_Line_Water_Pulse THEN
    Water_Last_State := FALSE;
END_IF;

(* =================================================== *)
(* RUNG 2: Increment raw counter on pulse latch *)
(* =================================================== *)
IF Water_Pulse_Latch THEN
    Water_Raw_Pulse_Count := Water_Raw_Pulse_Count + 1;
    Water_Pulse_Latch := FALSE;
END_IF;

(* =================================================== *)
(* RUNG 3: Accumulate pulse into Daily bucket *)
(* =================================================== *)
(* Per scan, add all new pulses since last accumulation *)
(* This assumes the raw counter is always incrementing *)
Water_Usage_Daily := Water_Usage_Daily + Water_Pulse_Latch_Increments;

(* =================================================== *)
(* RUNG 4: Day Boundary Detection & Rollover *)
(* =================================================== *)
GetDate(Current_Day_Cache, Current_Week_Cache, Current_Month_Cache);

IF Current_Day_Cache <> Last_Day_Snapshot THEN
    (* Day has changed: snapshot today's total as yesterday's *)
    Water_Usage_Daily_Last := Water_Usage_Daily;
    Water_Usage_Daily := 0;  (* Reset daily accumulator *)
    Last_Day_Snapshot := Current_Day_Cache;
    
    (* Add yesterday's usage to weekly total *)
    Water_Usage_Weekly := Water_Usage_Weekly + Water_Usage_Daily_Last;
END_IF;

(* =================================================== *)
(* RUNG 5: Week Boundary Detection & Rollover *)
(* =================================================== *)
IF Current_Week_Cache <> Last_Week_Snapshot THEN
    (* Week has changed: snapshot this week as last *)
    Water_Usage_Weekly_Last := Water_Usage_Weekly;
    Water_Usage_Weekly := 0;  (* Reset weekly accumulator *)
    Last_Week_Snapshot := Current_Week_Cache;
    
    (* Add this week's usage to monthly total *)
    Water_Usage_Monthly := Water_Usage_Monthly + Water_Usage_Weekly_Last;
END_IF;

(* =================================================== *)
(* RUNG 6: Month Boundary Detection & Rollover *)
(* =================================================== *)
IF Current_Month_Cache <> Last_Month_Snapshot THEN
    (* Month has changed: snapshot this month as last *)
    Water_Usage_Monthly_Last := Water_Usage_Monthly;
    Water_Usage_Monthly := 0;  (* Reset monthly accumulator *)
    Last_Month_Snapshot := Current_Month_Cache;
END_IF;

END_ROUTINE

ROUTINE Water_Usage_Conversion
(* Purpose: Convert pulse counts to liters/gallons for display *)
(* Called: Every scan or on-demand *)

CONST
    PULSE_TO_LITER_SCALE : REAL := 1.0;  (* Adjust based on meter calibration *)
    PULSE_TO_GALLON_SCALE : REAL := 0.264172;  (* Liters to Gallons *)
END_CONST

VAR
    Hours_In_Day : INT;
END_VAR

(* =================================================== *)
(* RUNG 1: Convert daily totals *)
(* =================================================== *)
Water_Daily_Liters := INT_TO_REAL(Water_Usage_Daily) * PULSE_TO_LITER_SCALE;
Water_Last_Day_Liters := INT_TO_REAL(Water_Usage_Daily_Last) * PULSE_TO_LITER_SCALE;

(* =================================================== *)
(* RUNG 2: Convert weekly totals *)
(* =================================================== *)
Water_Weekly_Liters := INT_TO_REAL(Water_Usage_Weekly) * PULSE_TO_LITER_SCALE;
Water_Last_Week_Liters := INT_TO_REAL(Water_Usage_Weekly_Last) * PULSE_TO_LITER_SCALE;

(* =================================================== *)
(* RUNG 3: Convert monthly totals *)
(* =================================================== *)
Water_Monthly_Liters := INT_TO_REAL(Water_Usage_Monthly) * PULSE_TO_LITER_SCALE;
Water_Last_Month_Liters := INT_TO_REAL(Water_Usage_Monthly_Last) * PULSE_TO_LITER_SCALE;

(* =================================================== *)
(* RUNG 4: Calculate hourly rate (for trend display) *)
(* =================================================== *)
(* Hours elapsed in current day (assume updated by system clock) *)
IF Elapsed_Hours_Today > 0 THEN
    Water_Daily_Rate_LPH := Water_Daily_Liters / INT_TO_REAL(Elapsed_Hours_Today);
ELSE
    Water_Daily_Rate_LPH := 0.0;
END_IF;

END_ROUTINE

END_PROGRAM
```

---

## HMI/Dashboard Integration

### Proposed Utilities Section Layout

```
╔════════════════════════════════════════════════════════════════╗
║                    UTILITIES — WATER USAGE                    ║
╠════════════════════════════════════════════════════════════════╣
║                                                                ║
║  TODAY                          THIS WEEK                      ║
║  ┌─────────────────────┐        ┌─────────────────────┐       ║
║  │ 1,247 L             │        │ 8,650 L             │       ║
║  │ @3.2 L/hr (avg)     │        │ (7 days tracked)    │       ║
║  │ vs yesterday: +12%  │        │ vs last week: -5%   │       ║
║  └─────────────────────┘        └─────────────────────┘       ║
║                                                                ║
║  THIS MONTH                     BREAKDOWN BY PROCESS          ║
║  ┌─────────────────────┐        ┌─────────────────────┐       ║
║  │ 45,320 L            │        │ Mixer 1: 18,400 L   │       ║
║  │ (20 days elapsed)   │        │ Mixer 2: 16,200 L   │       ║
║  │ vs last month: +8%  │        │ Mixer 3: 15,100 L   │       ║
║  │ Est. month-end:     │        │ Gravy Tank: 12,400 L│       ║
║  │ 67,980 L            │        │ Other:  4,220 L     │       ║
║  └─────────────────────┘        └─────────────────────┘       ║
║                                                                ║
║  [Reset Daily] [Reset Weekly] [Reset Monthly] [Export CSV]   ║
║                                                                ║
╚════════════════════════════════════════════════════════════════╝
```

### Tags Required for HMI Display
- `Water_Daily_Liters` (REAL) — Today's total
- `Water_Weekly_Liters` (REAL) — This week's total
- `Water_Monthly_Liters` (REAL) — This month's total
- `Water_Daily_Rate_LPH` (REAL) — Current consumption rate
- `Water_Last_Day_Liters` (REAL) — Yesterday's total (for comparison)
- `Water_Last_Week_Liters` (REAL) — Last week's total
- `Water_Last_Month_Liters` (REAL) — Last month's total
- `Elapsed_Hours_Today` (INT) — Hours elapsed since midnight

---

## Implementation Checklist

### Phase 1: Data Structure (Week 1)
- [ ] Define tag structure in Controller Tags (all DINT/REAL types)
- [ ] Create `Utilities` program in RSLogix 5000
- [ ] Add two routines: `Water_Usage_Accumulation`, `Water_Usage_Conversion`
- [ ] Test pulse edge detection with manual pump activation

### Phase 2: Integration (Week 2)
- [ ] Wire pulse input to `Main_Line_Water_Pulse` tag
- [ ] Verify daily snapshot logic with day-change simulation
- [ ] Verify weekly/monthly rollover logic
- [ ] Calibrate `PULSE_TO_LITER_SCALE` constant based on meter calibration

### Phase 3: Persistence (Week 3)
- [ ] Add database logging to PostgreSQL for historical data
- [ ] Implement daily archive (store snapshots at 23:59:59 UTC)
- [ ] Create trend reports (daily/weekly/monthly charts)

### Phase 4: HMI Display (Week 4)
- [ ] Design Utilities dashboard section
- [ ] Add comparison widgets (vs. yesterday/last week/last month)
- [ ] Implement rate trending (L/hr over 24h window)
- [ ] Add export-to-CSV for reporting

---

## Calibration & Tuning

### Water Meter Pulse Calibration

To determine `PULSE_TO_LITER_SCALE`:

1. **Collect Reference Data:**
   - Start with known volume in tank (e.g., 100 liters)
   - Run water for fixed duration; count pulses
   - Measure final volume in tank
   - Calculate: `Actual_Liters / Pulse_Count = PULSE_TO_LITER_SCALE`

2. **Record in Program:**
   ```
   CONST PULSE_TO_LITER_SCALE : REAL := 0.5; (* e.g., 1 pulse = 0.5 L *)
   ```

3. **Verify:**
   - Fill a 50L container using Mixer 1 dosing
   - Check `Water_Daily_Liters` tag value
   - Should read ~50 after fill completes

---

## Edge Cases & Considerations

### 1. PLC Reboot Recovery
- **Issue:** Pulse counters reset; running totals lost
- **Solution:** 
  - Snapshot cumulative totals to **non-volatile memory** (tag with `Alias` to persistent storage)
  - Restore on startup from latest snapshot
  - Consider battery-backed SRAM or SD card logging

### 2. Meter Pulse Noise/Jitter
- **Issue:** Electrical noise may cause false pulse counts
- **Solution:**
  - Add input filter (debounce): ignore pulses < 50ms apart
  - Smooth rate calculation with moving average filter

### 3. Daylight Savings Time
- **Issue:** Clock shift breaks day/week/month rollover detection
- **Challenge:** RSLogix time functions may not handle DST automatically
- **Solution:**
  - Use UTC for internal calculations
  - Convert display to local time only for HMI

### 4. Missing/Degraded Data
- **Issue:** If water meter fails mid-period, history is incomplete
- **Solution:**
  - Log meter health status (uptime, last-pulse timestamp)
  - Mark periods with "Data Quality" flag (Complete/Degraded/Partial)
  - Display warning on HMI if data quality < 100%

---

## Testing Procedures

### Unit Tests (Offline)

1. **Pulse Counting:**
   ```
   Simulate 100 pulses → Verify Water_Usage_Daily = 100
   Simulate 50 more → Verify Water_Usage_Daily = 150
   ```

2. **Day Rollover:**
   ```
   Set Last_Day_Snapshot = 19, Current_Day_Cache = 19
   Set Water_Usage_Daily = 250
   Increment Current_Day_Cache to 20
   Verify: Water_Usage_Daily_Last = 250, Water_Usage_Daily = 0
   ```

3. **Conversion:**
   ```
   Set Water_Usage_Daily = 200 (pulses)
   Set PULSE_TO_LITER_SCALE = 0.5
   Verify: Water_Daily_Liters = 100.0
   ```

### Integration Tests (Live System)

1. **End-to-End Daily:**
   - Activate water pump for 10 minutes
   - Verify pulses accumulate in `Water_Usage_Daily`
   - Calculate expected liters based on pump flow rate
   - Compare with tag value (should be within 5%)

2. **Day Boundary:**
   - Run overnight (past midnight)
   - Verify snapshot occurs at 00:00:00
   - Check `Water_Usage_Daily_Last` reflects full previous day

3. **Rate Calculation:**
   - Monitor `Water_Daily_Rate_LPH` during 1-hour test window
   - Run pump at constant known rate
   - Verify displayed rate matches expected flow

---

## References & Related Tags

### From MN02_High_Speed_Tasks.L5X:
- `Mixer1_Water_CNT` — Counter for Mixer 1 water dose
- `Mixer2_Water_CNT` — Counter for Mixer 2 water dose
- `Mixer3_Water_CNT` — Counter for Mixer 3 water dose
- `GravyTnk1_Water_CNT` — Counter for Gravy Tank 1
- `GravyTnk2_Water_CNT` — Counter for Gravy Tank 2
- `Main_Line_Water_Pulse` — Primary water meter pulse input
- `BackUp_Gravy_Pulse` — Backup gravy tank pulse

### Time Function Tags (Controller Built-ins):
- `Get_DateTime()` — Retrieve current date/time
- `GetDate()` — Extract day, week, month components

---

## Next Steps

1. **Review & Approve:** Have process engineer and automation team review architecture
2. **Calibrate Meter:** Measure actual pulse-to-liter ratio for your water meter
3. **Prototype:** Build in test controller, run 1-week trial
4. **Deploy:** Roll into MN02 production ladder logic
5. **Monitor:** Track data quality and accuracy vs. manual metering for 1 month
6. **Extend:** Apply same pattern to other utilities (steam, gas, compressed air)

---

## Appendix A: Summary Table

| Parameter | Type | Range | Purpose |
|-----------|------|-------|---------|
| `Water_Usage_Daily` | DINT | 0–999,999 | Cumulative pulses today |
| `Water_Usage_Weekly` | DINT | 0–9,999,999 | Cumulative pulses this week |
| `Water_Usage_Monthly` | DINT | 0–99,999,999 | Cumulative pulses this month |
| `Water_Daily_Liters` | REAL | 0.0–999,999.0 | Daily usage in liters |
| `Water_Weekly_Liters` | REAL | 0.0–9,999,999.0 | Weekly usage in liters |
| `Water_Monthly_Liters` | REAL | 0.0–99,999,999.0 | Monthly usage in liters |
| `Water_Daily_Rate_LPH` | REAL | 0.0–1000.0 | Current consumption rate (L/hr) |
| `PULSE_TO_LITER_SCALE` | REAL (const) | 0.1–10.0 | Calibration factor |

---

**Document Version:** 1.0  
**Author:** Automation Engineering  
**Reviewed By:** [Pending]  
**Status:** Ready for Implementation
