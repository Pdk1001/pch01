// Production Analytics JavaScript
// Connects to Production Reporting API (port 8084)

console.log('📊 analytics.js loaded');

// API Configuration - try multiple possible API locations
const API_ENDPOINTS = [
    'http://10.109.10.8:8084',      // Production server (try first)
    'http://10.109.10.197:8084',    // Local development server
    `http://${window.location.hostname}:8084`  // Current hostname
];

let apiBaseUrl = API_ENDPOINTS[0];
let selectedDate = new Date().toISOString().split('T')[0];
let selectedEquipment = 'VP1';
let charts = {};

// Track if analytics is initialized
window.analyticsInitialized = false;

// Main initialization function (can be called manually)
function initializeAnalytics() {
    if (window.analyticsInitialized) {
        console.log('⚠️ Analytics already initialized, refreshing data...');
        loadAllData();
        return;
    }
    
    console.log('🚀 Initializing Analytics module...');
    initializeDatePicker();
    setupEventListeners();
    testAPIConnection();
    window.analyticsInitialized = true;
    console.log('✅ Analytics module initialized');
}

// Expose initialization function globally for embedded dashboard
window.initializeAnalytics = initializeAnalytics;

// Auto-initialize on page load (for standalone analytics.html)
document.addEventListener('DOMContentLoaded', function() {
    // Only auto-init if analytics page is visible (standalone mode)
    const analyticsPage = document.getElementById('analytics-page');
    if (analyticsPage && analyticsPage.style.display !== 'none') {
        initializeAnalytics();
    } else {
        console.log('⏸️ Analytics page hidden - waiting for manual initialization');
    }
});

// Initialize date picker with today's date
function initializeDatePicker() {
    const datePicker = document.getElementById('date-picker');
    
    // Set to yesterday (today's data may not be finalized yet)
    const yesterday = new Date();
    yesterday.setDate(yesterday.getDate() - 1);
    selectedDate = yesterday.toISOString().split('T')[0];
    
    datePicker.value = selectedDate;
    datePicker.max = new Date().toISOString().split('T')[0];
    
    // Set min date to 30 days ago
    const minDate = new Date();
    minDate.setDate(minDate.getDate() - 30);
    datePicker.min = minDate.toISOString().split('T')[0];
}

// Setup event listeners
function setupEventListeners() {
    // Date picker change
    document.getElementById('date-picker').addEventListener('change', function(e) {
        selectedDate = e.target.value;
        loadAllData();
    });
    
    // Refresh button
    document.getElementById('refresh-btn').addEventListener('click', function() {
        loadAllData();
    });
    
    // Equipment toggle buttons
    document.querySelectorAll('.toggle-btn').forEach(btn => {
        btn.addEventListener('click', function() {
            document.querySelectorAll('.toggle-btn').forEach(b => b.classList.remove('active'));
            this.classList.add('active');
            selectedEquipment = this.dataset.equipment;
            updateShiftDetails();
        });
    });
}

// Test API connection and find working endpoint
async function testAPIConnection() {
    for (const endpoint of API_ENDPOINTS) {
        try {
            const response = await fetch(`${endpoint}/api/health`, {
                method: 'GET',
                mode: 'cors'
            });
            
            if (response.ok) {
                apiBaseUrl = endpoint;
                console.log('✅ Connected to API:', apiBaseUrl);
                loadAllData();
                return;
            }
        } catch (error) {
            console.log(`❌ Failed to connect to ${endpoint}`);
        }
    }
    
    console.error('❌ Could not connect to any API endpoint');
    showError('Cannot connect to Production Reporting API. Please ensure it is running on port 8084.');
}

// Load all data
async function loadAllData() {
    showLoading();
    
    try {
        await Promise.all([
            loadDailyProduction(),
            loadDowntimeEvents(),
            loadWeeklyTrend()
        ]);
        
        hideLoading();
    } catch (error) {
        console.error('Error loading data:', error);
        showError('Failed to load production data: ' + error.message);
        hideLoading();
    }
}

