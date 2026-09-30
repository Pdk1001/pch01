// Dashboard JavaScript with Navigation Support
class Dashboard {
    constructor() {
        this.lastUpdateTime = new Date();
        this.currentPage = 'overview';
        this.isConnected = false;
        this.initializeEventListeners();
        this.initializeWebSocket();
        this.showPage('overview'); // Show overview page by default
    }

    initializeEventListeners() {
        console.log('Initializing dashboard event listeners...');
        
        // Navigation event listeners
        document.addEventListener('click', (e) => {
            // Handle navigation links
            if (e.target.closest('.nav-link') || e.target.closest('.view-details-btn')) {
                const link = e.target.closest('.nav-link') || e.target.closest('.view-details-btn');
                
                console.log('=== LINK CLICKED DEBUG ===');
                console.log('Link element:', link);
                console.log('Link href:', link?.href);
                console.log('Link classes:', link?.className);
                console.log('Has external-link class:', link?.classList.contains('external-link'));
                console.log('Link data-page:', link?.dataset.page);
                
                // Don't prevent default for external links
                if (link && link.classList.contains('external-link')) {
                    console.log('✅ External link detected - allowing normal navigation');
                    return; // Allow normal link behavior
                }
                
                console.log('❌ Internal link - preventing default');
                e.preventDefault();
                const page = link.dataset.page;
                console.log('Navigation clicked:', page);
                if (page) {
                    this.showPage(page);
                }
            }
        });

        // Handle browser back/forward buttons
        window.addEventListener('popstate', (e) => {
            const page = e.state?.page || 'overview';
            this.showPage(page, false);
        });
        
        console.log('Dashboard event listeners initialized');
    }

    showPage(page, updateHistory = true) {
        // Hide all pages
        document.querySelectorAll('.page-content').forEach(p => p.classList.add('hidden'));
        
        // Remove active class from all nav links
        document.querySelectorAll('.nav-link').forEach(link => link.classList.remove('active'));
        
        // Show target page
        const targetPage = document.getElementById(`${page}-page`);
        if (targetPage) {
            targetPage.classList.remove('hidden');
            this.currentPage = page;
            
            // Update page title
            const titleMap = {
                'overview': 'Production Overview',
                'production': 'Production Monitoring',
                'reports': 'Production Reports',
                'analytics': 'Production Analytics',
                'alarms': 'Alarm Management',
                'volpak1': 'Volpak 1 Filler',
                'volpak2': 'Volpak 2 Filler',
                'downtime': 'Downtime Tracking',
                'hmps-overview': 'HMPS Overview',
                'hmps-reports': 'HMPS Reports',
                'hmps-analytics': 'HMPS Analytics',
                'hmps-technical': 'HMPS Technical Diagnostics',
                'hmps-downtime': 'HMPS Downtime Tracking'
            };
            document.getElementById('page-title').textContent = titleMap[page] || 'Dashboard';
            
            // Update active nav link
            const navLink = document.querySelector(`.nav-link[data-page="${page}"]`);
            if (navLink) {
                navLink.classList.add('active');
            }
            
            // Dispatch page changed event for alarm manager
            document.dispatchEvent(new CustomEvent('pageChanged', { detail: { page } }));
            
            // Handle page-specific initialization
            this.handlePageSpecificActions(page);
            
            // Update browser history
            if (updateHistory) {
                const url = page === 'overview' ? '/dashboard' : `/dashboard#${page}`;
                window.history.pushState({ page }, '', url);
            }
        }
    }

    handlePageSpecificActions(page) {
        // Page-specific initialization
        if (page === 'reports') {
            // Initialize report date to today
            const dateInput = document.getElementById('report-date');
            if (dateInput && !dateInput.value) {
                const today = new Date().toISOString().split('T')[0];
                dateInput.value = today;
            }
        }

        if (page === 'analytics') {
            // Trigger analytics data load if analytics page is active
            // Analytics.js will auto-initialize on page load via DOMContentLoaded
            console.log('Analytics page activated');
            // Initialize or refresh analytics
            if (typeof window.initializeAnalytics === 'function') {
                console.log('Calling window.initializeAnalytics()...');
                window.initializeAnalytics();
            } else {
                console.warn('⚠️ window.initializeAnalytics not found - analytics.js may not be loaded yet');
            }
        }
    }

