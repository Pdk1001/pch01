// HMPS Production Analytics
// All data comes from the HMPS Downtime Tracker running on the production server.
// The server is permanently connected to the plant network and holds all historical data.
// The local dashboard has no plant data — do NOT use the local backend for HMPS reports.
//
//   Production KPIs:  GET {hmpsDtBaseUrl}/api/reports/daily?date=YYYY-MM-DD
//   7-day trend:      GET {hmpsDtBaseUrl}/api/reports/range?start=YYYY-MM-DD&end=YYYY-MM-DD
//   Downtime events:  GET {hmpsDtBaseUrl}/api/downtime/events?date=YYYY-MM-DD&limit=50

console.log('📉 hmps_production_charts.js loaded');

// All HMPS data endpoints — the HMPS Downtime Tracker on the server owns all of this data.
const HMPS_DT_ENDPOINTS = [
    'http://10.109.10.8:8085',
    `http://${window.location.hostname}:8085`,
    'http://10.109.10.197:8085'
];

let hmpsDtBaseUrl = HMPS_DT_ENDPOINTS[0];
let hmpsAnSelectedDate = '';
let hmpsAnCharts = {};
let hmpsAnInitialized = false;
let hmpsAnCurrentReport = null;
let hmpsAnCurrentEvents = [];

function setHmpsTrackerStatus(message, ok = true) {
    // Update analytics-page banner (visible on the analytics page)
    const el = document.getElementById('hmps-an-api-status');
    if (el) {
        el.textContent = message;
        el.style.color = ok ? '#34d399' : '#f87171';
    }
    // Also update the overview-page tracker status if it exists
    const el2 = document.getElementById('hmps-tracker-status');
    if (el2) el2.textContent = message;
}


// ─── Initialization ────────────────────────────────────────────────────────

function initHmpsAnalytics() {
    if (hmpsAnInitialized) {
        loadHmpsAnAllData();
        return;
    }
    console.log('🚀 Initializing HMPS Analytics...');
    initHmpsAnDatePicker();
    setupHmpsAnListeners();
    setHmpsTrackerStatus('Checking HMPS API endpoints...', true);
    probeDtEndpoint().then(() => loadHmpsAnAllData());
    hmpsAnInitialized = true;
}

window.initHmpsAnalytics = initHmpsAnalytics;

// Page-change event from dashboard.js
document.addEventListener('pageChanged', function (e) {
    if (e.detail && e.detail.page === 'hmps-analytics') {
        initHmpsAnalytics();
    }
});

// ─── Date picker ───────────────────────────────────────────────────────────

function initHmpsAnDatePicker() {
    const dp = document.getElementById('hmps-an-date-picker');
    if (!dp) return;

    // Production reports are finalized per completed production day, so default to yesterday.
    const todayJhb = hmpsAnYmdInTimezone(new Date(), 'Africa/Johannesburg');
    hmpsAnSelectedDate = hmpsAnShiftYmd(todayJhb, -1);
    dp.value = hmpsAnSelectedDate;
    dp.max = todayJhb;

    dp.min = hmpsAnShiftYmd(todayJhb, -30);
}

function setupHmpsAnListeners() {
    const dp = document.getElementById('hmps-an-date-picker');
    if (dp) {
        dp.addEventListener('change', function (e) {
            hmpsAnSelectedDate = e.target.value;
            loadHmpsAnAllData();
        });
    }

    const btn = document.getElementById('hmps-an-refresh-btn');
    if (btn) {
        btn.addEventListener('click', loadHmpsAnAllData);
    }
}

// ─── Downtime tracker probe ────────────────────────────────────────────────

async function probeDtEndpoint() {
    for (const ep of HMPS_DT_ENDPOINTS) {
        try {
            const r = await fetch(`${ep}/api/health`, { method: 'GET', mode: 'cors' });
            if (r.ok) {
                hmpsDtBaseUrl = ep;
                console.log('✅ HMPS DT API at:', hmpsDtBaseUrl);
                setHmpsTrackerStatus(`Connected to HMPS API at ${hmpsDtBaseUrl}`, true);
                return;
            }
        } catch (err) {
            console.log(`ℹ️ HMPS endpoint not reachable: ${ep} (${err.message || err})`);
        }
    }
    console.warn('⚠️ HMPS downtime tracker unreachable on all configured endpoints — downtime section will be empty');
    setHmpsTrackerStatus('HMPS API unreachable (check 10.109.10.8:8085)', false);
}

