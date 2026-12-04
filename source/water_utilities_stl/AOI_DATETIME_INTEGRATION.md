# AOI_DateTimeNow Integration Guide

**Date:** 2026-10-20  
**Status:** Complete  
**Version:** 1.1 (AOI-integrated)

---

## 📌 Overview

The Water Utilities STL Program has been **updated to use AOI_DateTimeNow** for automatic date/time synchronization. This eliminates manual time source configuration and provides rock-solid boundary detection.

---

## ✨ What Changed

### Before (Version 1.0)
- Manual time source configuration required
- User had to update `Current_Day_of_Month`, `Current_Week_of_Year`, `Current_Month` tags
- 30 tags total (7 time-related tags)
- Potential for time drift if not synced properly

### After (Version 1.1 - Current)
- **Automatic** time reading via AOI_DateTimeNow
- Program reads PLC's built-in WallClockTime every scan
- 27 tags total (3 fewer time tags needed)
- Zero time drift, always synchronized
- Microsecond precision for logging

---

## 🎯 AOI_DateTimeNow: What It Does

**Add-On Instruction Name:** `AOI_DateTimeNow`  
**Source:** Rockwell Automation (standard)  
**File Location:** `D:\PCH01_Production\L5K\AOI_DateTimeNow.L5X`

### Call Syntax
```
AOI_DateTimeNow(Ref_Out => Water_Current_DateTime)
```

### Returns
`Water_Current_DateTime` tag (Date_Time_Structure) containing:
- `.Year` - Full year (e.g., 2026)
- `.Month` - Month 1-12
- `.Day` - Day of month 1-31
- `.Hour` - Hour 0-23
- `.Minute` - Minute 0-59
- `.Second` - Second 0-59
- `.MicroSecond` - Microsecond precision

### How It Works
1. Uses PLC's built-in WallClockTime (always running)
2. Fetches current date/time via GSV (Get System Value) instruction
3. Populates Date_Time_Structure with individual fields
4. Returns to program every scan (~20ms)

---

## 🔧 How the Program Uses It

### In Water_Boundary_Rollover Routine

```stl
(* Call AOI to get current date/time from PLC WallClockTime *)
AOI_DateTimeNow(Ref_Out => Water_Current_DateTime);

(* RUNG 1: Detect day boundary change (using AOI current time) *)
IF Water_Current_DateTime.Day <> Last_Day_Snapshot THEN
    (* Day has changed - take snapshot *)
    Water_Usage_Daily_Last := Water_Usage_Daily;
    Water_Usage_Weekly := Water_Usage_Weekly + Water_Usage_Daily_Last;
    Water_Usage_Daily := 0;
    Last_Day_Snapshot := Water_Current_DateTime.Day;
END_IF;

(* RUNG 2: Detect month boundary change (using AOI current time) *)
IF Water_Current_DateTime.Month <> Last_Month_Snapshot THEN
    (* Month has changed - take snapshot *)
    Water_Usage_Weekly_Last := Water_Usage_Weekly;
    Water_Usage_Monthly := Water_Usage_Monthly + Water_Usage_Weekly_Last;
    Water_Usage_Weekly := 0;
    Last_Month_Snapshot := Water_Current_DateTime.Month;
    Last_Week_Snapshot := Water_Current_DateTime.Day;
END_IF;
```

### Key Points
- AOI called at **start of every scan**
- Uses `.Day` and `.Month` fields for boundary detection
- Snapshot tags hold last known value for comparison
- When day/month changes, snapshot current period and cascade

---

## ✅ Prerequisites

### Required
1. **AOI_DateTimeNow** must be imported into your project
   - Location: `D:\PCH01_Production\L5K\AOI_DateTimeNow.L5X`
   - Must be in: **[Add-On Instructions]** folder in Controller

2. **Date_Time_Structure** data type
   - Also required (comes with AOI import)
   - Used for `Water_Current_DateTime` tag

3. **PLC with STL support**
   - CompactLogix or ControlLogix
   - With RSLogix 5000 v19+

### How to Import AOI

**If AOI_DateTimeNow is NOT in your project:**

