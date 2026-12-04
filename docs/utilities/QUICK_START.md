# Quick Start: Water Utilities Dashboard
**Reference Card for Local Testing & Deployment**

---

## ✅ What's Ready

- [x] Sidebar navigation ("Water Consumption" link)
- [x] CSS styling (responsive, dark theme, cyan accent)
- [x] Frontend module (page-utilities.js)
- [x] Proxy configuration (localhost:8088)
- [x] ApexCharts library linked
- [x] All 18 integration checks passed

---

## 🚀 Local Testing (Development)

### Start the Services

**Terminal 1: Start water_utilities_monitor (port 8088)**
```bash
cd D:\PCH01_Production\source\water_utilities_monitor
go run main.go
# Output should show: "Listening on :8088"
```

**Terminal 2: Start plant_dashboard (port 8090)**
```bash
cd D:\PCH01_Production\source\plant_dashboard
go run main.go
# Output should show: "Listening on :8090"
```

### Access the Dashboard

1. Open browser: **http://localhost:8090**
2. In sidebar, click **"Water Consumption"**
3. Should see:
   - 4 KPI cards (Today/Weekly/Monthly/Rate)
   - 3 tabs (24-Hour Trend / Daily / Weekly)
   - Line/bar charts
   - Data table with daily breakdown
   - Status badge at bottom

### Verify Data Flow

**Check API endpoints are working:**
```bash
# In PowerShell or terminal:
curl http://localhost:8088/api/water/current
curl http://localhost:8088/api/water/daily
curl http://localhost:8088/api/water/weekly
curl http://localhost:8088/api/water/hourly
```

**Check browser Network tab (F12):**
- Should see: `GET /proxy/water/api/water/current` ✅
- Response should have fields: `daily_liters`, `weekly_liters`, `monthly_liters`, `rate_lph`

---

## 🔧 Troubleshooting

| Problem | Check | Fix |
|---------|-------|-----|
| "Water Consumption" link missing | Browser cache | Hard refresh (Ctrl+Shift+R) |
| Page loads, charts blank | ApexCharts loaded? | Check Network tab, look for `/lib/apexcharts.min.js` |
| Failed to fetch /proxy/water/… | Service running? | Start water_utilities_monitor on :8088 |
| KPI cards show "—" | API returning data? | Run `curl http://localhost:8088/api/water/current` |
| Charts render but no data | API response format | Check browser console for errors (F12) |

---

## 📦 Files Changed

```
source/plant_dashboard/
├── web/
│   ├── index.html              [MODIFIED] +2 items (nav, script)
│   ├── plant.css               [MODIFIED] +170 lines (styling)
│   └── pages/
│       └── page-utilities.js   [CREATED]  11.6 KB
└── config.json                 [MODIFIED] +1 line (proxy)
```

---

## 🌐 Dashboard URL Reference

| Environment | URL | Notes |
|-------------|-----|-------|
| **Local Dev** | http://localhost:8090 | For testing on dev machine |
| **Server** | http://10.109.10.8:8090 | After deployment to production |
| **Factory Floor** | http://10.109.10.8:8090 | From wall-mounted display |

---

## 📊 API Endpoints (called by frontend)

| Endpoint | Purpose | Response |
|----------|---------|----------|
| `/current` | Live snapshot | `{daily_liters, weekly_liters, monthly_liters, rate_lph}` |
| `/daily` | 30-day daily data | `{samples: [{date, liters}...], total, avg}` |
| `/weekly` | 13-week weekly data | `{samples: [{week, liters}...], total, avg}` |
| `/hourly` | Last 24/48h hourly | `{samples: [{timestamp, liters}...]}` |
| `/health` | Service status | `{status, uptime_ms, last_poll}` |

All accessed via: `/proxy/water/api/water/{endpoint}`

---

## 🎨 Design System

- **Accent Color:** Cyan (#06b6d4)
- **Grid Layout:** 4 columns desktop → 2 columns tablet → 1 column mobile
- **Refresh Rate:** Every 10 seconds (KPI + data table)
- **Charts:** Line (24h), Bar (daily/weekly)
- **Responsive Breakpoints:** 960px, 640px

---

## 🚦 Status Indicators

- **✓ HEALTHY:** Service running, data current
- **⚠ WARNING:** Data stale, connection issues
- **✗ ERROR:** Service down, API errors

Green dot (pulse animation) = live

---

## ⏱️ Typical Workflow

1. Start water_utilities_monitor (simulated data)
2. Start plant_dashboard
3. Open http://localhost:8090
4. Click "Water Consumption"
5. Verify KPI cards update every 10 sec
6. Click tabs to switch views (24h/daily/weekly)
7. Watch charts render with ApexCharts
8. Scroll down to see data table

---

## 📝 Next Steps After Testing

- [ ] Implement gologix library (real PLC tag reading)
- [ ] Deploy to 10.109.10.8
- [ ] Update config proxy target to server IP
- [ ] Create PostgreSQL database
- [ ] 24-hour validation run
- [ ] Production release

---

## 📚 Full Documentation

- **Integration Plan:** `docs/utilities/UNIFIED_DASHBOARD_WATER_INTEGRATION.md`
- **Integration Complete:** `docs/utilities/INTEGRATION_COMPLETE.md`
- **Service Code:** `source/water_utilities_monitor/main.go`
- **Dashboard Config:** `source/plant_dashboard/config.json`

---

**Status:** ✅ Ready for local testing

**Last Updated:** 2025-01-31