// ─── Load all data ─────────────────────────────────────────────────────────

async function loadHmpsAnAllData() {
    if (!hmpsAnSelectedDate) return;

    hmpsAnShowLoading();

    try {
        await Promise.all([
            loadHmpsAnProduction(),
            loadHmpsAnDowntime(),
            loadHmpsAnTrend()
        ]);
    } catch (err) {
        console.error('HMPS Analytics load error:', err);
    }

    hmpsAnHideLoading();
}

// ─── Production data ───────────────────────────────────────────────────────

async function loadHmpsAnProduction() {
    try {
        const url = `${hmpsDtBaseUrl}/api/reports/daily?date=${hmpsAnSelectedDate}`;
        console.log('[HMPS Analytics] Fetching production report:', url);
        const resp = await fetch(url);
        if (resp.status === 404) {
            hmpsAnClearProduction('No report found for ' + hmpsAnSelectedDate);
            setHmpsTrackerStatus(`No report on server for ${hmpsAnSelectedDate}`, false);
            return;
        }
        if (!resp.ok) throw new Error(`HTTP ${resp.status}`);

        const data = await resp.json();
        console.log('[HMPS Analytics] Got production data:', data);
        hmpsAnCurrentReport = data;
        updateHmpsAnSummaryCards(data);
        updateHmpsAnShiftCards(data);
        updateHmpsAnShiftCharts(data);
        updateHmpsAnShiftInsights();
        const ds = data.day_shift || {};
        const ns = data.night_shift || {};
        const totalCases = Number((data.total || {}).cases || 0);
        const noTime = Number(ds.running_seconds || 0) + Number(ns.running_seconds || 0) === 0;
        if (totalCases === 0 && noTime) {
            setHmpsTrackerStatus(`Report loaded for ${hmpsAnSelectedDate}, but snapshot is all-zero`, true);
        } else {
            setHmpsTrackerStatus(`✅ Report loaded from ${hmpsDtBaseUrl} for ${hmpsAnSelectedDate}`, true);
        }
    } catch (err) {
        console.error('HMPS production load error:', err);
        hmpsAnCurrentReport = null;
        updateHmpsAnShiftInsights();
        hmpsAnClearProduction('Failed to load — is 10.109.10.8:8085 reachable?');
        const msg = String(err && err.message ? err.message : err);
        if (/HTTP\s*\d+/i.test(msg) || /fetch|network|failed to fetch|timeout/i.test(msg)) {
            setHmpsTrackerStatus(`❌ Cannot reach HMPS server: ${msg}`, false);
        } else {
            setHmpsTrackerStatus(`❌ Analytics render error: ${msg}`, false);
        }
    }
}

function updateHmpsAnSummaryCards(data) {
    const total = data.total || {};
    const ds    = data.day_shift || {};
    const ns    = data.night_shift || {};

    setText('hmps-an-total-cases',  hmpsAnFmtNum(total.cases));
    setText('hmps-an-pouch-infeed', hmpsAnFmtNum(total.pouch_infeed));

    const effEl = document.getElementById('hmps-an-efficiency');
    if (effEl) {
        const eff = total.efficiency_percent || 0;
        effEl.textContent = eff.toFixed(1) + '%';
        effEl.className = 'card-value ' + hmpsAnQualityClass(eff);
    }

    const totalRunH = ((ds.running_seconds || 0) + (ns.running_seconds || 0)) / 3600;
    setText('hmps-an-runtime', totalRunH.toFixed(1) + 'h');
}

