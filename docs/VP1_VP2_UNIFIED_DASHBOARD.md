# VP1 & VP2 — Unified Dashboard Integration
## Living Strategy Document

**Created:** 2026-07-07  
**Last updated:** 2026-07-07  
**Author:** dev  
**Status:** ✅ Phase 7 complete — pointing at server, server data live

---

## Document Purpose

This is the single authoritative reference for integrating VP1 Volpak Filler and VP2 Volpak Filler into the unified Plant Dashboard (`source/plant_dashboard`, port 8090). It replaces the quick-plan file `docs/VP1_VP2_DASHBOARD_PLAN.md`.

Update the status fields and change log as work progresses. When a section is fully implemented and tested, mark it `✅`.

---

## 1. Context & Constraints

### 1.1 What VP1/VP2 are

VP1 and VP2 are Volpak pouch-filling machines on the PCH01 production line, fed by an Allen-Bradley PLC at `10.109.99.120`. They produce:
- VP1: primary filler (green accent in dashboard)
- VP2: secondary filler (blue accent in dashboard)

Unlike Filler 820 and HMPS, VP1/VP2 do **not** expose raw PLC tags to the plant dashboard. All VP1/VP2 data comes from two Go services that subscribe to NATS and aggregate data into SQLite/PostgreSQL:
- **Downtime Tracker** (`downtime_tracker`, port 8083) — stoppages, acknowledgment workflow
- **Production Monitor** (`production_monitor`, port 8082) — pouch counts, runtime/downtime accumulation, live run/stop booleans

### 1.2 Sidebar status today

`source/plant_dashboard/web/index.html` already has VP1/VP2 sidebar entries but they are **disabled** (`nav-item--disabled` / `nav-link--disabled`), showing a greyed-out "soon" label. These will be activated as part of this work.

### 1.3 Server status (confirmed 2026-07-07)

> ✅ **Both backend services are already live on the server.** The earlier assumption that they were dev-machine only was incorrect.
>
> | Service | Server address | Status |
> |---|---|---|
> | `PCH01_DowntimeTracker` | `10.109.10.8:8083` | ✅ Healthy, 40,000+ events, recording today's VP1/VP2 stoppages |
> | `production-reporting-api` | `10.109.10.8:8084` | ✅ Healthy, today's VP1/VP2 pouches/runtime/efficiency live |
> | `shift_summary_service_v3` | `10.109.10.8:8082` | ⚠️ Running but only has completed shift reports — not useful for live state |
>
> The plant dashboard proxy for `pch01` currently points at `localhost:8083` (dev machine). It must be changed to `10.109.10.8:8083` to consume server data.
>
> The server tracker also uses a **different API response format** in several endpoints — see §3 for details.

---

## 2. Architecture

### 2.1 Data sources and proxy keys

| Service | Server address | Proxy key | Content |
|---|---|---|---|
| `PCH01_DowntimeTracker` | `10.109.10.8:8083` | `pch01` | Stoppage events, shift KPIs, acknowledgment workflow |
| `production-reporting-api` | `10.109.10.8:8084` | `reports` | VP1/VP2 pouches, runtime hours, efficiency %, pph (per shift) |

> **`prod` proxy (localhost:8082) is no longer used for VP1/VP2.**  
> The original plan used the dev-machine `production_monitor` for live booleans (`vp1_running`) and pouch counts. The server’s reporting API at port 8084 provides richer, more accurate production data. The `prod` proxy key remains in `config.json` for other potential future uses but is not referenced by `page-vp.js`.

### 2.2 Data flow

```
Browser (port 8090)
    │
    ├─ GET /proxy/pch01/api/downtime/*
    │       └─→ 10.109.10.8:8083  (PCH01_DowntimeTracker)
    │           ├ stoppage events + shift KPIs + acknowledgment
    │           └ live state: derive from recent events (null end_time = STOPPED)
    │
    └─ GET /proxy/reports/api/production/*
            └─→ 10.109.10.8:8084  (production-reporting-api)
                └ pouches, runtime_hours, efficiency_percent, production_rate_per_hour
```

### 2.3 Live machine state without a state API

Neither server service exposes a simple “vp1_running: true” boolean. The approach:
- Fetch `pch01/api/downtime/recent?hours=0.25&equipment=VP1` (last 15 min)
- Filter for any event where `stoppage_end_time === null`
- If found → `STOPPED` (use the event for live duration); if none → `RUNNING`

The server’s `/api/downtime/active` is **not** “currently running stoppages” — it returns the pending-acknowledgment queue (up to 2,000 closed events). Do **not** use it for state detection.

---

## 3. API Contracts

> ### ⚠️ Server vs local API differences
> The server’s `PCH01_DowntimeTracker` is a newer version with several breaking changes vs the dev-machine version:
>
> | Endpoint | Dev machine (local 8083) | **Server** (10.109.10.8:8083) |
> |---|---|---|
> | `summary/shift` → `equipment_stats` | Object: `{"VP1": {...}}` | **Array: `[{equipment:"VP1",...}]`** |
> | `/api/downtime/active` | Open stoppages only (null end_time) | **Pending-ack queue — up to 2,000 closed events** |
> | `/api/downtime/pending` | Returns pending ack events | **404 — does not exist** |
> | `/api/downtime/events?date=` | Returns events by date | **404 — not on port 8083** |
> | `equipment_stats[x]` key | `equipment_name` | **`equipment`** |
> | Extra fields | | `requires_acknowledgment`, `short_stoppages_count`, `significant_stoppages_count` |

### 3.1 Downtime Tracker — `GET /proxy/pch01/api/*`

#### `GET /api/downtime/recent?hours=12&equipment=VP1`
Returns recent stoppages (open or closed) filtered to the last `hours` hours.

