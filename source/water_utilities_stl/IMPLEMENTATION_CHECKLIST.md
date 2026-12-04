# Water Utilities STL Program - Implementation Checklist

**Date:** 2026-10-20  
**Status:** Ready for Implementation  
**Estimated Time:** 45-60 minutes  

---

## Phase 1: Preparation (10 minutes)

### Step 1.1: Verify AOI_DateTimeNow is Present

**CRITICAL:** This program depends on `AOI_DateTimeNow` (Rockwell Add-On Instruction).

- [ ] Check project: Expand **[Add-On Instructions]** in Controller tree
- [ ] **Look for:** `AOI_DateTimeNow`
  
**If NOT present:**
1. Ask your project admin or automation team
2. Get the file: `AOI_DateTimeNow.L5X` from `D:\PCH01_Production\L5K\`
3. Import into your project:
   - Right-click **[Add-On Instructions]** → Import → Select file
   - Click Import
   - ✅ AOI should now appear in project tree

**If present:** ✅ Continue to Step 1.2

- [ ] **VERIFIED:** AOI_DateTimeNow is in project

### Step 1.2: Backup Current Project

- [ ] File → Save As
- [ ] Create backup: `YourProject_BACKUP_20261020.apa`
- [ ] Store safely outside project folder

### Step 1.3: Have Documentation Ready

- [ ] `utilities_program.st` (STL source code)
- [ ] `STL_TAG_REFERENCE_CARD.md` (tag reference)
- [ ] `RSLOGIX_STEP_BY_STEP.md` (additional detail)

### Step 1.4: Know Your Meter Calibration

- [ ] Meter specification (pulses per liter) **Value: ________**
- [ ] OR run calibration test (see Phase 6)
- [ ] Calculate PULSE_TO_LITER_SCALE factor **Value: ________**
  - Default: 1.0 (1 pulse = 1 liter)

- [ ] **Phase 1 Complete** ✅

---

## Phase 2: Create Program & Tags (15 minutes)

### Step 2.1: Create Program

- [ ] Right-click **[Programs]** in project tree
- [ ] Select **"New Program"**
  - Program Name: `Utilities`
  - Program Type: `Standard`
- [ ] Click **"Create"**
- ✅ **VERIFY:** New "Utilities" program appears in project tree

### Step 2.2: Create Controller-Scope Tags

- [ ] Expand **[Controller Tags]** in project tree
- [ ] Double-click **[Controller Tags]** to open tag definition dialog
- [ ] Add tags by category (see checklist below)

**🔴 INPUT TAGS (Connect to I/O)** - 2 tags

| Name | Type | Radix | Default | Notes |
|------|------|-------|---------|-------|
| `Main_Line_Water_Pulse` | BOOL | Binary | 0 | Primary water meter |
| `BackUp_Gravy_Pulse` | BOOL | Binary | 0 | Backup tank (optional) |

- [ ] `Main_Line_Water_Pulse` created
- [ ] `BackUp_Gravy_Pulse` created

**🟠 STATE/ACCUMULATOR TAGS** - 3 tags

| Name | Type | Radix | Default | Notes |
|------|------|-------|---------|-------|
| `Water_Raw_Pulse_Count` | DINT | Decimal | 0 | Never resets |
| `Water_Last_State` | BOOL | Binary | 0 | For edge detection |
| `Water_Daily_Increments` | DINT | Decimal | 0 | New pulses/scan |

- [ ] `Water_Raw_Pulse_Count` created
- [ ] `Water_Last_State` created
- [ ] `Water_Daily_Increments` created

**🟡 CURRENT PERIOD BUCKETS** - 3 tags (Reset at boundaries)

| Name | Type | Radix | Default | Notes |
|------|------|-------|---------|-------|
| `Water_Usage_Daily` | DINT | Decimal | 0 | Resets at midnight |
| `Water_Usage_Weekly` | DINT | Decimal | 0 | Resets on Sunday |
| `Water_Usage_Monthly` | DINT | Decimal | 0 | Resets on 1st |

- [ ] `Water_Usage_Daily` created
- [ ] `Water_Usage_Weekly` created
- [ ] `Water_Usage_Monthly` created

**🟢 SNAPSHOT TAGS** - 3 tags (Yesterday/Last Week/Last Month)

| Name | Type | Radix | Default | Notes |
|------|------|-------|---------|-------|
| `Water_Usage_Daily_Last` | DINT | Decimal | 0 | Yesterday's total |
| `Water_Usage_Weekly_Last` | DINT | Decimal | 0 | Last week's total |
| `Water_Usage_Monthly_Last` | DINT | Decimal | 0 | Last month's total |

- [ ] `Water_Usage_Daily_Last` created
- [ ] `Water_Usage_Weekly_Last` created
- [ ] `Water_Usage_Monthly_Last` created

**🔵 TIME TAGS** - 5 tags (Automatic via AOI_DateTimeNow)

| Name | Type | Radix | Default | Notes |
|------|------|-------|---------|-------|
| `Water_Current_DateTime` | Date_Time_Structure | - | (Struct) | Current date/time from AOI |
| `Last_Day_Snapshot` | INT | Decimal | 0 | Day of snapshot |
| `Last_Month_Snapshot` | INT | Decimal | 0 | Month of snapshot |
| `Last_Week_Snapshot` | INT | Decimal | 0 | Week of snapshot (optional) |
| `Elapsed_Hours_Today` | INT | Decimal | 0 | Calculated from datetime |

**🔹 About `Water_Current_DateTime`:**
- This tag holds the complete date/time structure returned by AOI_DateTimeNow
- Fields: `.Year`, `.Month`, `.Day`, `.Hour`, `.Minute`, `.Second`, `.MicroSecond`
- Automatically updated every scan by the program

- [ ] `Water_Current_DateTime` created (Type: Date_Time_Structure)
- [ ] `Last_Day_Snapshot` created
- [ ] `Last_Month_Snapshot` created
- [ ] `Last_Week_Snapshot` created
- [ ] `Elapsed_Hours_Today` created

**🟣 DISPLAY OUTPUT TAGS** - 7 tags (For HMI/Dashboard)

| Name | Type | Radix | Default | Notes |
|------|------|-------|---------|-------|
| `Water_Daily_Liters` | REAL | Float | 0.0 | Today's usage |
| `Water_Weekly_Liters` | REAL | Float | 0.0 | This week's usage |
| `Water_Monthly_Liters` | REAL | Float | 0.0 | This month's usage |
| `Water_Daily_Rate_LPH` | REAL | Float | 0.0 | L/hr rate |
| `Water_Last_Day_Liters` | REAL | Float | 0.0 | Yesterday |
| `Water_Last_Week_Liters` | REAL | Float | 0.0 | Last week |
| `Water_Last_Month_Liters` | REAL | Float | 0.0 | Last month |

- [ ] `Water_Daily_Liters` created
- [ ] `Water_Weekly_Liters` created
- [ ] `Water_Monthly_Liters` created
- [ ] `Water_Daily_Rate_LPH` created
- [ ] `Water_Last_Day_Liters` created
- [ ] `Water_Last_Week_Liters` created
- [ ] `Water_Last_Month_Liters` created

**⚫ CONFIGURATION TAGS** - 5 tags

| Name | Type | Radix | Default | Notes |
|------|------|-------|---------|-------|
| `PULSE_TO_LITER_SCALE` | REAL | Float | 1.0 | Meter calibration |
| `Water_Meter_Enabled` | BOOL | Binary | 1 | Enable/disable |
| `Manual_Daily_Reset` | BOOL | Binary | 0 | Manual reset |
| `Manual_Weekly_Reset` | BOOL | Binary | 0 | Manual reset |
| `Manual_Monthly_Reset` | BOOL | Binary | 0 | Manual reset |

- [ ] `PULSE_TO_LITER_SCALE` created (Default: 1.0)
- [ ] `Water_Meter_Enabled` created (Default: 1)
- [ ] `Manual_Daily_Reset` created (Default: 0)
- [ ] `Manual_Weekly_Reset` created (Default: 0)
- [ ] `Manual_Monthly_Reset` created (Default: 0)

**✅ TOTAL: 27 tags created** (3 fewer time tags since AOI provides datetime structure)

- [ ] Verify all 27 tags in tag list
- [ ] **Phase 2 Complete** ✅

---

## Phase 3: Create Routines (30 minutes)

### Step 3.1: Create Main Routine (Ladder)

- [ ] Right-click **[Utilities]** program
- [ ] Select **"New Routine"**
  - Routine Name: `Main`
  - Routine Type: **Ladder**
- [ ] Click **"Create"**
- ✅ **VERIFY:** Opens Ladder editor

### Step 3.2: Add Three Rungs to Main Routine

**RUNG 0:**
```
|--[XIC Water_Meter_Enabled]--[JSR Water_Pulse_Detection 0]--|
```
- [ ] Add XIC instruction → Set tag: `Water_Meter_Enabled`
- [ ] Add JSR instruction → Sub routine: `Water_Pulse_Detection`, Input: `0`

**RUNG 1:**
```
|--[XIC Water_Meter_Enabled]--[JSR Water_Boundary_Rollover 0]--|
```
- [ ] Add XIC instruction → Set tag: `Water_Meter_Enabled`
- [ ] Add JSR instruction → Sub routine: `Water_Boundary_Rollover`, Input: `0`

**RUNG 2:**
```
|--[XIC Water_Meter_Enabled]--[JSR Water_Unit_Conversion 0]--|
```
- [ ] Add XIC instruction → Set tag: `Water_Meter_Enabled`
- [ ] Add JSR instruction → Sub routine: `Water_Unit_Conversion`, Input: `0`

✅ **VERIFY:** All three rungs visible in ladder view

### Step 3.3: Create Water_Pulse_Detection Routine (STL)

- [ ] Right-click **[Utilities]** program
- [ ] Select **"New Routine"**
  - Routine Name: `Water_Pulse_Detection`
  - Routine Type: **Structured Text**
- [ ] Click **"Create"**
- [ ] Opens Structured Text editor

**COPY CODE FROM: `utilities_program.st` SECTION 1**

- [ ] Open `utilities_program.st` in Notepad/Editor
- [ ] Go to **SECTION 1: Water_Pulse_Detection**
- [ ] Select all code from first IF statement to last END_IF;
- [ ] Copy (Ctrl+C)
- [ ] Switch to RSLogix STL editor
- [ ] Paste (Ctrl+V)
- [ ] Click **"Accept"**

✅ **VERIFY:** Routine shows no syntax errors (green checkmark)

### Step 3.4: Create Water_Boundary_Rollover Routine (STL)

- [ ] Right-click **[Utilities]** program
- [ ] Select **"New Routine"**
  - Routine Name: `Water_Boundary_Rollover`
  - Routine Type: **Structured Text**
- [ ] Click **"Create"**

**COPY CODE FROM: `utilities_program.st` SECTION 2**

- [ ] Go to **SECTION 2: Water_Boundary_Rollover**
- [ ] Select and copy code
- [ ] Paste into RSLogix
- [ ] Click **"Accept"**

✅ **VERIFY:** Routine shows no syntax errors

### Step 3.5: Create Water_Unit_Conversion Routine (STL)

- [ ] Right-click **[Utilities]** program
- [ ] Select **"New Routine"**
  - Routine Name: `Water_Unit_Conversion`
  - Routine Type: **Structured Text**
- [ ] Click **"Create"**

**COPY CODE FROM: `utilities_program.st` SECTION 3**

- [ ] Go to **SECTION 3: Water_Unit_Conversion**
- [ ] Select and copy code
- [ ] Paste into RSLogix
- [ ] Click **"Accept"**

✅ **VERIFY:** Routine shows no syntax errors

---

## Phase 4: Configure I/O Connection (10 minutes)

### Step 4.1: Connect Pulse Input

- [ ] Open digital input module configuration
  - Usually in I/O tree or project settings
  - Find input channel where meter is connected
  - Note tag path: `Local:X:I.Data.Y` (e.g., `Local:7:I.Data.0`)

**Mapping Method (choose one):**

**Method 1: Alias Tag (Recommended for CompactLogix)**
- [ ] Right-click `Main_Line_Water_Pulse` tag
- [ ] Select **"Properties"** → **"Alias"**
- [ ] Set to physical input path: `Local:7:I.Data.0` (or your path)
- [ ] Click **"OK"**

**Method 2: Cross-Reference Rung (If alias not supported)**
- [ ] Add rung to Main routine
- [ ] Add OTE instruction: `Main_Line_Water_Pulse`
- [ ] Connect input: `Local:7:I.Data.0`

**Method 3: Manual Assignment**
- [ ] Use existing HMI scan routine to map input

✅ **VERIFY:** Input LED lights when water flows

### Step 4.2: Verify I/O Module Settings

- [ ] Input module configured as **"Fast Pulse"** or **"Counter"** mode
- [ ] Filter debounce: **0ms** or minimal (clean signal)
- [ ] Input impedance: **High (10kΩ+)**
- [ ] Voltage: **24VDC** (or per meter spec)
- [ ] LED indicator lights when water flows ✅

---

## Phase 5: Add to Main Scan (5 minutes)

### Step 5.1: Call Utilities.Main from MainProgram

- [ ] Open **[MainProgram]** or main scan routine
- [ ] Add new rung at end
- [ ] Add JSR instruction
  - Sub routine: `Utilities.Main`
  - Input: `0`

```
|--[JSR Utilities.Main 0]--|
```

✅ **VERIFY:** Rung appears in MainProgram ladder

### Step 5.2: Optional - Add System Time Reader

- [ ] Create tag: `TimeUpdate_Timer` (TON type)
- [ ] Add timer rung to main program:

```
|--[TON(TimeUpdate_Timer, EN, PT:1000, ACC)]--|
|--[XIC(TimeUpdate_Timer.DN) JSR(System_Time_Reader, 0)]--|
```

- [ ] This calls System_Time_Reader once per second
- (See optional system time routine if needed)

---

## Phase 6: Configuration & Testing (20 minutes)

### Step 6.1: Set Calibration Factor

**Calculate PULSE_TO_LITER_SCALE:**

**Option 1: Use Meter Specification**
```
PULSE_TO_LITER_SCALE = 1.0 / (Pulses_Per_Liter)

