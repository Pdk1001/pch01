console.log('HMPS Technical module loaded');

const HMPS_TECH_ENDPOINTS = [
    'http://10.109.10.8:8085',
    `http://${window.location.hostname}:8085`,
    'http://10.109.10.197:8085'
];

let hmpsTechBaseUrl = HMPS_TECH_ENDPOINTS[0];
let hmpsTechSelectedDate = '';
let hmpsTechInitialized = false;
let hmpsTechCharts = {};

function initHmpsTechnical() {
    if (hmpsTechInitialized) {
        loadHmpsTechnicalData();
        return;
    }

    initHmpsTechDatePicker();
    setupHmpsTechListeners();
    setHmpsTechStatus('Checking HMPS API endpoints...', true);
    probeHmpsTechEndpoint().then(() => loadHmpsTechnicalData());
    hmpsTechInitialized = true;
}

window.initHmpsTechnical = initHmpsTechnical;

document.addEventListener('pageChanged', (e) => {
    if (e.detail && e.detail.page === 'hmps-technical') {
        initHmpsTechnical();
    }
});

function setHmpsTechStatus(message, ok = true) {
    const el = document.getElementById('hmps-tech-status');
    if (!el) return;
    el.textContent = message;
    el.style.color = ok ? '#34d399' : '#f87171';
}

function initHmpsTechDatePicker() {
    const dp = document.getElementById('hmps-tech-date-picker');
    if (!dp) return;

    const todayJhb = hmpsTechYmdInTimezone(new Date(), 'Africa/Johannesburg');
    hmpsTechSelectedDate = hmpsTechShiftYmd(todayJhb, -1);

    dp.value = hmpsTechSelectedDate;
    dp.max = todayJhb;
    dp.min = hmpsTechShiftYmd(todayJhb, -30);
}

function setupHmpsTechListeners() {
    const dp = document.getElementById('hmps-tech-date-picker');
    if (dp) {
        dp.addEventListener('change', (e) => {
            hmpsTechSelectedDate = e.target.value;
            loadHmpsTechnicalData();
        });
    }

    const btn = document.getElementById('hmps-tech-refresh-btn');
    if (btn) {
        btn.addEventListener('click', loadHmpsTechnicalData);
    }
}

async function probeHmpsTechEndpoint() {
    for (const ep of HMPS_TECH_ENDPOINTS) {
        try {
            const r = await fetch(`${ep}/api/health`, { method: 'GET', mode: 'cors' });
            if (r.ok) {
                hmpsTechBaseUrl = ep;
                return;
            }
        } catch (err) {
            console.log(`HMPS technical endpoint unreachable: ${ep}`);
        }
    }
}

async function loadHmpsTechnicalData() {
    if (!hmpsTechSelectedDate) return;

    try {
        const [report, events] = await Promise.all([
            fetchHmpsTechReport(hmpsTechSelectedDate),
            fetchHmpsTechEvents(hmpsTechSelectedDate)
        ]);

        renderHmpsTech(report, events);
        setHmpsTechStatus(`Technical metrics loaded for ${hmpsTechSelectedDate}`, true);
    } catch (err) {
        clearHmpsTechnicalView();
        setHmpsTechStatus(`Technical data load failed: ${err.message || err}`, false);
    }
}

async function fetchHmpsTechReport(date) {
    const resp = await fetch(`${hmpsTechBaseUrl}/api/reports/daily?date=${date}`);
    if (resp.status === 404) {
        return null;
    }
    if (!resp.ok) {
        throw new Error(`Report HTTP ${resp.status}`);
    }
    return await resp.json();
}

async function fetchHmpsTechEvents(date) {
    const resp = await fetch(`${hmpsTechBaseUrl}/api/downtime/events?date=${date}&limit=500`);
    if (!resp.ok) {
        return [];
    }
    const payload = await resp.json();
    return payload.events || [];
}

function renderHmpsTech(report, events) {
    const ds = report?.day_shift || {};
    const ns = report?.night_shift || {};

    const day = {
        run: Number(ds.running_seconds || 0),
        down: Number(ds.down_seconds || 0),
        idle: Number(ds.idle_seconds || 0)
    };

    const night = {
        run: Number(ns.running_seconds || 0),
        down: Number(ns.down_seconds || 0),
        idle: Number(ns.idle_seconds || 0)
    };

    const totals = {
        run: day.run + night.run,
        down: day.down + night.down,
        idle: day.idle + night.idle
    };

    const grouped = groupEvents(events);

    const mtbf = computeMTBFSeconds(totals.run, events.length);
    const mttr = computeMTTRSeconds(totals.down, events.length);
    const availability = ratioPct(totals.run, totals.run + totals.down);
    const eventRate = (totals.run > 0) ? (events.length / (totals.run / 3600)) : 0;

    setText('hmps-tech-mtbf', formatHHMMSS(mtbf));
    setText('hmps-tech-mttr', formatHHMMSS(mttr));
    setText('hmps-tech-event-rate', `${eventRate.toFixed(2)}`);
    setText('hmps-tech-availability', formatPct(availability));

    renderFocusBadge(day, night, events);
    renderShiftDiagnostics(day, night, grouped.byShift);
    renderReasonTable(grouped.byReason);
    renderReasonChart(grouped.byReason);
    renderCategoryChart(grouped.byCategory);
}

