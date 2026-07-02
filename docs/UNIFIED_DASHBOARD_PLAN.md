# Unified Production Dashboard — Plan & Specification

**Created:** 2026-07-01  
**Status:** Planning — not yet implemented  
**Target service name:** `plant_dashboard`  
**Target port:** `8090`

---

## 1. Background & Objectives

### Why This Plan Exists

The production monitoring system has grown organically into a collection of individual machine dashboards, each built at a different time with different design conventions:

| Dashboard | Port | Served by | Design era |
|---|---|---|---|
| PCH01 / HMPS Dashboard (v1.1) | 8081 | `dashboard.exe` (Go + Gin) | Oct 2025 – Mar 2026 |
| Filler 820 Dashboard | 8086 | `filler820_monitor.exe` (Go) | Jun 2026 |

The PCH01 dashboard is the primary UI currently in use on the server — it covers VP1, VP2, and HMPS via a left-hand sidebar. The Filler 820 dashboard is a separate, purpose-built single-page app with a noticeably more refined visual design.

As the plant expands (KS_Line, future batch systems, additional fillers) this fragmented approach will become unmanageable. Operators navigating between multiple browser tabs on different ports is not acceptable for a production environment.

### Objectives

1. **One URL** — all machines accessible from a single browser address.
2. **Uniform visual language** — identical layout, colour system, component shapes and typography across every machine page.
3. **Extensible by design** — adding a new machine requires adding a page module and a data-source entry, not redesigning the dashboard.
4. **Best-of-both** — take the refined dark industrial design and KPI card layout from Filler 820; keep the multi-machine sidebar scope and chart analytics from the PCH01 dashboard.
5. **No regression** — each existing machine service continues to run on its own port with its own API. The unified dashboard is a consumer, not a replacement.

---

## 2. Current State Assessment

### What the PCH01 Dashboard (port 8081) Does Well
- Multi-machine sidebar navigation with section grouping
- WebSocket for live alarm badge counts
- ApexCharts trend charts on the analytics page
- HMPS case-rate and efficiency reports (backed by `hmps_production` PostgreSQL)
- Downtime acknowledgment workflow (VP1/VP2)

### What the Filler 820 Dashboard (port 8086) Does Well
- Deep dark industrial theme (`#0b0f1c`) — significantly more legible on factory floor monitors
- CSS custom property design token system — a single variable change reskins the whole UI
- Large KPI number cards — stoppages, efficiency %, live cans/min, run %, stop %, fault time
- 5-state time distribution bars (Running / Stopped / Held / Build-Back / Fault) — each proportional to actual shift time
- In-page fault code annotation editor — operators can name fault codes without any external tool
- Shift reports tab — last 30 shifts, efficiency trend at a glance
- Self-contained polling fetch — simple, no WebSocket complexity for this type of data

### Weaknesses to Address in the New Dashboard
- PCH01 dashboard reads SQLite DBs directly from relative paths — fragile, couples frontend to backend file layout
- PCH01 dashboard uses Gin, a heavy web framework not used elsewhere in the project
- Filler 820 dashboard has no trend charts
- No shared component library — every page currently reinvents status badges, KPI cards, tables
- No Plant Floor overview — there is no single screen showing all machines' status at a glance

---

## 3. Architecture Decision

### Approach: Pure-Frontend with API Proxy Gateway

The new unified dashboard is a **single Go service** (`plant_dashboard`) that:

1. Serves all static files (HTML, CSS, JS) from a `web/` directory
2. Proxies API requests to each machine's individual service on the server

The browser only talks to one origin (`http://server:8090`). The Go proxy layer forwards requests internally, eliminating cross-origin (CORS) issues between services. Each machine service continues to run unchanged on its own port.