function updateHmpsAnShiftCards(data) {
    const ds = data.day_shift   || {};
    const ns = data.night_shift || {};

    // Day
    setText('hmps-an-day-cases',      hmpsAnFmtNum(ds.cases));
    setText('hmps-an-day-infeed',     hmpsAnFmtNum(ds.pouch_infeed));
    setText('hmps-an-day-runtime',    hmpsAnFmtHours(ds.running_seconds));
    setText('hmps-an-day-downtime',   hmpsAnFmtHours(ds.down_seconds));
    setText('hmps-an-day-efficiency', hmpsAnFmtPct(ds.efficiency_percent));
    setText('hmps-an-day-rate',       hmpsAnFmtNum(Math.round(ds.rate_per_hour || 0)));

    // Night
    setText('hmps-an-night-cases',      hmpsAnFmtNum(ns.cases));
    setText('hmps-an-night-infeed',     hmpsAnFmtNum(ns.pouch_infeed));
    setText('hmps-an-night-runtime',    hmpsAnFmtHours(ns.running_seconds));
    setText('hmps-an-night-downtime',   hmpsAnFmtHours(ns.down_seconds));
    setText('hmps-an-night-efficiency', hmpsAnFmtPct(ns.efficiency_percent));
    setText('hmps-an-night-rate',       hmpsAnFmtNum(Math.round(ns.rate_per_hour || 0)));
}

function updateHmpsAnShiftCharts(data) {
    const ds = data.day_shift   || {};
    const ns = data.night_shift || {};

    createHmpsAnBarChart('hmps-shift-bar-chart',
        'Cases by Shift',
        ['Day Shift ☀️', 'Night Shift 🌙'],
        [ds.cases || 0, ns.cases || 0],
        '#3b82f6'
    );

    createHmpsAnBarChart('hmps-efficiency-bar-chart',
        'Efficiency by Shift (%)',
        ['Day Shift ☀️', 'Night Shift 🌙'],
        [+(ds.efficiency_percent || 0).toFixed(1), +(ns.efficiency_percent || 0).toFixed(1)],
        '#10b981',
        '%'
    );
}

function hmpsAnClearProduction(msg) {
    ['hmps-an-total-cases', 'hmps-an-pouch-infeed', 'hmps-an-runtime',
     'hmps-an-day-cases', 'hmps-an-day-infeed', 'hmps-an-day-runtime',
     'hmps-an-day-downtime', 'hmps-an-day-efficiency', 'hmps-an-day-rate',
     'hmps-an-night-cases', 'hmps-an-night-infeed', 'hmps-an-night-runtime',
     'hmps-an-night-downtime', 'hmps-an-night-efficiency', 'hmps-an-night-rate'
    ].forEach(id => setText(id, '---'));
    setText('hmps-an-efficiency', '---%');
    setText('hmps-an-runtime', '--h');
    console.warn('HMPS production:', msg);
}

// ─── Downtime data ─────────────────────────────────────────────────────────

async function loadHmpsAnDowntime() {
    try {
        const resp = await fetch(`${hmpsDtBaseUrl}/api/downtime/events?date=${hmpsAnSelectedDate}&limit=50`);
        if (!resp.ok) {
            hmpsAnCurrentEvents = [];
            updateHmpsAnShiftInsights();
            updateHmpsAnDowntimeTable([]);
            updateHmpsAnDowntimeChart([]);
            return;
        }
        const data = await resp.json();
        const events = data.events || [];
        hmpsAnCurrentEvents = events;

        setText('hmps-an-events-badge',
            `${events.length} event${events.length !== 1 ? 's' : ''}`);

        updateHmpsAnShiftInsights();
        updateHmpsAnDowntimeTable(events);
        updateHmpsAnDowntimeChart(events);
        updateHmpsAnTopIssues(events);
    } catch (err) {
        console.error('HMPS downtime load error:', err);
        hmpsAnCurrentEvents = [];
        updateHmpsAnShiftInsights();
        updateHmpsAnDowntimeTable([]);
        updateHmpsAnDowntimeChart([]);
    }
}

