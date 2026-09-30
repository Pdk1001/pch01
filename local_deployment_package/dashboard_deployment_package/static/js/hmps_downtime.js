/**
 * HMPS Downtime Tracking Module
 * Read-only view — reasons are assigned automatically by the HMPS auto-reason engine.
 * Calls the downtime_tracker instance running in hmps_auto_reason mode on port 8085.
 */

const HMPS_API_BASE = 'http://10.109.10.8:8085/api/downtime';

let hmpsRefreshInterval = null;

function getHMPSTimeShiftContext(referenceDate = new Date()) {
    const date = new Date(referenceDate);
    if (Number.isNaN(date.getTime())) {
        return {
            shiftName: 'Current Shift',
            windowText: '07:00-19:00'
        };
    }

    const timeParts = new Intl.DateTimeFormat('en-GB', {
        timeZone: 'Africa/Johannesburg', hour: '2-digit', minute: '2-digit', hour12: false
    }).formatToParts(date);
    const tp = {};
    timeParts.forEach(({ type, value }) => tp[type] = value);
    const minutes = parseInt(tp.hour, 10) * 60 + parseInt(tp.minute, 10);
    const isDayShift = minutes >= 7 * 60 && minutes < 19 * 60;
    return {
        shiftName: isDayShift ? 'Day Shift' : 'Night Shift',
        windowText: isDayShift ? '07:00-19:00' : '19:00-07:00'
    };
}

// Initialize event listeners once the DOM is ready
document.addEventListener('DOMContentLoaded', function () {
    document.getElementById('hmps-refresh-active')?.addEventListener('click', loadHMPSActiveStoppages);
    document.getElementById('hmps-refresh-history')?.addEventListener('click', loadHMPSRecentHistory);
    document.getElementById('hmps-history-hours')?.addEventListener('change', loadHMPSRecentHistory);

    // Auto-refresh while the HMPS downtime page is visible
    const hmpsMutationObserver = new MutationObserver(function (mutations) {
        mutations.forEach(function (mutation) {
            if (mutation.target.id === 'hmps-downtime-page') {
                if (!mutation.target.classList.contains('hidden')) {
                    loadHMPSAll();
                    startHMPSAutoRefresh();
                } else {
                    stopHMPSAutoRefresh();
                }
            }
        });
    });

    const hmpsPage = document.getElementById('hmps-downtime-page');
    if (hmpsPage) {
        hmpsMutationObserver.observe(hmpsPage, { attributes: true, attributeFilter: ['class'] });
    }
});

function loadHMPSAll() {
    loadHMPSActiveStoppages();
    loadHMPSRecentHistory();
    loadHMPSShiftSummary();
}

function startHMPSAutoRefresh() {
    stopHMPSAutoRefresh();
    hmpsRefreshInterval = setInterval(loadHMPSAll, 15000);
}

function stopHMPSAutoRefresh() {
    if (hmpsRefreshInterval) {
        clearInterval(hmpsRefreshInterval);
        hmpsRefreshInterval = null;
    }
}

/**
 * Load and display active HMPS stoppages (read-only).
 */
async function loadHMPSActiveStoppages() {
    const tbody = document.getElementById('hmps-active-body');
    if (!tbody) return;

    try {
        const response = await fetch(`${HMPS_API_BASE}/active`);
        if (!response.ok) throw new Error(`HTTP ${response.status}`);

        const data = await response.json();
        const stoppages = Array.isArray(data) ? data : (data.stoppages || []);

        const alert = document.getElementById('hmps-active-stoppages-alert');
        const countEl = document.getElementById('hmps-active-count');

        if (!stoppages || stoppages.length === 0) {
            tbody.innerHTML = '<tr class="no-data"><td colspan="6">No active stoppages</td></tr>';
            if (alert) alert.style.display = 'none';
            return;
        }

        if (alert) { alert.style.display = 'block'; }
        if (countEl) { countEl.textContent = stoppages.length; }

        tbody.innerHTML = stoppages.map(s => {
            const statusBadge = s.status === 'open'
                ? '<span class="status-badge status-open">ONGOING</span>'
                : '<span class="status-badge status-unack">STOPPED</span>';
            const shiftLabel = s.shift_type && s.shift_type.includes('Day') ? '☀️' : '🌙';
            const reason = s.reason_detail || s.reason_category || '—';
            return `
                <tr class="stoppage-row ${s.status === 'open' ? 'open-stoppage' : ''}">
                    <td><strong>${s.equipment_name || 'HMPS'}</strong></td>
                    <td>${statusBadge}</td>
                    <td>${formatDateTime(s.stoppage_start_time)}</td>
                    <td><strong>${formatDuration(s.duration_seconds || 0)}</strong></td>
                    <td>${shiftLabel} ${s.shift_type || '—'} - Day ${s.shift_day ?? '—'}</td>
                    <td>${reason}</td>
                </tr>`;
        }).join('');
    } catch (err) {
        console.error('[HMPS] Error loading active stoppages:', err);
        tbody.innerHTML = '<tr class="no-data"><td colspan="6">Unable to connect to HMPS downtime tracker (port 8085)</td></tr>';
        const alert = document.getElementById('hmps-active-stoppages-alert');
        if (alert) alert.style.display = 'none';
    }
}

