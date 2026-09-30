/**
 * Downtime Tracking Module
 * Handles downtime monitoring, reason entry, and reporting
 */

// API Configuration - always use the same host the dashboard is served from
const DOWNTIME_API_BASE = 'http://10.109.10.8:8083/api/downtime';

// Global state
let downtimeReasons = {};
let activeStoppages = [];
let currentEventId = null;
let refreshInterval = null;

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
    const refreshActive = document.getElementById('refresh-active-stoppages');
    const refreshHistory = document.getElementById('refresh-history');
    
    if (refreshActive) refreshActive.addEventListener('click', loadActiveStoppages);
    if (refreshHistory) refreshHistory.addEventListener('click', loadRecentHistory);
    
    // History filters
    const historyHours = document.getElementById('history-hours');
    const historyEquipment = document.getElementById('history-equipment');
    
    if (historyHours) historyHours.addEventListener('change', loadRecentHistory);
    if (historyEquipment) historyEquipment.addEventListener('change', loadRecentHistory);
    
    // Modal controls - ensure these are properly bound
    const closeBtn = document.getElementById('close-reason-modal');
    const cancelBtn = document.getElementById('cancel-reason');
    const categorySelect = document.getElementById('reason-category');
    const reasonForm = document.getElementById('downtime-reason-form');
    
    if (closeBtn) {
        console.log('✅ Close button found, binding event');
        closeBtn.addEventListener('click', closeReasonModal);
    } else {
        console.warn('⚠️ Close button not found');
    }
    
    if (cancelBtn) {
        console.log('✅ Cancel button found, binding event');
        cancelBtn.addEventListener('click', closeReasonModal);
    } else {
        console.warn('⚠️ Cancel button not found');
    }
    
    if (categorySelect) {
        console.log('✅ Category select found, binding event');
        categorySelect.addEventListener('change', onCategoryChange);
    } else {
        console.warn('⚠️ Category select not found');
    }
    
    if (reasonForm) {
        console.log('✅ Reason form found, binding event');
        reasonForm.addEventListener('submit', submitDowntimeReason);
    } else {
        console.warn('⚠️ Reason form not found');
    }
    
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
        tbody.innerHTML = '<tr class="no-data"><td colspan="6">No stoppages over 10 minutes requiring acknowledgment</td></tr>';
        document.getElementById('active-stoppages-alert').style.display = 'none';
        return;
    }
    
    // Show alert
    document.getElementById('active-stoppages-alert').style.display = 'block';
    document.getElementById('active-count').textContent = stoppages.length;
    
    // Build table rows
    tbody.innerHTML = stoppages.map(stoppage => {
        const status = stoppage.status === 'open' ? 
            '<span class="status-badge status-open">ONGOING</span>' :
            '<span class="status-badge status-unack">NEEDS REASON</span>';
        
        const duration = stoppage.status === 'open' ?
            formatDuration(stoppage.duration_seconds || 0) :
            formatDuration(stoppage.duration_seconds || 0);
        
        const shiftLabel = stoppage.shift_type && stoppage.shift_type.includes('Day') ? '☀️' : '🌙';
        
        return `
            <tr class="stoppage-row ${stoppage.status === 'open' ? 'open-stoppage' : 'unack-stoppage'}">
                <td><strong>${stoppage.equipment_name}</strong></td>
                <td>${status}</td>
                <td>${formatDateTime(stoppage.stoppage_start_time)}</td>
                <td><strong>${duration}</strong></td>
                <td>${shiftLabel} ${stoppage.shift_type} - Day ${stoppage.shift_day}</td>
                <td>
                    ${stoppage.status !== 'open' ? 
                        `<button class="btn btn-sm btn-primary" onclick="openReasonModal(${stoppage.id})">Enter Reason</button>` :
                        '<span class="text-muted">Ongoing...</span>'}
                </td>
            </tr>
        `;
    }).join('');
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
    document.getElementById('current-shift-name').textContent = `${shiftLabel} - Day ${dayOfWeek}`;
    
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
        vp1Data = equipmentStats['VP1'] || {};
        vp2Data = equipmentStats['VP2'] || {};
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
        
        const responseData = await response.json();
        console.log('Server response:', responseData);
        
        if (!response.ok) {
            throw new Error(responseData.error || 'Failed to submit reason');
        }
        
        // Close modal first
        closeReasonModal();
        
        // Refresh data immediately (the acknowledged=1 should exclude from active list)
        console.log('Refreshing stoppages after successful submission...');
        await loadActiveStoppages();
        await loadRecentHistory();
        await loadShiftSummary();
        
        // Show success after refresh
        showSuccess('Downtime reason submitted successfully');
        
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
    if (isNaN(date.getTime())) return '-';
    const parts = new Intl.DateTimeFormat('en-CA', {
        timeZone: 'Africa/Johannesburg',
        year: 'numeric', month: '2-digit', day: '2-digit',
        hour: '2-digit', minute: '2-digit', hour12: false
    }).formatToParts(date);
    const p = {};
    parts.forEach(({ type, value }) => p[type] = value);
    return `${p.year}-${p.month}-${p.day} ${p.hour}:${p.minute}`;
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

// Make functions globally accessible for onclick handlers
window.openReasonModal = openReasonModal;
window.closeReasonModal = closeReasonModal;
window.onCategoryChange = onCategoryChange;
window.submitDowntimeReason = submitDowntimeReason;

console.log('✅ Downtime tracking module loaded v9');
