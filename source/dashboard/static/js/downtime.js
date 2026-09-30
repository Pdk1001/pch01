/**
 * Downtime Tracking Module
 * Handles downtime monitoring, reason entry, and reporting
 */

// API Configuration
function getDowntimeAPIBase() {
    // For operator station deployment (port 8089) or local testing (localhost),
    // connect to downtime tracker API on 10.109.10.11:8083
    const isOperatorStation = window.location.port === '8089';
    const isLocalhost = window.location.hostname === 'localhost' || 
                       window.location.hostname === '127.0.0.1' ||
                       window.location.hostname === '10.109.10.197';
    
    if (isOperatorStation || isLocalhost) {
        console.log('🔌 Downtime API connecting to 10.109.10.11:8083');
        return 'http://10.109.10.11:8083/api/downtime';
    }
    
    // Default: use same server
    console.log(`🔌 Downtime API connecting to ${window.location.hostname}:8083`);
    return `http://${window.location.hostname}:8083/api/downtime`;
}

const DOWNTIME_API_BASE = getDowntimeAPIBase();

// Global state
let downtimeReasons = {};
let activeStoppages = [];
let currentEventId = null;
let refreshInterval = null;
let modalShownStoppageIds = new Set(); // Track which stoppages already had modal shown

// Initialize when page loads
document.addEventListener('DOMContentLoaded', function() {
    console.log('Downtime tracking module initializing...');
    
    // Load downtime reasons
    loadDowntimeReasons();
    
    // Set up event listeners
    setupEventListeners();
    
    // Load initial data
    loadActiveStoppages();
    loadRecentHistory();
    loadShiftSummary();
    
    // Start auto-refresh when on downtime page
    const observer = new MutationObserver(function(mutations) {
        mutations.forEach(function(mutation) {
            if (mutation.target.id === 'downtime-page') {
                if (!mutation.target.classList.contains('hidden')) {
                    startAutoRefresh();
                } else {
                    stopAutoRefresh();
                }
            }
        });
    });
    
    const downtimePage = document.getElementById('downtime-page');
    if (downtimePage) {
        observer.observe(downtimePage, { attributes: true, attributeFilter: ['class'] });
    }
});

/**
 * Set up all event listeners
 */
function setupEventListeners() {
    // Refresh buttons
    document.getElementById('refresh-active-stoppages')?.addEventListener('click', loadActiveStoppages);
    document.getElementById('refresh-history')?.addEventListener('click', loadRecentHistory);
    
    // History filters
    document.getElementById('history-hours')?.addEventListener('change', loadRecentHistory);
    document.getElementById('history-equipment')?.addEventListener('change', loadRecentHistory);
    
    // Modal controls
    document.getElementById('close-reason-modal')?.addEventListener('click', closeReasonModal);
    document.getElementById('cancel-reason')?.addEventListener('click', closeReasonModal);
    document.getElementById('reason-category')?.addEventListener('change', onCategoryChange);
    document.getElementById('downtime-reason-form')?.addEventListener('submit', submitDowntimeReason);
    
    // Close modal when clicking outside
    window.addEventListener('click', function(event) {
        const modal = document.getElementById('downtime-reason-modal');
        if (event.target === modal) {
            closeReasonModal();
        }
    });
}

/**
 * Load downtime reasons from API
 */
async function loadDowntimeReasons() {
    try {
        const response = await fetch(`${DOWNTIME_API_BASE}/reasons`);
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const data = await response.json();
        // API returns categories directly at root level, not wrapped in "reasons"
        downtimeReasons = data;
        
        console.log('Loaded downtime reasons:', Object.keys(downtimeReasons).length, 'categories');
        populateCategoryDropdown();
    } catch (error) {
        console.error('Error loading downtime reasons:', error);
        showError('Failed to load downtime reasons');
    }
}

/**
 * Populate category dropdown
 */
