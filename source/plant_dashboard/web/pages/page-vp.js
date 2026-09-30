/* page-vp.js — VP1 Volpak Filler & VP2 Volpak Filler detail pages
   Data sources:
     /proxy/pch01/* → PCH01_DowntimeTracker 10.109.10.8:8083  (stoppages, live state, ack workflow)
     /proxy/reports/* → production-reporting-api 10.109.10.8:8084  (pouches, runtime, efficiency)

   Both pages are registered by a single factory function to avoid duplication.
   The only differences between VP1 and VP2 are: key, equipment name, accent colour.

   Server API notes:
   - /api/downtime/summary/shift → equipment_stats is an ARRAY [{equipment:"VP1",...}]
   - /api/downtime/active → pending-ack queue (closed events), NOT open stoppages
   - /api/downtime/pending → 404 on server; use active with requires_acknowledgment filter
   - /api/downtime/events?date= → 404 on server; use reports/api/downtime/events instead
   - Live state: derived from recent?hours=0.25 (null stoppage_end_time = STOPPED)        */

// ── Window-level dispatch maps for inline onclick handlers ──────────────────
// Keyed by machine key ('vp1' / 'vp2') so the correct page instance handles
// each action even if the user navigated between pages in the same session.
window._vpHandlers = {};

window.vpToggleAckForm  = (key, id)       => window._vpHandlers[key]?.toggleAckForm(id);
window.vpPopulateReasons = (key, id)      => window._vpHandlers[key]?.populateReasons(id);
window.vpSubmitAck      = (key, id)       => window._vpHandlers[key]?.submitAck(id);
window.vpLoadHistory    = (key)           => window._vpHandlers[key]?.loadHistory();


// ── Page factory ─────────────────────────────────────────────────────────────

