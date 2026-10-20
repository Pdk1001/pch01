# Water Utilities - STL Program Tag Reference Card

**Print this for your desk!** All tags needed for Utilities program implementation.

---

## Quick Tag Creation Checklist

Copy these tags into **Controller Tags** in RSLogix 5000:

### 🔴 INPUT TAGS (Connect to I/O)

```
□ Main_Line_Water_Pulse         [BOOL]   Binary   ← Physical water meter pulse
□ BackUp_Gravy_Pulse            [BOOL]   Binary   ← Backup gravy tank pulse (optional)
```

### 🟠 STATE/ACCUMULATOR TAGS

```
□ Water_Raw_Pulse_Count         [DINT]   Decimal  Default: 0 ← Never resets
□ Water_Last_State              [BOOL]   Binary   Default: 0 ← For edge detection
□ Water_Daily_Increments        [DINT]   Decimal  Default: 0 ← Pulses this scan
```

### 🟡 CURRENT PERIOD BUCKETS (Reset at boundaries)

```
□ Water_Usage_Daily             [DINT]   Decimal  Default: 0 ← Resets at midnight
□ Water_Usage_Weekly            [DINT]   Decimal  Default: 0 ← Resets Sunday
□ Water_Usage_Monthly           [DINT]   Decimal  Default: 0 ← Resets 1st of month
```

### 🟢 SNAPSHOT TAGS (Yesterday/Last Week/Last Month)

```
□ Water_Usage_Daily_Last        [DINT]   Decimal  Default: 0 ← Yesterday's total
□ Water_Usage_Weekly_Last       [DINT]   Decimal  Default: 0 ← Last week's total
□ Water_Usage_Monthly_Last      [DINT]   Decimal  Default: 0 ← Last month's total
```

### 🔵 TIME TAGS (From system clock or HMI)

```
□ Current_Day_of_Month          [INT]    Decimal  ← 1-31
□ Current_Week_of_Year          [INT]    Decimal  ← 1-53
□ Current_Month                 [INT]    Decimal  ← 1-12
□ Last_Day_Snapshot             [INT]    Decimal  Default: 0 ← Day of last snapshot
□ Last_Week_Snapshot            [INT]    Decimal  Default: 0 ← Week of last snapshot
□ Last_Month_Snapshot           [INT]    Decimal  Default: 0 ← Month of last snapshot
□ Elapsed_Hours_Today           [INT]    Decimal  ← 0-23 hours since midnight
```

### 🟣 DISPLAY OUTPUT TAGS (For HMI/Dashboard)

```
□ Water_Daily_Liters            [REAL]   Float    ← Today's usage in liters
□ Water_Weekly_Liters           [REAL]   Float    ← This week's usage in liters
□ Water_Monthly_Liters          [REAL]   Float    ← This month's usage in liters
□ Water_Daily_Rate_LPH          [REAL]   Float    ← Consumption rate (L/hr)
□ Water_Last_Day_Liters         [REAL]   Float    ← Yesterday's total liters
□ Water_Last_Week_Liters        [REAL]   Float    ← Last week's total liters
□ Water_Last_Month_Liters       [REAL]   Float    ← Last month's total liters
```

### ⚫ CONFIGURATION TAGS

```
□ PULSE_TO_LITER_SCALE          [REAL]   Float    Default: 1.0 ← Meter calibration
□ Water_Meter_Enabled           [BOOL]   Binary   Default: 1   ← Enable/disable
□ Manual_Daily_Reset            [BOOL]   Binary   Default: 0   ← Manual reset trigger
□ Manual_Weekly_Reset           [BOOL]   Binary   Default: 0   ← Manual reset trigger
□ Manual_Monthly_Reset          [BOOL]   Binary   Default: 0   ← Manual reset trigger
```

---

## Routine Creation Checklist

### Create These 4 Routines in "Utilities" Program:

#### 1. Main (Ladder Routine)
```
Rung 0: [XIC(Water_Meter_Enabled) JSR(Water_Pulse_Detection, 0)];
Rung 1: [XIC(Water_Meter_Enabled) JSR(Water_Boundary_Rollover, 0)];
Rung 2: [XIC(Water_Meter_Enabled) JSR(Water_Unit_Conversion, 0)];
```

