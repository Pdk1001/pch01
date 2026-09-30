const HMPS_OVERVIEW_API = '/api/v1/hmps/current';
const HMPS_DOWNTIME_SUMMARY_API = 'http://10.109.10.8:8085/api/downtime/summary/shift';

let hmpsOverviewRefreshTimer = null;

function hmpsHasField(current, fieldName) {
    return Object.prototype.hasOwnProperty.call(current || {}, fieldName);
}

function getHMPSShiftContext(referenceDate = new Date()) {
    const date = new Date(referenceDate);
    if (Number.isNaN(date.getTime())) {
        return {
            shiftName: 'Current Shift',
            windowText: '07:00-19:00',
            nextBoundaryText: '--',
            patternText: 'Day 07:00-19:00 | Night 19:00-07:00'
        };
    }

    const hours = date.getHours();
    const minutes = date.getMinutes();
    const totalMinutes = hours * 60 + minutes;
    const isDayShift = totalMinutes >= 7 * 60 && totalMinutes < 19 * 60;
    const nextBoundary = new Date(date);

    if (isDayShift) {
        nextBoundary.setHours(19, 0, 0, 0);
    } else if (totalMinutes < 7 * 60) {
        nextBoundary.setHours(7, 0, 0, 0);
    } else {
        nextBoundary.setDate(nextBoundary.getDate() + 1);
        nextBoundary.setHours(7, 0, 0, 0);
    }

    return {
        shiftName: isDayShift ? 'Day Shift' : 'Night Shift',
        windowText: isDayShift ? '07:00-19:00' : '19:00-07:00',
        nextBoundaryText: nextBoundary.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }),
        patternText: 'Day 07:00-19:00 | Night 19:00-07:00'
    };
}

function getHMPSCountPresentation(current) {
    const hmpsCaseCounter = Number(current.hmps_case_counter ?? 0);
    const hmpsTotalCaseCounter = Number(current.hmps_total_case_counter ?? 0);
    const batchCount = Number(current.batch_count || 0);
    const totalBatchCount = Number(current.total_batch_count || 0);
    const fallbackCases = Number(current.cases_packed || 0);

    if (hmpsHasField(current, 'hmps_case_counter') || hmpsHasField(current, 'hmps_total_case_counter')) {
        return {
            label: 'Production Day Cases',
            value: hmpsCaseCounter,
            source: 'Source: PLC HMPS_CASE_COUNTER'
        };
    }

    if (batchCount > 0) {
        return {
            label: 'Current Batch Count',
            value: batchCount,
            source: 'Source: HMPS Batch_Count register'
        };
    }
    if (totalBatchCount > 0) {
        return {
            label: 'Total Cases Packed',
            value: totalBatchCount,
            source: 'Source: HMPS Total_Batch_Count register'
        };
    }
    return {
        label: 'Cases Packed',
        value: fallbackCases,
        source: fallbackCases > 0
            ? 'Source: pulse fallback from Carton_Pushed_Out_ONS'
            : 'Source: awaiting HMPS counter data'
    };
}

function updateHMPSFlag(elementId, isOn, onText = 'ON', offText = 'OFF') {
    const element = document.getElementById(elementId);
    if (!element) return;
    element.textContent = isOn ? onText : offText;
    element.className = `hmps-flag-state ${isOn ? 'on' : 'off'}`;
}

function formatHMPSStatus(status) {
    switch (status) {
        case 'running':
            return { text: 'RUNNING', className: 'running' };
        case 'idle':
            return { text: 'IDLE', className: 'unknown' };
        case 'stopped':
            return { text: 'STOPPED', className: 'stopped' };
        default:
            return { text: 'UNKNOWN', className: 'unknown' };
    }
}

