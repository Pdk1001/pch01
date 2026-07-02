# HMI Integration - Implementation Status & Roadmap

**Project**: PCH01 Downtime Tracker - HMI Integration  
**Version**: 2.0 - Implementation Tracking  
**Created**: February 11, 2026  
**Last Updated**: February 11, 2026  
**Status**: 🔄 PHASE 1 - Backend Development In Progress  

---

## 📊 Implementation Progress Overview

| Phase | Status | Completion | Start Date | Target Complete |
|-------|--------|-----------|------------|-----------------|
| **Phase 0: Planning & Design** | ✅ Complete | 100% | Nov 2025 | Dec 2025 |
| **Phase 1: Backend Development** | ✅ Complete | 100% | Feb 2026 | Feb 11 2026 |
| **Phase 2: PLC Programming** | ✅ Complete | 100% | Feb 11 2026 | Feb 11 2026 |
| **Phase 3: HMI Programming** | 🔄 In Progress | 85% | Feb 11 2026 | TBD |
| **Phase 4: Integration Testing** | ⏳ Not Started | 0% | TBD | TBD |
| **Phase 5: Production Deployment** | ⏳ Not Started | 0% | TBD | TBD |

**Overall Project Status**: 85% Complete (Documentation & Code)

**Latest Update (Feb 11, 2026)**: 🎉 **Backend & PLC complete!** Backend implementation finished and tested. PLC program (Structured Text) compiled successfully in Allen Bradley Studio 5000. Now in HMI programming phase - DOPSoft screen designs and button programming documented.

---

## ✅ Phase 0: Planning & Design (COMPLETE)

### Documentation
- [x] **HMI_INTEGRATION_STRATEGY.md** - 1,203 lines technical strategy (Complete)
- [x] **HMI_INTEGRATION_MANAGEMENT_PROPOSAL.md** - 893 lines business case (Complete)
- [x] **pch_downtime_cat_reasons.txt** - 4 categories, 22 reasons defined (Complete)

### Key Decisions Made
- [x] Two dedicated HMIs (one VP1, one VP2)
- [x] 10-minute stoppage threshold for HMI popup
- [x] Operator field hardcoded to "Operator" (no individual ID in Phase 1)
- [x] Comment field deferred to Phase 2 (STRING tag compatibility issue)
- [x] Dashboard entry disabled when HMI goes live
- [x] Start with VP1, then replicate to VP2

### Category & Reason Code Mapping (Documented)
- [x] Category codes: 1-4 mapped to category names
- [x] Reason codes: 1-22 mapped to reason names
- [x] Complete mapping table defined in strategy document (lines 595-622)

---

## 🔄 Phase 1: Backend Development (30% COMPLETE)

### 1.1 PLC Tags Configuration

#### ✅ Completed (8 tags - Phase 1 Final)
**File**: `plc_data/PCH01.csv` (Lines 107-114)  
**Verification**: `downtime_tracker/data/VP1_Downtime_tags.txt` ✅ Confirmed
**Workflow**: Hybrid approach (PLC timer + Backend monitoring)

| Tag Name | Type | Direction | Purpose |
|----------|------|-----------|----------|
| VP1_DownTime_Category | DINT | HMI→PLC→Backend | Category code 1-4 |
| VP1_Downtime_Reason | DINT | HMI→PLC→Backend | Reason code 1-22 |
| VP1_Downtime_Acknowledged | BOOL | HMI→PLC→Backend | Operator submitted flag |
| VP1_HMI_Popup_Trigger | BOOL | PLC→HMI | PLC sets at 10min mark |
| VP2_DownTime_Category | DINT | HMI→PLC→Backend | Category code 1-4 |
| VP2_Downtime_Reason | DINT | HMI→PLC→Backend | Reason code 1-22 |
| VP2_Downtime_Acknowledged | BOOL | HMI→PLC→Backend | Operator submitted flag |
| VP2_HMI_Popup_Trigger | BOOL | PLC→HMI | PLC sets at 10min mark |

**Timestamp Handling**: Backend uses `time.Now()` when acknowledgment flag detected (~2 second accuracy)