function updateHmpsAnShiftInsights() {
    const body = document.getElementById('hmps-an-shift-insights-body');
    const note = document.getElementById('hmps-an-focus-note');
    if (!body) return;

    const data = hmpsAnCurrentReport;
    if (!data) {
        body.innerHTML = '<tr><td colspan="5" class="no-data">No production data loaded</td></tr>';
        if (note) note.textContent = 'Load data to view maintenance focus metrics';
        return;
    }

    const ds = data.day_shift || {};
    const ns = data.night_shift || {};
    const events = hmpsAnCurrentEvents || [];

    const day = {
        run: Number(ds.running_seconds || 0),
        down: Number(ds.down_seconds || 0),
        idle: Number(ds.idle_seconds || 0),
        eff: Number(ds.efficiency_percent || 0)
    };
    const night = {
        run: Number(ns.running_seconds || 0),
        down: Number(ns.down_seconds || 0),
        idle: Number(ns.idle_seconds || 0),
        eff: Number(ns.efficiency_percent || 0)
    };
    const total = {
        run: day.run + night.run,
        down: day.down + night.down,
        idle: day.idle + night.idle,
        eff: Number((data.total || {}).efficiency_percent || 0)
    };

    const totalsByShift = {
        day: day.run + day.down + day.idle,
        night: night.run + night.down + night.idle,
        total: total.run + total.down + total.idle
    };

    const availDay = hmpsAnRatioPct(day.run, day.run + day.down);
    const availNight = hmpsAnRatioPct(night.run, night.run + night.down);
    const availTotal = hmpsAnRatioPct(total.run, total.run + total.down);

    const downShareDay = hmpsAnRatioPct(day.down, totalsByShift.day);
    const downShareNight = hmpsAnRatioPct(night.down, totalsByShift.night);
    const downShareTotal = hmpsAnRatioPct(total.down, totalsByShift.total);

    const dayEvents = events.filter(e => String(e.shift_type || '').toLowerCase().includes('day'));
    const nightEvents = events.filter(e => String(e.shift_type || '').toLowerCase().includes('night'));
    const dayEventSeconds = dayEvents.reduce((s, e) => s + Number(e.duration_seconds || 0), 0);
    const nightEventSeconds = nightEvents.reduce((s, e) => s + Number(e.duration_seconds || 0), 0);
    const totalEventSeconds = dayEventSeconds + nightEventSeconds;

    const rows = [
        {
            metric: 'Runtime',
            dayVal: hmpsAnFmtHM(day.run),
            nightVal: hmpsAnFmtHM(night.run),
            totalVal: hmpsAnFmtHM(total.run),
            focus: 'Raise this by reducing changeover and repeat faults'
        },
        {
            metric: 'Downtime',
            dayVal: hmpsAnFmtHM(day.down),
            nightVal: hmpsAnFmtHM(night.down),
            totalVal: hmpsAnFmtHM(total.down),
            focus: 'Primary maintenance loss bucket'
        },
        {
            metric: 'Idle Time',
            dayVal: hmpsAnFmtHM(day.idle),
            nightVal: hmpsAnFmtHM(night.idle),
            totalVal: hmpsAnFmtHM(total.idle),
            focus: 'Check starvation, blocked flow, operator waits'
        },
        {
            metric: 'Availability (Run / (Run + Down))',
            dayVal: hmpsAnFmtPct(availDay),
            nightVal: hmpsAnFmtPct(availNight),
            totalVal: hmpsAnFmtPct(availTotal),
            focus: 'Tracks impact of stoppages independent of idle'
        },
        {
            metric: 'Efficiency (Run / Total Shift)',
            dayVal: hmpsAnFmtPct(day.eff),
            nightVal: hmpsAnFmtPct(night.eff),
            totalVal: hmpsAnFmtPct(total.eff),
            focus: 'Lower value means either down or idle needs attention'
        },
        {
            metric: 'Downtime Share of Shift',
            dayVal: hmpsAnFmtPct(downShareDay),
            nightVal: hmpsAnFmtPct(downShareNight),
            totalVal: hmpsAnFmtPct(downShareTotal),
            focus: 'Prioritize shift with highest downtime share'
        },
        {
            metric: 'Average Stoppage Duration',
            dayVal: hmpsAnFmtHM(dayEvents.length > 0 ? dayEventSeconds / dayEvents.length : 0),
            nightVal: hmpsAnFmtHM(nightEvents.length > 0 ? nightEventSeconds / nightEvents.length : 0),
            totalVal: hmpsAnFmtHM(events.length > 0 ? totalEventSeconds / events.length : 0),
            focus: 'Long events suggest deeper technical faults'
        },
        {
            metric: 'Stoppage Count',
            dayVal: hmpsAnFmtNum(dayEvents.length),
            nightVal: hmpsAnFmtNum(nightEvents.length),
            totalVal: hmpsAnFmtNum(events.length),
            focus: 'High count points to repetitive nuisance trips'
        }
    ];

    body.innerHTML = rows.map(r => `
        <tr>
            <td>${escapeHtml(r.metric)}</td>
            <td>${escapeHtml(r.dayVal)}</td>
            <td>${escapeHtml(r.nightVal)}</td>
            <td>${escapeHtml(r.totalVal)}</td>
            <td>${escapeHtml(r.focus)}</td>
        </tr>
    `).join('');

    if (note) {
        const dayLoss = downShareDay;
        const nightLoss = downShareNight;
        const worstShift = dayLoss >= nightLoss ? 'Day Shift' : 'Night Shift';
        const worstLoss = Math.max(dayLoss, nightLoss);
        note.textContent = `Focus now: ${worstShift} downtime share ${worstLoss.toFixed(1)}%`;
    }
}