```
Browser (port 8090)
      │
      ├─ GET /static/*         ──→  plant_dashboard serves web/ files
      │
      ├─ GET /proxy/f820/*     ──→  http://localhost:8086/api/filler820/*
      ├─ GET /proxy/hmps/*     ──→  http://localhost:8085/api/*
      ├─ GET /proxy/pch01/*    ──→  http://localhost:8083/api/*  (downtime)
      └─ GET /proxy/reports/*  ──→  http://localhost:8084/api/*  (reporting API)
```

### Why Not a New Backend with Its Own DB?

The individual machine services (filler820_monitor, downtime_tracker, etc.) are already the authoritative data stores. Adding a second backend that queries PostgreSQL directly would duplicate business logic and create split-brain data access issues. The proxy approach keeps each service as a single source of truth.

### Why Not Serve from an Existing Service?

Adding the unified dashboard to, say, `filler820_monitor` would violate the single-responsibility principle and create a deployment coupling — a change to the F820 service could break the VP1 dashboard. A standalone `plant_dashboard` service can be deployed, restarted, and updated independently.

### Frontend Architecture: Vanilla JS Module Pattern

No framework. No build step. The frontend uses:
- **HTML** — one `index.html` with a sidebar + content shell
- **CSS** — a single `plant.css` design system file (CSS variables + components)
- **JS** — one `plant.js` loader + per-page module files (e.g., `page-f820.js`, `page-vp1.js`)
- **ApexCharts** — local copy from `lib/apexcharts.min.js` for trend charts
- No other dependencies

Page modules are loaded on demand when the sidebar link is clicked. Each module exports an `init()` and `destroy()` function. The shell calls them on navigation.

---

## 4. Design System

All design tokens are defined once in `plant.css` `:root`. Every component in every page module uses only these tokens — no hardcoded hex values anywhere.

### Colour Tokens

```css
:root {
  /* Backgrounds — darkest to lightest */
  --bg:        #0b0f1c;   /* page background */
  --surface:   #131829;   /* cards, sidebar */
  --surface2:  #1b2138;   /* table rows, input bg, bar tracks */
  --surface3:  #232b48;   /* hover states */

  /* Borders */
  --border:    #293050;
  --border2:   #3a4568;   /* focus rings */

  /* Text */
  --text:      #dde4f5;   /* primary */
  --muted:     #8895ba;   /* labels, secondary info */
  --subtle:    #505c80;   /* disabled, placeholder */

  /* Semantic colours */
  --green:     #4ade80;   /* running, OK, success */
  --red:       #f87171;   /* fault, stopped, error */
  --amber:     #fbbf24;   /* held, warning, active stoppage */
  --orange:    #fb923c;   /* build-back, fault time */
  --blue:      #60a5fa;   /* informational, efficiency */
  --purple:    #c084fc;   /* interlock, special states */
  --cyan:      #22d3ee;   /* accent, link, HMPS highlight */
  --gray:      #94a3b8;   /* unknown, offline */

  /* Accent (brand) */
  --accent:    #60a5fa;   /* sidebar active link, buttons */

  /* Typography */
  --font-sans: 'Segoe UI', system-ui, sans-serif;
  --font-mono: 'Consolas', 'Courier New', monospace;
  --font-size-base: 14px;

  /* Radius */
  --radius-sm: 4px;
  --radius:    8px;
  --radius-lg: 12px;
}
```

### Machine Colour Identity

Each machine gets one identifying accent used for its sidebar entry glow and page header stripe. This makes it immediately clear which machine's page you are on.

| Machine | Accent | Reason |
|---|---|---|
| VP1 Volpak | `#4ade80` (green) | Primary line, typically running |
| VP2 Volpak | `#60a5fa` (blue) | Secondary line |
| Filler 820 | `#fbbf24` (amber) | Can line, distinct from pouch lines |
| HMPS | `#c084fc` (purple) | Case packer, separate line |
| KS_Line (future) | `#22d3ee` (cyan) | Conveyor |
| Retort (future) | `#fb923c` (orange) | Batch, high-temperature process |

### Core Components (defined once in `plant.css`, used everywhere)