#### 2. Water_Pulse_Detection (Structured Text)
- Detects rising edges on Main_Line_Water_Pulse
- Increments Water_Usage_Daily on each pulse
- Updates Water_Last_State for edge detection
- See: utilities_stl_program.st SECTION 2

#### 3. Water_Boundary_Rollover (Structured Text)
- Monitors day/week/month boundaries
- Takes snapshots: Today→Yesterday, Week→LastWeek, etc.
- Resets current buckets at boundaries
- See: utilities_stl_program.st SECTION 3

#### 4. Water_Unit_Conversion (Structured Text)
- Converts pulses to liters: Liters = Pulses × PULSE_TO_LITER_SCALE
- Calculates consumption rate: L/hr = Daily_Liters / Hours
- Updates display tags
- See: utilities_stl_program.st SECTION 4

---

## PULSE_TO_LITER_SCALE Quick Reference

### How to Calculate:

**If meter spec says "X pulses per liter":**
```
PULSE_TO_LITER_SCALE = 1.0 / X

Examples:
  • 1 pulse/liter    → Scale = 1.0 / 1   = 1.0
  • 2 pulses/liter   → Scale = 1.0 / 2   = 0.5
  • 5 pulses/liter   → Scale = 1.0 / 5   = 0.2
  • 0.5 pulse/liter  → Scale = 1.0 / 0.5 = 2.0
  • 10 pulses/liter  → Scale = 1.0 / 10  = 0.1
```

### Field Calibration (No Spec Available):

```
1. Fill known volume (e.g., 100 liters) through meter
2. Record starting pulse count: P1
3. Record ending pulse count: P2
4. Calculate: Pulses_Used = P2 - P1
5. Calculate: Pulses_Per_Liter = Pulses_Used / Volume
6. Calculate: PULSE_TO_LITER_SCALE = 1.0 / Pulses_Per_Liter

Example:
  Volume = 100 liters
  P1 = 5000, P2 = 5200
  Pulses_Used = 200
  Pulses_Per_Liter = 200 / 100 = 2.0
  PULSE_TO_LITER_SCALE = 1.0 / 2.0 = 0.5
```

---

## Tag Data Flow Diagram

```
PHYSICAL INPUT
│
└─→ Main_Line_Water_Pulse [BOOL]
    │
    └─→ Water_Pulse_Detection routine
        │
        ├─→ Water_Last_State (edge detection)
        ├─→ Water_Daily_Increments (pulse flag)
        ├─→ Water_Raw_Pulse_Count (absolute counter)
        │
        └─→ Water_Usage_Daily
            │
            ├─→ Water_Boundary_Rollover routine
            │   ├─→ Water_Usage_Daily_Last (daily snapshot)
            │   ├─→ Water_Usage_Weekly (add to weekly)
            │   └─→ Water_Usage_Daily := 0 (reset)
            │
            └─→ Water_Unit_Conversion routine
                │
                ├─→ Water_Daily_Liters = Daily × Scale
                ├─→ Water_Daily_Rate_LPH = Liters / Hours
                │
                └─→ HMI/DASHBOARD DISPLAY
                    ├─→ "Today: 1234.5 L"
                    ├─→ "Rate: 45.3 L/hr"
                    └─→ "Yesterday: 892.1 L"
```

---

## Time Boundary Reference

### Day Boundary (Midnight)
```
When: Current_Day_of_Month ≠ Last_Day_Snapshot

Action:
  Water_Usage_Daily_Last ← Water_Usage_Daily
  Water_Usage_Weekly += Water_Usage_Daily_Last
  Water_Usage_Daily := 0
  Last_Day_Snapshot := Current_Day_of_Month
```

### Week Boundary (Sunday)
```
When: Current_Week_of_Year ≠ Last_Week_Snapshot

Action:
  Water_Usage_Weekly_Last ← Water_Usage_Weekly
  Water_Usage_Monthly += Water_Usage_Weekly_Last
  Water_Usage_Weekly := 0
  Last_Week_Snapshot := Current_Week_of_Year
```