function populateCategoryDropdown() {
    const categorySelect = document.getElementById('reason-category');
    if (!categorySelect) return;
    
    // Clear existing options except first
    categorySelect.innerHTML = '<option value="">-- Select Category --</option>';
    
    // Add categories
    Object.keys(downtimeReasons).sort().forEach(category => {
        const option = document.createElement('option');
        option.value = category;
        option.textContent = category;
        categorySelect.appendChild(option);
    });
}

/**
 * Handle category selection change
 */
function onCategoryChange(event) {
    const category = event.target.value;
    const specificSelect = document.getElementById('reason-specific');
    
    if (!category) {
        specificSelect.disabled = true;
        specificSelect.innerHTML = '<option value="">-- Select Category First --</option>';
        return;
    }
    
    // Populate specific reasons for selected category
    specificSelect.disabled = false;
    specificSelect.innerHTML = '<option value="">-- Select Reason --</option>';
    
    const reasons = downtimeReasons[category] || [];
    reasons.forEach(reason => {
        const option = document.createElement('option');
        option.value = reason.id;
        option.textContent = reason.reason;
        option.title = reason.description;
        specificSelect.appendChild(option);
    });
}

/**
 * Load active stoppages
 */
async function loadActiveStoppages() {
    try {
        const response = await fetch(`${DOWNTIME_API_BASE}/active`);
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const data = await response.json();
        // API returns array directly, not wrapped in object
        activeStoppages = Array.isArray(data) ? data : (data.stoppages || []);
        
        // Clean up modal tracking for stoppages that are no longer unacknowledged
        const currentUnackedIds = new Set(
            activeStoppages
                .filter(s => !s.acknowledged && (s.stoppage_end_time === null || s.stoppage_end_time === undefined) === false)
                .map(s => s.id)
        );
        // Remove from shown set any stoppages that are no longer in unacknowledged list
        for (const id of modalShownStoppageIds) {
            if (!currentUnackedIds.has(id)) {
                modalShownStoppageIds.delete(id);
            }
        }
        
        displayActiveStoppages(activeStoppages);
        updateActiveStoppagesBadge(activeStoppages.length);
    } catch (error) {
        console.error('Error loading active stoppages:', error);
        showError('Failed to load active stoppages');
    }
}

/**
 * Display active stoppages in table
 */
function displayActiveStoppages(stoppages) {
    const tbody = document.getElementById('active-stoppages-body');
    if (!tbody) return;
    
    if (!stoppages || stoppages.length === 0) {
        tbody.innerHTML = '<tr class="no-data"><td colspan="6">No active stoppages</td></tr>';
        document.getElementById('active-stoppages-alert').style.display = 'none';
        return;
    }
    
    // Show alert
    document.getElementById('active-stoppages-alert').style.display = 'block';
    document.getElementById('active-count').textContent = stoppages.length;
    
    // Build table rows
    tbody.innerHTML = stoppages.map(stoppage => {
        const isOpen = stoppage.stoppage_end_time === null || stoppage.stoppage_end_time === undefined;
        const isAcknowledged = Boolean(stoppage.acknowledged);

        const status = isOpen
            ? (isAcknowledged
                ? '<span class="status-badge status-ack">RECORDED</span>'
                : '<span class="status-badge status-open">ONGOING</span>')
            : (isAcknowledged
                ? '<span class="status-badge status-ack">ACKNOWLEDGED</span>'
                : '<span class="status-badge status-unack">NEEDS REASON</span>');
        
        const duration = isOpen ?
            formatDuration(stoppage.duration_seconds || 0) :
            formatDuration(stoppage.duration_seconds || 0);
        
        const shiftLabel = stoppage.shift_type && stoppage.shift_type.includes('Day') ? '☀️' : '🌙';
        const actionCell = isOpen
            ? (isAcknowledged
                ? '<span class="text-muted">Recorded</span>'
                : '<span class="text-muted">Ongoing...</span>')
            : '<button class="btn btn-sm btn-primary" onclick="openReasonModal(' + stoppage.id + ')">Enter Reason</button>';
        
        return `
            <tr class="stoppage-row ${isOpen ? 'open-stoppage' : 'unack-stoppage'}">
                <td><strong>${stoppage.equipment_name}</strong></td>
                <td>${status}</td>
                <td>${formatDateTime(stoppage.stoppage_start_time)}</td>
                <td><strong>${duration}</strong></td>
                <td>${shiftLabel} ${stoppage.shift_type} - Day ${stoppage.shift_day}</td>
                <td>
                    ${actionCell}
                </td>
            </tr>
        `;
    }).join('');
    
    // Auto-open modal for stoppages exceeding 10 minutes and needing reason
    checkAndAutoPopupModals(stoppages);
}