| Component class | Description |
|---|---|
| `.card` | Surface card with border and padding |
| `.card-title` | Uppercase label at top of card |
| `.state-badge` | Full-width machine state block (RUNNING / FAULT etc.) |
| `.kpi-grid` | CSS grid of KPI number cards |
| `.kpi-card` | Individual KPI with label + large number |
| `.time-distribution` | 5-bar horizontal time breakdown strip |
| `.stoppage-table` | Stoppages table with active-row highlighting |
| `.tab-bar` / `.tab-btn` / `.tab-panel` | Tabbed content within a card |
| `.stat-row` | Label + value row for machine details |
| `.sidebar-badge` | Numeric notification badge on nav links |
| `.pill` | Small coloured inline label (shift name, recipe) |
| `.chart-container` | Fixed-height div for ApexCharts |

---

## 5. Information Architecture

### Sidebar Structure

```
┌─────────────────────────┐
│  ⬡  Plant Monitor       │  (header)
├─────────────────────────┤
│  PLANT FLOOR            │  (section label)
│  📊  Overview           │  → summary of all machines
├─────────────────────────┤
│  PCH01 LINE             │
│  ●  VP1 Volpak Filler   │
│  ●  VP2 Volpak Filler   │
├─────────────────────────┤
│  CAN LINE               │
│  ●  Filler 820          │
├─────────────────────────┤
│  HMPS LINE              │
│  ●  HMPS Case Packer    │
├─────────────────────────┤
│  REPORTING              │
│  📈  Shift Reports      │
│  📉  Downtime Analysis  │
├─────────────────────────┤
│  SYSTEM                 │
│  ⚙  Service Status      │
└─────────────────────────┘
│  ● Connected  14:32:01  │  (footer)
└─────────────────────────┘
```

The sidebar status dot next to each machine name is colour-coded live: green = running, amber = held/stopped, red = fault, grey = offline/no data.

---

## 6. Page Specifications

### 6.1 Plant Floor Overview (`page-overview.js`)

**Purpose:** Single-screen at-a-glance health of the entire plant. Intended to be on a wall-mounted monitor.

**Layout:** Responsive grid of machine cards (2×2 for current 4 machines, expands automatically).

**Each machine card shows:**
- Machine name + accent stripe
- State badge (RUNNING / FAULT / STOPPED / OFFLINE)
- Current production rate (cans/min or cases/hr)
- Shift output count (cans or cases produced this shift)
- Efficiency % (running time ÷ shift elapsed)
- Active stoppage indicator (amber pulse if stopped > 30s)
- Last-updated timestamp

**Refresh:** 5s polling per machine via `/proxy/<machine>/live` or equivalent.

---

### 6.2 VP1 Volpak Filler (`page-vp1.js`)

**Data source:** PCH01 Downtime Tracker (`/proxy/pch01/`) — VP1 tags from `plc.PCH01` via NATS; downtime events from `pch01_downtime` PostgreSQL.

**Layout:** Two-column (left panel + main) — same grid as Filler 820.

**Left panel:**
- State badge (RUNNING / STOPPED colour-coded)
- Machine details: current shift, shift number, shift start time
- Production stats: pouch count this shift, total pouches, shift avg pouches/hr
- Last updated

**Right panel — KPI cards (same 7 as F820):**
- Stoppages this shift
- Pouches produced
- Efficiency %
- Current pouches/hr (+ shift average reference)
- Running %
- Stopped %
- Unacknowledged downtime events (amber if > 0)

**Right panel — Time distribution (5 bars):**
Running / Stopped / Idle / Unaccounted / (5th to be confirmed from VP1 tag set)

**Full-width lower section — tabs:**
- Stoppages (last 50 — with reason codes, HMI acknowledgment status)
- Shift Reports (last 30 shifts, efficiency trend)
- Downtime Reasons (breakdown by category)

---

### 6.3 VP2 Volpak Filler (`page-vp2.js`)