### Month Boundary (1st of month)
```
When: Current_Month ≠ Last_Month_Snapshot

Action:
  Water_Usage_Monthly_Last ← Water_Usage_Monthly
  Water_Usage_Monthly := 0
  Last_Month_Snapshot := Current_Month
```

---

## HMI Display Recommendations

### Minimum Dashboard (3 values)
```
┌─────────────────────────────────────┐
│  WATER USAGE TODAY                  │
├─────────────────────────────────────┤
│                                     │
│  Today:        1,234.5 liters       │
│  Rate:           45.3 L/hr          │
│  Yesterday:      892.1 liters       │
│                                     │
└─────────────────────────────────────┘
```

### Standard Dashboard (6 values)
```
┌─────────────────────────────────────┐
│  WATER USAGE TRACKING               │
├─────────────────────────────────────┤
│                                     │
│  Daily:    1,234.5 L  (Rate: 45 L/h)│
│  Weekly:   8,750.3 L  (Avg: 1,250 L)│
│  Monthly: 38,456.8 L  (Avg: 1,275 L)│
│                                     │
│  Yesterday: 892.1 L                 │
│  Last Week: 7,890.2 L               │
│  Last Month: 36,567.0 L             │
│                                     │
└─────────────────────────────────────┘
```

### Operator Controls (Reset Buttons)
```
[RESET DAILY]   [RESET WEEKLY]   [RESET MONTHLY]
     ↓                ↓                  ↓
Sets to 1:       Sets to 1:        Sets to 1:
Manual_Daily_    Manual_Weekly_    Manual_Monthly_
Reset            Reset             Reset
     ↓                ↓                  ↓
Program resets and program resets   program resets
Water_Usage_    Water_Usage_       Water_Usage_
Daily := 0      Weekly := 0        Monthly := 0
```

---

## Diagnostic/Debug Tags (Optional)

Add these for troubleshooting:

```
□ Debug_Edge_Detected           [BOOL]   ← TRUE when rising edge found
□ Debug_Daily_Accumulated       [DINT]   ← Copy of Water_Usage_Daily
□ Debug_Day_Changed             [BOOL]   ← TRUE during day boundary
□ Debug_Week_Changed            [BOOL]   ← TRUE during week boundary
□ Debug_Month_Changed           [BOOL]   ← TRUE during month boundary
□ Debug_Hours_Since_Midnight    [INT]    ← Copy of Elapsed_Hours_Today
□ Debug_Last_Pulse_Time         [DINT]   ← Timestamp of last pulse
```

Use these in watch window during testing to verify logic flow.

---

## Installation Summary (TL;DR)

1. **Create Program:** "Utilities" in RSLogix
2. **Create Tags:** 30+ tags from checklists above
3. **Create Routines:** Main (Ladder) + 3 STL routines
4. **Copy Code:** From utilities_stl_program.st SECTIONS 2-4
5. **Connect I/O:** Main_Line_Water_Pulse → Physical input module
6. **Set Scale:** PULSE_TO_LITER_SCALE = meter calibration factor
7. **Add to Scan:** JSR(Utilities.Main, 0) in MainProgram
8. **Download:** To controller and test
9. **Configure HMI:** Display Water_Daily_Liters, Water_Daily_Rate_LPH, etc.
10. **Verify:** 24-hour test run with actual meter

---

## Support Files

- **utilities_stl_program.st** — Complete program code (23 KB)
- **STL_IMPORT_AND_SETUP_GUIDE.md** — Detailed setup instructions (14 KB)
- **UTILITIES_STL_IMPLEMENTATION_GUIDE.md** — Full technical guide
- **UTILITIES_SYSTEM_DIAGRAM.md** — Architecture diagrams
- **UTILITIES_QUICK_REFERENCE.md** — Operator quick guide

---

**Version:** 1.0  
**Created:** 2026-10-20  
**Status:** Production Ready - Ready to Import!