/**
 * Auto-popup modal for stoppages exceeding 10 minutes that need reason entry
 */
function checkAndAutoPopupModals(stoppages) {
    if (!stoppages || stoppages.length === 0) {
        return;
    }
    
    // Find the first unacknowledged stoppage that:
    // 1. Has status 'closed' or stoppage_end_time is set (not ongoing)
    // 2. Is unacknowledged (no reason entered yet)
    // 3. Exceeds 10 minutes (600 seconds)
    // 4. Hasn't already had its modal shown
    for (const stoppage of stoppages) {
        const isClosed = stoppage.status === 'closed' || (stoppage.stoppage_end_time !== null && stoppage.stoppage_end_time !== undefined);
        const isAcknowledged = Boolean(stoppage.acknowledged);
        const durationSeconds = stoppage.duration_seconds || 0;
        const exceedsThreshold = durationSeconds >= 600; // 10 minutes
        
        if (isClosed && !isAcknowledged && exceedsThreshold && !modalShownStoppageIds.has(stoppage.id)) {
            // Auto-open modal for this stoppage
            console.log(`Auto-opening modal for ${stoppage.equipment_name} stoppage #${stoppage.id} (duration: ${formatDuration(durationSeconds)})`);
            modalShownStoppageIds.add(stoppage.id);
            setTimeout(() => openReasonModal(stoppage.id), 300); // Small delay for smooth UX
            break; // Only show one modal at a time
        }
    }
}

/**
 * Load recent downtime history
 */
async function loadRecentHistory() {
    try {
        const hours = document.getElementById('history-hours')?.value || '24';
        const equipment = document.getElementById('history-equipment')?.value || '';
        
        let url = `${DOWNTIME_API_BASE}/recent?hours=${hours}`;
        if (equipment) {
            url += `&equipment=${equipment}`;
        }
        
        const response = await fetch(url);
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const data = await response.json();
        // API returns array directly, not wrapped in object
        const events = Array.isArray(data) ? data : (data.events || []);
        displayRecentHistory(events);
    } catch (error) {
        console.error('Error loading recent history:', error);
        showError('Failed to load downtime history');
    }
}

/**
 * Display recent history in table
 */
function displayRecentHistory(events) {
    const tbody = document.getElementById('history-table-body');
    if (!tbody) return;
    
    if (!events || events.length === 0) {
        tbody.innerHTML = '<tr class="no-data"><td colspan="8">No downtime events found</td></tr>';
        return;
    }
    
    tbody.innerHTML = events.map(event => {
        const shiftLabel = event.shift_type && event.shift_type.includes('Day') ? '☀️' : '🌙';
        const category = event.reason_category || '-';
        const reason = event.reason_detail || '-';
        const operator = event.operator_name || '-';
        
        const rowClass = !event.acknowledged ? 'unack-row' : '';
        
        return `
            <tr class="${rowClass}">
                <td><strong>${event.equipment_name}</strong></td>
                <td>${formatDateTime(event.stoppage_start_time)}</td>
                <td>${event.stoppage_end_time ? formatDateTime(event.stoppage_end_time) : 'Ongoing'}</td>
                <td><strong>${formatDuration(event.duration_seconds || 0)}</strong></td>
                <td>${shiftLabel} ${event.shift_type} - Day ${event.shift_day}</td>
                <td>${category}</td>
                <td>${reason}</td>
                <td>${operator}</td>
            </tr>
        `;
    }).join('');
}