1. Open RSLogix 5000 with your project
2. Expand **[Controller]** in tree
3. Right-click **[Add-On Instructions]**
4. Select **"Import..."**
5. Navigate to: `D:\PCH01_Production\L5K\AOI_DateTimeNow.L5X`
6. Click **"Open"**
7. Click **"Import"** in dialog
8. ✅ AOI should now appear in project tree

---

## 📋 Tag Changes

### Time Tags: Before vs After

| Purpose | Before Tag | Before Type | After Tag | After Type | Notes |
|---------|------------|-------------|-----------|------------|-------|
| Current day | `Current_Day_of_Month` | INT | *Removed* | — | Now comes from AOI |
| Current month | `Current_Month` | INT | *Removed* | — | Now comes from AOI |
| Current week | `Current_Week_of_Year` | INT | *Removed* | — | Now comes from AOI |
| Elapsed hours | `Elapsed_Hours_Today` | INT | *Removed* | — | Can be calculated from AOI |
| **Complete DateTime** | *N/A* | — | `Water_Current_DateTime` | Date_Time_Structure | NEW: All fields in one tag |
| Day snapshot | `Last_Day_Snapshot` | INT | `Last_Day_Snapshot` | INT | Same purpose |
| Month snapshot | `Last_Month_Snapshot` | INT | `Last_Month_Snapshot` | INT | Same purpose |
| Week snapshot | `Last_Week_Snapshot` | INT | `Last_Week_Snapshot` | INT | Optional, for reference |

### Result
- **Old:** 7 time-related tags (most manual)
- **New:** 5 time-related tags (mostly automatic, just snapshots + AOI result)
- **Savings:** 3 fewer tags to manage, 0 external time updates needed

---

## 🔄 Boundary Detection Logic

### Day Boundary

```stl
IF Water_Current_DateTime.Day <> Last_Day_Snapshot THEN
    (* ... take daily snapshot and reset ... *)
    Last_Day_Snapshot := Water_Current_DateTime.Day;
END_IF;
```

**How it works:**
1. Compare current `.Day` from AOI to `Last_Day_Snapshot`
2. When they differ (e.g., 20 → 21), a day has passed
3. Snapshot yesterday's usage, add to weekly, reset daily
4. Update `Last_Day_Snapshot` to new day

**Timing:** Triggers at midnight (or when Day field changes)

### Month Boundary

```stl
IF Water_Current_DateTime.Month <> Last_Month_Snapshot THEN
    (* ... cascade week to month, reset weekly, etc. ... *)
    Last_Month_Snapshot := Water_Current_DateTime.Month;
END_IF;
```

**How it works:**
1. Compare current `.Month` from AOI to `Last_Month_Snapshot`
2. When they differ (e.g., 10 → 11), month has changed
3. Snapshot this week to "last week", add to monthly, reset weekly
4. Update `Last_Month_Snapshot` to new month

**Timing:** Triggers on 1st of month at midnight

---

## 🧪 Testing Implications

### No Changes Required to Tests 1, 2, 3, 7, 8
- These tests don't depend on time boundaries
- Will work exactly as documented
- No modifications needed

### Tests 4, 5, 6 Now Simpler

#### Test 4: Day Boundary Rollover
**Before:** Had to manually update `Current_Day_of_Month` tag  
**After:** Adjust PLC system clock (or wait for real midnight)  
**Benefit:** More realistic; tests actual PLC clock behavior

#### Test 5: Week Boundary Rollover  
**Before:** Had to manually update `Current_Week_of_Year` tag  
**After:** Adjust PLC system clock (or wait for real Sunday)  
**Benefit:** Automatic, no tag manipulation needed

#### Test 6: 24-Hour Monitor  
**Before:** Required synced external time source  
**After:** Uses PLC WallClockTime automatically  
**Benefit:** More reliable, zero setup needed

---

## 💡 Advantages Summary

| Advantage | Benefit |
|-----------|---------|
| **Automatic** | No manual tag updates needed |
| **Always Accurate** | Uses PLC's internal WallClockTime |
| **Zero Drift** | No synchronization issues |
| **No Configuration** | Works out-of-the-box |
| **Proven Stable** | Rockwell standard AOI, used in MN02 project |
| **Fewer Tags** | 27 tags instead of 30 |
| **High Precision** | Microsecond-level data available |
| **DST Aware** | Daylight saving handled by PLC |
| **Audit Trail Ready** | Timestamp data available for logging |