Identical structure to VP1. Separate data stream (`VP2_Stopped` tag; `equipment_name = VP2` in downtime DB).

---

### 6.4 Filler 820 (`page-f820.js`)

**Data source:** Filler 820 Monitor (`/proxy/f820/`) — existing API fully maps to this page.

**This is the reference implementation.** The existing `web/index.html` layout is the canonical design template for all machine-specific pages. This page is a direct migration of the existing F820 dashboard into the unified shell.

**Layout:** Two-column (matches current F820 layout exactly).

**Left panel:** State badge (PackML states: RUNNING / STOPPED / HELD / FAULT / ESTOP / BUILD_BACK / INTERLOCK) + machine details + production counters.

**Right panel — KPI cards:** Stoppages, Cans Produced, Efficiency %, Live Cans/Min (+ avg), Running %, Stopped %, Fault Time.

**Right panel — Time distribution:** Running / Stopped / Held / Build-Back / Fault.

**Full-width lower section — tabs:**
- Stoppages (last 50)
- Shift Reports (last 30)
- Fault Codes (view + edit inline)

**Trend chart (new addition over existing F820):** Cans/min over the last 4 hours — ApexCharts area chart using `/proxy/f820/shifts` history data.

---

### 6.5 HMPS Case Packer (`page-hmps.js`)

**Data source:** HMPS Downtime Tracker (`/proxy/hmps/`) — `hmps_auto_reason` mode; `hmps_production` PostgreSQL.

**Layout:** Two-column (matches F820 template).

**Left panel:**
- State badge: RUNNING / STOPPED / FAULT colour-coded
- Active fault (first active `FAULTS.F[n]` bit + description from category mapping)
- Machine details: recipe (Jelly / Gravy / Soup / Pate), current shift, shift start
- Production: cases packed this shift, current case rate

**Right panel — KPI cards:**
- Stoppages this shift
- Cases packed
- Efficiency %
- Current cases/hr (+ shift avg)
- Running %
- Stopped %
- Down time (hh:mm)

**Right panel — Time distribution:** Running / Stopped / Idle / Down

**Full-width lower section — tabs:**
- Stoppages (last 50 — with auto-assigned fault reason and category)
- Shift Reports (last 30 — from `hmps_daily_reports`)
- Fault Catalogue (display all 70 FAULTS.F[n] descriptions from category mapping)

---

### 6.6 Shift Reports (`page-reports.js`)

**Purpose:** Cross-machine production report for a selected date or date range.

**Layout:** Date picker at top, then a table per machine showing:
- Shift date
- Day shift output (count + efficiency)
- Night shift output (count + efficiency)
- Total downtime events
- Worst stoppage (longest duration)

**Charts:** ApexCharts grouped bar — daily output per machine over selected range.

**Data sources:** `/proxy/f820/reports`, `/proxy/hmps/reports/range`, `/proxy/pch01/downtime/events`

---

### 6.7 Downtime Analysis (`page-downtime.js`)

**Purpose:** Cross-machine downtime comparison and reason-code breakdown.

**Layout:** Date range picker + machine filter. Two chart panels + a detail table.

**Charts:**
- Stacked bar: downtime minutes per day per machine (ApexCharts)
- Donut: top 5 reasons across all machines

**Table:** All events in range, sortable by machine / duration / reason.

**Data sources:** Same as reports page, downtime endpoints.

---

### 6.8 Service Status (`page-status.js`)

**Purpose:** Internal health check page for IT/engineering. Shows connectivity status of every backend service.

**Layout:** Simple table of services.

| Service | Port | Status | Last Seen | DB Connection |
|---|---|---|---|---|
| Filler 820 Monitor | 8086 | ● Online | 2s ago | PostgreSQL OK |
| HMPS Downtime Tracker | 8085 | ● Online | 1s ago | PostgreSQL OK |
| PCH01 Downtime Tracker | 8083 | ⚠ Degraded | 30s ago | SQLite |
| Reporting API | 8084 | ● Online | 5s ago | — |

