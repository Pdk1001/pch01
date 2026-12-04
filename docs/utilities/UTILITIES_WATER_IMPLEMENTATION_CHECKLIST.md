# Water Utilities Implementation Checklist

**Created:** 2026-10-20 07:53 SAST  
**Last verified:** 2026-10-20 07:53 SAST  
**Status:** Ready for Use

---

## Phase 1: Core Implementation (Week 1)

### Planning & Kickoff
- [ ] Review all 5 documentation files
- [ ] Schedule 1-hour team kickoff
- [ ] Obtain water meter calibration specs from manufacturer
- [ ] Allocate automation engineer (40 hours)
- [ ] Get meter pulse input wiring diagram
- [ ] Identify available digital input slot on ControlLogix

### RSLogix 5000 Development
- [ ] Open MN02_High_Speed_Tasks.L5X for editing
- [ ] Create new `Utilities` program (Standard type)
- [ ] Add all 40+ Controller Tags:
  - [ ] 2 Input tags (BOOL)
  - [ ] 3 Accumulator tags (DINT)
  - [ ] 3 Snapshot tags (DINT)
  - [ ] 7 Display tags (REAL)
  - [ ] 7 Time tracking tags (INT)
  - [ ] 5 Configuration tags (BOOL/REAL)
- [ ] Create `Main` routine (Ladder, 3 JSR calls)
- [ ] Create `Water_Pulse_Detection` routine (STL)
  - [ ] Implement edge detection logic
  - [ ] Test pulse state capture
- [ ] Create `Water_Boundary_Rollover` routine (STL)
  - [ ] Implement day boundary detection
  - [ ] Implement week boundary detection
  - [ ] Implement month boundary detection
  - [ ] Implement snapshot logic
- [ ] Create `Water_Unit_Conversion` routine (STL)
  - [ ] Implement pulse-to-liter conversion
  - [ ] Implement rate calculation (L/hr)
  - [ ] Implement snapshot conversions
- [ ] Compile project → verify NO errors

### Pulse Input Wiring & Configuration
- [ ] Confirm water meter pulse output (signal type, voltage)
- [ ] Identify available digital input module and slot
- [ ] Wire meter pulse output to digital input
- [ ] Configure digital input in ControlLogix:
  - [ ] Set to "Input" mode
  - [ ] Enable input filter if available (50ms debounce)
  - [ ] Assign to tag: `Main_Line_Water_Pulse`
- [ ] Verify wiring continuity (multimeter)
- [ ] Test with manual pulse (push input or short circuit test)

### Basic Functionality Testing
- [ ] Download program to ControlLogix
- [ ] Open Data Monitor on `Utilities` program
- [ ] Manually activate water pump (10 seconds)
- [ ] Verify `Water_Raw_Pulse_Count` increments
  - [ ] Expected: ~10-50 pulses (depends on flow rate)
  - [ ] Actual: _______ (record here)
- [ ] Verify `Water_Usage_Daily` increments in sync
- [ ] Stop pump; verify counters stop incrementing
- [ ] Manually pulse input (if using test button):
  - [ ] Verify 1 pulse → 1 count (no doubles)
  - [ ] Verify 10 pulses → exactly 10 counts

### Meter Calibration (Critical Step)
- [ ] Prepare test setup:
  - [ ] Get measuring container (50L+ recommended)
  - [ ] Place on scale (if available)
  - [ ] Connect to water fill line
- [ ] Reset counters: `Water_Raw_Pulse_Count := 0`
- [ ] **Test 1:**
  - [ ] Fill container with known volume: ______ L
  - [ ] Record final pulse count: ______ pulses
  - [ ] Calculate scale: ______ L ÷ ______ pulses = _______ L/pulse
- [ ] **Test 2 (Repeat for validation):**
  - [ ] Reset counters
  - [ ] Fill volume: ______ L
  - [ ] Record pulse count: ______ pulses
  - [ ] Calculate scale: ______ L ÷ ______ pulses = _______ L/pulse
- [ ] **Test 3 (Third validation):**
  - [ ] Reset counters
  - [ ] Fill volume: ______ L
  - [ ] Record pulse count: ______ pulses
  - [ ] Calculate scale: ______ L ÷ ______ pulses = _______ L/pulse
- [ ] Average the three scales: ( _____ + _____ + _____ ) ÷ 3 = **_______**
- [ ] Update tag: `PULSE_TO_LITER_SCALE := [calculated average]`
- [ ] Document calibration in log:
  - [ ] Date: __________
  - [ ] Time: __________
  - [ ] Meter ID: __________
  - [ ] Three tests: ________, ________, ________
  - [ ] Final scale: **__________**
  - [ ] Signed by: __________

