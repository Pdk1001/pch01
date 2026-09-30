# VP1 / VP2 Unified Dashboard Integration Plan

**Created:** 2026-07-07  
**Target:** `source/plant_dashboard` — port 8090  
**Status:** Planning

---

## 1. What VP1/VP2 Are

VP1 and VP2 are Volpak pouch fillers on the PCH01 production line, monitored by two separate Go services:

| Service | Port | Proxy key in config.json | What it provides |
|---|---|---|---|
| `downtime_tracker` | 8083 | `pch01` (already wired) | Stoppage events, shift downtime stats, operator acknowledgment |
| `production_monitor` | 8082 | `prod` (**to be added**) | Live machine state (vp1_running/stopped booleans), pouch counters, shift runtime/downtime accumulation |

Both services run on the **dev machine only** until the PCH01 deployment milestone. This plan builds the dashboard pages locally; they automatically become useful once the services move to the server.

---

## 2. Server Dependency

> ⚠️ The PCH01 downtime tracker and production monitor are **not yet on the server** (running locally at 10.109.10.197). The VP1/VP2 pages will show `502 Service Unavailable` on the server until those services are deployed and configured there.  
> This is a known, accepted limitation (documented in `docs/UNIFIED_DASHBOARD_PLAN.md`).  
> The sidebar entries are currently shown as disabled/greyed "soon" placeholders — we will activate them.

---

## 3. API Reference

### 3.1 Downtime Tracker — `/proxy/pch01/api/*`

| Endpoint | Use |
|---|---|
| `GET /api/downtime/active` | Active stoppages — any VP1/VP2 entries = machine stopped. Includes `stoppage_start_time` for live duration. |
| `GET /api/downtime/recent?hours=12&equipment=VP1` | Recent stoppage history for this machine. Returns array of `DowntimeEvent`. |
| `GET /api/downtime/summary/shift` | Current shift stats. Response has `equipment_stats.VP1` and `equipment_stats.VP2` with `stoppage_count`, `total_downtime_seconds`, `acknowledged_count`. |
| `GET /api/downtime/pending` | Stoppages ≥10 min without operator reason — drives the "pending ack" badge. |
| `GET /api/downtime/reasons` | All available reason categories/details for the acknowledge form. |
| `POST /api/downtime/acknowledge` | `{event_id, reason_category, reason_detail, reason_comment?, operator_name}` — submits operator reason. |
| `GET /api/downtime/events?date=YYYY-MM-DD&limit=50` | Events by date — used for historical view tab. |
| `GET /api/health` | Health check. |

### 3.2 Production Monitor — `/proxy/prod/api/*`

| Endpoint | Use |
|---|---|
| `GET /api/production/current` | Live snapshot — `vp1_running`, `vp1_stopped`, `vp2_running`, `vp2_stopped`, plus per-machine shift pouch counts and runtime/downtime seconds. |
| `GET /api/production/snapshots?hours=12` | Recent snapshots — used for trend chart (pouches/hour over time). |
| `GET /api/production/days?days=14` | Recent daily totals — used for the history tab. |
| `GET /api/health` | Health check. |

**CurrentProduction JSON fields** (from source):
```json
{
  "vp1_running": true,
  "vp1_stopped": false,
  "vp2_running": true,
  "vp2_stopped": false,
  "vp1_day_shift_pouches": 14320,
  "vp1_day_shift_runtime": 18000,
  "vp1_day_shift_downtime": 1800,
  "vp1_night_shift_pouches": 0,
  "vp2_day_shift_pouches": 13900,
  "vp2_day_shift_runtime": 17400,
  "vp2_day_shift_downtime": 2400,
  "shift_day_index": 3,
  "timestamp": "2026-07-07T10:30:00Z"
}
```

---

## 4. Files to Change

### 4.1 `source/plant_dashboard/config.json` — add `prod` proxy target
```json
"prod": "http://localhost:8082"
```

### 4.2 `source/plant_dashboard/web/index.html` — activate VP1/VP2 sidebar entries
Replace the two `nav-item--disabled` / `nav-link--disabled` spans with real `<a>` links (data-page=vp1, data-page=vp2). Add script tag for the new page module.

### 4.3 `source/plant_dashboard/web/pages/page-vp.js` — NEW
Single file registers **both** `vp1` and `vp2` pages using a shared factory function. Parameterised by `{ key, equipment, accent, label }`.

### 4.4 `source/plant_dashboard/web/pages/page-overview.js` — add VP1/VP2 cards
Extend the `MACHINES` array with VP1 and VP2 entries (live state from `/proxy/prod/api/production/current`).