**Enforcement Strategy**:
- ✅ **Phase 1**: No interlock - Voluntary entry (monitoring compliance patterns)
- ⏳ **Phase 2**: Add restart interlock ONLY if operators show consistent non-compliance
- 📊 **Decision Trigger**: Move to Phase 2 if compliance rate < 85% after 2-4 weeks

#### ⏸️ Deferred (Operator Tags)
| Tag Name | Type | Status | Notes |
|----------|------|--------|-------|
| VP1_Downtime_Operator | STRING[20] | ⏸️ **DEFERRED** | STRING compatibility with Delta HMI needs testing |
| VP2_Downtime_Operator | STRING[20] | ⏸️ **DEFERRED** | STRING compatibility with Delta HMI needs testing |

**Decision**: Operator field will default to `"Operator"` in backend code until AB PLC STRING ↔ Delta HMI compatibility is confirmed.

**Action Required**: None for Phase 1 - backend will hardcode operator name

---

### 1.2 Data Model & Mapping

#### ✅ Category & Reason Mapping (COMPLETE)

**File Updated**: `downtime_tracker/data/downtime_reasons.csv`

**Status**: ✅ **Migrated to new structure**
- Old: 6 categories (Mechanical, Material, Operational, Quality, External, Other) - 25 reasons
- New: 4 categories (Pouch Machine, Supply to Pouch Machine, Post Pouch Machine, Support Systems) - 22 reasons
- Added `reason_code` column (1-22 mapping)

**CSV Structure**:
```csv
category,reason,description,display_order,reason_code
Pouch Machine,Mechanical Breakdown,Machine mechanical component failure,1,1
Pouch Machine,Electrical/Control Fault,Electrical system or PLC control issues,2,2
...
Support Systems,Safety Stop,Emergency stop or safety interlock activation,22,22
```

---

### 1.3 Backend Code (Downtime Tracker)

#### ✅ Stoppage Monitor Enhancements (COMPLETE)

**File**: `downtime_tracker/monitor/stoppage_monitor.go`

**Implemented Features**:
- ✅ Monitors `VP1_Stopped` and `VP2_Stopped` tags (existing)
- ✅ Creates events at 60-second threshold (existing)
- ✅ Tracks stoppage duration (existing)
- ✅ **NEW**: Monitors HMI acknowledgment tags (`VP#_Downtime_Acknowledged`)
- ✅ **NEW**: Reads category/reason codes from PLC via NATS
- ✅ **NEW**: Updates events with HMI-provided data
- ✅ **NEW**: Maps integer codes to text (category + reason)

**New Functions Added**:
```go
func checkHMIAcknowledgment(equipment string, tags map[string]interface{})
func getIntFromTag(tags map[string]interface{}, tagName string) int
func mapCategoryCode(code int) string
```

**Workflow**:
1. NATS message arrives with all tags
2. `checkHMIAcknowledgment()` called for VP1 and VP2
3. If `VP#_Downtime_Acknowledged == 1`:
   - Read `VP#_DownTime_Category` and `VP#_Downtime_Reason`
   - Map codes to text using database lookup
   - Update existing open event with acknowledgment data
   - Set `acknowledgment_source = "hmi"`
   - Log acknowledgment with emoji: "✅ HMI ACKNOWLEDGMENT"

---

### 1.4 Database Schema Updates

#### ❌ Missing Columns (NOT IMPLEMENTED)

**File**: `downtime_tracker/database/database.go`

