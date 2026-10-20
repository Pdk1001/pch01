(* ═════════════════════════════════════════════════════════════════════════════ *)
(* PCH01 UTILITIES: WATER USAGE TRACKING PROGRAM                                  *)
(* Created: 2026-10-20                                                             *)
(* Purpose: Track daily, weekly, and monthly water consumption from MN02 meter    *)
(* Target: RSLogix 5000 (ControlLogix/CompactLogix)                              *)
(* ═════════════════════════════════════════════════════════════════════════════ *)

(* ═════════════════════════════════════════════════════════════════════════════ *)
(* PROGRAM: Utilities                                                             *)
(* ═════════════════════════════════════════════════════════════════════════════ *)

(* ═════════════════════════════════════════════════════════════════════════════ *)
(* SECTION 1: MAIN ROUTINE - Orchestrates all water tracking subsystems          *)
(* ═════════════════════════════════════════════════════════════════════════════ *)

(* ROUTINE NAME: Main *)
(* ROUTINE TYPE: Ladder *)
(* PURPOSE: Call sub-routines in sequence if meter enabled *)

MAIN_ROUTINE_LADDER:
{
  [XIC(Water_Meter_Enabled) JSR(Water_Pulse_Detection, 0)];
  [XIC(Water_Meter_Enabled) JSR(Water_Boundary_Rollover, 0)];
  [XIC(Water_Meter_Enabled) JSR(Water_Unit_Conversion, 0)];
}

(* ═════════════════════════════════════════════════════════════════════════════ *)
(* SECTION 2: ROUTINE 1 - Water_Pulse_Detection (STRUCTURED TEXT)               *)
(* ═════════════════════════════════════════════════════════════════════════════ *)

(* ROUTINE NAME: Water_Pulse_Detection *)
(* ROUTINE TYPE: Structured Text *)
(* PURPOSE: Detect rising edges on water meter pulse input and accumulate *)
(* CALLED FROM: Main routine (every scan) *)
(* TAGS MODIFIED: *)
(*   - Water_Daily_Increments: Set to 1 on pulse edge, 0 otherwise *)
(*   - Water_Last_State: Updated with current pulse state *)
(*   - Water_Raw_Pulse_Count: Incremented on each pulse *)
(*   - Water_Usage_Daily: Accumulated pulse count for current day *)

BEGIN_ROUTINE:

(* ───────────────────────────────────────────────────────────────────────── *)
(* RUNG 1: Edge Detection - Capture 0→1 transition of water meter pulse    *)
(* ───────────────────────────────────────────────────────────────────────── *)
(* Rising edge means: current state = 1 AND previous state = 0 *)
(* This ensures we count each pulse exactly once per cycle *)

IF (Main_Line_Water_Pulse AND NOT Water_Last_State) THEN
    (* Rising edge detected - increment flag set for this scan *)
    Water_Daily_Increments := 1;
ELSE
    (* No edge this scan - clear flag *)
    Water_Daily_Increments := 0;
END_IF;