function hmpsAnRatioPct(numerator, denominator) {
    if (!denominator || denominator <= 0) return 0;
    return (Number(numerator || 0) / Number(denominator)) * 100;
}

function updateHmpsAnDowntimeTable(events) {
    const tbody = document.getElementById('hmps-an-events-tbody');
    if (!tbody) return;

    if (events.length === 0) {
        tbody.innerHTML = '<tr><td colspan="7" class="no-data">No downtime events for this date</td></tr>';
        return;
    }

    tbody.innerHTML = events.map(ev => {
        const equipment = ev.equipment_name || 'Unknown';
        const start     = hmpsAnFmtTime(ev.stoppage_start_time);
        const duration  = hmpsAnFmtDuration(ev.duration_seconds);
        const shift     = ev.shift_type || '-';
        const category  = ev.reason_category || '<em>Untracked</em>';
        const reason    = ev.reason_detail   || '-';
        const status    = ev.acknowledged ? 'acknowledged' : (ev.status || 'open');

        return `<tr>
            <td><span class="equipment-tag">${escapeHtml(equipment)}</span></td>
            <td>${start}</td>
            <td>${duration}</td>
            <td>${escapeHtml(shift)}</td>
            <td>${category}</td>
            <td>${escapeHtml(reason)}</td>
            <td><span class="status-badge ${status}">${status.toUpperCase()}</span></td>
        </tr>`;
    }).join('');
}

function updateHmpsAnDowntimeChart(events) {
    // Aggregate duration_seconds by reason_category
    const byCategory = {};
    for (const ev of events) {
        const cat = ev.reason_category || 'Untracked';
        const sec = ev.duration_seconds || 0;
        byCategory[cat] = (byCategory[cat] || 0) + sec;
    }

    const labels = Object.keys(byCategory);
    const values = labels.map(k => +(byCategory[k] / 3600).toFixed(2)); // convert to hours

    if (labels.length === 0) return;

    createHmpsAnDoughnutChart('hmps-downtime-cat-chart', 'Downtime by Category (hours)', labels, values);
}

function updateHmpsAnTopIssues(events) {
    const container = document.getElementById('hmps-an-issues-list');
    if (!container) return;

    if (events.length === 0) {
        container.innerHTML = '<p class="no-data">No downtime events recorded</p>';
        return;
    }

    // Aggregate by reason_detail
    const byReason = {};
    for (const ev of events) {
        const key = (ev.reason_detail || 'Unknown') + '||' + (ev.reason_category || 'Untracked');
        if (!byReason[key]) byReason[key] = { detail: ev.reason_detail || 'Unknown', category: ev.reason_category || 'Untracked', count: 0, seconds: 0 };
        byReason[key].count++;
        byReason[key].seconds += (ev.duration_seconds || 0);
    }

    const sorted = Object.values(byReason).sort((a, b) => b.seconds - a.seconds);
    const classes = ['', 'warning', 'info', 'info', 'info'];

    container.innerHTML = sorted.slice(0, 5).map((issue, i) => `
        <div class="issue-item ${classes[i] || 'info'}">
            <div class="issue-header">
                <span class="issue-title">${escapeHtml(issue.detail)}</span>
                <span class="issue-count">${issue.count}x</span>
            </div>
            <div class="issue-stats">
                <span>⏱️ ${hmpsAnFmtHours(issue.seconds)}</span>
                <span>📊 ${escapeHtml(issue.category)}</span>
            </div>
        </div>
    `).join('');
}