function getHMPSPrimaryCounters(current) {
    const hasNormalizedCounters = hmpsHasField(current, 'hmps_case_counter') || hmpsHasField(current, 'hmps_total_case_counter');
    const productionDayCases = Number(hasNormalizedCounters ? (current.hmps_case_counter ?? 0) : (current.batch_count ?? current.cases_packed ?? 0));
    const cumulativeCases = Number(hasNormalizedCounters ? (current.hmps_total_case_counter ?? 0) : (current.total_batch_count ?? current.cases_packed ?? 0));

    return {
        productionDayCases,
        cumulativeCases,
        hasNormalizedCounters
    };
}

function formatHMPSElapsedSeconds(totalSeconds) {
    const seconds = Math.max(0, Number(totalSeconds || 0));
    const hours = Math.floor(seconds / 3600);
    const minutes = Math.floor((seconds % 3600) / 60);
    if (hours > 0) {
        return `${hours}h ${minutes}m`;
    }
    return `${minutes} min`;
}

function formatHMPSDateTime(value) {
    if (!value) return '--';
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return '--';
    return date.toLocaleString();
}

async function loadHMPSOverviewCurrent() {
    const response = await fetch(HMPS_OVERVIEW_API, { cache: 'no-store' });
    if (!response.ok) {
        throw new Error(`HMPS overview HTTP ${response.status}`);
    }
    return response.json();
}

async function loadHMPSTrackerSummary() {
    const response = await fetch(HMPS_DOWNTIME_SUMMARY_API, { cache: 'no-store' });
    if (!response.ok) {
        throw new Error(`HMPS summary HTTP ${response.status}`);
    }
    return response.json();
}

function renderHMPSOverview(current, summary) {
    const status = formatHMPSStatus(current.status);
    const statusDot = document.getElementById('hmps-status-dot');
    const statusText = document.getElementById('hmps-status-text');
    if (statusDot) statusDot.className = `status-dot ${status.className}`;
    if (statusText) {
        statusText.className = `status-text ${status.className}`;
        statusText.textContent = status.text;
    }

    const setText = (id, value) => {
        const element = document.getElementById(id);
        if (element) element.textContent = value;
    };

    const countPresentation = getHMPSCountPresentation(current);
    const primaryCounters = getHMPSPrimaryCounters(current);
    const shiftContext = getHMPSShiftContext(current.last_update || current.timestamp || new Date());

    setText('hmps-case-count-label', countPresentation.label);
    setText('hmps-case-count', Number(countPresentation.value || 0).toLocaleString());
    setText('hmps-count-source', countPresentation.source);
    setText('hmps-production-day-cases', primaryCounters.productionDayCases.toLocaleString());
    setText('hmps-cumulative-cases', primaryCounters.cumulativeCases.toLocaleString());
    setText('hmps-shift-pouch-infeed', Number(current.reporting_shift_pouch_infeed || 0).toLocaleString());
    setText('hmps-recipe-name', current.recipe_name || 'Unknown');
    setText('hmps-recipe-indicator', current.recipe_indicator ?? 0);
    setText('hmps-reporting-shift-name', current.hmps_current_shift_label || current.reporting_shift || shiftContext.shiftName);
    const displayedRate = Number(current.current_case_rate || current.reporting_rate_per_hour || current.hourly_rate_since_reset || 0);
    setText('hmps-rate-hour', displayedRate.toFixed(1));
    setText('hmps-native-rate-hour', Number(current.hourly_rate_since_reset || current.native_carton_rate_per_hour || 0).toFixed(1));
    setText('hmps-last-update', formatHMPSDateTime(current.last_update || current.timestamp));
    setText('hmps-active-fault-count', current.active_fault_count ?? 0);
    setText('hmps-top-fault', current.highest_priority_fault || 'No active faults');
    setText('hmps-top-fault-category', current.highest_priority_category || '-');
    setText('hmps-top-fault-rank', `Priority ${current.highest_priority_rank ?? 0}`);
    setText('hmps-shift-window', shiftContext.windowText);
    setText('hmps-next-shift', shiftContext.nextBoundaryText);
    setText('hmps-shift-pattern', shiftContext.patternText);
    setText('hmps-shift-cases', Number(current.reporting_shift_cases || 0).toLocaleString());
    setText('hmps-shift-running', formatHMPSElapsedSeconds(current.reporting_running_seconds));
    setText('hmps-shift-downtime', formatHMPSElapsedSeconds(current.reporting_down_seconds));
    setText('hmps-shift-idle', formatHMPSElapsedSeconds(current.reporting_idle_seconds));
    setText('hmps-shift-rate-hour', Number(current.reporting_rate_per_hour || 0).toFixed(1));
    setText('hmps-shift-source', current.reporting_shift_source || 'PLC normalized HMPS tags');
    setText(
        'hmps-counter-mode',
        primaryCounters.hasNormalizedCounters
            ? 'PLC-owned normalized counters active'
            : 'Legacy HMPS counter fallback active'
    );

    updateHMPSFlag('hmps-cycle-running', !!current.cycle_running, 'RUNNING', 'OFF');
    updateHMPSFlag('hmps-cycle-stopped', !!current.cycle_stopped, 'STOPPED', 'OFF');
    updateHMPSFlag('hmps-production-running', !!current.production_running, 'ON', 'OFF');

    const connectionElement = document.getElementById('hmps-connection-state');
    if (connectionElement) {
        const online = current.connection_status === 'online';
        connectionElement.textContent = online ? 'ONLINE' : 'OFFLINE';
        connectionElement.className = `hmps-flag-state ${online ? 'on' : 'off'}`;
    }

    if (summary) {
        const shiftType = current.hmps_current_shift_label || summary.shift_type || shiftContext.shiftName;
        setText('hmps-shift-name', shiftType);

        const equipmentStats = summary.equipment_stats || {};
        const hmpsStats = equipmentStats.HMPS || {};
        setText('hmps-shift-downtime', formatHMPSElapsedSeconds(hmpsStats.total_downtime_seconds || current.reporting_down_seconds));
        setText('hmps-shift-events', hmpsStats.stoppage_count || 0);
        setText(
            'hmps-tracker-status',
            current.connection_status === 'online'
                ? 'Live HMPS PLC-normalized feed connected'
                : 'Waiting for HMPS live feed'
        );
    } else {
        setText('hmps-shift-name', current.hmps_current_shift_label || shiftContext.shiftName);
        setText('hmps-shift-events', '0');
    }
}

