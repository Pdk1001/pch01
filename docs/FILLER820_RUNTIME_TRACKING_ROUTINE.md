# Filler 820 Runtime Tracking Routine
**Purpose:** Add shift-based running/stopped time accumulators to Filler 820 PLC  
**Type:** New routine to add to SEQ_F820 or MainProgram  
**Platform:** ControlLogix (CompactLogix 5370)  
**Language:** Structured Text (IEC 61131-3)  
**Status:** Ready to implement  
**Critical Detail:** Uses **retentive DINT accumulators** (not standard timers) to survive power loss ✅

---

## Overview

This routine adds **retentive DINT accumulators** to track Filler 820 running and stopped time, mirroring the functionality already present on VP1/VP2 machines. **Retentive tags persist their values across power loss, routine stops, and software restarts** — solving the mid-shift restart data loss problem.

```
F820_DS_Running_Accum   → Day Shift (07:00-19:00) running time in milliseconds (RETENTIVE)
F820_DS_Stopped_Accum   → Day Shift stopped time in milliseconds (RETENTIVE)
F820_NS_Running_Accum   → Night Shift (19:00-07:00) running time in milliseconds (RETENTIVE)
F820_NS_Stopped_Accum   → Night Shift stopped time in milliseconds (RETENTIVE)
```

### Benefits

✅ **Eliminates monitor restart data loss** — PLC maintains truth, not software  
✅ **Consistent with VP1/VP2** — Same architecture across all machines  
✅ **Persists across power failures** — Stored in PLC battery-backed RAM  
✅ **Shift reset automation** — No manual configuration needed  
✅ **Production visibility** — Real-time metrics even if monitor crashes  

---

## Implementation Steps

### Step 1: Add Tag Definitions to Controller

In **RSLogix 5000**, add these tags to the Filler_820 controller. **Mark the DINT accumulators as RETENTIVE** so they persist across power loss:

```
TAG Name                      Data Type     Scope    Retentive   Description
──────────────────────────────────────────────────────────────────────────────
F820_DS_Running_Accum         DINT          Global   YES ✓       Day Shift running ms (persists)
F820_DS_Stopped_Accum         DINT          Global   YES ✓       Day Shift stopped ms (persists)
F820_NS_Running_Accum         DINT          Global   YES ✓       Night Shift running ms (persists)
F820_NS_Stopped_Accum         DINT          Global   YES ✓       Night Shift stopped ms (persists)
F820_DS_Running_Timer         TIMER         Global   NO          Working timer (resets each cycle)
F820_DS_Stopped_Timer         TIMER         Global   NO          Working timer (resets each cycle)
F820_NS_Running_Timer         TIMER         Global   NO          Working timer (resets each cycle)
F820_NS_Stopped_Timer         TIMER         Global   NO          Working timer (resets each cycle)
F820_DS_Running_LastACC       DINT          Global   NO          Previous ACC value (delta calc)
F820_DS_Stopped_LastACC       DINT          Global   NO          Previous ACC value (delta calc)
F820_NS_Running_LastACC       DINT          Global   NO          Previous ACC value (delta calc)
F820_NS_Stopped_LastACC       DINT          Global   NO          Previous ACC value (delta calc)
F820_LastRunState             BOOL          Global   NO          Tracks shift flag state change
F820_ShiftChangeDetected      BOOL          Global   NO          Flag when shift boundary crossed
DayShift_Flag                 BOOL          Global   NO          Set by Ladder Logic RUNG 1 (07:00-18:59)
NightShift_Flag               BOOL          Global   NO          Set by Ladder Logic RUNG 2 (19:00-06:59)
SystemTimes                   DINT[8]       Global   NO          Array populated by Ladder Logic GSV
CurrentHour                   INT           Global   NO          Hour value (for reset timing)
CurrentMinute                 INT           Global   NO          Minute value (for reset timing)
```