Example: Meter has 10 pulses/liter
Result: PULSE_TO_LITER_SCALE = 1.0 / 10 = 0.1
```

**Option 2: Field Calibration Test**
- [ ] Prepare 100-liter measuring container
- [ ] Reset: Set `Water_Raw_Pulse_Count := 0`
- [ ] Fill container through meter
- [ ] Record pulse count: **__________**
- [ ] Calculate: `100 liters / (pulse count) = ______ L/pulse`
- [ ] Set `PULSE_TO_LITER_SCALE = ______`

**Update in RSLogix:**
- [ ] Open **[Controller Tags]**
- [ ] Find `PULSE_TO_LITER_SCALE`
- [ ] Edit default value: **__________**
- [ ] Click **"OK"**

✅ **VERIFY:** Value entered and saved

### Step 6.2: Download to Controller

- [ ] **Ctrl+S** to save project
- [ ] Right-click project → **"Download"**
- [ ] Or: **"Comms"** menu → **"Download"**
- [ ] Confirm download
- [ ] Wait for completion message

✅ **VERIFY:** "Download successful" message appears

### Step 6.3: Monitor Real-Time Execution

- [ ] Open **Utilities.Main** routine
- [ ] Click **"Monitor"** tab (or **Ctrl+M**)
- [ ] Watch status of JSR instructions

✅ **VERIFY:** 
- [ ] All three JSRs cycling (green boxes)
- [ ] No red error boxes

### Step 6.4: Trigger Test Pulse

**Option 1: Manual Toggle in Watch Window**
- [ ] Right-click `Main_Line_Water_Pulse` in watch window
- [ ] Select **"Toggle"** to switch 0→1→0
- [ ] Watch `Water_Usage_Daily` increment by 1
- [ ] Repeat 10 times
- [ ] Expected: `Water_Usage_Daily = 10`

**Option 2: Actual Water Meter**
- [ ] Turn on water flow (slow trickle)
- [ ] Watch `Water_Usage_Daily` accumulate
- [ ] Let run for 1 minute
- [ ] Expected: ~50-100 pulses depending on meter

**Option 3: Meter Test Pulse Button**
- [ ] Many meters have built-in test pulse button
- [ ] Press and hold
- [ ] Watch counter increment

✅ **VERIFY:** Counter increments correctly

### Step 6.5: Verify Tag Values

**Add to Watch Window (Ctrl+W):**
- [ ] `Water_Usage_Daily` (should increment)
- [ ] `Water_Daily_Liters` (should match daily × scale)
- [ ] `Water_Daily_Rate_LPH` (should calculate)
- [ ] `Water_Raw_Pulse_Count` (running total)

**After 1-minute test with 10 Hz meter (600 pulses expected):**

| Scenario | Expected | Actual | ✅/❌ |
|----------|----------|--------|-------|
| Scale = 1.0 | 600 pulses → 600.0 L | ________ | ___ |
| Scale = 0.5 | 600 pulses → 300.0 L | ________ | ___ |
| Rate = 0.5 | ~0.2 L/min → 12 L/hr | ________ | ___ |

✅ **VERIFY:** Math matches expected results

### Step 6.6: Test Day Boundary (Optional but Recommended)

- [ ] Edit `Current_Day_of_Month` tag: Set to **20**
- [ ] Run meter for 10 test pulses
- [ ] Verify: `Water_Usage_Daily = 10`
- [ ] Change `Current_Day_of_Month` to **21**
- [ ] Expected snapshots:
  - [ ] `Water_Usage_Daily_Last = 10` (snapshot)
  - [ ] `Water_Usage_Weekly += 10` (add to week)
  - [ ] `Water_Usage_Daily = 0` (reset)

✅ **VERIFY:** Program logic working correctly

---

## Phase 7: HMI Integration (15 minutes)

### Step 7.1-7.4: Create HMI Displays

Add to FactoryTalk View / PanelView+ / Web Dashboard:

- [ ] **Daily Usage (L)** display
  - Tag: `Water_Daily_Liters`
  - Format: Fixed Decimal, 1 decimal place
  - Update Rate: 1 second

- [ ] **Weekly Usage (L)** display
  - Tag: `Water_Weekly_Liters`
  - Update Rate: 10 seconds

- [ ] **Monthly Usage (L)** display
  - Tag: `Water_Monthly_Liters`
  - Update Rate: 10 seconds

- [ ] **Consumption Rate (L/Hr)** display
  - Tag: `Water_Daily_Rate_LPH`
  - Format: Fixed Decimal, 2 decimal places
  - Update Rate: 1 second

- [ ] **Yesterday (L)** display
  - Tag: `Water_Last_Day_Liters`
  - Update Rate: 10 seconds

- [ ] **Reset Daily Button**
  - Writes: `Manual_Daily_Reset := 1`
  - Color: Red/Orange (caution)
  - Confirmation: YES

- [ ] **Reset Weekly Button**
  - Writes: `Manual_Weekly_Reset := 1`
  - Confirmation: YES

- [ ] **Reset Monthly Button**
  - Writes: `Manual_Monthly_Reset := 1`
  - Confirmation: YES

✅ **VERIFY:** All displays updating in real-time

---

## Phase 8: 24-Hour Verification Test (Final)

### Step 8.1: Pre-Test Checklist

Before running 24-hour test:
- ☑ All routines created and downloaded
- ☑ Tags all defined and linked
- ☑ Calibration factor set correctly
- ☑ I/O connection verified (LED lights)
- ☑ Manual test pulses working
- ☑ HMI displays updating
- ☑ Time source updating (every 1 second)

### Step 8.2: Run 24-Hour Test

- [ ] **Start Time:** ________________ Date: ________
- [ ] Document start readings:
  - `Water_Usage_Daily`: ________
  - `Water_Daily_Liters`: ________
  - `Water_Raw_Pulse_Count`: ________

- [ ] Let system run continuously for 24 hours
- [ ] Monitor no errors in watch window

- [ ] **End Time:** ________________ Date: ________
- [ ] Document end readings:
  - `Water_Usage_Daily`: ________
  - `Water_Daily_Liters`: ________
  - `Water_Raw_Pulse_Count`: ________

**Calculate Results:**
```
Total Pulses = End Count - Start Count: __________
Expected Liters = Total Pulses × PULSE_TO_LITER_SCALE: __________
Actual Meter Reading: __________
Error % = |Recorded - Actual| / Actual × 100: __________ %
```

✅ **TARGET:** Error < 5%

### Step 8.3: Verify All Snapshots

After 24 hours, check:
- ☑ Daily snapshot captured at midnight
- ☑ `Water_Usage_Daily` reset to 0
- ☑ `Water_Usage_Daily_Last` holds yesterday's value
- ☑ Weekly rollover on Sunday (if testing that long)
- ☑ Monthly rollover on 1st of month (if testing that long)

### Step 8.4: Document Results

Create test report:

```
WATER UTILITIES STL PROGRAM - TEST REPORT
==========================================
Date: 2026-10-20
Meter Type: _______________
Calibration Factor: _______________

