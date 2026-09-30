// production.js - Production data handling for the dashboard
console.log('📊 production.js FILE LOADED - Start parsing...');

class ProductionManager {
    constructor() {
        this.refreshInterval = null;
        this.refreshRate = 30000; // 30 seconds
        this.dayNames = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];
        // Hardcoded server IP for API access (dev machine dashboard -> server APIs)
        this.downtimeApiBase = `http://10.109.10.8:8083/api/downtime`;
        this.reportingApiBase = `http://10.109.10.8:8084/api/production`;
        
        // Report data storage for export
        this.currentReportData = null;
        this.currentReportType = null;
        
        // Chart instances
        this.charts = {
            shiftDistribution: null,
            equipmentContribution: null,
            vp1Efficiency: null,
            vp2Efficiency: null,
            combinedEfficiency: null,
            sevenDayTrend: null
        };
        
        this.initializeEventListeners();
        this.initializeReportDate();
        this.initializeCharts();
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
     * Convert hours (decimal) to hours and minutes format
     */
    formatTimeHours(hours) {
        if (!hours || hours === 0) return "0h 0m";
        
        // If value seems too large, it might be in seconds or milliseconds - auto-convert
        let convertedHours = hours;
        if (hours > 1000) {
            // Likely seconds or milliseconds
            if (hours > 86400) {
                // Probably milliseconds (> 24 hours worth of seconds would be 86400)
                convertedHours = hours / 3600000;
                console.warn(`⚠️ Converted ${hours}ms to ${convertedHours.toFixed(2)} hours`);
            } else {
                // Probably seconds
                convertedHours = hours / 3600;
                console.warn(`⚠️ Converted ${hours}s to ${convertedHours.toFixed(2)} hours`);
            }
        }
        
        const wholeHours = Math.floor(convertedHours);
        const minutes = Math.round((convertedHours - wholeHours) * 60);
        return `${wholeHours}h ${minutes}m`;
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
        console.log('📊 ProductionManager: Initializing event listeners...');
        
        // Production page refresh button
        const refreshBtn = document.getElementById('refresh-production');
        if (refreshBtn) {
            refreshBtn.addEventListener('click', () => this.refreshProductionData());
            console.log('📊 Attached: refresh-production button');
        }

        // Snapshots refresh button
        const snapshotsBtn = document.getElementById('refresh-snapshots');
        if (snapshotsBtn) {
            snapshotsBtn.addEventListener('click', () => this.refreshSnapshots());
            console.log('📊 Attached: refresh-snapshots button');
        }

        // Report generation
        const generateBtn = document.getElementById('generate-report');
        if (generateBtn) {
            generateBtn.addEventListener('click', () => this.generateReport());
            console.log('📊 Attached: generate-report button');
        } else {
            console.error('📊 ERROR: generate-report button not found!');
        }

        // Export report
        const exportBtn = document.getElementById('export-report');
        if (exportBtn) {
            exportBtn.addEventListener('click', () => this.exportReport());
            console.log('📊 Attached: export-report button');
        } else {
            console.error('📊 ERROR: export-report button not found!');
        }

        // Timeline range change
        const timelineRange = document.getElementById('timeline-range');
        if (timelineRange) {
            timelineRange.addEventListener('change', () => this.refreshSnapshots());
        }
        
        console.log('📊 ProductionManager: Event listeners initialized');
    }

    initializeReportDate() {
        const dateInput = document.getElementById('report-date');
        if (dateInput) {
            // Set to today's date
            const today = new Date().toISOString().split('T')[0];
            dateInput.value = today;
        }
    }

    /**
     * Initialize all production charts
     */
    initializeCharts() {
        console.log('📊 Initializing production charts...');
        
        // Only initialize if we're on the production page
        if (!document.getElementById('production-page')) {
            return;
        }
        
        try {
            // Initialize pie charts using Chart.js
            if (document.getElementById('shiftDistributionChart')) {
                this.charts.shiftDistribution = window.ChartUtils.createPieChart(
                    'shiftDistributionChart',
                    ['Day Shift', 'Night Shift'],
                    [0, 0], // Initial data
                    ['#FDB813', '#4A90E2'], // Sun yellow, Moon blue
                    'Shift Pouch Distribution'
                );
            }

            // Initialize monthly efficiency heatmap (ApexCharts)
            if (document.getElementById('monthlyEfficiencyHeatmap')) {
                this.charts.monthlyHeatmap = window.ChartUtils.createHeatmapChart(
                    'monthlyEfficiencyHeatmap',
                    [], // Series data
                    [], // Categories (dates)
                    'Monthly Efficiency Calendar'
                );
            }
            
            if (document.getElementById('equipmentContributionChart')) {
                this.charts.equipmentContribution = window.ChartUtils.createPieChart(
                    'equipmentContributionChart',
                    ['VP1', 'VP2'],
                    [0, 0], // Initial data
                    ['#28A745', '#FD7E14'], // VP1 green, VP2 orange
                    'Equipment Contribution'
                );
            }
            
            // Initialize gauges using ApexCharts
            if (document.getElementById('vp1EfficiencyGauge')) {
                this.charts.vp1Efficiency = window.ChartUtils.createGaugeChart(
                    'vp1EfficiencyGauge',
                    0, // Initial value
                    'VP1 Efficiency',
                    ['#28A745'] // Green
                );
            }
            
            if (document.getElementById('vp2EfficiencyGauge')) {
                this.charts.vp2Efficiency = window.ChartUtils.createGaugeChart(
                    'vp2EfficiencyGauge',
                    0, // Initial value
                    'VP2 Efficiency',
                    ['#FD7E14'] // Orange
                );
            }
            
            if (document.getElementById('combinedEfficiencyGauge')) {
                this.charts.combinedEfficiency = window.ChartUtils.createGaugeChart(
                    'combinedEfficiencyGauge',
                    0, // Initial value
                    'Combined',
                    ['#667eea'] // Purple
                );
            }
            
            // Initialize 7-day trend bar chart
            if (document.getElementById('sevenDayTrendChart')) {
                this.charts.sevenDayTrend = window.ChartUtils.createBarChart(
                    'sevenDayTrendChart',
                    [], // Labels will be populated on data load
                    [
                        {
                            label: 'VP1 Pouches',
                            data: [],
                            backgroundColor: '#28A745',
                            borderWidth: 1
                        },
                        {
                            label: 'VP2 Pouches',
                            data: [],
                            backgroundColor: '#FD7E14',
                            borderWidth: 1
                        }
                    ],
                    'Last 7 Days Production Comparison',
                    'Total Pouches'
                );
            }

            // Initialize hourly production line chart
            if (document.getElementById('hourlyProductionChart')) {
                this.charts.hourlyProduction = window.ChartUtils.createLineChart(
                    'hourlyProductionChart',
                    [], // Hour labels
                    [
                        {
                            label: 'VP1 (Cumulative)',
                            data: [],
                            borderColor: '#28A745',
                            backgroundColor: 'rgba(40,167,69,0.1)',
                            fill: true,
                            tension: 0.3
                        },
                        {
                            label: 'VP2 (Cumulative)',
                            data: [],
                            borderColor: '#FD7E14',
                            backgroundColor: 'rgba(253,126,20,0.1)',
                            fill: true,
                            tension: 0.3
                        }
                    ],
                    'Hourly Production (Today)',
                    'Cumulative Pouches'
                );
            }
            
            console.log('✓ Production charts initialized');
        } catch (error) {
            console.error('Error initializing charts:', error);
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
            this.refreshHourlyProduction();
            this.refreshMonthlyHeatmap();
        }
    }

    stopAutoRefresh() {
        if (this.refreshInterval) {
            clearInterval(this.refreshInterval);
            this.refreshInterval = null;
        }
        if (this.hourlyProductionInterval) {
            clearInterval(this.hourlyProductionInterval);
            this.hourlyProductionInterval = null;
        }
        if (this.monthlyHeatmapInterval) {
            clearInterval(this.monthlyHeatmapInterval);
            this.monthlyHeatmapInterval = null;
        }
    }
        /**
         * Fetch and update monthly efficiency heatmap
         * Updates on page load and every 30 minutes
         */
        async refreshMonthlyHeatmap() {
            if (!this.charts.monthlyHeatmap) return;
            try {
                const today = new Date();
                const dateStr = today.toISOString().split('T')[0];
                const response = await fetch(`/api/production/snapshots?days=30`);
                if (!response.ok) throw new Error('API error');
                const result = await response.json();
                if (!result.success || !result.data) throw new Error('No data');

                // Prepare heatmap data: group by week, days as columns
                // Expecting: result.data = [{date, vp1_efficiency, vp2_efficiency, combined_efficiency}, ...]
                const days = result.data;
                // Build a 5-week x 7-day grid (start from most recent Monday)
                const weeks = [];
                let week = [];
                let categories = [];
                let currentWeekDay = null;
                days.forEach((d, i) => {
                    const dateObj = new Date(d.date);
                    const dayOfWeek = dateObj.getDay(); // 0=Sun, 1=Mon, ...
                    if (i === 0) currentWeekDay = dayOfWeek;
                    if (week.length === 0 && dayOfWeek !== 1) {
                        // Pad start of first week if not Monday
                        for (let j = 1; j < dayOfWeek; j++) week.push(null);
                    }
                    week.push({
                        date: d.date,
                        efficiency: d.combined_efficiency
                    });
                    if (week.length === 7) {
                        weeks.push(week);
                        week = [];
                    }
                });
                if (week.length > 0) weeks.push(week);

                // Build series for ApexCharts heatmap
                const series = weeks.map((w, i) => ({
                    name: `Week ${i+1}`,
                    data: w.map(cell => cell ? Math.round(cell.efficiency) : null)
                }));
                // Build categories (dates for each day col)
                categories = ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'];

                window.ChartUtils.updateHeatmapChart(this.charts.monthlyHeatmap, series);
            } catch (err) {
                console.error('Error updating monthly efficiency heatmap:', err);
            }

            // Schedule next update in 30 minutes
            if (!this.monthlyHeatmapInterval) {
                this.monthlyHeatmapInterval = setInterval(() => this.refreshMonthlyHeatmap(), 30 * 60 * 1000);
            }
        }
    /**
     * Fetch and update hourly production line chart
     * Updates every 5 minutes
     */
    async refreshHourlyProduction() {
        if (!this.charts.hourlyProduction) return;
        try {
            const today = new Date();
            const dateStr = today.toISOString().split('T')[0];
            const response = await fetch(`/api/production/hourly?date=${dateStr}`);
            if (!response.ok) throw new Error('API error');
            const result = await response.json();
            if (!result.success || !result.data) throw new Error('No data');

            // Expecting: { hours: ["07:00", ...], vp1: [int], vp2: [int] }
            const hours = result.data.hours || [];
            const vp1 = result.data.vp1 || [];
            const vp2 = result.data.vp2 || [];

            window.ChartUtils.updateLineChart(this.charts.hourlyProduction, hours, [
                { data: vp1 },
                { data: vp2 }
            ]);
        } catch (err) {
            console.error('Error updating hourly production chart:', err);
        }

        // Schedule next update in 5 minutes
        if (!this.hourlyProductionInterval) {
            this.hourlyProductionInterval = setInterval(() => this.refreshHourlyProduction(), 5 * 60 * 1000);
        }
    }

    isProductionPageActive() {
        const productionPage = document.getElementById('production-page');
        return productionPage && !productionPage.classList.contains('hidden');
    }

    // Helper to add timeout to fetch requests
    fetchWithTimeout(url, timeout = 5000) {
        return Promise.race([
            fetch(url),
            new Promise((_, reject) => 
                setTimeout(() => reject(new Error('Request timeout')), timeout)
            )
        ]);
    }