```json
[
  {
    "id": 40916,
    "equipment_name": "VP1",
    "stoppage_start_time": "2026-07-07T10:39:05+02:00",
    "stoppage_end_time": "2026-07-07T10:41:00+02:00",
    "duration_seconds": 114,
    "shift_day": 2,
    "shift_type": "Day Shift",
    "shift_date": "2026-07-07T00:00:00Z",
    "status": "closed",
    "acknowledged": false,
    "requires_acknowledgment": false,
    "reason_category": null,
    "reason_detail": null,
    "operator_name": null,
    "created_at": "...",
    "updated_at": "..."
  }
]
```

**Live state detection:** fetch with `hours=0.25` (15 min) and look for any event where `stoppage_end_time === null`. If found → STOPPED (use `stoppage_start_time` for duration). If none found → RUNNING.

**Recent tab:** fetch with `hours=12`.

#### `GET /api/downtime/active`
On the server this is the **pending acknowledgment queue** — returns closed stoppages awaiting operator reason. All entries have non-null `stoppage_end_time`. All have `status: "closed"`.

**Do not use for live state detection.** Use for the Pending Ack tab instead:  
Filter: `equipment_name === cfg.equipment && requires_acknowledgment === true && acknowledged === false`

Field sample same as `recent` above.

#### `GET /api/downtime/summary/shift`
Current shift statistics. **`equipment_stats` is an array on the server (object on dev machine) — must handle both.**

```json
{
  "shift_date": "2026-07-07",
  "shift_type": "Day Shift",
  "equipment_stats": [
    {
      "equipment": "VP1",
      "stoppage_count": 8,
      "total_downtime_seconds": 1264,
      "total_downtime_minutes": 21,
      "avg_duration_seconds": 158,
      "short_stoppages_count": 8,
      "short_stoppages_seconds": 1264,
      "significant_stoppages_count": 0,
      "significant_stoppages_seconds": 0,
      "acknowledged_count": 0,
      "unacknowledged_count": 0,
      "acknowledgment_rate": 0
    },
    {
      "equipment": "VP2",
      "stoppage_count": 9,
      "total_downtime_seconds": 3364,
      "total_downtime_minutes": 56,
      "significant_stoppages_count": 1,
      "significant_stoppages_seconds": 2470,
      "unacknowledged_count": 1
    }
  ],
  "generated_at": "2026-07-07T11:42:37+02:00"
}
```

**Parsing — handle both formats:**
```js
const statsArr = summary.equipment_stats || [];
const stats = Array.isArray(statsArr)
  ? (statsArr.find(e => e.equipment === cfg.equipment) || {})
  : (statsArr[cfg.equipment] || {});
```

> Note: `unacknowledged_count` on the server reflects the `requires_acknowledgment` field, not the simple `!acknowledged` check. Short stoppages (< threshold) may have `requires_acknowledgment: false` even though `acknowledged: false`, so they don’t appear in the unacked count.

#### `GET /api/downtime/reasons`
Same format on server and dev: object keyed by category.
```json
{
  "Mechanical Failure": [{"id":1, "category":"...", "reason":"...", "enabled":true}, ...],
  "External": [...]
}
```

#### `POST /api/downtime/acknowledge`
```json
// Request body (same on server and dev)
{
  "event_id": 40916,
  "reason_category": "Mechanical Failure",
  "reason_detail": "Belt slip",
  "reason_comment": "optional",
  "operator_name": "John"
}
```

#### `GET /api/health`
```json
{"status": "healthy", "service": "downtime_tracker", "time": "..."}
```

---

### 3.2 Production Reporting API — `GET /proxy/reports/api/*`

> ✅ This replaces the `prod` (production_monitor) proxy for all VP1/VP2 production data.

#### `GET /api/production/daily?date=YYYY-MM-DD`
Full daily production report for a specific date, including in-progress today. **Authoritative source for pouches, runtime, efficiency, pph.**

```json
{
  "report_date": "2026-07-07",
  "generated_at": "2026-07-07T12:05:32+02:00",
  "data_quality": {
    "production_data_available": true,
    "downtime_tracking_available": true
  },
  "vp1": {
    "equipment_name": "VP1",
    "daily_totals": {
      "pouches": 60924,
      "runtime_hours": 17.1,
      "downtime_hours": 6.9,
      "efficiency_percent": 71.25,
      "production_rate_per_hour": 3562.9
    },
    "day_shift": {
      "shift_hours": "07:00-19:00",
      "pouches": 39038,
      "runtime_hours": 8.80,
      "downtime_hours": 3.20,
      "efficiency_percent": 73.36,
      "production_rate_per_hour": 4435.1
    },
    "night_shift": {
      "shift_hours": "19:00-07:00",
      "pouches": 21886,
      "runtime_hours": 8.30,
      "downtime_hours": 3.70,
      "efficiency_percent": 69.15,
      "production_rate_per_hour": 2637.6
    }
  },
  "vp2": { /* same structure */ }
}
```

**Field selection:** use `vp1.day_shift` when `now.getHours() >= 7 && now.getHours() < 19`, else `vp1.night_shift`.  
**Unit conversion:** `runtime_hours` and `downtime_hours` are in **hours** (floats), not seconds. Convert: `hours * 3600` for `Shell.fmt.hhmm`.

#### `GET /api/production/latest`
Same structure as `daily` but returns the most recently **completed** day (i.e., not today’s in-progress data). Use `daily?date=TODAY` for current shift data.

#### `GET /api/downtime/events?date=YYYY-MM-DD&equipment=VP1&limit=50`
Event history from the reporting API. **Use this for the History tab** (replaces the missing `pch01/api/downtime/events?date=`).