/**
 * Load shift summary
 */
async function loadShiftSummary() {
    try {
        const response = await fetch(`${DOWNTIME_API_BASE}/summary/shift`);
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        
        const data = await response.json();
        displayShiftSummary(data);
    } catch (error) {
        console.error('Error loading shift summary:', error);
    }
}

/**
 * Display shift summary
 */
function displayShiftSummary(summary) {
    if (!summary) return;
    
    // Update shift name - extract day number from shift_date
    const shiftLabel = summary.shift_type && summary.shift_type.includes('Day') ? '☀️ Day Shift' : '🌙 Night Shift';
    const shiftDate = summary.shift_date || '';
    const dayOfWeek = shiftDate ? new Date(shiftDate + 'T12:00:00').getDay() : 0; // Get day of week (0-6)
    const shiftNameEl = document.getElementById('current-shift-name');
    if (shiftNameEl) shiftNameEl.textContent = `${shiftLabel} - Day ${dayOfWeek}`;
    
    // Support both response shapes:
    // 1) object map: {"VP1": {...}, "VP2": {...}}
    // 2) array form: [{ equipment: "VP1", ...}, { equipment: "VP2", ...}]
    const equipmentStats = summary.equipment_stats || {};
    let vp1Data = {};
    let vp2Data = {};

    if (Array.isArray(equipmentStats)) {
        vp1Data = equipmentStats.find(item => item && item.equipment === 'VP1') || {};
        vp2Data = equipmentStats.find(item => item && item.equipment === 'VP2') || {};
    } else {
        vp1Data = equipmentStats.VP1 || {};
        vp2Data = equipmentStats.VP2 || {};
    }
    
    // Update VP1 downtime
    const vp1Minutes = vp1Data.total_downtime_minutes || 0;
    document.getElementById('vp1-downtime-minutes').textContent = `${vp1Minutes} min`;
    
    // Update VP2 downtime
    const vp2Minutes = vp2Data.total_downtime_minutes || 0;
    document.getElementById('vp2-downtime-minutes').textContent = `${vp2Minutes} min`;
    
    // Update total events
    const totalEvents = (vp1Data.stoppage_count || 0) + (vp2Data.stoppage_count || 0);
    document.getElementById('total-events-count').textContent = totalEvents;
}

/**
 * Open reason modal for a stoppage
 */
function openReasonModal(eventId) {
    currentEventId = eventId;
    
    // Find the stoppage
    const stoppage = activeStoppages.find(s => s.id === eventId);
    if (!stoppage) {
        console.error('Stoppage not found:', eventId);
        return;
    }
    
    // Populate modal with stoppage info
    document.getElementById('modal-equipment').textContent = stoppage.equipment_name;
    document.getElementById('modal-start-time').textContent = formatDateTime(stoppage.stoppage_start_time);
    document.getElementById('modal-duration').textContent = formatDuration(stoppage.duration_seconds || 0);
    
    const shiftLabel = stoppage.shift_type && stoppage.shift_type.includes('Day') ? '☀️ Day Shift' : '🌙 Night Shift';
    document.getElementById('modal-shift').textContent = `${shiftLabel} - Day ${stoppage.shift_day}`;
    
    document.getElementById('stoppage-event-id').value = eventId;
    
    // Reset form
    document.getElementById('downtime-reason-form').reset();
    document.getElementById('reason-specific').disabled = true;
    
    // Show modal
    document.getElementById('downtime-reason-modal').style.display = 'block';
}

/**
 * Close reason modal
 */
function closeReasonModal() {
    document.getElementById('downtime-reason-modal').style.display = 'none';
    currentEventId = null;
}