// Load daily production report
async function loadDailyProduction() {
    try {
        const response = await fetch(`${apiBaseUrl}/api/production/daily?date=${selectedDate}`);
        
        if (!response.ok) {
            if (response.status === 404) {
                showError(`No production data found for ${selectedDate}`);
                return;
            }
            throw new Error(`HTTP ${response.status}: ${response.statusText}`);
        }
        
        const data = await response.json();
        updateSummaryCards(data);
        updateEquipmentCharts(data);
        updateShiftDetails(data);
        
    } catch (error) {
        console.error('Error loading daily production:', error);
        throw error;
    }
}

// Update summary cards
function updateSummaryCards(data) {
    // Total pouches
    document.getElementById('total-pouches').textContent = 
        formatNumber(data.facility_summary.total_pouches);
    
    // Average efficiency
    const efficiency = data.facility_summary.average_efficiency;
    const effElement = document.getElementById('avg-efficiency');
    effElement.textContent = formatPercentage(efficiency);
    effElement.className = 'card-value ' + getQualityClass(efficiency, 'efficiency');
    
    // Total runtime
    document.getElementById('total-runtime').textContent = 
        formatAnalyticsHours(data.facility_summary.total_runtime_hours);
    
    // Total downtime
    document.getElementById('total-downtime').textContent = 
        formatAnalyticsHours(data.facility_summary.total_downtime_hours);
    
    // Data quality
    const quality = data.data_quality.data_completeness_score;
    const qualityElement = document.getElementById('data-quality');
    qualityElement.textContent = `${quality.toFixed(1)}/100`;
    qualityElement.className = 'card-value ' + getQualityClass(quality, 'score');
    
    // Downtime coverage
    const coverage = data.data_quality.downtime_coverage_percent;
    document.getElementById('downtime-coverage').textContent = 
        formatPercentage(coverage);
}

// Update equipment comparison charts
function updateEquipmentCharts(data) {
    const vp1 = data.vp1.daily_totals;
    const vp2 = data.vp2.daily_totals;
    
    // Production comparison chart
    createBarChart('production-chart', 
        'Production Output (Pouches)',
        ['VP1', 'VP2'],
        [vp1.pouches, vp2.pouches],
        '#3b82f6'
    );
    
    // Efficiency comparison chart
    createBarChart('efficiency-chart',
        'Efficiency Comparison (%)',
        ['VP1', 'VP2'],
        [vp1.efficiency_percent, vp2.efficiency_percent],
        '#10b981',
        '%'
    );
}

// Update shift details
function updateShiftDetails(data) {
    if (!data) return;
    
    const equipment = selectedEquipment === 'VP1' ? data.vp1 : data.vp2;
    const dayShift = equipment.day_shift;
    const nightShift = equipment.night_shift;
    
    // Day shift
    document.getElementById('day-pouches').textContent = formatNumber(dayShift.pouches);
    document.getElementById('day-runtime').textContent = formatAnalyticsHours(dayShift.runtime_hours);
    document.getElementById('day-downtime').textContent = formatAnalyticsHours(dayShift.downtime_hours);
    document.getElementById('day-efficiency').textContent = formatPercentage(dayShift.efficiency_percent);
    document.getElementById('day-rate').textContent = formatNumber(Math.round(dayShift.production_rate_per_hour));
    
    // Night shift
    document.getElementById('night-pouches').textContent = formatNumber(nightShift.pouches);
    document.getElementById('night-runtime').textContent = formatAnalyticsHours(nightShift.runtime_hours);
    document.getElementById('night-downtime').textContent = formatAnalyticsHours(nightShift.downtime_hours);
    document.getElementById('night-efficiency').textContent = formatPercentage(nightShift.efficiency_percent);
    document.getElementById('night-rate').textContent = formatNumber(Math.round(nightShift.production_rate_per_hour));
}