### Unit Conversion Verification
- [ ] Monitor `Water_Usage_Daily` and `Water_Daily_Liters` simultaneously
- [ ] Manually fill known volume (e.g., 50 L)
- [ ] Verify display:
  - [ ] `Water_Usage_Daily` = ______ (pulses)
  - [ ] `Water_Daily_Liters` = ______ (calculated)
  - [ ] Difference from actual: _______ %
  - [ ] Must be within 2% tolerance
- [ ] If not within tolerance, re-check calibration scale

### Phase 1 Sign-Off
- [ ] All tags created and tagged correctly
- [ ] All routines compiled with no errors
- [ ] Pulse input responding to water flow
- [ ] Calibration completed and documented
- [ ] Unit conversion accurate within 2%
- [ ] Data Monitor shows live tag updates
- [ ] Automation Engineer sign-off: __________ Date: __________
- [ ] Proceed to Phase 2: ☐ Yes   ☐ No (if no, document issues)

---

## Phase 2: Time-Based Logic Testing (3-5 Days)

### Day Boundary Rollover Testing
- [ ] Set system time to 23:59:55 (5 seconds before midnight)
- [ ] Set `Water_Usage_Daily := 250` (simulate day's usage)
- [ ] Watch system clock advance to 00:00:01 (next day)
- [ ] Verify immediately after rollover:
  - [ ] `Water_Usage_Daily_Last = 250` ✓
  - [ ] `Water_Usage_Daily = 0` ✓
  - [ ] `Last_Day_Snapshot = [new day number]` ✓
  - [ ] `Water_Usage_Weekly >= 250` ✓
- [ ] Check conversion:
  - [ ] `Water_Last_Day_Liters = 250 × SCALE = _______ L` ✓
- [ ] Documentation: Snapshot test passed on [date] at [time]

### Week Boundary Rollover Testing
- [ ] Set system time to end of week (Sunday 23:59:55)
- [ ] Set `Water_Usage_Weekly := 1000` (simulate week's usage)
- [ ] Watch system clock advance to Monday 00:00:01
- [ ] Verify immediately after rollover:
  - [ ] `Water_Usage_Weekly_Last = 1000` ✓
  - [ ] `Water_Usage_Weekly = 0` ✓
  - [ ] `Last_Week_Snapshot = [new week number]` ✓
  - [ ] `Water_Usage_Monthly >= 1000` ✓
- [ ] Check conversion:
  - [ ] `Water_Last_Week_Liters = 1000 × SCALE = _______ L` ✓

### Month Boundary Rollover Testing
- [ ] Set system time to end of month (last day 23:59:55)
- [ ] Set `Water_Usage_Monthly := 5000` (simulate month's usage)
- [ ] Watch system clock advance to 1st of next month 00:00:01
- [ ] Verify immediately after rollover:
  - [ ] `Water_Usage_Monthly_Last = 5000` ✓
  - [ ] `Water_Usage_Monthly = 0` ✓
  - [ ] `Last_Month_Snapshot = [new month number]` ✓
- [ ] Check conversion:
  - [ ] `Water_Last_Month_Liters = 5000 × SCALE = _______ L` ✓

### Manual Reset Testing
- [ ] Set `Manual_Daily_Reset := 1`
- [ ] Verify next scan: `Water_Usage_Daily = 0` ✓
- [ ] Verify tag auto-clears: `Manual_Daily_Reset = 0` ✓
- [ ] Repeat for `Manual_Weekly_Reset` ✓
- [ ] Repeat for `Manual_Monthly_Reset` ✓

### Rate Calculation Testing
- [ ] Activate pump at constant known flow rate
- [ ] Wait 1 hour (or simulate time advance)
- [ ] Calculate expected: `Daily_Liters ÷ Elapsed_Hours = Rate`
- [ ] Verify `Water_Daily_Rate_LPH` is within 5% of calculated
- [ ] Document test results:
  - [ ] Expected rate: _______ L/hr
  - [ ] Displayed rate: _______ L/hr
  - [ ] Error: _______ %

### Phase 2 Sign-Off
- [ ] Day boundary tested and working
- [ ] Week boundary tested and working
- [ ] Month boundary tested and working
- [ ] Manual resets functioning
- [ ] Rate calculation accurate
- [ ] All edge cases handled gracefully
- [ ] Automation Engineer sign-off: __________ Date: __________
- [ ] Proceed to Phase 3: ☐ Yes   ☐ No

---

## Phase 3: HMI Integration (3-5 Days)

### Dashboard Design
- [ ] Sketch Utilities section layout on paper
- [ ] Approved by: __________ Date: __________
- [ ] Identify HMI platform:
  - [ ] FactoryTalk View SE
  - [ ] Panel View Plus
  - [ ] Web-based (ASP.NET/PHP)
  - [ ] Other: __________

### FactoryTalk View SE (if applicable)
- [ ] Create or edit screen: `Utilities_Water.vsd`
- [ ] Add Text Display objects:
  - [ ] `Water_Daily_Liters` (format: .1 decimals, units: "L")
  - [ ] `Water_Weekly_Liters` (format: .1 decimals, units: "L")
  - [ ] `Water_Monthly_Liters` (format: .1 decimals, units: "L")
  - [ ] `Water_Daily_Rate_LPH` (format: .2 decimals, units: "L/hr")
- [ ] Add Numeric Input objects (for comparison view):
  - [ ] `Water_Last_Day_Liters` (read-only display)
  - [ ] `Water_Last_Week_Liters` (read-only display)
  - [ ] `Water_Last_Month_Liters` (read-only display)
- [ ] Add Push Buttons:
  - [ ] "Manual Reset Daily" → Sets `Manual_Daily_Reset := 1`
  - [ ] "Export to CSV" → Triggers export routine (if available)
- [ ] Add trend charts:
  - [ ] 24-hour trend of `Water_Daily_Rate_LPH`
  - [ ] Weekly bar chart of daily totals
  - [ ] Monthly trend of daily averages
- [ ] Test all display updates in real-time
- [ ] Verify values match controller tags ± 0.1 L

### Panel View Plus (if applicable)
- [ ] Create or edit screen: `Utilities_Water`
- [ ] Add Numeric objects and configure:
  - [ ] Tag binding to each display tag
  - [ ] Min/Max ranges appropriate
  - [ ] Format to 1-2 decimal places
  - [ ] Display units (L, L/hr, etc.)
- [ ] Add buttons for resets (if supported)
- [ ] Test online; verify tag updates

### Web Dashboard (if applicable)
- [ ] Create API endpoint: `/api/tags/water`
- [ ] Returns JSON:
  ```json
  {
    "Water_Daily_Liters": 1247.3,
    "Water_Weekly_Liters": 8650.2,
    "Water_Monthly_Liters": 45320.1,
    "Water_Daily_Rate_LPH": 3.2,
    "Water_Last_Day_Liters": 1106.5,
    "Water_Last_Week_Liters": 9120.4,
    "Water_Last_Month_Liters": 42180.7
  }
  ```
- [ ] Create HTML page: `utilities.html`
  - [ ] Display boxes for Daily/Weekly/Monthly
  - [ ] Show rate with icon (↑ or ↓)
  - [ ] Show comparison vs. previous period
  - [ ] Auto-refresh every 5 seconds
- [ ] Test in web browser
- [ ] Verify responsive design (mobile-friendly)

### HMI Testing
- [ ] Activate water pump for 10 minutes
- [ ] Monitor display in real-time
- [ ] Verify values update immediately (< 1 sec delay)
- [ ] Verify format consistent (decimals, units)
- [ ] Test manual reset button:
  - [ ] Click "Manual Reset Daily"
  - [ ] Verify `Water_Usage_Daily` clears in controller
  - [ ] Verify display shows 0.0 L
- [ ] Take screenshot of final Utilities dashboard
- [ ] Attach to sign-off documentation

### Phase 3 Sign-Off
- [ ] HMI screen created and formatted
- [ ] All 7 display tags wired to HMI
- [ ] Real-time updates verified (< 1 second)
- [ ] Manual reset button functional
- [ ] Comparison metrics (vs. yesterday, etc.) working
- [ ] Rate display accurate
- [ ] Screenshots captured
- [ ] Process Owner sign-off: __________ Date: __________
- [ ] Proceed to Phase 4: ☐ Yes   ☐ No

---

## Phase 4: Production Deployment (1-2 Days)

### Documentation & Knowledge Transfer
- [ ] Update [DOCUMENTATION_INDEX.md](DOCUMENTATION_INDEX.md) to reference Utilities docs
- [ ] Create ops manual: "Utilities Water Dashboard - Operator Guide"
- [ ] Train 2+ operators on:
  - [ ] How to read the dashboard
  - [ ] What values are normal
  - [ ] How to reset (and when)
  - [ ] How to troubleshoot display issues
  - [ ] How to export data
- [ ] Document calibration constant in permanent location:
  - [ ] Controller comments
  - [ ] Meter nameplate photo
  - [ ] Calibration log spreadsheet
- [ ] Create backup/recovery plan

### Final Validation (Live System)
- [ ] Enable `Water_Meter_Enabled := 1` in production
- [ ] Run for 8 hours minimum:
  - [ ] Monitor data quality (no jumps, no dropouts)
  - [ ] Verify calculations vs. manual meter checks
  - [ ] Confirm HMI display stable and responsive
  - [ ] Check for any tag value anomalies
- [ ] Document any anomalies
- [ ] Compare live consumption with expected baseline:
  - [ ] Expected daily: _______ L
  - [ ] Actual daily: _______ L
  - [ ] Variance: _______ %
  - [ ] Acceptable? ☐ Yes ☐ No

### System Hand-Off
- [ ] All documentation complete and accessible
- [ ] Training completed (names & dates of attendees):
  - [ ] __________ __________
  - [ ] __________ __________
  - [ ] __________ __________
- [ ] Troubleshooting guide printed and posted at HMI terminal
- [ ] Contact info for automation support visible
- [ ] Database logging tested (if Phase 2 approved)
- [ ] Backups configured
- [ ] Maintenance schedule established (recalibration: annually)

### Phase 4 Sign-Off
- [ ] All phases completed successfully
- [ ] Production system stable for 8+ hours
- [ ] Operators trained and confident
- [ ] Documentation complete
- [ ] Data quality validated
- [ ] Project Manager sign-off: __________ Date: __________
- [ ] **PROJECT COMPLETE** ✓

---

## Post-Deployment Monitoring (Weeks 2-4)

### Weekly Health Checks
- [ ] Week 1 (Oct 20-27):
  - [ ] Monitor data daily
  - [ ] Verify daily resets on schedule
  - [ ] Spot-check liters display vs. manual meter
  - [ ] Confidence level: ☐ Low ☐ Medium ☐ High
  
- [ ] Week 2 (Oct 27-Nov 3):
  - [ ] Verify week boundary snapshot
  - [ ] Compare weekly total vs. manual records
  - [ ] Check rate trends (should be stable)
  - [ ] Confidence level: ☐ Low ☐ Medium ☐ High
  
- [ ] Week 3 (Nov 3-10):
  - [ ] Monitor rate anomalies (alert if > 150% avg)
  - [ ] Test data export to CSV
  - [ ] Prepare month-end report
  - [ ] Confidence level: ☐ Low ☐ Medium ☐ High
  
- [ ] Week 4 (Nov 10-17):
  - [ ] Verify month boundary snapshot
  - [ ] Validate entire month's data
  - [ ] Compare vs. previous month
  - [ ] Confidence level: ☐ Low ☐ Medium ☐ High

### Month-End Report
- [ ] Prepare summary:
  - [ ] Total water used this month: _______ L
  - [ ] Daily average: _______ L
  - [ ] Highest day: _______ L (Date: ________)
  - [ ] Lowest day: _______ L (Date: ________)
  - [ ] Anomalies noted: __________
- [ ] Compare to previous month:
  - [ ] % change: _______ %
  - [ ] Trend: ☐ Up ☐ Down ☐ Stable
- [ ] Sign & file report

### Issues Log
Document any issues encountered:

| Date | Issue | Resolution | Status |
|------|-------|-----------|--------|
| ____ | ____________________ | ____________________ | ☐ Resolved |
| ____ | ____________________ | ____________________ | ☐ Resolved |
| ____ | ____________________ | ____________________ | ☐ Resolved |

---

## Optional: Phase 5 — Extended Functionality

*Only if Phase 1-4 approved and operating smoothly*

### Database Logging (PostgreSQL/SQLite)
- [ ] Create `utilities_water_daily` table
- [ ] Add snapshot logging to Water_Boundary_Rollover routine
- [ ] Test: Log daily snapshot at midnight
- [ ] Verify database retention

### Historical Trending
- [ ] Query database for 30-day history
- [ ] Plot water usage chart (daily bars)
- [ ] Calculate moving average (7-day, 30-day)
- [ ] Identify peak usage days

### Anomaly Detection & Alerts
- [ ] Calculate baseline usage (first 2 weeks)
- [ ] Set threshold: baseline × 1.5
- [ ] Implement alert: if rate > threshold, notify operator
- [ ] Test alert with manual spike

### Extension to Other Utilities
- [ ] Create similar program for steam usage
- [ ] Create similar program for compressed air
- [ ] Create unified "Utilities Dashboard" aggregating all three
- [ ] Implement cost calculation ($ per liter, per hour, per day)

---

## Notes & Issues

```
[Use this space for observations, lessons learned, non-blocking issues]

_________________________________________________________________

_________________________________________________________________

_________________________________________________________________

_________________________________________________________________
```

---

## Sign-Off & Approval

| Role | Name | Signature | Date | Status |
|------|------|-----------|------|--------|
| Automation Engineer | __________ | __________ | ____ | ☐ Approved |
| Process Owner | __________ | __________ | ____ | ☐ Approved |
| Operations Manager | __________ | __________ | ____ | ☐ Approved |
| Project Manager | __________ | __________ | ____ | ☐ Approved |

---

**Checklist Version:** 1.0  
**Print Date:** __________  
**Project Status:** ☐ Planning ☐ Phase 1 ☐ Phase 2 ☐ Phase 3 ☐ Phase 4 ☐ Complete
