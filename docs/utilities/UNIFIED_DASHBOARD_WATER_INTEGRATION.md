# Water Utilities Integration — Unified Dashboard Plan

**Created:** 2026-10-20 00:00 SAST  
**Last verified:** 2026-11-02 14:35 SAST  
**Status:** In Progress  
**Author:** PCH01 Engineering Team

---

## Update 2026-11-02 14:35 SAST

A live Water page is now in the Unified Dashboard. It reads MN02 controller tags directly over EtherNet/IP. It does not write tags and does not use the planned PostgreSQL history yet.

- Page: sidebar **Plant → Water**
- API: `GET /api/utilities/water`
- PLC: `WATER_PLC_IP`, default `10.109.99.100`
- Source: [source/unified_dashboard](../../source/unified_dashboard)

The service, database, and historical charts in the plan below are still pending.

---

**Timestamp:** 2026-10-20  
**Status:** 📋 Planning — live page added, history service still pending
**Architecture:** Standalone Water Monitor Service + PostgreSQL (follows existing plant_dashboard pattern)  
**Target Completion:** Phase 4

---

## Executive Summary

Water Utilities tracking will be integrated into the Unified Production Dashboard (`plant_dashboard` @ port 8090) as a **dedicated "Utilities" section in the sidebar**. This document specifies:

1. **Data architecture** — How water consumption flows from PLC → Monitor Service → PostgreSQL → Dashboard
2. **API contract** — HTTP endpoints the monitor service will expose
3. **Dashboard integration** — HTML/CSS/JS changes needed in plant_dashboard
4. **Service deployment** — How to run water_utilities_monitor on server
5. **Implementation timeline** — Phased rollout with testing checkpoints

---

## 1. Architecture Overview

### Current Plant Dashboard Pattern (Proven)

```
PLC (EtherNet/IP)
  ↓
[gologix Publisher] (publishes to NATS)
  ↓
[NATS Broker @ 10.109.10.8:4222]
  ↓
[Machine Monitor Service] (subscribes to NATS)
  ↓
[PostgreSQL Database] (historical storage)
  ↓
[Individual Service API @ port X] (HTTP JSON)
  ↓
[plant_dashboard proxy] (/proxy/servicekey/*)
  ↓
[Browser] (page-*.js modules)
```

**Examples:** Filler 820 Monitor @ :8086, FillerRebuilt @ :8087

### Water Utilities Integration (Follows Same Pattern)

```
PLC (CompactLogix @ 10.109.99.120)
  ↓ STL Program reads MN02 water meter
  ↓ Publishes tags: Water_Daily_Liters, Water_Weekly_Liters, etc.
  ↓ (Option 1: via gologix + NATS OR Option 2: Direct EtherNet/IP read)
  ↓
[water_utilities_monitor Service] (NEW)
  ├─ Reads water meter tags from PLC
  ├─ Subscribes to NATS (if publisher available)
  ├─ Aggregates daily/weekly/monthly snapshots
  └─ Writes to PostgreSQL water_production database
  ↓
[PostgreSQL: water_production] (NEW)
  ├─ Table: daily_consumption (date, liters, cost)
  ├─ Table: weekly_consumption (week, liters, cost)
  └─ Table: hourly_samples (timestamp, flow_rate_lph)
  ↓
[water_utilities_monitor API] @ port 8088
  ├─ GET /api/water/current
  ├─ GET /api/water/daily
  ├─ GET /api/water/weekly
  ├─ GET /api/water/monthly
  └─ GET /api/water/hourly?hours=24
  ↓
[plant_dashboard proxy layer]
  └─ /proxy/water/* → 10.109.10.8:8088
  ↓
[page-utilities.js module] (NEW)
  ├─ Renders Utilities section in sidebar
  ├─ Fetches from /proxy/water/api/*
  └─ Updates dashboard cards with consumption metrics
```

---

## 2. Water Utilities Monitor Service Specification

### 2.1 Service Identity

| Property | Value |
|----------|-------|
| **Service Name** | `water_utilities_monitor` |
| **Port** | 8088 |
| **Language** | Go (consistent with other monitors) |
| **GitHub Location** | `source/water_utilities_monitor/` |
| **Database** | PostgreSQL `water_production` @ 10.109.10.11:5432 |
| **Configuration** | `config.json` (follows existing pattern) |

### 2.2 Configuration File (`config.json`)