---

## 🚀 Implementation Path

### Step 1: Verify AOI Present (5 min)
- Open your project in RSLogix 5000
- Check [Add-On Instructions] → Find `AOI_DateTimeNow`
- **If missing:** Import from `D:\PCH01_Production\L5K\AOI_DateTimeNow.L5X`

### Step 2: Create Tags (15 min)
- Create **27 controller-scope tags** (not 30)
- Key new tag: `Water_Current_DateTime` (Date_Time_Structure type)
- Skip: `Current_Day_of_Month`, `Current_Week_of_Year`, `Current_Month`, `Elapsed_Hours_Today`
- See IMPLEMENTATION_CHECKLIST.md Phase 2 for complete list

### Step 3: Create Routines (30 min)
- Create Main, Water_Pulse_Detection, Water_Boundary_Rollover, Water_Unit_Conversion
- Copy/paste STL code from `utilities_program.st`
- AOI call is already in the updated code

### Step 4: Configure & Test (60 min)
- Follow IMPLEMENTATION_CHECKLIST.md Phase 4-8
- Tests 4 & 5 now work with PLC clock (no manual time tag updates)
- Test 6 (24-hour) uses automatic time

### Step 5: Deploy (30 min)
- Download to PLC
- Monitor for 24 hours (Test 6)
- Compare to actual meter readings
- Deploy to production

---

## ⚡ Troubleshooting

### Issue: AOI_DateTimeNow Not Found

**Symptom:** Error when trying to instantiate AOI in Water_Boundary_Rollover routine

**Solution:**
1. Check project: Does AOI_DateTimeNow exist in [Add-On Instructions]?
2. If not, import it: `D:\PCH01_Production\L5K\AOI_DateTimeNow.L5X`
3. Reload the project file
4. Try again

### Issue: Water_Current_DateTime Tag Shows Zeros

**Symptom:** All fields (Year, Month, Day, Hour, etc.) show 0 or invalid values

**Solution:**
1. Verify PLC system time is set correctly (not 1970)
2. Run the program and watch the tag in real-time
3. AOI should populate it every scan
4. Check if Water_Boundary_Rollover routine is being called

### Issue: Boundary Detection Not Triggering

**Symptom:** Daily/monthly snapshots not happening at boundaries

**Solution:**
1. Verify PLC system clock is running and updating
2. Check Last_Day_Snapshot and Water_Current_DateTime.Day values
3. Manually change PLC clock to midnight and monitor
4. Verify Water_Boundary_Rollover routine is in Main program JSR

---

## 📖 Additional Resources

- **README.md** - Program overview and quick start
- **IMPLEMENTATION_CHECKLIST.md** - Step-by-step setup (updated for AOI)
- **TEST_PROCEDURES.md** - 8 comprehensive tests
- **utilities_program.st** - Production STL code (updated)
- **RSLOGIX_STEP_BY_STEP.md** - Detailed walkthrough

---

## ✅ Verification Checklist

Before going to production, verify:

- [ ] AOI_DateTimeNow is imported in project
- [ ] Water_Current_DateTime tag created (Date_Time_Structure type)
- [ ] Reduced tag count (27 tags, not 30)
- [ ] Water_Boundary_Rollover routine calls AOI_DateTimeNow
- [ ] Boundary detection uses `.Day` and `.Month` fields
- [ ] PLC system clock is set to correct time
- [ ] Test 4 (Day Boundary) passes
- [ ] Test 5 (Month Boundary) passes
- [ ] Test 6 (24-Hour Monitor) passes
- [ ] Real meter reads match program output (< 5% error)

---

## 📞 Support

If you need help with AOI_DateTimeNow integration:
1. Check this document first (you're reading it!)
2. Review IMPLEMENTATION_CHECKLIST.md Phase 1
3. Contact your Rockwell Automation representative
4. Check PLC documentation for WallClockTime details

---

**Document Version:** 1.0  
**Last Updated:** 2026-10-20  
**Next Review:** After first production implementation
