# STL Program Import & Setup Guide

**Created:** 2026-10-20  
**Status:** Ready for Implementation  
**Target:** RSLogix 5000 (ControlLogix/CompactLogix)

---

## Quick Start: 5-Minute Setup

### Step 1: Create Program
```
In RSLogix 5000 Project Tree:
  Right-click [Programs]
  → New Program
  → Name: Utilities
  → Type: Standard
  → Click Create
```

### Step 2: Create Tags
Copy these tags into **Controller Tags**:

**BOOL Tags (Binary):**
- Main_Line_Water_Pulse
- Water_Last_State
- Water_Meter_Enabled
- Water_Daily_Increments
- Manual_Daily_Reset
- Manual_Weekly_Reset
- Manual_Monthly_Reset

**DINT Tags (Integers):**
- Water_Raw_Pulse_Count (default: 0)
- Water_Usage_Daily (default: 0)
- Water_Usage_Weekly (default: 0)
- Water_Usage_Monthly (default: 0)
- Water_Usage_Daily_Last (default: 0)
- Water_Usage_Weekly_Last (default: 0)
- Water_Usage_Monthly_Last (default: 0)
- Current_Day_of_Month
- Current_Week_of_Year
- Current_Month
- Elapsed_Hours_Today
- Last_Day_Snapshot
- Last_Week_Snapshot
- Last_Month_Snapshot

**REAL Tags (Floating Point):**
- PULSE_TO_LITER_SCALE (default: 1.0)
- Water_Daily_Liters
- Water_Weekly_Liters
- Water_Monthly_Liters
- Water_Daily_Rate_LPH
- Water_Last_Day_Liters
- Water_Last_Week_Liters
- Water_Last_Month_Liters

### Step 3: Create Four Routines

In **Utilities program**, create these routines:

| Routine Name | Type | Purpose |
|---|---|---|
| Main | Ladder | Orchestrator - calls sub-routines |
| Water_Pulse_Detection | Structured Text | Edge detection & pulse counting |
| Water_Boundary_Rollover | Structured Text | Time boundary detection & snapshots |
| Water_Unit_Conversion | Structured Text | Pulse → Liters conversion |

### Step 4: Copy Code

#### **Main** (Ladder Routine)
```ladder
Rung 0: [XIC(Water_Meter_Enabled) JSR(Water_Pulse_Detection, 0)];
Rung 1: [XIC(Water_Meter_Enabled) JSR(Water_Boundary_Rollover, 0)];
Rung 2: [XIC(Water_Meter_Enabled) JSR(Water_Unit_Conversion, 0)];
```

#### **Water_Pulse_Detection** (STL)
Copy from **SECTION 2** of `utilities_stl_program.st`

#### **Water_Boundary_Rollover** (STL)
Copy from **SECTION 3** of `utilities_stl_program.st`

#### **Water_Unit_Conversion** (STL)
Copy from **SECTION 4** of `utilities_stl_program.st`

### Step 5: Configure Time Source

Add **System_Time_Reader** routine (Optional but Recommended):
- Create new routine: `System_Time_Reader` (Structured Text)
- Copy from **SECTION 5** of `utilities_stl_program.st`
- Call once per second from main scan (not every scan)

### Step 6: Add to Main Scan

In your **MainProgram** (or main execution routine):
```ladder
Rung: [JSR(Utilities.Main, 0)];
```

### Step 7: Set Calibration

Edit **PULSE_TO_LITER_SCALE** tag:
- Default: 1.0 (assumes 1 pulse = 1 liter)
- Adjust based on your meter's specification
- See "Calibration Procedure" section below

### Step 8: Download & Test

```
In RSLogix:
1. Right-click project → Download
2. Open Utilities → Main routine
3. Click "Monitor" button
4. Manually trigger water meter (or run actual meter)
5. Watch Water_Usage_Daily increment
6. Verify tag values in Watch window
```

---

## Detailed Tag Reference

### Input Tags (Connect to I/O)

**Main_Line_Water_Pulse** [BOOL]
- Maps to: Physical digital input module
- Polarity: Rising edge = pulse
- Frequency: Depends on water flow (0-100+ Hz typical)
- Action: Increment Water_Usage_Daily