### 4.5 `source/plant_dashboard/web/shell.js` — no changes needed
The proxy key `prod` just needs to be in config.json; `Shell.api('prod/api/production/current')` already works via the existing `buildProxy` logic.

### 4.6 `source/plant_dashboard/main.go` — no changes needed
Proxy routes are built dynamically from `config.json` entries; adding `prod` there is sufficient.

### 4.7 Rebuild `plant_dashboard.exe`
```powershell
cd "d:\PCH01_Production\source\plant_dashboard"
go build -ldflags="-s -w" -o plant_dashboard.exe .
```
(main.go unchanged — the binary doesn't need a rebuild if only static files change. Rebuild only needed if config.json parsing changes, which it won't.)

---

## 5. Page Design — VP1 / VP2 Detail Page

Each machine gets an identical page layout, distinguished only by accent colour (VP1 = `var(--green)` / `#4ade80`, VP2 = `var(--blue)` / `#60a5fa`) and the `equipment` filter passed to API calls.

```
┌──────────────────────────────────────────────────────────────┐
│  VP1 Volpak Filler          [POUCH LINE]       updated 10:32  │
├──────────────────────────────────────────────────────────────┤
│  ╔═══ RUNNING ════════════════════════╗   (green state badge)  │
│  ║  (amber banner shown if active     ║                        │
│  ║   stoppage, with live counter)     ║                        │
│  ╚════════════════════════════════════╝                        │
│                                                               │
│  ┌─────────────────────────┐  ┌───────────────────────────┐  │
│  │ Machine                  │  │ Shift — DAY  07:00–19:00  │  │
│  │ State      RUNNING       │  │ ┌──────┐┌──────┐┌──────┐ │  │
│  │ Shift      DAY           │  │ │Stop. ││Pouche││Effic.│ │  │
│  │ Date       2026-07-07    │  │ │  3   ││14,320││ 81%  │ │  │
│  │                          │  │ └──────┘└──────┘└──────┘ │  │
│  │ Production               │  │ ┌──────┐┌──────┐         │  │
│  │ Pouches this shift 14,320│  │ │Downti││Unack.│         │  │
│  │ Pouches/hour    1,194    │  │ │ 30m  ││  1   │         │  │
│  │ Shift runtime   5h 00m   │  │ └──────┘└──────┘         │  │
│  │ Shift downtime  30m      │  │                           │  │
│  └─────────────────────────┘  └───────────────────────────┘  │
│                                                               │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │ [Recent Stoppages] [Pending Ack (1)] [History]          │ │  
│  ├─────────────────────────────────────────────────────────┤ │
│  │ Recent Stoppages tab (default):                         │ │
│  │ # | Started | Duration | Reason | Operator | Status    │ │
│  │ (last 12h, VP1 only, from /api/downtime/recent)         │ │
│  │                                                         │ │
│  │ Pending Ack tab (badge = count of pending VP1 events):  │ │
│  │ Shows events ≥10 min without reason.                    │ │
│  │ Each row has [Acknowledge] button → inline form         │ │
│  │ (reason_category dropdown + reason_detail + operator)   │ │
│  │                                                         │ │
│  │ History tab:                                            │ │
│  │ Date picker → fetch /api/downtime/events?date=...       │ │
│  │ Table of all events for that day                        │ │
│  └─────────────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────────┘
```

**No trend chart in Phase 1** — keeping scope tight; snapshots API can fuel one in a later iteration.

---

## 6. Overview Page VP1/VP2 Cards

The overview card uses `/proxy/prod/api/production/current`. Since this single endpoint returns both VP1 and VP2 state, we fetch it once and use the relevant fields for each card.

**Derive state:** `vp1_running → RUNNING`, `vp1_stopped → STOPPED`, else `UNKNOWN`  
**KPI fields per card:**
- Pouches this shift (day or night depending on `shift_day_index` or server-side time)
- Shift downtime minutes
- Pending ack count (from `/proxy/pch01/api/downtime/pending`, count items matching equipment)

Since `prod/current` is a shared fetch, use a module-level cache: fetch once, read VP1 fields for card 1, VP2 fields for card 2.

---

## 7. Sidebar Dot Logic

Sidebar dot state for VP1/VP2 = derive from the live `/proxy/prod/api/production/current` response:
- `vp1_running = true` → `running`
- `vp1_stopped = true` → `stopped`
- Neither (service down/API error) → `offline`

The shell's existing `setDot(key, state)` function handles the visual update; just call it on each poll cycle.

