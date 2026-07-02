/* page-f820.js — Filler 820 detail page module
   Data source: /proxy/f820/* → filler820_monitor :8086              */

Shell.register('f820', (() => {

  const ACCENT = 'var(--amber)';
  let timers = [];
  let cansAtShiftStart = 0; // set from shifts/current, used in fetchLive

  // Derive PackML state string from seq_* boolean flags.
  function deriveState(d) {
    if (d.seq_estop)      return 'ESTOP';
    if (d.seq_interlock)  return 'INTERLOCK';
    if (d.seq_flt_gen)    return 'FAULT';
    if (d.seq_aborting)   return 'ABORTING';
    if (d.seq_aborted)    return 'ABORTED';
    if (d.seq_holding)    return 'HOLDING';
    if (d.seq_held)       return 'HELD';
    if (d.seq_stopping)   return 'STOPPING';
    if (d.seq_stopped)    return 'STOPPED';
    if (d.seq_restarting) return 'RESTARTING';
    if (d.seq_run)        return 'RUNNING';
    if (d.seq_ready)      return 'IDLE';
    if (d.seq_alarm)      return 'ALARM';
    return 'UNKNOWN';
  }

  // Map SEQ step number to a short description.
  function stepLabel(n) {
    if (n == null || n === 0) return '0 — Idle';
    if (n === 10)   return '10 — Starting: infeed conveyor';
    if (n === 20)   return '20 — Starting: main drive';
    if (n === 30)   return '30 — Starting: filling valve';
    if (n >= 40  && n < 3000) return `${n} — Running`;
    if (n === 3000) return '3000 — Holding: de-energise drives';
    if (n === 3010) return '3010 — Holding complete';
    if (n === 4000) return '4000 — Restarting';
    if (n === 4010) return '4010 — Restarting complete';
    if (n === 5000) return '5000 — Stopping: de-energise drives';
    if (n === 5010) return '5010 — Stopping complete';
    if (n === 6000) return '6000 — Aborting: safe state';
    if (n === 6010) return '6010 — Aborting complete';
    return `${n}`;
  }

  // ── Helpers ───────────────────────────────────────────────────────────────

  function interval(fn, ms) { fn(); const id = setInterval(fn, ms); timers.push(id); }

  // ── Render skeleton ───────────────────────────────────────────────────────

  function renderSkeleton(container) {
    container.innerHTML = `
    <div style="--machine-accent:${ACCENT}">
      <div class="page-header">
        <span class="page-header-title">Filler 820</span>
        <span class="pill amber">CAN LINE</span>
        <span class="page-header-sub" id="f820-updated">—</span>
      </div>

      <!-- Active stoppage banner -->
      <div id="f820-active-banner" style="display:none" class="active-banner">
        <div class="active-banner-dot"></div>
        <span id="f820-banner-text">Machine stopped</span>
      </div>

      <div class="machine-grid">

        <!-- LEFT — state + machine detail -->
        <div>
          <div class="card">
            <div class="state-badge offline" id="f820-state-badge">—</div>
            <div class="fault-info" id="f820-fault-info"></div>

            <div class="card-title">Machine</div>
            <div class="stat-row"><span class="stat-label">Mode</span><span class="stat-value" id="f820-mode">—</span></div>
            <div class="stat-row"><span class="stat-label">ST Code</span><span class="stat-value" id="f820-stcode">—</span></div>
            <div class="stat-row"><span class="stat-label">SEQ Step</span><span class="stat-value" style="color:var(--muted);font-size:11px" id="f820-step">—</span></div>
            <div class="stat-row"><span class="stat-label">EM Step</span><span class="stat-value" style="color:var(--muted)" id="f820-em-step">—</span></div>
            <div class="stat-row"><span class="stat-label">Recipe ID</span><span class="stat-value" style="color:var(--muted)" id="f820-recipe">—</span></div>

            <div class="card-title" style="margin-top:14px">Production</div>
            <div class="stat-row"><span class="stat-label">Cans/min</span><span class="stat-value" id="f820-cpm">—</span></div>
            <div class="stat-row"><span class="stat-label">Cans this shift</span><span class="stat-value" id="f820-produced">—</span></div>
            <div class="stat-row"><span class="stat-label">Total counter</span><span class="stat-value" style="color:var(--muted)" id="f820-total">—</span></div>
            <div class="stat-row"><span class="stat-label">Build back</span><span class="stat-value" id="f820-bb">—</span></div>
          </div>
        </div>

        <!-- RIGHT — KPI + time distribution -->
        <div>
          <div class="card" style="margin-bottom:14px">
            <div class="card-title">Shift — <span id="f820-shift-label">—</span></div>
            <div class="kpi-grid" id="f820-kpi-grid">
              ${Shell.kpiCard('Stoppages','—','var(--amber)','')}
              ${Shell.kpiCard('Cans Produced','—','var(--green)','')}
              ${Shell.kpiCard('Efficiency','—','var(--blue)','')}
              ${Shell.kpiCard('Cans/min','—','var(--blue)','shift avg —')}
              ${Shell.kpiCard('Running','—','var(--green)','')}
              ${Shell.kpiCard('Stopped','—','var(--red)','')}
              ${Shell.kpiCard('Fault Time','—','var(--orange)','')}
            </div>
          </div>

          <div class="card">
            <div class="card-title">Time Distribution</div>
            <div id="f820-time-bars">
              ${Shell.timeBar('Running',    0, 1, 'var(--green)')}
              ${Shell.timeBar('Stopped',    0, 1, 'var(--red)')}
              ${Shell.timeBar('Held',       0, 1, 'var(--amber)')}
              ${Shell.timeBar('Build-back', 0, 1, 'var(--orange)')}
              ${Shell.timeBar('Fault',      0, 1, 'var(--red)')}
            </div>
          </div>
        </div>

        <!-- FULL WIDTH — stoppages / reports / fault codes -->
        <div class="card full-width">
          <div class="tab-bar">
            <button class="tab-btn active" onclick="shellSwitchTab('stoppages',this)">Stoppages — Last 50</button>
            <button class="tab-btn" onclick="shellSwitchTab('reports',this)">Shift Reports</button>
            <button class="tab-btn" onclick="shellSwitchTab('faultcodes',this)">Fault Codes</button>
          </div>
          <div>
            <div class="tab-panel active" id="tab-stoppages">
              <table class="data-table"><thead><tr>
                <th>Start</th><th>End</th><th class="col-duration">Duration</th>
                <th>Fault Code</th><th>Description</th><th>State</th>
              </tr></thead><tbody id="f820-stops-body"><tr><td colspan="6" style="color:var(--muted);padding:16px">Loading…</td></tr></tbody></table>
            </div>
            <div class="tab-panel" id="tab-reports">
              <table class="data-table"><thead><tr>
                <th>Date</th><th>Shift</th><th>Cans</th><th>Cans at Start</th><th>Efficiency</th><th>Stoppages</th>
              </tr></thead><tbody id="f820-reports-body"><tr><td colspan="6" style="color:var(--muted);padding:16px">Loading…</td></tr></tbody></table>
            </div>
            <div class="tab-panel" id="tab-faultcodes">
              <div id="f820-fc-list" style="max-height:400px;overflow-y:auto">Loading…</div>
            </div>
          </div>
        </div>

      </div><!-- .machine-grid -->
    </div>`;
  }

  // ── Live data ─────────────────────────────────────────────────────────────

  async function fetchLive() {
    try {
      const d = await Shell.api('f820/api/filler820/live');
      const state = deriveState(d);

      // State badge.
      const badge = document.getElementById('f820-state-badge');
      if (badge) {
        badge.textContent = state;
        badge.className = 'state-badge ' + Shell.stateBadgeClass(state);
      }

      // Fault info.
      const faultCode = d.seq_fault_code || d.em_fault_code || 0;
      const fi = document.getElementById('f820-fault-info');
      if (fi) {
        if (faultCode !== 0) {
          fi.textContent = `Fault code: ${faultCode}`;
          fi.style.display = '';
        } else {
          fi.textContent = '';
          fi.style.display = 'none';
        }
      }

      set('f820-mode',     d.em_automan ? 'AUTO' : 'MANUAL');
      set('f820-stcode',   d.seq_st_code != null ? d.seq_st_code : '—');
      set('f820-step',     stepLabel(d.seq_step));
      set('f820-em-step',  d.em_step > 0 ? d.em_step : '—');
      set('f820-recipe',   d.recipe_name ? d.recipe_name : (d.recipe_type_id > 0 ? `ID ${d.recipe_type_id}` : '—'));
      set('f820-cpm',      d.cans_per_min != null ? Shell.fmt.rate(d.cans_per_min) : '—');
      const cansThisShift = cansAtShiftStart > 0 ? Math.max(0, (d.can_production_cnt || 0) - cansAtShiftStart) : null;
      set('f820-produced', cansThisShift != null ? Shell.fmt.num(cansThisShift) : '—');
      set('f820-total',    Shell.fmt.num(d.can_total_cnt));
      set('f820-bb',       d.build_back_en ? 'YES' : 'No');
      set('f820-updated',  'Updated ' + Shell.fmt.time(d.at));

      Shell.setDot('f820', state);
    } catch { Shell.setDot('f820', 'offline'); }
  }

  async function fetchShift() {
    try {
      const d = await Shell.api('f820/api/filler820/shifts/current');

      cansAtShiftStart = d.cans_at_start || 0;
      set('f820-shift-label', `${d.shift_type || '—'} — started ${Shell.fmt.time(d.started_at)}`);

      const run  = d.running_seconds    || 0;
      const stop = d.stopped_seconds    || 0;
      const held = d.held_seconds       || 0;
      const bb   = d.build_back_seconds || 0;
      const flt  = d.fault_seconds      || 0;

      // Use actual elapsed shift time as denominator so bars represent
      // "% of shift time". States can overlap in the monitor data, so using
      // the sum of all counters would inflate percentages.
      const elapsedSecs = d.started_at
        ? Math.max(1, Math.round((Date.now() - new Date(d.started_at).getTime()) / 1000))
        : (run + stop + held + bb + flt || 1);
      const effPct = elapsedSecs > 0 ? run / elapsedSecs * 100 : 0;

      const kpiEl = document.getElementById('f820-kpi-grid');
      if (kpiEl) {
        kpiEl.innerHTML =
          Shell.kpiCard('Stoppages',    d.stoppage_count != null ? d.stoppage_count : '—', 'var(--amber)') +
          Shell.kpiCard('Cans at Start',Shell.fmt.num(d.cans_at_start), 'var(--green)') +
          Shell.kpiCard('Efficiency',   Shell.fmt.pct(effPct), 'var(--blue)') +
          Shell.kpiCard('Running',      Shell.fmt.pct(elapsedSecs>0 ? run/elapsedSecs*100 : 0), 'var(--green)') +
          Shell.kpiCard('Stopped',      Shell.fmt.pct(elapsedSecs>0 ? stop/elapsedSecs*100 : 0), 'var(--red)') +
          Shell.kpiCard('Held',         Shell.fmt.pct(elapsedSecs>0 ? held/elapsedSecs*100 : 0), 'var(--amber)') +
          Shell.kpiCard('Fault Time',   Shell.fmt.hhmm(flt), 'var(--orange)');
      }

      const barsEl = document.getElementById('f820-time-bars');
      if (barsEl) {
        barsEl.innerHTML =
          Shell.timeBar('Running',    run,  elapsedSecs, 'var(--green)') +
          Shell.timeBar('Stopped',    stop, elapsedSecs, 'var(--red)') +
          Shell.timeBar('Held',       held, elapsedSecs, 'var(--amber)') +
          Shell.timeBar('Build-back', bb,   elapsedSecs, 'var(--orange)') +
          Shell.timeBar('Fault',      flt,  elapsedSecs, 'var(--red)');
      }
    } catch { /* silent — live data still updates */ }
  }

  async function fetchStoppages() {
    try {
      const [recent, active] = await Promise.all([
        Shell.api('f820/api/filler820/downtime/recent'),
        Shell.api('f820/api/filler820/downtime/current'),
      ]);

      // Active banner — downtime/current returns {active: bool, ...event fields}
      const banner = document.getElementById('f820-active-banner');
      const bannerText = document.getElementById('f820-banner-text');
      if (active && active.active) {
        if (banner) banner.style.display = 'flex';
        const dur = active.duration_seconds != null ? Shell.fmt.dur(active.duration_seconds) : 'ongoing';
        const fc  = active.seq_fault_code || active.em_fault_code || 0;
        if (bannerText) bannerText.textContent = `Machine ${active.stop_reason || 'STOPPED'} — ${dur}${fc ? ' — Fault ' + fc : ''}`;
      } else {
        if (banner) banner.style.display = 'none';
      }

      const tbody = document.getElementById('f820-stops-body');
      if (!tbody) return;
      const rows = Array.isArray(recent) ? recent : (recent.events || []);
      if (!rows.length) { tbody.innerHTML = '<tr><td colspan="6" style="color:var(--muted);padding:16px">No stoppages recorded</td></tr>'; return; }
      tbody.innerHTML = rows.map(e => {
        const isActive = !e.ended_at;
        const fc = e.seq_fault_code || e.em_fault_code || 0;
        // Use datetime for start (events may be from previous days/shifts)
        // Use time-only for end since it's always same-day as start
        const startFmt = Shell.fmt.datetime(e.started_at);
        const endFmt   = isActive ? '<span class="pill amber">ACTIVE</span>' : Shell.fmt.time(e.ended_at);
        return `<tr class="${isActive ? 'row-active' : ''}">
          <td class="col-time">${startFmt}</td>
          <td class="col-time">${endFmt}</td>
          <td class="col-duration">${e.duration_seconds != null ? Shell.fmt.dur(e.duration_seconds) : '…'}</td>
          <td>${fc || '—'}</td>
          <td style="max-width:260px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${e.fault_description || '—'}</td>
          <td>${Shell.pillState(e.stop_reason)}</td>
        </tr>`;
      }).join('');
    } catch { /* silent */ }
  }

  async function fetchReports() {
    try {
      const data = await Shell.api('f820/api/filler820/reports');
      const tbody = document.getElementById('f820-reports-body');
      if (!tbody) return;
      const rpts = data.reports || data || [];
      if (!rpts.length) { tbody.innerHTML = '<tr><td colspan="6" style="color:var(--muted);padding:16px">No reports yet</td></tr>'; return; }
      tbody.innerHTML = rpts.map(r => {
        const eff = r.efficiency_pct || 0;
        const cls = eff >= 80 ? 'eff-high' : eff >= 60 ? 'eff-mid' : 'eff-low';
        return `<tr>
          <td>${r.shift_date || '—'}</td>
          <td><span class="pill">${r.shift_type || '—'}</span></td>
          <td>${Shell.fmt.num(r.cans_produced)}</td>
          <td>${Shell.fmt.num(r.cans_at_start)}</td>
          <td class="${cls}">${Shell.fmt.pct(eff)}</td>
          <td>${r.stoppages_count != null ? r.stoppages_count : '—'}</td>
        </tr>`;
      }).join('');
    } catch { /* silent */ }
  }

  async function fetchFaultCodes() {
    try {
      const data = await Shell.api('f820/api/filler820/fault-codes');
      const el   = document.getElementById('f820-fc-list');
      if (!el) return;
      const codes = data.codes || data || {};
      const keys  = Object.keys(codes).sort((a,b) => Number(a)-Number(b));
      if (!keys.length) { el.textContent = 'No fault codes loaded'; return; }
      el.innerHTML = keys.map(k => `
        <div class="fc-row">
          <span class="fc-code">${k}</span>
          <input class="fc-input" id="fc-inp-${k}" value="${escHtml(codes[k] || '')}" placeholder="Enter description…">
          <button class="fc-save" onclick="f820SaveFaultCode('${k}')">Save</button>
        </div>`).join('');
    } catch { /* silent */ }
  }

  // ── Fault code save (attached to window) ──────────────────────────────────
  window.f820SaveFaultCode = async function(code) {
    const inp = document.getElementById('fc-inp-' + code);
    if (!inp) return;
    try {
      await fetch('/proxy/f820/api/filler820/fault-codes', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ code: Number(code), description: inp.value }),
      });
    } catch { /* silent */ }
  };

  // ── Utility ───────────────────────────────────────────────────────────────
  function set(id, val) { const el = document.getElementById(id); if (el) el.textContent = val; }
  function escHtml(s) { return String(s).replace(/[&<>"']/g, c => ({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c])); }

  // ── Module interface ──────────────────────────────────────────────────────

  async function init(container) {
    renderSkeleton(container);
    // Fetch shift first so cansAtShiftStart is set before live polling begins.
    await fetchShift();
    interval(fetchLive,       2000);
    const shiftId = setInterval(fetchShift, 5000); timers.push(shiftId);
    interval(fetchStoppages,  5000);
    fetchReports();
    fetchFaultCodes();
  }

  function destroy() {
    timers.forEach(clearInterval);
    timers = [];
    delete window.f820SaveFaultCode;
  }

  return { init, destroy };

})());
