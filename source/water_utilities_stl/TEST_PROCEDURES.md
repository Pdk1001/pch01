# Water Utilities STL Program - Test Procedures

**Date:** 2026-10-20  
**Version:** 1.0  
**Scope:** Comprehensive testing methodology for Utilities program  

---

## Quick Navigation

- [Test 1: Pulse Detection](#test-1-pulse-detection-5-minutes)
- [Test 2: Edge Detection](#test-2-edge-detection-verify-no-double-counting-5-minutes)
- [Test 3: Unit Conversion](#test-3-unit-conversion-5-minutes)
- [Test 4: Day Boundary](#test-4-day-boundary-rollover-10-minutes)
- [Test 5: Week Boundary](#test-5-week-boundary-rollover-10-minutes)
- [Test 6: Continuous Run](#test-6-continuous-24-hour-monitoring-24-hours)
- [Test 7: Rate Calculation](#test-7-consumption-rate-lhr-calculation-5-minutes)
- [Test 8: Manual Reset](#test-8-manual-reset-functions-5-minutes)

---

## Test 1: Pulse Detection (5 minutes)

**Objective:** Verify that each water pulse is counted exactly once.

**Setup:**
- Program downloaded to controller
- Utilities program running in Main scan
- `Water_Meter_Enabled = 1` (enabled)
- Open watch window in RSLogix

**Watch Tags:**
```
Water_Raw_Pulse_Count          (cumulative)
Water_Usage_Daily              (current period)
Water_Daily_Increments         (should be 0 or 1)
Main_Line_Water_Pulse          (input signal)
Water_Last_State               (previous pulse state)
```

**Procedure:**

### Manual Pulse Test
1. [ ] Manually toggle `Main_Line_Water_Pulse` in watch window
   - Right-click tag → "Toggle"
2. [ ] Toggle OFF → ON (rising edge)
   - [ ] `Water_Daily_Increments` should become 1
   - [ ] `Water_Usage_Daily` should increment by 1
   - [ ] `Water_Raw_Pulse_Count` should increment by 1
3. [ ] Toggle ON → OFF (falling edge)
   - [ ] `Water_Daily_Increments` should become 0
   - [ ] Counters should NOT increment again
4. [ ] Repeat step 2-3 exactly **10 times**

**Expected Results:**
| Tag | Expected After 10 Toggles |
|-----|---------------------------|
| `Water_Raw_Pulse_Count` | 10 |
| `Water_Usage_Daily` | 10 |
| `Water_Daily_Increments` | 0 (between pulses) |
| `Water_Last_State` | Should match current input state |

**✅ PASS Criteria:**
- [ ] Counters increment exactly 1 per pulse
- [ ] No double-counts
- [ ] After 10 pulses: counters = 10
- [ ] No residual 1s between pulses

**❌ FAIL Troubleshooting:**
- **Counters not incrementing?**
  - Check: Is `Water_Meter_Enabled = 1`?
  - Check: Is `Main_Line_Water_Pulse` actually changing?
  - Check: Are tag aliases set correctly?

- **Double counts (increments by 2)?**
  - Check: Edge detection logic in Water_Pulse_Detection routine
  - Verify: `Water_Last_State` is updating correctly

---

## Test 2: Edge Detection - Verify No Double Counting (5 minutes)

**Objective:** Confirm rising-edge detection prevents double-counting on held high signal.

**Setup:**
- Keep watch window open from Test 1
- `Main_Line_Water_Pulse` currently OFF

**Procedure:**

1. [ ] Set `Main_Line_Water_Pulse := 1` (toggle to ON)
   - [ ] Watch: `Water_Daily_Increments = 1`?
   - [ ] Watch: `Water_Usage_Daily` increments by 1?
   - Record: `Water_Usage_Daily = ________`

2. [ ] **Keep pulse HIGH** and wait 5 scans (~100ms at 20ms/scan)
   - [ ] `Water_Daily_Increments` should be 0 (not 1)
   - [ ] `Water_Usage_Daily` should NOT increment further
   - Verify: Value unchanged from step 1

3. [ ] Set `Main_Line_Water_Pulse := 0` (toggle OFF)
   - [ ] `Water_Daily_Increments` should be 0
   - [ ] Counters should NOT increment

4. [ ] Set `Main_Line_Water_Pulse := 1` again (toggle ON again)
   - [ ] `Water_Daily_Increments` should be 1 again
   - [ ] `Water_Usage_Daily` should increment by 1
   - Record: `Water_Usage_Daily = ________` (should be original + 1)

**Expected Results:**
```
Step 1: First rise 0→1   → Counter = 1
Step 2: Hold at 1        → Counter = 1 (no change ✓)
Step 3: Fall 1→0         → Counter = 1 (no change ✓)
Step 4: Second rise 0→1  → Counter = 2 (increment ✓)
```

**✅ PASS Criteria:**
- [ ] Counter increments on rising edge ONLY
- [ ] No increment while held high
- [ ] Falling edge produces no count
- [ ] Second rise counts as new pulse

**❌ FAIL Troubleshooting:**
- **Counter increments while held high?**
  - Problem: Edge detection not working
  - Check: `Water_Last_State` variable
  - Review: Water_Pulse_Detection routine logic

---

## Test 3: Unit Conversion (5 minutes)

**Objective:** Verify pulse-to-liter conversion matches calibration factor.

**Setup:**
- `PULSE_TO_LITER_SCALE = 1.0` (for simplicity; adjust if different)
- Watch window open
- Reset counters to 0

**Watch Tags:**
```
Water_Usage_Daily           (pulse count)
Water_Daily_Liters          (converted liters)
PULSE_TO_LITER_SCALE        (calibration factor)
Water_Daily_Rate_LPH        (consumption rate)
```

**Procedure:**

1. [ ] Manually pulse 50 times
   - Toggle `Main_Line_Water_Pulse` 50 times (OFF→ON→OFF→...→OFF)
   - Record: `Water_Usage_Daily = 50` ✅

2. [ ] Check conversion
   - Record: `Water_Daily_Liters = ________`
   - Expected: 50 × 1.0 = **50.0 liters**
   - **Math check:** 50.0 = 50 × 1.0 ✅

3. [ ] Test with different scale
   - Edit: `PULSE_TO_LITER_SCALE := 0.5`
   - Record: `Water_Daily_Liters = ________` (should update to 25.0)
   - Expected: 50 × 0.5 = **25.0 liters**
   - **Math check:** 25.0 = 50 × 0.5 ✅

4. [ ] Test with scale 2.0
   - Edit: `PULSE_TO_LITER_SCALE := 2.0`
   - Record: `Water_Daily_Liters = ________` (should update to 100.0)
   - Expected: 50 × 2.0 = **100.0 liters**
   - **Math check:** 100.0 = 50 × 2.0 ✅

**✅ PASS Criteria:**
- [ ] Conversion formula correct: Liters = Pulses × Scale
- [ ] Changing scale immediately updates display
- [ ] No truncation or rounding errors
- [ ] REAL precision adequate (1 decimal place)

**❌ FAIL Troubleshooting:**
- **Wrong conversion?**
  - Check: PULSE_TO_LITER_SCALE value
  - Review: Water_Unit_Conversion routine
  - Verify: `INT_TO_REAL` conversion

---

## Test 4: Day Boundary Rollover (10 minutes)

**Objective:** Verify daily snapshot and reset at midnight.

**Setup:**
- Clear previous test data
- Watch window open

**Watch Tags:**
```
Current_Day_of_Month          (simulated: 20)
Water_Usage_Daily             (current day accumulator)
Water_Usage_Daily_Last        (yesterday's snapshot)
Water_Usage_Weekly            (weekly accumulator)
Last_Day_Snapshot             (tracks snapshot date)
```

**Procedure:**

1. [ ] **Set Initial State**
   - Edit: `Current_Day_of_Month := 20`
   - Verify: `Last_Day_Snapshot` updates to 20

2. [ ] **Accumulate Test Data**
   - Manually pulse **25 times**
   - Record: `Water_Usage_Daily = 25` ✅

3. [ ] **Simulate Day Boundary**
   - Edit: `Current_Day_of_Month := 21` (next day)
   - Let scan run 1-2 seconds (allow Water_Boundary_Rollover to execute)

4. [ ] **Verify Snapshot Taken**
   - Record: `Water_Usage_Daily_Last = ________` (should be 25)
   - Expected: 25 ✅
   - Record: `Last_Day_Snapshot = ________` (should be 21)
   - Expected: 21 ✅

5. [ ] **Verify Daily Reset**
   - Record: `Water_Usage_Daily = ________` (should be 0)
   - Expected: 0 ✅

6. [ ] **Verify Weekly Accumulation**
   - Record: `Water_Usage_Weekly = ________` (should be 25)
   - Expected: 25 ✅ (yesterday's total added to week)

**✅ PASS Criteria:**
- [ ] Daily snapshot captured at midnight
- [ ] Daily counter reset to 0
- [ ] Yesterday's value available in `_Last` tag
- [ ] Weekly accumulator increased by daily amount
- [ ] Snapshot tracker updated

**Example Flow:**
```
Day 20: Accumulate 25 pulses
        Water_Usage_Daily = 25
        Water_Usage_Weekly = 0

Day 21 (midnight crossed):
        Water_Usage_Daily_Last = 25 ✓ (snapshot)
        Water_Usage_Daily = 0 ✓ (reset)
        Water_Usage_Weekly = 25 ✓ (add yesterday)
```

**❌ FAIL Troubleshooting:**
- **Snapshot not taken?**
  - Check: `Current_Day_of_Month` actually changed
  - Check: `Last_Day_Snapshot` comparison logic
  - Review: Water_Boundary_Rollover routine

- **Weekly not accumulating?**
  - Check: Order of operations in Water_Boundary_Rollover
  - Verify: `Water_Usage_Weekly := Water_Usage_Weekly + Water_Usage_Daily_Last`

---

## Test 5: Week Boundary Rollover (10 minutes)

**Objective:** Verify weekly snapshot and reset at Sunday (week change).

**Setup:**
- Continue from Test 4 or reset
- Watch window open

**Watch Tags:**
```
Current_Week_of_Year          (simulated: 1)
Water_Usage_Weekly            (weekly accumulator)
Water_Usage_Weekly_Last       (last week's snapshot)
Water_Usage_Monthly           (monthly accumulator)
Last_Week_Snapshot            (tracks snapshot week)
```

**Procedure:**

1. [ ] **Set Initial State**
   - Edit: `Current_Week_of_Year := 1`
   - Verify: `Last_Week_Snapshot` updates to 1

2. [ ] **Accumulate Weekly Data**
   - Manually pulse **100 times**
   - Record: `Water_Usage_Weekly = 100` ✅

3. [ ] **Simulate Week Boundary**
   - Edit: `Current_Week_of_Year := 2` (next week)
   - Let scan run 1-2 seconds

4. [ ] **Verify Snapshot Taken**
   - Record: `Water_Usage_Weekly_Last = ________` (should be 100)
   - Expected: 100 ✅
   - Record: `Last_Week_Snapshot = ________` (should be 2)
   - Expected: 2 ✅

5. [ ] **Verify Weekly Reset**
   - Record: `Water_Usage_Weekly = ________` (should be 0)
   - Expected: 0 ✅

6. [ ] **Verify Monthly Accumulation**
   - Record: `Water_Usage_Monthly = ________` (should be 100)
   - Expected: 100 ✅ (this week's total added)

**✅ PASS Criteria:**
- [ ] Weekly snapshot captured
- [ ] Weekly counter reset to 0
- [ ] Last week's value available in `_Last` tag
- [ ] Monthly accumulator increased
- [ ] Snapshot tracker updated

**❌ FAIL Troubleshooting:**
- **Similar to Test 4**
- Check: `Current_Week_of_Year` comparison
- Review: Order of operations in Water_Boundary_Rollover

---

## Test 6: Continuous 24-Hour Monitoring (24 hours)

**Objective:** Verify system accuracy over real time with actual water flow.

**Setup:**
- Program deployed and running
- `Water_Meter_Enabled = 1`
- All tags initialized
- Calibration factor set and verified
- HMI displays configured
- Logging enabled (if available)

**Pre-Test Checklist:**
- ☑ All previous tests passed
- ☑ No compile errors
- ☑ Download successful
- ☑ JSR routines executing (monitor tab shows green)
- ☑ Time source updating

**Procedure:**

1. [ ] **Record Start State**
   - Date/Time: ________________
   - `Water_Raw_Pulse_Count`: ________
   - `Water_Usage_Daily`: ________
   - `Water_Daily_Liters`: ________
   - `Current_Day_of_Month`: ________

2. [ ] **Operate Normally**
   - Let system run continuously for 24 hours
   - Monitor for errors in watch window
   - Record any anomalies: ________________

3. [ ] **Compare Actual vs Measured**
   - Physical meter reading at end: ________
   - HMI display (Water_Daily_Liters): ________
   - Calculate error: |Measured - Actual| / Actual × 100 = _____%

4. [ ] **Verify Boundaries**
   - Check: Daily snapshot at midnight ✓/✗
   - Check: All counters positive ✓/✗
   - Check: No overflow (counters still reasonable) ✓/✗

5. [ ] **Record End State**
   - Date/Time: ________________
   - `Water_Raw_Pulse_Count`: ________
   - `Water_Usage_Daily`: ________
   - `Water_Daily_Liters`: ________
   - `Current_Day_of_Month`: ________

**✅ PASS Criteria:**
- [ ] Error between measured and actual < 5%
- [ ] No controller reboots or errors
- [ ] All boundary transitions work
- [ ] Time tracking accurate

**24-Hour Test Report Template:**
```
START:  [Date] [Time] 
Meter:  [__________] L
Count:  [__________] pulses

ACTUAL WATER USED:
  Meter End - Meter Start = [__________] L

PROGRAM RECORDED:
  Liters Display = [__________] L

ERROR CALCULATION:
  Error% = |[________] - [________]| / [________] × 100
         = _________ %

RESULT: ☐ PASS (<5%)  ☐ FAIL (>5%, recalibrate)
```

---

## Test 7: Consumption Rate (L/hr) Calculation (5 minutes)

**Objective:** Verify hourly consumption rate calculation.

**Setup:**
- Watch window with rate tags
- System running for several hours already

**Watch Tags:**
```
Water_Daily_Liters            (total today)
Water_Daily_Rate_LPH          (liters per hour)
Elapsed_Hours_Today           (hours since midnight)
```

**Procedure:**

1. [ ] **Record Current Values**
   - Time of Day: ________
   - Hours since Midnight (Elapsed_Hours_Today): **H = ________**
   - Total Liters Today (Water_Daily_Liters): **L = ________**
   - Displayed Rate (Water_Daily_Rate_LPH): **R = ________**

2. [ ] **Manual Calculation**
   - Formula: Rate = L / H
   - Calculation: **Rate = ________ / ________ = ________**

3. [ ] **Compare**
   - Display shows: R = ________
   - Manual calc: ________
   - Difference: ________ % (should be <1%)

4. [ ] **Test Overnight**
   - Wait until after midnight (new day)
   - Verify: `Elapsed_Hours_Today` resets toward 0-1
   - Verify: `Water_Daily_Rate_LPH` recalculates for new day

**✅ PASS Criteria:**
- [ ] Rate = Total Liters / Hours (exact match)
- [ ] Rate updates as hours progress
- [ ] No division-by-zero errors (early morning)
- [ ] Rate reasonable for application (e.g., 10-50 L/hr for facility)

**❌ FAIL Troubleshooting:**
- **Rate very large or very small?**
  - Check: `Elapsed_Hours_Today` updating correctly
  - Verify: System time source synchronized

- **Division by zero error?**
  - Check: STL routine has `IF Elapsed_Hours_Today > 0` guard
  - Review: Water_Unit_Conversion logic

---

## Test 8: Manual Reset Functions (5 minutes)

**Objective:** Verify manual reset buttons work for maintenance.

**Setup:**
- Watch window open
- Some data accumulated

**Watch Tags:**
```
Manual_Daily_Reset            (trigger)
Water_Usage_Daily             (affected)
Water_Usage_Daily_Last        (affected)
Manual_Weekly_Reset           (trigger)
Water_Usage_Weekly            (affected)
Water_Usage_Weekly_Last       (affected)
Manual_Monthly_Reset          (trigger)
Water_Usage_Monthly           (affected)
Water_Usage_Monthly_Last      (affected)
```

**Procedure:**

### Test Daily Reset
1. [ ] Record: `Water_Usage_Daily = ________` (should be >0)
2. [ ] Record: `Water_Usage_Daily_Last = ________`
3. [ ] Edit: `Manual_Daily_Reset := 1`
4. [ ] Wait 2 scans (~50ms)
5. [ ] Verify: `Water_Usage_Daily = 0` ✅
6. [ ] Verify: `Water_Usage_Daily_Last = 0` ✅
7. [ ] Verify: `Manual_Daily_Reset = 0` (auto-cleared) ✅

### Test Weekly Reset
1. [ ] Record: `Water_Usage_Weekly = ________` (should be >0)
2. [ ] Record: `Water_Usage_Weekly_Last = ________`
3. [ ] Edit: `Manual_Weekly_Reset := 1`
4. [ ] Wait 2 scans
5. [ ] Verify: `Water_Usage_Weekly = 0` ✅
6. [ ] Verify: `Water_Usage_Weekly_Last = 0` ✅
7. [ ] Verify: `Manual_Weekly_Reset = 0` ✅

### Test Monthly Reset
1. [ ] Record: `Water_Usage_Monthly = ________` (should be >0)
2. [ ] Record: `Water_Usage_Monthly_Last = ________`
3. [ ] Edit: `Manual_Monthly_Reset := 1`
4. [ ] Wait 2 scans
5. [ ] Verify: `Water_Usage_Monthly = 0` ✅
6. [ ] Verify: `Water_Usage_Monthly_Last = 0` ✅
7. [ ] Verify: `Manual_Monthly_Reset = 0` ✅

**✅ PASS Criteria:**
- [ ] Each reset button clears both current and last values
- [ ] Trigger auto-clears after action
- [ ] No cross-talk (daily reset doesn't affect weekly, etc.)

**❌ FAIL Troubleshooting:**
- **Reset button doesn't work?**
  - Check: Tag name spelling in routine
  - Verify: Routine executed (monitor tab)
  - Review: Manual reset logic in Water_Boundary_Rollover

---

## Summary: Test Execution Order

Recommended order to minimize debugging:

1. **Test 1: Pulse Detection** ← Foundation (must pass first)
2. **Test 2: Edge Detection** ← Verifies counting logic
3. **Test 3: Unit Conversion** ← Verifies math
4. **Test 4: Day Boundary** ← Verifies time logic
5. **Test 5: Week Boundary** ← Verifies cascading
6. **Test 8: Manual Reset** ← Verifies maintenance functions
7. **Test 7: Rate Calculation** ← Verifies derived value
8. **Test 6: 24-Hour Monitor** ← Final validation

**Total Time:** ~2 hours (excluding 24-hour test)

---

## Pass/Fail Summary

| Test | Duration | Pass | Fail | Notes |
|------|----------|------|------|-------|
| 1. Pulse Detection | 5 min | ☐ | ☐ | |
| 2. Edge Detection | 5 min | ☐ | ☐ | |
| 3. Unit Conversion | 5 min | ☐ | ☐ | |
| 4. Day Boundary | 10 min | ☐ | ☐ | |
| 5. Week Boundary | 10 min | ☐ | ☐ | |
| 6. 24-Hour Monitoring | 24 hrs | ☐ | ☐ | Error: ___% |
| 7. Rate Calculation | 5 min | ☐ | ☐ | |
| 8. Manual Reset | 5 min | ☐ | ☐ | |

**Overall Status:** ☐ READY FOR PRODUCTION  ☐ RECALIBRATION NEEDED  ☐ LOGIC ERROR

---

**Test Completed By:** ________________  
**Date:** ________________  
**Signature:** ________________  