START: Time __________ Count __________
END:   Time __________ Count __________

Pulses Recorded: __________
Expected Liters: __________
Actual Meter: __________
Error: __________ %

Result: ☐ PASS (< 5%)  ☐ FAIL (> 5%, Recalibrate)

Anomalies: _________________________________
Recommendation: ____________________________
```

---

## ✅ Final Acceptance Checklist

**PROGRAM STRUCTURE**
- ☑ Utilities program created
- ☑ Main routine (Ladder) with 3 JSRs
- ☑ 4 sub-routines created (all STL except Main)
- ☑ Main added to MainProgram scan

**TAGS DEFINED (30 total)**
- ☑ 2 input tags (BOOL)
- ☑ 3 accumulator tags (DINT)
- ☑ 3 bucket tags (DINT)
- ☑ 3 snapshot tags (DINT)
- ☑ 7 time tags (INT)
- ☑ 7 display tags (REAL)
- ☑ 5 config tags (BOOL/REAL)

**I/O CONNECTION**
- ☑ Main_Line_Water_Pulse connected to physical input
- ☑ Pulse signal verified with LED/multimeter

**CALIBRATION**
- ☑ PULSE_TO_LITER_SCALE calculated
- ☑ Verified with test flow (< 5% error)

**TESTING**
- ☑ Manual pulse test: 10 pulses = 10 count
- ☑ Conversion test: Liters = Pulses × Scale
- ☑ Rate calculation: L/hr = Liters / Hours
- ☑ Day boundary: Snapshot and reset working
- ☑ 24-hour run: < 5% error vs actual

**HMI INTEGRATION**
- ☑ Daily usage display added
- ☑ Rate display added
- ☑ Manual reset buttons added
- ☑ All displays updating in real-time

**DOCUMENTATION**
- ☑ Calibration factor documented
- ☑ Test results recorded
- ☑ Troubleshooting guide available

---

## 🎉 Ready for Production!

Once all checkboxes are complete, your water utilities tracking system is **ready for production deployment**.

---

**Program Version:** 1.0  
**Created:** 2026-10-20  
**Status:** Ready for Implementation  
**Estimated Total Time:** 45-60 minutes  
