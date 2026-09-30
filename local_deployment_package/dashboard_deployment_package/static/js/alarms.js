// Alarm Management JavaScript for PCH01 Dashboard

class AlarmManager {
    constructor() {
        this.alarms = [];
        this.transitions = [];
        this.init();
    }

    init() {
        this.bindEvents();
        
        // Only load data if alarms page is already active
        if (this.isAlarmsPageActive()) {
            this.loadAlarmSummary();
            this.loadActiveAlarms();
            this.loadStateTransitions();
        }
        
        // Auto-refresh every 30 seconds (only when page is active)
        setInterval(() => {
            if (this.isAlarmsPageActive()) {
                this.loadAlarmSummary();
                this.loadActiveAlarms();
            }
        }, 30000);
    }

    bindEvents() {
        // Refresh buttons
        document.getElementById('refresh-alarms')?.addEventListener('click', () => {
            this.loadActiveAlarms();
            this.loadAlarmSummary();
        });

        document.getElementById('refresh-transitions')?.addEventListener('click', () => {
            this.loadStateTransitions();
        });

        // Acknowledge all button
        document.getElementById('ack-all-alarms')?.addEventListener('click', () => {
            this.acknowledgeAllAlarms();
        });

        // PLC selector for transitions
        document.getElementById('transition-plc')?.addEventListener('change', () => {
            this.loadStateTransitions();
        });

        // Modal events
        this.bindModalEvents();
    }

    bindModalEvents() {
        const modal = document.getElementById('ack-alarm-modal');
        const closeBtn = modal?.querySelector('.close');
        const cancelBtn = document.getElementById('cancel-ack');
        const form = document.getElementById('ack-alarm-form');

        closeBtn?.addEventListener('click', () => this.closeModal());
        cancelBtn?.addEventListener('click', () => this.closeModal());
        
        // Close modal when clicking outside
        modal?.addEventListener('click', (e) => {
            if (e.target === modal) {
                this.closeModal();
            }
        });

        form?.addEventListener('submit', (e) => {
            e.preventDefault();
            this.submitAcknowledgment();
        });
    }

    isAlarmsPageActive() {
        return document.getElementById('alarms-page')?.classList.contains('active') || 
               !document.getElementById('alarms-page')?.classList.contains('hidden');
    }

    async loadAlarmSummary() {
        try {
            const response = await fetch('/api/v1/alarms/summary');
            if (!response.ok) throw new Error('Failed to fetch alarm summary');
            
            const summary = await response.json();
            this.updateAlarmSummary(summary);
            this.updateAlarmBadge(summary.total_active);
        } catch (error) {
            console.error('Error loading alarm summary:', error);
            // Only show error banner if alarms page is active
            if (this.isAlarmsPageActive()) {
                this.showError('Failed to load alarm summary');
            }
        }
    }

    async loadActiveAlarms() {
        try {
            const response = await fetch('/api/v1/alarms/active');
            if (!response.ok) throw new Error('Failed to fetch active alarms');
            
            const data = await response.json();
            this.alarms = data.alarms || [];
            this.updateAlarmTable();
        } catch (error) {
            console.error('Error loading active alarms:', error);
            // Only show error banner if alarms page is active
            if (this.isAlarmsPageActive()) {
                this.showError('Failed to load active alarms');
            }
        }
    }

    async loadStateTransitions() {
        try {
            const plc = document.getElementById('transition-plc')?.value || 'PCH01';
            const today = new Date().toISOString().split('T')[0];
            
            const response = await fetch(`/api/v1/state-transitions?plc=${plc}&start_date=${today}&end_date=${today}&limit=50`);
            if (!response.ok) throw new Error('Failed to fetch state transitions');
            
            const data = await response.json();
            this.transitions = data.transitions || [];
            this.updateTransitionTable();
        } catch (error) {
            console.error('Error loading state transitions:', error);
            this.showError('Failed to load state transitions');
        }
    }

    updateAlarmSummary(summary) {
        document.getElementById('high-priority-count').textContent = summary.high_priority || 0;
        document.getElementById('medium-priority-count').textContent = summary.medium_priority || 0;
        document.getElementById('low-priority-count').textContent = summary.low_priority || 0;
        document.getElementById('unacknowledged-count').textContent = summary.total_unacknowledged || 0;
    }

    updateAlarmBadge(totalActive) {
        const badge = document.getElementById('alarm-badge');
        if (!badge) return; // Badge removed from sidebar
        
        if (totalActive > 0) {
            badge.textContent = totalActive;
            badge.style.display = 'inline';
        } else {
            badge.style.display = 'none';
        }
    }

    updateAlarmTable() {
        const tbody = document.getElementById('alarm-table-body');
        
        if (this.alarms.length === 0) {
            tbody.innerHTML = '<tr class="no-alarms"><td colspan="8">No active alarms</td></tr>';
            return;
        }

        tbody.innerHTML = this.alarms.map(alarm => `
            <tr>
                <td>
                    <span class="priority-badge priority-${alarm.priority.toLowerCase()}">
                        ${alarm.priority}
                    </span>
                </td>
                <td>${alarm.plc}</td>
                <td>${alarm.tag_name}</td>
                <td>${alarm.message}</td>
                <td>${alarm.value}</td>
                <td>${this.formatDateTime(alarm.alarm_time)}</td>
                <td>
                    <span class="status-badge ${alarm.ack_time ? 'status-acknowledged' : 'status-active'}">
                        ${alarm.ack_time ? 'Acknowledged' : 'Active'}
                    </span>
                </td>
                <td>
                    ${!alarm.ack_time ? `
                        <button class="btn btn-success btn-sm" onclick="alarmManager.acknowledgeAlarm(${alarm.id})">
                            ✓ Ack
                        </button>
                    ` : `
                        <span class="ack-info">By: ${alarm.ack_by}</span>
                    `}
                </td>
            </tr>
        `).join('');
    }

