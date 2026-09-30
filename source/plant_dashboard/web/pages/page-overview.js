/* page-overview.js — Plant Floor Overview page module
   Shows a live card for each configured machine.
   Clicking a card navigates to that machine's detail page.           */

Shell.register('overview', (() => {

  let timers = [];

  const MACHINES = [
    {
      key:      'f820',
      label:    'Filler 820',
      sub:      'Can Filling Line',
      accent:   'var(--amber)',
      liveApi:  'f820/api/filler820/live',
      stateField: d => {
        if (d.seq_estop)      return 'ESTOP';
        if (d.seq_interlock)  return 'INTERLOCK';
        if (d.seq_flt_gen)    return 'FAULT';
        if (d.seq_held)       return 'HELD';
        if (d.seq_stopped)    return 'STOPPED';
        if (d.seq_run)        return 'RUNNING';
        if (d.seq_ready)      return 'IDLE';
        return 'UNKNOWN';
      },
      kpis: d => [
        { label: 'Cans/min',      value: Shell.fmt.rate(d.cans_per_min)  },
        { label: 'Total counter', value: Shell.fmt.num(d.can_total_cnt)  },
        { label: 'Build back',    value: d.build_back_en ? 'YES' : 'No'  },
      ],
    },
    {
      key:      'frb',
      label:    'Filler Rebuilt',
      sub:      'Can Filling Line',
      accent:   '#0d9488',
      liveApi:  'frb/api/frb/live',
      stateField: d => {
        if (d.seq_estop)      return 'ESTOP';
        if (d.seq_interlock)  return 'INTERLOCK';
        if (d.seq_flt_gen)    return 'FAULT';
        if (d.seq_held)       return 'HELD';
        if (d.seq_stopped)    return 'STOPPED';
        if (d.seq_run)        return 'RUNNING';
        if (d.seq_ready)      return 'IDLE';
        return 'UNKNOWN';
      },
      kpis: d => [
        { label: 'Cans/min',      value: Shell.fmt.rate(d.cans_per_min)  },
        { label: 'Total counter', value: Shell.fmt.num(d.can_total_cnt)  },
        { label: 'Build back',    value: d.build_back_en ? 'YES' : 'No'  },
      ],
    },
    {
      key:      'hmps',
      label:    'HMPS',
      sub:      'Case Packing Line',
      accent:   'var(--purple)',
      liveApi:  'hmps/downtime/active',
      stateField: d => {
        const evts = Array.isArray(d) ? d : (d.events || []);
        return evts.length > 0 ? 'STOPPED' : 'RUNNING';
      },
      kpis: () => [], // HMPS live has no production counters; use shift summary
    },
    {
      key:      'vp1',
      label:    'VP1 Volpak',
      sub:      'PCH01 Pouch Line',
      accent:   'var(--green)',
      liveApi:  'pch01m/api/pch01/shifts/current',
      stateField: d => {
        const machines = d.machines || [];
        const vp1 = machines.find(m => m.machine === 'VP1');
        if (!vp1) return 'UNKNOWN';
        if (vp1.stopped_seconds > vp1.running_seconds) return 'STOPPED';
        return 'RUNNING';
      },
      kpis: d => {
        const machines = d.machines || [];
        const vp1 = machines.find(m => m.machine === 'VP1');
        if (!vp1) return [];
        const pph = vp1.running_seconds > 0 ? Math.round(vp1.pouches_produced * 3600 / vp1.running_seconds) : 0;
        return [
          { label: 'Pouches',  value: Shell.fmt.num(vp1.pouches_produced)  },
          { label: 'PPH',      value: Shell.fmt.num(pph) },
        ];
      },
    },
    {
      key:      'vp2',
      label:    'VP2 Volpak',
      sub:      'PCH01 Pouch Line',
      accent:   'var(--blue)',
      liveApi:  'pch01m/api/pch01/shifts/current',
      stateField: d => {
        const machines = d.machines || [];
        const vp2 = machines.find(m => m.machine === 'VP2');
        if (!vp2) return 'UNKNOWN';
        if (vp2.stopped_seconds > vp2.running_seconds) return 'STOPPED';
        return 'RUNNING';
      },
      kpis: d => {
        const machines = d.machines || [];
        const vp2 = machines.find(m => m.machine === 'VP2');
        if (!vp2) return [];
        const pph = vp2.running_seconds > 0 ? Math.round(vp2.pouches_produced * 3600 / vp2.running_seconds) : 0;
        return [
          { label: 'Pouches',  value: Shell.fmt.num(vp2.pouches_produced)  },
          { label: 'PPH',      value: Shell.fmt.num(pph) },
        ];
      },
    },
  ];

  // ── Skeleton ──────────────────────────────────────────────────────────────

  function renderSkeleton(container) {
    container.innerHTML = `
      <div class="page-header">
        <span class="page-header-title">Plant Floor Overview</span>
        <span class="page-header-sub" id="ov-updated">—</span>
      </div>
      <div class="overview-grid" id="ov-grid">
        ${MACHINES.map(m => overviewCard(m)).join('')}
      </div>`;

    // Wire click → navigate.
    container.querySelectorAll('.overview-card[data-page]').forEach(c => {
      c.addEventListener('click', () => Shell.navigate(c.dataset.page));
    });
  }

  function overviewCard(m) {
    return `
      <div class="overview-card" data-page="${m.key}" style="--machine-accent:${m.accent};cursor:pointer">
        <div class="ov-card-header">
          <div>
            <div class="ov-card-label">${m.label}</div>
            <div class="ov-card-sub">${m.sub}</div>
          </div>
          <div class="state-badge offline" id="ov-badge-${m.key}">—</div>
        </div>
        <div class="ov-kpis" id="ov-kpis-${m.key}">
          <div style="color:var(--muted);font-size:16px">Loading…</div>
        </div>
        <div class="ov-footer">
          <span class="ov-footer-nav">View details →</span>
          <span id="ov-time-${m.key}" style="font-size:14px;color:var(--muted)">—</span>
        </div>
      </div>`;
  }

  // ── Per-machine live fetch ────────────────────────────────────────────────

  async function refreshMachine(m) {
    try {
      const d     = await Shell.api(m.liveApi);
      const state = m.stateField(d);

      const badge = document.getElementById('ov-badge-' + m.key);
      if (badge) {
        badge.textContent = state || '—';
        badge.className   = 'state-badge ' + Shell.stateBadgeClass(state);
      }

      const kpisEl = document.getElementById('ov-kpis-' + m.key);
      if (kpisEl) {
        const kpis = m.kpis(d);
        if (kpis.length) {
          kpisEl.innerHTML = kpis.map(k =>
            `<div class="ov-kpi"><span class="ov-kpi-label">${k.label}</span><span class="ov-kpi-value">${k.value}</span></div>`
          ).join('');
        } else {
          kpisEl.innerHTML = `<div style="color:var(--muted);font-size:16px">${state}</div>`;
        }
      }

      const timeEl = document.getElementById('ov-time-' + m.key);
      if (timeEl) timeEl.textContent = 'Updated ' + Shell.fmt.time(new Date().toISOString());

      Shell.setDot(m.key, state);
    } catch {
      const badge = document.getElementById('ov-badge-' + m.key);
      if (badge) { badge.textContent = 'OFFLINE'; badge.className = 'state-badge offline'; }
      Shell.setDot(m.key, 'offline');
    }
  }

  function refreshAll() {
    MACHINES.forEach(m => refreshMachine(m));
    const el = document.getElementById('ov-updated');
    if (el) el.textContent = 'Updated ' + Shell.fmt.time(new Date().toISOString());
  }

  // ── Module interface ──────────────────────────────────────────────────────

  function init(container) {
    renderSkeleton(container);
    refreshAll();
    const id = setInterval(refreshAll, 5000);
    timers.push(id);
  }

  function destroy() {
    timers.forEach(clearInterval);
    timers = [];
  }

  return { init, destroy };

})());