**Import via CSV (mark retentive in attributes):**
```csv
TYPE,SCOPE,NAME,DESCRIPTION,DATATYPE,ATTRIBUTES
TAG,,F820_DS_Running_Accum,"Day Shift running time accumulator (RETENTIVE)","DINT","(Constant := false, ExternalAccess := Read/Write, Retentive := true)"
TAG,,F820_DS_Stopped_Accum,"Day Shift stopped time accumulator (RETENTIVE)","DINT","(Constant := false, ExternalAccess := Read/Write, Retentive := true)"
TAG,,F820_NS_Running_Accum,"Night Shift running time accumulator (RETENTIVE)","DINT","(Constant := false, ExternalAccess := Read/Write, Retentive := true)"
TAG,,F820_NS_Stopped_Accum,"Night Shift stopped time accumulator (RETENTIVE)","DINT","(Constant := false, ExternalAccess := Read/Write, Retentive := true)"
TAG,,F820_DS_Running_Timer,"Day Shift running working timer","TIMER","(Constant := false, ExternalAccess := Read/Write)"
TAG,,F820_DS_Stopped_Timer,"Day Shift stopped working timer","TIMER","(Constant := false, ExternalAccess := Read/Write)"
TAG,,F820_NS_Running_Timer,"Night Shift running working timer","TIMER","(Constant := false, ExternalAccess := Read/Write)"
TAG,,F820_NS_Stopped_Timer,"Night Shift stopped working timer","TIMER","(Constant := false, ExternalAccess := Read/Write)"
TAG,,F820_DS_Running_LastACC,"Previous DS running ACC for delta","DINT","(Constant := false, ExternalAccess := Read/Write)"
TAG,,F820_DS_Stopped_LastACC,"Previous DS stopped ACC for delta","DINT","(Constant := false, ExternalAccess := Read/Write)"
TAG,,F820_NS_Running_LastACC,"Previous NS running ACC for delta","DINT","(Constant := false, ExternalAccess := Read/Write)"
TAG,,F820_NS_Stopped_LastACC,"Previous NS stopped ACC for delta","DINT","(Constant := false, ExternalAccess := Read/Write)"
TAG,,F820_LastRunState,"Tracks previous shift flag state for edge detection","BOOL","(Constant := false, ExternalAccess := Read/Write)"
TAG,,F820_ShiftChangeDetected,"Flag set when shift boundary crossed","BOOL","(Constant := false, ExternalAccess := Read/Write)"
TAG,,DayShift_Flag,"Set by Ladder Logic when Day Shift active (07:00-18:59)","BOOL","(Constant := false, ExternalAccess := Read/Write)"
TAG,,NightShift_Flag,"Set by Ladder Logic when Night Shift active (19:00-06:59)","BOOL","(Constant := false, ExternalAccess := Read/Write)"
TAG,,SystemTimes,"Array populated by Ladder Logic GSV instruction","DINT[8]","(Constant := false, ExternalAccess := Read/Write)"
TAG,,CurrentHour,"Hour value extracted from SystemTimes[3]","INT","(Constant := false, ExternalAccess := Read/Write)"
TAG,,CurrentMinute,"Minute value extracted from SystemTimes[4]","INT","(Constant := false, ExternalAccess := Read/Write)"
```

---

### Step 2: Add Routine to SEQ_F820 or MainProgram

Create a new routine named **`F820_Runtime_Accumulators`** with this Structured Text code:

**Note on System Time:** This routine uses the **GSV (Get System Value) instruction** to retrieve the system date/time into a DINT array using **WallClockTime class**. The array indices are:
- `SystemTimes[0]` = Year
- `SystemTimes[1]` = Month (1-12)
- `SystemTimes[2]` = Day of Month (1-31)
- `SystemTimes[3]` = Hour (0-23) ← **Used for shift detection**
- `SystemTimes[4]` = Minute (0-59) ← **Used for shift reset timing**
- `SystemTimes[5]` = Second
- `SystemTimes[6]` = Day of Week (0=Sunday)
- `SystemTimes[7]` = Milliseconds

**Integration with Ladder Logic:**
Your Ladder Logic handles:
- **RUNG 0:** Populates SystemTimes[] via GSV instruction every scan
- **RUNG 1:** Sets DayShift_Flag (07:00-18:59) or NightShift_Flag (19:00-06:59)
- **RUNG 2:** Detects shift change using flag state
- **RUNG 3-4:** Resets timers at shift boundaries
- **RUNG 5-8:** Accumulates running/stopped times via TON instructions

The Structured Text routine **reads** these flags and performs the accumulation logic.