    async refreshProductionData() {
        console.log('📊 Fetching most recent production day from Reporting API...');
        try {
            // Use server's Reporting API only
            const reportingResponse = await this.fetchWithTimeout(`${this.reportingApiBase}/latest`, 10000);
            
            if (!reportingResponse.ok) {
                throw new Error(`HTTP ${reportingResponse.status}: ${reportingResponse.statusText}`);
            }
            
            const reportingData = await reportingResponse.json();
            console.log('📊 Reporting API data:', reportingData);
            
            // Transform Reporting API format to Dashboard format
            const transformedData = this.transformReportingAPIData(reportingData, 'daily');
            console.log('✅ Production day data received, updating display...');
            this.updateProductionSummary(transformedData, reportingData);
        } catch (error) {
            console.error('❌ Error fetching production data:', error);
            this.showError(`Failed to load production data from server: ${error.message}`);
        }

        // Fetch downtime breakdown from downtime tracker API
        await this.refreshDowntimeBreakdown();

        // Also refresh snapshots
        this.refreshSnapshots();
    }

    async refreshDowntimeBreakdown() {
        console.log('⏸️ Fetching downtime breakdown...');
        try {
            const response = await fetch(`${this.downtimeApiBase}/summary/shift`);
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            const data = await response.json();
            console.log('✅ Downtime breakdown received:', data);
            this.updateDowntimeBreakdown(data);
        } catch (error) {
            console.error('❌ Error fetching downtime breakdown:', error);
            // Set placeholders if API fails
            this.updateDowntimeBreakdown(null);
        }
    }

    updateDowntimeBreakdown(data) {
        // Determine current shift
        const now = new Date();
        const hour = now.getHours();
        const shiftType = (hour >= 7 && hour < 19) ? 'Day Shift' : 'Night Shift';
        this.updateElement('current-shift-indicator', `${shiftType} (${now.toLocaleDateString()})`);

        if (!data || !data.equipment_stats) {
            // No data available - set defaults
            this.setDowntimeDefaults('vp1');
            this.setDowntimeDefaults('vp2');
            return;
        }

        // Process VP1 data
        const vp1Stats = data.equipment_stats.find(e => e.equipment === 'VP1');
        if (vp1Stats) {
            this.updateEquipmentDowntime('vp1', vp1Stats);
        } else {
            this.setDowntimeDefaults('vp1');
        }

        // Process VP2 data
        const vp2Stats = data.equipment_stats.find(e => e.equipment === 'VP2');
        if (vp2Stats) {
            this.updateEquipmentDowntime('vp2', vp2Stats);
        } else {
            this.setDowntimeDefaults('vp2');
        }
    }

    updateEquipmentDowntime(equipment, stats) {
        const prefix = equipment.toLowerCase();
        
        // Total downtime
        const totalMinutes = Math.round(stats.total_downtime_seconds / 60);
        this.updateElement(`${prefix}-shift-downtime-total`, `${totalMinutes} min`);

        // Short stoppages (1-10 minutes)
        const shortCount = stats.short_stoppages_count || 0;
        const shortMinutes = Math.round((stats.short_stoppages_seconds || 0) / 60);
        this.updateElement(`${prefix}-short-stoppages-count`, shortCount);
        this.updateElement(`${prefix}-short-stoppages-time`, `${shortMinutes} min`);

        // Significant stoppages (>10 minutes)
        const sigCount = stats.significant_stoppages_count || 0;
        const sigMinutes = Math.round((stats.significant_stoppages_seconds || 0) / 60);
        this.updateElement(`${prefix}-significant-stoppages-count`, sigCount);
        this.updateElement(`${prefix}-significant-stoppages-time`, `${sigMinutes} min`);

        // Acknowledgment stats
        const ackCount = stats.acknowledged_count || 0;
        const ackRate = stats.acknowledgment_rate || 0;
        this.updateElement(`${prefix}-acknowledged-count`, ackCount);
        this.updateElement(`${prefix}-ack-rate`, `${Math.round(ackRate)}%`);
    }

    setDowntimeDefaults(equipment) {
        const prefix = equipment.toLowerCase();
        this.updateElement(`${prefix}-shift-downtime-total`, '--');
        this.updateElement(`${prefix}-short-stoppages-count`, '0');
        this.updateElement(`${prefix}-short-stoppages-time`, '0 min');
        this.updateElement(`${prefix}-significant-stoppages-count`, '0');
        this.updateElement(`${prefix}-significant-stoppages-time`, '0 min');
        this.updateElement(`${prefix}-acknowledged-count`, '0');
        this.updateElement(`${prefix}-ack-rate`, '0%');
    }

    updateProductionSummary(data, reportingData = null) {
        console.log('Updating production summary with completed day data:', data);
        if (reportingData) {
            console.log('✅ Using Reporting API data for accurate efficiency calculations');
        }
        
        // Update with production day info (completed day from database)
        const dayName = this.getDayName(data.shift_day_index);
        const productionDate = new Date(data.date).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
        this.updateElement('shift-day-name', `${dayName} (${productionDate})`);

        // Update last update time to when report was generated
        const updateTime = new Date(data.created_at).toLocaleTimeString('en-US', { hour12: false });
        this.updateElement('production-last-update', updateTime);

        // Status badges not available in historical data - hide or set neutral
        this.updateEquipmentStatus('vp1', 'unknown');
        this.updateEquipmentStatus('vp2', 'unknown');

        // Use Reporting API data if available for accurate runtime/efficiency, otherwise use database values
        if (reportingData && reportingData.vp1 && reportingData.vp2) {
            this.updateFromReportingAPI(data, reportingData);
        } else {
            this.updateFromDatabaseValues(data);
        }
    }

    updateFromReportingAPI(data, reportingData) {
        // VP1 - Use reporting data for runtime/efficiency
        const vp1 = reportingData.vp1;
        const vp1DayPouches = data.production_summary.vp1_day_pouches || 0;
        const vp1NightPouches = data.production_summary.vp1_night_pouches || 0;
        
        // Day shift
        this.updateElement('vp1-day-runtime', this.formatTimeHours(vp1.day_shift.runtime_hours));
        this.updateElement('vp1-day-downtime', this.formatTimeHours(vp1.day_shift.downtime_hours));
        this.updateElement('vp1-day-efficiency', `${vp1.day_shift.efficiency_percent.toFixed(1)}%`);
        this.updateElement('vp1-day-pouches', this.formatNumber(vp1DayPouches));

        // Night shift
        this.updateElement('vp1-night-runtime', this.formatTimeHours(vp1.night_shift.runtime_hours));
        this.updateElement('vp1-night-downtime', this.formatTimeHours(vp1.night_shift.downtime_hours));
        this.updateElement('vp1-night-efficiency', `${vp1.night_shift.efficiency_percent.toFixed(1)}%`);
        this.updateElement('vp1-night-pouches', this.formatNumber(vp1NightPouches));

        // Totals
        this.updateElement('vp1-total-runtime', this.formatTimeHours(vp1.daily_totals.runtime_hours));
        this.updateElement('vp1-total-pouches', this.formatNumber(vp1.daily_totals.pouches));
        this.updateElement('vp1-total-efficiency', `${vp1.daily_totals.efficiency_percent.toFixed(1)}%`);
        this.updateElement('vp1-pouches-per-hour', this.formatNumber(Math.round(vp1.daily_totals.production_rate_per_hour)));

        // VP2 - Use reporting data for runtime/efficiency
        const vp2 = reportingData.vp2;
        const vp2DayPouches = data.production_summary.vp2_day_pouches || 0;
        const vp2NightPouches = data.production_summary.vp2_night_pouches || 0;
        
        console.log('🔍 VP2 runtime_hours values:', {
            day: vp2.day_shift.runtime_hours,
            night: vp2.night_shift.runtime_hours,
            total: vp2.daily_totals.runtime_hours
        });
        
        // Day shift
        this.updateElement('vp2-day-runtime', this.formatTimeHours(vp2.day_shift.runtime_hours));
        this.updateElement('vp2-day-downtime', this.formatTimeHours(vp2.day_shift.downtime_hours));
        this.updateElement('vp2-day-efficiency', `${vp2.day_shift.efficiency_percent.toFixed(1)}%`);
        this.updateElement('vp2-day-pouches', this.formatNumber(vp2DayPouches));

        // Night shift
        this.updateElement('vp2-night-runtime', this.formatTimeHours(vp2.night_shift.runtime_hours));
        this.updateElement('vp2-night-downtime', this.formatTimeHours(vp2.night_shift.downtime_hours));
        this.updateElement('vp2-night-efficiency', `${vp2.night_shift.efficiency_percent.toFixed(1)}%`);
        this.updateElement('vp2-night-pouches', this.formatNumber(vp2NightPouches));

        // Totals
        this.updateElement('vp2-total-runtime', this.formatTimeHours(vp2.daily_totals.runtime_hours));
        this.updateElement('vp2-total-pouches', this.formatNumber(vp2.daily_totals.pouches));
        this.updateElement('vp2-total-efficiency', `${vp2.daily_totals.efficiency_percent.toFixed(1)}%`);
        this.updateElement('vp2-pouches-per-hour', this.formatNumber(Math.round(vp2.daily_totals.production_rate_per_hour)));

        // Combined totals from facility summary
        const combinedDayPouches = vp1DayPouches + vp2DayPouches;
        const combinedNightPouches = vp1NightPouches + vp2NightPouches;
        const combinedEfficiency = reportingData.facility_summary.average_efficiency;
        
        // Calculate combined pouches per hour - sum of both equipment rates
        const totalPouches = reportingData.facility_summary.total_pouches;
        const totalRuntimeHours = vp1.daily_totals.runtime_hours + vp2.daily_totals.runtime_hours;
        console.log(`📊 Combined calculation: ${totalPouches} pouches / ${totalRuntimeHours.toFixed(2)} hours`);
        
        // Use weighted average of production rates instead of simple division
        const vp1Rate = vp1.daily_totals.production_rate_per_hour || 0;
        const vp2Rate = vp2.daily_totals.production_rate_per_hour || 0;
        const vp1Runtime = vp1.daily_totals.runtime_hours || 0;
        const vp2Runtime = vp2.daily_totals.runtime_hours || 0;
        
        // Weighted average: (vp1_rate * vp1_runtime + vp2_rate * vp2_runtime) / total_runtime
        const combinedPouchesPerHour = totalRuntimeHours > 0 
            ? Math.round((vp1Rate * vp1Runtime + vp2Rate * vp2Runtime) / totalRuntimeHours)
            : 0;
        
        this.updateElement('combined-day-pouches', this.formatNumber(combinedDayPouches));
        this.updateElement('combined-night-pouches', this.formatNumber(combinedNightPouches));
        this.updateElement('combined-total-pouches', this.formatNumber(totalPouches));
        this.updateElement('combined-pouches-per-hour', this.formatNumber(combinedPouchesPerHour));
        this.updateElement('combined-efficiency', `${combinedEfficiency.toFixed(1)}%`);
        
        // Update efficiency gauges
        if (this.charts.vp1Efficiency) {
            window.ChartUtils.updateGaugeChart(this.charts.vp1Efficiency, vp1.daily_totals.efficiency_percent);
            const runtime = this.formatTimeHours(vp1.daily_totals.runtime_hours);
            const downtime = this.formatTimeHours(vp1.daily_totals.downtime_hours);
            this.updateElement('vp1-gauge-label', `Runtime: ${runtime} | Downtime: ${downtime}`);
        }
        
        if (this.charts.vp2Efficiency) {
            window.ChartUtils.updateGaugeChart(this.charts.vp2Efficiency, vp2.daily_totals.efficiency_percent);
            const runtime = this.formatTimeHours(vp2.daily_totals.runtime_hours);
            const downtime = this.formatTimeHours(vp2.daily_totals.downtime_hours);
            this.updateElement('vp2-gauge-label', `Runtime: ${runtime} | Downtime: ${downtime}`);
        }
        
        if (this.charts.combinedEfficiency) {
            window.ChartUtils.updateGaugeChart(this.charts.combinedEfficiency, combinedEfficiency);
            const combinedRuntime = vp1.daily_totals.runtime_hours + vp2.daily_totals.runtime_hours;
            const combinedDowntime = vp1.daily_totals.downtime_hours + vp2.daily_totals.downtime_hours;
            const runtime = this.formatTimeHours(combinedRuntime);
            const downtime = this.formatTimeHours(combinedDowntime);
            this.updateElement('combined-gauge-label', `Runtime: ${runtime} | Downtime: ${downtime}`);
        }
        
        // Update pie charts
        if (this.charts.shiftDistribution) {
            window.ChartUtils.updatePieChart(this.charts.shiftDistribution, [vp1DayPouches + vp2DayPouches, vp1NightPouches + vp2NightPouches]);
        }
        if (this.charts.equipmentContribution) {
            window.ChartUtils.updatePieChart(this.charts.equipmentContribution, [vp1DayPouches + vp1NightPouches, vp2DayPouches + vp2NightPouches]);
        }
    }

