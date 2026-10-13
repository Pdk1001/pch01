# F820 Timer Control — TONR() Quick Reference

**⚠️ CRITICAL:** Use this exact pattern for ALL timer control in Structured Text.

---

## The Correct Pattern

```st
(* ✅ CORRECT — Use this pattern *)

(* Enable and run the timer *)
F820_DS_Running_Timer.TimerEnable := 1;
TONR(F820_DS_Running_Timer);

(* Or disable the timer *)
F820_DS_Running_Timer.TimerEnable := 0;
TONR(F820_DS_Running_Timer);  (* Still call TONR even when disabled *)
```

---

## The Incorrect Pattern

```st
(* ❌ WRONG — This will NOT work *)

(* Does NOT work in Structured Text *)
F820_DS_Running_Timer.EN := 1;

(* Missing TONR() call *)
(* Timer will not execute *)
```

---

## Full Example (Day Shift Running)

```st
(* === DAY SHIFT (when DayShift_Flag = 1) === *)
IF DayShift_Flag THEN
    
    (* Run Day Shift running timer while machine is running *)
    IF IsRunning THEN
        (* SET THE PRESET *)
        F820_DS_Running_Timer.PRE := 43200000;  (* 12 hours = max shift duration *)
        
        (* ENABLE THE TIMER *)
        F820_DS_Running_Timer.TimerEnable := 1; (* Enable running timer *)
        
        (* EXECUTE THE TIMER FUNCTION — THIS IS REQUIRED *)
        TONR(F820_DS_Running_Timer);            (* Execute timer instruction *)
        
        (* DISABLE OTHER TIMERS *)
        F820_DS_Stopped_Timer.EN := 0;          (* Disable stopped timer *)
        
        (* TRANSFER DELTA TO PERSISTENT ACCUMULATOR *)
        DeltaRunning := F820_DS_Running_Timer.ACC - F820_DS_Running_LastACC;
        IF DeltaRunning > 0 THEN
            F820_DS_Running_Accum := F820_DS_Running_Accum + DeltaRunning;
            F820_DS_Running_LastACC := F820_DS_Running_Timer.ACC;
        END_IF;
    END_IF;
END_IF;
```

---

## Why This Matters

### The Difference Between Ladder Logic and Structured Text

| Platform | Timer Control | Behavior |
|----------|---------------|----------|
| **Ladder Logic** | `TON` instruction | Timer runs automatically when rung is true |
| **Structured Text** | `.EN := 1` | **Does NOT work** — EN is read-only |
| **Structured Text** | `.TimerEnable := 1` + `TONR()` | ✅ Correct pattern |

### In ControlLogix ST:
1. `.TimerEnable` property controls the enable state
2. `TONR()` function executes the timer logic each scan
3. Without `TONR()` call → timer never runs, ACC stays at 0
4. Must call `TONR()` every scan (usually in a loop or continuous routine)

---

## Troubleshooting

### Symptom: Timer ACC stuck at 0
**Solution:** Add `TONR(timer_tag)` function call

### Symptom: "Cannot write to EN property" error
**Solution:** Use `.TimerEnable` instead of `.EN`

### Symptom: Timer resets unexpectedly
**Solution:** Verify `.ACC` is only reset when shift boundary detected (not every scan)

### Symptom: Accumulator values not increasing
**Solution:** Check:
1. Timer ACC is actually incrementing (watch window)
2. Delta calculation is correct: `Delta := Timer.ACC - LastACC`
3. DINT accumulator is marked RETENTIVE in tag properties
4. Transfer happens BEFORE timer reset at shift boundary

---

## The 4 Timer Blocks in F820

All four timers follow the same pattern:

| Shift | State | Timer Name | NATS Tag | Accumulator |
|-------|-------|-----------|----------|-------------|
| Day | Running | F820_DS_Running_Timer | plc.Filler820.F820_DS_Running_Accum | F820_DS_Running_Accum |
| Day | Stopped | F820_DS_Stopped_Timer | plc.Filler820.F820_DS_Stopped_Accum | F820_DS_Stopped_Accum |
| Night | Running | F820_NS_Running_Timer | plc.Filler820.F820_NS_Running_Accum | F820_NS_Running_Accum |
| Night | Stopped | F820_NS_Stopped_Timer | plc.Filler820.F820_NS_Stopped_Accum | F820_NS_Stopped_Accum |

**All use the SAME control pattern:** `.TimerEnable := 1; TONR(timer_tag);`

---

## Remember

- **Each timer:** Needs both `.TimerEnable` assignment AND `TONR()` call
- **Each scan:** Call `TONR()` for every timer that's active
- **No exceptions:** This is the ControlLogix ST standard

---

**Last Updated:** 2026-10-06  
**Validated By:** Copilot SDK (Testing on CompactLogix 5370)  
**Reference:** L5K/F820_Report.L5X (Lines 157-199)