```json
{
  "service_name": "water_utilities_monitor",
  "port": 8088,
  "database": {
    "host": "10.109.10.11",
    "port": 5432,
    "username": "pch01_dt",
    "password": "${DB_PASSWORD}",
    "database": "water_production"
  },
  "plc": {
    "ip": "10.109.99.120",
    "slot": 0,
    "tags": [
      "Water_Daily_Liters",
      "Water_Weekly_Liters",
      "Water_Monthly_Liters",
      "Water_Last_Daily_Liters",
      "Water_Last_Weekly_Liters",
      "Water_Last_Monthly_Liters",
      "Water_Current_Rate_LPH",
      "Water_Raw_Pulse_Count"
    ]
  },
  "nats": {
    "enabled": false,
    "broker": "10.109.10.8:4222",
    "subject_prefix": "pch01.water.meter"
  },
  "polling": {
    "interval_seconds": 10,
    "aggregation_interval": 60
  }
}
```

### 2.3 API Endpoints

#### **GET /api/water/current**
Returns **live water consumption state** (updated every 10 seconds).

**Response:**
```json
{
  "timestamp": "2026-10-20T14:35:22Z",
  "daily_liters": 1245.3,
  "weekly_liters": 8926.7,
  "monthly_liters": 45320.1,
  "last_daily_liters": 1180.5,
  "last_weekly_liters": 8450.2,
  "last_monthly_liters": 42100.0,
  "current_rate_lph": 18.5,
  "pulse_count": 4580250,
  "status": "healthy"
}
```

#### **GET /api/water/daily**
Returns **last 30 days** of daily consumption.

**Response:**
```json
{
  "period": "30_days",
  "data": [
    {
      "date": "2026-09-21",
      "liters": 1120.4,
      "cost_usd": 22.41,
      "notes": ""
    },
    {
      "date": "2026-09-22",
      "liters": 1245.3,
      "cost_usd": 24.91,
      "notes": "High usage - cleaning day"
    }
  ],
  "total_liters": 35420.5,
  "average_daily": 1180.7
}
```

#### **GET /api/water/weekly**
Returns **last 13 weeks** of weekly consumption.

**Response:**
```json
{
  "period": "13_weeks",
  "data": [
    {
      "week": "2026-W40",
      "start_date": "2026-09-28",
      "liters": 8926.7,
      "cost_usd": 178.53,
      "daily_average": 1275.2
    }
  ],
  "total_liters": 114820.3,
  "average_weekly": 8832.3
}
```

#### **GET /api/water/monthly**
Returns **last 12 months** of monthly consumption.

**Response:**
```json
{
  "period": "12_months",
  "data": [
    {
      "year_month": "2026-09",
      "liters": 35420.1,
      "cost_usd": 708.40,
      "daily_average": 1180.7
    }
  ],
  "total_liters": 421200.5,
  "average_monthly": 35100.0,
  "ytd_cost": 8514.00
}
```

#### **GET /api/water/hourly?hours=24**
Returns **hourly flow rate** for trend chart (default 24 hours, max 168).

**Response:**
```json
{
  "period_hours": 24,
  "data": [
    {
      "timestamp": "2026-10-19T14:00:00Z",
      "flow_rate_lph": 16.2,
      "liters_in_hour": 16.2
    },
    {
      "timestamp": "2026-10-19T15:00:00Z",
      "flow_rate_lph": 18.5,
      "liters_in_hour": 18.5
    }
  ]
}
```

---

## 3. PostgreSQL Schema

### Database: `water_production`

**Table: `current_state`** (Single row, updated every 10 sec)
```sql
CREATE TABLE current_state (
  id SERIAL PRIMARY KEY,
  timestamp TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
  daily_liters DECIMAL(12,2) NOT NULL,
  weekly_liters DECIMAL(12,2) NOT NULL,
  monthly_liters DECIMAL(12,2) NOT NULL,
  last_daily_liters DECIMAL(12,2),
  last_weekly_liters DECIMAL(12,2),
  last_monthly_liters DECIMAL(12,2),
  current_rate_lph DECIMAL(8,2),
  pulse_count BIGINT,
  status VARCHAR(50) DEFAULT 'healthy'
);
```

**Table: `hourly_samples`** (Append-only, one row per hour)
```sql
CREATE TABLE hourly_samples (
  id SERIAL PRIMARY KEY,
  timestamp TIMESTAMP WITH TIME ZONE NOT NULL UNIQUE,
  flow_rate_lph DECIMAL(8,2) NOT NULL,
  liters_in_hour DECIMAL(10,2) NOT NULL,
  cumulative_liters BIGINT
);
CREATE INDEX idx_hourly_timestamp ON hourly_samples (timestamp DESC);
```