---

## 8. Acknowledgment Workflow (VP1/VP2 exclusive feature)

VP1/VP2 are the only machines with operator acknowledgment. The "Pending Ack" tab shows events that ran ≥10 min without a reason being submitted. Each row has an inline `[Acknowledge]` button that expands a form:

```
┌───────────────────────────────────────────────────────┐
│  Event #142 — VP1 — stopped 14:23, 47 min             │
│                                                       │
│  Category   [Mechanical Failure ▼]                    │
│  Reason     [Belt slip ▼]                             │
│  Comment    [optional free text]                      │
│  Operator   [                  ]                      │
│                          [Cancel] [Submit]            │
└───────────────────────────────────────────────────────┘
```

On Submit: `POST /proxy/pch01/api/downtime/acknowledge` with `{event_id, reason_category, reason_detail, reason_comment, operator_name}`.  
On success: reload the pending tab, decrement the badge, flash a confirmation message.

The reasons list for the dropdowns is fetched once on page init from `GET /proxy/pch01/api/downtime/reasons`.

---

## 9. Implementation Steps (in order)

### Step 1 — Wire proxy and sidebar (config + HTML)
- Add `"prod": "http://localhost:8082"` to `config.json`
- In `index.html`: activate VP1/VP2 sidebar links (remove disabled classes), add `<script src="/pages/page-vp.js"></script>`

### Step 2 — Create `page-vp.js`
Shared factory module; registers `vp1` and `vp2`. Covers:
- Skeleton render
- `fetchLive()` — `GET /proxy/prod/api/production/current` + `GET /proxy/pch01/api/downtime/active`
- `fetchShift()` — `GET /proxy/pch01/api/downtime/summary/shift`
- `fetchRecent()` — `GET /proxy/pch01/api/downtime/recent?hours=12&equipment=<VP1|VP2>`
- `fetchPending()` — `GET /proxy/pch01/api/downtime/pending` (filter by equipment_name)
- `fetchReasons()` — `GET /proxy/pch01/api/downtime/reasons` (cache per page init)
- Acknowledge form submission
- `destroy()` — clear all timers

### Step 3 — Extend `page-overview.js`
Add VP1 and VP2 to the `MACHINES` array with a shared live-state adapter reading from `prod/api/production/current`.

### Step 4 — Update sidebar dots
Both `vp1` and `vp2` dots are polled from `prod/api/production/current`; one fetch updates two dots.

### Step 5 — Test locally
Bring up `downtime_tracker.exe` (pch01_config_dev.json, port 8083) and `production_monitor.exe` (port 8082) locally, then start `plant_dashboard.exe` and verify both pages render live data.

### Step 6 — (Server milestone, separate task)
Deploy `downtime_tracker.exe` and `production_monitor.exe` to `10.109.10.8`, add proxy targets to the server's `plant_dashboard` config, restart `plant_dashboard`. The VP1/VP2 pages then become live on the server.

---

## 10. Open Questions

1. **Pouches this shift** — `CurrentProduction` always accumulates both day and night shift columns. Which column to show depends on current time (day shift = `vp1_day_shift_pouches`, night shift = `vp1_night_shift_pouches`). The JS needs to determine current shift from wall-clock time (same as HMPS page `todayStr()` pattern).
2. **Efficiency %** — `CurrentProduction` does not include an efficiency field (only runtime + downtime seconds). Calculate client-side: `runtime / (runtime + downtime) * 100`. Confirm this matches the production monitor's own `efficiency_percent` field on `ProductionDay`.
3. **Pouches/hour** — not in `CurrentProduction` live snapshot. Derive: `(pouches_this_shift / runtime_seconds) * 3600`. Reasonable for a KPI card estimate.
4. **`prod` proxy key naming** — `pch01` already means the downtime tracker. Using `prod` for the production monitor is clear. Alternative: `pch01prod`. Confirm before wiring.
5. **Trend chart** — deferred to Phase 2. The `snapshots` endpoint provides the data when needed.

---

## 11. Estimated Scope

| Task | Effort |
|---|---|
| config.json + index.html changes | Trivial (~10 min) |
| `page-vp.js` (full page with ack workflow) | Medium (~2–3h) |
| `page-overview.js` VP1/VP2 cards | Small (~30 min) |
| Local end-to-end test | Small (~30 min) |
| Rebuild binary (only if main.go changes) | Trivial |

Total for local-working VP1/VP2 pages: **~half a day**.

Server deployment is a separate milestone requiring a maintenance window.