```structured_text
(* ============================================================================
   Filler 820 Runtime Tracking Routine (with Retentive Accumulators)
   Purpose: Accumulate running/stopped time for Day and Night shifts
           using retentive DINT tags that persist across power loss
   Author:  PCH01 Team
   Date:    2026-10-05
   
   NOTE: This routine is PAIRED with Ladder Logic (RUNG 0) that runs the GSV 
   instruction. The Ladder Logic populates SystemTimes[8] array with current 
   system time every scan. This ST routine uses those values.
   Do NOT add a VAR section in RSLogix - all tags are global controller-level.
   ============================================================================ *)


(* ────────────────────────────────────────────────────────────────────────────
   GLOBAL TAGS USED (Do NOT declare VAR section):
   All the following tags are created at the controller level in Step 1.
   
   RETENTIVE tags (survive power loss — MUST be marked Retentive=true):
   - F820_DS_Running_Accum (DINT, RETENTIVE)   ← Source of truth for running time
   - F820_DS_Stopped_Accum (DINT, RETENTIVE)   ← Source of truth for stopped time
   - F820_NS_Running_Accum (DINT, RETENTIVE)   ← Source of truth for running time
   - F820_NS_Stopped_Accum (DINT, RETENTIVE)   ← Source of truth for stopped time
   
   NON-RETENTIVE tags (reset to 0 on power loss — OK, these are working registers):
   - SystemTimes (DINT[8])       — Populated by Ladder Logic RUNG 0 (GSV instruction)
   - CurrentHour (INT)           — Extracted hour from SystemTimes[3]
   - CurrentMinute (INT)         — Extracted minute from SystemTimes[4]
   - DayShift_Flag (BOOL)        — Set by Ladder Logic when Day Shift active (RUNG 1)
   - NightShift_Flag (BOOL)      — Set by Ladder Logic when Night Shift active (RUNG 2)
   - IsRunning (BOOL)            — State from SEQ_Filler820.ST_RUN
   - DeltaRunning (DINT)         — Delta calculation for running time (working var)
   - DeltaStopped (DINT)         — Delta calculation for stopped time (working var)
   - F820_DS_Running_Timer (TIMER)         — Working timer, resets on power loss (OK)
   - F820_DS_Stopped_Timer (TIMER)         — Working timer, resets on power loss (OK)
   - F820_NS_Running_Timer (TIMER)         — Working timer, resets on power loss (OK)
   - F820_NS_Stopped_Timer (TIMER)         — Working timer, resets on power loss (OK)
   - F820_DS_Running_LastACC (DINT)        — Helper for delta calc, resets on power loss (OK)
   - F820_DS_Stopped_LastACC (DINT)        — Helper for delta calc, resets on power loss (OK)
   - F820_NS_Running_LastACC (DINT)        — Helper for delta calc, resets on power loss (OK)
   - F820_NS_Stopped_LastACC (DINT)        — Helper for delta calc, resets on power loss (OK)
   - F820_LastRunState (DINT)              — Three-state: 0=None, 1=Day, 2=Night (resets on power loss OK)
   - F820_ShiftChangeDetected (BOOL)       — Edge detection, resets on power loss (OK)
   ──────────────────────────────────────────────────────────────────────────── *)

(* ────────────────────────────────────────────────────────────────────────────
   SECTION 1: Extract time values and shift info from Ladder Logic
   ──────────────────────────────────────────────────────────────────────────── *)
(* VAR declarations commented out - all tags are created as global controller tags
   VAR
       SystemTimes: DINT[8];  (* Populated by Ladder Logic GSV *)
       CurrentHour: INT;
       CurrentMinute: INT;
       IsRunning: BOOL;
       DeltaRunning: DINT;
       DeltaStopped: DINT;
   END_VAR
*)

(* NOTE: Shift detection is handled by Ladder Logic:
   - DayShift_Flag and NightShift_Flag are set by RUNG 1-2 based on SystemTimes
   - SystemTimes[8] array is continuously updated by Ladder Logic RUNG 0 (GSV)
   - We simply use these flags here for accumulator reset logic
*)

(* Extract hour and minute from array (populated by Ladder Logic GSV) *)
CurrentHour := SystemTimes[3];   (* Hour (0-23) *)
CurrentMinute := SystemTimes[4]; (* Minute (0-59) *)

(* Get running state from sequence *)
IsRunning := SEQ_Filler820.ST_RUN;

(* ────────────────────────────────────────────────────────────────────────────
   SECTION 2: Accumulate final delta BEFORE shift boundary reset
   NOTE: This happens in the same scan BEFORE we reset the timer!
         Ensures that any residual accumulated value is transferred to the
         DINT accumulator before the timer is cleared to 0.
   ──────────────────────────────────────────────────────────────────────────── *)

(* === TRANSITION TO DAY SHIFT: Transfer final delta BEFORE reset === *)
(* Triggered when DayShift_Flag transitions from FALSE → TRUE (Night→Day) *)
IF DayShift_Flag AND F820_LastRunState <> 1 THEN
    (* Last chance to capture NIGHT shift running time delta before reset *)
    IF F820_NS_Running_Timer.ACC > F820_NS_Running_LastACC THEN
        DeltaRunning := F820_NS_Running_Timer.ACC - F820_NS_Running_LastACC;
        F820_NS_Running_Accum := F820_NS_Running_Accum + DeltaRunning;
        F820_NS_Running_LastACC := 0;  (* Clear for reset *)
    END_IF;
    
    (* Last chance to capture NIGHT shift stopped time delta before reset *)
    IF F820_NS_Stopped_Timer.ACC > F820_NS_Stopped_LastACC THEN
        DeltaStopped := F820_NS_Stopped_Timer.ACC - F820_NS_Stopped_LastACC;
        F820_NS_Stopped_Accum := F820_NS_Stopped_Accum + DeltaStopped;
        F820_NS_Stopped_LastACC := 0;  (* Clear for reset *)
    END_IF;
END_IF;

(* === TRANSITION TO NIGHT SHIFT: Transfer final delta BEFORE reset === *)
(* Triggered when NightShift_Flag transitions from FALSE → TRUE (Day→Night) *)
IF NightShift_Flag AND F820_LastRunState <> 2 THEN
    (* Last chance to capture DAY shift running time delta before reset *)
    IF F820_DS_Running_Timer.ACC > F820_DS_Running_LastACC THEN
        DeltaRunning := F820_DS_Running_Timer.ACC - F820_DS_Running_LastACC;
        F820_DS_Running_Accum := F820_DS_Running_Accum + DeltaRunning;
        F820_DS_Running_LastACC := 0;  (* Clear for reset *)
    END_IF;
    
    (* Last chance to capture DAY shift stopped time delta before reset *)
    IF F820_DS_Stopped_Timer.ACC > F820_DS_Stopped_LastACC THEN
        DeltaStopped := F820_DS_Stopped_Timer.ACC - F820_DS_Stopped_LastACC;
        F820_DS_Stopped_Accum := F820_DS_Stopped_Accum + DeltaStopped;
        F820_DS_Stopped_LastACC := 0;  (* Clear for reset *)
    END_IF;
END_IF;

(* ────────────────────────────────────────────────────────────────────────────
   SECTION 3: Reset timers AFTER final delta transfer
   All accumulated deltas are now in the DINT accumulators.
   Now reset the working timers for fresh shift accounting.
   ──────────────────────────────────────────────────────────────────────────── *)

(* === RESET NIGHT SHIFT (at Day→Night transition) === *)
(* Triggered when NightShift_Flag transitions from FALSE → TRUE *)
IF NightShift_Flag AND F820_LastRunState <> 2 THEN
    (* Night shift began - clear Day Shift accumulators & timers for fresh count next day *)
    F820_DS_Running_Accum := 0;
    F820_DS_Stopped_Accum := 0;
    F820_DS_Running_Timer.PRE := 43200000;  (* Reset preset *)
    F820_DS_Running_Timer.ACC := 0;         (* Reset accumulated value *)
    F820_DS_Stopped_Timer.PRE := 43200000;  (* Reset preset *)
    F820_DS_Stopped_Timer.ACC := 0;         (* Reset accumulated value *)
    (* LastACC already cleared in SECTION 2 *)
END_IF;

(* === RESET DAY SHIFT (at Night→Day transition) === *)
(* Triggered when DayShift_Flag transitions from FALSE → TRUE *)
IF DayShift_Flag AND F820_LastRunState <> 1 THEN
    (* Day shift began - clear Night Shift accumulators & timers for fresh count next night *)
    F820_NS_Running_Accum := 0;
    F820_NS_Stopped_Accum := 0;
    F820_NS_Running_Timer.PRE := 43200000;  (* Reset preset *)
    F820_NS_Running_Timer.ACC := 0;         (* Reset accumulated value *)
    F820_NS_Stopped_Timer.PRE := 43200000;  (* Reset preset *)
    F820_NS_Stopped_Timer.ACC := 0;         (* Reset accumulated value *)
    (* LastACC already cleared in SECTION 2 *)
END_IF;
(* ────────────────────────────────────────────────────────────────────────────
   SECTION 4: Continuous accumulation during normal operation
   NOTE: Only accumulates while shift is active. Delta transfer happens here.
         At shift boundaries, SECTION 2 has already transferred the final delta.
         These accumulators use the timer delta method:
         1. Timer.ACC increments continuously
         2. Each scan: DeltaRunning = Timer.ACC - LastACC
         3. Transfer delta to DINT accumulator (survives power loss)
         4. Update LastACC = Timer.ACC for next cycle
   Do NOT mark the TIMER structures as retentive—only the DINT accumulators need to be.
   ──────────────────────────────────────────────────────────────────────────── *)

(* === DAY SHIFT (when DayShift_Flag = 1) === *)
IF DayShift_Flag THEN
    
    (* Run Day Shift running timer while machine is running *)
    IF IsRunning THEN
        F820_DS_Running_Timer.PRE := 43200000;  (* 12 hours = max shift duration *)
        F820_DS_Running_Timer.TimerEnable := 1; (* Enable running timer *)
        TONR(F820_DS_Running_Timer);            (* Execute timer instruction *)
        F820_DS_Stopped_Timer.EN := 0;          (* Disable stopped timer *)
        
        (* Calculate delta from timer ACC since last cycle — transfer ONLY while running *)
        DeltaRunning := F820_DS_Running_Timer.ACC - F820_DS_Running_LastACC;
        IF DeltaRunning > 0 THEN
            F820_DS_Running_Accum := F820_DS_Running_Accum + DeltaRunning;
            F820_DS_Running_LastACC := F820_DS_Running_Timer.ACC;
        END_IF;
    ELSE
        (* Machine stopped *)
        F820_DS_Stopped_Timer.PRE := 43200000;  (* 12 hours = max shift duration *)
        F820_DS_Stopped_Timer.TimerEnable := 1; (* Enable stopped timer *)
        TONR(F820_DS_Stopped_Timer);            (* Execute timer instruction *)
        F820_DS_Running_Timer.EN := 0;          (* Disable running timer *)
        
        (* Calculate delta from timer ACC since last cycle — transfer ONLY while stopped *)
        DeltaStopped := F820_DS_Stopped_Timer.ACC - F820_DS_Stopped_LastACC;
        IF DeltaStopped > 0 THEN
            F820_DS_Stopped_Accum := F820_DS_Stopped_Accum + DeltaStopped;
            F820_DS_Stopped_LastACC := F820_DS_Stopped_Timer.ACC;
        END_IF;
    END_IF;

(* === NIGHT SHIFT (when NightShift_Flag = 1) === *)
ELSIF NightShift_Flag THEN
    
    (* Run Night Shift running timer while machine is running *)
    IF IsRunning THEN
        F820_NS_Running_Timer.PRE := 43200000;  (* 12 hours = max shift duration *)
        F820_NS_Running_Timer.TimerEnable := 1; (* Enable running timer *)
        TONR(F820_NS_Running_Timer);            (* Execute timer instruction *)
        F820_NS_Stopped_Timer.EN := 0;          (* Disable stopped timer *)
        
        (* Calculate delta from timer ACC since last cycle — transfer ONLY while running *)
        DeltaRunning := F820_NS_Running_Timer.ACC - F820_NS_Running_LastACC;
        IF DeltaRunning > 0 THEN
            F820_NS_Running_Accum := F820_NS_Running_Accum + DeltaRunning;
            F820_NS_Running_LastACC := F820_NS_Running_Timer.ACC;
        END_IF;
    ELSE
        (* Machine stopped *)
        F820_NS_Stopped_Timer.PRE := 43200000;  (* 12 hours = max shift duration *)
        F820_NS_Stopped_Timer.TimerEnable := 1; (* Enable stopped timer *)
        TONR(F820_NS_Stopped_Timer);            (* Execute timer instruction *)
        F820_NS_Running_Timer.EN := 0;          (* Disable running timer *)
        
        (* Calculate delta from timer ACC since last cycle — transfer ONLY while stopped *)
        DeltaStopped := F820_NS_Stopped_Timer.ACC - F820_NS_Stopped_LastACC;
        IF DeltaStopped > 0 THEN
            F820_NS_Stopped_Accum := F820_NS_Stopped_Accum + DeltaStopped;
            F820_NS_Stopped_LastACC := F820_NS_Stopped_Timer.ACC;
        END_IF;
    END_IF;

ELSE
    (* No shift active — disable all timers *)
    F820_DS_Running_Timer.EN := 0;
    F820_DS_Stopped_Timer.EN := 0;
    F820_NS_Running_Timer.EN := 0;
    F820_NS_Stopped_Timer.EN := 0;
END_IF;

(* ────────────────────────────────────────────────────────────────────────────
   SECTION 4: Track shift flag state for edge detection on shift boundaries
   ──────────────────────────────────────────────────────────────────────────── *)
IF DayShift_Flag THEN
    F820_LastRunState := 1;    (* Day Shift active *)
ELSIF NightShift_Flag THEN
    F820_LastRunState := 2;    (* Night Shift active *)
ELSE
    F820_LastRunState := 0;    (* No shift active *)
END_IF;

```