### Time Tags (Read from System Clock)

**Current_Day_of_Month** [INT]
- Range: 1-31
- Source: Controller system time or HMI
- Usage: Trigger day rollover

**Current_Week_of_Year** [INT]
- Range: 1-53
- Source: Calculated from day-of-year
- Usage: Trigger week rollover

**Current_Month** [INT]
- Range: 1-12
- Source: Controller system time or HMI
- Usage: Trigger month rollover

**Elapsed_Hours_Today** [INT]
- Range: 0-23
- Source: Controller system time or HMI
- Usage: Calculate consumption rate (L/hr)

### Accumulator Tags (Managed by Program)

**Water_Usage_Daily** [DINT]
- Range: 0 to ~2,147,483,647 (32-bit max)
- Reset: Every midnight
- Display: Water_Daily_Liters

**Water_Usage_Weekly** [DINT]
- Range: 0 to ~2,147,483,647
- Reset: Every Sunday (week boundary)
- Display: Water_Weekly_Liters

**Water_Usage_Monthly** [DINT]
- Range: 0 to ~2,147,483,647
- Reset: First day of month
- Display: Water_Monthly_Liters

### Display Tags (For HMI/Dashboard)

**Water_Daily_Liters** [REAL]
- Formula: Water_Usage_Daily × PULSE_TO_LITER_SCALE
- Display Format: 0.0 (one decimal place)
- Example: 1234.5 liters

**Water_Weekly_Liters** [REAL]
- Formula: Water_Usage_Weekly × PULSE_TO_LITER_SCALE
- Display Format: 0.0
- Example: 8750.3 liters

**Water_Monthly_Liters** [REAL]
- Formula: Water_Usage_Monthly × PULSE_TO_LITER_SCALE
- Display Format: 0.0
- Example: 38,456.8 liters

**Water_Daily_Rate_LPH** [REAL]
- Formula: Water_Daily_Liters / Elapsed_Hours_Today
- Display Format: 0.0
- Units: Liters per hour
- Example: 45.3 L/hr

### Configuration Tags

**PULSE_TO_LITER_SCALE** [REAL]
- Default: 1.0
- Adjust based on meter calibration
- Common values:
  - 1.0 = 1 pulse per liter
  - 0.5 = 2 pulses per liter
  - 0.1 = 10 pulses per liter
  - 2.0 = 0.5 pulse per liter

**Water_Meter_Enabled** [BOOL]
- Default: 1 (TRUE)
- Set to 0 to stop all water tracking
- Main uses this for enable/disable

**Manual_Daily_Reset** [BOOL]
- Default: 0 (FALSE)
- Set to 1 to manually reset daily counter
- Program auto-clears after reset
- Used for maintenance/recalibration

---

## Meter Calibration Procedure

### Method 1: Using Meter Specification (Recommended)

1. **Obtain meter datasheet**
   - Find: "Pulses per Liter" or similar
   - Typical specs: "1 pulse/liter", "2 pulses/liter", etc.

2. **Calculate PULSE_TO_LITER_SCALE**
   ```
   If meter spec says "2 pulses per liter":
   PULSE_TO_LITER_SCALE = 1.0 / 2 = 0.5
   
   General formula:
   PULSE_TO_LITER_SCALE = 1.0 / (Pulses_Per_Liter)
   ```

3. **Update tag in RSLogix**
   - Open tag [PULSE_TO_LITER_SCALE]
   - Edit default value
   - Download to controller

4. **Verify with test flow**
   - Run water through meter for known duration
   - Example: Run at 10 L/min for 10 seconds = 1.67 liters
   - Check calculated value matches measured volume
   - If not, adjust PULSE_TO_LITER_SCALE ±10% until accurate

### Method 2: Field Calibration (if specs unavailable)

1. **Prepare test setup**
   - Use calibrated bucket or scale
   - Position to catch meter outlet
   - Have stopwatch ready

2. **Record baseline**
   - Note current Water_Raw_Pulse_Count value
   - Example: Starting count = 1500

