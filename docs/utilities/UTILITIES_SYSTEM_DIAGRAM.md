# Water Utilities System — Architecture Diagram

**Created:** 2026-10-20 07:53 SAST  
**Last verified:** 2026-10-20 07:53 SAST  

---

## System Data Flow

```
┌─────────────────────────────────────────────────────────────────────────┐
│                     WATER METER & PULSE INPUT                           │
│                                                                         │
│  Physical Water Meter ──→ Pulse Output (0-24VDC) ──→ Digital Input     │
│  (Paddle Wheel)            (Rising Edge Signal)        Module           │
└────────────────────────────────────────────────────────────┬────────────┘
                                                             │
                                                             │ Main_Line_Water_Pulse
                                                             ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                        PULSE DETECTION (STL)                            │
│                   Water_Pulse_Detection Routine                         │
│                                                                         │
│  Input: Main_Line_Water_Pulse [BOOL]                                   │
│    │                                                                    │
│    ├─→ Edge Detect (0→1)                                              │
│    │    └─→ Set: Water_Daily_Increments := 1                          │
│    │                                                                    │
│    └─→ Accumulate:                                                     │
│         Water_Raw_Pulse_Count += 1                                    │
│         Water_Usage_Daily += 1                                        │
│                                                                         │
│  Output: Water_Raw_Pulse_Count [DINT]                                  │
│          Water_Usage_Daily [DINT]                                      │
└────────────────────────────────────────────────────┬──────────────────┘
                                                      │
                ┌─────────────────────────────────────┼──────────────────┐
                │                                      │                  │
                ▼                                      ▼                  ▼
    ┌──────────────────┐              ┌──────────────────┐   ┌──────────────────┐
    │ Daily Bucket     │              │ Weekly Bucket    │   │ Monthly Bucket   │
    │ Water_Usage_     │              │ Water_Usage_     │   │ Water_Usage_     │
    │ Daily            │              │ Weekly           │   │ Monthly          │
    │ (Pulses today)   │              │ (Pulses this wk) │   │ (Pulses this mo) │
    └────────┬─────────┘              └────────┬─────────┘   └────────┬─────────┘
             │                                 │                      │
             └─────────────────────────────────┼──────────────────────┘
                                               │
                                               ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                      BOUNDARY ROLLOVER (STL)                            │
│               Water_Boundary_Rollover Routine                           │
│                                                                         │
│  Monitors System Clock:                                                │
│  • Current_Day_of_Month  → Triggers Day Snapshot                      │
│  • Current_Week_of_Year  → Triggers Week Snapshot                     │
│  • Current_Month         → Triggers Month Snapshot                    │
│                                                                         │
│  On Each Boundary:                                                     │
│  • Move current accumulator → "Last" (snapshot) tag                    │
│  • Add to next-higher bucket                                          │
│  • Reset current bucket to 0                                          │
│                                                                         │
│  Example (Day Change):                                                 │
│    Water_Usage_Daily_Last := Water_Usage_Daily  (250 pulses saved)    │
│    Water_Usage_Weekly += Water_Usage_Daily_Last (add to week)         │
│    Water_Usage_Daily := 0  (reset for new day)                        │
└────────────────────────────────────────────────────┬──────────────────┘
                                                      │
                ┌─────────────────────────────────────┼──────────────────┐
                │                                      │                  │
                ▼                                      ▼                  ▼
    ┌──────────────────┐              ┌──────────────────┐   ┌──────────────────┐
    │ Daily Snapshot   │              │ Weekly Snapshot  │   │ Monthly Snapshot │
    │ Water_Usage_     │              │ Water_Usage_     │   │ Water_Usage_     │
    │ Daily_Last       │              │ Weekly_Last      │   │ Monthly_Last     │
    │ (Yesterday)      │              │ (Last Week)      │   │ (Last Month)     │
    └────────┬─────────┘              └────────┬─────────┘   └────────┬─────────┘
             │                                 │                      │
             └─────────────────────────────────┼──────────────────────┘
                                               │
                                               ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                      UNIT CONVERSION (STL)                              │
│                Water_Unit_Conversion Routine                            │
│                                                                         │
│  All PULSE COUNTS converted to LITERS:                                 │
│                                                                         │
│  Conversion Formula:                                                    │
│    Liters = Pulses × PULSE_TO_LITER_SCALE                             │
│                                                                         │
│  Example: If PULSE_TO_LITER_SCALE = 0.5 L/pulse                       │
│    • 250 pulses → 250 × 0.5 = 125.0 Liters                           │
│    • 1000 pulses → 1000 × 0.5 = 500.0 Liters                         │
│                                                                         │
│  Also Calculates:                                                       │
│    Rate (L/hr) = Daily_Liters ÷ Elapsed_Hours_Today                   │
│                                                                         │
│  Outputs:                                                               │
│    • Water_Daily_Liters [REAL]                                        │
│    • Water_Weekly_Liters [REAL]                                       │
│    • Water_Monthly_Liters [REAL]                                      │
│    • Water_Daily_Rate_LPH [REAL]                                      │
│    • Water_Last_Day_Liters [REAL]                                     │
│    • Water_Last_Week_Liters [REAL]                                    │
│    • Water_Last_Month_Liters [REAL]                                   │
└────────────────────────────────────────────────────┬──────────────────┘
                                                      │
                                                      ▼
┌─────────────────────────────────────────────────────────────────────────┐
│                        HMI DISPLAY / DASHBOARD                          │
│                                                                         │
│        ┌──────────────────────────────────────────────────────┐        │
│        │         UTILITIES — WATER USAGE                     │        │
│        ├──────────────────────────────────────────────────────┤        │
│        │                                                      │        │
│        │ TODAY:  1,247 L @ 3.2 L/hr                          │        │
│        │ WEEK:   8,650 L  (Yesterday: 1,106 L)              │        │
│        │ MONTH:  45,320 L (Last Week: 9,120 L)              │        │
│        │                                                      │        │
│        │ [Manual Reset] [Export CSV] [Trend Chart]           │        │
│        └──────────────────────────────────────────────────────┘        │
│                                                                         │
│  Data Sources:                                                          │
│    • Water_Daily_Liters, Water_Weekly_Liters, Water_Monthly_Liters   │
│    • Water_Daily_Rate_LPH                                             │
│    • Water_Last_Day_Liters, Water_Last_Week_Liters                   │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## Tag Hierarchy & Dependencies

```
Controller Tags (Scope)
│
├─ INPUT TAGS
│  ├─ Main_Line_Water_Pulse [BOOL]  ← Wired to I/O module
│  └─ BackUp_Gravy_Pulse [BOOL]     ← Wired to I/O module
│
├─ ACCUMULATOR TAGS (Updated by program)
│  ├─ Water_Raw_Pulse_Count [DINT]
│  ├─ Water_Daily_Increments [DINT]
│  ├─ Water_Usage_Daily [DINT]
│  ├─ Water_Usage_Weekly [DINT]
│  └─ Water_Usage_Monthly [DINT]
│
├─ SNAPSHOT TAGS (Auto-updated at boundaries)
│  ├─ Water_Usage_Daily_Last [DINT]
│  ├─ Water_Usage_Weekly_Last [DINT]
│  └─ Water_Usage_Monthly_Last [DINT]
│
├─ DISPLAY TAGS (Converted from pulse counts)
│  ├─ Water_Daily_Liters [REAL]
│  ├─ Water_Weekly_Liters [REAL]
│  ├─ Water_Monthly_Liters [REAL]
│  ├─ Water_Daily_Rate_LPH [REAL]
│  ├─ Water_Last_Day_Liters [REAL]
│  ├─ Water_Last_Week_Liters [REAL]
│  └─ Water_Last_Month_Liters [REAL]
│
├─ TIME TRACKING TAGS (From system clock)
│  ├─ Current_Day_of_Month [INT]
│  ├─ Current_Week_of_Year [INT]
│  ├─ Current_Month [INT]
│  ├─ Last_Day_Snapshot [INT]
│  ├─ Last_Week_Snapshot [INT]
│  ├─ Last_Month_Snapshot [INT]
│  └─ Elapsed_Hours_Today [INT]
│
└─ CONFIG TAGS (User-settable)
   ├─ PULSE_TO_LITER_SCALE [REAL] ← **MUST CALIBRATE**
   ├─ Water_Meter_Enabled [BOOL]
   ├─ Manual_Daily_Reset [BOOL]
   ├─ Manual_Weekly_Reset [BOOL]
   └─ Manual_Monthly_Reset [BOOL]