/**
 * Submit downtime reason
 */
async function submitDowntimeReason(event) {
    event.preventDefault();
    
    const eventId = parseInt(document.getElementById('stoppage-event-id').value);
    const categorySelect = document.getElementById('reason-category');
    const specificSelect = document.getElementById('reason-specific');
    const comment = document.getElementById('reason-comment').value.trim();
    const operator = document.getElementById('operator-name').value.trim();
    
    // Get selected values
    const reasonCategory = categorySelect.value;
    const reasonId = parseInt(specificSelect.value);
    
    if (!eventId || !reasonCategory || !reasonId || !operator) {
        showError('Please fill in all required fields');
        return;
    }
    
    // Get the reason text from the selected option
    const reasonDetail = specificSelect.options[specificSelect.selectedIndex].text;
    
    try {
        const payload = {
            event_id: eventId,
            reason_category: reasonCategory,
            reason_detail: reasonDetail,
            reason_comment: comment,
            operator_name: operator
        };
        
        console.log('Submitting downtime reason:', payload);
        
        const response = await fetch(`${DOWNTIME_API_BASE}/acknowledge`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify(payload)
        });
        
        if (!response.ok) {
            const errorData = await response.json();
            throw new Error(errorData.error || 'Failed to submit reason');
        }
        
        // Success!
        showSuccess('Downtime reason submitted successfully');
        closeReasonModal();
        
        // Refresh data
        await loadActiveStoppages();
        await loadRecentHistory();
        await loadShiftSummary();
        
    } catch (error) {
        console.error('Error submitting downtime reason:', error);
        showError('Failed to submit downtime reason: ' + error.message);
    }
}

/**
 * Update active stoppages badge
 */
function updateActiveStoppagesBadge(count) {
    const badge = document.getElementById('downtime-badge');
    if (!badge) return;
    
    if (count > 0) {
        badge.textContent = count;
        badge.style.display = 'inline-block';
    } else {
        badge.style.display = 'none';
    }
}

/**
 * Start auto-refresh
 */
function startAutoRefresh() {
    if (refreshInterval) return;
    
    console.log('Starting downtime auto-refresh');
    refreshInterval = setInterval(() => {
        loadActiveStoppages();
        loadRecentHistory();
        loadShiftSummary();
    }, 30000); // Refresh every 30 seconds
}

/**
 * Stop auto-refresh
 */
function stopAutoRefresh() {
    if (refreshInterval) {
        console.log('Stopping downtime auto-refresh');
        clearInterval(refreshInterval);
        refreshInterval = null;
    }
}

/**
 * Format date/time for display
 */
function formatDateTime(timestamp) {
    if (!timestamp) return '-';
    
    const date = new Date(timestamp);
    const year = date.getFullYear();
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const day = String(date.getDate()).padStart(2, '0');
    const hours = String(date.getHours()).padStart(2, '0');
    const minutes = String(date.getMinutes()).padStart(2, '0');
    
    return `${year}-${month}-${day} ${hours}:${minutes}`;
}

/**
 * Format duration in seconds to readable format
 */
function formatDuration(seconds) {
    if (!seconds || seconds < 0) return '0 min';
    
    const hours = Math.floor(seconds / 3600);
    const minutes = Math.floor((seconds % 3600) / 60);
    
    if (hours > 0) {
        return `${hours}h ${minutes}m`;
    } else {
        return `${minutes} min`;
    }
}

/**
 * Show error message
 */
function showError(message) {
    // Use browser alert for now, can be enhanced with toast notifications
    alert('Error: ' + message);
}

/**
 * Show success message
 */
function showSuccess(message) {
    // Use browser alert for now, can be enhanced with toast notifications
    alert(message);
}

// Make openReasonModal globally accessible for onclick handlers
window.openReasonModal = openReasonModal;

console.log('Downtime tracking module loaded');