    initializeWebSocket() {
        console.log('🚀 Dashboard: Initializing WebSocket connection...');
        console.log('🔍 Dashboard: Checking if WebSocketClient is defined:', typeof WebSocketClient);
        
        if (typeof WebSocketClient !== 'undefined') {
            console.log('✅ Dashboard: WebSocketClient is available, creating instance...');
            this.wsManager = new WebSocketClient();
            // The WebSocketClient calls dataHandler with the message data directly
            this.wsManager.setDataHandler((data) => {
                console.log('Received data from WebSocket:', data);
                this.handleWebSocketData(data);
            });
            console.log('✅ Dashboard: WebSocket initialized successfully');
        } else {
            console.error('❌ Dashboard: WebSocketClient not available - websocket.js may not have loaded');
        }
    }

    handleWebSocketData(data) {
        // The data is already extracted from the WebSocket message
        console.log('Processing dashboard data:', data);
        
        this.lastUpdateTime = new Date();
        this.updateLastUpdateDisplay();

        // Update connection status
        if (data.connection_status) {
            this.updateConnectionStatus(data.connection_status === 'online');
        }

        // Update VP1 data
        if (data.equipment && data.equipment.vp1) {
            console.log('Updating VP1 data:', data.equipment.vp1);
            this.updateVP1Data(data.equipment.vp1);
            
            // Update VP1 shift performance data
            if (data.equipment.vp1.shift_performance) {
                console.log('Updating VP1 shift performance:', data.equipment.vp1.shift_performance);
                this.updateVP1ShiftPerformance(data.equipment.vp1.shift_performance);
            }
        }

        // Update VP2 data
        if (data.equipment && data.equipment.vp2) {
            console.log('Updating VP2 data:', data.equipment.vp2);
            this.updateVP2Data(data.equipment.vp2);
            
            // Update shift performance data
            if (data.equipment.vp2.shift_performance) {
                console.log('Updating shift performance:', data.equipment.vp2.shift_performance);
                this.updateShiftPerformance(data.equipment.vp2.shift_performance);
            }
        }

        // Update Overview page production metrics (Phase 3 - V2 Architecture)
        if (data.tags) {
            this.updateOverviewProductionMetrics(data.tags);
        }
    }

    updateVP1Data(vp1Data) {
        const status = vp1Data.status || 'unknown';
        const batchCount = vp1Data.batch_count || 0;

        // Update overview page
        this.updateStatusDisplay('vp1-status', { status: status, text: status.toUpperCase() });
        this.updateBatchCount('vp1-batch', batchCount);

        // Update detail page
        this.updateStatusDisplay('vp1-detail-status', { status: status, text: status.toUpperCase() });
        this.updateBatchCount('vp1-detail-batch', batchCount);
    }

    updateVP2Data(vp2Data) {
        const status = vp2Data.status || 'unknown';
        const batchCount = vp2Data.batch_count || 0;

        // Update overview page
        this.updateStatusDisplay('vp2-status', { status: status, text: status.toUpperCase() });
        this.updateBatchCount('vp2-batch', batchCount);

        // Update detail page
        this.updateStatusDisplay('vp2-detail-status', { status: status, text: status.toUpperCase() });
        this.updateBatchCount('vp2-detail-batch', batchCount);
    }

    updateShiftPerformance(shiftData) {
        // This function is deprecated - now using array-based extraction from tags
        // Kept for backward compatibility but data comes from updateOverviewProductionMetrics
        console.log('VP2 shift performance (legacy - use Overview metrics):', shiftData);
    }

