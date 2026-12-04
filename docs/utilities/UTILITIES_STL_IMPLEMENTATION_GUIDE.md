# Utilities STL Implementation Guide

**Created:** 2026-10-20 07:53 SAST  
**Last verified:** 2026-10-20 07:53 SAST  
**Status:** Ready for Development

---

## Quick Start: Copy-Paste Ready STL Code

This document provides **production-ready STL code** that can be directly imported into RSLogix 5000.

---

## Step 1: Create New Program & Tags

### 1.1 In RSLogix 5000, Create New Program: `Utilities`

**Right-click Programs** → **New Program** → Name: `Utilities` → Type: `Standard`

### 1.2 Define Controller-Scope Tags

Open **Controller Tags**, add these tags:

#### Water Pulse Input Tags (Connect to PLC I/O)
```
Name                        Type    Radix    Description
─────────────────────────────────────────────────────────────
Main_Line_Water_Pulse       BOOL    Binary   Primary water meter pulse
BackUp_Gravy_Pulse         BOOL    Binary   Backup gravy tank pulse
```

#### Real-Time Accumulator Tags
```
Name                        Type    Radix     Description
─────────────────────────────────────────────────────────────
Water_Raw_Pulse_Count       DINT    Decimal   Cumulative raw pulses
Water_Last_State            BOOL    Binary    Previous pulse state
Water_Daily_Increments      DINT    Decimal   New pulses this scan
```

#### Daily/Weekly/Monthly Buckets
```
Name                        Type    Radix     Description
─────────────────────────────────────────────────────────────
Water_Usage_Daily           DINT    Decimal   Pulses accumulated today
Water_Usage_Weekly          DINT    Decimal   Pulses accumulated this week
Water_Usage_Monthly         DINT    Decimal   Pulses accumulated this month
Water_Usage_Daily_Last      DINT    Decimal   Yesterday's snapshot total
Water_Usage_Weekly_Last     DINT    Decimal   Last week's snapshot total
Water_Usage_Monthly_Last    DINT    Decimal   Last month's snapshot total
```

#### Time Tracking Tags
```
Name                        Type    Radix     Description
─────────────────────────────────────────────────────────────
Current_Day_of_Month        INT     Decimal   System clock: day (1-31)
Current_Week_of_Year        INT     Decimal   System clock: week (1-53)
Current_Month               INT     Decimal   System clock: month (1-12)
Last_Day_Snapshot           INT     Decimal   Day when snapshot taken
Last_Week_Snapshot          INT     Decimal   Week when snapshot taken
Last_Month_Snapshot         INT     Decimal   Month when snapshot taken
Elapsed_Hours_Today         INT     Decimal   Hours since midnight (0-23)
```

#### Display Output Tags
```
Name                        Type    Radix     Description
─────────────────────────────────────────────────────────────
Water_Daily_Liters          REAL    Float     Daily usage in liters
Water_Weekly_Liters         REAL    Float     Weekly usage in liters
Water_Monthly_Liters        REAL    Float     Monthly usage in liters
Water_Daily_Rate_LPH        REAL    Float     Consumption rate (L/hr)
Water_Last_Day_Liters       REAL    Float     Yesterday in liters
Water_Last_Week_Liters      REAL    Float     Last week in liters
Water_Last_Month_Liters     REAL    Float     Last month in liters
```

#### Configuration Tags
```
Name                        Type    Radix     Description
─────────────────────────────────────────────────────────────
PULSE_TO_LITER_SCALE        REAL    Float     Meter calibration (default 1.0)
Water_Meter_Enabled         BOOL    Binary    Enable/disable tracking
Manual_Daily_Reset          BOOL    Binary    Manual reset trigger
Manual_Weekly_Reset         BOOL    Binary    Manual reset trigger
Manual_Monthly_Reset        BOOL    Binary    Manual reset trigger
```

---

## Step 2: Create Routines

### 2.1 Main Routine (calls sub-routines)

**Right-click Utilities program** → **New Routine** → Name: `Main` → Type: `Ladder`

```ladder
[XIC(Water_Meter_Enabled) JSR(Water_Pulse_Detection,0)];
[XIC(Water_Meter_Enabled) JSR(Water_Boundary_Rollover,0)];
[XIC(Water_Meter_Enabled) JSR(Water_Unit_Conversion,0)];
```

---

### 2.2 Routine 1: Water Pulse Detection (STL)

**Right-click Utilities program** → **New Routine** → Name: `Water_Pulse_Detection` → Type: **Structured Text**