    updateFromDatabaseValues(data) {
        console.warn('⚠️ Using database values - runtime/downtime may be incomplete');
        
        // Update VP1 Day Shift (from database fields)
        const vp1DayRuntime = data.vp1_day_shift_runtime || 0;
        const vp1DayDowntime = data.vp1_day_shift_downtime || 0;
        const vp1DayPouches = data.vp1_day_shift_pouches || 0;
        const vp1DayEfficiency = this.calculateEfficiency(vp1DayRuntime, vp1DayDowntime);

        this.updateElement('vp1-day-runtime', this.formatTime(vp1DayRuntime));
        this.updateElement('vp1-day-downtime', this.formatTime(vp1DayDowntime));
        this.updateElement('vp1-day-efficiency', `${vp1DayEfficiency.toFixed(1)}%`);
        this.updateElement('vp1-day-pouches', this.formatNumber(vp1DayPouches));

        // Update VP1 Night Shift (from database fields)
        const vp1NightRuntime = data.vp1_night_shift_runtime || 0;
        const vp1NightDowntime = data.vp1_night_shift_downtime || 0;
        const vp1NightPouches = data.vp1_night_shift_pouches || 0;
        const vp1NightEfficiency = this.calculateEfficiency(vp1NightRuntime, vp1NightDowntime);

        this.updateElement('vp1-night-runtime', this.formatTime(vp1NightRuntime));
        this.updateElement('vp1-night-downtime', this.formatTime(vp1NightDowntime));
        this.updateElement('vp1-night-efficiency', `${vp1NightEfficiency.toFixed(1)}%`);
        this.updateElement('vp1-night-pouches', this.formatNumber(vp1NightPouches));

        // Update VP1 Totals
        const vp1TotalRuntime = vp1DayRuntime + vp1NightRuntime;
        const vp1TotalDowntime = vp1DayDowntime + vp1NightDowntime;
        const vp1TotalPouches = vp1DayPouches + vp1NightPouches;
        const vp1TotalEfficiency = this.calculateEfficiency(vp1TotalRuntime, vp1TotalDowntime);
        const vp1PouchesPerHour = vp1TotalRuntime > 0 ? Math.round((vp1TotalPouches / vp1TotalRuntime) * 3600) : 0;

        this.updateElement('vp1-total-runtime', this.formatTime(vp1TotalRuntime));
        this.updateElement('vp1-total-pouches', this.formatNumber(vp1TotalPouches));
        this.updateElement('vp1-total-efficiency', `${vp1TotalEfficiency.toFixed(1)}%`);
        this.updateElement('vp1-pouches-per-hour', this.formatNumber(vp1PouchesPerHour));

        // Update VP2 Day Shift (from database fields)
        const vp2DayRuntime = data.vp2_day_shift_runtime || 0;
        const vp2DayDowntime = data.vp2_day_shift_downtime || 0;
        const vp2DayPouches = data.vp2_day_shift_pouches || 0;
        const vp2DayEfficiency = this.calculateEfficiency(vp2DayRuntime, vp2DayDowntime);

        this.updateElement('vp2-day-runtime', this.formatTime(vp2DayRuntime));
        this.updateElement('vp2-day-downtime', this.formatTime(vp2DayDowntime));
        this.updateElement('vp2-day-efficiency', `${vp2DayEfficiency.toFixed(1)}%`);
        this.updateElement('vp2-day-pouches', this.formatNumber(vp2DayPouches));

        // Update VP2 Night Shift (from database fields)
        const vp2NightRuntime = data.vp2_night_shift_runtime || 0;
        const vp2NightDowntime = data.vp2_night_shift_downtime || 0;
        const vp2NightPouches = data.vp2_night_shift_pouches || 0;
        const vp2NightEfficiency = this.calculateEfficiency(vp2NightRuntime, vp2NightDowntime);

        this.updateElement('vp2-night-runtime', this.formatTime(vp2NightRuntime));
        this.updateElement('vp2-night-downtime', this.formatTime(vp2NightDowntime));
        this.updateElement('vp2-night-efficiency', `${vp2NightEfficiency.toFixed(1)}%`);
        this.updateElement('vp2-night-pouches', this.formatNumber(vp2NightPouches));

        // Update VP2 Totals
        const vp2TotalRuntime = vp2DayRuntime + vp2NightRuntime;
        const vp2TotalDowntime = vp2DayDowntime + vp2NightDowntime;
        const vp2TotalPouches = vp2DayPouches + vp2NightPouches;
        const vp2TotalEfficiency = this.calculateEfficiency(vp2TotalRuntime, vp2TotalDowntime);
        const vp2PouchesPerHour = vp2TotalRuntime > 0 ? Math.round((vp2TotalPouches / vp2TotalRuntime) * 3600) : 0;

        this.updateElement('vp2-total-runtime', this.formatTime(vp2TotalRuntime));
        this.updateElement('vp2-total-pouches', this.formatNumber(vp2TotalPouches));
        this.updateElement('vp2-total-efficiency', `${vp2TotalEfficiency.toFixed(1)}%`);
        this.updateElement('vp2-pouches-per-hour', this.formatNumber(vp2PouchesPerHour));

        // Update Combined Totals
        const combinedDayPouches = vp1DayPouches + vp2DayPouches;
        const combinedNightPouches = vp1NightPouches + vp2NightPouches;
        const combinedTotalPouches = vp1TotalPouches + vp2TotalPouches;
        const combinedTotalRuntime = vp1TotalRuntime + vp2TotalRuntime;
        const combinedPouchesPerHour = combinedTotalRuntime > 0 ? Math.round((combinedTotalPouches / combinedTotalRuntime) * 3600) : 0;

        this.updateElement('combined-total-pouches', this.formatNumber(combinedTotalPouches));
        this.updateElement('combined-pouches-per-hour', this.formatNumber(combinedPouchesPerHour));
        
        // Update charts
        this.updateShiftDistributionChart(combinedDayPouches, combinedNightPouches);
        this.updateEquipmentContributionChart(vp1TotalPouches, vp2TotalPouches);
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

    /**
     * Update all production charts with new data
     */
    updateProductionCharts(data, calculated) {
        console.log('📊 Updating production charts...');
        
        try {
            // Update Shift Distribution Pie Chart
            if (this.charts.shiftDistribution) {
                const dayTotal = calculated.combinedDayPouches || 0;
                const nightTotal = calculated.combinedNightPouches || 0;
                window.ChartUtils.updatePieChart(this.charts.shiftDistribution, [dayTotal, nightTotal]);
            }
            
            // Update Equipment Contribution Pie Chart
            if (this.charts.equipmentContribution) {
                const vp1Total = calculated.vp1TotalPouches || 0;
                const vp2Total = calculated.vp2TotalPouches || 0;
                window.ChartUtils.updatePieChart(this.charts.equipmentContribution, [vp1Total, vp2Total]);
            }
            
            // Update VP1 Efficiency Gauge
            if (this.charts.vp1Efficiency) {
                window.ChartUtils.updateGaugeChart(this.charts.vp1Efficiency, calculated.vp1TotalEfficiency || 0);
                const runtime = this.formatTime(calculated.vp1TotalRuntime);
                const downtime = this.formatTime(calculated.vp1TotalDowntime);
                this.updateElement('vp1-gauge-label', `Runtime: ${runtime} | Downtime: ${downtime}`);
            }
            
            // Update VP2 Efficiency Gauge
            if (this.charts.vp2Efficiency) {
                window.ChartUtils.updateGaugeChart(this.charts.vp2Efficiency, calculated.vp2TotalEfficiency || 0);
                const runtime = this.formatTime(calculated.vp2TotalRuntime);
                const downtime = this.formatTime(calculated.vp2TotalDowntime);
                this.updateElement('vp2-gauge-label', `Runtime: ${runtime} | Downtime: ${downtime}`);
            }
            
            // Update Combined Efficiency Gauge
            if (this.charts.combinedEfficiency) {
                const combinedRuntime = calculated.vp1TotalRuntime + calculated.vp2TotalRuntime;
                const combinedDowntime = calculated.vp1TotalDowntime + calculated.vp2TotalDowntime;
                const combinedEfficiency = window.ChartUtils.calculateEfficiency(combinedRuntime, combinedDowntime);
                window.ChartUtils.updateGaugeChart(this.charts.combinedEfficiency, combinedEfficiency);
                const runtime = this.formatTime(combinedRuntime);
                const downtime = this.formatTime(combinedDowntime);
                this.updateElement('combined-gauge-label', `Runtime: ${runtime} | Downtime: ${downtime}`);
            }
            
            console.log('✓ Production charts updated');
        } catch (error) {
            console.error('Error updating charts:', error);
        }
    }

    async refreshSnapshots() {
        try {
            const timelineRange = document.getElementById('timeline-range');
            const limit = timelineRange ? parseInt(timelineRange.value) : 7;
            
            // Calculate date range for Reporting API
            const endDate = new Date().toISOString().split('T')[0];
            const startDateObj = new Date();
            startDateObj.setDate(startDateObj.getDate() - (limit - 1));
            const startDate = startDateObj.toISOString().split('T')[0];
            
            // Fetch from server's Reporting API
            const weeklyResponse = await this.fetchWithTimeout(
                `${this.reportingApiBase}/weekly?start_date=${startDate}&end_date=${endDate}`, 
                10000
            );
            
            if (!weeklyResponse.ok) {
                throw new Error(`HTTP ${weeklyResponse.status}: ${weeklyResponse.statusText}`);
            }
            
            const weeklyData = await weeklyResponse.json();
            console.log('📊 Weekly data from Reporting API:', weeklyData);
            
            // Transform daily_breakdown to match expected format
            if (weeklyData.daily_breakdown && weeklyData.daily_breakdown.length > 0) {
                this.updateSnapshotsTableFromReportingAPI(weeklyData.daily_breakdown);
            } else {
                console.error('No daily breakdown data available');
                this.updateSnapshotsTableFromReportingAPI([]);
            }
        } catch (error) {
            console.error('Error fetching weekly data from Reporting API:', error);
            this.showError(`Failed to load timeline data: ${error.message}`);
        }
    }

    updateSnapshotsTableFromReportingAPI(dailyBreakdown) {
        const tableBody = document.getElementById('snapshot-table-body');
        if (!tableBody) return;

        if (dailyBreakdown.length === 0) {
            tableBody.innerHTML = '<tr class="no-snapshots"><td colspan="7">No production days available.</td></tr>';
            return;
        }

        // Sort by date descending (latest on top)
        dailyBreakdown.sort((a, b) => new Date(b.date) - new Date(a.date));

        let html = '';
        dailyBreakdown.forEach((day) => {
            const dateObj = new Date(day.date + 'T00:00:00');
            const date = dateObj.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
            
            // Data from weekly API
            const vp1Pouches = day.vp1_pouches || 0;
            const vp1Efficiency = day.vp1_efficiency || 0;
            const vp2Pouches = day.vp2_pouches || 0;
            const vp2Efficiency = day.vp2_efficiency || 0;
            const totalPouches = vp1Pouches + vp2Pouches;
            const facilityEfficiency = day.facility_efficiency || 0;
            
            html += `
                <tr>
                    <td><strong>${date}</strong></td>
                    <td>${this.formatNumber(vp1Pouches)}</td>
                    <td>${vp1Efficiency.toFixed(1)}%</td>
                    <td>${this.formatNumber(vp2Pouches)}</td>
                    <td>${vp2Efficiency.toFixed(1)}%</td>
                    <td><strong>${this.formatNumber(totalPouches)}</strong></td>
                    <td><strong>${facilityEfficiency.toFixed(1)}%</strong></td>
                </tr>
            `;
        });

        tableBody.innerHTML = html;
    }

    updateSnapshotsTable(productionDays, reportingData = null) {
        const tableBody = document.getElementById('snapshot-table-body');
        if (!tableBody) return;

        if (productionDays.length === 0) {
            tableBody.innerHTML = '<tr class="no-snapshots"><td colspan="7">No production days available. Reports generate at 07:00 daily.</td></tr>';
            return;
        }

        let html = '';
        productionDays.forEach((day, index) => {
            const date = new Date(day.date).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
            const dayName = this.getDayName(day.shift_day_index);
            
            // Calculate totals
            const vp1Total = (day.vp1_day_shift_pouches || 0) + (day.vp1_night_shift_pouches || 0);
            const vp2Total = (day.vp2_day_shift_pouches || 0) + (day.vp2_night_shift_pouches || 0);
            
            // Use Reporting API data for most recent day if available, otherwise calculate from database
            let vp1Efficiency, vp2Efficiency;
            
            if (index === 0 && reportingData && reportingData.vp1 && reportingData.vp2) {
                // First row - use Reporting API calculated efficiency
                vp1Efficiency = reportingData.vp1.daily_totals.efficiency_percent;
                vp2Efficiency = reportingData.vp2.daily_totals.efficiency_percent;
                console.log(`✅ Using Reporting API efficiency for ${date}: VP1=${vp1Efficiency.toFixed(1)}%, VP2=${vp2Efficiency.toFixed(1)}%`);
            } else {
                // Calculate from database values
                const vp1Runtime = (day.vp1_day_shift_runtime || 0) + (day.vp1_night_shift_runtime || 0);
                const vp1Downtime = (day.vp1_day_shift_downtime || 0) + (day.vp1_night_shift_downtime || 0);
                vp1Efficiency = this.calculateEfficiency(vp1Runtime, vp1Downtime);
                
                const vp2Runtime = (day.vp2_day_shift_runtime || 0) + (day.vp2_night_shift_runtime || 0);
                const vp2Downtime = (day.vp2_day_shift_downtime || 0) + (day.vp2_night_shift_downtime || 0);
                vp2Efficiency = this.calculateEfficiency(vp2Runtime, vp2Downtime);
            }
            
            const totalPouches = vp1Total + vp2Total;

            html += `
                <tr>
                    <td>${date}</td>
                    <td>${dayName}</td>
                    <td>${this.formatNumber(vp1Total)}</td>
                    <td>${vp1Efficiency.toFixed(1)}%</td>
                    <td>${this.formatNumber(vp2Total)}</td>
                    <td>${vp2Efficiency.toFixed(1)}%</td>
                    <td><strong>${this.formatNumber(totalPouches)}</strong></td>
                </tr>
            `;
        });

        tableBody.innerHTML = html;
        
        // Update 7-day trend chart with first 7 days
        this.update7DayTrendChart(productionDays.slice(0, 7));
    }
    
    /**
     * Update 7-day trend bar chart with snapshot data
     */
    update7DayTrendChart(productionDays) {
        if (!this.charts.sevenDayTrend || productionDays.length === 0) {
            return;
        }
        
        try {
            // Sort by date ascending (oldest first)
            const sorted = [...productionDays].sort((a, b) => new Date(a.date) - new Date(b.date));
            
            // Prepare data
            const labels = [];
            const vp1Data = [];
            const vp2Data = [];
            
            sorted.forEach(day => {
                const date = new Date(day.date);
                const label = window.ChartUtils.formatChartDate(day.date);
                labels.push(label);
                
                const vp1Total = (day.vp1_day_shift_pouches || 0) + (day.vp1_night_shift_pouches || 0);
                const vp2Total = (day.vp2_day_shift_pouches || 0) + (day.vp2_night_shift_pouches || 0);
                
                vp1Data.push(vp1Total);
                vp2Data.push(vp2Total);
            });
            
            // Update chart
            window.ChartUtils.updateBarChart(this.charts.sevenDayTrend, labels, [
                { data: vp1Data },
                { data: vp2Data }
            ]);
            
            console.log('✓ 7-day trend chart updated');
        } catch (error) {
            console.error('Error updating 7-day trend chart:', error);
        }
    }

    async generateReport() {
        const reportType = document.getElementById('report-type').value;
        const reportDate = document.getElementById('report-date').value;
        
        console.log('📊 Generate Report clicked:', reportType, reportDate);
        
        try {
            let endpoint;
            if (reportType === 'daily' && reportDate) {
                // Use Reporting API on server
                endpoint = `${this.reportingApiBase}/daily?date=${reportDate}`;
            } else if (reportType === 'weekly') {
                // Calculate week range (last 7 days from selected date or today)
                const endDate = reportDate || new Date().toISOString().split('T')[0];
                const startDateObj = new Date(endDate);
                startDateObj.setDate(startDateObj.getDate() - 6);
                const startDate = startDateObj.toISOString().split('T')[0];
                endpoint = `${this.reportingApiBase}/weekly?start_date=${startDate}&end_date=${endDate}`;
            } else {
                this.showError('Please select a date for the report');
                return;
            }

            console.log('📊 Fetching report from Reporting API:', endpoint);
            const response = await fetch(endpoint);
            
            if (!response.ok) {
                throw new Error(`HTTP ${response.status}: ${response.statusText}`);
            }
            
            const reportingData = await response.json();
            console.log('📊 Reporting API response:', reportingData);
            
            // Transform Reporting API format to Dashboard format
            const transformedData = this.transformReportingAPIData(reportingData, reportType);
            
            this.displayReport(reportType, transformedData);
        } catch (error) {
            console.error('Error generating report:', error);
            this.showError(`Failed to generate report: ${error.message}`);
        }
    }

    transformReportingAPIData(reportingData, reportType) {
        console.log('📊 Transforming Reporting API data for', reportType, reportingData);
        
        if (reportType === 'daily') {
            // Transform daily report from Reporting API format to Dashboard format
            // API structure: vp1/vp2 at root level (not equipment.VP1)
            const vp1 = reportingData.vp1 || {};
            const vp2 = reportingData.vp2 || {};
            const facility = reportingData.facility_summary || {};
            
            // Convert hours back to seconds for dashboard display
            const vp1RuntimeSeconds = (vp1.daily_totals?.runtime_hours || 0) * 3600;
            const vp1DowntimeSeconds = (vp1.daily_totals?.downtime_hours || 0) * 3600;
            const vp2RuntimeSeconds = (vp2.daily_totals?.runtime_hours || 0) * 3600;
            const vp2DowntimeSeconds = (vp2.daily_totals?.downtime_hours || 0) * 3600;
            
            const transformed = {
                date: reportingData.report_date,
                shift_day: reportingData.shift_day_index || 0,
                last_update: reportingData.generated_at || new Date().toISOString(),
                vp1_status: (vp1.daily_totals?.pouches || 0) > 0 ? 'Running' : 'Stopped',
                vp2_status: (vp2.daily_totals?.pouches || 0) > 0 ? 'Running' : 'Stopped',
                vp1_runtime_seconds: vp1RuntimeSeconds,
                vp1_downtime_seconds: vp1DowntimeSeconds,
                vp1_efficiency: vp1.daily_totals?.efficiency_percent || 0,
                vp2_runtime_seconds: vp2RuntimeSeconds,
                vp2_downtime_seconds: vp2DowntimeSeconds,
                vp2_efficiency: vp2.daily_totals?.efficiency_percent || 0,
                production_summary: {
                    vp1_day_pouches: vp1.day_shift?.pouches || 0,
                    vp1_night_pouches: vp1.night_shift?.pouches || 0,
                    vp1_total_pouches: vp1.daily_totals?.pouches || 0,
                    vp2_day_pouches: vp2.day_shift?.pouches || 0,
                    vp2_night_pouches: vp2.night_shift?.pouches || 0,
                    vp2_total_pouches: vp2.daily_totals?.pouches || 0,
                    total_pouches: facility.total_pouches || 0,
                },
                time_summary: {
                    total_runtime_hours: facility.total_runtime_hours || 0,
                    total_downtime_hours: facility.total_downtime_hours || 0,
                    efficiency_percent: facility.average_efficiency || 0,
                    pouches_per_hour: facility.total_runtime_hours > 0 
                        ? (facility.total_pouches || 0) / facility.total_runtime_hours 
                        : 0,
                },
                shift_breakdown: {
                    vp1_day: {
                        runtime_hours: vp1.day_shift?.runtime_hours || 0,
                        downtime_hours: vp1.day_shift?.downtime_hours || 0,
                        pouches: vp1.day_shift?.pouches || 0,
                    },
                    vp1_night: {
                        runtime_hours: vp1.night_shift?.runtime_hours || 0,
                        downtime_hours: vp1.night_shift?.downtime_hours || 0,
                        pouches: vp1.night_shift?.pouches || 0,
                    },
                    vp2_day: {
                        runtime_hours: vp2.day_shift?.runtime_hours || 0,
                        downtime_hours: vp2.day_shift?.downtime_hours || 0,
                        pouches: vp2.day_shift?.pouches || 0,
                    },
                    vp2_night: {
                        runtime_hours: vp2.night_shift?.runtime_hours || 0,
                        downtime_hours: vp2.night_shift?.downtime_hours || 0,
                        pouches: vp2.night_shift?.pouches || 0,
                    },
                },
                downtime: this.transformDowntimeData(vp1, vp2)
            };
            
            console.log('📊 Transformed data:', transformed);
            return transformed;
        } else if (reportType === 'weekly') {
            // Transform weekly report from Reporting API format
            const summary = reportingData.summary || {};
            const dailyBreakdown = reportingData.daily_breakdown || [];
            
            const transformed = {
                days_analyzed: dailyBreakdown.length,
                week_summary: {
                    total_pouches: summary.total_pouches || 0,
                    average_pouches_per_day: dailyBreakdown.length > 0 ? (summary.total_pouches || 0) / dailyBreakdown.length : 0,
                    total_runtime_hours: summary.total_runtime_hours || 0,
                    total_downtime_hours: summary.total_downtime_hours || 0,
                    efficiency_percent: summary.average_efficiency || 0,
                },
                daily_breakdown: dailyBreakdown.map(day => ({
                    date: day.date,
                    efficiency_percent: day.efficiency || 0,
                    total_pouches: day.total_pouches || 0,
                    total_runtime: (day.runtime_hours || 0) * 3600, // Convert to seconds
                    total_downtime: (day.downtime_hours || 0) * 3600, // Convert to seconds
                }))
            };
            
            console.log('📊 Transformed weekly data:', transformed);
            return transformed;
        }
        return reportingData;
    }

    transformDowntimeData(vp1, vp2) {
        // Transform downtime data from Reporting API format to Dashboard format
        const vp1Downtime = vp1.downtime_details || {};
        const vp2Downtime = vp2.downtime_details || {};
        
        // Count acknowledged events
        const vp1Acknowledged = (vp1Downtime.events || []).filter(e => e.acknowledged).length;
        const vp2Acknowledged = (vp2Downtime.events || []).filter(e => e.acknowledged).length;
        
        // Transform category data
        const transformCategories = (byCategory) => {
            if (!byCategory) return [];
            return Object.entries(byCategory).map(([category, data]) => ({
                category: category,
                count: data.event_count || 0,
                total_duration_seconds: (data.total_hours || 0) * 3600,
                events: []
            }));
        };
        
        return {
            vp1: {
                total_events: vp1Downtime.events_tracked || 0,
                total_downtime_seconds: (vp1Downtime.total_tracked_duration_hours || 0) * 3600,
                acknowledged: vp1Acknowledged,
                by_category: transformCategories(vp1Downtime.by_category),
                events: vp1Downtime.events || []
            },
            vp2: {
                total_events: vp2Downtime.events_tracked || 0,
                total_downtime_seconds: (vp2Downtime.total_tracked_duration_hours || 0) * 3600,
                acknowledged: vp2Acknowledged,
                by_category: transformCategories(vp2Downtime.by_category),
                events: vp2Downtime.events || []
            },
            combined: {
                total_events: (vp1Downtime.events_tracked || 0) + (vp2Downtime.events_tracked || 0),
                total_downtime_seconds: ((vp1Downtime.total_tracked_duration_hours || 0) + (vp2Downtime.total_tracked_duration_hours || 0)) * 3600,
                acknowledged: vp1Acknowledged + vp2Acknowledged
            }
        };
    }

    async fetchDowntimeData(reportType, reportDate) {
        try {
            if (reportType === 'daily' && reportDate) {
                // Calculate hours back from current time to the report date
                const reportDateObj = new Date(reportDate + 'T00:00:00');
                const now = new Date();
                const hoursDiff = Math.ceil((now - reportDateObj) / (1000 * 60 * 60)) + 24;
                
                // Fetch events from the last N hours (minimum 48 to cover the report date)
                const hoursToFetch = Math.max(48, hoursDiff);
                const response = await fetch(`${this.downtimeApiBase}/recent?hours=${hoursToFetch}`);
                
                if (!response.ok) {
                    console.warn('Downtime API not available:', response.status);
                    return null;
                }
                
                const events = await response.json();
                
                // Filter events that started on the report date
                const filteredEvents = events.filter(event => {
                    const eventDate = new Date(event.stoppage_start_time).toISOString().split('T')[0];
                    return eventDate === reportDate;
                });
                
                return this.aggregateDowntimeData(filteredEvents);
            }
            return null;
        } catch (error) {
            console.error('Error fetching downtime data:', error);
            return null;
        }
    }

    aggregateDowntimeData(events) {
        const vp1Events = events.filter(e => e.equipment_name === 'VP1');
        const vp2Events = events.filter(e => e.equipment_name === 'VP2');
        
        // Categorize events by reason
        const categorizeEvents = (equipmentEvents) => {
            const byCategory = {};
            equipmentEvents.forEach(event => {
                const category = event.reason_category || 'Unacknowledged';
                if (!byCategory[category]) {
                    byCategory[category] = {
                        category: category,
                        count: 0,
                        total_duration_seconds: 0,
                        events: []
                    };
                }
                byCategory[category].count++;
                byCategory[category].total_duration_seconds += event.duration_seconds || 0;
                byCategory[category].events.push(event);
            });
            return Object.values(byCategory);
        };
        
        return {
            vp1: {
                total_events: vp1Events.length,
                total_downtime_seconds: vp1Events.reduce((sum, e) => sum + (e.duration_seconds || 0), 0),
                acknowledged: vp1Events.filter(e => e.acknowledged).length,
                by_category: categorizeEvents(vp1Events),
                events: vp1Events
            },
            vp2: {
                total_events: vp2Events.length,
                total_downtime_seconds: vp2Events.reduce((sum, e) => sum + (e.duration_seconds || 0), 0),
                acknowledged: vp2Events.filter(e => e.acknowledged).length,
                by_category: categorizeEvents(vp2Events),
                events: vp2Events
            },
            combined: {
                total_events: events.length,
                total_downtime_seconds: events.reduce((sum, e) => sum + (e.duration_seconds || 0), 0),
                acknowledged: events.filter(e => e.acknowledged).length
            }
        };
    }

    displayReport(reportType, data) {
        const container = document.getElementById('report-container');
        const title = document.getElementById('report-title');
        const generatedTime = document.getElementById('report-generated-time');
        
        // Store current report data for export
        this.currentReportData = data;
        this.currentReportType = reportType;
        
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
                    <div class="equipment-time-grid">
                        <div class="equipment-time-column">
                            <h5 style="margin-bottom: 10px; color: #2196F3;">VP1 (Volpak 1)</h5>
                            <div class="time-item">
                                <span class="time-label">Runtime:</span>
                                <span class="time-value">${((data.vp1_runtime_seconds || 0) / 3600).toFixed(1)}h</span>
                            </div>
                            <div class="time-item">
                                <span class="time-label">Downtime:</span>
                                <span class="time-value">${((data.vp1_downtime_seconds || 0) / 3600).toFixed(1)}h</span>
                            </div>
                            <div class="time-item">
                                <span class="time-label">Efficiency:</span>
                                <span class="time-value">${(data.vp1_efficiency || 0).toFixed(1)}%</span>
                            </div>
                        </div>
                        <div class="equipment-time-column">
                            <h5 style="margin-bottom: 10px; color: #4CAF50;">VP2 (Volpak 2)</h5>
                            <div class="time-item">
                                <span class="time-label">Runtime:</span>
                                <span class="time-value">${((data.vp2_runtime_seconds || 0) / 3600).toFixed(1)}h</span>
                            </div>
                            <div class="time-item">
                                <span class="time-label">Downtime:</span>
                                <span class="time-value">${((data.vp2_downtime_seconds || 0) / 3600).toFixed(1)}h</span>
                            </div>
                            <div class="time-item">
                                <span class="time-label">Efficiency:</span>
                                <span class="time-value">${(data.vp2_efficiency || 0).toFixed(1)}%</span>
                            </div>
                        </div>
                        <div class="equipment-time-column">
                            <h5 style="margin-bottom: 10px; color: #666;">Combined Total</h5>
                            <div class="time-item">
                                <span class="time-label">Total Runtime:</span>
                                <span class="time-value">${(data.time_summary.total_runtime_hours || 0).toFixed(1)}h</span>
                            </div>
                            <div class="time-item">
                                <span class="time-label">Total Downtime:</span>
                                <span class="time-value">${(data.time_summary.total_downtime_hours || 0).toFixed(1)}h</span>
                            </div>
                            <div class="time-item">
                                <span class="time-label">Facility Efficiency:</span>
                                <span class="time-value">${(data.time_summary.efficiency_percent || 0).toFixed(1)}%</span>
                            </div>
                        </div>
                    </div>
                </div>
                
                ${this.generateDowntimeSection(data.downtime)}
            </div>
        `;
    }

    generateDowntimeSection(downtime) {
        if (!downtime) {
            return `
                <div class="report-section">
                    <h4>Downtime Tracking</h4>
                    <p style="color: #888;">Downtime data not available</p>
                </div>
            `;
        }
        
        return `
            <div class="report-section">
                <h4>Downtime Tracking</h4>
                <div class="equipment-time-grid">
                    <div class="equipment-time-column">
                        <h5 style="margin-bottom: 10px; color: #2196F3;">VP1 Downtime Events</h5>
                        <div class="time-item">
                            <span class="time-label">Total Events:</span>
                            <span class="time-value">${downtime.vp1.total_events}</span>
                        </div>
                        <div class="time-item">
                            <span class="time-label">Total Duration:</span>
                            <span class="time-value">${(downtime.vp1.total_downtime_seconds / 3600).toFixed(1)}h</span>
                        </div>
                        <div class="time-item">
                            <span class="time-label">Acknowledged:</span>
                            <span class="time-value">${downtime.vp1.acknowledged} / ${downtime.vp1.total_events}</span>
                        </div>
                    </div>
                    <div class="equipment-time-column">
                        <h5 style="margin-bottom: 10px; color: #4CAF50;">VP2 Downtime Events</h5>
                        <div class="time-item">
                            <span class="time-label">Total Events:</span>
                            <span class="time-value">${downtime.vp2.total_events}</span>
                        </div>
                        <div class="time-item">
                            <span class="time-label">Total Duration:</span>
                            <span class="time-value">${(downtime.vp2.total_downtime_seconds / 3600).toFixed(1)}h</span>
                        </div>
                        <div class="time-item">
                            <span class="time-label">Acknowledged:</span>
                            <span class="time-value">${downtime.vp2.acknowledged} / ${downtime.vp2.total_events}</span>
                        </div>
                    </div>
                    <div class="equipment-time-column">
                        <h5 style="margin-bottom: 10px; color: #666;">Combined Tracking</h5>
                        <div class="time-item">
                            <span class="time-label">Total Events:</span>
                            <span class="time-value">${downtime.combined.total_events}</span>
                        </div>
                        <div class="time-item">
                            <span class="time-label">Total Duration:</span>
                            <span class="time-value">${(downtime.combined.total_downtime_seconds / 3600).toFixed(1)}h</span>
                        </div>
                        <div class="time-item">
                            <span class="time-label">Acknowledgment Rate:</span>
                            <span class="time-value">${downtime.combined.total_events > 0 ? ((downtime.combined.acknowledged / downtime.combined.total_events) * 100).toFixed(1) : 0}%</span>
                        </div>
                    </div>
                </div>
                
                ${this.generateDowntimeCategoriesHTML(downtime)}
            </div>
        `;
    }

    generateDowntimeCategoriesHTML(downtime) {
        const vp1Categories = downtime.vp1.by_category || [];
        const vp2Categories = downtime.vp2.by_category || [];
        
        if (vp1Categories.length === 0 && vp2Categories.length === 0) {
            return '';
        }
        
        let html = '<div style="margin-top: 20px;"><h5 style="margin-bottom: 10px;">Downtime by Category</h5>';
        
        if (vp1Categories.length > 0) {
            html += '<div style="margin-bottom: 15px;"><strong style="color: #2196F3;">VP1:</strong><ul style="margin: 5px 0; padding-left: 20px;">';
            vp1Categories.forEach(cat => {
                html += `<li>${cat.category}: ${cat.count} events, ${(cat.total_duration_seconds / 3600).toFixed(1)}h</li>`;
            });
            html += '</ul></div>';
        }
        
        if (vp2Categories.length > 0) {
            html += '<div style="margin-bottom: 15px;"><strong style="color: #4CAF50;">VP2:</strong><ul style="margin: 5px 0; padding-left: 20px;">';
            vp2Categories.forEach(cat => {
                html += `<li>${cat.category}: ${cat.count} events, ${(cat.total_duration_seconds / 3600).toFixed(1)}h</li>`;
            });
            html += '</ul></div>';
        }
        
        html += '</div>';
        return html;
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
        console.log('📄 Export button clicked');
        
        if (!this.currentReportData) {
            alert('No report to export. Generate a report first.');
            return;
        }

        const reportType = document.getElementById('report-type').value;
        const exportFormat = document.getElementById('export-format').value;
        
        console.log('📄 Exporting:', reportType, 'as', exportFormat);
        
        try {
            if (reportType === 'daily') {
                switch(exportFormat) {
                    case 'csv':
                        this.exportDailyReportCSV(this.currentReportData);
                        break;
                    case 'excel':
                        if (typeof XLSX === 'undefined') {
                            alert('Excel library still loading. Please try again in a moment.');
                            return;
                        }
                        this.exportDailyReportExcel(this.currentReportData);
                        break;
                    case 'pdf':
                        if (typeof window.jspdf === 'undefined') {
                            alert('PDF library still loading. Please try again in a moment.');
                            return;
                        }
                        this.exportDailyReportPDF(this.currentReportData);
                        break;
                }
            } else {
                switch(exportFormat) {
                    case 'csv':
                        this.exportWeeklyReportCSV(this.currentReportData);
                        break;
                    case 'excel':
                        if (typeof XLSX === 'undefined') {
                            alert('Excel library still loading. Please try again in a moment.');
                            return;
                        }
                        this.exportWeeklyReportExcel(this.currentReportData);
                        break;
                    case 'pdf':
                        if (typeof window.jspdf === 'undefined') {
                            alert('PDF library still loading. Please try again in a moment.');
                            return;
                        }
                        this.exportWeeklyReportPDF(this.currentReportData);
                        break;
                }
            }
            console.log('📄 Export completed');
        } catch (error) {
            console.error('📄 Export error:', error);
            alert('Export failed: ' + error.message);
        }
    }

    exportDailyReportCSV(data) {
        // CSV Header
        const csv = [];
        csv.push('Volpak Filling Daily Production Report');
        csv.push(`Date,${data.date}`);
        csv.push(`Shift Day,${data.shift_day}`);
        csv.push(`Generated,${new Date().toLocaleString()}`);
        csv.push('');
        
        // Equipment Status
        csv.push('Equipment Status');
        csv.push('Equipment,Status');
        csv.push(`VP1,${data.vp1_status}`);
        csv.push(`VP2,${data.vp2_status}`);
        csv.push('');
        
        // Production Summary
        csv.push('Production Summary');
        csv.push('Metric,VP1 Day Shift,VP1 Night Shift,VP2 Day Shift,VP2 Night Shift,Total');
        csv.push(`Pouches,${data.production_summary.vp1_day_pouches},${data.production_summary.vp1_night_pouches},${data.production_summary.vp2_day_pouches},${data.production_summary.vp2_night_pouches},${data.production_summary.total_pouches}`);
        csv.push('');
        
        // Time Analysis - Equipment Breakdown
        csv.push('Time Analysis - Equipment Breakdown');
        csv.push('Equipment,Runtime (hours),Downtime (hours),Total (hours),Efficiency (%)');
        const vp1Runtime = ((data.vp1_runtime_seconds || 0) / 3600).toFixed(1);
        const vp1Downtime = ((data.vp1_downtime_seconds || 0) / 3600).toFixed(1);
        const vp1Total = (parseFloat(vp1Runtime) + parseFloat(vp1Downtime)).toFixed(1);
        const vp1Efficiency = (data.vp1_efficiency || 0).toFixed(1);
        
        const vp2Runtime = ((data.vp2_runtime_seconds || 0) / 3600).toFixed(1);
        const vp2Downtime = ((data.vp2_downtime_seconds || 0) / 3600).toFixed(1);
        const vp2Total = (parseFloat(vp2Runtime) + parseFloat(vp2Downtime)).toFixed(1);
        const vp2Efficiency = (data.vp2_efficiency || 0).toFixed(1);
        
        csv.push(`VP1 (Volpak 1),${vp1Runtime},${vp1Downtime},${vp1Total},${vp1Efficiency}`);
        csv.push(`VP2 (Volpak 2),${vp2Runtime},${vp2Downtime},${vp2Total},${vp2Efficiency}`);
        csv.push('');
        
        // Combined Totals
        csv.push('Combined Facility Totals');
        csv.push('Metric,Value');
        csv.push(`Total Runtime (hours),${(data.time_summary.total_runtime_hours || 0).toFixed(1)}`);
        csv.push(`Total Downtime (hours),${(data.time_summary.total_downtime_hours || 0).toFixed(1)}`);
        csv.push(`Facility Efficiency (%),${(data.time_summary.efficiency_percent || 0).toFixed(1)}`);
        csv.push(`Production Rate (pouches/hour),${(data.time_summary.pouches_per_hour || 0).toFixed(0)}`);
        csv.push('');
        
        // Downtime Tracking
        if (data.downtime) {
            csv.push('Downtime Tracking');
            csv.push('Equipment,Total Events,Total Duration (h),Acknowledged,Acknowledgment Rate (%)');
            const vp1AckRate = data.downtime.vp1.total_events > 0 ? (data.downtime.vp1.acknowledged / data.downtime.vp1.total_events * 100).toFixed(1) : '0.0';
            const vp2AckRate = data.downtime.vp2.total_events > 0 ? (data.downtime.vp2.acknowledged / data.downtime.vp2.total_events * 100).toFixed(1) : '0.0';
            csv.push(`VP1,${data.downtime.vp1.total_events},${(data.downtime.vp1.total_downtime_seconds / 3600).toFixed(1)},${data.downtime.vp1.acknowledged},${vp1AckRate}`);
            csv.push(`VP2,${data.downtime.vp2.total_events},${(data.downtime.vp2.total_downtime_seconds / 3600).toFixed(1)},${data.downtime.vp2.acknowledged},${vp2AckRate}`);
            csv.push('');
            
            // Downtime by Category
            if (data.downtime.vp1.by_category && data.downtime.vp1.by_category.length > 0) {
                csv.push('VP1 Downtime by Category');
                csv.push('Category,Event Count,Total Duration (h)');
                data.downtime.vp1.by_category.forEach(cat => {
                    csv.push(`${cat.category},${cat.count},${(cat.total_duration_seconds / 3600).toFixed(1)}`);
                });
                csv.push('');
            }
            
            if (data.downtime.vp2.by_category && data.downtime.vp2.by_category.length > 0) {
                csv.push('VP2 Downtime by Category');
                csv.push('Category,Event Count,Total Duration (h)');
                data.downtime.vp2.by_category.forEach(cat => {
                    csv.push(`${cat.category},${cat.count},${(cat.total_duration_seconds / 3600).toFixed(1)}`);
                });
                csv.push('');
            }
        }
        
        // Create and download file
        const csvContent = csv.join('\n');
        const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
        const url = window.URL.createObjectURL(blob);
        
        const a = document.createElement('a');
        a.href = url;
        a.download = `Production_Report_${data.date}.csv`;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        window.URL.revokeObjectURL(url);
    }

    exportWeeklyReportCSV(data) {
        // CSV Header
        const csv = [];
        csv.push('Volpak Filling Weekly Production Report');
        csv.push(`Period,${data.period_start} to ${data.period_end}`);
        csv.push(`Generated,${new Date().toLocaleString()}`);
        csv.push('');
        
        // Weekly Summary
        csv.push('Weekly Summary');
        csv.push('Metric,Value');
        csv.push(`Total Pouches,${data.summary.total_pouches}`);
        csv.push(`Average Efficiency (%),${(data.summary.average_efficiency || 0).toFixed(1)}`);
        csv.push(`Total Runtime (hours),${(data.summary.total_runtime_hours || 0).toFixed(1)}`);
        csv.push(`Total Downtime (hours),${(data.summary.total_downtime_hours || 0).toFixed(1)}`);
        csv.push('');
        
        // Daily Breakdown
        csv.push('Daily Breakdown');
        csv.push('Date,Shift Day,Total Pouches,Efficiency (%),Pouches/Hour');
        
        if (data.daily_data && data.daily_data.length > 0) {
            data.daily_data.forEach(day => {
                csv.push(`${day.date},${day.shift_day},${day.total_pouches},${(day.efficiency_percent || 0).toFixed(1)},${(day.pouches_per_hour || 0).toFixed(0)}`);
            });
        }
        
        // Create and download file
        const csvContent = csv.join('\n');
        const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' });
        const url = window.URL.createObjectURL(blob);
        
        const a = document.createElement('a');
        a.href = url;
        const filename = `Weekly_Production_Report_${data.period_start}_to_${data.period_end}.csv`;
        a.download = filename.replace(/\s+/g, '_');
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        window.URL.revokeObjectURL(url);
    }

    // ==================== EXCEL EXPORT FUNCTIONS ====================
    
    exportDailyReportExcel(data) {
        // Create workbook
        const wb = XLSX.utils.book_new();
        
        // Sheet 1: Summary
        const summaryData = [
            ['Volpak Filling Daily Production Report'],
            ['Date', data.date],
            ['Shift Day', data.shift_day],
            ['Generated', new Date().toLocaleString()],
            [],
            ['Equipment Status'],
            ['Equipment', 'Status'],
            ['VP1', data.vp1_status],
            ['VP2', data.vp2_status],
            [],
            ['Production Summary'],
            ['Metric', 'VP1 Day', 'VP1 Night', 'VP2 Day', 'VP2 Night', 'Total'],
            ['Pouches', data.production_summary.vp1_day_pouches, data.production_summary.vp1_night_pouches, 
             data.production_summary.vp2_day_pouches, data.production_summary.vp2_night_pouches, 
             data.production_summary.total_pouches],
            [],
            ['Time Analysis - Equipment Breakdown'],
            ['Equipment', 'Runtime (h)', 'Downtime (h)', 'Total (h)', 'Efficiency (%)'],
        ];
        
        const vp1Runtime = ((data.vp1_runtime_seconds || 0) / 3600).toFixed(1);
        const vp1Downtime = ((data.vp1_downtime_seconds || 0) / 3600).toFixed(1);
        const vp1Total = (parseFloat(vp1Runtime) + parseFloat(vp1Downtime)).toFixed(1);
        const vp1Efficiency = (data.vp1_efficiency || 0).toFixed(1);
        
        const vp2Runtime = ((data.vp2_runtime_seconds || 0) / 3600).toFixed(1);
        const vp2Downtime = ((data.vp2_downtime_seconds || 0) / 3600).toFixed(1);
        const vp2Total = (parseFloat(vp2Runtime) + parseFloat(vp2Downtime)).toFixed(1);
        const vp2Efficiency = (data.vp2_efficiency || 0).toFixed(1);
        
        summaryData.push(
            ['VP1 (Volpak 1)', vp1Runtime, vp1Downtime, vp1Total, vp1Efficiency],
            ['VP2 (Volpak 2)', vp2Runtime, vp2Downtime, vp2Total, vp2Efficiency],
            [],
            ['Combined Facility Totals'],
            ['Metric', 'Value'],
            ['Total Runtime (hours)', (data.time_summary.total_runtime_hours || 0).toFixed(1)],
            ['Total Downtime (hours)', (data.time_summary.total_downtime_hours || 0).toFixed(1)],
            ['Facility Efficiency (%)', (data.time_summary.efficiency_percent || 0).toFixed(1)],
            ['Production Rate (pouches/hour)', (data.time_summary.pouches_per_hour || 0).toFixed(0)]
        );

        // Add Downtime Tracking section if available
        if (data.downtime) {
            summaryData.push(
                [],
                ['Downtime Tracking'],
                ['Equipment', 'Total Events', 'Total Duration (h)', 'Acknowledged', 'Acknowledgment Rate (%)']
            );
            
            const vp1AckRate = data.downtime.vp1.total_events > 0 ? (data.downtime.vp1.acknowledged / data.downtime.vp1.total_events * 100).toFixed(1) : '0.0';
            const vp2AckRate = data.downtime.vp2.total_events > 0 ? (data.downtime.vp2.acknowledged / data.downtime.vp2.total_events * 100).toFixed(1) : '0.0';
            
            summaryData.push(
                ['VP1', data.downtime.vp1.total_events, (data.downtime.vp1.total_downtime_seconds / 3600).toFixed(1), data.downtime.vp1.acknowledged, vp1AckRate],
                ['VP2', data.downtime.vp2.total_events, (data.downtime.vp2.total_downtime_seconds / 3600).toFixed(1), data.downtime.vp2.acknowledged, vp2AckRate]
            );

            // Add category breakdown if available
            if (data.downtime.vp1.by_category && data.downtime.vp1.by_category.length > 0) {
                summaryData.push(
                    [],
                    ['VP1 Downtime by Category'],
                    ['Category', 'Event Count', 'Total Duration (h)']
                );
                data.downtime.vp1.by_category.forEach(cat => {
                    summaryData.push([cat.category, cat.count, (cat.total_duration_seconds / 3600).toFixed(1)]);
                });
            }

            if (data.downtime.vp2.by_category && data.downtime.vp2.by_category.length > 0) {
                summaryData.push(
                    [],
                    ['VP2 Downtime by Category'],
                    ['Category', 'Event Count', 'Total Duration (h)']
                );
                data.downtime.vp2.by_category.forEach(cat => {
                    summaryData.push([cat.category, cat.count, (cat.total_duration_seconds / 3600).toFixed(1)]);
                });
            }
        }
        
        const ws = XLSX.utils.aoa_to_sheet(summaryData);
        
        // Set column widths
        ws['!cols'] = [
            { wch: 25 }, { wch: 12 }, { wch: 12 }, { wch: 12 }, { wch: 12 }, { wch: 12 }
        ];
        
        XLSX.utils.book_append_sheet(wb, ws, 'Summary');
        
        // Generate and download
        XLSX.writeFile(wb, `Production_Report_${data.date}.xlsx`);
    }

    exportWeeklyReportExcel(data) {
        const wb = XLSX.utils.book_new();
        
        // Sheet 1: Summary
        const summaryData = [
            ['Volpak Filling Weekly Production Report'],
            ['Period', `${data.period_start} to ${data.period_end}`],
            ['Generated', new Date().toLocaleString()],
            [],
            ['Weekly Summary'],
            ['Metric', 'Value'],
            ['Total Pouches', data.summary.total_pouches],
            ['Average Efficiency (%)', (data.summary.average_efficiency || 0).toFixed(1)],
            ['Total Runtime (hours)', (data.summary.total_runtime_hours || 0).toFixed(1)],
            ['Total Downtime (hours)', (data.summary.total_downtime_hours || 0).toFixed(1)],
            [],
            ['Daily Breakdown'],
            ['Date', 'Shift Day', 'Total Pouches', 'Efficiency (%)', 'Pouches/Hour']
        ];
        
        if (data.daily_data && data.daily_data.length > 0) {
            data.daily_data.forEach(day => {
                summaryData.push([
                    day.date, 
                    day.shift_day, 
                    day.total_pouches, 
                    (day.efficiency_percent || 0).toFixed(1), 
                    (day.pouches_per_hour || 0).toFixed(0)
                ]);
            });
        }

        // Add Downtime Tracking section if available
        if (data.downtime) {
            summaryData.push(
                [],
                ['Weekly Downtime Tracking'],
                ['Equipment', 'Total Events', 'Total Duration (h)', 'Acknowledged', 'Acknowledgment Rate (%)']
            );
            
            const vp1AckRate = data.downtime.vp1.total_events > 0 ? (data.downtime.vp1.acknowledged / data.downtime.vp1.total_events * 100).toFixed(1) : '0.0';
            const vp2AckRate = data.downtime.vp2.total_events > 0 ? (data.downtime.vp2.acknowledged / data.downtime.vp2.total_events * 100).toFixed(1) : '0.0';
            
            summaryData.push(
                ['VP1', data.downtime.vp1.total_events, (data.downtime.vp1.total_downtime_seconds / 3600).toFixed(1), data.downtime.vp1.acknowledged, vp1AckRate],
                ['VP2', data.downtime.vp2.total_events, (data.downtime.vp2.total_downtime_seconds / 3600).toFixed(1), data.downtime.vp2.acknowledged, vp2AckRate]
            );

            // Add category breakdown if available
            if (data.downtime.vp1.by_category && data.downtime.vp1.by_category.length > 0) {
                summaryData.push(
                    [],
                    ['VP1 Downtime by Category'],
                    ['Category', 'Event Count', 'Total Duration (h)']
                );
                data.downtime.vp1.by_category.forEach(cat => {
                    summaryData.push([cat.category, cat.count, (cat.total_duration_seconds / 3600).toFixed(1)]);
                });
            }

            if (data.downtime.vp2.by_category && data.downtime.vp2.by_category.length > 0) {
                summaryData.push(
                    [],
                    ['VP2 Downtime by Category'],
                    ['Category', 'Event Count', 'Total Duration (h)']
                );
                data.downtime.vp2.by_category.forEach(cat => {
                    summaryData.push([cat.category, cat.count, (cat.total_duration_seconds / 3600).toFixed(1)]);
                });
            }
        }
        
        const ws = XLSX.utils.aoa_to_sheet(summaryData);
        ws['!cols'] = [{ wch: 12 }, { wch: 10 }, { wch: 15 }, { wch: 15 }, { wch: 15 }];
        
        XLSX.utils.book_append_sheet(wb, ws, 'Weekly Summary');
        
        const filename = `Weekly_Production_Report_${data.period_start}_to_${data.period_end}.xlsx`.replace(/\s+/g, '_');
        XLSX.writeFile(wb, filename);
    }

    // ==================== PDF EXPORT FUNCTIONS ====================
    
    exportDailyReportPDF(data) {
        const { jsPDF } = window.jspdf;
        const doc = new jsPDF();
        
        // Professional navy blue color scheme (RGB: 31, 78, 120)
        const navyBlue = [31, 78, 120];
        const lightGray = [242, 242, 242];
        const veryLightGray = [248, 248, 248];
        const borderGray = [217, 217, 217];
        
        // Professional table styling matching Excel reports
        const tableStyles = {
            theme: 'grid',
            headStyles: { 
                fillColor: navyBlue,         // Navy blue background
                textColor: [255, 255, 255],  // White text
                fontStyle: 'bold',
                fontSize: 11,
                halign: 'center',
                lineWidth: 0.5,
                lineColor: navyBlue
            },
            bodyStyles: {
                textColor: [0, 0, 0],
                fontSize: 10,
                halign: 'center',
                lineWidth: 0.3,
                lineColor: borderGray
            },
            alternateRowStyles: {
                fillColor: veryLightGray     // Light alternating rows
            },
            margin: { left: 20, right: 20 }
        };
        
        // Title with navy blue background
        doc.setFillColor(...navyBlue);
        doc.rect(10, 10, 190, 15, 'F');
        doc.setTextColor(255, 255, 255);
        doc.setFontSize(18);
        doc.setFont(undefined, 'bold');
        doc.text('VOLPAK FILLING - DAILY PRODUCTION REPORT', 105, 19, { align: 'center' });
        
        // Report metadata section with gray background
        doc.setFillColor(...lightGray);
        doc.rect(15, 30, 80, 20, 'F');
        doc.setTextColor(...navyBlue);
        doc.setFontSize(10);
        doc.setFont(undefined, 'bold');
        doc.text('Report Date:', 20, 37);
        doc.text('Shift Day Index:', 20, 43);
        doc.text('Generated At:', 20, 49);
        
        doc.setTextColor(0, 0, 0);
        doc.setFont(undefined, 'normal');
        doc.text(data.date, 55, 37);
        doc.text(data.shift_day.toString(), 55, 43);
        doc.text(new Date().toLocaleString(), 55, 49);
        
        let yPos = 60;
        
        // Equipment Status Section
        doc.setTextColor(...navyBlue);
        doc.setFontSize(13);
        doc.setFont(undefined, 'bold');
        doc.text('EQUIPMENT STATUS', 20, yPos);
        doc.setLineWidth(0.5);
        doc.setDrawColor(...navyBlue);
        doc.line(20, yPos + 1, 80, yPos + 1);  // Underline
        yPos += 8;
        
        doc.autoTable({
            startY: yPos,
            head: [['Equipment', 'Operational Status']],
            body: [
                ['VP1 (Volpak 1)', data.vp1_status],
                ['VP2 (Volpak 2)', data.vp2_status]
            ],
            ...tableStyles,
            columnStyles: {
                0: { halign: 'left', cellPadding: 3 },
                1: { halign: 'center', cellPadding: 3 }
            }
        });
        
        yPos = doc.lastAutoTable.finalY + 12;
        
        // Production Summary Section
        doc.setTextColor(...navyBlue);
        doc.setFontSize(13);
        doc.setFont(undefined, 'bold');
        doc.text('PRODUCTION SUMMARY - SHIFT BREAKDOWN', 20, yPos);
        doc.line(20, yPos + 1, 130, yPos + 1);
        yPos += 8;
        
        doc.autoTable({
            startY: yPos,
            head: [['Metric', 'VP1 Day', 'VP1 Night', 'VP2 Day', 'VP2 Night', 'Total']],
            body: [[
                'Pouches',
                this.formatNumber(data.production_summary.vp1_day_pouches),
                this.formatNumber(data.production_summary.vp1_night_pouches),
                this.formatNumber(data.production_summary.vp2_day_pouches),
                this.formatNumber(data.production_summary.vp2_night_pouches),
                this.formatNumber(data.production_summary.total_pouches)
            ]],
            ...tableStyles
        });
        
        yPos = doc.lastAutoTable.finalY + 12;
        
        // Time Analysis Section
        doc.setTextColor(...navyBlue);
        doc.setFontSize(13);
        doc.setFont(undefined, 'bold');
        doc.text('TIME ANALYSIS - EQUIPMENT PERFORMANCE', 20, yPos);
        doc.line(20, yPos + 1, 125, yPos + 1);
        yPos += 8;
        
        const vp1Runtime = ((data.vp1_runtime_seconds || 0) / 3600).toFixed(1);
        const vp1Downtime = ((data.vp1_downtime_seconds || 0) / 3600).toFixed(1);
        const vp1Total = (parseFloat(vp1Runtime) + parseFloat(vp1Downtime)).toFixed(1);
        const vp1Efficiency = (data.vp1_efficiency || 0).toFixed(1);
        
        const vp2Runtime = ((data.vp2_runtime_seconds || 0) / 3600).toFixed(1);
        const vp2Downtime = ((data.vp2_downtime_seconds || 0) / 3600).toFixed(1);
        const vp2Total = (parseFloat(vp2Runtime) + parseFloat(vp2Downtime)).toFixed(1);
        const vp2Efficiency = (data.vp2_efficiency || 0).toFixed(1);
        
        doc.autoTable({
            startY: yPos,
            head: [['Equipment', 'Runtime (h)', 'Downtime (h)', 'Total (h)', 'Efficiency (%)']],
            body: [
                ['VP1 (Volpak 1)', vp1Runtime, vp1Downtime, vp1Total, vp1Efficiency],
                ['VP2 (Volpak 2)', vp2Runtime, vp2Downtime, vp2Total, vp2Efficiency]
            ],
            ...tableStyles
        });
        
        yPos = doc.lastAutoTable.finalY + 12;
        
        // Combined Totals Section
        doc.setTextColor(...navyBlue);
        doc.setFontSize(13);
        doc.setFont(undefined, 'bold');
        doc.text('FACILITY TOTALS & KEY METRICS', 20, yPos);
        doc.line(20, yPos + 1, 105, yPos + 1);
        yPos += 8;
        
        doc.autoTable({
            startY: yPos,
            head: [['Performance Metric', 'Value']],
            body: [
                ['Total Runtime (hours)', (data.time_summary.total_runtime_hours || 0).toFixed(1)],
                ['Total Downtime (hours)', (data.time_summary.total_downtime_hours || 0).toFixed(1)],
                ['Facility Efficiency (%)', (data.time_summary.efficiency_percent || 0).toFixed(1)],
                ['Production Rate (pouches/hour)', (data.time_summary.pouches_per_hour || 0).toFixed(0)]
            ],
            ...tableStyles,
            columnStyles: {
                0: { halign: 'left', cellPadding: 3, fontStyle: 'bold' },
                1: { halign: 'center', cellPadding: 3 }
            }
        });
        
        // Add Downtime Tracking section if available
        if (data.downtime) {
            yPos = doc.lastAutoTable.finalY + 12;
            
            // Check if we need a new page
            if (yPos > 250) {
                doc.addPage();
                yPos = 20;
            }
            
            doc.setTextColor(...navyBlue);
            doc.setFontSize(13);
            doc.setFont(undefined, 'bold');
            doc.text('DOWNTIME EVENTS DETAIL', 20, yPos);
            doc.line(20, yPos + 1, 85, yPos + 1);
            yPos += 8;
            
            const vp1AckRate = data.downtime.vp1.total_events > 0 ? (data.downtime.vp1.acknowledged / data.downtime.vp1.total_events * 100).toFixed(1) : '0.0';
            const vp2AckRate = data.downtime.vp2.total_events > 0 ? (data.downtime.vp2.acknowledged / data.downtime.vp2.total_events * 100).toFixed(1) : '0.0';
            
            doc.autoTable({
                startY: yPos,
                head: [['Equipment', 'Total Events', 'Total Duration (h)', 'Acknowledged', 'Ack Rate (%)']],
                body: [
                    ['VP1', data.downtime.vp1.total_events, (data.downtime.vp1.total_downtime_seconds / 3600).toFixed(1), data.downtime.vp1.acknowledged, vp1AckRate],
                    ['VP2', data.downtime.vp2.total_events, (data.downtime.vp2.total_downtime_seconds / 3600).toFixed(1), data.downtime.vp2.acknowledged, vp2AckRate]
                ],
                ...tableStyles
            });
            
            // Add category breakdown if available
            if (data.downtime.vp1.by_category && data.downtime.vp1.by_category.length > 0) {
                yPos = doc.lastAutoTable.finalY + 10;
                
                if (yPos > 250) {
                    doc.addPage();
                    yPos = 20;
                }
                
                doc.setFontSize(11);
                doc.setFont(undefined, 'bold');
                doc.text('VP1 Downtime by Category', 20, yPos);
                yPos += 7;
                
                const vp1CategoryData = data.downtime.vp1.by_category.map(cat => [
                    cat.category,
                    cat.count,
                    (cat.total_duration_seconds / 3600).toFixed(1)
                ]);
                
                doc.autoTable({
                    startY: yPos,
                    head: [['Category', 'Event Count', 'Total Duration (h)']],
                    body: vp1CategoryData,
                    ...tableStyles
                });
            }
            
            if (data.downtime.vp2.by_category && data.downtime.vp2.by_category.length > 0) {
                yPos = doc.lastAutoTable.finalY + 10;
                
                if (yPos > 250) {
                    doc.addPage();
                    yPos = 20;
                }
                
                doc.setFontSize(11);
                doc.setFont(undefined, 'bold');
                doc.text('VP2 Downtime by Category', 20, yPos);
                yPos += 7;
                
                const vp2CategoryData = data.downtime.vp2.by_category.map(cat => [
                    cat.category,
                    cat.count,
                    (cat.total_duration_seconds / 3600).toFixed(1)
                ]);
                
                doc.autoTable({
                    startY: yPos,
                    head: [['Category', 'Event Count', 'Total Duration (h)']],
                    body: vp2CategoryData,
                    ...tableStyles
                });
            }
        }
        
        // Save PDF
        doc.save(`Production_Report_${data.date}.pdf`);
    }

    exportWeeklyReportPDF(data) {
        const { jsPDF } = window.jspdf;
        const doc = new jsPDF();
        
        // Professional navy blue color scheme (matching daily report)
        const navyBlue = [31, 78, 120];
        const lightGray = [242, 242, 242];
        const veryLightGray = [248, 248, 248];
        const borderGray = [217, 217, 217];
        
        // Professional table styling
        const tableStyles = {
            theme: 'grid',
            headStyles: { 
                fillColor: navyBlue,
                textColor: [255, 255, 255],
                fontStyle: 'bold',
                fontSize: 11,
                halign: 'center',
                lineWidth: 0.5,
                lineColor: navyBlue
            },
            bodyStyles: {
                textColor: [0, 0, 0],
                fontSize: 10,
                halign: 'center',
                lineWidth: 0.3,
                lineColor: borderGray
            },
            alternateRowStyles: {
                fillColor: veryLightGray
            },
            margin: { left: 20, right: 20 }
        };
        
        // Title with navy blue background
        doc.setFillColor(...navyBlue);
        doc.rect(10, 10, 190, 15, 'F');
        doc.setTextColor(255, 255, 255);
        doc.setFontSize(18);
        doc.setFont(undefined, 'bold');
        doc.text('VOLPAK FILLING - WEEKLY PRODUCTION REPORT', 105, 19, { align: 'center' });
        
        // Report metadata section
        doc.setFillColor(...lightGray);
        doc.rect(15, 30, 100, 15, 'F');
        doc.setTextColor(...navyBlue);
        doc.setFontSize(10);
        doc.setFont(undefined, 'bold');
        doc.text('Reporting Period:', 20, 37);
        doc.text('Generated At:', 20, 43);
        
        doc.setTextColor(0, 0, 0);
        doc.setFont(undefined, 'normal');
        doc.text(`${data.period_start} to ${data.period_end}`, 60, 37);
        doc.text(new Date().toLocaleString(), 60, 43);
        
        let yPos = 55;
        
        // Weekly Summary Section
        doc.setTextColor(...navyBlue);
        doc.setFontSize(13);
        doc.setFont(undefined, 'bold');
        doc.text('WEEKLY SUMMARY - KEY METRICS', 20, yPos);
        doc.setLineWidth(0.5);
        doc.setDrawColor(...navyBlue);
        doc.line(20, yPos + 1, 100, yPos + 1);
        yPos += 8;
        
        doc.autoTable({
            startY: yPos,
            head: [['Performance Metric', 'Value']],
            body: [
                ['Total Production (Pouches)', this.formatNumber(data.summary.total_pouches)],
                ['Average Efficiency (%)', (data.summary.average_efficiency || 0).toFixed(1)],
                ['Total Runtime (hours)', (data.summary.total_runtime_hours || 0).toFixed(1)],
                ['Total Downtime (hours)', (data.summary.total_downtime_hours || 0).toFixed(1)]
            ],
            ...tableStyles,
            columnStyles: {
                0: { halign: 'left', cellPadding: 3, fontStyle: 'bold' },
                1: { halign: 'center', cellPadding: 3 }
            }
        });
        
        yPos = doc.lastAutoTable.finalY + 12;
        
        // Daily Breakdown Section
        doc.setTextColor(...navyBlue);
        doc.setFontSize(13);
        doc.setFont(undefined, 'bold');
        doc.text('DAILY BREAKDOWN - 7-DAY PRODUCTION TREND', 20, yPos);
        doc.line(20, yPos + 1, 120, yPos + 1);
        yPos += 8;
        
        const dailyData = [];
        if (data.daily_data && data.daily_data.length > 0) {
            data.daily_data.forEach(day => {
                dailyData.push([
                    day.date,
                    day.shift_day.toString(),
                    this.formatNumber(day.total_pouches),
                    (day.efficiency_percent || 0).toFixed(1),
                    (day.pouches_per_hour || 0).toFixed(0)
                ]);
            });
        }
        
        doc.autoTable({
            startY: yPos,
            head: [['Date', 'Shift Index', 'Total Pouches', 'Efficiency (%)', 'Pouches/Hour']],
            body: dailyData,
            ...tableStyles
        });
        
        // Add Downtime Tracking section if available
        if (data.downtime) {
            yPos = doc.lastAutoTable.finalY + 12;
            
            // Check if we need a new page
            if (yPos > 250) {
                doc.addPage();
                yPos = 20;
            }
            
            doc.setTextColor(...navyBlue);
            doc.setFontSize(13);
            doc.setFont(undefined, 'bold');
            doc.text('DOWNTIME ANALYSIS BY CATEGORY', 20, yPos);
            doc.line(20, yPos + 1, 95, yPos + 1);
            yPos += 8;
            
            const vp1AckRate = data.downtime.vp1.total_events > 0 ? (data.downtime.vp1.acknowledged / data.downtime.vp1.total_events * 100).toFixed(1) : '0.0';
            const vp2AckRate = data.downtime.vp2.total_events > 0 ? (data.downtime.vp2.acknowledged / data.downtime.vp2.total_events * 100).toFixed(1) : '0.0';
            
            doc.autoTable({
                startY: yPos,
                head: [['Equipment', 'Total Events', 'Total Duration (h)', 'Acknowledged', 'Ack Rate (%)']],
                body: [
                    ['VP1', data.downtime.vp1.total_events, (data.downtime.vp1.total_downtime_seconds / 3600).toFixed(1), data.downtime.vp1.acknowledged, vp1AckRate],
                    ['VP2', data.downtime.vp2.total_events, (data.downtime.vp2.total_downtime_seconds / 3600).toFixed(1), data.downtime.vp2.acknowledged, vp2AckRate]
                ],
                ...tableStyles
            });
            
            // Add category breakdown if available
            if (data.downtime.vp1.by_category && data.downtime.vp1.by_category.length > 0) {
                yPos = doc.lastAutoTable.finalY + 10;
                
                if (yPos > 250) {
                    doc.addPage();
                    yPos = 20;
                }
                
                doc.setFontSize(11);
                doc.setFont(undefined, 'bold');
                doc.text('VP1 Downtime by Category', 20, yPos);
                yPos += 7;
                
                const vp1CategoryData = data.downtime.vp1.by_category.map(cat => [
                    cat.category,
                    cat.count,
                    (cat.total_duration_seconds / 3600).toFixed(1)
                ]);
                
                doc.autoTable({
                    startY: yPos,
                    head: [['Category', 'Event Count', 'Total Duration (h)']],
                    body: vp1CategoryData,
                    ...tableStyles
                });
            }
            
            if (data.downtime.vp2.by_category && data.downtime.vp2.by_category.length > 0) {
                yPos = doc.lastAutoTable.finalY + 10;
                
                if (yPos > 250) {
                    doc.addPage();
                    yPos = 20;
                }
                
                doc.setFontSize(11);
                doc.setFont(undefined, 'bold');
                doc.text('VP2 Downtime by Category', 20, yPos);
                yPos += 7;
                
                const vp2CategoryData = data.downtime.vp2.by_category.map(cat => [
                    cat.category,
                    cat.count,
                    (cat.total_duration_seconds / 3600).toFixed(1)
                ]);
                
                doc.autoTable({
                    startY: yPos,
                    head: [['Category', 'Event Count', 'Total Duration (h)']],
                    body: vp2CategoryData,
                    ...tableStyles
                });
            }
        }
        
        // Save PDF
        const filename = `Weekly_Production_Report_${data.period_start}_to_${data.period_end}.pdf`.replace(/\s+/g, '_');
        doc.save(filename);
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