```json
[
  {
    "event_id": 40916,
    "equipment": "VP1",
    "start_time": "2026-07-07T10:39:05+02:00",
    "end_time": "0001-01-01T00:00:00Z",
    "duration_minutes": 1,
    "duration_formatted": "1m",
    "shift": "Day",
    "acknowledged": false
  }
]
```

> **Note:** `end_time` shows Go zero time (`0001-01-01T00:00:00Z`) instead of null for events with no recorded end. Test with `new Date(e.end_time).getFullYear() < 2000` to detect this.

#### `GET /api/health`
```json
{"status": "ok", "service": "production-reporting-api"}
```

---

## 4. Files Changed

| File | Change type | Status |
|---|---|---|
| `source/plant_dashboard/config.json` | Point `pch01` at server (`10.109.10.8:8083`), keep `reports` at server | ⛾ Not started |
| `source/plant_dashboard/web/index.html` | Enable VP1/VP2 sidebar links, add script tag | ✅ Done |
| `source/plant_dashboard/web/pages/page-vp.js` | Rewrite data functions for server API format | ⛾ Not started |
| `source/plant_dashboard/web/pages/page-overview.js` | VP1/VP2 MACHINES entries | ✅ Done |
| `source/plant_dashboard/plant_dashboard.exe` | Rebuild after config change | ⬜ Not started |

---

## 5. Page Design Specification

### 5.1 Machine identity tokens

| Machine | Key | `equipment_name` in DB | Accent CSS var | Accent hex | Pill text |
|---|---|---|---|---|---|
| VP1 Volpak | `vp1` | `VP1` | `var(--green)` | `#4ade80` | POUCH LINE |
| VP2 Volpak | `vp2` | `VP2` | `var(--blue)` | `#60a5fa` | POUCH LINE |

### 5.2 Polling intervals

| Fetch function | Interval | Trigger |
|---|---|---|
| `fetchLive()` | 5 000 ms | setInterval |
| `fetchShift()` | 10 000 ms | setInterval |
| `fetchActive()` | 5 000 ms | setInterval, also called after POST /acknowledge |
| `fetchRecent()` | 30 000 ms | setInterval |
| `fetchReasons()` | Once on `init()` | Cached for life of page |

### 5.3 HTML skeleton (rendered by `renderSkeleton`)

```html
<div style="--machine-accent:{ACCENT}">

  <!-- Page header -->
  <div class="page-header">
    <span class="page-header-title">{VP1 Volpak Filler | VP2 Volpak Filler}</span>
    <span class="pill green|blue">POUCH LINE</span>
    <span class="page-header-sub" id="vp{N}-updated">—</span>
  </div>

  <!-- Active stoppage banner (hidden unless machine is stopped) -->
  <div id="vp{N}-active-banner" style="display:none" class="active-banner">
    <div class="active-banner-dot"></div>
    <span id="vp{N}-banner-text">Machine stopped</span>
  </div>

  <div class="machine-grid">

    <!-- LEFT col: state card -->
    <div>
      <div class="card">
        <div class="state-badge offline" id="vp{N}-state-badge">—</div>

        <div class="card-title">Machine</div>
        <div class="stat-row">
          <span class="stat-label">Shift</span>
          <span class="stat-value" id="vp{N}-shift-type">—</span>
        </div>
        <div class="stat-row">
          <span class="stat-label">Date</span>
          <span class="stat-value" id="vp{N}-shift-date">—</span>
        </div>
        <div class="stat-row">
          <span class="stat-label">Active stoppage</span>
          <span class="stat-value" id="vp{N}-active-dur">—</span>
        </div>

        <div class="card-title" style="margin-top:14px">Production (this shift)</div>
        <div class="stat-row">
          <span class="stat-label">Pouches</span>
          <span class="stat-value" id="vp{N}-pouches">—</span>
        </div>
        <div class="stat-row">
          <span class="stat-label">Pouches/hour</span>
          <span class="stat-value" id="vp{N}-pph">—</span>
        </div>
        <div class="stat-row">
          <span class="stat-label">Runtime</span>
          <span class="stat-value" id="vp{N}-runtime">—</span>
        </div>
        <div class="stat-row">
          <span class="stat-label">Downtime</span>
          <span class="stat-value" id="vp{N}-downtime">—</span>
        </div>
      </div>
    </div>

    <!-- RIGHT col: KPI cards -->
    <div>
      <div class="card">
        <div class="card-title">Shift KPIs — <span id="vp{N}-kpi-shift">—</span></div>
        <div class="kpi-grid" id="vp{N}-kpi-grid">
          <!-- Stoppages | Pouches | Efficiency | Downtime | Unacked -->
          <!-- rendered dynamically by fetchShift() -->
        </div>
      </div>
    </div>

    <!-- FULL WIDTH: tabbed stoppages / history -->
    <div class="card full-width">
      <div class="tab-bar">
        <button class="tab-btn active"  onclick="shellSwitchTab('vp{N}-recent',   this)">Recent Stoppages</button>
        <button class="tab-btn"         onclick="shellSwitchTab('vp{N}-pending',  this)" id="vp{N}-pending-btn">Pending Ack</button>
        <button class="tab-btn"         onclick="shellSwitchTab('vp{N}-history',  this)">History</button>
      </div>
      <div>

        <!-- Recent tab -->
        <div class="tab-panel active" id="tab-vp{N}-recent">
          <table class="data-table">
            <thead><tr>
              <th>Started</th><th>Ended</th><th>Duration</th>
              <th>Category</th><th>Reason</th><th>Operator</th><th>Status</th>
            </tr></thead>
            <tbody id="vp{N}-recent-body">
              <tr><td colspan="7" style="color:var(--muted);padding:16px">Loading…</td></tr>
            </tbody>
          </table>
        </div>

        <!-- Pending ack tab -->
        <div class="tab-panel" id="tab-vp{N}-pending">
          <div id="vp{N}-pending-list">
            <div style="color:var(--muted);padding:16px">Loading…</div>
          </div>
        </div>

        <!-- History tab -->
        <div class="tab-panel" id="tab-vp{N}-history">
          <div style="padding:12px 0 8px;display:flex;gap:8px;align-items:center">
            <label style="color:var(--muted);font-size:13px">Date</label>
            <input type="date" id="vp{N}-history-date" class="date-input">
            <button class="btn-sm" onclick="vpLoadHistory('{KEY}')">Load</button>
          </div>
          <table class="data-table">
            <thead><tr>
              <th>Started</th><th>Ended</th><th>Duration</th>
              <th>Shift</th><th>Category</th><th>Reason</th><th>Status</th>
            </tr></thead>
            <tbody id="vp{N}-history-body">
              <tr><td colspan="7" style="color:var(--muted);padding:16px">Select a date above</td></tr>
            </tbody>
          </table>
        </div>

      </div><!-- tab panels -->
    </div><!-- full-width card -->

  </div><!-- .machine-grid -->
</div>
```

