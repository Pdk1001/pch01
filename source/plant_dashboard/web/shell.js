/* shell.js — Navigation manager for the unified Plant Dashboard
   Handles page routing, sidebar dot updates, clock, and shared utilities.
   All page modules must call Shell.register(key, { init, destroy }) before Shell.init(). */

const Shell = (() => {

  const pages   = {};   // key → { init, destroy }
  let   current = null; // currently active page key
  let   dotTimers = {}; // key → setInterval ID for dot polling
  const DISPLAY_SIZE_KEY = 'plant_dashboard_display_size';

  // ── Registration ──────────────────────────────────────────────────────────

  function register(key, mod) {
    pages[key] = mod;
  }

  // ── Navigation ────────────────────────────────────────────────────────────

  function navigate(key) {
    if (current === key) return;

    // Destroy the outgoing page.
    if (current && pages[current] && pages[current].destroy) {
      pages[current].destroy();
    }

    // Update active link.
    document.querySelectorAll('.nav-link[data-page]').forEach(a => a.classList.remove('active'));
    const link = document.querySelector(`.nav-link[data-page="${key}"]`);
    if (link) link.classList.add('active');

    // Render the new page.
    const container = document.getElementById('page-content');
    container.innerHTML = '<div class="loading-splash"><div class="loading-spinner"></div></div>';

    current = key;

    if (pages[key] && pages[key].init) {
      pages[key].init(container);
    } else {
      container.innerHTML = `<p style="color:var(--muted);padding:32px">Page "${key}" not found.</p>`;
    }

    // Update URL hash without scrolling.
    history.replaceState(null, '', '#' + key);
  }

  // ── Init ──────────────────────────────────────────────────────────────────

  function init() {
    // Sidebar link clicks.
    document.querySelectorAll('.nav-link[data-page]').forEach(a => {
      a.addEventListener('click', e => {
        e.preventDefault();
        navigate(a.dataset.page);
      });
    });

    // Hash-based routing on load.
    const hash = location.hash.replace('#', '');
    const defaultPage = (hash && pages[hash]) ? hash : 'overview';
    navigate(defaultPage);

    // Also listen for back/forward or direct hash changes.
    window.addEventListener('hashchange', () => {
      const h = location.hash.replace('#', '');
      if (h && pages[h] && h !== current) navigate(h);
    });

    // Clock.
    const clockEl = document.getElementById('sidebar-clock');
    function tickClock() {
      const now = new Date();
      const h = String(now.getHours()).padStart(2, '0');
      const m = String(now.getMinutes()).padStart(2, '0');
      const s = String(now.getSeconds()).padStart(2, '0');
      if (clockEl) clockEl.textContent = `${h}:${m}:${s}`;
    }
    tickClock();
    setInterval(tickClock, 1000);

    // Display size (Normal / Large / Hall).
    initDisplaySizeControl();

    // Connection status via /api/status
    updateConnStatus();
    setInterval(updateConnStatus, 15000);
  }

  function initDisplaySizeControl() {
    const sel = document.getElementById('display-size-select');
    if (!sel) return;

    const stored = localStorage.getItem(DISPLAY_SIZE_KEY);
    const startSize = (stored === 'normal' || stored === 'large' || stored === 'hall')
      ? stored
      : 'large';

    applyDisplaySize(startSize);
    sel.value = startSize;

    sel.addEventListener('change', () => {
      const next = sel.value;
      applyDisplaySize(next);
      localStorage.setItem(DISPLAY_SIZE_KEY, next);
    });
  }

  function applyDisplaySize(size) {
    const safe = (size === 'normal' || size === 'large' || size === 'hall') ? size : 'large';
    document.body.setAttribute('data-display-size', safe);
  }

  // ── Connection status ─────────────────────────────────────────────────────

  async function updateConnStatus() {
    const dotEl  = document.getElementById('conn-dot');
    const textEl = document.getElementById('conn-text');
    try {
      const data = await api('status', { base: '/api' });
      const online = Object.values(data.services || {}).some(s => s === 'online');
      if (dotEl)  { dotEl.className = 'conn-dot ' + (online ? 'online' : 'offline'); }
      if (textEl) { textEl.textContent = online ? 'Connected' : 'Degraded'; }
    } catch {
      if (dotEl)  { dotEl.className = 'conn-dot offline'; }
      if (textEl) { textEl.textContent = 'Offline'; }
    }
  }

  // ── Set sidebar dot state ─────────────────────────────────────────────────

  function setDot(machineKey, state) {
    const el = document.getElementById('dot-' + machineKey);
    if (!el) return;
    el.className = 'nav-dot';
    const s = (state || '').toLowerCase();
    if (s === 'running')    el.classList.add('nav-dot--running');
    else if (s === 'fault' || s === 'estop') el.classList.add('nav-dot--fault');
    else if (s === 'stopped' || s === 'held' || s === 'build-back' || s === 'interlock')
                            el.classList.add('nav-dot--stopped');
    else                    el.classList.add('nav-dot--offline');
  }

  // ── API helper ────────────────────────────────────────────────────────────
  // path = 'f820/live'  →  fetch('/proxy/f820/live')
  // opts.base lets callers use '/api' instead of '/proxy'

  async function api(path, opts = {}) {
    const base = opts.base || '/proxy';
    const r = await fetch(`${base}/${path}`, { signal: opts.signal });
    if (!r.ok) throw new Error(`HTTP ${r.status}`);
    return r.json();
  }

  // ── Formatting helpers ────────────────────────────────────────────────────

  const fmt = {
    num(n) {
      if (n == null || isNaN(n)) return '—';
      return Number(n).toLocaleString();
    },
    pct(n, decimals = 1) {
      if (n == null || isNaN(n)) return '—';
      return Number(n).toFixed(decimals) + '%';
    },
    dur(secs) {
      if (secs == null || isNaN(secs) || secs < 0) return '—';
      const s = Math.round(secs);
      if (s < 60)   return s + 's';
      if (s < 3600) return Math.floor(s/60) + 'm ' + (s%60) + 's';
      const h = Math.floor(s / 3600);
      const m = Math.floor((s % 3600) / 60);
      return `${h}h ${m}m`;
    },
    hhmm(secs) {
      if (secs == null || isNaN(secs) || secs < 0) return '—';
      const s = Math.round(secs);
      const h = Math.floor(s / 3600);
      const m = Math.floor((s % 3600) / 60);
      return `${h}h ${String(m).padStart(2,'0')}m`;
    },
    time(iso) {
      if (!iso) return '—';
      try { return new Date(iso).toLocaleTimeString('en-ZA', { hour: '2-digit', minute: '2-digit', second: '2-digit', hour12: false }); }
      catch { return '—'; }
    },
    datetime(iso) {
      if (!iso) return '—';
      try { return new Date(iso).toLocaleString('en-ZA', { month: 'short', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false }); }
      catch { return '—'; }
    },
    rate(n, unit='') {
      if (n == null || isNaN(n)) return '—';
      return Number(n).toFixed(1) + (unit ? ' ' + unit : '');
    },
  };

  // ── Component builders ────────────────────────────────────────────────────

  function stateBadgeClass(state) {
    const s = (state || '').toLowerCase().replace(/[^a-z-]/g, '');
    const map = {
      running: 'running', stopped: 'stopped', held: 'held',
      fault: 'fault', estop: 'estop', buildback: 'build-back',
      interlock: 'interlock', unknown: 'offline', offline: 'offline',
    };
    return map[s] || 'offline';
  }

  function stateColour(state) {
    const s = (state || '').toLowerCase();
    if (s === 'running')                return 'var(--green)';
    if (s === 'stopped')                return 'var(--red)';
    if (s === 'held')                   return 'var(--amber)';
    if (s === 'fault' || s === 'estop') return 'var(--red)';
    if (s === 'build-back')             return 'var(--orange)';
    if (s === 'interlock')              return 'var(--purple)';
    return 'var(--gray)';
  }

  function kpiCard(label, value, colour, sub) {
    return `<div class="kpi-card">
      <div class="kpi-label">${label}</div>
      <div class="kpi-value" style="color:${colour}">${value}</div>
      ${sub ? `<div class="kpi-sub">${sub}</div>` : ''}
    </div>`;
  }

  function timeBar(label, secs, totalSecs, colour) {
    const pct = totalSecs > 0 ? Math.min(100, secs / totalSecs * 100) : 0;
    const h   = fmt.hhmm(secs);
    return `<div class="time-bar-row">
      <span class="time-bar-label">${label}</span>
      <div class="bar-track"><div class="bar-fill" style="width:${pct.toFixed(1)}%;background:${colour}"></div></div>
      <span class="time-bar-val">${h}</span>
      <span class="time-bar-pct">${pct.toFixed(0)}%</span>
    </div>`;
  }

  function pillState(state) {
    const cls = stateBadgeClass(state);
    const colMap = { running: 'green', stopped: 'red', held: 'amber', fault: 'red', estop: 'red', 'build-back': 'orange', interlock: 'purple', offline: '' };
    const col = colMap[cls] || '';
    return `<span class="pill ${col}">${state || '—'}</span>`;
  }

  function switchTab(name, btn) {
    const bar = btn.closest('.tab-bar');
    bar.querySelectorAll('.tab-btn').forEach(b => b.classList.remove('active'));
    btn.classList.add('active');
    const container = bar.nextElementSibling;
    container && container.querySelectorAll('.tab-panel').forEach(p => {
      p.classList.toggle('active', p.id === 'tab-' + name);
    });
  }

  // Expose switchTab on window so inline onclick handlers work.
  window.shellSwitchTab = switchTab;

  // ── Public API ────────────────────────────────────────────────────────────

  return { register, init, navigate, setDot, api, fmt, kpiCard, timeBar, pillState, stateColour, stateBadgeClass };

})();