**Structural Improvements (Implemented in L5X):**

1. **IF/ELSIF/ELSE mutual exclusion:** 
   - Converted two separate `IF DayShift_Flag THEN` and `IF NightShift_Flag THEN` blocks to proper `IF/ELSIF/ELSE` structure
   - Ensures only one shift's logic executes per scan (defensive programming)
   - Prevents race conditions if flags overlap during transitions

2. **Bidirectional state tracking:**
   - Changed from unidirectional `F820_LastRunState := DayShift_Flag` to three-state tracking:
     - Value `1` = Day Shift active
     - Value `2` = Night Shift active  
     - Value `0` = No shift active
   - Enables reliable edge detection for both shift transitions

3. **Timer disable safety:**
   - Added `ELSE` clause to disable all timers when no shift is active
   - Prevents phantom accumulation during transition windows

**How This Works:**

1. **Two-tier accumulation:**
   - Working TIMER runs continuously (gets reset each scan or cycle)
   - Each scan, calculate the **delta** (current ACC - last ACC)
   - Add delta to **retentive DINT accumulator** (survives power loss)

2. **Power loss scenario:**
   - Power drops → DINT retentive values preserved
   - Power returns → Routine resumes, TIMER resets to 0
   - Next cycle adds delta to existing DINT value
   - No data loss ✓

