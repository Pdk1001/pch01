# PCH01 Off-Site Production Dashboard — Plan

> **Status:** Planning / Pre-implementation
> **Created:** 2026-07-02
> **Last verified:** 2026-09-15 (header only; plan facts reflect 2026-07-02)

> **Freshness rule:** Hosting details were pending as of creation. Confirm current status before resuming this workstream.

---

## 1. Background & Purpose

The PCH01 production monitoring system currently operates entirely on the local plant network (`10.109.10.8`). All dashboards and data are only accessible while physically on-site or connected via the local LAN.

The company requires an off-site web interface to:
- Allow management to view **production shift reports** from anywhere
- Allow technical staff to monitor **near-live machine status** remotely
- Support off-site maintenance work by the developer
- Serve as a foundation for a broader company-facing reporting website

This document defines the architecture, implementation plan, and progress tracking for that system.

---

## 2. Audience & Requirements

| Audience | Access needed | Freshness | Notes |
|---|---|---|---|
| Management | Shift reports, daily KPIs, efficiency trends | End-of-shift (2× per day) | Read-only, clean summary view |
| Technical staff | Machine state, live KPIs, downtime events | Near-live (~30s delay) | Read-only, all detail fields |
| Developer (off-site) | Full dashboard access, API status | Near-live | For remote maintenance/monitoring |

**Constraints:**
- Read-only — no write-back to factory systems
- Factory internal network must not be exposed to internet (no inbound firewall holes)
- Data in transit must be encrypted (HTTPS only)
- Access must be authenticated (not public)

---

## 3. Architecture

### Principle: Outbound push only

The factory server **pushes** data out to the website. The website **never reaches into** the factory network. This means no inbound firewall rules are needed on `10.109.10.8`.

```
[Factory — Windows Server 10.109.10.8]
  ┌─────────────────────────────────┐
  │  Existing services              │
  │  - NATS (plc.Filler820, etc.)   │
  │  - PostgreSQL (filler820_prod,  │
  │    hmps_production, etc.)       │
  └──────────────┬──────────────────┘
                 │ reads
  ┌──────────────▼──────────────────┐
  │  cloud_relay.exe  (new service) │
  │  - Subscribes to NATS           │
  │  - Reads PostgreSQL             │
  │  - Pushes JSON via HTTPS POST   │
  │  - Runs as NSSM Windows service │
  └──────────────┬──────────────────┘
                 │ HTTPS POST (outbound port 443)
                 │ Authorization: Bearer <api_key>
                 ▼
  [Shared Hosting — yourwebsite.com]
  ┌─────────────────────────────────┐
  │  ingest.php                     │
  │  - Validates API key            │
  │  - Writes to MySQL              │
  ├─────────────────────────────────┤
  │  MySQL tables                   │
  │  - live_snapshot                │
  │  - shift_reports                │
  │  - downtime_events              │
  ├─────────────────────────────────┤
  │  PHP pages (login-protected)    │
  │  - /dashboard  (management)     │
  │  - /live       (technical)      │
  │  - /reports    (history)        │
  └─────────────────────────────────┘
```

---

## 4. Data Payloads

### 4.1 Live snapshot (pushed every 30 seconds)

```json
{
  "type": "snapshot",
  "timestamp": "2026-07-02T08:30:00+02:00",
  "relay_version": "1.0.0",
  "machines": {
    "f820": {
      "state": "RUNNING",
      "state_since": "2026-07-02T07:04:12+02:00",
      "shift_type": "DAY",
      "shift_started": "2026-07-02T07:00:00+02:00",
      "cans_this_shift": 45231,
      "cans_per_min": 189,
      "efficiency_pct": 87.3,
      "running_pct": 78.1,
      "stoppages_count": 3,
      "fault_code": 0,
      "fault_desc": "",
      "recipe_name": "Gravy 400g"
    },
    "hmps": {
      "state": "RUNNING",
      "shift_type": "DAY",
      "cases_today": 1234,
      "cycle_stopped": false
    }
  }
}
```

### 4.2 Shift report (pushed when each shift closes)

```json
{
  "type": "shift_report",
  "machine": "f820",
  "shift_date": "2026-07-02",
  "shift_type": "DAY",
  "started_at": "2026-07-02T07:00:00+02:00",
  "ended_at": "2026-07-02T19:00:00+02:00",
  "cans_produced": 98234,
  "cans_at_start": 122019,
  "efficiency_pct": 85.2,
  "running_seconds": 33480,
  "stopped_seconds": 4200,
  "held_seconds": 2520,
  "fault_seconds": 960,
  "build_back_seconds": 1440,
  "stoppage_count": 7,
  "top_faults": [
    {"code": 61, "description": "VFD fault", "count": 3, "total_seconds": 720}
  ]
}
```

---

## 5. Components

### 5.1 Factory relay — `cloud_relay.exe`

