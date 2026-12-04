# Water Utilities STL - Complete Tag Reference
**Date:** 2026-11-02  
**Program:** Water Utilities  
**Scope:** Controller Tags (Global)  
**STL File:** utilities_program.st (AOI version — authoritative for this list)  
**Compared against:** utilities_program.st executable code, plus source/utilities_stl_program.st  
**Total controller tags used by current STL:** 25 required + 3 optional backup (commented out)  
**Program constant (not a controller tag):** 1 (`PULSE_TO_LITER_SCALE`)

---

## 📋 How to Use This Document

1. Open RSLogix 5000
2. Expand **[Controller Tags]** in your project tree
3. Double-click **[Controller Tags]** to open the tag definition dialog
4. For each tag below, click **[New]** and enter:
   - **Name** (exact spelling)
   - **Data Type** (from column)
   - **Radix** (if numeric)
   - **Initial Value** (if non-zero)
   - **Description** (recommended)

---

## 🔴 INPUT TAGS (From Field/I/O Module) - 1 Required Tag + 1 Optional

| Name | Type | Radix | Initial | Status | Description |
|------|------|-------|---------|--------|-------------|
| `Main_Line_Water_Pulse` | BOOL | Binary | 0 | **REQUIRED** | Primary water meter pulse input (24VDC) |
| `BackUp_Gravy_Pulse` | BOOL | Binary | 0 | *Optional* | Backup gravy tank meter (currently commented out in STL) |

**Note:** `BackUp_Gravy_Pulse`, `BackUp_Gravy_Last_State`, and `BackUp_Usage_Daily` appear only inside a comment block in utilities_program.st. Create them only if that block is uncommented.

---

## 🟠 STATE & ACCUMULATOR TAGS (Pulse Counts) - 8 Required Tags + 2 Optional

| Name | Type | Radix | Initial | Status | Description |
|------|------|-------|---------|--------|-------------|
| `Water_Last_State` | BOOL | Binary | 0 | **REQUIRED** | Previous pulse state (for edge detection) |
| `Water_Daily_Increments` | DINT | Decimal | 0 | **REQUIRED** | Pulse detected this scan (0 or 1) — used for edge detection logic |
| `Water_Raw_Pulse_Count` | DINT | Decimal | 0 | **REQUIRED** | Total raw pulses received (never reset) |
| `Water_Usage_Daily` | DINT | Decimal | 0 | **REQUIRED** | Today's pulse count (current day accumulator) |
| `Water_Usage_Weekly` | DINT | Decimal | 0 | **REQUIRED** | This week's pulse count (cumulative) |
| `Water_Usage_Monthly` | DINT | Decimal | 0 | **REQUIRED** | This month's pulse count (cumulative) |
| `Water_Usage_Daily_Last` | DINT | Decimal | 0 | **REQUIRED** | Yesterday's snapshot (pulse count) |
| `Water_Usage_Weekly_Last` | DINT | Decimal | 0 | **REQUIRED** | Last week's snapshot (pulse count) |
| `BackUp_Gravy_Last_State` | BOOL | Binary | 0 | *Optional* | Previous backup meter state (currently commented out in STL) |
| `BackUp_Usage_Daily` | DINT | Decimal | 0 | *Optional* | Backup meter daily count (currently commented out in STL) |

---

## 🔵 SNAPSHOT TAGS - 4 Tags (All Required)

| Name | Type | Radix | Initial | Status | Description |
|------|------|-------|---------|--------|-------------|
| `Water_Usage_Monthly_Last` | DINT | Decimal | 0 | **REQUIRED** | Last month's snapshot (pulse count) |
| `Last_Day_Snapshot` | DINT | Decimal | 0 | **REQUIRED** | Day number of last snapshot (1-31) |
| `Last_Month_Snapshot` | DINT | Decimal | 0 | **REQUIRED** | Month number of last snapshot (1-12) |
| `Last_Week_Snapshot` | DINT | Decimal | 0 | **REQUIRED** | Week boundary tracker (day number) |

---

## 🟢 OUTPUT TAGS (Converted to Liters) - 6 Tags (All Required)

**📌 NOTE:** These are CALCULATED by the program. Initialize to 0.0 but they update automatically.

| Name | Type | Radix | Initial | Status | Description |
|------|------|-------|---------|--------|-------------|
| `Water_Daily_Liters` | REAL | Float | 0.0 | **REQUIRED** | Today's consumption in liters |
| `Water_Weekly_Liters` | REAL | Float | 0.0 | **REQUIRED** | This week's consumption in liters |
| `Water_Monthly_Liters` | REAL | Float | 0.0 | **REQUIRED** | This month's consumption in liters |
| `Water_Last_Day_Liters` | REAL | Float | 0.0 | **REQUIRED** | Yesterday's snapshot in liters |
| `Water_Last_Week_Liters` | REAL | Float | 0.0 | **REQUIRED** | Last week's snapshot in liters |
| `Water_Last_Month_Liters` | REAL | Float | 0.0 | **REQUIRED** | Last month's snapshot in liters |