**Table: `daily_consumption`** (One row per day, populated at midnight)
```sql
CREATE TABLE daily_consumption (
  id SERIAL PRIMARY KEY,
  date DATE NOT NULL UNIQUE,
  liters DECIMAL(12,2) NOT NULL,
  cost_usd DECIMAL(10,2),
  notes TEXT,
  recorded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
CREATE INDEX idx_daily_date ON daily_consumption (date DESC);
```

**Table: `weekly_consumption`** (One row per week, populated every Sunday)
```sql
CREATE TABLE weekly_consumption (
  id SERIAL PRIMARY KEY,
  week_iso VARCHAR(10) NOT NULL UNIQUE,
  start_date DATE NOT NULL,
  end_date DATE,
  liters DECIMAL(12,2) NOT NULL,
  cost_usd DECIMAL(10,2),
  daily_average DECIMAL(10,2),
  recorded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

**Table: `monthly_consumption`** (One row per month, populated at month end)
```sql
CREATE TABLE monthly_consumption (
  id SERIAL PRIMARY KEY,
  year_month VARCHAR(7) NOT NULL UNIQUE,
  liters DECIMAL(12,2) NOT NULL,
  cost_usd DECIMAL(10,2),
  daily_average DECIMAL(10,2),
  recorded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

---

## 4. Dashboard Integration

### 4.1 Sidebar Navigation Change

**File:** `source/plant_dashboard/web/index.html`

**Add to sidebar** (after PCH01 LINE section):
```html
<li class="nav-divider"></li>
<li class="nav-section">UTILITIES</li>
<li class="nav-item">
  <a class="nav-link" data-page="utilities" href="#utilities" style="--machine-accent: #06b6d4">
    <span class="nav-dot" id="dot-utilities"></span> Water Consumption
  </a>
</li>
```

### 4.2 Page Module Creation

**File:** `source/plant_dashboard/web/pages/page-utilities.js` (NEW)

**Key features:**
- KPI cards: Daily (L), Weekly (L), Monthly (L), Current Rate (L/hr)
- 24-hour trend chart (ApexCharts)
- Daily consumption bar chart (last 30 days)
- Weekly consumption trend (last 13 weeks)
- Comparison to baseline/averages
- Live update every 10 seconds
- Status indicator showing last update timestamp

**Sample structure:**
```javascript
Shell.register('utilities', (() => {
  let timers = [];

  function renderSkeleton(container) {
    // Render page shell with:
    // - Header: "Water Utilities"
    // - KPI cards (Daily/Weekly/Monthly/Rate)
    // - Tab container (24h Trend / Daily / Weekly / Monthly)
    // - Chart divs
  }

  async function fetchData() {
    // GET /proxy/water/api/water/current
    // GET /proxy/water/api/water/hourly?hours=24
    // GET /proxy/water/api/water/daily
    return { current, hourly, daily };
  }

  function refreshCards(data) {
    // Update KPI card values
    // Update status badge
  }

  function renderCharts(data) {
    // ApexCharts for 24h trend
    // ApexCharts for 30-day daily bar
    // ApexCharts for 13-week trend
  }

  function init(container) {
    renderSkeleton(container);
    refreshData();
    const id = setInterval(refreshData, 10000);
    timers.push(id);
  }

  function destroy() {
    timers.forEach(clearInterval);
    timers = [];
  }

  return { init, destroy };
})());
```

### 4.3 Add Script Tag to HTML

**File:** `source/plant_dashboard/web/index.html`

```html
<script src="/pages/page-utilities.js"></script>
```

### 4.4 CSS Styling Updates

**File:** `source/plant_dashboard/web/plant.css`

Add utilities-specific styles (accent color `#06b6d4` — cyan):
- KPI card styling (consistent with existing)
- Tab navigation (inactive/active states)
- Chart container sizing
- Responsive layout for factory-floor displays

---

## 5. plant_dashboard Configuration

### 5.1 Proxy Configuration

**File:** `source/plant_dashboard/config.json`

Add water proxy entry:
```json
"proxies": {
  "f820": "http://localhost:8086",
  "frb": "http://localhost:8087",
  "hmps": "http://localhost:8085",
  "pch01m": "http://localhost:8083",
  "reports": "http://localhost:8084",
  "water": "http://localhost:8088"  // NEW
}
```

### 5.2 Update Go Code

**File:** `source/plant_dashboard/main.go`

Ensure proxy route includes water service:
```go
// proxy route handler (already implemented, just ensure water is included)
if _, ok := cfg.Proxies[proxyKey]; !ok {
  http.Error(w, "Unknown proxy key", 400)
  return
}
```

---

## 6. Implementation Phases

### Phase 1: Database & Service Bootstrap (Week 1)
- [ ] Create PostgreSQL `water_production` database (4 tables)
- [ ] Create `water_utilities_monitor` Go service skeleton
- [ ] Implement tag reading from PLC (gologix library)
- [ ] Implement data aggregation logic
- [ ] Test local service on dev machine

### Phase 2: API Endpoints (Week 1)
- [ ] Implement `/api/water/current` endpoint
- [ ] Implement `/api/water/daily` endpoint
- [ ] Implement `/api/water/weekly` endpoint
- [ ] Implement `/api/water/monthly` endpoint
- [ ] Implement `/api/water/hourly` endpoint
- [ ] Write API test suite

### Phase 3: Dashboard Integration (Week 2)
- [ ] Create `page-utilities.js` module
- [ ] Add sidebar navigation entry
- [ ] Add proxy configuration in plant_dashboard
- [ ] Create CSS styling (utilities accent color)
- [ ] Test locally with mock data

### Phase 4: Server Deployment (Week 2)
- [ ] Deploy `water_utilities_monitor` service to server (10.109.10.8)
- [ ] Create PostgreSQL tables on server
- [ ] Point plant_dashboard proxy to server service
- [ ] Test live data flow from PLC
- [ ] Configure service to auto-start

### Phase 5: Field Validation (Week 3)
- [ ] Validate water meter pulse data in STL program
- [ ] Run 24-hour test comparing STL output to dashboard display
- [ ] Verify calibration factor accuracy
- [ ] Confirm daily/weekly/monthly rollover logic

### Phase 6: Production Release (Week 3)
- [ ] Update DOCUMENTATION_INDEX.md with utilities references
- [ ] Create operator guide for Utilities dashboard
- [ ] Train operators on reading consumption data
- [ ] Enable Utilities section for all dashboard users

---

## 7. Integration Checklist

### STL Program Prerequisites
- [ ] `utilities_stl_program.st` imported into MN02 PLC
- [ ] 30 water tags created and configured in CompactLogix
- [ ] Water meter pulse input wired to digital input module
- [ ] Meter calibration factor (PULSE_TO_LITER_SCALE) validated
- [ ] STL routine testing completed (pulse detection, boundary rollover)

### Service Deployment
- [ ] Go service compiles without errors
- [ ] PostgreSQL `water_production` database created
- [ ] Service reads tags from PLC successfully
- [ ] Aggregation logic populates database tables
- [ ] API endpoints return valid JSON responses

### Dashboard Integration
- [ ] `page-utilities.js` loads without JavaScript errors
- [ ] Sidebar navigation renders "Water Consumption" link
- [ ] Proxy routing correctly forwards requests to :8088
- [ ] Dashboard KPI cards display live values
- [ ] Charts render with sample data

### Production Validation
- [ ] 24-hour consumption matches STL program totals (±2% tolerance)
- [ ] Daily rollover occurs at midnight
- [ ] Weekly rollover occurs on Sunday
- [ ] Monthly rollover occurs on month end
- [ ] Trend charts show historical consumption
- [ ] Dashboard updates every 10 seconds without errors

---

## 8. Key Design Decisions

### Why Standalone Service?
✅ Follows proven pattern (Filler 820, FillerRebuilt, HMPS)  
✅ Independent deployment & scaling  
✅ Isolated database (no coupling to production system)  
✅ Can be restarted without affecting other dashboards  

### Why PostgreSQL?
✅ Persistent historical data for reporting  
✅ Supports complex queries (weekly/monthly aggregations)  
✅ Already deployed on server  
✅ Allows trend analysis over months/years  

### Why 10-Second Update Interval?
✅ Real-time enough for water flow monitoring  
✅ Reduces database write load  
✅ Industry standard for utilities monitoring  

### Why Hourly Samples + Daily Aggregates?
✅ Hourly supports 24-hour trend charts  
✅ Daily/weekly/monthly support period-based reporting  
✅ Reduces database size vs storing every poll  
✅ Enables anomaly detection (spike in hourly flow)  

---

## 9. Error Handling & Resilience

### Service Unavailable
**If water_utilities_monitor is down:**
- Dashboard shows "OFFLINE" status
- Previous cached data displayed (if available)
- User can navigate to other machines
- Error logged to plant_dashboard logs

### PLC Connection Lost
**If water meter tags become unavailable:**
- Service returns 504 error
- Dashboard shows red status badge
- Cached data displayed with "stale" indicator
- Alert logged (can integrate with email/SMS)

### Database Connection Lost
**If PostgreSQL becomes unavailable:**
- Service keeps polling PLC tags in memory
- API returns last known values
- Data backfilled to database when connection restored
- Manual intervention required if unavailable >1 hour

---

## 10. Operational Runbook

### Starting the Service
```bash
# On server
cd C:\PCH01_Deployment\water_utilities_monitor
.\water_utilities_monitor.exe -config=config.json
```

### Stopping the Service
```bash
# Via Windows Services
net stop water_utilities_monitor

# Or via PowerShell
Stop-Service -Name "water_utilities_monitor"
```

### Viewing Live Data
```
Browser: http://10.109.10.11:8090/utilities
Sidebar: Click "Water Consumption"
Endpoint: http://10.109.10.8:8088/api/water/current
```

### Checking Database
```sql
-- Connect to PostgreSQL
psql -h 10.109.10.11 -U pch01_dt -d water_production

-- Latest consumption
SELECT * FROM current_state ORDER BY timestamp DESC LIMIT 1;

-- Last 7 days
SELECT * FROM daily_consumption ORDER BY date DESC LIMIT 7;
```

### Troubleshooting
| Issue | Root Cause | Solution |
|-------|-----------|----------|
| "OFFLINE" badge on dashboard | Service crashed or PLC unreachable | Restart service, check PLC connection |
| Dashboard shows stale data | API timeout | Increase timeout in page-utilities.js |
| Database not updating | SQL connection failed | Check PostgreSQL credentials in config.json |
| Charts not rendering | Empty hourly_samples table | Service needs to run >1 hour to populate samples |

---

## 11. Future Enhancements

### Phase 7+ (Post-MVP)
- [ ] Water cost calculation (connect to utility billing rate)
- [ ] Baseline comparison (alert if consumption >10% above average)
- [ ] Leak detection (alert if flow rate anomaly detected)
- [ ] Production normalization (L per pouch, L per shift, L per unit of product)
- [ ] Mobile app integration (notification if daily exceeds threshold)
- [ ] Integration with MES for shift-based reporting
- [ ] BI/Analytics export (monthly reports to management dashboard)

---

## Appendix A: File Manifest

| File | Location | Status |
|------|----------|--------|
| `utilities_stl_program.st` | `source/utilities_stl_program.st` | ✅ Existing |
| `water_utilities_monitor.go` | `source/water_utilities_monitor/main.go` | 📋 To Create |
| `config.json` | `source/water_utilities_monitor/config.json` | 📋 To Create |
| `page-utilities.js` | `source/plant_dashboard/web/pages/page-utilities.js` | 📋 To Create |
| `index.html` (updated) | `source/plant_dashboard/web/index.html` | 🔄 To Update |
| `plant.css` (updated) | `source/plant_dashboard/web/plant.css` | 🔄 To Update |
| `config.json` (updated) | `source/plant_dashboard/config.json` | 🔄 To Update |
| `main.go` (updated) | `source/plant_dashboard/main.go` | 🔄 Verify |

---

## Appendix B: API Response Examples

### Complete /api/water/current Response
```json
{
  "timestamp": "2026-10-20T14:35:22.123456Z",
  "daily_liters": 1245.3,
  "daily_liters_yesterday": 1180.5,
  "weekly_liters": 8926.7,
  "weekly_liters_last": 8450.2,
  "monthly_liters": 45320.1,
  "monthly_liters_last": 42100.0,
  "current_rate_lph": 18.5,
  "pulse_count": 4580250,
  "status": "healthy",
  "last_sync": "2026-10-20T14:35:22Z",
  "battery_level": 100,
  "signal_quality": "excellent"
}
```

---

**Next Steps:**
1. User approves this integration plan
2. Create water_utilities_monitor Go service (Phase 1-2)
3. Update plant_dashboard (Phase 3)
4. Deploy to server (Phase 4)
5. Validate with live PLC data (Phase 5)
6. Release to production (Phase 6)