3. **Run test flow**
   - Fill bucket to known volume (e.g., 100 liters)
   - Record final pulse count
   - Example: Ending count = 1700

4. **Calculate pulses per liter**
   ```
   Pulses used = 1700 - 1500 = 200 pulses
   Volume = 100 liters
   Pulses per liter = 200 / 100 = 2.0
   PULSE_TO_LITER_SCALE = 1.0 / 2.0 = 0.5
   ```

5. **Update and verify**
   - Set PULSE_TO_LITER_SCALE = 0.5
   - Check that calculated liters = actual liters
   - If off by >5%, repeat with larger volume

### Method 3: Alternative - Use Total Pulses Method

If you don't need to update the scale factor:
1. Measure volume directly into bucket
2. Note pulse count from Water_Raw_Pulse_Count
3. Create manual formula: Actual_Liters = Pulses / (Pulses_Per_Liter)
4. Use this for verification without changing program

---

## Testing Checklist

### Phase 1: Pulse Detection

- [ ] Connect Main_Line_Water_Pulse to physical I/O
- [ ] Set Water_Meter_Enabled = TRUE
- [ ] Manually toggle pulse (or use meter test pulse)
- [ ] Verify Water_Usage_Daily increments by 1 per pulse
- [ ] Verify Water_Raw_Pulse_Count increments
- [ ] Run 10 pulses manually, check count = 10

### Phase 2: Daily Accumulation

- [ ] Let system run for 1 minute
- [ ] Calculate expected pulses (e.g., 10 Hz meter = 600 pulses/min)
- [ ] Verify Water_Usage_Daily ≈ actual pulses
- [ ] Set Manual_Daily_Reset = TRUE
- [ ] Verify Water_Usage_Daily resets to 0

### Phase 3: Time Boundaries

- [ ] Update Current_Day_of_Month to trigger day change
- [ ] Verify Water_Usage_Daily_Last gets snapshot
- [ ] Verify Water_Usage_Daily resets to 0
- [ ] Verify Water_Usage_Weekly accumulates yesterday's total

### Phase 4: Unit Conversion

- [ ] Verify Water_Daily_Liters = Water_Usage_Daily × PULSE_TO_LITER_SCALE
- [ ] Example: 100 pulses × 1.0 scale = 100.0 liters
- [ ] Verify Water_Daily_Rate_LPH = Water_Daily_Liters / hours
- [ ] Example: 100 liters / 2 hours = 50.0 L/hr

### Phase 5: Full Integration

- [ ] Run for 24 hours with actual water meter
- [ ] Verify daily snapshot at midnight
- [ ] Verify weekly rollover on Sunday
- [ ] Verify monthly rollover on 1st of month
- [ ] Check dashboard/HMI displays correct values

---

## Troubleshooting Guide

### Issue: Water_Usage_Daily Not Incrementing

**Likely Cause:** Pulse input not reaching PLC
```
Check:
1. Verify Main_Line_Water_Pulse is connected to correct I/O
2. Check digital input module LED indicator
3. Toggle input manually to confirm hardware connection
4. Check I/O module configuration in project
5. Verify routine is being executed (add diagnostic tag)
```

**Likely Cause:** Edge detection not working
```
Check:
1. Verify Water_Last_State tag is being updated
2. Manually toggle Water_Last_State value
3. Watch Water_Daily_Increments - should pulse to 1
4. Ensure pulse input duration is >1 scan time (~20ms)
```

### Issue: Counts Too High/Low

**Likely Cause:** Incorrect PULSE_TO_LITER_SCALE
```
Solution:
1. Run calibration test (Method 1 or 2)
2. Adjust PULSE_TO_LITER_SCALE value
3. Verify with known volume
4. Update documentation with new factor
```

**Likely Cause:** Pulse filter too aggressive
```
Check:
1. Verify pulse input isn't being filtered
2. Check I/O module fast pulse settings
3. Consult meter datasheet for pulse width
4. May need to adjust pulse detection logic
```

### Issue: Daily Reset Not Happening

