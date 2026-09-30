// HMPS Reports Page
// Handles two modes:
//   1. Historical: date picker → GET {hmpsDtHistoryBase}/api/reports/daily?date=YYYY-MM-DD  (HMPS Downtime Tracker, port 8085)
//   2. Current day: "Current Day" button → GET /api/v1/hmps/current  (local dashboard, live NATS data)

const HMPS_REPORTS_CURRENT_API = '/api/v1/hmps/current';

// Probe server DT endpoints in priority order (same list as hmps_analytics.js)
const HMPS_REPORTS_DT_ENDPOINTS = [
    'http://10.109.10.8:8085',
    `http://${window.location.hostname}:8085`,
    'http://10.109.10.197:8085'
];
let hmpsDtHistoryBase = HMPS_REPORTS_DT_ENDPOINTS[0];

(async function probeDtForReports() {
    for (const ep of HMPS_REPORTS_DT_ENDPOINTS) {
        try {
            const r = await fetch(`${ep}/api/health`, { method: 'GET', mode: 'cors' });
            if (r.ok) { hmpsDtHistoryBase = ep; return; }
        } catch (_) { /* try next */ }
    }
    console.warn('⚠️ HMPS DT unreachable — historical reports will be unavailable');
})();

// ─── Initialisation ───────────────────────────────────────────────────────────

document.addEventListener('DOMContentLoaded', () => {
    const dateInput     = document.getElementById('hmps-report-date');
    const loadBtn       = document.getElementById('hmps-generate-report');
    const currentBtn    = document.getElementById('hmps-current-day-report');
    const exportBtn     = document.getElementById('hmps-export-report');

    if (!dateInput || !loadBtn || !currentBtn) return;   // page not present

    // Default date to today
    dateInput.value = todayDateString();

    loadBtn.addEventListener('click', () => {
        const date = dateInput.value;
        if (!date) {
            hmpsReportsSetMeta('Please select a date.');
            return;
        }
        hmpsLoadHistoricalReport(date);
    });

    currentBtn.addEventListener('click', () => {
        hmpsLoadCurrentDayReport();
    });

    exportBtn.addEventListener('click', () => {
        // Export is planned for a future update — show a notice for now.
        alert('Export (CSV / Excel / PDF) will be available in a future update.');
    });
});

// Show the current-day report immediately when the page is navigated to
document.addEventListener('pageChanged', (e) => {
    if (e.detail && e.detail.page === 'hmps-reports') {
        hmpsLoadCurrentDayReport();
    }
});

// ─── Helpers ─────────────────────────────────────────────────────────────────

function todayDateString() {
    return new Intl.DateTimeFormat('en-CA', { timeZone: 'Africa/Johannesburg' }).format(new Date());
}

function hmpsReportsSetMeta(text) {
    const el = document.getElementById('hmps-report-meta');
    if (el) el.textContent = text;
}

function hmpsReportsSetTitle(text) {
    const el = document.getElementById('hmps-report-title');
    if (el) el.textContent = text;
}

function hmpsReportsSetContainer(html) {
    const el = document.getElementById('hmps-report-container');
    if (el) el.innerHTML = html;
}

function fmtSeconds(sec) {
    if (!sec || sec <= 0) return '0h 0m';
    const h = Math.floor(sec / 3600);
    const m = Math.floor((sec % 3600) / 60);
    return `${h}h ${m}m`;
}

function fmtPct(val) {
    if (val === null || val === undefined || isNaN(val)) return '—';
    return `${val.toFixed(1)}%`;
}

function fmtNum(val) {
    if (val === null || val === undefined) return '—';
    return Number(val).toLocaleString();
}

function fmtRate(val) {
    if (!val || val <= 0) return '—';
    return `${Number(val).toFixed(1)}`;
}

// ─── Historical report (Phase 2 backend) ────────────────────────────────────

