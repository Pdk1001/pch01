# RSLogix 5000 Step-by-Step Implementation

**Complete walkthrough for creating the Utilities program in RSLogix 5000**

---

## Phase 1: Preparation (5 minutes)

### Step 1.1: Backup Your Project
```
In RSLogix 5000:
  File → Save As
  Create backup copy: YourProject_BACKUP_20261020.apa
  Store safely
```

### Step 1.2: Have Documentation Ready
```
Open these files for reference:
  □ utilities_stl_program.st
  □ STL_TAG_REFERENCE_CARD.md
  □ This file (for step-by-step instructions)
```

### Step 1.3: Know Your Meter Calibration
```
Before you start, determine:
  □ Meter specification (pulses per liter)
  □ OR run calibration test
  □ Calculate PULSE_TO_LITER_SCALE factor
  □ Default: 1.0 (1 pulse = 1 liter)
```

---

## Phase 2: Create Program & Tags (15 minutes)

### Step 2.1: Create Program

```
ACTION: Right-click [Programs] in project tree
  ├─ Select "New Program"
  ├─ Program Name: Utilities
  ├─ Program Type: Standard
  └─ Click "Create"

RESULT: New "Utilities" program appears in project tree
```

### Step 2.2: Create Controller-Scope Tags

```
ACTION: Expand [Controller Tags] in project tree
  ├─ Double-click [Controller Tags]
  └─ Opens tag definition dialog

COPY TAGS: From STL_TAG_REFERENCE_CARD.md

For each tag:
  ├─ Name: [exact name]
  ├─ Data Type: [BOOL|DINT|REAL]
  ├─ Radix: [Binary|Decimal|Float]
  ├─ Default: [value from reference card]
  ├─ Description: [add if desired]
  └─ Click "Add"

TOTAL TAGS TO CREATE: 30
  • BOOL: 7 tags
  • DINT: 16 tags
  • REAL: 7 tags
```

### Step 2.3: Quick Tag Creation Tips

**Don't create one by one!** Create in batches:

```
BATCH 1: Input Tags (2 BOOL)
  □ Main_Line_Water_Pulse
  □ BackUp_Gravy_Pulse

BATCH 2: Accumulators (3 DINT)
  □ Water_Raw_Pulse_Count
  □ Water_Last_State
  □ Water_Daily_Increments

BATCH 3: Current Buckets (3 DINT)
  □ Water_Usage_Daily
  □ Water_Usage_Weekly
  □ Water_Usage_Monthly

BATCH 4: Snapshots (3 DINT)
  □ Water_Usage_Daily_Last
  □ Water_Usage_Weekly_Last
  □ Water_Usage_Monthly_Last

BATCH 5: Time Tags (7 INT)
  □ Current_Day_of_Month
  □ Current_Week_of_Year
  □ Current_Month
  □ Elapsed_Hours_Today
  □ Last_Day_Snapshot
  □ Last_Week_Snapshot
  □ Last_Month_Snapshot

BATCH 6: Display Tags (7 REAL)
  □ Water_Daily_Liters
  □ Water_Weekly_Liters
  □ Water_Monthly_Liters
  □ Water_Daily_Rate_LPH
  □ Water_Last_Day_Liters
  □ Water_Last_Week_Liters
  □ Water_Last_Month_Liters

BATCH 7: Configuration (5 BOOL/REAL)
  □ PULSE_TO_LITER_SCALE (REAL, default 1.0)
  □ Water_Meter_Enabled (BOOL, default 1)
  □ Manual_Daily_Reset (BOOL, default 0)
  □ Manual_Weekly_Reset (BOOL, default 0)
  □ Manual_Monthly_Reset (BOOL, default 0)
```

---

## Phase 3: Create Routines (30 minutes)

### Step 3.1: Create Main Routine (Ladder)

```
ACTION: Right-click [Utilities] program
  ├─ Select "New Routine"
  ├─ Routine Name: Main
  ├─ Routine Type: Ladder
  └─ Click "Create"

RESULT: Opens Ladder editor for Utilities.Main routine
```

### Step 3.2: Add Three Rungs to Main Routine

**RUNG 0:**
```
In ladder editor:
  ├─ Click Rung 0
  ├─ Add instruction: XIC (eXamine If Closed)
  ├─ Set to: Water_Meter_Enabled
  ├─ Add instruction: JSR (Jump to Sub Routine)
  ├─ Sub routine: Water_Pulse_Detection
  ├─ Input: 0
  └─ Place on rung
```

**RUNG 1:**
```
Repeat for routine: Water_Boundary_Rollover
  ├─ Condition: Water_Meter_Enabled
  ├─ JSR: Water_Boundary_Rollover
  └─ Input: 0
```