/**
 * Load and display recent HMPS downtime history.
 */
async function loadHMPSRecentHistory() {
    const tbody = document.getElementById('hmps-history-body');
    if (!tbody) return;

    try {
        const hours = document.getElementById('hmps-history-hours')?.value || '24';
        // Always filter to HMPS equipment (the HMPS instance only tracks HMPS anyway)
        const url = `${HMPS_API_BASE}/recent?hours=${hours}&equipment=HMPS`;

        const response = await fetch(url);
        if (!response.ok) throw new Error(`HTTP ${response.status}`);

        const data = await response.json();
        const events = Array.isArray(data) ? data : (data.events || []);

        if (!events || events.length === 0) {
            tbody.innerHTML = '<tr class="no-data"><td colspan="6">No downtime events found</td></tr>';
            return;
        }

        tbody.innerHTML = events.map(e => {
            const shiftLabel = e.shift_type && e.shift_type.includes('Day') ? '☀️' : '🌙';
            const category = e.reason_category || '—';
            const reason = e.reason_detail || '—';
            return `
                <tr>
                    <td>${formatDateTime(e.stoppage_start_time)}</td>
                    <td>${e.stoppage_end_time ? formatDateTime(e.stoppage_end_time) : 'Ongoing'}</td>
                    <td><strong>${formatDuration(e.duration_seconds || 0)}</strong></td>
                    <td>${shiftLabel} ${e.shift_type || '—'} - Day ${e.shift_day ?? '—'}</td>
                    <td>${category}</td>
                    <td>${reason}</td>
                </tr>`;
        }).join('');
    } catch (err) {
        console.error('[HMPS] Error loading history:', err);
        tbody.innerHTML = '<tr class="no-data"><td colspan="6">Unable to connect to HMPS downtime tracker (port 8085)</td></tr>';
    }
}

/**
 * Load and display HMPS shift summary.
 */
async function loadHMPSShiftSummary() {
    try {
        const response = await fetch(`${HMPS_API_BASE}/summary/shift`);
        if (!response.ok) throw new Error(`HTTP ${response.status}`);

        const summary = await response.json();
        if (!summary) return;

        const fallbackShift = getHMPSTimeShiftContext();
        // Current shift label
        const isDayShift = summary.shift_type
            ? summary.shift_type.includes('Day')
            : fallbackShift.shiftName === 'Day Shift';
        const shiftLabel = isDayShift ? '☀️ Day Shift' : '🌙 Night Shift';
        const shiftWindow = isDayShift ? '07:00-19:00' : '19:00-07:00';
        const shiftDate = summary.shift_date || '';
        const shiftEl = document.getElementById('hmps-current-shift-name');
        if (shiftEl) shiftEl.textContent = shiftDate ? `${shiftLabel} - ${shiftDate}` : shiftLabel;

        const windowEl = document.getElementById('hmps-current-shift-window');
        if (windowEl) windowEl.textContent = shiftWindow;

        // HMPS stats — the summary groups by equipment_name; HMPS events use "HMPS"
        const equipmentStats = summary.equipment_stats || {};
        const hmpsData = equipmentStats['HMPS'] || {};

        const minutesEl = document.getElementById('hmps-downtime-minutes');
        if (minutesEl) minutesEl.textContent = `${hmpsData.total_downtime_minutes || 0} min`;

        const eventsEl = document.getElementById('hmps-total-events-count');
        if (eventsEl) eventsEl.textContent = hmpsData.stoppage_count || 0;

    } catch (err) {
        console.error('[HMPS] Error loading shift summary:', err);
        const fallbackShift = getHMPSTimeShiftContext();
        const shiftEl = document.getElementById('hmps-current-shift-name');
        if (shiftEl) shiftEl.textContent = fallbackShift.shiftName;
        const windowEl = document.getElementById('hmps-current-shift-window');
        if (windowEl) windowEl.textContent = fallbackShift.windowText;
    }
}