### 5.4 Acknowledge form (rendered inside Pending Ack tab, per event)

Each pending event renders as a card with an expandable inline form. The form is hidden until `[Acknowledge]` is clicked:

```html
<div class="ack-event-card" id="ack-card-{id}">
  <div class="ack-event-header">
    <span class="ack-event-label">
      Event #{id} — stopped {datetime(start)} — {dur(duration_seconds)}
    </span>
    <button class="btn-sm" onclick="vpToggleAckForm('{KEY}', {id})">Acknowledge</button>
  </div>
  <div class="ack-form" id="ack-form-{id}" style="display:none">
    <div class="ack-form-row">
      <label>Category</label>
      <select id="ack-cat-{id}" onchange="vpPopulateReasons('{KEY}', {id})">
        <option value="">— select —</option>
        <!-- populated from reasons cache -->
      </select>
    </div>
    <div class="ack-form-row">
      <label>Reason</label>
      <select id="ack-reason-{id}">
        <option value="">— select category first —</option>
      </select>
    </div>
    <div class="ack-form-row">
      <label>Comment</label>
      <input type="text" id="ack-comment-{id}" placeholder="optional">
    </div>
    <div class="ack-form-row">
      <label>Operator</label>
      <input type="text" id="ack-operator-{id}" placeholder="your name">
    </div>
    <div class="ack-form-actions">
      <button class="btn-sm btn-ghost" onclick="vpToggleAckForm('{KEY}', {id})">Cancel</button>
      <button class="btn-sm btn-primary" onclick="vpSubmitAck('{KEY}', {id})">Submit</button>
    </div>
    <div class="ack-msg" id="ack-msg-{id}" style="display:none"></div>
  </div>
</div>
```

### 5.5 KPI card layout (5 cards)

Rendered by `fetchShift()` into `#vp{N}-kpi-grid`:

| Card | Value | Colour |
|---|---|---|
| Stoppages (shift) | `equipment_stats.VP1.stoppage_count` | `var(--amber)` |
| Pouches (shift) | from `production/current` | `var(--green)` |
| Efficiency | `runtime / (runtime + downtime) * 100` | `var(--blue)` |
| Downtime | `Shell.fmt.hhmm(total_downtime_seconds)` | `var(--red)` |
| Unacknowledged | `equipment_stats.VP1.unacknowledged_count` | pending count > 0 → `var(--amber)`, else `var(--muted)` |

---

## 6. JS Module Architecture — `page-vp.js`

### 6.1 File pattern

`page-vp.js` is a **single file that registers two pages**. It uses an internal factory function `createVPPage(cfg)` that returns a `{ init, destroy }` module, which is then passed to `Shell.register`. This avoids duplicating hundreds of lines for VP1 and VP2.

```js
// page-vp.js

/* Shared factory for VP1 and VP2 pages. ------------------------------------ */

function createVPPage(cfg) {
  // cfg = { key: 'vp1', equipment: 'VP1', accent: 'var(--green)', label: 'VP1 Volpak Filler', n: '1' }

  let timers  = [];
  let reasons = {};  // cached from /api/downtime/reasons
  let activeEventId = null;  // currently open stoppage id for this machine

  function interval(fn, ms) { fn(); timers.push(setInterval(fn, ms)); }
  function set(id, val)      { const el = document.getElementById(id); if (el) el.textContent = val; }
  function eid(suffix)       { return `vp${cfg.n}-${suffix}`; }

  // Determine current shift column prefix ('day' or 'night')
  function shiftPrefix() { return new Date().getHours() >= 7 ? 'day' : 'night'; }

  // ... renderSkeleton, fetchLive, fetchShift, fetchActive,
  //     fetchRecent, fetchPending, fetchReasons, fetchHistory,
  //     submitAck, helpers ...

  async function init(container) {
    renderSkeleton(container);
    reasons = await fetchReasons();
    await fetchActive();          // sets activeEventId
    interval(fetchLive,    5000);
    interval(fetchShift,  10000);
    interval(fetchActive,  5000);
    interval(fetchRecent, 30000);
  }

  function destroy() {
    timers.forEach(clearInterval);
    timers = [];
    // Remove window-globals registered for this machine key
    delete window[`vpToggleAckForm`];  // only safe because both share same window fns
    delete window[`vpPopulateReasons`];
    delete window[`vpSubmitAck`];
    delete window[`vpLoadHistory`];
  }

  return { init, destroy };
}

Shell.register('vp1', createVPPage({ key:'vp1', equipment:'VP1', accent:'var(--green)', label:'VP1 Volpak Filler', n:'1' }));
Shell.register('vp2', createVPPage({ key:'vp2', equipment:'VP2', accent:'var(--blue)',  label:'VP2 Volpak Filler', n:'2' }));
```