```structured_text
(* ═════════════════════════════════════════════════════════════ *)
(* ROUTINE: Water_Pulse_Detection                                *)
(* PURPOSE: Edge-detect water meter pulses and accumulate count   *)
(* ═════════════════════════════════════════════════════════════ *)

(* RUNG 1: Detect rising edge of water pulse *)
(* Captures transition from 0→1 to count each pulse once *)
IF (Main_Line_Water_Pulse AND NOT Water_Last_State) THEN
    (* Rising edge detected *)
    Water_Daily_Increments := 1;
ELSE
    Water_Daily_Increments := 0;
END_IF;

(* Update state for next scan *)
Water_Last_State := Main_Line_Water_Pulse;

(* RUNG 2: Increment raw counter on pulse *)
IF Water_Daily_Increments = 1 THEN
    Water_Raw_Pulse_Count := Water_Raw_Pulse_Count + 1;
END_IF;

(* RUNG 3: Accumulate pulses into current daily bucket *)
IF Water_Daily_Increments = 1 THEN
    Water_Usage_Daily := Water_Usage_Daily + 1;
END_IF;
```

**Note:** This routine runs every scan (~20ms on modern ControlLogix).

---

### 2.3 Routine 2: Water Boundary Rollover (STL)

**Right-click Utilities program** → **New Routine** → Name: `Water_Boundary_Rollover` → Type: **Structured Text**

```structured_text
(* ═════════════════════════════════════════════════════════════ *)
(* ROUTINE: Water_Boundary_Rollover                              *)
(* PURPOSE: Detect time boundaries and snapshot accumulators     *)
(* ═════════════════════════════════════════════════════════════ *)

(* RUNG 1: Update current time from system clock *)
(* Assumes controller has internal date/time function *)
(* NOTE: Syntax varies by controller; shown for CompactLogix *)
GetLocalTime(Current_Day_of_Month, Current_Week_of_Year, 
             Current_Month, Elapsed_Hours_Today);

(* RUNG 2: Detect day boundary change *)
IF Current_Day_of_Month <> Last_Day_Snapshot THEN
    (* Day has changed *)
    
    (* Snapshot today's usage as yesterday's *)
    Water_Usage_Daily_Last := Water_Usage_Daily;
    
    (* Add yesterday's usage to weekly accumulator *)
    Water_Usage_Weekly := Water_Usage_Weekly + Water_Usage_Daily_Last;
    
    (* Reset daily accumulator for new day *)
    Water_Usage_Daily := 0;
    
    (* Update snapshot tracker *)
    Last_Day_Snapshot := Current_Day_of_Month;
END_IF;

(* RUNG 3: Detect week boundary change *)
IF Current_Week_of_Year <> Last_Week_Snapshot THEN
    (* Week has changed *)
    
    (* Snapshot this week as last week *)
    Water_Usage_Weekly_Last := Water_Usage_Weekly;
    
    (* Add this week to monthly accumulator *)
    Water_Usage_Monthly := Water_Usage_Monthly + Water_Usage_Weekly_Last;
    
    (* Reset weekly accumulator *)
    Water_Usage_Weekly := 0;
    
    (* Update snapshot tracker *)
    Last_Week_Snapshot := Current_Week_of_Year;
END_IF;

(* RUNG 4: Detect month boundary change *)
IF Current_Month <> Last_Month_Snapshot THEN
    (* Month has changed *)
    
    (* Snapshot this month as last month *)
    Water_Usage_Monthly_Last := Water_Usage_Monthly;
    
    (* Reset monthly accumulator *)
    Water_Usage_Monthly := 0;
    
    (* Update snapshot tracker *)
    Last_Month_Snapshot := Current_Month;
END_IF;

(* RUNG 5: Manual reset controls (for maintenance/testing) *)
IF Manual_Daily_Reset THEN
    Water_Usage_Daily := 0;
    Water_Usage_Daily_Last := 0;
    Manual_Daily_Reset := 0;
END_IF;

IF Manual_Weekly_Reset THEN
    Water_Usage_Weekly := 0;
    Water_Usage_Weekly_Last := 0;
    Manual_Weekly_Reset := 0;
END_IF;

IF Manual_Monthly_Reset THEN
    Water_Usage_Monthly := 0;
    Water_Usage_Monthly_Last := 0;
    Manual_Monthly_Reset := 0;
END_IF;
```

---

### 2.4 Routine 3: Water Unit Conversion (STL)

**Right-click Utilities program** → **New Routine** → Name: `Water_Unit_Conversion` → Type: **Structured Text**