---

## 📊 CALCULATION & TIMING TAGS - 2 Tags (All Required)

| Name | Type | Radix | Initial | Status | Description |
|------|------|-------|---------|--------|-------------|
| `Elapsed_Hours_Today` | DINT | Decimal | 0 | **REQUIRED** | Hours elapsed in current day (0-24) — **EXTERNAL INPUT** *not calculated by STL* |
| `Water_Daily_Rate_LPH` | REAL | Float | 0.0 | **REQUIRED** | Daily consumption rate (liters/hour) = Daily_Liters / Elapsed_Hours_Today |

---

## 🕐 DATETIME TAGS - 2 Tags (Both Required)

Logix structured text cannot use `Ref_Out =>`. The AOI call is positional, and it needs two different tags.

| Name | Type | Status | Description |
|------|------|--------|-------------|
| `Water_DateTimeNow` | AOI_DateTimeNow | **REQUIRED** | AOI backing tag. First argument of the call. Has no `.Day` member. |
| `Water_Current_DateTime` | Date_Time_Structure | **REQUIRED** | InOut argument (`Ref_Out`). This is the tag the program reads. |

```text
AOI_DateTimeNow(Water_DateTimeNow, Water_Current_DateTime);
```

If `Water_Current_DateTime` was already created as type `AOI_DateTimeNow`, delete that tag and recreate it as `Date_Time_Structure`. That wrong type is why RSLogix reports `Invalid member specifier` on `.Da`.

### Date_Time_Structure members (MN02 UDT)

The AOI writes `Ref_Out.Year`, `.Month`, `.Day`, `.Hour`, `.Minute`, `.Second`, `.MicroSecond`. It does **not** use `.Yr`, `.Mo`, `.Da`, or `.MSec`.

| Member | Type | Used by STL |
|--------|------|-------------|
| `.Year` | DINT | No |
| `.Month` | DINT | Yes — month boundary |
| `.Day` | DINT | Yes — day boundary |
| `.Hour` | DINT | No |
| `.Minute` | DINT | No |
| `.Second` | DINT | No |
| `.MicroSecond` | DINT | No |

---

## 🔧 CONTROL/RESET TAGS - 3 Tags (All Required)

**📌 NOTE:** These are momentary triggers. Set to 1 to reset a bucket, then manually clear (or program auto-clears them).

| Name | Type | Radix | Initial | Status | Description |
|------|------|-------|---------|--------|-------------|
| `Manual_Daily_Reset` | BOOL | Binary | 0 | **REQUIRED** | Set to 1 to reset daily accumulator |
| `Manual_Weekly_Reset` | BOOL | Binary | 0 | **REQUIRED** | Set to 1 to reset weekly accumulator |
| `Manual_Monthly_Reset` | BOOL | Binary | 0 | **REQUIRED** | Set to 1 to reset monthly accumulator |

---

## ⚙️ CONSTANTS (Define in Program, Not Controller Tags)

**PULSE_TO_LITER_SCALE** should be defined as a **Constant** in the `Utilities` program, not as a controller tag. This is the meter-specific calibration factor.

| Name | Type | Value | Description |
|------|------|-------|-------------|
| `PULSE_TO_LITER_SCALE` | REAL | 1.0 | **Calibration:** Conversion factor (pulses → liters). **ADJUST based on meter spec** |

---

## 📝 Tag Creation Order (Recommended)

For fastest entry in RSLogix, create tags in this sequence:

1. **Input Tags** (1 required) — Connect to I/O module
2. **State Tags** (8 required) — Edge detection, increments, and accumulation
3. **Snapshot Tags** (4 required) — Boundary tracking
4. **Output Tags** (6 required) — Liters display
5. **Calculation & Timing Tags** (2 required) — Rate and elapsed hours
6. **DateTime Tags** (1 required) — AOI integration
7. **Control Tags** (3 required) — Reset functions

**Current STL total: 25 required controller tags + 3 optional backup tags + 1 program constant.**

---

## ⚠️ Older STL only — not referenced by utilities_program.st

These names are executable tags in [utilities_stl_program.st](../../source/utilities_stl_program.st) and in the older ladder/docs. They are **not** read or written by [utilities_program.st](./utilities_program.st). Do not create them for the AOI version unless you are loading the older program instead.

| Name | Type | Radix | Initial | Where used | Description |
|------|------|-------|---------|------------|-------------|
| `Current_Day_of_Month` | INT | Decimal | 0 | Older STL only | Day of month (1-31) from `GetLocalTime` |
| `Current_Week_of_Year` | INT | Decimal | 0 | Older STL only | Week of year (1-53). **Not in utilities_program.st** |
| `Current_Month` | INT | Decimal | 0 | Older STL only | Month (1-12) from `GetLocalTime` |
| `Water_Meter_Enabled` | BOOL | Binary | 1 | Older ladder Main only | Permissive that JSRs the three routines |

Routine-local variables in the older time reader (create inside that routine, not as controller tags): `Sys_DateTime` (DATE_TIME), `Temp_Day`, `Temp_Month`, `Temp_Hour`, `Temp_Day_of_Year` (INT).