function renderFocusBadge(day, night, events) {
    const dayTotal = day.run + day.down + day.idle;
    const nightTotal = night.run + night.down + night.idle;
    const dayDownShare = ratioPct(day.down, dayTotal);
    const nightDownShare = ratioPct(night.down, nightTotal);

    let focus = 'No critical technical focus identified';
    if (events.length > 0) {
        if (dayDownShare >= nightDownShare) {
            focus = `Focus Day Shift losses (${dayDownShare.toFixed(1)}% downtime share)`;
        } else {
            focus = `Focus Night Shift losses (${nightDownShare.toFixed(1)}% downtime share)`;
        }
    }
    setText('hmps-tech-focus', focus);
}

function renderShiftDiagnostics(day, night, byShift) {
    const body = document.getElementById('hmps-tech-shift-body');
    if (!body) return;

    const dayCount = byShift.day.count;
    const nightCount = byShift.night.count;
    const totalCount = dayCount + nightCount;

    const rows = [
        buildShiftRow('Day Shift', day, dayCount),
        buildShiftRow('Night Shift', night, nightCount),
        buildShiftRow('Total',
            {
                run: day.run + night.run,
                down: day.down + night.down,
                idle: day.idle + night.idle
            },
            totalCount
        )
    ];

    body.innerHTML = rows.map((r) => `
        <tr>
            <td>${escapeHtml(r.shift)}</td>
            <td>${escapeHtml(r.runtime)}</td>
            <td>${escapeHtml(r.downtime)}</td>
            <td>${escapeHtml(r.idle)}</td>
            <td>${escapeHtml(r.availability)}</td>
            <td>${escapeHtml(r.mtbf)}</td>
            <td>${escapeHtml(r.mttr)}</td>
            <td>${escapeHtml(r.count)}</td>
            <td>${escapeHtml(r.focus)}</td>
        </tr>
    `).join('');
}

function buildShiftRow(label, s, count) {
    const total = s.run + s.down + s.idle;
    const availability = ratioPct(s.run, s.run + s.down);
    const mtbf = computeMTBFSeconds(s.run, count);
    const mttr = computeMTTRSeconds(s.down, count);

    let focus = 'Stable';
    if (total > 0) {
        const downShare = ratioPct(s.down, total);
        const idleShare = ratioPct(s.idle, total);
        if (downShare >= 12) focus = 'High downtime - prioritize root cause elimination';
        else if (idleShare >= 18) focus = 'High idle - review material flow and support response';
        else focus = 'Maintain current controls and monitor repeat faults';
    }

    return {
        shift: label,
        runtime: formatHours(s.run),
        downtime: formatHours(s.down),
        idle: formatHours(s.idle),
        availability: formatPct(availability),
        mtbf: formatHHMMSS(mtbf),
        mttr: formatHHMMSS(mttr),
        count: String(count),
        focus
    };
}

function renderReasonTable(byReason) {
    const body = document.getElementById('hmps-tech-reason-body');
    if (!body) return;

    const entries = Object.values(byReason)
        .sort((a, b) => b.seconds - a.seconds)
        .slice(0, 12);

    if (entries.length === 0) {
        body.innerHTML = '<tr><td colspan="6" class="no-data">No technical event data for selected date</td></tr>';
        return;
    }

    body.innerHTML = entries.map((e) => {
        const avg = e.count > 0 ? e.seconds / e.count : 0;
        return `
            <tr>
                <td>${escapeHtml(e.reason)}</td>
                <td>${escapeHtml(e.category)}</td>
                <td>${e.count}</td>
                <td>${escapeHtml(formatHHMMSS(e.seconds))}</td>
                <td>${escapeHtml(formatHHMMSS(avg))}</td>
                <td>${e.dayCount}/${e.nightCount}</td>
            </tr>
        `;
    }).join('');
}