### 6.2 `window.*` globals

Because the HTML skeleton uses inline `onclick` handlers, a small number of functions must be on `window`. They dispatch by the `key` argument to avoid collision between VP1 and VP2 (both may have been visited in the same session):

| Window function | Called from HTML | Purpose |
|---|---|---|
| `window.vpToggleAckForm(key, eventId)` | `onclick="vpToggleAckForm('vp1', 145)"` | Show/hide ack form for one event |
| `window.vpPopulateReasons(key, eventId)` | `onchange` on category select | Fill reason dropdown when category changes |
| `window.vpSubmitAck(key, eventId)` | Submit button | POST acknowledge, refresh pending list |
| `window.vpLoadHistory(key)` | Load button | Read date input, call `GET /api/downtime/events?date=...` |

These are set by `init()` and removed by `destroy()`.

### 6.3 Function responsibility map (SERVER version)

| Function | Data source | Updates | Interval |
|---|---|---|---|
| `fetchLive()` | `GET /proxy/pch01/api/downtime/recent?hours=0.25&equipment=VP1` | State badge, active banner, sidebar dot | 5 s |
| `fetchProduction()` | `GET /proxy/reports/api/production/daily?date=TODAY` | Pouches, runtime, efficiency, pph, stat rows | 30 s |
| `fetchShift()` | `GET /proxy/pch01/api/downtime/summary/shift` + production data from `shiftCache` | KPI grid (stoppages, pouches, efficiency, downtime, unacked) | 10 s |
| `fetchRecent()` | `GET /proxy/pch01/api/downtime/recent?hours=12&equipment=VP1` | Recent stoppages table | 30 s |
| `fetchPending()` | `GET /proxy/pch01/api/downtime/active` filtered: `requires_acknowledgment && !acknowledged && equipment_name === VP1` | Pending tab list + badge | on init + after ack |
| `fetchReasons()` | `GET /proxy/pch01/api/downtime/reasons` | Local `reasons` cache | Once |
| `fetchHistory(date)` | `GET /proxy/reports/api/downtime/events?date=&equipment=VP1&limit=100` | History table | On demand |

> **Key changes from initial design:**
> - `fetchLive` no longer reads from `prod/api/production/current` — state derived from recent stoppages instead
> - A new `fetchProduction()` reads from the reporting API (30s poll is sufficient, data refreshes at shift boundary)
> - `fetchPending()` uses `active` endpoint with filter instead of the missing `/pending` endpoint
> - `fetchHistory()` uses reporting API `downtime/events` instead of missing `pch01/downtime/events?date=`

### 6.4 `fetchLive` logic (SERVER version)

```js
async function fetchLive() {
  try {
    // Use very recent (15 min) events to detect live stopped state.
    // The server's /active endpoint is the ack queue, not open stoppages.
    const recent = await Shell.api(`pch01/api/downtime/recent?hours=0.25&equipment=${cfg.equipment}`);
    const list   = Array.isArray(recent) ? recent : [];
    const open   = list.find(e => e.stoppage_end_time === null);
    const state  = open ? 'STOPPED' : 'RUNNING';

    const badge = document.getElementById(eid('state-badge'));
    if (badge) { badge.textContent = state; badge.className = 'state-badge ' + Shell.stateBadgeClass(state); }

    const banner     = document.getElementById(eid('active-banner'));
    const bannerText = document.getElementById(eid('banner-text'));
    const durEl      = document.getElementById(eid('active-dur'));
    if (open) {
      const elapsed = Math.max(0, Math.round((Date.now() - new Date(open.stoppage_start_time)) / 1000));
      if (banner)     banner.style.display = 'flex';
      if (bannerText) bannerText.textContent = `${cfg.equipment} stopped — ${Shell.fmt.dur(elapsed)}`;
      if (durEl)      durEl.textContent = Shell.fmt.dur(elapsed);
    } else {
      if (banner)  banner.style.display = 'none';
      if (durEl)   durEl.textContent = '—';
    }

    set(eid('updated'), 'Updated ' + Shell.fmt.time(new Date().toISOString()));
    Shell.setDot(cfg.key, state);
  } catch {
    Shell.setDot(cfg.key, 'offline');
  }
}
```

### 6.5 `fetchProduction` logic (Reporting API)

```js
async function fetchProduction() {
  try {
    const today = new Date().toISOString().slice(0, 10);
    const d     = await Shell.api(`reports/api/production/daily?date=${today}`);
    const vp    = d[`vp${cfg.n}`.toLowerCase()] || d[cfg.equipment.toLowerCase()] || {};
    // Pick day or night shift based on wall-clock time
    const pfx   = (new Date().getHours() >= 7 && new Date().getHours() < 19) ? 'day_shift' : 'night_shift';
    const shift = vp[pfx] || {};

    const pouches  = shift.pouches                   || 0;
    const runtimeH = shift.runtime_hours             || 0;   // hours (float)
    const downtimeH= shift.downtime_hours            || 0;   // hours (float)
    const effPct   = shift.efficiency_percent        || 0;
    const pph      = shift.production_rate_per_hour  || 0;

    // Convert hours to seconds for Shell.fmt.hhmm
    const runtimeSec  = Math.round(runtimeH  * 3600);
    const downtimeSec = Math.round(downtimeH * 3600);

    set(eid('pouches'),  Shell.fmt.num(pouches));
    set(eid('pph'),      pph > 0 ? Shell.fmt.rate(pph, 'p/hr') : '—');
    set(eid('runtime'),  Shell.fmt.hhmm(runtimeSec));
    set(eid('downtime'), Shell.fmt.hhmm(downtimeSec));

    // Cache for fetchShift KPI cards
    shiftCache = { pouches, runtimeSec, downtimeSec, effPct, pph };
  } catch { /* silent — last cached values remain displayed */ }
}
```

