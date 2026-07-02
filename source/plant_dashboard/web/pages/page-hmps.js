/* page-hmps.js — HMPS Case Packer detail page module
   Data source: /proxy/hmps/* → downtime_tracker_hmps :8085
   Mode: hmps_auto_reason — machine_id=HMPS

   Available endpoints:
     GET /api/downtime/active          → active stoppages ([] when running)
     GET /api/downtime/recent?hours=12 → recent stoppage events with reason/category
     GET /api/downtime/summary/shift   → { shift_date, shift_type, equipment_stats.HMPS }
     GET /api/reports/daily?date=...   → daily shift report (cases, efficiency, runtime)
     GET /api/reports/range?start=&end=→ range of daily reports
     GET /api/health                   → { status, service, time }             */

Shell.register('hmps', (() => {

  const ACCENT = 'var(--purple)';
  let timers = [];
  let currentReportDate = null;

  // ── Helpers ───────────────────────────────────────────────────────────────

  function interval(fn, ms) { fn(); const id = setInterval(fn, ms); timers.push(id); }

  function todayStr() {
    const now = new Date();
    // If before 07:00, the production date is yesterday.
    if (now.getHours() < 7) {
      const y = new Date(now.getTime() - 86400000);
      return y.toISOString().slice(0, 10);
    }
    return now.toISOString().slice(0, 10);
  }

  function recipeLabel(code) {
    const map = { 1: 'Jelly', 2: 'Gravy', 4: 'Soup', 8: 'Pate' };
    return map[code] || (code ? `Recipe ${code}` : '—');
  }

  // ── Skeleton ──────────────────────────────────────────────────────────────

  function renderSkeleton(container) {
    container.innerHTML = `
    <div style="--machine-accent:${ACCENT}">
      <div class="page-header">
        <span class="page-header-title">HMPS Case Packer</span>
        <span class="pill purple">HMPS LINE</span>
        <span class="page-header-sub" id="hmps-updated">—</span>
      </div>

      <div id="hmps-active-banner" style="display:none" class="active-banner">
        <div class="active-banner-dot"></div>
        <span id="hmps-banner-text">Machine stopped</span>
      </div>

      <div class="machine-grid">

        <!-- LEFT -->
        <div>
          <div class="card">
            <div class="state-badge offline" id="hmps-state-badge">—</div>
            <div class="fault-info" id="hmps-fault-info" style="color:var(--red);min-height:22px;margin-bottom:10px;text-align:center;font-size:12px;padding:0 4px"></div>

            <div class="card-title">Machine</div>
            <div class="stat-row"><span class="stat-label">Shift</span><span class="stat-value" id="hmps-shift-type">—</span></div>
            <div class="stat-row"><span class="stat-label">Date</span><span class="stat-value" id="hmps-shift-date">—</span></div>

            <div class="card-title" style="margin-top:14px">Production (today)</div>
            <div class="stat-row"><span class="stat-label">Day shift cases</span><span class="stat-value" id="hmps-ds-cases">—</span></div>
            <div class="stat-row"><span class="stat-label">Night shift cases</span><span class="stat-value" id="hmps-ns-cases">—</span></div>
            <div class="stat-row"><span class="stat-label">Total today</span><span class="stat-value" id="hmps-total-cases">—</span></div>
            <div class="stat-row"><span class="stat-label">Day efficiency</span><span class="stat-value" id="hmps-ds-eff">—</span></div>
            <div class="stat-row"><span class="stat-label">Recipe</span><span class="stat-value" id="hmps-recipe">—</span></div>
          </div>
        </div>

        <!-- RIGHT -->
        <div>
          <div class="card" style="margin-bottom:14px">
            <div class="card-title">Current Shift — <span id="hmps-kpi-shift">—</span></div>
            <div class="kpi-grid" id="hmps-kpi-grid">
              ${Shell.kpiCard('Stoppages','—','var(--amber)','')}
              ${Shell.kpiCard('Downtime','—','var(--red)','')}
              ${Shell.kpiCard('Avg Duration','—','var(--orange)','')}
              ${Shell.kpiCard('Acknowledged','—','var(--blue)','')}
              ${Shell.kpiCard('Pending','—','var(--amber)','')}
            </div>
          </div>

          <div class="card">
            <div class="card-title">Time Distribution (today day shift)</div>
            <div id="hmps-time-bars">
              ${Shell.timeBar('Running', 0, 1, 'var(--green)')}
              ${Shell.timeBar('Idle',    0, 1, 'var(--blue)')}
              ${Shell.timeBar('Down',    0, 1, 'var(--red)')}
            </div>
          </div>
        </div>

        <!-- FULL WIDTH -->
        <div class="card full-width">
          <div class="tab-bar">
            <button class="tab-btn active" onclick="shellSwitchTab('hmps-stops',this)">Stoppages — Last 12h</button>
            <button class="tab-btn" onclick="shellSwitchTab('hmps-reports',this);hmpsLoadReports()">Shift Reports</button>
          </div>
          <div>
            <div class="tab-panel active" id="tab-hmps-stops">
              <table class="data-table"><thead><tr>
                <th>Start</th><th>End</th><th class="col-duration">Duration</th>
                <th>Category</th><th>Reason</th><th>Status</th>
              </tr></thead><tbody id="hmps-stops-body">
                <tr><td colspan="6" style="color:var(--muted);padding:16px">Loading…</td></tr>
              </tbody></table>
            </div>
            <div class="tab-panel" id="tab-hmps-reports">
              <div id="hmps-date-nav" style="margin-bottom:10px;display:flex;gap:8px;align-items:center">
                <button class="fc-save" id="hmps-prev-day">◀ Prev</button>
                <span id="hmps-report-date" style="font-size:13px;color:var(--text)">—</span>
                <button class="fc-save" id="hmps-next-day">Next ▶</button>
              </div>
              <div id="hmps-report-content">
                <table class="data-table"><thead><tr>
                  <th>Shift</th><th>Cases</th><th>Pouch Infeed</th>
                  <th>Running</th><th>Idle</th><th>Down</th><th>Efficiency</th><th>Rate/hr</th>
                </tr></thead><tbody id="hmps-report-body">
                  <tr><td colspan="8" style="color:var(--muted);padding:16px">Select a date above</td></tr>
                </tbody></table>
              </div>
            </div>
          </div>
        </div>

      </div><!-- .machine-grid -->
    </div>`;

    // Wire date-navigation buttons.
    const navEl  = document.getElementById('hmps-report-date');
    if (navEl) {
      currentReportDate = todayStr();
      navEl.textContent = currentReportDate;
    }
    document.getElementById('hmps-prev-day')?.addEventListener('click', () => {
      const d = new Date(currentReportDate);
      d.setDate(d.getDate() - 1);
      currentReportDate = d.toISOString().slice(0, 10);
      document.getElementById('hmps-report-date').textContent = currentReportDate;
      hmpsLoadReport(currentReportDate);
    });
    document.getElementById('hmps-next-day')?.addEventListener('click', () => {
      const d = new Date(currentReportDate);
      d.setDate(d.getDate() + 1);
      currentReportDate = d.toISOString().slice(0, 10);
      document.getElementById('hmps-report-date').textContent = currentReportDate;
      hmpsLoadReport(currentReportDate);
    });
  }

  // ── Live / active ─────────────────────────────────────────────────────────

  async function fetchActive() {
    try {
      const active = await Shell.api('hmps/downtime/active');
      const events = Array.isArray(active) ? active : (active.events || []);
      const isDown = events.length > 0;
      const badge  = document.getElementById('hmps-state-badge');
      const banner = document.getElementById('hmps-active-banner');
      const fi     = document.getElementById('hmps-fault-info');
      const upd    = document.getElementById('hmps-updated');

      if (badge)  {
        badge.textContent = isDown ? 'STOPPED' : 'RUNNING';
        badge.className   = 'state-badge ' + (isDown ? 'stopped' : 'running');
      }
      if (banner) { banner.style.display = isDown ? 'flex' : 'none'; }

      if (isDown && events[0]) {
        const e = events[0];
        const dur = e.duration_seconds != null ? Shell.fmt.dur(e.duration_seconds) : 'ongoing';
        const bannerText = document.getElementById('hmps-banner-text');
        if (bannerText) bannerText.textContent = `Machine STOPPED — ${dur}${e.reason_detail ? ' — ' + e.reason_detail : ''}`;
        if (fi) { fi.textContent = e.reason_category ? `${e.reason_category}: ${e.reason_detail || ''}` : 'Active stoppage'; }
      } else {
        if (fi) fi.textContent = '';
      }
      if (upd) upd.textContent = 'Updated ' + Shell.fmt.time(new Date().toISOString());

      Shell.setDot('hmps', isDown ? 'stopped' : 'running');
    } catch { Shell.setDot('hmps', 'offline'); }
  }

  async function fetchShiftSummary() {
    try {
      const data  = await Shell.api('hmps/downtime/summary/shift');
      const stats = (data.equipment_stats || {}).HMPS || {};

      set('hmps-shift-type', data.shift_type || '—');
      set('hmps-shift-date', data.shift_date || '—');
      set('hmps-kpi-shift',  `${data.shift_type || '—'}`);

      const sc  = stats.stoppage_count         || 0;
      const dt  = stats.total_downtime_seconds || 0;
      const avg = stats.avg_duration_seconds   || 0;
      const ack = stats.acknowledged_count     || 0;
      const pen = stats.unacknowledged_count   || 0;

      const kpiEl = document.getElementById('hmps-kpi-grid');
      if (kpiEl) {
        kpiEl.innerHTML =
          Shell.kpiCard('Stoppages',    sc,                    'var(--amber)') +
          Shell.kpiCard('Downtime',     Shell.fmt.hhmm(dt),    'var(--red)') +
          Shell.kpiCard('Avg Duration', Shell.fmt.dur(avg),    'var(--orange)') +
          Shell.kpiCard('Acknowledged', ack,                   'var(--blue)') +
          Shell.kpiCard('Pending',      pen,                   pen>0 ? 'var(--amber)' : 'var(--muted)');
      }
    } catch { /* silent */ }
  }

  async function fetchTodayReport() {
    try {
      const date = todayStr();
      const d    = await Shell.api(`hmps/reports/daily?date=${date}`);

      const ds = d.day_shift   || {};
      const ns = d.night_shift || {};

      set('hmps-ds-cases',    Shell.fmt.num(ds.cases));
      set('hmps-ns-cases',    Shell.fmt.num(ns.cases));
      set('hmps-total-cases', Shell.fmt.num((ds.cases || 0) + (ns.cases || 0)));
      set('hmps-ds-eff',      Shell.fmt.pct(ds.efficiency_percent));
      set('hmps-recipe',      d.recipe_name || '—');

      const dsRun  = ds.running_seconds || 0;
      const dsIdle = ds.idle_seconds    || 0;
      const dsDown = ds.down_seconds    || 0;
      const dsTotal = dsRun + dsIdle + dsDown || 1;

      const barsEl = document.getElementById('hmps-time-bars');
      if (barsEl) {
        barsEl.innerHTML =
          Shell.timeBar('Running', dsRun,  dsTotal, 'var(--green)') +
          Shell.timeBar('Idle',    dsIdle, dsTotal, 'var(--blue)') +
          Shell.timeBar('Down',    dsDown, dsTotal, 'var(--red)');
      }
    } catch {
      // No report yet for today — normal early in the day.
      const barsEl = document.getElementById('hmps-time-bars');
      if (barsEl) barsEl.innerHTML = `<p style="color:var(--muted);font-size:12px;padding:8px">No daily report yet for today.</p>`;
    }
  }

  async function fetchRecentStoppages() {
    try {
      const data   = await Shell.api('hmps/downtime/recent?hours=12');
      const events = Array.isArray(data) ? data : (data.events || []);
      const tbody  = document.getElementById('hmps-stops-body');
      if (!tbody) return;

      if (!events.length) {
        tbody.innerHTML = '<tr><td colspan="6" style="color:var(--muted);padding:16px">No stoppages in the last 12 hours</td></tr>';
        return;
      }
      tbody.innerHTML = events.map(e => {
        const isActive = !e.stoppage_end_time;
        return `<tr class="${isActive ? 'row-active' : ''}">
          <td class="col-time">${Shell.fmt.datetime(e.stoppage_start_time)}</td>
          <td class="col-time">${isActive ? '<span class="pill amber">ACTIVE</span>' : Shell.fmt.time(e.stoppage_end_time)}</td>
          <td class="col-duration">${e.duration_seconds != null ? Shell.fmt.dur(e.duration_seconds) : '…'}</td>
          <td>${e.reason_category ? `<span class="pill">${e.reason_category}</span>` : '—'}</td>
          <td style="max-width:240px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">${e.reason_detail || '—'}</td>
          <td>${Shell.pillState(e.status)}</td>
        </tr>`;
      }).join('');
    } catch { /* silent */ }
  }

  // ── Report tab ────────────────────────────────────────────────────────────

  async function hmpsLoadReport(date) {
    const tbody = document.getElementById('hmps-report-body');
    if (!tbody) return;
    tbody.innerHTML = '<tr><td colspan="8" style="color:var(--muted);padding:12px">Loading…</td></tr>';
    try {
      const d  = await Shell.api(`hmps/reports/daily?date=${date}`);
      const ds = d.day_shift   || {};
      const ns = d.night_shift || {};
      tbody.innerHTML = [
        reportRow('Day Shift',   ds),
        reportRow('Night Shift', ns),
      ].join('');
    } catch {
      tbody.innerHTML = `<tr><td colspan="8" style="color:var(--muted);padding:12px">No report available for ${date}</td></tr>`;
    }
  }

  function reportRow(label, s) {
    const eff = s.efficiency_percent || 0;
    const cls = eff >= 80 ? 'eff-high' : eff >= 60 ? 'eff-mid' : 'eff-low';
    return `<tr>
      <td><span class="pill">${label}</span></td>
      <td>${Shell.fmt.num(s.cases)}</td>
      <td>${Shell.fmt.num(s.pouch_infeed)}</td>
      <td>${Shell.fmt.hhmm(s.running_seconds)}</td>
      <td>${Shell.fmt.hhmm(s.idle_seconds)}</td>
      <td>${Shell.fmt.hhmm(s.down_seconds)}</td>
      <td class="${cls}">${Shell.fmt.pct(eff)}</td>
      <td>${Shell.fmt.rate(s.rate_per_hour, '/hr')}</td>
    </tr>`;
  }

  // Exposed so the tab button onclick can trigger it.
  window.hmpsLoadReports = () => hmpsLoadReport(currentReportDate || todayStr());

  // ── Utility ───────────────────────────────────────────────────────────────
  function set(id, val) { const el = document.getElementById(id); if (el) el.textContent = val; }

  // ── Module interface ──────────────────────────────────────────────────────

  function init(container) {
    renderSkeleton(container);
    interval(fetchActive,            5000);
    interval(fetchShiftSummary,     10000);
    interval(fetchRecentStoppages,  10000);
    fetchTodayReport();
    setInterval(fetchTodayReport, 60000);
  }

  function destroy() {
    timers.forEach(clearInterval);
    timers = [];
    delete window.hmpsLoadReports;
  }

  return { init, destroy };

})());
