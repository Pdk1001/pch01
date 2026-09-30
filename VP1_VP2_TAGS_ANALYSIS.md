# VP1 & VP2 PLC Tags Analysis

## Tag Structure Overview

Based on PCH01.csv, here are all the VP1 and VP2 tags:

### 🔴 **Status Tags (Real-time BOOL)**
| Tag Name | Description | Data Type |
|----------|-------------|-----------|
| VP1_Running | Volpak 1 Filler Running | BOOL |
| VP1_Stopped | Volpak 1 Filler Stopped | BOOL |
| VP2_Running | Volpak 2 Filler Running | BOOL |
| VP2_Stopped | Volpak 2 Filler Stopped | BOOL |

### 📊 **Day Shift (DS) Tags - Arrays [1-31]**
Each array index represents a day of the month.

#### VP1 Day Shift:
- `VP1_DS_Runtime[1-31]` - Runtime in milliseconds for each day
- `VP1_DS_Downtime[1-31]` - Downtime in milliseconds for each day  
- `VP1_DS_Pouches[1-31]` - Pouch count for each day

#### VP2 Day Shift:
- `VP2_DS_Runtime[1-31]` - Runtime in milliseconds for each day
- `VP2_DS_Downtime[1-31]` - Downtime in milliseconds for each day
- `VP2_DS_Pouches[1-31]` - Pouch count for each day

### 🌙 **Night Shift (NS) Tags - Arrays [1-31]**
Each array index represents a day of the month.

#### VP1 Night Shift:
- `VP1_NS_Runtime[1-31]` - Runtime in milliseconds for each day
- `VP1_NS_Downtime[1-31]` - Downtime in milliseconds for each day
- `VP1_NS_Pouches[1-31]` - Pouch count for each day

#### VP2 Night Shift:
- `VP2_NS_Runtime[1-31]` - Runtime in milliseconds for each day
- `VP2_NS_Downtime[1-31]` - Downtime in milliseconds for each day
- `VP2_NS_Pouches[1-31]` - Pouch count for each day

## Tag Count Summary
- **Status tags:** 4 (2 per machine)
- **Day Shift arrays:** 186 tags (31 days × 3 metrics × 2 machines)
- **Night Shift arrays:** 186 tags (31 days × 3 metrics × 2 machines)
- **Total VP1/VP2 tags:** 376 tags

## ⚠️ Critical Discovery

The array tags use **day-of-month indexing** (1-31), NOT day-of-week.

**This means:**
- `VP1_DS_Runtime[5]` = Total runtime for the 5th day of THIS month
- Values are **cumulative for that specific calendar day**
- On August 5th, index [5] contains today's accumulated data

**Example for August 5, 2026 (Day Shift):**
- `VP1_DS_Runtime[5]` = runtime accumulated so far today
- `VP1_DS_Pouches[5]` = pouches produced so far today
- `VP1_DS_Downtime[5]` = downtime accumulated so far today

## 🎯 How to Use for Current Shift Display

To show **current shift** metrics on the operator dashboard:

1. **Get current day of month:** (e.g., today is day 5)
2. **Read the corresponding index:**
   - Runtime: `VP1_DS_Runtime[5]` ÷ 3,600,000 = hours
   - Pouches: `VP1_DS_Pouches[5]`
   - Downtime: `VP1_DS_Downtime[5]` ÷ 60,000 = minutes
3. **Calculate efficiency:** Runtime ÷ (Runtime + Downtime) × 100%

**This is VERY different from the previous assumption!** 
The tags contain **today's shift data**, not cumulative historical data.

## Next Steps
1. Update JavaScript to extract current day-of-month
2. Read the correct array index for today
3. Display live current shift metrics