### 6.6 `fetchShift` logic (SERVER version)

```js
async function fetchShift() {
  try {
    const summary = await Shell.api('pch01/api/downtime/summary/shift');

    // Handle both array (server) and object (dev) equipment_stats formats.
    const statsArr = summary.equipment_stats || [];
    const stats    = Array.isArray(statsArr)
      ? (statsArr.find(e => e.equipment === cfg.equipment) || {})
      : (statsArr[cfg.equipment] || {});

    const stopCount = stats.stoppage_count         ?? 0;
    const unacked   = stats.unacknowledged_count   ?? 0;
    const dtSec     = stats.total_downtime_seconds || 0;

    set(eid('shift-type'), summary.shift_type || '—');
    set(eid('shift-date'), summary.shift_date || '—');
    set(eid('kpi-shift'),  summary.shift_type || '—');

    // Use cached production data (from fetchProduction) for pouches/efficiency/downtime
    const pouches   = shiftCache.pouches   || 0;
    const effPct    = shiftCache.effPct    || 0;
    // Prefer downtime tracker seconds over reporting API (more granular for current shift)
    const downtimeSec = dtSec > 0 ? dtSec : (shiftCache.downtimeSec || 0);
    const unackedCl   = unacked > 0 ? 'var(--amber)' : 'var(--muted)';

    const kpiEl = document.getElementById(eid('kpi-grid'));
    if (kpiEl) {
      kpiEl.innerHTML =
        Shell.kpiCard('Stoppages',  stopCount,                       'var(--amber)') +
        Shell.kpiCard('Pouches',    Shell.fmt.num(pouches),          'var(--green)') +
        Shell.kpiCard('Efficiency', Shell.fmt.pct(effPct),           'var(--blue)')  +
        Shell.kpiCard('Downtime',   Shell.fmt.hhmm(downtimeSec),     'var(--red)')   +
        Shell.kpiCard('Unacked',    unacked,                         unackedCl);
    }
  } catch { /* silent */ }
}
```

### 6.7 `fetchPending` (using `active` endpoint with filter)

```js
async function fetchPending() {
  try {
    const data  = await Shell.api('pch01/api/downtime/active');
    const list  = (Array.isArray(data) ? data : [])
      .filter(e =>
        e.equipment_name === cfg.equipment &&
        e.requires_acknowledgment === true &&
        e.acknowledged === false
      );
    // ... render ack cards as before
  } catch { /* silent */ }
}
```

### 6.8 `fetchHistory` (using Reporting API events endpoint)

```js
async function fetchHistory(date) {
  const d = await Shell.api(`reports/api/downtime/events?date=${date}&equipment=${cfg.equipment}&limit=100`);
  const events = Array.isArray(d) ? d : (d.events || []);
  // Field names differ from downtime tracker:
  //   event_id, equipment, start_time, end_time (Go zero = no end), duration_minutes, shift, acknowledged
  const isZeroTime = t => !t || new Date(t).getFullYear() < 2000;
  // ...
}
```
    set(eid('pph'),      Shell.fmt.rate(pph, 'p/hr'));
    set(eid('runtime'),  Shell.fmt.hhmm(runtime));
    set(eid('downtime'), Shell.fmt.hhmm(downtime));
    set(eid('updated'),  'Updated ' + Shell.fmt.time(d.timestamp));

    Shell.setDot(cfg.key, state);
  } catch {
    Shell.setDot(cfg.key, 'offline');
  }
}
```

### 6.9 Acknowledge submit logic

```js
async function submitAck(eventId) {
  const cat      = document.getElementById(`ack-cat-${eventId}`)?.value;
  const reason   = document.getElementById(`ack-reason-${eventId}`)?.value;
  const comment  = document.getElementById(`ack-comment-${eventId}`)?.value || '';
  const operator = document.getElementById(`ack-operator-${eventId}`)?.value;
  const msgEl    = document.getElementById(`ack-msg-${eventId}`);

  if (!cat || !reason || !operator) {
    if (msgEl) { msgEl.textContent = 'Category, reason and operator name are required.'; msgEl.style.display = ''; }
    return;
  }

  try {
    await fetch('/proxy/pch01/api/downtime/acknowledge', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        event_id:        eventId,
        reason_category: cat,
        reason_detail:   reason,
        reason_comment:  comment,
        operator_name:   operator,
      }),
    });
    // Refresh pending list (removes this event) and shift KPIs (ack rate updates)
    await Promise.all([fetchPending(), fetchShift()]);
  } catch {
    if (msgEl) { msgEl.textContent = 'Submission failed — check connection.'; msgEl.style.display = ''; }
  }
}
```

---

## 7. Overview Page Integration

### 7.1 Add to MACHINES array in `page-overview.js`

```js
{
  key:      'vp1',
  label:    'VP1 Volpak',
  sub:      'PCH01 Pouch Line',
  accent:   'var(--green)',
  liveApi:  'prod/api/production/current',  // shared with VP2
  stateField: d => {
    if (d.vp1_running) return 'RUNNING';
    if (d.vp1_stopped) return 'STOPPED';
    return 'UNKNOWN';
  },
  kpis: d => {
    const pfx = new Date().getHours() >= 7 ? 'day' : 'night';
    return [
      { label: 'Pouches (shift)', value: Shell.fmt.num(d[`vp1_${pfx}_shift_pouches`]) },
      { label: 'Runtime',         value: Shell.fmt.hhmm(d[`vp1_${pfx}_shift_runtime`]) },
    ];
  },
},
{
  key:      'vp2',
  label:    'VP2 Volpak',
  sub:      'PCH01 Pouch Line',
  accent:   'var(--blue)',
  liveApi:  'prod/api/production/current',  // same endpoint
  stateField: d => {
    if (d.vp2_running) return 'RUNNING';
    if (d.vp2_stopped) return 'STOPPED';
    return 'UNKNOWN';
  },
  kpis: d => {
    const pfx = new Date().getHours() >= 7 ? 'day' : 'night';
    return [
      { label: 'Pouches (shift)', value: Shell.fmt.num(d[`vp2_${pfx}_shift_pouches`]) },
      { label: 'Runtime',         value: Shell.fmt.hhmm(d[`vp2_${pfx}_shift_runtime`]) },
    ];
  },
},
```

> **Note:** Both VP1 and VP2 cards fetch `prod/api/production/current`. The overview page fetches each machine's `liveApi` independently via `Shell.api(m.liveApi)`. This causes two identical requests. This is fine for now; if it becomes a concern, add a shared cache with a 5-second TTL.

### 7.2 Sidebar section placement

VP1 and VP2 belong under a `PCH01 LINE` section in `index.html`. The section divider already exists but is after HMPS. That ordering is correct; no sidebar restructuring needed.

---

## 8. `index.html` Changes

### 8.1 Activate sidebar links (replace disabled spans with real `<a>` tags)

**Find:**
```html
      <li class="nav-item nav-item--disabled">
        <span class="nav-link nav-link--disabled" style="--machine-accent: var(--green)">
          <span class="nav-dot nav-dot--offline"></span> VP1 Volpak <span class="nav-soon">soon</span>
        </span>
      </li>
      <li class="nav-item nav-item--disabled">
        <span class="nav-link nav-link--disabled" style="--machine-accent: var(--blue)">
          <span class="nav-dot nav-dot--offline"></span> VP2 Volpak <span class="nav-soon">soon</span>
        </span>
      </li>