// ─── 7-day trend ───────────────────────────────────────────────────────────

async function loadHmpsAnTrend() {
    try {
        const end = hmpsAnSelectedDate;
        const start = hmpsAnShiftYmd(hmpsAnSelectedDate, -6);

        const url = `${hmpsDtBaseUrl}/api/reports/range?start=${start}&end=${end}`;
        console.log('[HMPS Analytics] Fetching trend data:', url);
        const resp = await fetch(url);
        if (!resp.ok) { console.warn('HMPS trend: no range data, status:', resp.status); return; }

        const data = await resp.json();
        updateHmpsAnWeeklyChart(data.reports || []);
    } catch (err) {
        console.error('HMPS trend load error:', err);
    }
}

function updateHmpsAnWeeklyChart(reports) {
    if (reports.length === 0) return;

    const meaningful = reports.filter(r => {
        const total = r.total || {};
        const cases = Number(total.cases || 0);
        const run = Number(total.running_seconds || 0);
        const infeed = Number(total.pouch_infeed || 0);
        return cases > 0 || run > 0 || infeed > 0;
    });

    const source = meaningful.length > 0 ? meaningful : reports;

    const labels      = source.map(r => hmpsAnFmtDate(r.date));
    const casesData   = source.map(r => (r.total && r.total.cases) || 0);
    const effData     = source.map(r => +((r.total && r.total.efficiency_percent) || 0).toFixed(1));

    createHmpsAnLineChart('hmps-weekly-trend-chart', '7-Day Production Trend', labels, [
        { label: 'Cases Packed', data: casesData, yAxisID: 'y' },
        { label: 'Efficiency %', data: effData,   yAxisID: 'y1' }
    ]);
}

// ─── Chart helpers ─────────────────────────────────────────────────────────