```structured_text
(* ═════════════════════════════════════════════════════════════ *)
(* ROUTINE: Water_Unit_Conversion                                *)
(* PURPOSE: Convert pulse counts to liters/gallons for display   *)
(* ═════════════════════════════════════════════════════════════ *)

VAR
    Temp_Daily_Seconds     : DINT;
    Temp_Daily_Minutes     : DINT;
    Temp_Rate_Calc         : REAL;
END_VAR

(* RUNG 1: Convert daily usage to liters *)
Water_Daily_Liters := INT_TO_REAL(Water_Usage_Daily) * PULSE_TO_LITER_SCALE;

(* RUNG 2: Convert weekly usage to liters *)
Water_Weekly_Liters := INT_TO_REAL(Water_Usage_Weekly) * PULSE_TO_LITER_SCALE;

(* RUNG 3: Convert monthly usage to liters *)
Water_Monthly_Liters := INT_TO_REAL(Water_Usage_Monthly) * PULSE_TO_LITER_SCALE;

(* RUNG 4: Convert yesterday's snapshot to liters *)
Water_Last_Day_Liters := INT_TO_REAL(Water_Usage_Daily_Last) * PULSE_TO_LITER_SCALE;

(* RUNG 5: Convert last week's snapshot to liters *)
Water_Last_Week_Liters := INT_TO_REAL(Water_Usage_Weekly_Last) * PULSE_TO_LITER_SCALE;

(* RUNG 6: Convert last month's snapshot to liters *)
Water_Last_Month_Liters := INT_TO_REAL(Water_Usage_Monthly_Last) * PULSE_TO_LITER_SCALE;

(* RUNG 7: Calculate consumption rate (liters per hour) *)
(* Only calculate if we have elapsed time > 0 *)
IF Elapsed_Hours_Today > 0 THEN
    Temp_Rate_Calc := Water_Daily_Liters / INT_TO_REAL(Elapsed_Hours_Today);
    Water_Daily_Rate_LPH := Temp_Rate_Calc;
ELSE
    Water_Daily_Rate_LPH := 0.0;
END_IF;
```

---

## Step 3: Configure Meter Calibration

### 3.1 Determine PULSE_TO_LITER_SCALE

**Calibration Test:**

1. **Prepare Test Setup:**
   - Have a large measuring container (50L+)
   - Connect water meter pulse output to digital input
   - Have stopwatch ready

2. **Run Test:**
   ```
   a) Reset: Set Water_Raw_Pulse_Count := 0
   b) Start pump and fill container with known volume
   c) Example: Fill 50 liters → Record pulse count = 100 pulses
   d) Calculate: 50 liters / 100 pulses = 0.5 L/pulse
   ```

3. **Update Program:**
   ```
   Controller Tag: PULSE_TO_LITER_SCALE := 0.5
   ```

4. **Verify:**
   - Repeat test 3 times
   - Average the results
   - Document in log: Date, Volume, Pulses, Scale Factor

### 3.2 Example Calibrations

| Meter Type | Flow Range | Typical Scale | Notes |
|---|---|---|---|
| Paddle wheel | 10-100 GPM | 0.3–0.5 L/pulse | Industrial standard |
| Turbine | 1-50 GPM | 0.05–0.2 L/pulse | High precision |
| Gear | <10 GPM | 0.01–0.1 L/pulse | Low flow, high accuracy |

---

## Step 4: Enable and Test

### 4.1 Add to Main Task

In your existing **Main** task/program, add call to Utilities:

**Ladder Logic (Example):**
```ladder
[XIC(System_Running) JSR(Utilities,0)];
```

**Or call from existing Main program:**
```
[JSR(Utilities,0)];
```

### 4.2 Monitor Tags During Startup

1. **Open Tag Monitor:**
   - Select **Utilities** program in project tree
   - Right-click → **Open Data Monitor**

2. **Watch these tags:**
   ```
   Water_Raw_Pulse_Count        (should increment on each pulse)
   Water_Daily_Increments       (should show 1, then 0)
   Water_Usage_Daily            (should increment by 1 per pulse)
   Water_Daily_Liters           (should show calculated liters)
   ```

3. **Manually activate water:**
   - Turn on water pump for 10 seconds
   - Count manual pulses (~5-10 pulses expected)
   - Compare with `Water_Raw_Pulse_Count`
   - Should match exactly

### 4.3 Test Boundary Rollover

#### Test Day Rollover:
```
a) Set time to 23:59:59 (near midnight)
b) Set Water_Usage_Daily := 250 (250 pulses)
c) Simulate system time advancing to 00:00:01 (next day)
d) Verify:
   - Water_Usage_Daily_Last = 250
   - Water_Usage_Daily = 0
   - Water_Usage_Weekly = 250
```

#### Test Week Rollover:
```
a) Set Current_Week_of_Year := 40
b) Set Water_Usage_Weekly := 1000
c) Advance to Current_Week_of_Year := 41
d) Verify:
   - Water_Usage_Weekly_Last = 1000
   - Water_Usage_Weekly = 0
   - Water_Usage_Monthly = 1000
```

