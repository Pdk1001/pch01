// production.js - Production data handling for the dashboard

class ProductionManager {
    constructor() {
        this.refreshInterval = null;
        this.refreshRate = 30000; // 30 seconds
        this.dayNames = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];
        this.initializeEventListeners();
        this.initializeReportDate();
    }

    /**
     * Convert shift day index to day name
     */
    getDayName(index) {
        if (index >= 0 && index <= 6) {
            return this.dayNames[index];
        }
        return 'Unknown';
    }

    /**
     * Convert seconds to hours and minutes format
     */
    formatTime(seconds) {
        if (!seconds || seconds === 0) return "0h 0m";
        
        const hours = Math.floor(seconds / 3600);
        const minutes = Math.floor((seconds % 3600) / 60);
        return `${hours}h ${minutes}m`;
    }

    /**
     * Calculate efficiency percentage
     */
    calculateEfficiency(runtimeSeconds, downtimeSeconds) {
        const total = runtimeSeconds + downtimeSeconds;
        if (total === 0) return 0;
        return Math.round((runtimeSeconds / total) * 100);
    }

    initializeEventListeners() {
        // Production page refresh button
        const refreshBtn = document.getElementById('refresh-production');
        if (refreshBtn) {
            refreshBtn.addEventListener('click', () => this.refreshProductionData());
        }

        // Snapshots refresh button
        const snapshotsBtn = document.getElementById('refresh-snapshots');
        if (snapshotsBtn) {
            snapshotsBtn.addEventListener('click', () => this.refreshSnapshots());
        }

        // Report generation
        const generateBtn = document.getElementById('generate-report');
        if (generateBtn) {
            generateBtn.addEventListener('click', () => this.generateReport());
        }

        // Export report
        const exportBtn = document.getElementById('export-report');
        if (exportBtn) {
            exportBtn.addEventListener('click', () => this.exportReport());
        }

        // Timeline range change
        const timelineRange = document.getElementById('timeline-range');
        if (timelineRange) {
            timelineRange.addEventListener('change', () => this.refreshSnapshots());
        }
    }

    initializeReportDate() {
        const dateInput = document.getElementById('report-date');
        if (dateInput) {
            // Set to today's date
            const today = new Date().toISOString().split('T')[0];
            dateInput.value = today;
        }
    }

    startAutoRefresh() {
        console.log('🔄 Starting production auto-refresh');
        this.stopAutoRefresh();
        this.refreshInterval = setInterval(() => {
            if (this.isProductionPageActive()) {
                console.log('🔄 Auto-refreshing production data...');
                this.refreshProductionData();
            }
        }, this.refreshRate);
        
        // Initial load
        if (this.isProductionPageActive()) {
            console.log('🔄 Loading initial production data...');
            this.refreshProductionData();
        }
    }

    stopAutoRefresh() {
        if (this.refreshInterval) {
            clearInterval(this.refreshInterval);
            this.refreshInterval = null;
        }
    }

    isProductionPageActive() {
        const productionPage = document.getElementById('production-page');
        return productionPage && !productionPage.classList.contains('hidden');
    }

    async refreshProductionData() {
        console.log('📊 Fetching production data from API...');
        try {
            const response = await fetch('/api/v1/production/summary');
            console.log('📊 API response status:', response.status);
            const result = await response.json();
            console.log('📊 API result:', result);
            
            if (result.success && result.data) {
                console.log('✅ Production data received, updating display...');
                this.updateProductionSummary(result.data);
            } else {
                console.error('❌ Failed to fetch production summary:', result.error);
                this.showError('Failed to load production data');
            }
        } catch (error) {
            console.error('❌ Error fetching production data:', error);
            this.showError('Connection error while loading production data');
        }

        // Also refresh snapshots
        this.refreshSnapshots();
    }

    updateProductionSummary(data) {
        console.log('Updating production summary with data:', data);
        
        // Update shift day name
        const dayName = this.getDayName(data.current_shift_day);
        this.updateElement('shift-day-name', `${dayName} (Index: ${data.current_shift_day})`);

        // Update status badges
        this.updateEquipmentStatus('vp1', data.vp1_status);
        this.updateEquipmentStatus('vp2', data.vp2_status);

        // Get snapshot data
        const snapshot = data.last_snapshot || {};

        // Update VP1 Day Shift
        const vp1DayRuntime = snapshot.vp1_day_shift_runtime || 0;
        const vp1DayDowntime = snapshot.vp1_day_shift_downtime || 0;
        const vp1DayPouches = snapshot.vp1_day_shift_pouches || 0;
        const vp1DayEfficiency = this.calculateEfficiency(vp1DayRuntime, vp1DayDowntime);

        this.updateElement('vp1-day-runtime', this.formatTime(vp1DayRuntime));
        this.updateElement('vp1-day-downtime', this.formatTime(vp1DayDowntime));
        this.updateElement('vp1-day-efficiency', `${vp1DayEfficiency}%`);
        this.updateElement('vp1-day-pouches', this.formatNumber(vp1DayPouches));

        // Update VP1 Night Shift
        const vp1NightRuntime = snapshot.vp1_night_shift_runtime || 0;
        const vp1NightDowntime = snapshot.vp1_night_shift_downtime || 0;
        const vp1NightPouches = snapshot.vp1_night_shift_pouches || 0;
        const vp1NightEfficiency = this.calculateEfficiency(vp1NightRuntime, vp1NightDowntime);

        this.updateElement('vp1-night-runtime', this.formatTime(vp1NightRuntime));
        this.updateElement('vp1-night-downtime', this.formatTime(vp1NightDowntime));
        this.updateElement('vp1-night-efficiency', `${vp1NightEfficiency}%`);
        this.updateElement('vp1-night-pouches', this.formatNumber(vp1NightPouches));

        // Update VP1 Totals
        const vp1TotalRuntime = vp1DayRuntime + vp1NightRuntime;
        const vp1TotalDowntime = vp1DayDowntime + vp1NightDowntime;
        const vp1TotalPouches = vp1DayPouches + vp1NightPouches;
        const vp1TotalEfficiency = this.calculateEfficiency(vp1TotalRuntime, vp1TotalDowntime);
        const vp1PouchesPerHour = vp1TotalRuntime > 0 ? Math.round((vp1TotalPouches / vp1TotalRuntime) * 3600) : 0;

        this.updateElement('vp1-total-runtime', this.formatTime(vp1TotalRuntime));
        this.updateElement('vp1-total-pouches', this.formatNumber(vp1TotalPouches));
        this.updateElement('vp1-total-efficiency', `${vp1TotalEfficiency}%`);
        this.updateElement('vp1-pouches-per-hour', this.formatNumber(vp1PouchesPerHour));

        // Update VP2 Day Shift
        const vp2DayRuntime = snapshot.vp2_day_shift_runtime || 0;
        const vp2DayDowntime = snapshot.vp2_day_shift_downtime || 0;
        const vp2DayPouches = snapshot.vp2_day_shift_pouches || 0;
        const vp2DayEfficiency = this.calculateEfficiency(vp2DayRuntime, vp2DayDowntime);

        this.updateElement('vp2-day-runtime', this.formatTime(vp2DayRuntime));
        this.updateElement('vp2-day-downtime', this.formatTime(vp2DayDowntime));
        this.updateElement('vp2-day-efficiency', `${vp2DayEfficiency}%`);
        this.updateElement('vp2-day-pouches', this.formatNumber(vp2DayPouches));

        // Update VP2 Night Shift
        const vp2NightRuntime = snapshot.vp2_night_shift_runtime || 0;
        const vp2NightDowntime = snapshot.vp2_night_shift_downtime || 0;
        const vp2NightPouches = snapshot.vp2_night_shift_pouches || 0;
        const vp2NightEfficiency = this.calculateEfficiency(vp2NightRuntime, vp2NightDowntime);

        this.updateElement('vp2-night-runtime', this.formatTime(vp2NightRuntime));
        this.updateElement('vp2-night-downtime', this.formatTime(vp2NightDowntime));
        this.updateElement('vp2-night-efficiency', `${vp2NightEfficiency}%`);
        this.updateElement('vp2-night-pouches', this.formatNumber(vp2NightPouches));

        // Update VP2 Totals
        const vp2TotalRuntime = vp2DayRuntime + vp2NightRuntime;
        const vp2TotalDowntime = vp2DayDowntime + vp2NightDowntime;
        const vp2TotalPouches = vp2DayPouches + vp2NightPouches;
        const vp2TotalEfficiency = this.calculateEfficiency(vp2TotalRuntime, vp2TotalDowntime);
        const vp2PouchesPerHour = vp2TotalRuntime > 0 ? Math.round((vp2TotalPouches / vp2TotalRuntime) * 3600) : 0;

        this.updateElement('vp2-total-runtime', this.formatTime(vp2TotalRuntime));
        this.updateElement('vp2-total-pouches', this.formatNumber(vp2TotalPouches));
        this.updateElement('vp2-total-efficiency', `${vp2TotalEfficiency}%`);
        this.updateElement('vp2-pouches-per-hour', this.formatNumber(vp2PouchesPerHour));

        // Update Combined Totals (use combined runtime from both equipment)
        const combinedDayPouches = vp1DayPouches + vp2DayPouches;
        const combinedNightPouches = vp1NightPouches + vp2NightPouches;
        const combinedTotalPouches = vp1TotalPouches + vp2TotalPouches;
        const combinedTotalRuntime = vp1TotalRuntime + vp2TotalRuntime;
        const combinedPouchesPerHour = combinedTotalRuntime > 0 ? Math.round((combinedTotalPouches / combinedTotalRuntime) * 3600) : 0;

        this.updateElement('combined-day-pouches', this.formatNumber(combinedDayPouches));
        this.updateElement('combined-night-pouches', this.formatNumber(combinedNightPouches));
        this.updateElement('combined-total-pouches', this.formatNumber(combinedTotalPouches));
        this.updateElement('combined-pouches-per-hour', this.formatNumber(combinedPouchesPerHour));

        // Update last update time
        if (data.last_update) {
            const lastUpdate = new Date(data.last_update);
            const timeStr = lastUpdate.toLocaleTimeString();
            this.updateElement('production-last-update', timeStr);
        }
    }

    updateEquipmentStatus(equipment, status) {
        const statusElement = document.getElementById(`${equipment}-production-status`);
        const dotElement = document.getElementById(`${equipment}-status-dot`);
        const badgeElement = document.getElementById(`${equipment}-status-badge`);

        if (statusElement) {
            statusElement.textContent = status || 'UNKNOWN';
        }

        if (dotElement) {
            dotElement.className = 'status-dot';
            if (status === 'RUNNING') {
                dotElement.classList.add('running');
            } else if (status === 'STOPPED') {
                dotElement.classList.add('stopped');
            } else {
                dotElement.classList.add('unknown');
            }
        }

        if (badgeElement) {
            badgeElement.className = 'status-badge';
            if (status === 'RUNNING') {
                badgeElement.classList.add('status-running');
            } else if (status === 'STOPPED') {
                badgeElement.classList.add('status-stopped');
            } else {
                badgeElement.classList.add('status-unknown');
            }
        }
    }

    async refreshSnapshots() {
        try {
            const timelineRange = document.getElementById('timeline-range');
            const limit = timelineRange ? parseInt(timelineRange.value) : 24;
            
            const response = await fetch(`/api/v1/production/snapshots?limit=${limit}`);
            const result = await response.json();
            
            if (result.success && result.data) {
                this.updateSnapshotsTable(result.data);
            } else {
                console.error('Failed to fetch production snapshots:', result.error);
            }
        } catch (error) {
            console.error('Error fetching production snapshots:', error);
        }
    }

    updateSnapshotsTable(snapshots) {
        const tableBody = document.getElementById('snapshot-table-body');
        if (!tableBody) return;

        if (snapshots.length === 0) {
            tableBody.innerHTML = '<tr class="no-snapshots"><td colspan="7">No production data available</td></tr>';
            return;
        }

        let html = '';
        snapshots.forEach(snapshot => {
            const timestamp = new Date(snapshot.timestamp);
            const timeStr = timestamp.toLocaleString();
            const dayName = this.getDayName(snapshot.shift_day_index);
            
            const vp1Day = snapshot.vp1_day_shift_pouches || 0;
            const vp1Night = snapshot.vp1_night_shift_pouches || 0;
            const vp2Day = snapshot.vp2_day_shift_pouches || 0;
            const vp2Night = snapshot.vp2_night_shift_pouches || 0;
            const total = vp1Day + vp1Night + vp2Day + vp2Night;

            html += `
                <tr>
                    <td>${timeStr}</td>
                    <td>${dayName}</td>
                    <td>${this.formatNumber(vp1Day)}</td>
                    <td>${this.formatNumber(vp1Night)}</td>
                    <td>${this.formatNumber(vp2Day)}</td>
                    <td>${this.formatNumber(vp2Night)}</td>
                    <td><strong>${this.formatNumber(total)}</strong></td>
                </tr>
            `;
        });

        tableBody.innerHTML = html;
    }

    async generateReport() {
        const reportType = document.getElementById('report-type').value;
        const reportDate = document.getElementById('report-date').value;
        
        try {
            let endpoint = `/api/v1/production/reports/${reportType}`;
            if (reportType === 'daily' && reportDate) {
                endpoint += `?date=${reportDate}`;
            }

            const response = await fetch(endpoint);
            const result = await response.json();
            
            if (result.success && result.data) {
                this.displayReport(reportType, result.data);
            } else {
                console.error('Failed to generate report:', result.error);
                this.showError('Failed to generate report');
            }
        } catch (error) {
            console.error('Error generating report:', error);
            this.showError('Connection error while generating report');
        }
    }

    displayReport(reportType, data) {
        const container = document.getElementById('report-container');
        const title = document.getElementById('report-title');
        const generatedTime = document.getElementById('report-generated-time');
        
        if (title) {
            title.textContent = reportType === 'daily' ? 'Daily Production Report' : 'Weekly Production Report';
        }
        
        if (generatedTime) {
            generatedTime.textContent = `Generated: ${new Date().toLocaleString()}`;
        }

        if (reportType === 'daily') {
            container.innerHTML = this.generateDailyReportHTML(data);
        } else {
            container.innerHTML = this.generateWeeklyReportHTML(data);
        }
    }

    generateDailyReportHTML(data) {
        return `
            <div class="report-content">
                <div class="report-header">
                    <h3>Daily Report - ${data.date}</h3>
                    <div class="report-meta">
                        <span>Shift Day: ${data.shift_day}</span>
                        <span>Last Update: ${new Date(data.last_update).toLocaleString()}</span>
                    </div>
                </div>

                <div class="report-section">
                    <h4>Equipment Status</h4>
                    <div class="status-grid">
                        <div class="status-item">
                            <span class="status-label">VP1:</span>
                            <span class="status-badge ${data.vp1_status.toLowerCase()}">${data.vp1_status}</span>
                        </div>
                        <div class="status-item">
                            <span class="status-label">VP2:</span>
                            <span class="status-badge ${data.vp2_status.toLowerCase()}">${data.vp2_status}</span>
                        </div>
                    </div>
                </div>

                <div class="report-section">
                    <h4>Production Summary</h4>
                    <div class="production-grid">
                        <div class="production-item">
                            <span class="production-label">VP1 Day Shift:</span>
                            <span class="production-value">${this.formatNumber(data.production_summary.vp1_day_pouches)} pouches</span>
                        </div>
                        <div class="production-item">
                            <span class="production-label">VP1 Night Shift:</span>
                            <span class="production-value">${this.formatNumber(data.production_summary.vp1_night_pouches)} pouches</span>
                        </div>
                        <div class="production-item">
                            <span class="production-label">VP2 Day Shift:</span>
                            <span class="production-value">${this.formatNumber(data.production_summary.vp2_day_pouches)} pouches</span>
                        </div>
                        <div class="production-item">
                            <span class="production-label">VP2 Night Shift:</span>
                            <span class="production-value">${this.formatNumber(data.production_summary.vp2_night_pouches)} pouches</span>
                        </div>
                        <div class="production-item total">
                            <span class="production-label">Total Pouches:</span>
                            <span class="production-value">${this.formatNumber(data.production_summary.total_pouches)} pouches</span>
                        </div>
                    </div>
                </div>

                <div class="report-section">
                    <h4>Time Analysis</h4>
                    <div class="time-grid">
                        <div class="time-item">
                            <span class="time-label">Total Runtime:</span>
                            <span class="time-value">${(data.time_summary.total_runtime_hours || 0).toFixed(1)} hours</span>
                        </div>
                        <div class="time-item">
                            <span class="time-label">Total Downtime:</span>
                            <span class="time-value">${(data.time_summary.total_downtime_hours || 0).toFixed(1)} hours</span>
                        </div>
                        <div class="time-item">
                            <span class="time-label">Efficiency:</span>
                            <span class="time-value">${(data.time_summary.efficiency_percent || 0).toFixed(1)}%</span>
                        </div>
                    </div>
                </div>
            </div>
        `;
    }

    generateWeeklyReportHTML(data) {
        return `
            <div class="report-content">
                <div class="report-header">
                    <h3>Weekly Production Report</h3>
                    <div class="report-meta">
                        <span>Days Analyzed: ${data.days_analyzed}</span>
                        <span>Generated: ${new Date().toLocaleString()}</span>
                    </div>
                </div>

                <div class="report-section">
                    <h4>Weekly Summary</h4>
                    <div class="weekly-grid">
                        <div class="weekly-item">
                            <span class="weekly-label">Total Pouches:</span>
                            <span class="weekly-value">${this.formatNumber(data.week_summary.total_pouches)} pouches</span>
                        </div>
                        <div class="weekly-item">
                            <span class="weekly-label">Average per Day:</span>
                            <span class="weekly-value">${this.formatNumber(Math.round(data.week_summary.average_pouches_per_day))} pouches</span>
                        </div>
                        <div class="weekly-item">
                            <span class="weekly-label">Total Runtime:</span>
                            <span class="weekly-value">${(data.week_summary.total_runtime_hours || 0).toFixed(1)} hours</span>
                        </div>
                        <div class="weekly-item">
                            <span class="weekly-label">Total Downtime:</span>
                            <span class="weekly-value">${(data.week_summary.total_downtime_hours || 0).toFixed(1)} hours</span>
                        </div>
                        <div class="weekly-item">
                            <span class="weekly-label">Overall Efficiency:</span>
                            <span class="weekly-value">${(data.week_summary.efficiency_percent || 0).toFixed(1)}%</span>
                        </div>
                    </div>
                </div>

                <div class="report-section">
                    <h4>Daily Breakdown</h4>
                    <div class="daily-breakdown">
                        ${data.daily_breakdown.map(day => `
                            <div class="day-item">
                                <div class="day-header">
                                    <strong>${day.date}</strong>
                                    <span class="day-efficiency">${(day.efficiency_percent || 0).toFixed(1)}% efficiency</span>
                                </div>
                                <div class="day-details">
                                    <span>${this.formatNumber(day.total_pouches)} pouches</span>
                                    <span>${(day.total_runtime / 3600).toFixed(1)}h runtime</span>
                                    <span>${(day.total_downtime / 3600).toFixed(1)}h downtime</span>
                                </div>
                            </div>
                        `).join('')}
                    </div>
                </div>
            </div>
        `;
    }

    exportReport() {
        const reportContainer = document.getElementById('report-container');
        const reportTitle = document.getElementById('report-title').textContent;
        
        if (!reportContainer || reportContainer.querySelector('.report-placeholder')) {
            this.showError('No report to export. Generate a report first.');
            return;
        }

        // Create a simple text export
        const reportContent = reportContainer.textContent;
        const blob = new Blob([reportContent], { type: 'text/plain' });
        const url = window.URL.createObjectURL(blob);
        
        const a = document.createElement('a');
        a.href = url;
        a.download = `${reportTitle}_${new Date().toISOString().split('T')[0]}.txt`;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        window.URL.revokeObjectURL(url);
    }

    // Utility methods
    updateElement(id, value) {
        const element = document.getElementById(id);
        if (element) {
            element.textContent = value;
        }
    }

    updateStatusColor(elementId, status) {
        const element = document.getElementById(elementId);
        if (!element) return;

        element.className = 'status-value';
        if (status === 'RUNNING') {
            element.classList.add('running');
        } else if (status === 'STOPPED') {
            element.classList.add('stopped');
        } else {
            element.classList.add('unknown');
        }
    }

    getStatusText(running, stopped) {
        if (running) return 'RUNNING';
        if (stopped) return 'STOPPED';
        return 'UNKNOWN';
    }

    formatNumber(num) {
        return new Intl.NumberFormat().format(num);
    }

    showError(message) {
        console.error(message);
        // You could add a toast notification here
    }
}

// Initialize production manager when DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    window.productionManager = new ProductionManager();
});

// Export for use in other scripts
if (typeof module !== 'undefined' && module.exports) {
    module.exports = ProductionManager;
}