**Language:** Go  
**Location on server:** `D:\Services\cloud_relay\`  
**Service name:** `PCH01_CloudRelay`  
**Config file:** `cloud_relay_config.json`

Config fields:
```json
{
  "nats_url": "nats://localhost:4222",
  "postgres_dsn": "host=localhost port=5432 ...",
  "target_url": "https://yourwebsite.com/ingest.php",
  "api_key": "<random 32+ char secret>",
  "push_interval_seconds": 30,
  "machines": ["f820", "hmps"]
}
```

**Behaviour:**
- On startup: pushes last 30 completed shift reports as backfill
- Every 30s: reads current NATS/PostgreSQL state, pushes live snapshot
- On shift close event (detected from PostgreSQL): pushes completed shift report immediately
- On push failure: logs error, retries on next cycle (does not block)
- Graceful shutdown on SIGTERM

### 5.2 Website ingest endpoint — `ingest.php`

**Validates:** `Authorization: Bearer <api_key>` header  
**Accepts:** POST, `Content-Type: application/json`  
**On success:** HTTP 200 `{"ok":true}`  
**On auth failure:** HTTP 401  

Routing:
- `type = "snapshot"` → upsert single row in `live_snapshot` table
- `type = "shift_report"` → insert/upsert row in `shift_reports` table

### 5.3 MySQL schema

```sql
-- One row per machine, updated on every snapshot push
CREATE TABLE live_snapshot (
  machine_id      VARCHAR(20) PRIMARY KEY,
  state           VARCHAR(20),
  state_since     DATETIME,
  shift_type      VARCHAR(10),
  shift_started   DATETIME,
  cans_this_shift INT,
  cans_per_min    INT,
  efficiency_pct  DECIMAL(5,2),
  running_pct     DECIMAL(5,2),
  stoppages_count INT,
  fault_code      INT,
  fault_desc      VARCHAR(200),
  recipe_name     VARCHAR(100),
  raw_json        TEXT,
  received_at     DATETIME
);

-- One row per completed shift per machine
CREATE TABLE shift_reports (
  id              INT AUTO_INCREMENT PRIMARY KEY,
  machine_id      VARCHAR(20),
  shift_date      DATE,
  shift_type      VARCHAR(10),
  started_at      DATETIME,
  ended_at        DATETIME,
  cans_produced   INT,
  efficiency_pct  DECIMAL(5,2),
  running_seconds INT,
  stopped_seconds INT,
  held_seconds    INT,
  fault_seconds   INT,
  stoppage_count  INT,
  raw_json        TEXT,
  received_at     DATETIME,
  UNIQUE KEY uq_shift (machine_id, shift_date, shift_type)
);
```

### 5.4 PHP pages

| Page | URL | Audience | Content |
|---|---|---|---|
| Login | `/login.php` | All | Username/password form |
| Dashboard | `/index.php` | All | Live snapshot cards for all machines |
| Live detail | `/live.php?m=f820` | Technical | Full live fields, 30s auto-refresh |
| Shift reports | `/reports.php` | Management | Paginated table, filter by machine/date |
| Report detail | `/report.php?id=N` | Management | Single shift full breakdown |

**Authentication:** PHP session. Credentials stored in config (not hardcoded). Force HTTPS.

---

## 6. Security

| Control | How |
|---|---|
| API key on ingest | Random 32+ char string, sent in `Authorization: Bearer` header, validated server-side |
| HTTPS only | Enforce via `.htaccess` redirect; do not accept HTTP on ingest endpoint |
| No factory IP/credentials in website code | Relay pushes derived data only; website never knows `10.109.10.8` exists |
| Login for all pages | PHP session auth, session timeout after 8 hours |
| API key rotation | Change in both `cloud_relay_config.json` and hosting config; restart relay service |
| Input validation | `ingest.php` validates JSON structure before writing to MySQL (use prepared statements) |

---

## 7. Hosting Details

> ⚠️ **To be confirmed** — check shared hosting cPanel on next login.

| Item | Status | Detail |
|---|---|---|
| Provider | TBD | — |
| PHP version | TBD | Need 7.4+ |
| MySQL available | TBD | — |
| HTTPS certificate | TBD | — |
| Domain/subdomain | TBD | e.g. `production.yourcompany.com` |
| Cron jobs | TBD | Optional |
| Outbound HTTPS from `10.109.10.8` | TBD | Port 443 to internet |

---

## 8. Implementation Plan

### Phase 1 — Foundation (PoC: Filler 820 reports only)

- [ ] Confirm hosting details (PHP version, MySQL, HTTPS)
- [ ] Create MySQL database and tables on shared host
- [ ] Create `ingest.php` with API key validation
- [ ] Create login page + session management
- [ ] Create `reports.php` — shift report list (F820 only)
- [ ] Create `report_detail.php` — single shift breakdown
- [ ] Build `cloud_relay.exe` — PostgreSQL reader + HTTPS push (reports only)
- [ ] Deploy relay as NSSM service on `10.109.10.8`
- [ ] End-to-end test: relay pushes, website receives and displays
- [ ] Deploy to shared host via SFTP

**Success criteria:** Management can view the last 30 Filler 820 shift reports from a browser at home.

---

### Phase 2 — Live status (near-live snapshot)

- [ ] Extend relay to subscribe to NATS and push live snapshots every 30s
- [ ] Create `index.php` — machine status cards (all machines)
- [ ] Create `live.php` — F820 near-live detail with 30s auto-refresh
- [ ] Add HMPS snapshot to relay and live page

**Success criteria:** Technical staff can see current machine state and shift KPIs from off-site, refreshing every 30 seconds.

---

### Phase 3 — Enhancements

- [ ] Add trend charts to shift reports (efficiency over last 7/30 days)
- [ ] Add downtime event breakdown per shift
- [ ] Email summary at shift close (PHP cron + shift_reports table)
- [ ] Mobile-friendly responsive layout
- [ ] HMPS shift reports
- [ ] User management (multiple accounts with roles)

---

## 9. Open Questions

1. **Domain/subdomain:** What URL should the site be accessible at?
2. **User accounts:** How many users? Shared password or individual logins?
3. **Data retention:** How many months of shift reports to keep on the website? (Factory PostgreSQL is authoritative; website is a cache/mirror)
4. **Email alerts:** Should the site send email summaries to management at shift close?
5. **HMPS scope:** Include HMPS from the start, or F820 only for Phase 1?
6. **Branding:** Company logo/colours for the website?

---

## 10. Change Log

| Date | Change |
|---|---|
| 2026-07-02 | Document created — architecture agreed, hosting to be confirmed |