async function hmpsLoadHistoricalReport(date) {
    hmpsReportsSetMeta('Loading…');
    try {
        const resp = await fetch(`${hmpsDtHistoryBase}/api/reports/daily?date=${date}`);
        if (resp.status === 404) {
            hmpsReportsSetMeta(`No historical record found for ${date}.`);
            hmpsReportsSetContainer(`<div class="report-placeholder"><p>No data stored for <strong>${date}</strong>.<br>
                Historical records are saved automatically at 07:00 each morning after the night shift ends.</p></div>`);
            hmpsReportsSetTitle('HMPS Production Report');
            return;
        }
        if (!resp.ok) {
            const err = await resp.json().catch(() => ({ error: resp.statusText }));
            hmpsReportsSetMeta(`Error: ${err.error || resp.statusText}`);
            return;
        }
        const report = await resp.json();
        hmpsRenderHistoricalReport(report);
    } catch (e) {
        hmpsReportsSetMeta(`Failed to load report: ${e.message}`);
    }
}

function hmpsRenderHistoricalReport(r) {
    hmpsReportsSetTitle(`HMPS Report — ${r.date}`);
    hmpsReportsSetMeta(`Snapshot recorded ${r.recorded_at} | Slot ${r.shift_day_index} | Recipe: ${r.recipe_name || '—'} | Source: ${r.snapshot_trigger}`);

    const ds = r.day_shift;
    const ns = r.night_shift;
    const tot = r.total;

    hmpsReportsSetContainer(hmpsReportTableHTML(ds, ns, tot, r.date, r.recipe_name));
}

// ─── Current-day report (Phase 1 – live data from /hmps/current) ────────────

async function hmpsLoadCurrentDayReport() {
    hmpsReportsSetMeta('Loading live data…');
    try {
        const resp = await fetch(HMPS_REPORTS_CURRENT_API);
        if (!resp.ok) {
            hmpsReportsSetMeta(`HMPS service unavailable (${resp.status}).`);
            return;
        }
        const cur = await resp.json();
        hmpsRenderCurrentDayReport(cur);
    } catch (e) {
        hmpsReportsSetMeta(`Failed to load current data: ${e.message}`);
    }
}

function hmpsRenderCurrentDayReport(cur) {
    const date    = todayDateString();
    const recipe  = cur.recipe_name || '—';
    const slotIdx = cur.hmps_shift_day || '—';

    hmpsReportsSetTitle(`HMPS Report — ${date} (Live)`);
    hmpsReportsSetMeta(`Live data · Slot ${slotIdx} · Recipe: ${recipe} · Shift: ${cur.hmps_current_shift_label || '—'} · Last update: ${new Date(cur.last_update).toLocaleTimeString()}`);

    const ds = {
        cases:              cur.day_shift_cases            || 0,
        pouch_infeed:       cur.day_shift_pouch_infeed     || 0,
        running_seconds:    cur.day_shift_running_seconds  || 0,
        idle_seconds:       cur.day_shift_idle_seconds     || 0,
        down_seconds:       cur.day_shift_down_seconds     || 0,
        rate_per_hour:      cur.day_shift_rate_per_hour    || 0,
        efficiency_percent: 0,
    };
    const ns = {
        cases:              cur.night_shift_cases           || 0,
        pouch_infeed:       cur.night_shift_pouch_infeed    || 0,
        running_seconds:    cur.night_shift_running_seconds || 0,
        idle_seconds:       cur.night_shift_idle_seconds    || 0,
        down_seconds:       cur.night_shift_down_seconds    || 0,
        rate_per_hour:      cur.night_shift_rate_per_hour   || 0,
        efficiency_percent: 0,
    };

    // Compute efficiency locally for the current-day view
    const dsTotal = ds.running_seconds + ds.idle_seconds + ds.down_seconds;
    if (dsTotal > 0) ds.efficiency_percent = (ds.running_seconds / dsTotal) * 100;

    const nsTotal = ns.running_seconds + ns.idle_seconds + ns.down_seconds;
    if (nsTotal > 0) ns.efficiency_percent = (ns.running_seconds / nsTotal) * 100;

    const totalRun = ds.running_seconds + ns.running_seconds;
    const totalAll = dsTotal + nsTotal;
    const tot = {
        cases:              ds.cases + ns.cases,
        pouch_infeed:       ds.pouch_infeed + ns.pouch_infeed,
        running_seconds:    totalRun,
        efficiency_percent: totalAll > 0 ? (totalRun / totalAll) * 100 : 0,
    };

    hmpsReportsSetContainer(hmpsReportTableHTML(ds, ns, tot, `${date} (live)`, recipe));
}

// ─── Shared table renderer ───────────────────────────────────────────────────

