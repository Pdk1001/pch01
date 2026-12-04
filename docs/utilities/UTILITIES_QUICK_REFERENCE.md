# Utilities Water Usage — Quick Reference Card

**Created:** 2026-10-20 07:53 SAST  
**Last verified:** 2026-10-20 07:53 SAST  

---

## Tag Summary

### Input Tags (Connect to I/O)
| Tag Name | Type | Source | Purpose |
|----------|------|--------|---------|
| `Main_Line_Water_Pulse` | BOOL | Water meter (digital input) | Primary water pulse input |
| `BackUp_Gravy_Pulse` | BOOL | Backup meter (digital input) | Fallback pulse for gravy tanks |

### Accumulator Tags (Updated by program)
| Tag Name | Type | Range | Updates Every |
|----------|------|-------|----------------|
| `Water_Usage_Daily` | DINT | 0–999,999 | 1 per pulse |
| `Water_Usage_Weekly` | DINT | 0–9,999,999 | 1 per pulse + daily snapshot |
| `Water_Usage_Monthly` | DINT | 0–99,999,999 | 1 per pulse + weekly snapshot |

### Display Tags (For HMI)
| Tag Name | Type | Formula | Units |
|----------|------|---------|-------|
| `Water_Daily_Liters` | REAL | Daily × Scale | Liters |
| `Water_Weekly_Liters` | REAL | Weekly × Scale | Liters |
| `Water_Monthly_Liters` | REAL | Monthly × Scale | Liters |
| `Water_Daily_Rate_LPH` | REAL | Daily Liters ÷ Hours | L/hr |

### Configuration Tags
| Tag Name | Type | Typical Value | Notes |
|----------|------|---|---|
| `PULSE_TO_LITER_SCALE` | REAL | 0.5 – 1.0 | **Must be calibrated** |
| `Water_Meter_Enabled` | BOOL | 1 (ON) | Master on/off switch |
| `Manual_Daily_Reset` | BOOL | 0 | Set to 1 to force reset |
| `Manual_Weekly_Reset` | BOOL | 0 | Set to 1 to force reset |
| `Manual_Monthly_Reset` | BOOL | 0 | Set to 1 to force reset |

---

## Program Structure

```
Utilities Program
├─ Main (Ladder)
│  ├─ Call: Water_Pulse_Detection
│  ├─ Call: Water_Boundary_Rollover
│  └─ Call: Water_Unit_Conversion
│
├─ Water_Pulse_Detection (STL)
│  └─ Detects rising edge, increments counter
│
├─ Water_Boundary_Rollover (STL)
│  └─ Snapshots at day/week/month boundaries
│
└─ Water_Unit_Conversion (STL)
   └─ Converts pulses to liters, calculates rate
```

---

## Calibration (1-Time Setup)

### Quick Calibration Procedure

1. **Prepare:**
   - Get measuring container (50L recommended)
   - Activate water pump
   - Record total pulses and volume

2. **Calculate:**
   ```
   PULSE_TO_LITER_SCALE = Volume_Liters / Pulse_Count
   
   Example: 50 L ÷ 100 pulses = 0.5 L/pulse
   ```

3. **Set & Verify:**
   ```
   Set tag: PULSE_TO_LITER_SCALE := 0.5
   Repeat test 3 times, average results
   ```

### Common Scale Factors

| Meter Type | Scale Factor | Flow Range |
|---|---|---|
| Standard paddle wheel | 0.3 – 0.5 | 10-100 GPM |
| Turbine meter | 0.05 – 0.2 | 1-50 GPM |
| Gear meter | 0.01 – 0.1 | <10 GPM |

---

## Testing Checklist

### Before Going Live

- [ ] **Pulse Input:** Water pump → Pulse increments `Water_Raw_Pulse_Count`
- [ ] **Accumulation:** 10 pulses → `Water_Usage_Daily` = 10
- [ ] **Conversion:** `Water_Usage_Daily` = 100, Scale = 0.5 → Liters = 50.0
- [ ] **Day Rollover:** Midnight → `Water_Usage_Daily_Last` updates, Daily resets
- [ ] **Manual Reset:** Set `Manual_Daily_Reset := 1` → Daily clears to 0
- [ ] **Rate Display:** Run for 1 hour, verify `Water_Daily_Rate_LPH` is reasonable

### Live Verification