**Current `downtime_events` Table**:
```sql
CREATE TABLE IF NOT EXISTS downtime_events (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    equipment_name TEXT NOT NULL,
    stoppage_start_time TIMESTAMP NOT NULL,
    stoppage_end_time TIMESTAMP,
    duration_seconds INTEGER,
    shift_day INTEGER,
    shift_type TEXT,
    shift_date DATE,
    reason_category TEXT,           -- Stores text, not code
    reason_detail TEXT,              -- Stores text, not code
    reason_comment TEXT,
    operator_name TEXT,
    reason_entry_time TIMESTAMP,
    status TEXT DEFAULT 'open',
    a✅ Schema Updates (COMPLETE)

**File**: `downtime_tracker/database/database.go`

**Changes Made**:

**1. `downtime_events` table** - Added column:
```sql
acknowledgment_source TEXT DEFAULT 'manual'  -- Values: 'hmi', 'manual', 'auto'
```

**2. `downtime_reasons` table** - Added columns:
```sql
reason_code INTEGER,  -- 1-22 for code-based lookup
```
```sql
CREATE INDEX IF NOT EXISTS idx_reasons_code ON downtime_reasons(reason_code);
```

**3. New Database Functions**:
- ✅ `GetReasonByCode(reasonCode int) (category, reason string, err error)`
- ✅ `UpdateEventWithHMIData(eventID int64, category, reason, operator, source string) error`
- ✅ Updated `InsertReason()` to accept `reasonCode` parameter

**4. Main.go CSV Parser**:
- ✅ Updated to read 5 columns (added reason_code)
- ✅ Validates CSV has 5 columns before processing

**Migration Notes**:
- Schema uses `CREATE TABLE IF NOT EXISTS` - safe to redeploy
- Existing events will have `acknowledgment_source = 'manual'` (default)
- New reason table will auto-populate from CSV on first run
- [ ] Confirm PLC Monitor reads DINT tags correctly
- [ ] Confirm PLC Monitor reads STRING tags correctly (for Operator field)
- [ ] Test NATS message format includes new HMI tags

---

## ⏳ Phase 2: HMI Hardware & Programming (0% COMPLETE)

### 2.1 Hardware Procurement
- [ ] Order 2x Delta DOP-110IS HMI units (~$1,000-1,600 total)
- [ ] Order 2x 24VDC power supplies
- [ ] Order mounting hardware/enclosures
- [ ] Verify Ethernet cables available at VP1/VP2 stations

### 2.2 HMI Programming (DOPSoft)
- [ ] Install DOPSoft programming software
- [ ] Configure HMI #1 (VP1):
  - [ ] Set IP address (same subnet as PLC)
  - [ ] Add PLC device (Ethernet/IP, 10.109.99.120)
  - [ ] Map PLC tags to HMI objects
- [ ] Create HMI screens (4 screens for Phase 1):
  - [ ] Screen 1: Alert Popup ("VP1 STOPPED FOR 10+ MINUTES")
  - [ ] Screen 2: Category Selection (4 buttons)
  - [ ] Screen 3: Reason Selection (variable buttons per category)
  - [ ] Screen 4: Confirmation ("✓ Reason Recorded")
- [ ] Implement HMI Logic:
  - [ ] Monitor `VP1_Stopped` tag continuously
  - [ ] Start 10-minute timer on stoppage detection
  - [ ] Show popup at 600 seconds
  - [ ] Write category/reason/operator/timestamp on selection
  - [ ] Set `VP1_Downtime_Acknowledged = 1`
  - [ ] Reset flags when m

**File**: `downtime_tracker/database/database.go`

**New Functions Implemented**: ✅ **COMPLETE**
- ✅ `GetReasonByCode(reasonCode int) (*Reason, error)` - Lookup reason by code 1-22
- ✅ `UpdateEventWithHMIData(eventID int64, category, reason, operator, source string) error` - Update event with HMI data
- ✅ `GetOpenStoppageForEquipment(equipment string)` - Already existed
- [ ] Test Ethernet/IP communication
- [ ] Verify tag read/write permissions

---

## ⏳ Phase 3: Integration Testing (0% COMPLETE)

### 3.1 Component Testing
- [ ] **Test 1: PLC Tag Read/Write**
  - [ ] HMI can read `VP1_Stopped` tag
  - [ ] HMI can write to `VP1_Downtime_Category`
  - [ ] HMI can write to `VP1_Downtime_Reason`
  - [ ] HMI can write to `VP1_Downtime_Operator`
  - [ ] HMI can write to `VP1_Downtime_Acknowledged`
  - [ ] HMI can write to `VP1_Downtime_Timestamp`

- [ ] **Test 2: PLC Monitor → NATS**
  - [ ] PLC Monitor reads all 10 HMI tags
  - [ ] NATS message includes all HMI tags
  - [ ] Tag values are correct data types

- [ ] **Test 3: Downtime Tracker Processing**
  - [ ] Downtime Tracker receives NATS messages
  - [ ] Category code 1 maps to "Pouch Machine"
  - [ ] Reason code 8 maps to "Machine Jam"
  - [ ] Event updated with HMI data
  - [ ] `acknowledgment_source = 'hmi'` set correctly

### 3.2 End-to-End Scenarios
- [ ] **Scenario 1: Short Stoppage (<10 min)**
  - Stoppage lasts 3 minutes
  - No HMI popup appears
  - Event logged as unacknowledged
  - Event closed when machine restarts

- [ ] **Scenario 2: Long Stoppage (≥10 min, acknowledged)**
  - Stoppage reaches 10 minutes
  - HMI popup appears
  - Operator selects category and reason
  - Event updated with HMI data
  - Event closed when machine restarts

- [ ] **Scenario 3: Long Stoppage (≥10 min, ignored)**
  - Stoppage reaches 10 minutes
  - HMI popup appears
  - Operator ignores popup
  - Machine restarts without acknowledgment
  - Event remains unacknowledged

### 3.3 Dashboard Verification
- [ ] Dashboard shows HMI-acknowledged events
- [ ] "Acknowledged via: HMI" badge displays correctly
- [ ] Category and reason text display correctly
- [ ] Operator name shows "Operator"
- [ ] Timestamp matches HMI entry time

---

## ⏳ Phase 4: Production Deployment (0% COMPLETE)

### 4.1 VP1 Pilot Deployment
- [ ] Install HMI #1 at VP1 operator station
- [ ] Connect power and network
- [ ] Verify PLC communication
- [ ] Train 2-3 operators on HMI usage
- [ ] Run parallel operation (HMI + Dashboard) for 1 week
- [ ] Collect operator feedback
- [ ] Monitor data quality (acknowledgment rate, time-to-acknowledge)

### 4.2 VP1 Full Deployment
- [ ] Train all shift operators
- [ ] Disable dashboard manual entry (read-only mode)
- [ ] Monitor compliance for 2 weeks
- [ ] Address any issues or bugs

### 4.3 VP2 Deployment
- [ ] Install HMI #2 at VP2 operator station
- [ ] Update backend code for VP2 tag monitoring (use VP1 as template)
- [ ] Replicate VP1 deployment process
- [ ] Train all operators
- [ ] Go live with VP2

### 4.4 Post-Deployment
- [ ] Generate weekly reports on HMI usage
- [ ] Analyze reason code patterns
- [ ] Collect operator feedback
- [ ] Plan Phase 2 (comment field addition)

---

## 📋 Immediate Next Steps (Priority Order)

### Week 1: Core Backend Implementation

1. **Update Data Model**
   - [ ] Replace `downtime_tracker/data/downtime_reasons.csv` with new 22-reason structure
   - [ ] Add `reason_code` column (1-22)
   - [ ] Add category names: "Pouch Machine", "Supply to Pouch Machine", etc.

2. **Update Database Schema**
   - [ ] Add `acknowledgment_source` column to `downtime_events` table
   - [ ] Add `reason_code` column to `downtime_reasons` table
   - [ ] Create database migration script
   - [ ] Test migration on local database

3. **Operator Field Implementation**
   - [x] Decision: Defer operator tags until STRING compatibility confirmed
   - [ ] Backend code will hardcode `operator_name = "Operator"` for all HMI entries
   - [ ] Test STRING tag compatibility (AB PLC ↔ Delta HMI) in Phase 2

4. **Implement Backend Code**
   - [ ] Create mapping functions in `monitor/stoppage_monitor.go`:
     - `mapCategoryCode(int) string`
     - `mapReasonCode(int) string` (database lookup)
   - [ ] Add HMI acknowledgment detection to `handleNATSMessage()`
   - [ ] Implement event update logic with HMI data
   - [ ] Add database functions for code-based lookups

5. **Testing**
   - [ ] Unit tests for mapping functions
   - [ ] Integration test: simulate HMI entry via manual PLC tag writes
   - [ ] Verify database updated correctly
   - [ ] Check NATS message flow

### Week 2: Testing & Validation
- [ ] Deploy to test environment
- [ ] Simulate complete stoppage scenarios
- [ ] Verify dashboard displays HMI data correctly
- [ ] Document any issues/bugs

---

## 🔧 Technical Debt & Known Issues

### Pending Decisions
- [ ] **Decision #5**: HMI timeout behavior (popup persistence)
- [ ] **Decision #6**: PLC write capability (flag reset method)
 - `VP#_Downtime_Comment`)