function renderReasonChart(byReason) {
    const entries = Object.values(byReason)
        .sort((a, b) => b.seconds - a.seconds)
        .slice(0, 8);

    const labels = entries.map((e) => truncateLabel(e.reason, 28));
    const data = entries.map((e) => +(e.seconds / 3600).toFixed(2));

    createOrUpdateChart('hmps-tech-reason-chart', {
        type: 'bar',
        data: {
            labels,
            datasets: [{
                label: 'Downtime (hours)',
                data,
                backgroundColor: '#3b82f6'
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: {
                legend: { display: false },
                title: { display: true, text: 'Top Downtime Reasons (hours)' }
            },
            scales: {
                y: {
                    beginAtZero: true
                }
            }
        }
    });
}

function renderCategoryChart(byCategory) {
    const entries = Object.entries(byCategory)
        .sort((a, b) => b[1] - a[1]);

    const labels = entries.map(([k]) => k);
    const data = entries.map(([, v]) => +(v / 3600).toFixed(2));

    createOrUpdateChart('hmps-tech-category-chart', {
        type: 'doughnut',
        data: {
            labels,
            datasets: [{
                data,
                backgroundColor: ['#ef4444', '#f59e0b', '#10b981', '#3b82f6', '#a855f7', '#14b8a6']
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: {
                legend: { position: 'bottom' },
                title: { display: true, text: 'Downtime by Category (hours)' }
            }
        }
    });
}

function createOrUpdateChart(canvasId, config) {
    const canvas = document.getElementById(canvasId);
    if (!canvas) return;

    if (hmpsTechCharts[canvasId]) {
        hmpsTechCharts[canvasId].destroy();
    }
    hmpsTechCharts[canvasId] = new Chart(canvas, config);
}

function groupEvents(events) {
    const byCategory = {};
    const byReason = {};
    const byShift = {
        day: { count: 0, seconds: 0 },
        night: { count: 0, seconds: 0 }
    };

    for (const ev of events) {
        const seconds = Number(ev.duration_seconds || 0);
        const category = ev.reason_category || 'Unknown';
        const reason = ev.reason_detail || 'Unknown Stop';
        const shiftText = String(ev.shift_type || '').toLowerCase();
        const shiftKey = shiftText.includes('day') ? 'day' : 'night';

        byCategory[category] = (byCategory[category] || 0) + seconds;

        const key = `${category}||${reason}`;
        if (!byReason[key]) {
            byReason[key] = {
                category,
                reason,
                count: 0,
                seconds: 0,
                dayCount: 0,
                nightCount: 0
            };
        }
        byReason[key].count += 1;
        byReason[key].seconds += seconds;
        if (shiftKey === 'day') byReason[key].dayCount += 1;
        else byReason[key].nightCount += 1;

        byShift[shiftKey].count += 1;
        byShift[shiftKey].seconds += seconds;
    }

    return { byCategory, byReason, byShift };
}

function computeMTBFSeconds(runSeconds, eventCount) {
    if (!eventCount || eventCount <= 0) return 0;
    return Number(runSeconds || 0) / eventCount;
}

function computeMTTRSeconds(downSeconds, eventCount) {
    if (!eventCount || eventCount <= 0) return 0;
    return Number(downSeconds || 0) / eventCount;
}

function ratioPct(num, den) {
    const d = Number(den || 0);
    if (d <= 0) return 0;
    return (Number(num || 0) / d) * 100;
}

function formatHours(seconds) {
    const n = Number(seconds || 0);
    if (!Number.isFinite(n) || n <= 0) return '0.0h';
    return `${(n / 3600).toFixed(1)}h`;
}

function formatHHMMSS(seconds) {
    const n = Math.round(Number(seconds || 0));
    if (!Number.isFinite(n) || n <= 0) return '0h 0m 0s';
    const h = Math.floor(n / 3600);
    const m = Math.floor((n % 3600) / 60);
    const s = n % 60;
    return `${h}h ${m}m ${s}s`;
}

function formatPct(v) {
    return `${Number(v || 0).toFixed(1)}%`;
}

function truncateLabel(s, n) {
    const t = String(s || 'Unknown');
    return t.length > n ? `${t.slice(0, n - 1)}...` : t;
}

function hmpsTechYmdInTimezone(date, timeZone) {
    const parts = new Intl.DateTimeFormat('en-US', {
        timeZone,
        year: 'numeric',
        month: '2-digit',
        day: '2-digit'
    }).formatToParts(date);

    const year = parts.find((p) => p.type === 'year')?.value;
    const month = parts.find((p) => p.type === 'month')?.value;
    const day = parts.find((p) => p.type === 'day')?.value;
    return `${year}-${month}-${day}`;
}

function hmpsTechShiftYmd(ymd, deltaDays) {
    const [y, m, d] = String(ymd).split('-').map(Number);
    const dt = new Date(Date.UTC(y, (m || 1) - 1, d || 1, 12, 0, 0));
    dt.setUTCDate(dt.getUTCDate() + deltaDays);

    const yyyy = dt.getUTCFullYear();
    const mm = String(dt.getUTCMonth() + 1).padStart(2, '0');
    const dd = String(dt.getUTCDate()).padStart(2, '0');
    return `${yyyy}-${mm}-${dd}`;
}

function clearHmpsTechnicalView() {
    setText('hmps-tech-mtbf', '--');
    setText('hmps-tech-mttr', '--');
    setText('hmps-tech-event-rate', '--');
    setText('hmps-tech-availability', '--');

    const body1 = document.getElementById('hmps-tech-shift-body');
    if (body1) body1.innerHTML = '<tr><td colspan="9" class="no-data">No technical data loaded</td></tr>';

    const body2 = document.getElementById('hmps-tech-reason-body');
    if (body2) body2.innerHTML = '<tr><td colspan="6" class="no-data">No technical data loaded</td></tr>';
}

function setText(id, val) {
    const el = document.getElementById(id);
    if (el) el.textContent = val;
}

function escapeHtml(str) {
    if (!str) return '';
    return String(str)
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;');
}