1. **Run pump for 10 minutes at known flow rate**
   - Example: Pump = 100 L/min → Expected: 1000 L in 10 min
   - Check `Water_Daily_Liters` display

2. **Compare with manual meter reading**
   - Difference should be < 5%

3. **Monitor overnight**
   - Verify day boundary snapshot at 00:00:00

---

## Key Formulas

```
╔══════════════════════════════════════════════════════╗
║ ACCUMULATION                                         ║
║ Water_Usage_Daily = ∑ (pulse counts from start)     ║
║ Water_Usage_Weekly = ∑ (yesterday + today)          ║
║ Water_Usage_Monthly = ∑ (each week)                 ║
╠══════════════════════════════════════════════════════╣
║ CONVERSION                                           ║
║ Liters = Pulses × PULSE_TO_LITER_SCALE             ║
║ Rate (L/hr) = Daily_Liters ÷ Elapsed_Hours         ║
╠══════════════════════════════════════════════════════╣
║ SNAPSHOTS (Automatic)                               ║
║ On Day Change   → Daily_Last = Daily; Daily = 0     ║
║ On Week Change  → Weekly_Last = Weekly; Weekly = 0  ║
║ On Month Change → Monthly_Last = Monthly; Monthly=0 ║
╚══════════════════════════════════════════════════════╝
```

---

## Troubleshooting

| Problem | Check | Fix |
|---------|-------|-----|
| Pulse not counting | `Main_Line_Water_Pulse` input? | Verify wiring to digital input |
| Wrong liter display | `PULSE_TO_LITER_SCALE` calibrated? | Re-run calibration test |
| Daily doesn't reset | Day boundary detected? | Verify system clock enabled |
| Rate showing zero | `Elapsed_Hours_Today > 0`? | System time synced? |
| Data lost on reboot | Backup logs configured? | Consider SD card or database logging |

---

## Implementation Timeline

| Phase | Duration | Tasks |
|-------|----------|-------|
| 1 | 2 days | Create tags, Utilities program, compile, test pulse input |
| 2 | 1 day | Calibrate meter, verify accumulation |
| 3 | 1 day | Test day/week/month rollover offline |
| 4 | 2 days | Live testing, rate verification, HMI integration |
| 5 | 1 day | Documentation, training, deploy to production |
| **Total** | **~1 week** | Ready for operations |

---

## HMI Display Template

### Utilities Section (Suggested Layout)

```
┌─────────────────────────────────────────┐
│        WATER USAGE — UTILITIES          │
├─────────────────────────────────────────┤
│                                         │
│ TODAY:    1,247 L  @3.2 L/hr            │
│ WEEK:     8,650 L  (vs last: -5%)       │
│ MONTH:   45,320 L  Avg: 2,266 L/day    │
│                                         │
│ Yesterday: 1,106 L  Last Week: 9,120 L │
│                                         │
├─────────────────────────────────────────┤
│ [Manual Reset Daily]  [Export Report]   │
└─────────────────────────────────────────┘
```

---

## Scaling & Extensions

### Add More Utilities

Use same pattern for:
- **Steam usage** → `Steam_Usage_Daily/Weekly/Monthly`
- **Compressed air** → `Air_Usage_Daily/Weekly/Monthly`
- **Natural gas** → `Gas_Usage_Daily/Weekly/Monthly`

Each gets own pulse input + conversion routine.

### Database Logging

Extend `Water_Boundary_Rollover` to log snapshots:

```sql
INSERT INTO utilities_water_daily 
  (date, daily_pulses, daily_liters, week_liters, month_liters)
VALUES (GetDate(), Water_Usage_Daily_Last, Water_Last_Day_Liters, ...);
```

---

## Reference Documents

- **Full Analysis:** [WATER_USAGE_ANALYSIS.md](WATER_USAGE_ANALYSIS.md)
- **Implementation Guide:** [UTILITIES_STL_IMPLEMENTATION_GUIDE.md](UTILITIES_STL_IMPLEMENTATION_GUIDE.md)
- **Current System:** [MN02_High_Speed_Tasks.L5X](../L5K/MN02_High_Speed_Tasks.L5X)

---

## Support Contact

For questions on implementation, meter calibration, or HMI design:
- **Automation Engineer:** [Contact]
- **Meter Manufacturer Spec Sheet:** [Link to calibration data]

---

**Quick Ref Version:** 1.0 | **Status:** Ready for Use