---

## 7. API Proxy Layer Design

The `plant_dashboard` Go backend exposes a single set of proxy routes. The frontend only knows about `/proxy/*` paths — never about individual service ports.

### Proxy Route Mapping

| Dashboard URL | Proxied To | Notes |
|---|---|---|
| `GET /proxy/f820/live` | `http://localhost:8086/api/filler820/live` | Live machine state |
| `GET /proxy/f820/shifts/current` | `http://localhost:8086/api/filler820/shifts/current` | Current shift data |
| `GET /proxy/f820/downtime/recent` | `http://localhost:8086/api/filler820/downtime/recent` | Last 50 stoppages |
| `GET /proxy/f820/downtime/current` | `http://localhost:8086/api/filler820/downtime/current` | Active stoppage |
| `GET /proxy/f820/reports` | `http://localhost:8086/api/filler820/reports` | Shift reports |
| `GET /proxy/f820/fault-codes` | `http://localhost:8086/api/filler820/fault-codes` | Fault code list |
| `POST /proxy/f820/fault-codes` | `http://localhost:8086/api/filler820/fault-codes` | Update fault description |
| `GET /proxy/hmps/downtime/active` | `http://localhost:8085/api/downtime/active` | Active HMPS stoppages |
| `GET /proxy/hmps/downtime/recent` | `http://localhost:8085/api/downtime/recent` | Recent HMPS stoppages |
| `GET /proxy/hmps/downtime/summary/shift` | `http://localhost:8085/api/downtime/summary/shift` | Current shift summary |
| `GET /proxy/hmps/reports/daily` | `http://localhost:8085/api/reports/daily` | Daily shift report |
| `GET /proxy/hmps/reports/range` | `http://localhost:8085/api/reports/range` | Date-range reports |
| `GET /proxy/hmps/health` | `http://localhost:8085/api/health` | Service health |
| `GET /proxy/pch01/downtime/active` | `http://localhost:8083/api/downtime/active` | Active VP1/VP2 stoppages |
| `GET /proxy/pch01/downtime/recent` | `http://localhost:8083/api/downtime/recent` | Recent VP1/VP2 stoppages |
| `GET /proxy/pch01/downtime/reasons` | `http://localhost:8083/api/downtime/reasons` | Reason codes |
| `GET /proxy/pch01/health` | `http://localhost:8083/api/health` | Service health |
| `GET /proxy/reports/*` | `http://localhost:8084/api/*` | Reporting API pass-through |

### Proxy Implementation Notes

- Use Go's `httputil.ReverseProxy` — minimal code, production-grade
- One `ProxyTarget` struct per machine: `{Name, BaseURL, TimeoutSeconds}`
- If a target returns non-200 or connection fails: return `{"error": "service unavailable", "service": "f820"}` with HTTP 503
- Log each proxy error with the target name — makes debugging fast
- No caching at the proxy layer (data is real-time; each service handles its own caching)

### Service Discovery Config (`config.json`)

```json
{
  "port": 8090,
  "proxy_targets": {
    "f820":    "http://localhost:8086",
    "hmps":    "http://localhost:8085",
    "pch01":   "http://localhost:8083",
    "reports": "http://localhost:8084"
  },
  "proxy_timeout_seconds": 5
}
```

Adding a new machine = adding one line to `proxy_targets`.

---

## 8. Frontend Module System

### File Structure

```
source/plant_dashboard/
├── main.go                      Go static server + proxy
├── go.mod
├── config.json
├── logs/
└── web/
    ├── index.html               Shell: sidebar + content area
    ├── plant.css                Full design system (tokens + all components)
    ├── shell.js                 Navigation, page loading, sidebar badge updates
    ├── pages/
    │   ├── page-overview.js     Plant floor overview
    │   ├── page-vp1.js          VP1 Volpak detail
    │   ├── page-vp2.js          VP2 Volpak detail
    │   ├── page-f820.js         Filler 820 detail
    │   ├── page-hmps.js         HMPS detail
    │   ├── page-reports.js      Shift reports
    │   ├── page-downtime.js     Downtime analysis
    │   └── page-status.js       Service status
    └── lib/
        └── apexcharts.min.js    Charting library (local copy)
```