// Load downtime events
async function loadDowntimeEvents() {
    try {
        const response = await fetch(`${apiBaseUrl}/api/downtime/events?date=${selectedDate}&limit=10`);
        
        if (!response.ok) {
            console.warn('No downtime events found');
            updateDowntimeTable([]);
            return;
        }
        
        const data = await response.json();
        document.getElementById('total-events-badge').textContent = 
            `${data.total_events} event${data.total_events !== 1 ? 's' : ''}`;
        
        updateDowntimeTable(data.events || []);
        await loadDowntimeSummary();
        
    } catch (error) {
        console.error('Error loading downtime events:', error);
        updateDowntimeTable([]);
    }
}

// Load downtime summary by category
async function loadDowntimeSummary() {
    try {
        const response = await fetch(`${apiBaseUrl}/api/downtime/summary?start_date=${selectedDate}&end_date=${selectedDate}`);
        
        if (!response.ok) {
            return;
        }
        
        const data = await response.json();
        updateDowntimeChart(data);
        updateTopIssues(data);
        
    } catch (error) {
        console.error('Error loading downtime summary:', error);
    }
}

// Update downtime category chart
function updateDowntimeChart(data) {
    const categories = data.by_category || {};
    const labels = Object.keys(categories);
    const values = labels.map(cat => categories[cat].total_hours || 0);
    
    if (labels.length === 0) {
        return;
    }
    
    createDoughnutChart('downtime-category-chart',
        'Downtime by Category',
        labels,
        values
    );
}

// Update top issues list
function updateTopIssues(data) {
    const topIssues = data.top_reasons || [];
    const container = document.getElementById('top-issues-list');
    
    if (topIssues.length === 0) {
        container.innerHTML = '<p class="no-data">No downtime events recorded</p>';
        return;
    }
    
    container.innerHTML = topIssues.slice(0, 5).map((issue, index) => `
        <div class="issue-item ${index === 0 ? '' : (index === 1 ? 'warning' : 'info')}">
            <div class="issue-header">
                <span class="issue-title">${issue.reason_detail || 'Unknown'}</span>
                <span class="issue-count">${issue.occurrences}x</span>
            </div>
            <div class="issue-stats">
                <span>⏱️ ${formatAnalyticsHours(issue.total_hours)}</span>
                <span>📊 ${issue.category || 'Untracked'}</span>
            </div>
        </div>
    `).join('');
}

// Update downtime events table
function updateDowntimeTable(events) {
    const tbody = document.getElementById('events-tbody');
    
    if (events.length === 0) {
        tbody.innerHTML = '<tr><td colspan="7" class="no-data">No downtime events recorded for this date</td></tr>';
        return;
    }
    
    tbody.innerHTML = events.map(event => {
        // Map API response fields to expected format
        const equipment = event.equipment || event.equipment_name || 'Unknown';
        const equipmentClass = equipment.toLowerCase();
        const startTime = event.start_time || event.stoppage_start_time;
        const duration = event.duration_formatted || formatDuration(event.duration_seconds || event.duration_minutes * 60);
        const shift = event.shift || event.shift_type || '-';
        const category = event.category || event.reason_category || '<em>Not categorized</em>';
        const reason = event.reason || event.reason_detail || '-';
        
        // Map acknowledged boolean to status string
        let status = event.status || 'unknown';
        if (typeof event.acknowledged === 'boolean') {
            status = event.acknowledged ? 'acknowledged' : 'open';
        }
        
        return `
        <tr>
            <td><span class="equipment-tag ${equipmentClass}">${equipment}</span></td>
            <td>${formatTime(startTime)}</td>
            <td>${duration}</td>
            <td>${shift}</td>
            <td>${category}</td>
            <td>${reason}</td>
            <td><span class="status-badge ${status}">${status.toUpperCase()}</span></td>
        </tr>
    `}).join('');
}