**RUNG 2:**
```
Repeat for routine: Water_Unit_Conversion
  ├─ Condition: Water_Meter_Enabled
  ├─ JSR: Water_Unit_Conversion
  └─ Input: 0
```

**Result should look like:**
```
|--[XIC Water_Meter_Enabled]--[JSR Water_Pulse_Detection 0]--|
|--[XIC Water_Meter_Enabled]--[JSR Water_Boundary_Rollover 0]--|
|--[XIC Water_Meter_Enabled]--[JSR Water_Unit_Conversion 0]--|
```

### Step 3.3: Create Water_Pulse_Detection Routine (STL)

```
ACTION: Right-click [Utilities] program
  ├─ Select "New Routine"
  ├─ Routine Name: Water_Pulse_Detection
  ├─ Routine Type: Structured Text
  └─ Click "Create"

RESULT: Opens Structured Text editor
```

**Copy code from utilities_stl_program.st:**
```
  ├─ Open utilities_stl_program.st in Notepad
  ├─ Go to SECTION 2: Water_Pulse_Detection
  ├─ Select all code starting from first IF statement
  ├─ Copy (Ctrl+C)
  ├─ Switch to RSLogix STL editor
  ├─ Paste (Ctrl+V)
  └─ Click "Accept"
```

### Step 3.4: Create Water_Boundary_Rollover Routine (STL)

```
Repeat Step 3.3 for:
  ├─ Routine Name: Water_Boundary_Rollover
  ├─ Copy from SECTION 3
  └─ Paste and accept
```

### Step 3.5: Create Water_Unit_Conversion Routine (STL)

```
Repeat Step 3.3 for:
  ├─ Routine Name: Water_Unit_Conversion
  ├─ Copy from SECTION 4
  └─ Paste and accept
```

---

## Phase 4: Configure I/O Connection (10 minutes)

### Step 4.1: Connect Pulse Input

```
ACTION: Open your digital input module configuration
  ├─ Usually in I/O tree or project settings
  ├─ Find the input channel where meter is physically connected
  ├─ Note the tag path (e.g., Local:7:I.Data.0)
  └─ Document this

ACTION: Map to Main_Line_Water_Pulse
  ├─ Method 1: Use a cross-reference rung in main ladder
  │   └─ Add: OTE Main_Line_Water_Pulse = Local:7:I.Data.0
  │
  ├─ Method 2: Assign alias (if using CompactLogix)
  │   └─ Right-click tag → Properties → Alias
  │       └─ Set to: Physical_Input_Module_Channel
  │
  └─ Method 3: Manual in HMI scan routine (if available)
      └─ Main_Line_Water_Pulse := Physical_Input
```

### Step 4.2: Verify I/O Module Settings

```
CHECK:
  □ Input module is configured as "Fast Pulse" or "Counter" mode
  □ Filter debounce is 0ms or minimal (pulse is clean signal)
  □ Input impedance is high (typical: 10kΩ+)
  □ Voltage: 24VDC or according to meter spec
  □ LED indicator lights when water flows (verify connection)
```

---

## Phase 5: Add to Main Scan (5 minutes)

### Step 5.1: Call Utilities.Main from MainProgram

```
ACTION: Open [MainProgram] or your main scan routine
  ├─ This is typically where continuous routines run
  ├─ Add a new rung at the end
  └─ Add instruction: JSR (Jump to Sub Routine)
      ├─ Sub routine: Utilities.Main
      ├─ Input: 0
      └─ Place on rung
```

**Result:**
```
|--[JSR Utilities.Main 0]--|
```

### Step 5.2: Optional - Add System Time Reader

```
ACTION: Create a timer-controlled call to update time
  ├─ Create tag: TimeUpdate_Timer (TON)
  ├─ Create routine: System_Time_Reader (STL)
  │   └─ Copy from utilities_stl_program.st SECTION 5
  ├─ Add rung to main program:
  │   |--[TON(TimeUpdate_Timer, EN, PT:1000, ACC)]--|
  │   |--[XIC(TimeUpdate_Timer.DN) JSR(System_Time_Reader, 0)]--|
  └─ This calls System_Time_Reader once per second
```

---

## Phase 6: Configuration & Testing (20 minutes)

### Step 6.1: Set Calibration Factor