3. **Shift reset:**
   - At 19:00/07:00, reset working timer and last ACC value
   - Retentive accumulator resets to 0 for fresh shift
   - Values available for reporting before reset

---

## Alternative: Ladder Logic Implementation

If you prefer Ladder Logic instead of Structured Text, use the **GSV instruction** to get system time:

```
RUNG 0 – Get System Time using GSV
┌─────────────────────────────────────────────────────────┐
│ GSV(ClassName:='WallClockTime',                         │
│     InstanceName:='LocalDatetime',                      │
│     AttributeName:='LocalDatetime',                     │
│     Destination:=SystemTimes[0])                        │
│                                                         │
│ (* This populates SystemTimes[] array:                  │
│    [0]=Year, [1]=Month, [2]=Day,                        │
│    [3]=Hour, [4]=Minute, [5]=Second,                    │
│    [6]=DayOfWeek, [7]=Milliseconds *)                   │
└─────────────────────────────────────────────────────────┘

RUNG 1 – Determine Shift Type (Day Shift: 07:00-18:59) → Sets **DayShift_Flag**
┌─────────────────────────────────────────────────────────┐
│ XIC(SystemTimes[3] >= 7)                                │
│ XIO(SystemTimes[3] >= 19)                               │
│ OTE(DayShift_Flag)       (* ← Used by ST routine *)      │
│                                                         │
│ XIC(SystemTimes[3] >= 19)                               │
│ OTE(NightShift_Flag)     (* ← Used by ST routine *)      │
└─────────────────────────────────────────────────────────┘

RUNG 2 – Detect Shift Change
┌──────────────────────────────────────────────────────────┐
│ XIC(DayShift_Flag)                                       │
│ XIO(F820_LastRunState)                                   │
│ OTS(F820_ShiftChangeDetected)  (* Day → Night transition *)
│                                                          │
│ XIC(NightShift_Flag)                                     │
│ XIC(F820_LastRunState)                                   │
│ OTS(F820_ShiftChangeDetected)  (* Night → Day transition *)
└──────────────────────────────────────────────────────────┘

RUNG 3 – Reset Day Shift at 19:00 (Hour=19, Minute=0)
┌─────────────────────────────────────────────────────┐
│ EQU(SystemTimes[3], 19)          (* Hour = 19 *)    │
│ EQU(SystemTimes[4], 0)            (* Minute = 0 *)  │
│ XIC(F820_ShiftChangeDetected)                       │
│ RES(F820_DS_Running_Timer)                          │
│ RES(F820_DS_Stopped_Timer)                          │
└─────────────────────────────────────────────────────┘

RUNG 4 – Reset Night Shift at 07:00 (Hour=7, Minute=0)
┌─────────────────────────────────────────────────────┐
│ EQU(SystemTimes[3], 7)            (* Hour = 7 *)    │
│ EQU(SystemTimes[4], 0)            (* Minute = 0 *)  │
│ XIC(F820_ShiftChangeDetected)                       │
│ RES(F820_NS_Running_Timer)                          │
│ RES(F820_NS_Stopped_Timer)                          │
└─────────────────────────────────────────────────────┘

RUNG 5 – Accumulate Day Shift Running Time
┌─────────────────────────────────────────────────────┐
│ XIC(DayShift_Flag)                                  │
│ XIC(SEQ_Filler820.ST_RUN)                           │
│ TON(F820_DS_Running_Timer, Preset=86400000, Time)   │
└─────────────────────────────────────────────────────┘

RUNG 6 – Accumulate Day Shift Stopped Time
┌─────────────────────────────────────────────────────┐
│ XIC(DayShift_Flag)                                  │
│ XIO(SEQ_Filler820.ST_RUN)                           │
│ TON(F820_DS_Stopped_Timer, Preset=86400000, Time)   │
└─────────────────────────────────────────────────────┘

RUNG 7 – Accumulate Night Shift Running Time
┌─────────────────────────────────────────────────────┐
│ XIC(NightShift_Flag)                                │
│ XIC(SEQ_Filler820.ST_RUN)                           │
│ TON(F820_NS_Running_Timer, Preset=86400000, Time)   │
└─────────────────────────────────────────────────────┘

RUNG 8 – Accumulate Night Shift Stopped Time
┌─────────────────────────────────────────────────────┐
│ XIC(NightShift_Flag)                                │
│ XIO(SEQ_Filler820.ST_RUN)                           │
│ TON(F820_NS_Stopped_Timer, Preset=86400000, Time)   │
└─────────────────────────────────────────────────────┘
```