async function refreshHMPSOverview() {
    try {
        const [current, summary] = await Promise.all([
            loadHMPSOverviewCurrent(),
            loadHMPSTrackerSummary().catch(() => null)
        ]);
        renderHMPSOverview(current, summary);
    } catch (error) {
        console.error('Failed to refresh HMPS overview:', error);
        const trackerStatus = document.getElementById('hmps-tracker-status');
        if (trackerStatus) {
            trackerStatus.textContent = 'Unable to load HMPS overview data';
        }
    }
}

function startHMPSOverviewRefresh() {
    stopHMPSOverviewRefresh();
    refreshHMPSOverview();
    hmpsOverviewRefreshTimer = setInterval(refreshHMPSOverview, 5000);
}

function stopHMPSOverviewRefresh() {
    if (hmpsOverviewRefreshTimer) {
        clearInterval(hmpsOverviewRefreshTimer);
        hmpsOverviewRefreshTimer = null;
    }
}

document.addEventListener('DOMContentLoaded', function () {
    const hmpsOverviewPage = document.getElementById('hmps-overview-page');
    if (!hmpsOverviewPage) return;

    const observer = new MutationObserver(function (mutations) {
        mutations.forEach(function (mutation) {
            if (mutation.target.id !== 'hmps-overview-page') return;
            if (!mutation.target.classList.contains('hidden')) {
                startHMPSOverviewRefresh();
            } else {
                stopHMPSOverviewRefresh();
            }
        });
    });

    observer.observe(hmpsOverviewPage, { attributes: true, attributeFilter: ['class'] });
});