```
ACTION: Calculate PULSE_TO_LITER_SCALE
  ├─ Method 1: Use meter specification
  │   └─ PULSE_TO_LITER_SCALE = 1.0 / (Pulses_Per_Liter)
  │
  └─ Method 2: Field calibration
      ├─ Fill 100-liter container through meter
      ├─ Record pulse count before: P1
      ├─ Record pulse count after: P2
      ├─ Calculate: Pulses = P2 - P1
      ├─ Calculate: Per_Liter = Pulses / 100
      └─ PULSE_TO_LITER_SCALE = 1.0 / Per_Liter

ACTION: Update tag in RSLogix
  ├─ Open Controller Tags
  ├─ Find: PULSE_TO_LITER_SCALE
  ├─ Edit default value
  └─ Example: 1.0 or 0.5 or 2.0 based on calc
```

### Step 6.2: Download to Controller

```
ACTION: Save and download program
  ├─ Ctrl+S to save
  ├─ Right-click project → "Download"
  ├─ Or: "Comms" menu → "Download"
  ├─ Confirm download
  └─ Wait for completion
```

### Step 6.3: Monitor Real-Time Execution

```
ACTION: Open Utilities.Main routine
  ├─ Click "Monitor" tab (or press Ctrl+M)
  ├─ Watch status of JSR instructions
  ├─ Green box = routine running
  └─ All three JSRs should cycle in sequence
```

### Step 6.4: Trigger Test Pulse

```
ACTION: Test pulse detection
  ├─ Option 1: Manually toggle Main_Line_Water_Pulse in watch
  │   ├─ Right-click tag in watch window
  │   ├─ Select "Toggle"
  │   ├─ Watch Water_Usage_Daily increment by 1
  │   └─ Repeat 10 times
  │
  ├─ Option 2: Use actual water meter
  │   ├─ Turn on water flow (slow trickle)
  │   ├─ Watch Water_Usage_Daily accumulate
  │   └─ Let run for 1 minute
  │
  └─ Option 3: Trigger meter test pulse
      └─ Many meters have test pulse button
```

### Step 6.5: Verify Tag Values

```
ACTION: Open Watch Window (Ctrl+W)
  ├─ Add tags to watch:
  │   ├─ Water_Usage_Daily (should increment)
  │   ├─ Water_Daily_Liters (should match daily × scale)
  │   ├─ Water_Daily_Rate_LPH (should calculate)
  │   └─ Water_Raw_Pulse_Count (running total)
  │
  └─ Verify after 1-minute test:
      ├─ If meter at 10 Hz: 600 pulses expected
      ├─ If scale = 1.0: Should show 600.0 liters
      ├─ If scale = 0.5: Should show 300.0 liters
      └─ Check math!
```

### Step 6.6: Test Day Boundary (Optional)

```
ACTION: Manually trigger day change
  ├─ Edit Current_Day_of_Month tag
  ├─ Set to current day number (e.g., 20)
  ├─ Run meter for 10 test pulses
  ├─ Watch Water_Usage_Daily = 10
  ├─ Change Current_Day_of_Month to next day (21)
  ├─ Watch for:
  │   ├─ Water_Usage_Daily_Last = 10 (snapshot)
  │   ├─ Water_Usage_Weekly += 10 (add to week)
  │   └─ Water_Usage_Daily := 0 (reset)
  └─ Success = program logic working!
```

---

## Phase 7: HMI Integration (15 minutes)

### Step 7.1: Create Numeric Display - Daily Usage

```
In FactoryTalk View / Panelview+:

ACTION: Add new Numeric Display element
  ├─ Label: "Daily Usage (L)"
  ├─ Tag: Water_Daily_Liters
  ├─ Format: Fixed Decimal, 1 decimal place
  ├─ Min Value: 0
  ├─ Max Value: 50000
  ├─ Color: Blue or Green
  └─ Update Rate: 1 second
```

### Step 7.2: Create Numeric Display - Consumption Rate

```
ACTION: Add new Numeric Display element
  ├─ Label: "Rate (L/Hr)"
  ├─ Tag: Water_Daily_Rate_LPH
  ├─ Format: Fixed Decimal, 2 decimal places
  ├─ Min Value: 0
  ├─ Max Value: 100
  └─ Update Rate: 1 second
```

### Step 7.3: Add Weekly/Monthly Displays

```
ACTION: Repeat for additional displays
  ├─ Water_Weekly_Liters → "Weekly (L)"
  ├─ Water_Monthly_Liters → "Monthly (L)"
  ├─ Water_Last_Day_Liters → "Yesterday (L)"
  └─ Update Rate: 10 seconds (less frequent)
```

### Step 7.4: Add Reset Buttons

```
ACTION: Add Momentary Push Button
  ├─ Label: "Reset Daily"
  ├─ Animation: Click → Set Manual_Daily_Reset to 1
  ├─ Confirm Required: YES
  │   └─ Confirmation text: "Reset today's counter?"
  ├─ Color: Red or Orange (caution)
  └─ Description: "Resets water usage counter for today"

Repeat for:
  ├─ Manual_Weekly_Reset → "Reset Weekly"
  └─ Manual_Monthly_Reset → "Reset Monthly"
```