(* Remember current state for next scan's edge detection *)
Water_Last_State := Main_Line_Water_Pulse;

(* ───────────────────────────────────────────────────────────────────────── *)
(* RUNG 2: Accumulate into raw pulse counter *)
(* ───────────────────────────────────────────────────────────────────────── *)
(* This is the absolute pulse counter - never resets, grows indefinitely *)
(* Useful for diagnostics and long-term analysis *)

IF Water_Daily_Increments = 1 THEN
    Water_Raw_Pulse_Count := Water_Raw_Pulse_Count + 1;
END_IF;

(* ───────────────────────────────────────────────────────────────────────── *)
(* RUNG 3: Accumulate into daily bucket *)
(* ───────────────────────────────────────────────────────────────────────── *)
(* Daily bucket is reset at midnight by Water_Boundary_Rollover routine *)
(* This holds total pulses for current calendar day *)

IF Water_Daily_Increments = 1 THEN
    Water_Usage_Daily := Water_Usage_Daily + 1;
END_IF;

END_ROUTINE:

(* ═════════════════════════════════════════════════════════════════════════════ *)
(* SECTION 3: ROUTINE 2 - Water_Boundary_Rollover (STRUCTURED TEXT)            *)
(* ═════════════════════════════════════════════════════════════════════════════ *)

(* ROUTINE NAME: Water_Boundary_Rollover *)
(* ROUTINE TYPE: Structured Text *)
(* PURPOSE: Monitor time boundaries and snapshot daily/weekly/monthly totals *)
(* CALLED FROM: Main routine (every scan) *)
(* TAGS MODIFIED: *)
(*   - Water_Usage_Daily_Last: Snapshot of yesterday's daily total *)
(*   - Water_Usage_Weekly_Last: Snapshot of last week's total *)
(*   - Water_Usage_Monthly_Last: Snapshot of last month's total *)
(*   - Water_Usage_Daily: Reset to 0 at day boundary *)
(*   - Water_Usage_Weekly: Reset to 0 at week boundary *)
(*   - Water_Usage_Monthly: Reset to 0 at month boundary *)
(*   - Last_Day_Snapshot: Updated when day boundary crossed *)
(*   - Last_Week_Snapshot: Updated when week boundary crossed *)
(*   - Last_Month_Snapshot: Updated when month boundary crossed *)

BEGIN_ROUTINE:

(* ───────────────────────────────────────────────────────────────────────── *)
(* RUNG 1: Read current time from system clock *)
(* ───────────────────────────────────────────────────────────────────────── *)
(* Update these tags from PLC system time or external time source *)
(* This must happen every scan to detect boundary crossings *)

(* NOTE: Implementation depends on PLC type: *)
(*   ControlLogix: Use GetLocalTime() or system clock tags *)
(*   CompactLogix: Use system_time conversion *)
(*   Generic: Can be written from HMI or external clock module *)

(* Placeholder - actual implementation varies by PLC *)
(* GetLocalTime(Current_Day_of_Month, Current_Week_of_Year, *)
(*              Current_Month, Elapsed_Hours_Today); *)

(* Alternative for ControlLogix using controller system time: *)
(* Requires accessing controller's internal clock and converting *)
(* Recommended: Create a separate routine to read system time *)

(* ───────────────────────────────────────────────────────────────────────── *)
(* RUNG 2: Day Boundary Detection *)
(* ───────────────────────────────────────────────────────────────────────── *)
(* Triggered when day of month changes (e.g., 15 → 16) *)
(* Action: Save daily total, add to weekly, reset daily *)

IF Current_Day_of_Month <> Last_Day_Snapshot THEN
    (* Day has changed *)
    
    (* Step 1: Snapshot current day's total to "yesterday" storage *)
    Water_Usage_Daily_Last := Water_Usage_Daily;
    
    (* Step 2: Add yesterday's total to this week's accumulator *)
    Water_Usage_Weekly := Water_Usage_Weekly + Water_Usage_Daily_Last;
    
    (* Step 3: Reset daily accumulator for new day *)
    Water_Usage_Daily := 0;
    
    (* Step 4: Remember this day number to detect next boundary *)
    Last_Day_Snapshot := Current_Day_of_Month;
END_IF;

(* ───────────────────────────────────────────────────────────────────────── *)
(* RUNG 3: Week Boundary Detection *)
(* ───────────────────────────────────────────────────────────────────────── *)
(* Triggered when week of year changes (e.g., week 10 → 11) *)
(* Action: Save weekly total, add to monthly, reset weekly *)

IF Current_Week_of_Year <> Last_Week_Snapshot THEN
    (* Week has changed *)
    
    (* Step 1: Snapshot this week's total to "last week" storage *)
    Water_Usage_Weekly_Last := Water_Usage_Weekly;
    
    (* Step 2: Add this week's total to this month's accumulator *)
    Water_Usage_Monthly := Water_Usage_Monthly + Water_Usage_Weekly_Last;
    
    (* Step 3: Reset weekly accumulator for new week *)
    Water_Usage_Weekly := 0;
    
    (* Step 4: Remember this week number to detect next boundary *)
    Last_Week_Snapshot := Current_Week_of_Year;
END_IF;

(* ───────────────────────────────────────────────────────────────────────── *)
(* RUNG 4: Month Boundary Detection *)
(* ───────────────────────────────────────────────────────────────────────── *)
(* Triggered when month changes (e.g., January → February) *)
(* Action: Save monthly total, reset monthly *)

IF Current_Month <> Last_Month_Snapshot THEN
    (* Month has changed *)
    
    (* Step 1: Snapshot this month's total to "last month" storage *)
    Water_Usage_Monthly_Last := Water_Usage_Monthly;
    
    (* Step 2: Reset monthly accumulator for new month *)
    Water_Usage_Monthly := 0;
    
    (* Step 3: Remember this month to detect next boundary *)
    Last_Month_Snapshot := Current_Month;
END_IF;

(* ───────────────────────────────────────────────────────────────────────── *)
(* RUNG 5: Manual Reset Controls *)
(* ───────────────────────────────────────────────────────────────────────── *)
(* Allow operators/maintenance to manually reset counters *)
(* Useful for maintenance windows or meter recalibration *)

IF Manual_Daily_Reset THEN
    (* Clear current day's accumulated usage *)
    Water_Usage_Daily := 0;
    Water_Usage_Daily_Last := 0;
    (* Auto-clear the reset command flag *)
    Manual_Daily_Reset := 0;
END_IF;

IF Manual_Weekly_Reset THEN
    (* Clear current week's accumulated usage *)
    Water_Usage_Weekly := 0;
    Water_Usage_Weekly_Last := 0;
    (* Auto-clear the reset command flag *)
    Manual_Weekly_Reset := 0;
END_IF;

IF Manual_Monthly_Reset THEN
    (* Clear current month's accumulated usage *)
    Water_Usage_Monthly := 0;
    Water_Usage_Monthly_Last := 0;
    (* Auto-clear the reset command flag *)
    Manual_Monthly_Reset := 0;
END_IF;

END_ROUTINE:

(* ═════════════════════════════════════════════════════════════════════════════ *)
(* SECTION 4: ROUTINE 3 - Water_Unit_Conversion (STRUCTURED TEXT)              *)
(* ═════════════════════════════════════════════════════════════════════════════ *)

(* ROUTINE NAME: Water_Unit_Conversion *)
(* ROUTINE TYPE: Structured Text *)
(* PURPOSE: Convert raw pulse counts to liters and calculate consumption rates *)
(* CALLED FROM: Main routine (every scan) *)
(* TAGS MODIFIED: *)
(*   - Water_Daily_Liters: Current day usage in liters *)
(*   - Water_Weekly_Liters: Current week usage in liters *)
(*   - Water_Monthly_Liters: Current month usage in liters *)
(*   - Water_Last_Day_Liters: Yesterday's total in liters *)
(*   - Water_Last_Week_Liters: Last week's total in liters *)
(*   - Water_Last_Month_Liters: Last month's total in liters *)
(*   - Water_Daily_Rate_LPH: Consumption rate in liters/hour *)

BEGIN_ROUTINE:

(* ───────────────────────────────────────────────────────────────────────── *)
(* RUNG 1: Convert daily pulse count to liters *)
(* ───────────────────────────────────────────────────────────────────────── *)
(* Formula: Liters = Pulse_Count × PULSE_TO_LITER_SCALE *)
(* Example: If meter is 1 pulse per liter, scale = 1.0 *)
(*          If meter is 2 pulses per liter, scale = 0.5 *)

Water_Daily_Liters := INT_TO_REAL(Water_Usage_Daily) * PULSE_TO_LITER_SCALE;

(* ───────────────────────────────────────────────────────────────────────── *)
(* RUNG 2: Convert weekly pulse count to liters *)
(* ───────────────────────────────────────────────────────────────────────── *)

Water_Weekly_Liters := INT_TO_REAL(Water_Usage_Weekly) * PULSE_TO_LITER_SCALE;

(* ───────────────────────────────────────────────────────────────────────── *)
(* RUNG 3: Convert monthly pulse count to liters *)
(* ───────────────────────────────────────────────────────────────────────── *)

Water_Monthly_Liters := INT_TO_REAL(Water_Usage_Monthly) * PULSE_TO_LITER_SCALE;

(* ───────────────────────────────────────────────────────────────────────── *)
(* RUNG 4: Convert yesterday's snapshot to liters *)
(* ───────────────────────────────────────────────────────────────────────── *)
(* Displays yesterday's total for comparison and trends *)

Water_Last_Day_Liters := INT_TO_REAL(Water_Usage_Daily_Last) * PULSE_TO_LITER_SCALE;

(* ───────────────────────────────────────────────────────────────────────── *)
(* RUNG 5: Convert last week's snapshot to liters *)
(* ───────────────────────────────────────────────────────────────────────── *)
(* Displays last week's total for comparison and trends *)

Water_Last_Week_Liters := INT_TO_REAL(Water_Usage_Weekly_Last) * PULSE_TO_LITER_SCALE;

(* ───────────────────────────────────────────────────────────────────────── *)
(* RUNG 6: Convert last month's snapshot to liters *)
(* ───────────────────────────────────────────────────────────────────────── *)
(* Displays last month's total for comparison and trends *)

Water_Last_Month_Liters := INT_TO_REAL(Water_Usage_Monthly_Last) * PULSE_TO_LITER_SCALE;

(* ───────────────────────────────────────────────────────────────────────── *)
(* RUNG 7: Calculate real-time consumption rate (Liters Per Hour) *)
(* ───────────────────────────────────────────────────────────────────────── *)
(* Only calculate if we have time elapsed today > 0 *)
(* Avoid divide-by-zero at midnight when hours = 0 *)
(* Gives operators insight into current usage patterns *)

IF Elapsed_Hours_Today > 0 THEN
    Water_Daily_Rate_LPH := Water_Daily_Liters / INT_TO_REAL(Elapsed_Hours_Today);
ELSE
    (* No time has passed yet today - rate is zero *)
    Water_Daily_Rate_LPH := 0.0;
END_IF;

END_ROUTINE:

(* ═════════════════════════════════════════════════════════════════════════════ *)
(* SECTION 5: SYSTEM TIME READER ROUTINE (STRUCTURED TEXT)                     *)
(* ═════════════════════════════════════════════════════════════════════════════ *)

(* ROUTINE NAME: System_Time_Reader *)
(* ROUTINE TYPE: Structured Text *)
(* PURPOSE: Read system clock and extract day/week/month/hour values *)
(* CALLED FROM: Main routine (recommend once per second, not every scan) *)
(* TAGS MODIFIED: *)
(*   - Current_Day_of_Month *)
(*   - Current_Week_of_Year *)
(*   - Current_Month *)
(*   - Elapsed_Hours_Today *)

(* NOTE: This implementation is for ControlLogix/CompactLogix *)
(* Syntax may vary depending on your controller type *)

BEGIN_ROUTINE:

(* ───────────────────────────────────────────────────────────────────────── *)
(* Option A: ControlLogix with GetLocalTime instruction *)
(* ───────────────────────────────────────────────────────────────────────── *)

VAR
    Sys_DateTime        : DATE_TIME;
    Temp_Day            : INT;
    Temp_Month          : INT;
    Temp_Hour           : INT;
    Temp_Day_of_Year    : INT;
END_VAR;

(* Read system date/time *)
Sys_DateTime := GetLocalTime();

(* Extract day of month (1-31) *)
Temp_Day := EXTRACT(Sys_DateTime, DAY);
Current_Day_of_Month := Temp_Day;

(* Extract month (1-12) *)
Temp_Month := EXTRACT(Sys_DateTime, MONTH);
Current_Month := Temp_Month;

(* Extract hour of day (0-23) *)
Temp_Hour := EXTRACT(Sys_DateTime, HOUR);
Elapsed_Hours_Today := Temp_Hour;

(* Calculate week of year (1-53) *)
(* Formula: (DayOfYear - 1) / 7 + 1 *)
Temp_Day_of_Year := EXTRACT(Sys_DateTime, DAYOFYEAR);
Current_Week_of_Year := (Temp_Day_of_Year - 1) / 7 + 1;

(* Alternative Option B: If using system tags from controller *)
(* Copy from controller's internal system time tags *)
(* This varies by controller model - consult your controller's manual *)

(* Alternative Option C: Receive time from HMI or external clock *)
(* If PLC doesn't have internal clock, read from Ethernet/IP gateway *)
(* or allow HMI to write these tags periodically *)

END_ROUTINE:

(* ═════════════════════════════════════════════════════════════════════════════ *)
(* SECTION 6: CONTROLLER-SCOPE TAGS - Copy these tag definitions into your PLC  *)
(* ═════════════════════════════════════════════════════════════════════════════ *)

(* TABLE 1: Pulse Input Tags (Connect to physical I/O) *)
(*
Name                        Type    Radix    Description
─────────────────────────────────────────────────────────────
Main_Line_Water_Pulse       BOOL    Binary   Primary water meter pulse input
BackUp_Gravy_Pulse         BOOL    Binary   Secondary gravy tank pulse input
*)

(* TABLE 2: Real-Time Accumulator Tags *)
(*
Name                        Type    Radix     Description
─────────────────────────────────────────────────────────────
Water_Raw_Pulse_Count       DINT    Decimal   Cumulative raw pulses (never reset)
Water_Last_State            BOOL    Binary    Previous scan's pulse state
Water_Daily_Increments      DINT    Decimal   Pulses added this scan
*)

(* TABLE 3: Daily/Weekly/Monthly Buckets *)
(*
Name                        Type    Radix     Default Description
─────────────────────────────────────────────────────────────
Water_Usage_Daily           DINT    Decimal   0       Pulses today (resets at midnight)
Water_Usage_Weekly          DINT    Decimal   0       Pulses this week (resets Sunday)
Water_Usage_Monthly         DINT    Decimal   0       Pulses this month (resets 1st)
Water_Usage_Daily_Last      DINT    Decimal   0       Yesterday's snapshot
Water_Usage_Weekly_Last     DINT    Decimal   0       Last week's snapshot
Water_Usage_Monthly_Last    DINT    Decimal   0       Last month's snapshot
*)

(* TABLE 4: Time Tracking Tags *)
(*
Name                        Type    Radix     Description
─────────────────────────────────────────────────────────────
Current_Day_of_Month        INT     Decimal   System clock: 1-31
Current_Week_of_Year        INT     Decimal   System clock: 1-53
Current_Month               INT     Decimal   System clock: 1-12
Last_Day_Snapshot           INT     Decimal   Day when last snapshot taken
Last_Week_Snapshot          INT     Decimal   Week when last snapshot taken
Last_Month_Snapshot         INT     Decimal   Month when last snapshot taken
Elapsed_Hours_Today         INT     Decimal   Hours since midnight: 0-23
*)

(* TABLE 5: Display Output Tags *)
(*
Name                        Type    Radix     Description
─────────────────────────────────────────────────────────────
Water_Daily_Liters          REAL    Float     Current day usage in liters
Water_Weekly_Liters         REAL    Float     Current week usage in liters
Water_Monthly_Liters        REAL    Float     Current month usage in liters
Water_Daily_Rate_LPH        REAL    Float     Consumption rate (liters/hour)
Water_Last_Day_Liters       REAL    Float     Yesterday's usage in liters
Water_Last_Week_Liters      REAL    Float     Last week's usage in liters
Water_Last_Month_Liters     REAL    Float     Last month's usage in liters
*)

(* TABLE 6: Configuration Tags *)
(*
Name                        Type    Radix     Default Description
─────────────────────────────────────────────────────────────
PULSE_TO_LITER_SCALE        REAL    Float     1.0     Meter calibration factor
Water_Meter_Enabled         BOOL    Binary    1       Enable/disable tracking
Manual_Daily_Reset          BOOL    Binary    0       Trigger manual daily reset
Manual_Weekly_Reset         BOOL    Binary    0       Trigger manual weekly reset
Manual_Monthly_Reset        BOOL    Binary    0       Trigger manual monthly reset
*)

(* ═════════════════════════════════════════════════════════════════════════════ *)
(* SECTION 7: EXAMPLE LADDER LOGIC - Periodic Time Update                       *)
(* ═════════════════════════════════════════════════════════════════════════════ *)

(* RECOMMENDATION: Call System_Time_Reader every 1 second, not every scan *)
(* Use a timer to prevent excessive processing *)

(* This can be in a separate routine or integrated into Main *)
(* Example logic (Ladder):
    [TON(Update_Time_Timer, EN, PT:1000, ACC) OTE(Update_Time_Pulse)];
    [XIC(Update_Time_Pulse) JSR(System_Time_Reader, 0)];
*)

(* ═════════════════════════════════════════════════════════════════════════════ *)
(* SECTION 8: INSTALLATION & IMPORT INSTRUCTIONS                                *)
(* ═════════════════════════════════════════════════════════════════════════════ *)

(*

STEP-BY-STEP SETUP IN RSLOGIX 5000:

1. CREATE PROGRAM
   - Right-click [Programs] in project tree
   - Select "New Program" → Name: "Utilities" → Type: "Standard"

2. CREATE TAGS
   - Expand [Controller Tags]
   - Create all tags from TABLE 1-6 above
   - Data Type: BOOL for binary, DINT for integers, REAL for floats
   - Radix: Choose based on type

3. CREATE MAIN ROUTINE (Ladder)
   - Right-click Utilities program → New Routine
   - Name: "Main" → Type: "Ladder"
   - Add three rungs with JSR (Jump To Sub-Routine) instructions:
     * RUNG 1: [XIC(Water_Meter_Enabled) JSR(Water_Pulse_Detection, 0)];
     * RUNG 2: [XIC(Water_Meter_Enabled) JSR(Water_Boundary_Rollover, 0)];
     * RUNG 3: [XIC(Water_Meter_Enabled) JSR(Water_Unit_Conversion, 0)];

4. CREATE SUB-ROUTINES (Structured Text)
   - New Routine → Name: "Water_Pulse_Detection" → Type: "Structured Text"
     Copy SECTION 2 code into this routine
   
   - New Routine → Name: "Water_Boundary_Rollover" → Type: "Structured Text"
     Copy SECTION 3 code into this routine
   
   - New Routine → Name: "Water_Unit_Conversion" → Type: "Structured Text"
     Copy SECTION 4 code into this routine
   
   - New Routine → Name: "System_Time_Reader" → Type: "Structured Text"
     Copy SECTION 5 code into this routine

5. ADD TO MAIN SCAN
   - Open [MainProgram] or your main scan routine
   - Add rung: [JSR(Utilities.Main, 0)];
   - OR: Call Utilities.System_Time_Reader periodically (every 1 second)

6. CONFIGURE PULSE INPUT
   - In your I/O module configuration, assign:
     * Main_Line_Water_Pulse → Physical digital input card/module
     * Set input module for fast pulse counting if available
   
7. SET CALIBRATION CONSTANT
   - Modify PULSE_TO_LITER_SCALE based on meter specs
   - See SECTION 9 below for calibration procedure

8. CONFIGURE HMI
   - Add numeric displays/trends for:
     * Water_Daily_Liters, Water_Weekly_Liters, Water_Monthly_Liters
     * Water_Daily_Rate_LPH (consumption rate)
   - Add comparison/alarm logic if desired

9. DOWNLOAD & TEST
   - Download program to controller
   - Monitor tags in RSLogix real-time watch window
   - Trigger test pulse (or run actual meter)
   - Verify counts increment correctly

*)

(* ═════════════════════════════════════════════════════════════════════════════ *)
(* SECTION 9: METER CALIBRATION PROCEDURE                                        *)
(* ═════════════════════════════════════════════════════════════════════════════ *)

(*

CALIBRATION STEPS:

1. OBTAIN METER SPECIFICATIONS
   - Consult meter datasheet or nameplate
   - Find: "Pulses per Liter" or "Pulses per Gallon"
   - Example: If meter outputs "1 pulse per liter", then:
     * PULSE_TO_LITER_SCALE = 1.0

2. ALTERNATIVE: FIELD CALIBRATION (if specs unavailable)
   - Measure a known volume of water through the meter
   - Use: 100-liter container or calibrated tank
   - Record pulse count while filling
   - Example: If 200 pulses = 100 liters:
     * Pulses per liter = 200 / 100 = 2 pulses/liter
     * PULSE_TO_LITER_SCALE = 1.0 / 2.0 = 0.5

3. UPDATE CONSTANT
   - Modify PULSE_TO_LITER_SCALE tag value in RSLogix
   - Example values:
     * 1.0 = 1 pulse per liter
     * 0.5 = 2 pulses per liter
     * 2.0 = 0.5 pulses per liter (half pulse per liter)

4. VERIFY WITH TEST FLOW
   - Run water through meter for 60 seconds
   - Measure actual water volume collected
   - Calculate liters from pulse count:
     * Calculated = Water_Raw_Pulse_Count × PULSE_TO_LITER_SCALE
   - Compare to measured volume
   - Adjust PULSE_TO_LITER_SCALE if necessary

5. DOCUMENTATION
   - Record calibration date and factor
   - Keep calibration certificate/report
   - Recommended: Re-calibrate annually

*)

(* ═════════════════════════════════════════════════════════════════════════════ *)
(* END OF PROGRAM *)
(* ═════════════════════════════════════════════════════════════════════════════ *)