**Likely Cause:** Current_Day_of_Month not updating
```
Check:
1. Verify System_Time_Reader routine is running
2. Check where time values are coming from
3. Manually set Current_Day_of_Month to trigger
4. Add diagnostic logic to watch boundary conditions
```

**Likely Cause:** Last_Day_Snapshot stuck
```
Solution:
1. Manually set Last_Day_Snapshot = -1
2. This forces mismatch and triggers reset logic
3. Then set to current day value
```

### Issue: HMI Not Showing Values

**Likely Cause:** Display tags not calculating
```
Check:
1. Verify Water_Unit_Conversion routine runs
2. Check Water_Daily_Liters tag value in watch
3. Verify PULSE_TO_LITER_SCALE ≠ 0
4. Check HMI display data type (must be REAL for decimal)
```

---

## Performance & Scan Time

### Routine Execution Times (Approximate)

| Routine | Execution Time | Run Frequency |
|---------|---|---|
| Water_Pulse_Detection | 0.2 ms | Every scan (~20ms) |
| Water_Boundary_Rollover | 0.1 ms | Every scan |
| Water_Unit_Conversion | 0.15 ms | Every scan |
| System_Time_Reader | 0.05 ms | 1/second (external timer) |
| **Total per scan** | **~0.5 ms** | **Every scan** |

### Scan Time Impact
- Total routine time: <1ms
- No floating point intensive calculations
- Minimal memory usage (~2KB for all tags)
- Safe for most production systems
- Recommendation: Add to MainProgram without concerns

---

## HMI Integration Examples

### FactoryTalk View Setup

**Display Element 1: Daily Usage**
```
Type: Numeric Display
Tag: Water_Daily_Liters
Format: Fixed Decimal, 1 place
Min/Max: 0 / 50000
Label: "Daily Usage (L)"
```

**Display Element 2: Daily Rate**
```
Type: Numeric Display
Tag: Water_Daily_Rate_LPH
Format: Fixed Decimal, 2 places
Min/Max: 0 / 100
Label: "Rate (L/Hr)"
```

**Display Element 3: Reset Button**
```
Type: Momentary Push Button
Animation: Click → Set Manual_Daily_Reset to 1
Label: "Reset Daily"
Confirm: Yes, require operator confirmation
```

**Display Element 4: Trend Chart**
```
Type: Analog Trend
Tags: Water_Daily_Liters, Water_Weekly_Liters, Water_Monthly_Liters
X-Axis: Time (hours)
Y-Axis: Liters (0-100000)
Update Rate: 1 second
```

---

## Deployment Checklist

### Pre-Deployment
- [ ] All routines created and syntax-checked
- [ ] All tags defined with correct data types
- [ ] Meter connected to digital input module
- [ ] Meter calibration factor determined
- [ ] Time source configured and verified
- [ ] Program added to MainProgram scan
- [ ] Water_Meter_Enabled default = TRUE

### During Download
- [ ] Backup current project (File → Save As)
- [ ] Download to controller
- [ ] Monitor routine execution (verify JSR calls work)
- [ ] Watch tags in real-time window
- [ ] Trigger test pulse and verify counting

### Post-Deployment
- [ ] Run 24-hour verification test
- [ ] Check all snapshots (daily, weekly, monthly)
- [ ] Validate HMI displays update correctly
- [ ] Document any calibration adjustments made
- [ ] Create operator runbook with reset procedures
- [ ] Schedule monthly calibration verification

---

## Support & Documentation

### Files Provided
- `utilities_stl_program.st` - Complete program code (this file)
- `UTILITIES_STL_IMPLEMENTATION_GUIDE.md` - Full implementation guide
- `UTILITIES_SYSTEM_DIAGRAM.md` - Architecture and data flow diagrams
- `UTILITIES_QUICK_REFERENCE.md` - Operator quick guide

### Getting Help
- Check "Troubleshooting Guide" section above
- Review tag values in RSLogix Watch window
- Enable program diagnostics/debug tags
- Test with known test pulse rates
- Consult meter datasheet for specifications

---

**Version:** 1.0  
**Last Updated:** 2026-10-20  
**Status:** Production Ready