### Page Module Contract

Every page module in `pages/` must export two functions:

```javascript
// Called when user navigates TO this page
export function init(container) {
  // Start polling, render initial content into container
}

// Called when user navigates AWAY from this page
export function destroy() {
  // Clear all setInterval timers, abort any pending fetch calls
}
```

`shell.js` manages navigation: it calls `destroy()` on the current module before calling `init()` on the new one. This prevents multiple polling loops stacking on top of each other.

### Shared Utilities in `shell.js`

Functions available to all page modules:

```javascript
Shell.api(path)          // fetch('/proxy/' + path), returns parsed JSON
Shell.fmt.count(n)       // "12,345" locale-formatted number
Shell.fmt.duration(s)    // "2h 14m" from seconds
Shell.fmt.time(iso)      // "14:32:01" from ISO timestamp
Shell.fmt.pct(n)         // "87.3%" from 0-100 float
Shell.badge(page, n)     // Update sidebar badge count for a page key
Shell.stateColour(state) // Returns CSS var name for a machine state string
Shell.kpiCard(label, value, colour) // Returns KPI card HTML string
Shell.timeBar(label, secs, totalSecs, colour) // Returns time-bar row HTML
```

---

## 9. Implementation Phases

### Phase 1 — Foundation + Filler 820 (Estimated: 1–2 sessions)

**Deliverables:**
- `source/plant_dashboard/` service created with Go proxy backend
- `web/index.html` shell with sidebar + content area
- `plant.css` complete design system
- `shell.js` navigation manager
- `page-f820.js` — Filler 820 page, functionally equivalent to current `web/index.html`
- `page-overview.js` — Plant Floor Overview with Filler 820 card only (other machines show "Not yet connected")

**Test:** `http://localhost:8090` — Filler 820 data live, same functionality as current :8086 dashboard.

**Note:** The current Filler 820 `web/index.html` remains in place as a fallback. Both URLs serve valid dashboards during transition.

---

### Phase 2 — HMPS Integration (Estimated: 1 session)

**Prerequisites:** HMPS services deployed to server (from HMPS rebuild plan — see `PROJECT_RECOVERY.md`).

**Deliverables:**
- `page-hmps.js` — HMPS page using recovered downtime tracker API
- Overview card for HMPS added to plant overview
- Sidebar HMPS status dot live

---

### Phase 3 — VP1 / VP2 Integration (Estimated: 1–2 sessions)

**Prerequisites:** PCH01 Downtime Tracker deployed to server (currently running on dev machine — data loss risk).

**Deliverables:**
- `page-vp1.js` and `page-vp2.js` using PCH01 downtime tracker API
- Overview cards for VP1/VP2 added
- Sidebar status dots live for all 4 machines

---

### Phase 4 — Reports & Downtime Analysis (Estimated: 1 session)

**Deliverables:**
- `page-reports.js` — unified shift reports with ApexCharts grouped bar
- `page-downtime.js` — cross-machine downtime analysis
- `page-status.js` — service health panel

---

### Phase 5 — Production Hardening (Estimated: 1 session)

**Deliverables:**
- NSSM service installer for `plant_dashboard` (`scripts/install_plant_dashboard.ps1`)
- Firewall rule for port 8090
- `page-f820.js` trend chart (cans/min over last 4 hours)
- Auto-reconnect indicator in sidebar footer when any service is unreachable
- Retire legacy Filler 820 embedded dashboard (or keep as backup)

---

### Phase 6 — Future Machine Extensibility