function createVPPage(cfg) {
  /* cfg = {
       key:       'vp1' | 'vp2'
       n:         '1'   | '2'       (suffix used in element IDs)
       equipment: 'VP1' | 'VP2'     (matches equipment_name in DB)
       accent:    CSS colour string
       label:     full display name
       pillColour: CSS class for pill ('green' | 'blue')
     }                                                                         */

  let timers      = [];
  let reasons      = {};   // { category: [{ reason, id }, ...] } — cached on init
  let pendingCount = 0;
  let shiftCache   = { pouches: 0, runtimeSec: 0, downtimeSec: 0, effPct: 0, pph: 0 };

  // ── Helpers ────────────────────────────────────────────────────────────────

  function interval(fn, ms) { fn(); timers.push(setInterval(fn, ms)); }
  function set(id, val) { const el = document.getElementById(id); if (el) el.textContent = val; }
  function eid(suffix)  { return `vp${cfg.n}-${suffix}`; }

  // 'day' when it is 07:00–18:59, 'night' otherwise.
  function shiftPrefix() { return new Date().getHours() >= 7 ? 'day' : 'night'; }

  function escHtml(s) {
    return String(s ?? '').replace(/[&<>"']/g, c =>
      ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  }

  // ── Skeleton ───────────────────────────────────────────────────────────────

  function renderSkeleton(container) {
    container.innerHTML = `
    <div style="--machine-accent:${cfg.accent}">

      <div class="page-header">
        <span class="page-header-title">${escHtml(cfg.label)}</span>
        <span class="pill ${cfg.pillColour}">POUCH LINE</span>
        <span class="page-header-sub" id="${eid('updated')}">—</span>
      </div>

      <!-- Active stoppage banner -->
      <div id="${eid('active-banner')}" style="display:none" class="active-banner">
        <div class="active-banner-dot"></div>
        <span id="${eid('banner-text')}">Machine stopped</span>
      </div>

      <div class="machine-grid">

        <!-- LEFT — state card -->
        <div>
          <div class="card">
            <div class="state-badge offline" id="${eid('state-badge')}">—</div>

            <div class="card-title">Machine</div>
            <div class="stat-row">
              <span class="stat-label">Shift</span>
              <span class="stat-value" id="${eid('shift-type')}">—</span>
            </div>
            <div class="stat-row">
              <span class="stat-label">Date</span>
              <span class="stat-value" id="${eid('shift-date')}">—</span>
            </div>
            <div class="stat-row">
              <span class="stat-label">Active stoppage</span>
              <span class="stat-value" id="${eid('active-dur')}">—</span>
            </div>

            <div class="card-title" style="margin-top:14px">Production (this shift)</div>
            <div class="stat-row">
              <span class="stat-label">Pouches</span>
              <span class="stat-value" id="${eid('pouches')}">—</span>
            </div>
            <div class="stat-row">
              <span class="stat-label">Pouches/hour</span>
              <span class="stat-value" id="${eid('pph')}">—</span>
            </div>
            <div class="stat-row">
              <span class="stat-label">Runtime</span>
              <span class="stat-value" id="${eid('runtime')}">—</span>
            </div>
            <div class="stat-row">
              <span class="stat-label">Downtime</span>
              <span class="stat-value" id="${eid('downtime')}">—</span>
            </div>
          </div>
        </div>

        <!-- RIGHT — KPI cards -->
        <div>
          <div class="card">
            <div class="card-title">Shift KPIs — <span id="${eid('kpi-shift')}">—</span></div>
            <div class="kpi-grid" id="${eid('kpi-grid')}">
              ${Shell.kpiCard('Stoppages', '—', 'var(--amber)')}
              ${Shell.kpiCard('Pouches',   '—', 'var(--green)')}
              ${Shell.kpiCard('Efficiency','—', 'var(--blue)')}
              ${Shell.kpiCard('Downtime',  '—', 'var(--red)')}
              ${Shell.kpiCard('Unacked',   '—', 'var(--muted)')}
            </div>
          </div>
        </div>

        <!-- FULL WIDTH — stoppages / pending ack / history -->
        <div class="card full-width">
          <div class="tab-bar">
            <button class="tab-btn active"
                    onclick="shellSwitchTab('${cfg.key}-recent', this)">Recent Stoppages</button>
            <button class="tab-btn"
                    onclick="shellSwitchTab('${cfg.key}-pending', this)"
                    id="${eid('pending-btn')}">Pending Ack</button>
            <button class="tab-btn"
                    onclick="shellSwitchTab('${cfg.key}-history', this)">History</button>
          </div>
          <div>

            <!-- Recent tab (default) -->
            <div class="tab-panel active" id="tab-${cfg.key}-recent">
              <table class="data-table">
                <thead><tr>
                  <th>Started</th><th>Ended</th><th>Duration</th>
                  <th>Category</th><th>Reason</th><th>Operator</th><th>Status</th>
                </tr></thead>
                <tbody id="${eid('recent-body')}">
                  <tr><td colspan="7" style="color:var(--muted);padding:16px">Loading…</td></tr>
                </tbody>
              </table>
            </div>

            <!-- Pending ack tab -->
            <div class="tab-panel" id="tab-${cfg.key}-pending">
              <div id="${eid('pending-list')}" style="padding:8px 0">
                <div style="color:var(--muted);padding:16px">Loading…</div>
              </div>
            </div>

            <!-- History tab -->
            <div class="tab-panel" id="tab-${cfg.key}-history">
              <div style="padding:12px 0 8px;display:flex;gap:8px;align-items:center">
                <label style="color:var(--muted);font-size:13px">Date</label>
                <input type="date" id="${eid('history-date')}" class="date-input"
                       value="${todayStr()}">
                <button class="btn-sm"
                        onclick="vpLoadHistory('${cfg.key}')">Load</button>
              </div>
              <table class="data-table">
                <thead><tr>
                  <th>Started</th><th>Ended</th><th>Duration</th>
                  <th>Shift</th><th>Category</th><th>Reason</th><th>Status</th>
                </tr></thead>
                <tbody id="${eid('history-body')}">
                  <tr><td colspan="7" style="color:var(--muted);padding:16px">Select a date above and press Load</td></tr>
                </tbody>
              </table>
            </div>

          </div><!-- tab panels wrapper -->
        </div><!-- full-width card -->

      </div><!-- .machine-grid -->
    </div>`;
  }

  // ── Utilities ──────────────────────────────────────────────────────────────

  function todayStr() {
    const now = new Date();
    if (now.getHours() < 7) {
      const y = new Date(now.getTime() - 86400000);
      return y.toISOString().slice(0, 10);
    }
    return now.toISOString().slice(0, 10);
  }

  // ── Live state (from downtime tracker — recent null-end-time check) ────────────────
  // Also handles the active-stoppage banner.
  // The server's /api/downtime/active endpoint is the ack queue, not open stoppages.

  async function fetchLive() {
    try {
      // Last 15 min of events: if any has null stoppage_end_time → STOPPED
      const recent = await Shell.api(`pch01/api/downtime/recent?hours=0.25&equipment=${cfg.equipment}`);
      const list   = Array.isArray(recent) ? recent : [];
      // Use the most recent event (list[0] if sorted by id DESC) to determine state.
      // Stale open events from previous shifts must not override newer closed events.
      const latest = list[0] || null;
      const open   = (latest && !latest.stoppage_end_time) ? latest : null;
      const state  = open ? 'STOPPED' : 'RUNNING';

      const badge = document.getElementById(eid('state-badge'));
      if (badge) { badge.textContent = state; badge.className = 'state-badge ' + Shell.stateBadgeClass(state); }

      const banner     = document.getElementById(eid('active-banner'));
      const bannerText = document.getElementById(eid('banner-text'));
      const durEl      = document.getElementById(eid('active-dur'));
      if (open) {
        const elapsed = Math.max(0,
          Math.round((Date.now() - new Date(open.stoppage_start_time).getTime()) / 1000));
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

  // ── Production data (live from pch01_monitor, fallback to reporting API) ─────

  async function fetchProduction() {
    // Primary source: the new pch01_monitor on .11:8088 — live current-shift data.
    // Its /api/pch01/shifts/current returns a machines[] array with per-machine
    // pouches_produced / running_seconds / stopped_seconds / efficiency_pct.
    try {
      const cur   = await Shell.api('pch01m/api/pch01/shifts/current');
      const list  = cur.machines || [];
      const entry = list.find(m => m.machine === cfg.equipment);
      if (entry) {
        const runtimeSec  = entry.running_seconds  || 0;
        const downtimeSec = entry.stopped_seconds  || 0;
        const pouches     = entry.pouches_produced || 0;
        const effPct      = entry.efficiency_pct   || 0;
        // pouches/hour derived from live runtime (avoid divide-by-zero)
        const pph         = runtimeSec > 0 ? (pouches / (runtimeSec / 3600)) : 0;

        set(eid('pouches'),  Shell.fmt.num(pouches));
        set(eid('pph'),      pph > 0 ? Shell.fmt.rate(pph, 'p/hr') : '—');
        set(eid('runtime'),  Shell.fmt.hhmm(runtimeSec));
        set(eid('downtime'), Shell.fmt.hhmm(downtimeSec));

        shiftCache = { pouches, runtimeSec, downtimeSec, effPct, pph };
        return; // got live data — done
      }
    } catch { /* fall through to reporting API */ }

    // Fallback: legacy reporting API (daily aggregates) if the monitor is down.
    try {
      const today = new Date().toISOString().slice(0, 10);
      const d     = await Shell.api(`reports/api/production/daily?date=${today}`);
      // API nests by lowercase equipment key: d.vp1 or d.vp2
      const vp    = d[cfg.equipment.toLowerCase()] || {};
      const h     = new Date().getHours();
      const shift = (h >= 7 && h < 19) ? vp.day_shift : vp.night_shift;
      if (!shift) return;

      // runtime_hours and downtime_hours are floats (hours) — convert to seconds
      const runtimeSec  = Math.round((shift.runtime_hours  || 0) * 3600);
      const downtimeSec = Math.round((shift.downtime_hours || 0) * 3600);
      const pouches     = shift.pouches                  || 0;
      const effPct      = shift.efficiency_percent       || 0;
      const pph         = shift.production_rate_per_hour || 0;

      set(eid('pouches'),  Shell.fmt.num(pouches));
      set(eid('pph'),      pph > 0 ? Shell.fmt.rate(pph, 'p/hr') : '—');
      set(eid('runtime'),  Shell.fmt.hhmm(runtimeSec));
      set(eid('downtime'), Shell.fmt.hhmm(downtimeSec));

      // Cache for fetchShift KPI cards
      shiftCache = { pouches, runtimeSec, downtimeSec, effPct, pph };
    } catch { /* silent — last values remain displayed */ }
  }

  // ── Shift KPI cards (downtime tracker summary + production cache) ───────────────

  async function fetchShift() {
    try {
      const summary = await Shell.api('pch01/api/downtime/summary/shift');

      // Handle both array (server) and object-keyed (dev) equipment_stats formats.
      const statsArr = summary.equipment_stats || [];
      const stats    = Array.isArray(statsArr)
        ? (statsArr.find(e => e.equipment === cfg.equipment) || {})
        : (statsArr[cfg.equipment] || {});

      const stopCount   = stats.stoppage_count       ?? 0;
      const unacked     = stats.unacknowledged_count ?? 0;
      const dtDowntimeSec = stats.total_downtime_seconds || 0;

      set(eid('shift-type'), summary.shift_type || '—');
      set(eid('shift-date'), summary.shift_date || '—');
      set(eid('kpi-shift'),  summary.shift_type || '—');

      // Production values from shiftCache (populated by fetchProduction).
      // Use reporting API downtime (from production counters) as primary source;
      // fall back to DT summary seconds which only counts DT-tracked events.
      const pouches     = shiftCache.pouches   || 0;
      const effPct      = shiftCache.effPct    || 0;
      const downtimeSec = shiftCache.downtimeSec > 0 ? shiftCache.downtimeSec : dtDowntimeSec;
      const unackedCl   = unacked > 0 ? 'var(--amber)' : 'var(--muted)';

      const kpiEl = document.getElementById(eid('kpi-grid'));
      if (kpiEl) {
        kpiEl.innerHTML =
          Shell.kpiCard('Stoppages',  stopCount,                        'var(--amber)') +
          Shell.kpiCard('Pouches',    Shell.fmt.num(pouches),           'var(--green)') +
          Shell.kpiCard('Efficiency', Shell.fmt.pct(effPct),            'var(--blue)')  +
          Shell.kpiCard('Downtime',   Shell.fmt.hhmm(downtimeSec),      'var(--red)')   +
          Shell.kpiCard('Unacked',    unacked,                          unackedCl);
      }
    } catch { /* silent */ }
  }

  // ── Recent stoppages table ─────────────────────────────────────────────────

  async function fetchRecent() {
    try {
      const data = await Shell.api(
        `pch01/api/downtime/recent?hours=12&equipment=${cfg.equipment}`);
      const tbody = document.getElementById(eid('recent-body'));
      if (!tbody) return;
      const rows = Array.isArray(data) ? data : (data.events || []);
      if (!rows.length) {
        tbody.innerHTML = `<tr><td colspan="7" style="color:var(--muted);padding:16px">No stoppages in the last 12 hours</td></tr>`;
        return;
      }
      tbody.innerHTML = rows.map(e => {
        const isOpen = !e.stoppage_end_time;
        return `<tr class="${isOpen ? 'row-active' : ''}">
          <td class="col-time">${Shell.fmt.datetime(e.stoppage_start_time)}</td>
          <td class="col-time">${isOpen ? '<span class="pill amber">ACTIVE</span>' : Shell.fmt.time(e.stoppage_end_time)}</td>
          <td class="col-duration">${e.duration_seconds != null ? Shell.fmt.dur(e.duration_seconds) : '…'}</td>
          <td>${escHtml(e.reason_category || '—')}</td>
          <td style="max-width:200px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">
            ${escHtml(e.reason_detail || '—')}</td>
          <td>${escHtml(e.operator_name || '—')}</td>
          <td>${Shell.pillState(e.status || (isOpen ? 'open' : 'closed'))}</td>
        </tr>`;
      }).join('');
    } catch { /* silent */ }
  }

  // ── Reasons (cached once) ──────────────────────────────────────────────────

  async function fetchReasons() {
    try {
      reasons = await Shell.api('pch01/api/downtime/reasons');
    } catch {
      reasons = {};
    }
  }

  // ── Pending acknowledgment ─────────────────────────────────────────────────

  async function fetchPending() {
    try {
      const data  = await Shell.api('pch01/api/downtime/active');
      const list  = (Array.isArray(data) ? data : [])
        .filter(e =>
          e.equipment_name === cfg.equipment &&
          e.requires_acknowledgment === true &&
          e.acknowledged === false
        );
      pendingCount = list.length;

      // Update tab badge.
      const btn = document.getElementById(eid('pending-btn'));
      if (btn) {
        btn.textContent = list.length > 0
          ? `Pending Ack (${list.length})`
          : 'Pending Ack';
        btn.style.color = list.length > 0 ? 'var(--amber)' : '';
      }

      const listEl = document.getElementById(eid('pending-list'));
      if (!listEl) return;

      // Only display today's shift items — the full backlog can be thousands deep.
      // The badge count already communicates the total.
      const today     = new Date().toISOString().slice(0, 10);
      const todayList = list.filter(e => {
        const d = e.shift_date ? String(e.shift_date).slice(0, 10)
                               : (e.stoppage_start_time || '').slice(0, 10);
        return d === today;
      });

      if (!list.length) {
        listEl.innerHTML = `<div style="color:var(--muted);padding:16px">No stoppages awaiting acknowledgment</div>`;
        return;
      }
      if (!todayList.length) {
        listEl.innerHTML = `<div style="color:var(--muted);padding:16px">
          ${list.length} historical event${list.length !== 1 ? 's' : ''} pending acknowledgment — none from today\'s shift</div>`;
        return;
      }
      if (list.length > todayList.length) {
        listEl.innerHTML = `<div style="color:var(--subtle);font-size:12px;padding:8px 0 4px">
          Showing today\'s ${todayList.length} item${todayList.length !== 1 ? 's' : ''}
          — ${list.length - todayList.length} older event${list.length - todayList.length !== 1 ? 's' : ''} not shown</div>`;
      } else {
        listEl.innerHTML = '';
      }
      listEl.innerHTML += todayList.map(e => renderAckCard(e)).join('');
      todayList.forEach(e => populateCategorySelect(e.id));
    } catch { /* silent */ }
  }

  function renderAckCard(e) {
    const dur = e.duration_seconds != null ? Shell.fmt.dur(e.duration_seconds) : '?';
    const started = Shell.fmt.datetime(e.stoppage_start_time);
    const catOptions = Object.keys(reasons).map(cat =>
      `<option value="${escHtml(cat)}">${escHtml(cat)}</option>`).join('');

    return `
    <div class="ack-event-card" id="ack-card-${e.id}"
         style="border:1px solid var(--border);border-radius:var(--radius);margin-bottom:10px;overflow:hidden">
      <div style="display:flex;align-items:center;justify-content:space-between;
                  padding:10px 14px;background:var(--surface2)">
        <span style="font-size:13px;color:var(--text)">
          <span style="color:var(--muted)">#${e.id}</span>
          &nbsp;${escHtml(cfg.equipment)} — stopped ${started} — <strong>${dur}</strong>
        </span>
        <button class="btn-sm" onclick="vpToggleAckForm('${cfg.key}', ${e.id})">Acknowledge</button>
      </div>
      <div class="ack-form" id="ack-form-${e.id}" style="display:none;padding:14px;
           background:var(--surface);display:none;flex-direction:column;gap:10px">
        <div style="display:grid;grid-template-columns:1fr 1fr;gap:10px">
          <div>
            <label style="color:var(--muted);font-size:12px;display:block;margin-bottom:4px">Category</label>
            <select id="ack-cat-${e.id}" style="width:100%;background:var(--surface2);color:var(--text);
                    border:1px solid var(--border);border-radius:var(--radius-sm);padding:6px 8px;font-size:13px"
                    onchange="vpPopulateReasons('${cfg.key}', ${e.id})">
              <option value="">— select —</option>
              ${catOptions}
            </select>
          </div>
          <div>
            <label style="color:var(--muted);font-size:12px;display:block;margin-bottom:4px">Reason</label>
            <select id="ack-reason-${e.id}" style="width:100%;background:var(--surface2);color:var(--text);
                    border:1px solid var(--border);border-radius:var(--radius-sm);padding:6px 8px;font-size:13px">
              <option value="">— select category first —</option>
            </select>
          </div>
        </div>
        <div>
          <label style="color:var(--muted);font-size:12px;display:block;margin-bottom:4px">Comment <span style="color:var(--subtle)">(optional)</span></label>
          <input type="text" id="ack-comment-${e.id}" placeholder="additional notes…"
                 style="width:100%;box-sizing:border-box;background:var(--surface2);color:var(--text);
                        border:1px solid var(--border);border-radius:var(--radius-sm);padding:6px 8px;font-size:13px">
        </div>
        <div>
          <label style="color:var(--muted);font-size:12px;display:block;margin-bottom:4px">Operator name</label>
          <input type="text" id="ack-operator-${e.id}" placeholder="your name"
                 style="width:200px;background:var(--surface2);color:var(--text);
                        border:1px solid var(--border);border-radius:var(--radius-sm);padding:6px 8px;font-size:13px">
        </div>
        <div style="display:flex;align-items:center;gap:8px">
          <button class="btn-sm btn-ghost"
                  onclick="vpToggleAckForm('${cfg.key}', ${e.id})">Cancel</button>
          <button class="btn-sm btn-primary"
                  onclick="vpSubmitAck('${cfg.key}', ${e.id})">Submit</button>
          <span id="ack-msg-${e.id}" style="display:none;font-size:12px;color:var(--red)"></span>
        </div>
      </div>
    </div>`;
  }

  function populateCategorySelect(eventId) {
    const catEl = document.getElementById(`ack-cat-${eventId}`);
    if (!catEl || !Object.keys(reasons).length) return;
    catEl.innerHTML = '<option value="">— select —</option>' +
      Object.keys(reasons).map(cat =>
        `<option value="${escHtml(cat)}">${escHtml(cat)}</option>`).join('');
  }

  // ── Dispatch handlers (called from window.vpToggleAckForm etc.) ────────────

  function toggleAckForm(eventId) {
    const form = document.getElementById(`ack-form-${eventId}`);
    if (!form) return;
    const isHidden = form.style.display === 'none' || form.style.display === '';
    form.style.display = isHidden ? 'flex' : 'none';
  }

  function populateReasons(eventId) {
    const catEl    = document.getElementById(`ack-cat-${eventId}`);
    const reasonEl = document.getElementById(`ack-reason-${eventId}`);
    if (!catEl || !reasonEl) return;
    const cat  = catEl.value;
    const opts = (reasons[cat] || []);
    reasonEl.innerHTML = opts.length
      ? '<option value="">— select —</option>' +
        opts.map(r => `<option value="${escHtml(r.reason)}">${escHtml(r.reason)}</option>`).join('')
      : '<option value="">— select category first —</option>';
  }

  async function submitAck(eventId) {
    const cat      = document.getElementById(`ack-cat-${eventId}`)?.value;
    const reason   = document.getElementById(`ack-reason-${eventId}`)?.value;
    const comment  = document.getElementById(`ack-comment-${eventId}`)?.value || '';
    const operator = document.getElementById(`ack-operator-${eventId}`)?.value?.trim();
    const msgEl    = document.getElementById(`ack-msg-${eventId}`);

    function showMsg(txt) {
      if (msgEl) { msgEl.textContent = txt; msgEl.style.display = 'inline'; }
    }

    if (!cat)      { showMsg('Select a category.');         return; }
    if (!reason)   { showMsg('Select a reason.');           return; }
    if (!operator) { showMsg('Enter your name.');           return; }

    try {
      const resp = await fetch('/proxy/pch01/api/downtime/acknowledge', {
        method:  'POST',
        headers: { 'Content-Type': 'application/json' },
        body:    JSON.stringify({
          event_id:        eventId,
          reason_category: cat,
          reason_detail:   reason,
          reason_comment:  comment,
          operator_name:   operator,
        }),
      });
      if (!resp.ok) { showMsg('Server error — try again.'); return; }

      // Refresh pending list + KPIs; recent stoppages will update on next poll.
      await Promise.all([fetchPending(), fetchShift()]);
      fetchRecent();
    } catch {
      showMsg('Connection error — check network.');
    }
  }

  async function loadHistory() {
    const dateEl = document.getElementById(eid('history-date'));
    const tbody  = document.getElementById(eid('history-body'));
    if (!dateEl || !tbody) return;
    const date = dateEl.value;
    if (!date) { tbody.innerHTML = `<tr><td colspan="7" style="color:var(--muted);padding:16px">Enter a date</td></tr>`; return; }

    tbody.innerHTML = `<tr><td colspan="7" style="color:var(--muted);padding:16px">Loading…</td></tr>`;
    try {
      // Use reporting API — has date+equipment filter and is present on the server
      // (pch01/api/downtime/events?date= returns 404 on server version)
      const events = await Shell.api(`reports/api/downtime/events?date=${date}&equipment=${cfg.equipment}&limit=100`);
      const rows   = Array.isArray(events) ? events : (events.events || []);

      if (!rows.length) {
        tbody.innerHTML = `<tr><td colspan="7" style="color:var(--muted);padding:16px">No events for ${date}</td></tr>`;
        return;
      }
      // Reporting API field names: event_id, start_time, end_time (Go zero = no end),
      // duration_minutes, shift, acknowledged. No reason_category/detail in this endpoint.
      const noEnd = t => !t || new Date(t).getFullYear() < 2000;
      tbody.innerHTML = rows.map(e => `
        <tr>
          <td class="col-time">${Shell.fmt.datetime(e.start_time)}</td>
          <td class="col-time">${noEnd(e.end_time) ? '<span class="pill amber">OPEN</span>' : Shell.fmt.time(e.end_time)}</td>
          <td class="col-duration">${e.duration_minutes != null ? Shell.fmt.dur(e.duration_minutes * 60) : '—'}</td>
          <td>${escHtml(e.shift || '—')}</td>
          <td colspan="2" style="color:var(--muted);font-size:12px">category not in this endpoint</td>
          <td>${Shell.pillState(e.acknowledged ? 'closed' : 'open')}</td>
        </tr>`).join('');
    } catch {
      tbody.innerHTML = `<tr><td colspan="7" style="color:var(--red);padding:16px">Failed to load — service offline?</td></tr>`;
    }
  }

  // ── Module init / destroy ──────────────────────────────────────────────────

  async function init(container) {
    renderSkeleton(container);

    // Register dispatch handlers for this key.
    window._vpHandlers[cfg.key] = { toggleAckForm, populateReasons, submitAck, loadHistory };

    // Load reasons cache before anything else so ack form is ready immediately.
    await fetchReasons();

    // Initial data load: production first (populates shiftCache), then live state + KPIs.
    await fetchProduction();
    await fetchLive();

    // Start polling.
    interval(fetchLive,        5000);   // machine state from recent stoppages (5s)
    interval(fetchProduction, 30000);   // pouches/runtime/efficiency from reporting API (30s)
    interval(fetchShift,      10000);   // KPI cards from DT summary (10s)
    interval(fetchRecent,     30000);   // recent stoppages table (30s)

    // Pending is not polled — load once then refresh after any ack action.
    fetchPending();
  }

  function destroy() {
    timers.forEach(clearInterval);
    timers = [];
    delete window._vpHandlers[cfg.key];
  }

  return { init, destroy };
}


// ── Register both machines ───────────────────────────────────────────────────

Shell.register('vp1', createVPPage({
  key:        'vp1',
  n:          '1',
  equipment:  'VP1',
  accent:     'var(--green)',
  label:      'VP1 Volpak Filler',
  pillColour: 'green',
}));

Shell.register('vp2', createVPPage({
  key:        'vp2',
  n:          '2',
  equipment:  'VP2',
  accent:     'var(--blue)',
  label:      'VP2 Volpak Filler',
  pillColour: 'blue',
}));