---

## ✅ Verification Checklist

After creating all tags in RSLogix:

- [ ] **Input Tag (1):** Main_Line_Water_Pulse connected to I/O input (24VDC sensor)
- [ ] **State Tags (8):** Water_Last_State, Water_Daily_Increments, Water_Raw_Pulse_Count, Water_Usage_Daily, Water_Usage_Weekly, Water_Usage_Monthly, Water_Usage_Daily_Last, Water_Usage_Weekly_Last
- [ ] **Snapshot Tags (4):** Water_Usage_Monthly_Last, Last_Day_Snapshot, Last_Month_Snapshot, Last_Week_Snapshot
- [ ] **Output Tags (6):** Water_Daily_Liters, Water_Weekly_Liters, Water_Monthly_Liters, Water_Last_Day_Liters, Water_Last_Week_Liters, Water_Last_Month_Liters
- [ ] **Calculation & Timing Tags (2):** Elapsed_Hours_Today, Water_Daily_Rate_LPH
- [ ] **DateTime tags (2):** Water_DateTimeNow (type AOI_DateTimeNow) and Water_Current_DateTime (type Date_Time_Structure)
- [ ] **Control Tags (3):** Manual_Daily_Reset, Manual_Weekly_Reset, Manual_Monthly_Reset
- [ ] All tags created with correct **Radix:** Binary (BOOL), Decimal (DINT), Float (REAL)
- [ ] `PULSE_TO_LITER_SCALE` constant defined in `Utilities` program (meter-specific calibration)
- [ ] Initial values set to 0 or 0.0
- [ ] Optional backup tags (BackUp_Gravy_Pulse, BackUp_Gravy_Last_State, BackUp_Usage_Daily) created only if backup meter will be used
- [ ] Cross-reference against utilities_program.st to verify tag names match exactly (case-sensitive)
- [ ] No tag name typos (RSLogix is case-insensitive but spelling must match exactly)
- [ ] **[Controller Tags]** tree shows all tags organized alphabetically
- [ ] Ready to import `utilities_program.st` into `Utilities` program

---

## 🔍 Tag Reference by STL Routine

### Routine 1: Water_Pulse_Detection
- **Reads:** `Main_Line_Water_Pulse`, `BackUp_Gravy_Pulse`
- **Writes:** `Water_Last_State`, `Water_Raw_Pulse_Count`, `Water_Usage_Daily`, `Water_Daily_Increments`

### Routine 2: Water_Boundary_Rollover
- **Reads:** `Water_Current_DateTime.Day`, `Water_Current_DateTime.Month`, `Last_Day_Snapshot`, `Last_Month_Snapshot`, `Manual_Daily_Reset`, `Manual_Weekly_Reset`, `Manual_Monthly_Reset`
- **Writes:** `Water_Usage_Daily`, `Water_Usage_Daily_Last`, `Water_Usage_Weekly`, `Water_Usage_Weekly_Last`, `Water_Usage_Monthly`, `Water_Usage_Monthly_Last`, `Last_Day_Snapshot`, `Last_Month_Snapshot`, `Last_Week_Snapshot`, and the three manual reset bits
- **Requires:** AOI_DateTimeNow (call instruction). Does **not** use `Current_Week_of_Year` or `Current_Month`.

### Routine 3: Water_Unit_Conversion
- **Reads:** `Water_Usage_Daily`, `Water_Usage_Weekly`, `Water_Usage_Monthly`, `Water_Usage_Daily_Last`, `Water_Usage_Weekly_Last`, `Water_Usage_Monthly_Last`, `Elapsed_Hours_Today`, `PULSE_TO_LITER_SCALE`
- **Writes:** `Water_Daily_Liters`, `Water_Weekly_Liters`, `Water_Monthly_Liters`, `Water_Last_Day_Liters`, `Water_Last_Week_Liters`, `Water_Last_Month_Liters`, `Water_Daily_Rate_LPH`

---

## 🎯 Critical Configuration

**Before running the program, you MUST:**

1. **Connect `Main_Line_Water_Pulse` to PLC input**
   - Meter pulse → 24VDC input module (e.g., I:x.y)
   - Create analog tag mapping if using fast input module

2. **Calibrate `PULSE_TO_LITER_SCALE`**
   - Check water meter specification sheet
   - Example: If meter spec says "1000 pulses = 1 liter", then `PULSE_TO_LITER_SCALE = 0.001`
   - Default: `PULSE_TO_LITER_SCALE = 1.0` (1 pulse = 1 liter)
   - **Update in constants after determining actual calibration**

3. **Verify AOI_DateTimeNow is imported**
   - Check **[Add-On Instructions]** in Controller tree
   - Must be present for routine to work

---

**✅ Status:** Ready for Copy/Paste into RSLogix  
**Last Updated:** 2026-11-02  
**Next Step:** Follow [IMPLEMENTATION_CHECKLIST.md](./IMPLEMENTATION_CHECKLIST.md) Phase 2 to create these tags in RSLogix