function createHmpsAnBarChart(canvasId, title, labels, data, color, suffix = '') {
    const ctx = document.getElementById(canvasId);
    if (!ctx) return;
    if (hmpsAnCharts[canvasId]) { hmpsAnCharts[canvasId].destroy(); }

    hmpsAnCharts[canvasId] = new Chart(ctx, {
        type: 'bar',
        data: {
            labels,
            datasets: [{ label: title, data, backgroundColor: color, borderRadius: 8, borderSkipped: false }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: {
                legend: { display: false },
                title: { display: true, text: title, font: { size: 15, weight: 'bold' } },
                tooltip: { callbacks: { label: ctx => hmpsAnFmtNum(ctx.parsed.y) + suffix } }
            },
            scales: {
                y: { beginAtZero: true, ticks: { callback: v => hmpsAnFmtNum(v) + suffix } }
            }
        }
    });
}

function createHmpsAnDoughnutChart(canvasId, title, labels, data) {
    const ctx = document.getElementById(canvasId);
    if (!ctx) return;
    if (hmpsAnCharts[canvasId]) { hmpsAnCharts[canvasId].destroy(); }

    const colors = ['#ef4444', '#f59e0b', '#10b981', '#3b82f6', '#8b5cf6', '#ec4899', '#06b6d4', '#84cc16'];

    hmpsAnCharts[canvasId] = new Chart(ctx, {
        type: 'doughnut',
        data: {
            labels,
            datasets: [{ data, backgroundColor: colors.slice(0, labels.length), borderWidth: 0 }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            cutout: '62%',
            radius: '88%',
            plugins: {
                legend: { position: 'bottom' },
                title: { display: true, text: title, font: { size: 15, weight: 'bold' } },
                tooltip: {
                    callbacks: {
                        label: ctx => {
                            const total = ctx.dataset.data.reduce((a, b) => a + b, 0);
                            const pct   = ((ctx.parsed / total) * 100).toFixed(1);
                            return `${ctx.label}: ${ctx.parsed.toFixed(2)}h (${pct}%)`;
                        }
                    }
                }
            }
        }
    });
}

function createHmpsAnLineChart(canvasId, title, labels, datasets) {
    const ctx = document.getElementById(canvasId);
    if (!ctx) return;
    if (hmpsAnCharts[canvasId]) { hmpsAnCharts[canvasId].destroy(); }

    const colors = ['#3b82f6', '#10b981', '#ec4899'];
    const chartDatasets = datasets.map((ds, i) => ({
        label: ds.label,
        data: ds.data,
        borderColor: colors[i],
        backgroundColor: colors[i] + '20',
        tension: 0.3,
        fill: false,
        yAxisID: ds.yAxisID || 'y'
    }));

    hmpsAnCharts[canvasId] = new Chart(ctx, {
        type: 'line',
        data: { labels, datasets: chartDatasets },
        options: {
            responsive: true,
            maintainAspectRatio: true,
            interaction: { mode: 'index', intersect: false },
            plugins: {
                title: { display: true, text: title, font: { size: 15, weight: 'bold' } },
                legend: { position: 'top' }
            },
            scales: {
                y: {
                    type: 'linear', display: true, position: 'left', beginAtZero: true,
                    ticks: { callback: v => hmpsAnFmtNum(v) }
                },
                y1: {
                    type: 'linear', display: true, position: 'right', beginAtZero: true, max: 100,
                    grid: { drawOnChartArea: false },
                    ticks: { callback: v => v + '%' }
                }
            }
        }
    });
}

// ─── Formatting helpers ────────────────────────────────────────────────────

function hmpsAnFmtNum(n) {
    if (n === null || n === undefined) return '---';
    return Number(n).toLocaleString('en-US');
}

function hmpsAnFmtPct(n) {
    if (n === null || n === undefined) return '---%';
    return Number(n).toFixed(1) + '%';
}

function hmpsAnFmtHours(seconds) {
    if (seconds === null || seconds === undefined) return '--h';
    return (seconds / 3600).toFixed(1) + 'h';
}

function hmpsAnFmtHM(seconds) {
    const total = Number(seconds || 0);
    if (!Number.isFinite(total) || total <= 0) return '0.0h';
    return (total / 3600).toFixed(1) + 'h';
}

function hmpsAnFmtDate(dateStr) {
    const d = new Date(dateStr);
    return d.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
}

function hmpsAnYmdInTimezone(date, timeZone) {
    const parts = new Intl.DateTimeFormat('en-US', {
        timeZone,
        year: 'numeric',
        month: '2-digit',
        day: '2-digit'
    }).formatToParts(date);

    const year = parts.find(p => p.type === 'year')?.value;
    const month = parts.find(p => p.type === 'month')?.value;
    const day = parts.find(p => p.type === 'day')?.value;

    return `${year}-${month}-${day}`;
}

function hmpsAnShiftYmd(ymd, deltaDays) {
    const [y, m, d] = String(ymd).split('-').map(Number);
    const dt = new Date(Date.UTC(y, (m || 1) - 1, d || 1, 12, 0, 0));
    dt.setUTCDate(dt.getUTCDate() + deltaDays);

    const yyyy = dt.getUTCFullYear();
    const mm = String(dt.getUTCMonth() + 1).padStart(2, '0');
    const dd = String(dt.getUTCDate()).padStart(2, '0');
    return `${yyyy}-${mm}-${dd}`;
}

function hmpsAnFmtTime(ts) {
    if (!ts) return '-';
    const d = new Date(ts);
    return d.toLocaleTimeString('en-US', { timeZone: 'Africa/Johannesburg', hour: '2-digit', minute: '2-digit', hour12: false });
}

function hmpsAnFmtDuration(seconds) {
    if (!seconds) return '-';
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    return h > 0 ? `${h}h ${m}m` : `${m}m`;
}

function hmpsAnQualityClass(eff) {
    if (eff >= 75) return 'quality-excellent';
    if (eff >= 60) return 'quality-good';
    if (eff >= 45) return 'quality-fair';
    return 'quality-poor';
}

function escapeHtml(str) {
    if (!str) return '';
    return String(str)
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;');
}

function setText(id, val) {
    const el = document.getElementById(id);
    if (el) el.textContent = val;
}

// ─── Loading state ─────────────────────────────────────────────────────────

function hmpsAnShowLoading() {
    document.querySelectorAll('#hmps-analytics-page .card-value').forEach(el => el.classList.add('loading'));
}

function hmpsAnHideLoading() {
    document.querySelectorAll('#hmps-analytics-page .card-value').forEach(el => el.classList.remove('loading'));
}