---

## Step 3: Add to gologix_publisher Tag List

Update `source/gologix_publisher/config/filler820_tags.csv` to read the **retentive DINT accumulators** (not the working timers):

```csv
# ─── Shift runtime/downtime accumulators (RETENTIVE) ────────────────────────
F820_DS_Running_Accum,F820_DS_Running_Accum,Long,true,Day Shift running time accumulator (retentive, ms)
F820_DS_Stopped_Accum,F820_DS_Stopped_Accum,Long,true,Day Shift stopped time accumulator (retentive, ms)
F820_NS_Running_Accum,F820_NS_Running_Accum,Long,true,Night Shift running time accumulator (retentive, ms)
F820_NS_Stopped_Accum,F820_NS_Stopped_Accum,Long,true,Night Shift stopped time accumulator (retentive, ms)
F820_CurrentShiftType,F820_CurrentShiftType,Integer,true,Current shift type (0=Day, 1=Night)
```

**Why read the accumulators, not timer ACC?**
- Timer ACC resets each cycle → loses value on routine stop
- Retentive DINT accumulators persist → survives power loss, routine stops, monitor restart
- Publisher reads the source of truth (DINT), not the working register (Timer.ACC)

---

## Step 4: Update unified_dashboard to Use PLC Accumulators

Modify `source/unified_dashboard/aggregator.go` to prefer retentive PLC accumulators over database:

```go
// Extract running/stopped time from PLC retentive accumulators (priority over DB)
func (a *Aggregator) extractFillerMetrics(machineID string, tags map[string]interface{}, resp *DashboardResponse) {
    // ... existing code ...
    
    // NEW: Prefer retentive PLC accumulators over database values
    var runningMs, stoppedMs int64
    
    // Try to get from PLC retentive accumulators (best: survives power loss)
    if val, ok := getTagValue(tags, "F820_DS_Running_Accum", 0); ok && val > 0 {
        runningMs = int64(val)
    } else if val, ok := getTagValue(tags, "F820_NS_Running_Accum", 0); ok && val > 0 {
        runningMs = int64(val)
    }
    
    if val, ok := getTagValue(tags, "F820_DS_Stopped_Accum", 0); ok && val > 0 {
        stoppedMs = int64(val)
    } else if val, ok := getTagValue(tags, "F820_NS_Stopped_Accum", 0); ok && val > 0 {
        stoppedMs = int64(val)
    }
    
    // Fallback to database if PLC values not available
    if runningMs == 0 && stoppedMs == 0 {
        // Fall back to enrichment query (for backwards compatibility)
        a.enrichNATSResponseWithCalculatedMetrics(machine, resp, conn)
        return
    }
    
    // Convert milliseconds to minutes
    if runningMs > 0 {
        resp.Runtime = int(runningMs / 60000)
    }
    if stoppedMs > 0 {
        resp.Downtime = int(stoppedMs / 60000)
    }
    
    // Calculate efficiency from PLC accumulators (100% accurate)
    if runningMs > 0 || stoppedMs > 0 {
        totalMs := runningMs + stoppedMs
        if totalMs > 0 {
            resp.Efficiency = (float64(runningMs) / float64(totalMs)) * 100
        }
    }
}
```

**Benefits of using retentive accumulators:**
- ✅ **Survives power loss** — Data preserved in battery-backed RAM
- ✅ **Survives monitor restart** — PLC is source of truth, independent of software
- ✅ **100% accurate** — Automatic hardware-based tracking, no software delta loss
- ✅ **Zero latency** — No query delays, always available in NATS
- ✅ **Consistent with VP1/VP2** — Same mechanism across all machines