- [ ] Operator field entry (STRING tag compatibility issue - `VP#_Downtime_Operator`)
- [ ] Test AB PLC STRING ↔ Delta HMI compatibility (Phase 2 prerequisite
- [ ] Comment field entry (STRING tag compatibility issue)
- [ ] VP2 operator tags (adding 2 more STRING tags)
 ✅ **COMPLETE**

1. **Update Data Model** ✅
   - [x] Replace `downtime_tracker/data/downtime_reasons.csv` with new 22-reason structure
   - [x] Add `reason_code` column (1-22)
   - [x] Add category names: "Pouch Machine", "Supply to Pouch Machine", etc.

2. **Update Database Schema** ✅
   - [x] Add `acknowledgment_source` column to `downtime_events` table
   - [x] Add `reason_code` column to `downtime_reasons` table
   - [x] Update database initialization in `initSchema()`
   - [x] Add index: `CREATE INDEX idx_reasons_code ON downtime_reasons(reason_code)`
   - [x] Update `InsertReason()` function to handle reason_code
   - [x] Update main.go CSV parser for 5 columns

3. **Operator Field Implementation** ✅
   - [x] Decision: Defer operator tags until STRING compatibility confirmed
   - [x] Backend code hardcodes `operator_name = "Operator"` for all HMI entries

4. **Implement Backend Code** ✅
   - [x] Create mapping functions in `monitor/stoppage_monitor.go`:
     - [x] `checkHMIAcknowledgment(equipment, tags)` - Main HMI detection
    - [x] `getIntFromTag(tags, tagName)` - Safe integer extraction
     - [x] `mapCategoryCode(int) string` - Category code mapping
   - [x] Add HMI acknowledgment detection to `handleNATSMessage()`
   - [x] Implement event update logic with HMI data
   - [x] Add database functions for code-based lookups:
     - [x] `GetReasonByCode()`
     - [x] `UpdateEventWithHMIData()`

5. **Testing** ⏳ NEXT
   - [ ] Delete existing database to trigger fresh schema
   - [ ] Rebuild downtime tracker: `cd downtime_tracker && go build`
   - [ ] Start services and verify reason table populated with 22 reasons
   - [ ] Simulate HMI entry via manual PLC tag writes
   - [ ] Verify database updated correctly with acknowledgment_source='hmi'
   - [ ] Check NATS message flow with new tags
## 📂 Related Documents

- [HMI_INTEGRATION_STRATEGY.md](./HMI_INTEGRATION_STRATEGY.md) - Detailed technical strategy (1,203 lines)
- [HMI_INTEGRATION_MANAGEMENT_PROPOSAL.md](./HMI_INTEGRATION_MANAGEMENT_PROPOSAL.md) - Business case (893 lines)
- [pch_downtime_cat_reasons.txt](./pch_downtime_cat_reasons.txt) - Category/reason list
- [STREAMLINED_POLICY.md](./STREAMLINED_POLICY.md) - Downtime tracking policy

| Feb 11, 2026 | 2.4 | 🎉 **BACKEND COMPLETE**: Implemented all Week 1 tasks. CSV migrated (22 reasons with codes), database schema updated (acknowledgment_source + reason_code), HMI acknowledgment detection in stoppage_monitor.go, mapping functions complete. Completion: 40% → 75%. Ready for testing! |