// Load weekly trend
async function loadWeeklyTrend() {
    try {
        const endDate = new Date(selectedDate);
        const startDate = new Date(selectedDate);
        startDate.setDate(startDate.getDate() - 6);
        
        const start = startDate.toISOString().split('T')[0];
        const end = endDate.toISOString().split('T')[0];
        
        const response = await fetch(`${apiBaseUrl}/api/production/weekly?start_date=${start}&end_date=${end}`);
        
        if (!response.ok) {
            console.warn('No weekly data available');
            return;
        }
        
        const data = await response.json();
        updateWeeklyChart(data);
        
    } catch (error) {
        console.error('Error loading weekly trend:', error);
    }
}

// Update weekly trend chart
function updateWeeklyChart(data) {
    const dailyData = data.daily_breakdown || [];
    
    if (dailyData.length === 0) return;
    
    const labels = dailyData.map(d => formatDate(d.date));
    const vp1Data = dailyData.map(d => d.vp1_pouches || 0);
    const vp2Data = dailyData.map(d => d.vp2_pouches || 0);
    const efficiencyData = dailyData.map(d => d.facility_efficiency || 0);
    
    createLineChart('weekly-trend-chart',
        '7-Day Production Trend',
        labels,
        [
            { label: 'VP1 Pouches', data: vp1Data, yAxisID: 'y' },
            { label: 'VP2 Pouches', data: vp2Data, yAxisID: 'y' },
            { label: 'Efficiency %', data: efficiencyData, yAxisID: 'y1' }
        ]
    );
}