    updateVP1ShiftPerformance(shiftData) {
        // This function is deprecated - now using array-based extraction from tags
        // Kept for backward compatibility but data comes from updateOverviewProductionMetrics
        console.log('VP1 shift performance (legacy - use Overview metrics):', shiftData);
    }

    updateStatusDisplay(elementId, statusData) {
        const statusIndicator = document.getElementById(elementId);
        if (!statusIndicator) return;

        const statusDot = statusIndicator.querySelector('.status-dot');
        const statusText = statusIndicator.querySelector('.status-text');

        if (statusDot) {
            statusDot.className = `status-dot ${statusData.status}`;
        }

        if (statusText) {
            statusText.textContent = statusData.text;
            statusText.className = `status-text ${statusData.status}`;
        }
    }

    updateBatchCount(elementId, count) {
        this.updateElement(elementId, count.toLocaleString());
    }

    updateElement(elementId, value) {
        const element = document.getElementById(elementId);
        if (element) {
            element.textContent = value;
        }
    }

    formatTime(seconds) {
        const hours = Math.floor(seconds / 3600);
        const minutes = Math.floor((seconds % 3600) / 60);
        return `${hours}h ${minutes}m`;
    }

    // Helper function to convert Shift_Day index to day name
    getDayName(index) {
        const days = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];
        return days[index] || 'Unknown';
    }

    // Helper function to calculate efficiency percentage
    calculateEfficiency(runtime, downtime) {
        const total = runtime + downtime;
        if (total === 0) return 0;
        return ((runtime / total) * 100).toFixed(1);
    }

    // Helper function to calculate production rate (pouches per hour)
    calculateRate(pouches, runtimeSeconds) {
        if (runtimeSeconds === 0) return 0;
        return Math.round((pouches / runtimeSeconds) * 3600);
    }

    // Update Overview page production metrics (Phase 3 - V2 Architecture)
    updateOverviewProductionMetrics(tags) {
        // Extract Shift_Day index (current shift index: 0-6)
        const currentIndex = tags['Shift_Day'];
        if (currentIndex === undefined || currentIndex === null) {
            console.log('Shift_Day not available, skipping production metrics update');
            return;
        }

        // Calculate previous shift index (handle rollover: 0 -> 6)
        const previousIndex = currentIndex === 0 ? 6 : currentIndex - 1;
        
        // Get day names for display
        const currentDayName = this.getDayName(currentIndex);
        const previousDayName = this.getDayName(previousIndex);

        console.log(`Updating production metrics - Current Index: ${currentIndex}, Previous Index: ${previousIndex}`);

        // --- CURRENT SHIFT PERFORMANCE (Live Data) ---
        // Determine which shift we're currently in based on time (GMT+2)
        const now = new Date();
        const currentHour = now.getHours();
        const isNightShift = currentHour < 7 || currentHour >= 19; // Night: 19:00-07:00, Day: 07:00-19:00
        const currentShiftIcon = isNightShift ? '🌙' : '☀️';
        const currentShiftName = isNightShift ? 'Night' : 'Day';
        
        console.log(`Current time: ${currentHour}:00, Shift: ${currentShiftName}`);

        // VP1 Current Shift - Read appropriate shift based on current time
        let vp1_current_pouches, vp1_current_runtime, vp1_current_downtime;
        
        if (isNightShift) {
            vp1_current_pouches = tags[`VP1_NS_Total_Pouch_Count[${currentIndex}]`] || 0;
            const vp1_runtime_ms = tags[`VP1_NS_Running_Time[${currentIndex}]`] || 0;
            const vp1_downtime_ms = tags[`VP1_NS_Stopped_Time[${currentIndex}]`] || 0;
            vp1_current_runtime = vp1_runtime_ms / 1000;  // Convert ms to seconds
            vp1_current_downtime = vp1_downtime_ms / 1000;
        } else {
            vp1_current_pouches = tags[`VP1_DS_Total_Pouch_Count[${currentIndex}]`] || 0;
            const vp1_runtime_ms = tags[`VP1_DS_Running_Time[${currentIndex}]`] || 0;
            const vp1_downtime_ms = tags[`VP1_DS_Stopped_Time[${currentIndex}]`] || 0;
            vp1_current_runtime = vp1_runtime_ms / 1000;  // Convert ms to seconds
            vp1_current_downtime = vp1_downtime_ms / 1000;
        }
        
        const vp1_current_efficiency = this.calculateEfficiency(vp1_current_runtime, vp1_current_downtime);
        const vp1_current_rate = this.calculateRate(vp1_current_pouches, vp1_current_runtime);

        // VP1 Day Shift (DS) - Always fetch for detail page Morning display
        const vp1_ds_runtime_ms = tags[`VP1_DS_Running_Time[${currentIndex}]`] || 0;
        const vp1_ds_downtime_ms = tags[`VP1_DS_Stopped_Time[${currentIndex}]`] || 0;
        const vp1_ds_runtime = vp1_ds_runtime_ms / 1000;
        const vp1_ds_downtime = vp1_ds_downtime_ms / 1000;
        const vp1_ds_efficiency = this.calculateEfficiency(vp1_ds_runtime, vp1_ds_downtime);

        // VP2 Current Shift - Read appropriate shift based on current time (same as VP1: milliseconds)
        let vp2_current_pouches, vp2_current_runtime, vp2_current_downtime;
        
        if (isNightShift) {
            vp2_current_pouches = tags[`VP2_NS_Total_Pouch_Count[${currentIndex}]`] || 0;
            const vp2_runtime_ms = tags[`VP2_NS_Running_Time[${currentIndex}]`] || 0;
            const vp2_downtime_ms = tags[`VP2_NS_Stopped_Time[${currentIndex}]`] || 0;
            vp2_current_runtime = vp2_runtime_ms / 1000;  // Convert ms to seconds
            vp2_current_downtime = vp2_downtime_ms / 1000;
        } else {
            vp2_current_pouches = tags[`VP2_DS_Total_Pouch_Count[${currentIndex}]`] || 0;
            const vp2_runtime_ms = tags[`VP2_DS_Running_Time[${currentIndex}]`] || 0;
            const vp2_downtime_ms = tags[`VP2_DS_Stopped_Time[${currentIndex}]`] || 0;
            vp2_current_runtime = vp2_runtime_ms / 1000;  // Convert ms to seconds
            vp2_current_downtime = vp2_downtime_ms / 1000;
        }
        
        const vp2_current_efficiency = this.calculateEfficiency(vp2_current_runtime, vp2_current_downtime);
        const vp2_current_rate = this.calculateRate(vp2_current_pouches, vp2_current_runtime);

        // VP2 Day Shift (DS) - Always fetch for detail page Morning display
        const vp2_ds_runtime_ms = tags[`VP2_DS_Running_Time[${currentIndex}]`] || 0;
        const vp2_ds_downtime_ms = tags[`VP2_DS_Stopped_Time[${currentIndex}]`] || 0;
        const vp2_ds_runtime = vp2_ds_runtime_ms / 1000;
        const vp2_ds_downtime = vp2_ds_downtime_ms / 1000;
        const vp2_ds_efficiency = this.calculateEfficiency(vp2_ds_runtime, vp2_ds_downtime);

        // Combined Current Shift
        const combined_pouches = vp1_current_pouches + vp2_current_pouches;
        const combined_runtime = vp1_current_runtime + vp2_current_runtime;
        const combined_downtime = vp1_current_downtime + vp2_current_downtime;
        const combined_efficiency = this.calculateEfficiency(combined_runtime, combined_downtime);
        const combined_rate = this.calculateRate(combined_pouches, combined_runtime);

        // Update Current Shift DOM elements with day and shift type (concise format)
        // HTML already has "Current Shift - " prefix, so we only add "Wednesday Day" or "Wednesday Night"
        this.updateElement('vp1-shift-index', `${currentDayName} ${currentShiftIcon} ${currentShiftName}`);
        this.updateElement('vp1-current-runtime', this.formatTime(vp1_current_runtime));
        this.updateElement('vp1-current-downtime', this.formatTime(vp1_current_downtime));
        this.updateElement('vp1-current-efficiency', `${vp1_current_efficiency}%`);
        this.updateElement('vp1-current-pouches', vp1_current_pouches.toLocaleString());
        this.updateElement('vp1-current-rate', `${vp1_current_rate.toLocaleString()} pouches/hr`);

        this.updateElement('vp2-shift-index', `${currentDayName} ${currentShiftIcon} ${currentShiftName}`);
        this.updateElement('vp2-current-runtime', this.formatTime(vp2_current_runtime));
        this.updateElement('vp2-current-downtime', this.formatTime(vp2_current_downtime));
        this.updateElement('vp2-current-efficiency', `${vp2_current_efficiency}%`);
        this.updateElement('vp2-current-pouches', vp2_current_pouches.toLocaleString());
        this.updateElement('vp2-current-rate', `${vp2_current_rate.toLocaleString()} pouches/hr`);

        this.updateElement('combined-current-pouches', combined_pouches.toLocaleString());
        this.updateElement('combined-current-efficiency', `${combined_efficiency}%`);
        this.updateElement('combined-current-rate', `${combined_rate.toLocaleString()} pouches/hr`);

        // --- PREVIOUS SHIFT SUMMARY (Historical Data - Frozen) ---
        // Shows complete previous day (Day Shift + Night Shift combined)
        
        // VP1 Previous Day - Combine both Day and Night shifts
        const vp1_prev_ds_pouches = tags[`VP1_DS_Total_Pouch_Count[${previousIndex}]`] || 0;
        const vp1_prev_ns_pouches = tags[`VP1_NS_Total_Pouch_Count[${previousIndex}]`] || 0;
        const vp1_prev_pouches = vp1_prev_ds_pouches + vp1_prev_ns_pouches;
        
        const vp1_prev_ds_runtime_ms = tags[`VP1_DS_Running_Time[${previousIndex}]`] || 0;
        const vp1_prev_ns_runtime_ms = tags[`VP1_NS_Running_Time[${previousIndex}]`] || 0;
        const vp1_prev_runtime = (vp1_prev_ds_runtime_ms + vp1_prev_ns_runtime_ms) / 1000;
        
        const vp1_prev_ds_downtime_ms = tags[`VP1_DS_Stopped_Time[${previousIndex}]`] || 0;
        const vp1_prev_ns_downtime_ms = tags[`VP1_NS_Stopped_Time[${previousIndex}]`] || 0;
        const vp1_prev_downtime = (vp1_prev_ds_downtime_ms + vp1_prev_ns_downtime_ms) / 1000;
        
        const vp1_prev_efficiency = this.calculateEfficiency(vp1_prev_runtime, vp1_prev_downtime);

        // VP2 Previous Day - Combine both Day and Night shifts (ARRAY TAGS ARE IN MILLISECONDS)
        const vp2_prev_ds_pouches = tags[`VP2_DS_Total_Pouch_Count[${previousIndex}]`] || 0;
        const vp2_prev_ns_pouches = tags[`VP2_NS_Total_Pouch_Count[${previousIndex}]`] || 0;
        const vp2_prev_pouches = vp2_prev_ds_pouches + vp2_prev_ns_pouches;
        
        const vp2_prev_ds_runtime_ms = tags[`VP2_DS_Running_Time[${previousIndex}]`] || 0;  // In milliseconds
        const vp2_prev_ns_runtime_ms = tags[`VP2_NS_Running_Time[${previousIndex}]`] || 0;  // In milliseconds
        const vp2_prev_runtime = (vp2_prev_ds_runtime_ms + vp2_prev_ns_runtime_ms) / 1000;  // Convert to seconds
        
        const vp2_prev_ds_downtime_ms = tags[`VP2_DS_Stopped_Time[${previousIndex}]`] || 0;  // In milliseconds
        const vp2_prev_ns_downtime_ms = tags[`VP2_NS_Stopped_Time[${previousIndex}]`] || 0;  // In milliseconds
        const vp2_prev_downtime = (vp2_prev_ds_downtime_ms + vp2_prev_ns_downtime_ms) / 1000;  // Convert to seconds
        
        const vp2_prev_efficiency = this.calculateEfficiency(vp2_prev_runtime, vp2_prev_downtime);

        // Combined Previous Day (Full 24 hours)
        const prev_combined_pouches = vp1_prev_pouches + vp2_prev_pouches;
        const prev_combined_runtime = vp1_prev_runtime + vp2_prev_runtime;
        const prev_combined_downtime = vp1_prev_downtime + vp2_prev_downtime;
        const prev_combined_efficiency = this.calculateEfficiency(prev_combined_runtime, prev_combined_downtime);

        // Update Previous Shift DOM elements with day name only (no index)
        this.updateElement('previous-shift-index', previousDayName);
        
        this.updateElement('vp1-previous-pouches', vp1_prev_pouches.toLocaleString());
        this.updateElement('vp1-previous-runtime', this.formatTime(vp1_prev_runtime));
        this.updateElement('vp1-previous-efficiency', `${vp1_prev_efficiency}%`);

        this.updateElement('vp2-previous-pouches', vp2_prev_pouches.toLocaleString());
        this.updateElement('vp2-previous-runtime', this.formatTime(vp2_prev_runtime));
        this.updateElement('vp2-previous-efficiency', `${vp2_prev_efficiency}%`);

        this.updateElement('combined-previous-pouches', prev_combined_pouches.toLocaleString());
        this.updateElement('combined-previous-efficiency', `${prev_combined_efficiency}%`);

        // Log for debugging
        console.log('Production metrics updated:', {
            currentShift: {
                index: currentIndex,
                day: currentDayName,
                vp1: { pouches: vp1_current_pouches, runtime: vp1_current_runtime, efficiency: vp1_current_efficiency },
                vp2: { pouches: vp2_current_pouches, runtime: vp2_current_runtime, efficiency: vp2_current_efficiency },
                combined: { pouches: combined_pouches, efficiency: combined_efficiency, rate: combined_rate }
            },
            previousDay: {
                index: previousIndex,
                day: previousDayName,
                vp1: { 
                    pouches: vp1_prev_pouches, 
                    runtime: vp1_prev_runtime, 
                    downtime: vp1_prev_downtime,
                    efficiency: vp1_prev_efficiency 
                },
                vp2: { 
                    pouches: vp2_prev_pouches, 
                    runtime: vp2_prev_runtime, 
                    downtime: vp2_prev_downtime,
                    efficiency: vp2_prev_efficiency 
                },
                combined: { 
                    pouches: prev_combined_pouches, 
                    runtime: prev_combined_runtime,
                    downtime: prev_combined_downtime,
                    efficiency: prev_combined_efficiency 
                }
            }
        });

        // Update VP1 Detail Page (Morning = Day Shift, Night = Night Shift from current day)
        // Morning Shift = Current Day Shift (DS arrays with currentIndex)
        this.updateElement('vp1-morning-efficiency', `${vp1_ds_efficiency}%`);
        this.updateElement('vp1-morning-running', this.formatTime(vp1_ds_runtime));
        this.updateElement('vp1-morning-stopped', this.formatTime(vp1_ds_downtime));
        
        // Night Shift = Current Night Shift (NS arrays with currentIndex)
        const vp1_current_ns_runtime_ms = tags[`VP1_NS_Running_Time[${currentIndex}]`] || 0;
        const vp1_current_ns_downtime_ms = tags[`VP1_NS_Stopped_Time[${currentIndex}]`] || 0;
        const vp1_current_ns_runtime = vp1_current_ns_runtime_ms / 1000;
        const vp1_current_ns_downtime = vp1_current_ns_downtime_ms / 1000;
        const vp1_current_ns_efficiency = this.calculateEfficiency(vp1_current_ns_runtime, vp1_current_ns_downtime);
        
        this.updateElement('vp1-night-efficiency', `${vp1_current_ns_efficiency}%`);
        this.updateElement('vp1-night-running', this.formatTime(vp1_current_ns_runtime));
        this.updateElement('vp1-night-stopped', this.formatTime(vp1_current_ns_downtime));

        // Update VP2 Detail Page (Morning = Day Shift, Night = Night Shift from current day)
        // Morning Shift = Current Day Shift (DS arrays with currentIndex)
        this.updateElement('vp2-morning-efficiency', `${vp2_ds_efficiency}%`);
        this.updateElement('vp2-morning-running', this.formatTime(vp2_ds_runtime));
        this.updateElement('vp2-morning-stopped', this.formatTime(vp2_ds_downtime));
        
        // Night Shift = Current Night Shift (NS arrays with currentIndex)
        const vp2_current_ns_runtime_ms = tags[`VP2_NS_Running_Time[${currentIndex}]`] || 0;
        const vp2_current_ns_downtime_ms = tags[`VP2_NS_Stopped_Time[${currentIndex}]`] || 0;
        const vp2_current_ns_runtime = vp2_current_ns_runtime_ms / 1000;
        const vp2_current_ns_downtime = vp2_current_ns_downtime_ms / 1000;
        const vp2_current_ns_efficiency = this.calculateEfficiency(vp2_current_ns_runtime, vp2_current_ns_downtime);
        
        this.updateElement('vp2-night-efficiency', `${vp2_current_ns_efficiency}%`);
        this.updateElement('vp2-night-running', this.formatTime(vp2_current_ns_runtime));
        this.updateElement('vp2-night-stopped', this.formatTime(vp2_current_ns_downtime));
    }

    updateConnectionStatus(connected) {
        this.isConnected = connected;
        const statusDot = document.getElementById('status-dot');
        const connectionText = document.getElementById('connection-text');

        if (statusDot && connectionText) {
            if (connected) {
                statusDot.className = 'status-dot online';
                connectionText.textContent = 'Connected';
            } else {
                statusDot.className = 'status-dot offline';
                connectionText.textContent = 'Disconnected';
            }
        }
    }

    updateLastUpdateDisplay() {
        const lastUpdateElement = document.getElementById('last-update');
        if (lastUpdateElement) {
            const timeString = this.lastUpdateTime.toLocaleTimeString();
            lastUpdateElement.textContent = `Last Update: ${timeString}`;
        }
    }

    // Debugging methods
    refreshConnection() {
        if (this.wsManager) {
            this.wsManager.close();
            setTimeout(() => {
                this.wsManager.connect();
            }, 1000);
        }
    }

    getStatus() {
        return {
            currentPage: this.currentPage,
            isConnected: this.isConnected,
            lastUpdate: this.lastUpdateTime,
            hasWebSocket: !!this.wsManager
        };
    }
}

// Initialize dashboard when DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    window.dashboard = new Dashboard();
    
    // Handle initial page load from URL hash
    const hash = window.location.hash.substring(1);
    if (hash && [
        'overview', 'production', 'reports', 'alarms', 'volpak1', 'volpak2', 'downtime',
        'hmps-overview', 'hmps-reports', 'hmps-analytics', 'hmps-technical', 'hmps-downtime'
    ].includes(hash)) {
        window.dashboard.showPage(hash, false);
    }
    
    // Expose debugging functions
    window.refreshDashboard = () => window.dashboard.refreshConnection();
    window.getDashboardStatus = () => window.dashboard.getStatus();
});