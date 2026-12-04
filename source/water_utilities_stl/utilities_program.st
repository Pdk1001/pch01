(* ═══════════════════════════════════════════════════════════════════════════════ *)
(* FILE: utilities_program.st                                                      *)
(* PROGRAM: Water Utilities STL Implementation                                    *)
(* PURPOSE: Track water consumption by day/week/month with pulse counting          *)
(* CONTROLLER: Allen-Bradley CompactLogix / ControlLogix                           *)
(* CREATED: 2026-10-20                                                             *)
(* STATUS: Production Ready                                                        *)
(* ═══════════════════════════════════════════════════════════════════════════════ *)

(* ═══════════════════════════════════════════════════════════════════════════════ *)
(* SECTION 1: ROUTINE - Water_Pulse_Detection                                     *)
(* PURPOSE: Edge-detect water meter pulses and accumulate counts                  *)
(* ═══════════════════════════════════════════════════════════════════════════════ *)

(* Detect rising edge of water pulse *)
(* Captures transition from 0→1 to count each pulse once *)
IF (Main_Line_Water_Pulse AND NOT Water_Last_State) THEN
    (* Rising edge detected *)
    Water_Daily_Increments := 1;
ELSE
    Water_Daily_Increments := 0;
END_IF;

(* Update state for next scan *)
Water_Last_State := Main_Line_Water_Pulse;

(* Increment raw counter on pulse *)
IF Water_Daily_Increments = 1 THEN
    Water_Raw_Pulse_Count := Water_Raw_Pulse_Count + 1;
END_IF;

(* Accumulate pulses into current daily bucket *)
IF Water_Daily_Increments = 1 THEN
    Water_Usage_Daily := Water_Usage_Daily + 1;
END_IF;

(* Optional: Also accumulate backup meter *)
(* Uncomment if using backup gravy tank meter *)
(*
IF (BackUp_Gravy_Pulse AND NOT BackUp_Gravy_Last_State) THEN
    BackUp_Usage_Daily := BackUp_Usage_Daily + 1;
END_IF;
BackUp_Gravy_Last_State := BackUp_Gravy_Pulse;
*)


(* ═══════════════════════════════════════════════════════════════════════════════ *)
(* SECTION 2: ROUTINE - Water_Boundary_Rollover                                   *)
(* PURPOSE: Detect time boundaries and snapshot accumulators                      *)
(* DEPENDENCY: AOI_DateTimeNow backing tag + Date_Time_Structure InOut tag       *)
(* Logix ST does not accept named arguments (=>). Call is positional.            *)
(* Water_DateTimeNow        : AOI_DateTimeNow      (instruction backing tag)     *)
(* Water_Current_DateTime   : Date_Time_Structure  (Ref_Out InOut argument)      *)
(* Members used: .Day (1-31), .Month (1-12)                                       *)
(* ═══════════════════════════════════════════════════════════════════════════════ *)

(* Call AOI to get current date/time from PLC WallClockTime *)
AOI_DateTimeNow(Water_DateTimeNow, Water_Current_DateTime);

(* RUNG 1: Detect day boundary change (Date_Time_Structure.Day) *)
IF Water_Current_DateTime.Day <> Last_Day_Snapshot THEN
    (* Day has changed - take snapshot *)
    
    (* Snapshot today's usage as yesterday's *)
    Water_Usage_Daily_Last := Water_Usage_Daily;
    
    (* Add yesterday's usage to weekly accumulator *)
    Water_Usage_Weekly := Water_Usage_Weekly + Water_Usage_Daily_Last;
    
    (* Reset daily accumulator for new day *)
    Water_Usage_Daily := 0;
    
    (* Update snapshot tracker *)
    Last_Day_Snapshot := Water_Current_DateTime.Day;
END_IF;

(* RUNG 2: Detect month boundary change (Date_Time_Structure.Month) *)
IF Water_Current_DateTime.Month <> Last_Month_Snapshot THEN
    (* Month has changed - take snapshot *)
    
    (* Snapshot this week as last week (cascade to month) *)
    Water_Usage_Weekly_Last := Water_Usage_Weekly;
    
    (* Add this week to monthly accumulator *)
    Water_Usage_Monthly := Water_Usage_Monthly + Water_Usage_Weekly_Last;
    
    (* Reset weekly accumulator *)
    Water_Usage_Weekly := 0;
    
    (* Update snapshot tracker *)
    Last_Month_Snapshot := Water_Current_DateTime.Month;
    
    (* Also reset week tracker on month boundary *)
    Last_Week_Snapshot := Water_Current_DateTime.Day;
END_IF;

(* RUNG 3: Detect end-of-month rollover (Date_Time_Structure.Month) *)
IF Water_Current_DateTime.Month <> Last_Month_Snapshot THEN
    (* Month has changed - take snapshot *)
    
    (* Snapshot this month as last month *)
    Water_Usage_Monthly_Last := Water_Usage_Monthly;
    
    (* Reset monthly accumulator *)
    Water_Usage_Monthly := 0;
    
    (* Update snapshot tracker *)
    Last_Month_Snapshot := Water_Current_DateTime.Month;
END_IF;

(* RUNG 4: Manual reset controls (for maintenance/testing) *)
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


(* ═══════════════════════════════════════════════════════════════════════════════ *)
(* SECTION 3: ROUTINE - Water_Unit_Conversion                                     *)
(* PURPOSE: Convert pulse counts to liters/gallons for display                    *)
(* ═══════════════════════════════════════════════════════════════════════════════ *)

(* Logix ST does not allow INT_TO_REAL inside an expression. *)
(* A DINT multiplied or divided by a REAL is converted automatically. *)

(* Convert daily usage to liters *)
Water_Daily_Liters := Water_Usage_Daily * PULSE_TO_LITER_SCALE;

(* Convert weekly usage to liters *)
Water_Weekly_Liters := Water_Usage_Weekly * PULSE_TO_LITER_SCALE;

(* Convert monthly usage to liters *)
Water_Monthly_Liters := Water_Usage_Monthly * PULSE_TO_LITER_SCALE;

(* Convert yesterday's snapshot to liters *)
Water_Last_Day_Liters := Water_Usage_Daily_Last * PULSE_TO_LITER_SCALE;

(* Convert last week's snapshot to liters *)
Water_Last_Week_Liters := Water_Usage_Weekly_Last * PULSE_TO_LITER_SCALE;

(* Convert last month's snapshot to liters *)
Water_Last_Month_Liters := Water_Usage_Monthly_Last * PULSE_TO_LITER_SCALE;

(* Calculate consumption rate (liters per hour) *)
(* Only calculate if we have elapsed time > 0 *)
IF Elapsed_Hours_Today > 0 THEN
    Water_Daily_Rate_LPH := Water_Daily_Liters / Elapsed_Hours_Today;
ELSE
    Water_Daily_Rate_LPH := 0.0;
END_IF;


(* ═══════════════════════════════════════════════════════════════════════════════ *)
(* END OF WATER UTILITIES STL PROGRAM                                             *)
(* ═══════════════════════════════════════════════════════════════════════════════ *)