function hmpsReportTableHTML(ds, ns, tot, dateLabel, recipe) {
    return `
    <div class="report-section">
        <table class="report-table" style="width:100%; border-collapse:collapse;">
            <thead>
                <tr class="report-header-row">
                    <th class="report-th" style="text-align:left; padding:8px 12px;">Shift</th>
                    <th class="report-th" style="text-align:right; padding:8px 12px;">Cases</th>
                    <th class="report-th" style="text-align:right; padding:8px 12px;">Pouch Infeed</th>
                    <th class="report-th" style="text-align:right; padding:8px 12px;">Rate/hr</th>
                    <th class="report-th" style="text-align:right; padding:8px 12px;">Runtime</th>
                    <th class="report-th" style="text-align:right; padding:8px 12px;">Downtime</th>
                    <th class="report-th" style="text-align:right; padding:8px 12px;">Idle</th>
                    <th class="report-th" style="text-align:right; padding:8px 12px;">Efficiency</th>
                </tr>
            </thead>
            <tbody>
                <tr class="report-data-row">
                    <td style="padding:8px 12px; font-weight:600;">Day Shift<br><small style="font-weight:normal; color:#aaa;">07:00–19:00</small></td>
                    <td style="text-align:right; padding:8px 12px;">${fmtNum(ds.cases)}</td>
                    <td style="text-align:right; padding:8px 12px;">${fmtNum(ds.pouch_infeed)}</td>
                    <td style="text-align:right; padding:8px 12px;">${fmtRate(ds.rate_per_hour)}</td>
                    <td style="text-align:right; padding:8px 12px;">${fmtSeconds(ds.running_seconds)}</td>
                    <td style="text-align:right; padding:8px 12px;">${fmtSeconds(ds.down_seconds)}</td>
                    <td style="text-align:right; padding:8px 12px;">${fmtSeconds(ds.idle_seconds)}</td>
                    <td style="text-align:right; padding:8px 12px; font-weight:600;">${fmtPct(ds.efficiency_percent)}</td>
                </tr>
                <tr class="report-data-row">
                    <td style="padding:8px 12px; font-weight:600;">Night Shift<br><small style="font-weight:normal; color:#aaa;">19:00–07:00</small></td>
                    <td style="text-align:right; padding:8px 12px;">${fmtNum(ns.cases)}</td>
                    <td style="text-align:right; padding:8px 12px;">${fmtNum(ns.pouch_infeed)}</td>
                    <td style="text-align:right; padding:8px 12px;">${fmtRate(ns.rate_per_hour)}</td>
                    <td style="text-align:right; padding:8px 12px;">${fmtSeconds(ns.running_seconds)}</td>
                    <td style="text-align:right; padding:8px 12px;">${fmtSeconds(ns.down_seconds)}</td>
                    <td style="text-align:right; padding:8px 12px;">${fmtSeconds(ns.idle_seconds)}</td>
                    <td style="text-align:right; padding:8px 12px; font-weight:600;">${fmtPct(ns.efficiency_percent)}</td>
                </tr>
                <tr class="report-total-row" style="border-top:2px solid #555;">
                    <td style="padding:8px 12px; font-weight:700;">Full Day Total</td>
                    <td style="text-align:right; padding:8px 12px; font-weight:700;">${fmtNum(tot.cases)}</td>
                    <td style="text-align:right; padding:8px 12px; font-weight:700;">${fmtNum(tot.pouch_infeed)}</td>
                    <td style="text-align:right; padding:8px 12px;">—</td>
                    <td style="text-align:right; padding:8px 12px; font-weight:700;">${fmtSeconds(tot.running_seconds)}</td>
                    <td style="text-align:right; padding:8px 12px;">—</td>
                    <td style="text-align:right; padding:8px 12px;">—</td>
                    <td style="text-align:right; padding:8px 12px; font-weight:700;">${fmtPct(tot.efficiency_percent)}</td>
                </tr>
            </tbody>
        </table>
        <p style="margin-top:16px; font-size:0.82em; color:#888;">
            Export (CSV / Excel / PDF) is planned for a future update.
            Recipe: <strong>${recipe || '—'}</strong> &nbsp;|&nbsp; Production day: <strong>${dateLabel}</strong>
        </p>
    </div>`;
}