    updateTransitionTable() {
        const tbody = document.getElementById('transition-table-body');
        
        if (this.transitions.length === 0) {
            tbody.innerHTML = '<tr class="no-transitions"><td colspan="6">No transitions for today</td></tr>';
            return;
        }

        tbody.innerHTML = this.transitions.map(transition => `
            <tr>
                <td>${transition.date}</td>
                <td>${transition.tag_name}</td>
                <td>${transition.message}</td>
                <td>${this.formatTime(transition.on_time)}</td>
                <td>${this.formatTime(transition.off_time)}</td>
                <td class="duration-cell">${this.formatDuration(transition.duration_seconds)}</td>
            </tr>
        `).join('');
    }

    acknowledgeAlarm(alarmId) {
        this.currentAlarmId = alarmId;
        document.getElementById('ack-alarm-modal').style.display = 'block';
        document.getElementById('ack-by').focus();
    }

    async acknowledgeAllAlarms() {
        const unacknowledgedAlarms = this.alarms.filter(alarm => !alarm.ack_time);
        
        if (unacknowledgedAlarms.length === 0) {
            this.showInfo('No unacknowledged alarms to acknowledge');
            return;
        }

        const operator = prompt('Enter your name to acknowledge all alarms:');
        if (!operator) return;

        for (const alarm of unacknowledgedAlarms) {
            try {
                await this.doAcknowledgeAlarm(alarm.id, operator, 'Bulk acknowledgment');
            } catch (error) {
                console.error(`Failed to acknowledge alarm ${alarm.id}:`, error);
            }
        }

        this.showSuccess(`Acknowledged ${unacknowledgedAlarms.length} alarms`);
        this.loadActiveAlarms();
        this.loadAlarmSummary();
    }

    async submitAcknowledgment() {
        const ackBy = document.getElementById('ack-by').value.trim();
        const comment = document.getElementById('ack-comment').value.trim();

        if (!ackBy) {
            this.showError('Please enter your name');
            return;
        }

        try {
            await this.doAcknowledgeAlarm(this.currentAlarmId, ackBy, comment);
            this.showSuccess('Alarm acknowledged successfully');
            this.closeModal();
            this.loadActiveAlarms();
            this.loadAlarmSummary();
        } catch (error) {
            this.showError('Failed to acknowledge alarm: ' + error.message);
        }
    }

    async doAcknowledgeAlarm(alarmId, ackBy, comment) {
        const response = await fetch(`/api/v1/alarms/${alarmId}/acknowledge`, {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json'
            },
            body: JSON.stringify({
                ack_by: ackBy,
                comment: comment
            })
        });

        if (!response.ok) {
            const error = await response.json();
            throw new Error(error.error || 'Failed to acknowledge alarm');
        }

        return response.json();
    }

    closeModal() {
        document.getElementById('ack-alarm-modal').style.display = 'none';
        document.getElementById('ack-alarm-form').reset();
        this.currentAlarmId = null;
    }

    formatDateTime(dateTimeStr) {
        return new Date(dateTimeStr).toLocaleString();
    }

    formatTime(timeStr) {
        return new Date(timeStr).toLocaleTimeString();
    }

    formatDuration(seconds) {
        if (seconds < 60) {
            return `${seconds.toFixed(1)}s`;
        } else if (seconds < 3600) {
            const minutes = Math.floor(seconds / 60);
            const remainingSeconds = Math.floor(seconds % 60);
            return `${minutes}m ${remainingSeconds}s`;
        } else {
            const hours = Math.floor(seconds / 3600);
            const minutes = Math.floor((seconds % 3600) / 60);
            return `${hours}h ${minutes}m`;
        }
    }

    showError(message) {
        this.showNotification(message, 'error');
    }

    showSuccess(message) {
        this.showNotification(message, 'success');
    }

    showInfo(message) {
        this.showNotification(message, 'info');
    }

    showNotification(message, type = 'info') {
        // Create notification element
        const notification = document.createElement('div');
        notification.className = `notification notification-${type}`;
        notification.textContent = message;
        
        // Style the notification
        Object.assign(notification.style, {
            position: 'fixed',
            top: '20px',
            right: '20px',
            padding: '12px 20px',
            borderRadius: '6px',
            color: 'white',
            fontWeight: '500',
            zIndex: '9999',
            maxWidth: '400px',
            boxShadow: '0 4px 12px rgba(0, 0, 0, 0.3)'
        });

        switch (type) {
            case 'error':
                notification.style.background = '#e53e3e';
                break;
            case 'success':
                notification.style.background = '#38a169';
                break;
            default:
                notification.style.background = '#3182ce';
        }

        document.body.appendChild(notification);

        // Remove after 5 seconds
        setTimeout(() => {
            if (notification.parentNode) {
                notification.parentNode.removeChild(notification);
            }
        }, 5000);
    }
}

// Initialize alarm manager when page loads
let alarmManager;
document.addEventListener('DOMContentLoaded', () => {
    alarmManager = new AlarmManager();
});

// Update page title for alarms page
document.addEventListener('pageChanged', (e) => {
    if (e.detail.page === 'alarms') {
        document.getElementById('page-title').textContent = 'Alarm Management';
        alarmManager.loadAlarmSummary();
        alarmManager.loadActiveAlarms();
        alarmManager.loadStateTransitions();
    }
});