// Chart creation helpers
function createBarChart(canvasId, title, labels, data, color, suffix = '') {
    const ctx = document.getElementById(canvasId);
    if (!ctx) return;
    
    // Destroy existing chart
    if (charts[canvasId]) {
        charts[canvasId].destroy();
    }
    
    charts[canvasId] = new Chart(ctx, {
        type: 'bar',
        data: {
            labels: labels,
            datasets: [{
                label: title,
                data: data,
                backgroundColor: color,
                borderRadius: 8,
                borderSkipped: false
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: {
                legend: {
                    display: false
                },
                title: {
                    display: true,
                    text: title,
                    font: {
                        size: 16,
                        weight: 'bold'
                    }
                },
                tooltip: {
                    callbacks: {
                        label: function(context) {
                            return formatNumber(context.parsed.y) + suffix;
                        }
                    }
                }
            },
            scales: {
                y: {
                    beginAtZero: true,
                    ticks: {
                        callback: function(value) {
                            return formatNumber(value) + suffix;
                        }
                    }
                }
            }
        }
    });
}

function createDoughnutChart(canvasId, title, labels, data) {
    const ctx = document.getElementById(canvasId);
    if (!ctx) return;
    
    if (charts[canvasId]) {
        charts[canvasId].destroy();
    }
    
    const colors = [
        '#ef4444', '#f59e0b', '#10b981', '#3b82f6', 
        '#8b5cf6', '#ec4899', '#06b6d4', '#84cc16'
    ];
    
    charts[canvasId] = new Chart(ctx, {
        type: 'doughnut',
        data: {
            labels: labels,
            datasets: [{
                data: data,
                backgroundColor: colors.slice(0, labels.length),
                borderWidth: 0
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: {
                legend: {
                    position: 'right'
                },
                title: {
                    display: true,
                    text: title,
                    font: {
                        size: 16,
                        weight: 'bold'
                    }
                },
                tooltip: {
                    callbacks: {
                        label: function(context) {
                            const label = context.label || '';
                            const value = formatAnalyticsHours(context.parsed);
                            const total = context.dataset.data.reduce((a, b) => a + b, 0);
                            const percent = ((context.parsed / total) * 100).toFixed(1);
                            return `${label}: ${value} (${percent}%)`;
                        }
                    }
                }
            }
        }
    });
}

function createLineChart(canvasId, title, labels, datasets) {
    const ctx = document.getElementById(canvasId);
    if (!ctx) return;
    
    if (charts[canvasId]) {
        charts[canvasId].destroy();
    }
    
    const colors = ['#3b82f6', '#ec4899', '#10b981'];
    const chartDatasets = datasets.map((ds, index) => ({
        label: ds.label,
        data: ds.data,
        borderColor: colors[index],
        backgroundColor: colors[index] + '20',
        tension: 0.3,
        fill: index === 2 ? false : true,
        yAxisID: ds.yAxisID || 'y'
    }));
    
    charts[canvasId] = new Chart(ctx, {
        type: 'line',
        data: {
            labels: labels,
            datasets: chartDatasets
        },
        options: {
            responsive: true,
            maintainAspectRatio: true,
            interaction: {
                mode: 'index',
                intersect: false
            },
            plugins: {
                title: {
                    display: true,
                    text: title,
                    font: {
                        size: 16,
                        weight: 'bold'
                    }
                },
                legend: {
                    position: 'top'
                }
            },
            scales: {
                y: {
                    type: 'linear',
                    display: true,
                    position: 'left',
                    beginAtZero: true,
                    ticks: {
                        callback: function(value) {
                            return formatNumber(value);
                        }
                    }
                },
                y1: {
                    type: 'linear',
                    display: true,
                    position: 'right',
                    beginAtZero: true,
                    max: 100,
                    grid: {
                        drawOnChartArea: false
                    },
                    ticks: {
                        callback: function(value) {
                            return value + '%';
                        }
                    }
                }
            }
        }
    });
}

// Formatting helpers
function formatNumber(num) {
    if (num === null || num === undefined) return '---';
    return num.toLocaleString('en-US');
}

function formatPercentage(num) {
    if (num === null || num === undefined) return '---%';
    return num.toFixed(1) + '%';
}

function formatAnalyticsHours(hours) {
    if (hours === null || hours === undefined) return '--h';
    return hours.toFixed(1) + 'h';
}

function formatDate(dateStr) {
    const date = new Date(dateStr);
    return date.toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
}

function formatTime(timestamp) {
    const date = new Date(timestamp);
    return date.toLocaleTimeString('en-US', { 
        hour: '2-digit', 
        minute: '2-digit',
        hour12: false 
    });
}

function formatDuration(seconds) {
    if (!seconds) return '-';
    const hours = Math.floor(seconds / 3600);
    const minutes = Math.floor((seconds % 3600) / 60);
    
    if (hours > 0) {
        return `${hours}h ${minutes}m`;
    }
    return `${minutes}m`;
}

function getQualityClass(value, type) {
    if (type === 'efficiency') {
        if (value >= 75) return 'quality-excellent';
        if (value >= 60) return 'quality-good';
        if (value >= 45) return 'quality-fair';
        return 'quality-poor';
    }
    
    if (type === 'score') {
        if (value >= 85) return 'quality-excellent';
        if (value >= 70) return 'quality-good';
        if (value >= 50) return 'quality-fair';
        return 'quality-poor';
    }
    
    return '';
}

// Loading and error states
function showLoading() {
    document.querySelectorAll('.card-value').forEach(el => {
        el.classList.add('loading');
    });
}

function hideLoading() {
    document.querySelectorAll('.card-value').forEach(el => {
        el.classList.remove('loading');
    });
}

function showError(message) {
    const alertDiv = document.createElement('div');
    alertDiv.style.cssText = `
        position: fixed;
        top: 20px;
        right: 20px;
        background: #fee2e2;
        color: #991b1b;
        padding: 1rem 1.5rem;
        border-radius: 8px;
        box-shadow: 0 4px 12px rgba(0,0,0,0.15);
        z-index: 9999;
        max-width: 400px;
        font-weight: 500;
    `;
    alertDiv.textContent = message;
    document.body.appendChild(alertDiv);
    
    setTimeout(() => {
        alertDiv.remove();
    }, 5000);
}