---

## Step 5: Testing Checklist

After implementation, verify the **retentive DINT accumulators**:

- [ ] **Retentive tags marked correctly** in tag properties (Retentive=true)
- [ ] **Accumulators initialize to 0** when routine first runs
- [ ] **Running accumulator increments** when SEQ_Filler820.ST_RUN = 1 (checks delta each scan)
- [ ] **Stopped accumulator increments** when SEQ_Filler820.ST_RUN = 0
- [ ] **Accumulators DON'T increment simultaneously** (mutually exclusive)
- [ ] **Values persist** after PLC restart/download (battery-backed RAM)
- [ ] **Day shift accumulator resets** at 19:00 ± 1 minute
- [ ] **Night shift accumulator resets** at 07:00 ± 1 minute
- [ ] **NATS publishes** F820_DS_Running_Accum, F820_DS_Stopped_Accum every second
- [ ] **Dashboard shows runtime/downtime** matching accumulator values ÷ 60000
- [ ] **Dashboard efficiency** matches (running_ms / (running_ms + stopped_ms)) × 100
- [ ] **Metrics persist** after monitor restart (no data loss from accumulator)
- [ ] **Power loss test:** Shut down, wait 5 sec, power back up → values retained ✓

---

## Verification Commands

```powershell
# Check if PLC retentive accumulators are publishing via NATS
docker exec pch01_nats_local nats sub plc.Filler820 --count 1 2>/dev/null | grep -E "F820_DS_Running_Accum|F820_DS_Stopped_Accum|F820_NS_Running_Accum|F820_NS_Stopped_Accum"

# Expected output (values increasing as shift progresses):
# "F820_DS_Running_Accum": {"value": 1200000, "quality": "GOOD", "timestamp": "..."}  # 20 min
# "F820_DS_Stopped_Accum": {"value": 45000, "quality": "GOOD", "timestamp": "..."}    # 45 sec
```

### Power Loss Persistence Test

1. **Record current accumulator value**
   - F820_DS_Running_Accum = 3,600,000 ms (60 minutes)

2. **Kill power to PLC** (or hit KILL MAIN circuit breaker)
   - Wait 5 seconds

3. **Restore power** and check:
   - F820_DS_Running_Accum should still be ≈ 3,600,000 ms ✓
   - (May be slightly higher if routine runs during startup)

4. **If values lost:**
   - Verify tags are marked **Retentive = true** in properties
   - Check PLC has battery (A17+ required for ControlLogix)
   - Review tag import for correct ATTRIBUTES syntax

---

## Benefits Over Database-Only Tracking

| Aspect | Database Only | Retentive DINT Accumulators |
|--------|---------------|---------------------------|
| **Data Loss on Restart** | ❌ Lose 07:00-08:04 data | ✅ All data retained (battery-backed) |
| **Power Loss** | ❌ Lost if DB crashes | ✅ Preserved in PLC RAM |
| **Accuracy** | ❌ Depends on monitor uptime | ✅ 100% accurate (hardware tracked) |
| **Monitor Crash Recovery** | ❌ Complex, manual intervention | ✅ Automatic, no data loss |
| **Consistency** | ❌ Different per machine | ✅ Unified across all machines (like VP1) |
| **Latency** | ~5-10ms (query) | <1ms (already in memory) |

---

## Migration Plan (If Adding to Running System)

1. **Add tags** to controller (no impact)
2. **Add routine** to MainProgram or SEQ_F820
3. **Download new project** to PLC (runtime continuous)
4. **Let PLC accumulators initialize** for 1-2 shifts (capture baseline)
5. **Update gologix_publisher** tag config
6. **Restart publisher** (will now include PLC times)
7. **Update unified_dashboard** to use PLC times
8. **Monitor for 1 week** to verify accuracy
9. **(Optional) Remove database-based calculation** once confident in PLC times

---

## File Locations for Implementation

| File | Action | Section |
|------|--------|---------|
| RSLogix 5000 project | Create tags | Step 1 |
| RSLogix 5000 project | Add routine | Step 2 |
| `source/gologix_publisher/config/filler820_tags.csv` | Add 5 lines | Step 3 |
| `source/unified_dashboard/aggregator.go` | Update function | Step 4 |

---

**Status:** Ready to implement  
**Effort:** ~30 minutes (tag creation + routine + testing)  
**Risk:** Very low (additive, no existing logic changes)  
**Impact:** Eliminates data loss on monitor restart, provides ground truth for metrics