```

**Replace with:**
```html
      <li class="nav-item">
        <a class="nav-link" data-page="vp1" href="#vp1" style="--machine-accent: var(--green)">
          <span class="nav-dot" id="dot-vp1"></span> VP1 Volpak
        </a>
      </li>
      <li class="nav-item">
        <a class="nav-link" data-page="vp2" href="#vp2" style="--machine-accent: var(--blue)">
          <span class="nav-dot" id="dot-vp2"></span> VP2 Volpak
        </a>
      </li>
```

### 8.2 Add script tag

Add after the existing page-hmps.js script tag:

```html
<script src="/pages/page-vp.js"></script>
```

---

## 9. `config.json` Change

```json
{
  "port": 8090,
  "log_file": "logs/plant_dashboard.log",
  "proxy_timeout_seconds": 5,
  "proxy_targets": {
    "f820":    "http://localhost:8086",
    "frb":     "http://localhost:8087",
    "hmps":    "http://localhost:8085",
    "pch01":   "http://localhost:8083",
    "prod":    "http://localhost:8082",
    "reports": "http://localhost:8084"
  }
}
```

---

## 10. Implementation Checklist

### Phase 1 — Wiring (config + HTML)
- [x] Add `"prod": "http://localhost:8082"` to `config.json` (added for local dev)
- [x] Activate VP1/VP2 sidebar links in `index.html`
- [x] Add `<script src="/pages/page-vp.js"></script>` to `index.html`
- [x] Create initial `page-vp.js` (full implementation, local API version)

### Phase 2–5 — Initial page-vp.js (local dev version — working)
- [x] `renderSkeleton`, `fetchLive`, `fetchActive`, `fetchShift`, `fetchRecent`
- [x] `fetchPending`, `fetchReasons`, `submitAck`, `fetchHistory`
- [x] Sidebar dots, active banner, KPI cards
- [x] Fix stoppages null-check (missing equipment in array returns 0 not —)
- [x] Fix runtime/efficiency (elapsed time calc when PLC counters are 0)

### Phase 6 — Overview page
- [x] VP1/VP2 MACHINES entries in `page-overview.js`

### Phase 7 — Server API rewrite
- [x] Change `config.json`: `"pch01": "http://10.109.10.8:8083"`
- [x] Change `config.json`: `"reports": "http://10.109.10.8:8084"`
- [x] Rewrite `fetchLive()`: state from `recent?hours=0.25` null-end-time check + active banner
- [x] Add `fetchProduction()`: pouches/runtime/efficiency from `reports/api/production/daily`
- [x] Rewrite `fetchShift()`: handle array `equipment_stats`, use `shiftCache` from `fetchProduction`
- [x] Rewrite `fetchPending()`: filter `active` endpoint (`requires_acknowledgment && !acknowledged`)
- [x] Rewrite `fetchHistory()`: use `reports/api/downtime/events?date=&equipment=`
- [x] Remove `fetchActive()` (merged into `fetchLive`)
- [x] Remove `calcShiftElapsed()` (no longer needed)
- [x] Update `shiftCache` schema: `{ pouches, runtimeSec, downtimeSec, effPct, pph }`
- [x] Wire `fetchProduction` into `init()` polling (30s interval)
- [x] Rebuild `plant_dashboard.exe` (clean build)
- [x] Restart dashboard process (Stop-Process + relaunch)
- [x] End-to-end verified: VP2 = 41,592 pouches, 79.5% eff, 4,360 p/hr, 9 stoppages, 1 unacked

### Phase 8 — Server deployment (separate milestone)
- [ ] Smoke-test VP1/VP2 pages against live server
- [ ] Verify acknowledge workflow against server DB
- [ ] Verify history loads real historical events

---

## 11. Local Test Setup

```powershell
# Terminal 1 — downtime tracker (PCH01 mode, SQLite, local dev config)
cd "d:\PCH01_Production\source\downtime_tracker"
.\downtime_tracker.exe -config pch01_config_dev.json