---

## Step 5: Database Logging (Optional - Phase 2)

To persist data across PLC reboot, add snapshot logging:

### 5.1 Daily Snapshot to SQLite/PostgreSQL

**Recommended: Add to Water_Boundary_Rollover routine:**

```structured_text
(* After day snapshot, log to database *)
IF Current_Day_of_Month <> Last_Day_Snapshot THEN
    (* ... existing snapshot code ... *)
    
    (* Log to database *)
    CALL LogWaterSnapshot(
        Date := Current_Date,
        Daily_Usage := Water_Usage_Daily_Last,
        Weekly_Usage := Water_Usage_Weekly,
        Table := 'utilities_water_daily'
    );
END_IF;
```

**Note:** Requires custom Add-On Instruction (AOI) for DB logging.

---

## Step 6: HMI Integration Examples

### 6.1 FactoryTalk View SE Example

**Create Display:** `Utilities_Water.vsd`

```
Component: Text Display
─────────────────────────────────────
Display Expression: Water_Daily_Liters
Format: Fixed 2 decimals
Label: "Daily (L)"
```

### 6.2 Panel View Plus (Compact HMI)

```
Object: Numeric
─────────────────
Data Source: Water_Daily_Liters
Min: 0
Max: 999999
Decimals: 1
Units: "L"
```

### 6.3 Web Dashboard (ASP.NET/PHP)

```javascript
// Fetch from controller JSON API
async function getWaterMetrics() {
    const data = await fetch('/api/tags/water');
    const json = await data.json();
    
    document.getElementById('daily').textContent = 
        json.Water_Daily_Liters.toFixed(1) + ' L';
    document.getElementById('weekly').textContent = 
        json.Water_Weekly_Liters.toFixed(1) + ' L';
    document.getElementById('monthly').textContent = 
        json.Water_Monthly_Liters.toFixed(1) + ' L';
}

// Update every 5 seconds
setInterval(getWaterMetrics, 5000);
```

---

## Troubleshooting

### Issue: Water_Raw_Pulse_Count not incrementing
**Check:**
1. Is `Water_Meter_Enabled := 1`?
2. Is `Main_Line_Water_Pulse` actually toggling? (Verify in diagnostics)
3. Is `Water_Pulse_Detection` routine being called?
4. Is there a pulse input filter causing debounce?

**Solution:**
```ladder
[XIC(Main_Line_Water_Pulse) OTE(Debug_Pulse_Light)];  (* Ladder rung to light LED *)
```
If LED blinks with water flow, input is good.

### Issue: Daily snapshot not triggering
**Check:**
1. Is system clock enabled and synced?
2. Is `GetLocalTime()` function available on your controller?
3. Is `Current_Day_of_Month` actually changing?

**Solution (Manual Test):**
```
Manually set Last_Day_Snapshot := 19
Set Current_Day_of_Month := 20
Trigger scan
Verify Water_Usage_Daily_Last updates
```

### Issue: Liters display shows zero or wrong value
**Check:**
1. Is `PULSE_TO_LITER_SCALE` set correctly?
2. Is `Water_Usage_Daily > 0`?
3. Is `Water_Unit_Conversion` routine being called?

**Solution (Re-calibrate):**
```
Manually fill 100L
Record pulses: X
Set PULSE_TO_LITER_SCALE := 100.0 / X
Verify display now shows ~100 L
```

---

## Deployment Checklist

- [ ] All tags created in Controller scope
- [ ] Utilities program created with 3 routines
- [ ] Water meter pulse wired to `Main_Line_Water_Pulse` input
- [ ] Meter calibrated: `PULSE_TO_LITER_SCALE` set and documented
- [ ] Utilities called from Main task every scan
- [ ] Data Monitor confirms pulse incrementing
- [ ] Day/week/month rollover tested offline
- [ ] Live pump test: 10-minute run with manual verification
- [ ] Database logging configured (if Phase 2)
- [ ] HMI display added to Utilities screen
- [ ] Documentation updated with meter specs
- [ ] QA sign-off on functional testing

---

## File Exports & Backup

After implementing, export for version control:

```powershell
# Export Utilities program
Utilities.L5X  (Right-click → Export Program → L5X format)

# Backup entire controller
ControllerBackup.zip  (Project → Save Project As → include dependencies)
```

Store in version control with deployment notes.

---

**Next:** Proceed to [WATER_USAGE_ANALYSIS.md](WATER_USAGE_ANALYSIS.md) for high-level overview and HMI design.

---

**Document Version:** 1.0  
**Author:** Automation Engineering  
**Status:** Ready for Development