---

## Phase 8: 24-Hour Verification Test (Final)

### Step 8.1: Pre-Test Checklist

```
Before running 24-hour test:
  ☑ All routines created and downloaded
  ☑ Tags all defined and linked
  ☑ Calibration factor set correctly
  ☑ I/O connection verified (LED lights)
  ☑ Manual test pulses working
  ☑ HMI displays updating
  ☑ Time source updating (every 1 second)
```

### Step 8.2: Run 24-Hour Test

```
ACTION: Monitor continuous water usage
  ├─ Document start time and readings
  ├─ Let system run for 24 hours
  ├─ Record daily total (write down)
  ├─ Compare to actual water meter/tank
  ├─ Calculate error percentage
  │   └─ Error% = |Recorded - Actual| / Actual × 100
  └─ Should be <5% error
```

### Step 8.3: Verify All Snapshots

```
After 24 hours, check:
  ☑ Daily snapshot captured at midnight
  ☑ Water_Usage_Daily reset to 0
  ☑ Water_Usage_Daily_Last holds yesterday's value
  ☑ Weekly rollover on Sunday (if testing that long)
  ☑ Monthly rollover on 1st of month (if testing that long)
```

### Step 8.4: Document Results

```
Create test report with:
  ├─ Start timestamp
  ├─ End timestamp
  ├─ Expected usage (liters)
  ├─ Program recorded (liters)
  ├─ Error percentage
  ├─ Calibration factor used
  ├─ Any anomalies observed
  └─ Recommendation: Approve/Adjust/Recalibrate
```

---

## Troubleshooting During Setup

### Problem: Tags Not Appearing

```
Solution:
  ├─ Verify tag name spelling (case-sensitive)
  ├─ Ensure tags created in Controller Tags (not program tags)
  ├─ Reload project: File → Recent → Project
  └─ If still missing, recreate tag
```

### Problem: Routines Won't Accept Code

```
Solution:
  ├─ Check data types match tag definitions
  ├─ Verify routine type (STL vs Ladder)
  ├─ Look at error messages (double-click to see line)
  ├─ Check for extra/missing characters
  └─ Copy-paste code more carefully, line by line
```

### Problem: Pulses Not Counting

```
Solution:
  ├─ Check Main_Line_Water_Pulse in watch window
  ├─ Manually toggle it → Should see Water_Usage_Daily increment
  ├─ Check I/O module LED indicator
  ├─ Verify physical wiring to input module
  ├─ Test with meter directly connected
  └─ Review troubleshooting section of main guide
```

### Problem: Wrong Liter Conversion

```
Solution:
  ├─ Verify PULSE_TO_LITER_SCALE value
  ├─ Run field calibration test
  ├─ Fill 100-liter container, count pulses
  ├─ Recalculate scale factor
  ├─ Update tag and test again
  └─ Error should be <5%
```

---

## Final Checklist

```
Before considering setup complete:

PROGRAM STRUCTURE
  ☑ Utilities program created
  ☑ Main routine (Ladder) with 3 JSRs
  ☑ 4 sub-routines created (all STL except Main)

TAGS DEFINED
  ☑ 30 controller-scope tags created
  ☑ All data types correct (BOOL/DINT/REAL)
  ☑ Default values set

I/O CONNECTION
  ☑ Main_Line_Water_Pulse connected to physical input
  ☑ Pulse signal verified with LED/multimeter

MAIN SCAN INTEGRATION
  ☑ Utilities.Main added to MainProgram scan
  ☑ System_Time_Reader called periodically

CALIBRATION
  ☑ PULSE_TO_LITER_SCALE calculated and entered
  ☑ Verified with test flow

TESTING
  ☑ Manual pulse test: 10 pulses → count = 10
  ☑ Conversion test: Liters = Pulses × Scale
  ☑ Rate calculation: L/hr = Liters / Hours
  ☑ Day boundary: Snapshot and reset working
  ☑ 24-hour run: <5% error vs actual

HMI INTEGRATION
  ☑ Daily usage display added
  ☑ Rate display added
  ☑ Manual reset buttons added
  ☑ All displays updating in real-time

DOCUMENTATION
  ☑ Calibration factor documented
  ☑ Test results recorded
  ☑ Operator manual reviewed
  ☑ Troubleshooting guide available
```

---

**If you complete all above steps, your system is ready for production!**

---

**Version:** 1.0  
**Created:** 2026-10-20  
**Status:** Complete - Ready to Follow