# Terminal 2 — production monitor
cd "d:\PCH01_Production\source\production_monitor"
.\production_monitor.exe

# Terminal 3 — plant dashboard (restart after config.json change)
cd "d:\PCH01_Production\source\plant_dashboard"
.\plant_dashboard.exe

# Browser
# http://localhost:8090/#vp1
# http://localhost:8090/#vp2
# http://localhost:8090/#overview
```

> Note: The downtime tracker (`pch01_config_dev.json`) points NATS to `10.109.10.8:4222`. If the server is unreachable, VP1_Stopped/VP2_Stopped tags won't be observed but the API and DB will still serve existing data.  
> The production monitor subscribes to `plc.PCH01` on the same NATS server.

---

## 12. Server Deployment (separate milestone)

This is a separate task with its own maintenance window. Do not mix with the local dev work above.

- [ ] Confirm production monitor config for server PostgreSQL (`pch01_production` DB)
- [ ] Build `production_monitor.exe` with server config
- [ ] Copy `production_monitor.exe` + config to `D:\Services\production_monitor\` on server
- [ ] Install as NSSM service `PCH01_ProductionMonitor_v3`
- [ ] Confirm downtime tracker `pch01_config.json` is current on server (PostgreSQL `pch01_downtime`)
- [ ] Restart `Filler820_PlantDashboard` service (picks up new `prod` proxy from config)
- [ ] Smoke-test VP1/VP2 pages on server

---

## 13. Design Decisions Log

| Date | Decision | Rationale |
|---|---|---|
| 2026-07-07 | Single `page-vp.js` file registers both VP1 and VP2 via factory | Avoids duplicating ~400 lines; parameter differences are only `key`, `equipment`, `accent`, `label` |
| 2026-07-07 | `prod` as proxy key for production monitor (local dev) | Short, distinct from `pch01`; consistent with `f820`, `frb`, `hmps` naming |
| 2026-07-07 | No trend chart in Phase 1 | Scope control; snapshots API exists and can be added later |
| 2026-07-07 | Initial implementation used local `production_monitor` (:8082) for live booleans | Fastest path to a working local page; server API differences discovered afterward |
| 2026-07-07 | Server rewrite: drop `prod` dependency, use `reports` API for production data | `reports` API (port 8084) is authoritative and already on server; runtime data in hours is more accurate than PLC counters which are often 0 |
| 2026-07-07 | Server rewrite: derive machine state from `recent?hours=0.25` null end_time | Server `/active` endpoint is a pending-ack queue (2000 closed events), not live state; recent endpoint is the only way to find open stoppages |
| 2026-07-07 | Server rewrite: `fetchPending` filters `active` endpoint instead of `/pending` | `/pending` returns 404 on server; `active` with `requires_acknowledgment && !acknowledged` gives the same semantics |
| 2026-07-07 | History tab uses `reports/api/downtime/events` not `pch01/api/downtime/events` | `pch01/api/downtime/events?date=` returns 404 on server; reporting API has the correct endpoint with `date` + `equipment` filter |

---

## 14. Open Questions

| # | Question | Status |
|---|---|---|
| 1 | Does `production_monitor` reliably reset shift counters at 07:00/19:00? | 🟡 Moot — production monitor is no longer the data source; reporting API is used instead |
| 2 | On the server, will `production_monitor` connect to `pch01_production` PostgreSQL or still use SQLite? | 🟡 Moot — same as above |
| 3 | `window.vpToggleAckForm` etc. shared between VP1 and VP2 — destroy collision risk | ✅ Resolved — `window._vpHandlers` dispatch map keyed by `cfg.key` |
| 4 | Should the Pending Ack tab auto-open when there are pending events on page load? | ❓ Open — deferred to Phase 7 polish |
| 5 | `min_stoppage_duration = 30s` — is this correct for VP1/VP2? | ✅ Confirmed — server has 114s minimum events; short stoppages flag = `requires_acknowledgment: false` (operators don’t need to action them) |
| 6 | Does `reports/api/production/daily?date=TODAY` update continuously during a shift or only at shift boundary? | ❓ Open — observed today’s data (pouches=39,038 at 12:05) suggests it updates continuously. Verify polling interval needed. |
| 7 | `end_time: "0001-01-01T00:00:00Z"` in reporting API events — Go zero time — how to detect closed vs open? | ✅ Resolved — detect with `new Date(e.end_time).getFullYear() < 2000`; treat as “no end time” |
| 8 | Overview cards for VP1/VP2 call `prod/api/production/current` which is now irrelevant for server. How to update overview cards? | ❓ Open — overview cards need to be rewritten to use `reports/api/production/daily` after Phase 7. Add to Phase 7 scope. |

---

## 15. Change Log

| Date | Change |
|---|---|
| 2026-07-07 | Document created — full specification based on code analysis of all four existing page modules and both backend services |
| 2026-07-07 | Implementation complete (Phases 1–6): `config.json`, `index.html`, `page-vp.js` (576 lines), `page-overview.js` VP1/VP2 MACHINES entries, `plant_dashboard.exe` rebuilt |
| 2026-07-07 | Server API discovery — both backend services confirmed live on server (10.109.10.8:8083/8084); API format differences documented; legacy dashboard code confirmed handling pattern |
| 2026-07-07 | Phase 7 complete — `config.json` pointed at server; `page-vp.js` rewritten for server APIs: `fetchLive` state from `recent?hours=0.25`, `fetchProduction` from reporting API, `fetchShift` handles array `equipment_stats`, `fetchPending` filters `active`, `fetchHistory` uses reporting API events endpoint. Verified: VP2 41,592 pouches, 79.5% eff, 9 stoppages |