**Adding a new machine** requires only:
1. Add one entry to `config.json` `proxy_targets`
2. Create one new `pages/page-<machine>.js` file
3. Add one `<li>` entry to `index.html` sidebar
4. Add one card to `page-overview.js` grid

No changes to `main.go`, no changes to `plant.css`, no changes to any other page module.

---

## 10. Extensibility Design for Future Plants

### Machine Descriptor Object

Each page module registers itself with a machine descriptor that drives both the overview card and the sidebar:

```javascript
const MACHINE = {
  key:       'f820',           // proxy route prefix
  name:      'Filler 820',     // display name
  section:   'CAN LINE',       // sidebar section header
  accent:    'var(--amber)',    // machine identity colour
  liveApi:   '/proxy/f820/live',
  stateKey:  'state',          // field in live response containing state string
  rateLabel: 'cans/min',
  rateKey:   'cans_per_min',
  countLabel:'Cans this shift',
  countKey:  'cans_produced',
};
```

The Plant Floor Overview reads all registered machine descriptors and renders one card per machine automatically. This means the overview page never needs to be edited when adding a new machine.

### Minimum Contract for a New Machine's API

Any new machine service must expose at minimum:

```
GET /api/<machine>/live
Response: {
  "state":          "RUNNING",        // string — any value
  "rate":           52.3,             // numeric — production rate this minute
  "count":          12450,            // integer — units produced this shift
  "efficiency_pct": 87.4,             // float — running time %
  "active_stoppage": false,           // bool
  "last_updated":   "2026-07-01T..."  // ISO timestamp
}
```

With this contract satisfied, the new machine appears on the Plant Floor Overview automatically.

---

## 11. Open Questions / Decisions Needed

| # | Question | Impact | Decision |
|---|---|---|---|
| 1 | Should the unified dashboard also replace the VP1/VP2 API currently served by the PCH01 dashboard (port 8081) or just consume its downtime tracker API? | Determines if `dashboard.exe` can be retired | Recommend: consume downtime tracker (:8083), retire :8081 dashboard |
| 2 | Should the Filler 820 standalone dashboard (port 8086) remain accessible after the unified dashboard is deployed? | Fallback and testing | Recommend: yes, keep as backup during transition |
| 3 | Port 8090 for the unified dashboard — any conflict on server? | Firewall, NSSM | Needs verification on server |
| 4 | Should the overview page auto-refresh sidebar status dots via individual `/health` calls or via a single aggregated `/api/status` endpoint in the dashboard backend? | Architecture | Recommend: aggregated endpoint to reduce browser request count |
| 5 | For VP1/VP2: does the PCH01 downtime tracker expose a `/api/live` equivalent (current machine state from NATS)? | VP1/VP2 detail page completeness | Review PCH01 downtime tracker source — may need a new endpoint |

---

## 12. Key Reference Files

| File | Purpose |
|---|---|
| `source/filler820_monitor/web/index.html` | Reference implementation — canonical page layout |
| `source/dashboard/static/index.html` | PCH01 dashboard — sidebar structure reference |
| `source/dashboard/static/css/dashboard.css` | PCH01 CSS — component patterns to avoid/replace |
| `source/dashboard/static/js/hmps_overview.js` | HMPS live data rendering — port to page-hmps.js |
| `source/dashboard/static/js/hmps_reports.js` | HMPS reports rendering — port to page-reports.js |
| `source/dashboard/static/js/hmps_production_charts.js` | ApexCharts patterns for shift-over-time charts |
| `source/dashboard/static/js/analytics.js` | PCH01 analytics — reference for downtime analysis charts |
| `source/dashboard/lib/apexcharts.min.js` | Chart library — copy to `plant_dashboard/web/lib/` |
| `source/downtime_tracker/api/handlers.go` | HMPS + PCH01 downtime API reference |
| `source/filler820_monitor/main.go` (lines 1307–1320) | F820 API endpoint list |
| `PROJECT_RECOVERY.md` | HMPS rebuild plan + deployment checklist |