```

---

## Routine Execution Order

```
Main Task (Every Scan ~20ms)
│
├─ JSR(Main Program: Utilities)
│  │
│  ├─ Rung 1: XIC(Water_Meter_Enabled) JSR(Water_Pulse_Detection)
│  │           ↓
│  │           [Detects pulse edge]
│  │           [Increments Water_Raw_Pulse_Count]
│  │           [Increments Water_Usage_Daily]
│  │
│  ├─ Rung 2: XIC(Water_Meter_Enabled) JSR(Water_Boundary_Rollover)
│  │           ↓
│  │           [Checks if day/week/month changed]
│  │           [Creates snapshots]
│  │           [Resets accumulators if boundary crossed]
│  │
│  └─ Rung 3: XIC(Water_Meter_Enabled) JSR(Water_Unit_Conversion)
│             ↓
│             [Converts pulse counts to liters]
│             [Calculates consumption rate L/hr]
│             [Updates display tags]
│
└─ (Continue to next scan)
```

---

## Time-Based State Machine

```
Day Boundary Example:

  Sep 19, 23:59:50
  └─ Water_Usage_Daily = 250 (pulses accumulated all day)
     Last_Day_Snapshot = 19

  Sep 20, 00:00:01  ← Clock changes to new day
  └─ Water_Boundary_Rollover detects: Current_Day_of_Month (20) ≠ Last_Day_Snapshot (19)
     │
     ├─ Snapshot: Water_Usage_Daily_Last := 250
     ├─ Accumulate: Water_Usage_Weekly += 250
     ├─ Reset: Water_Usage_Daily := 0
     └─ Track: Last_Day_Snapshot := 20

  Sep 20, 00:00:02
  └─ Water_Usage_Daily = 0 (new day, fresh counter)
     Water_Usage_Daily_Last = 250 (yesterday's snapshot)
     Water_Usage_Weekly = 1250 (accumulated from week)
     
     Display will show:
       Today: 0 L (empty, just started)
       Yesterday: 125 L (250 pulses × 0.5 scale)
       This Week: 625 L (1250 pulses × 0.5 scale)
```

---

## Calibration Process

```
PROCEDURE: Meter Calibration

Step 1: Prepare Test Volume
├─ Get container of known size (50L minimum)
└─ Connect to water fill line

Step 2: Reset & Run Test
├─ Set Water_Raw_Pulse_Count := 0
├─ Turn on pump
├─ Fill container completely
└─ Record volume and pulse count

Step 3: Calculate Scale
├─ PULSE_TO_LITER_SCALE = Volume / Pulse_Count
├─ Example: 50 L ÷ 100 pulses = 0.5 L/pulse
└─ Document: Date, Volume, Pulses, Calculated Scale

Step 4: Verify
├─ Update program: PULSE_TO_LITER_SCALE := 0.5
├─ Repeat test 2 more times
├─ Average results: (0.50 + 0.48 + 0.52) ÷ 3 = 0.50
└─ Confirm display: 50 L → Shows 25.0 L (looks wrong!)

Step 5: Re-Test & Confirm
└─ Actually should show 50 L, so SCALE must be 1.0, not 0.5
   ├─ Likely scenario: 50 L ÷ 50 pulses = 1.0 L/pulse
   └─ Update: PULSE_TO_LITER_SCALE := 1.0
```

---

## Error Scenarios & Recovery

```
SCENARIO 1: Water Meter Fails Mid-Day
├─ Symptom: No new pulses, Water_Raw_Pulse_Count stops incrementing
├─ Detection: Add monitoring for "last pulse" timestamp
├─ Display: Show "⚠ Meter Error" flag on HMI
└─ Recovery: Manual entry or partial-day adjustment

SCENARIO 2: PLC Reboots (Loss of Counters)
├─ Impact: Current accumulators reset to 0
├─ Symptom: Daily/Weekly/Monthly jump back to zero
├─ Solution 1: Add battery-backed SRAM for tag storage
├─ Solution 2: Log snapshots to database on each boundary
└─ Recovery: Restore from latest snapshot, note data gap

SCENARIO 3: Clock Goes Backwards (DST)
├─ Symptom: Boundary detection misses; timestamps confuse
├─ Detection: Last_Day_Snapshot > Current_Day_of_Month
├─ Recovery: Manual reset or skip that rollover
└─ Prevention: Use UTC internally, convert to local for display

SCENARIO 4: Erratic Pulses (Meter Noise)
├─ Symptom: Rapid false pulses; count jumps unexpectedly
├─ Solution 1: Add input debounce (ignore pulses < 50ms apart)
├─ Solution 2: Filter in STL (validate pulse width)
└─ Result: Smooth, accurate counting
```

---

**Architecture Version:** 1.0  
**Status:** Reference Document
