// API Polling client for dashboard (replaces WebSocket for operator station)

console.log('✅ websocket.js loaded');

class WebSocketClient {
    constructor() {
        console.log('🔌 WebSocketClient constructor called (using API polling)');
        this.pollingInterval = 2000; // 2 seconds
        this.pollTimer = null;
        this.isConnected = false;
        this.apiBaseUrl = this.getAPIBaseURL();
        this.dataHandler = null;
        this.equipmentStates = {
            vp1: { status: 'unknown', stoppage_start_time: null, duration_seconds: 0 },
            vp2: { status: 'unknown', stoppage_start_time: null, duration_seconds: 0 }
        };
        
        this.connect();
    }
    
    /**
     * Get API base URL based on current page location
     */
    getAPIBaseURL() {
        // For operator station deployment (port 8089) or local testing (localhost),
        // connect to downtime tracker API on 10.109.10.11:8083
        const isOperatorStation = window.location.port === '8089';
        const isLocalhost = window.location.hostname === 'localhost' || 
                           window.location.hostname === '127.0.0.1' ||
                           window.location.hostname === '10.109.10.197';
        
        if (isOperatorStation || isLocalhost) {
            console.log('🔌 Connecting to downtime tracker API at 10.109.10.11:8083');
            return 'http://10.109.10.11:8083/api';
        }
        
        // Default: use same server
        const protocol = window.location.protocol;
        const hostname = window.location.hostname;
        console.log(`🔌 Connecting to API at ${protocol}//${hostname}:8083`);
        return `${protocol}//${hostname}:8083/api`;
    }
    
    /**
     * Set the data handler callback
     */
    setDataHandler(handler) {
        this.dataHandler = handler;
    }
    
    /**
     * Start polling the API
     */
    connect() {
        console.log(`🔌 Starting API polling: ${this.apiBaseUrl}/downtime/active`);
        log('info', `Starting API polling at ${this.apiBaseUrl}`);
        
        this.isConnected = true;
        updateConnectionStatus(true);
        
        // Initial poll
        this.pollData();
        
        // Set up polling interval
        this.pollTimer = setInterval(() => {
            this.pollData();
        }, this.pollingInterval);
    }
    
    /**
     * Poll the API for active stoppages and shift summary
     */
    async pollData() {
        try {
            // Fetch active stoppages, shift summary, and PLC tags in parallel
            const [activeResponse, shiftResponse, plcResponse] = await Promise.all([
                fetch(`${this.apiBaseUrl}/downtime/active`),
                fetch(`${this.apiBaseUrl}/downtime/summary/shift`),
                fetch('/api/plc/tags') // PLC tags from same server
            ]);
            
            if (!activeResponse.ok || !shiftResponse.ok) {
                throw new Error(`API returned ${activeResponse.status} / ${shiftResponse.status}`);
            }
            
            const activeStoppages = await activeResponse.json();
            const shiftSummary = await shiftResponse.json();
            
            // PLC tags may not be available yet (503), so handle gracefully
            let plcData = null;
            if (plcResponse.ok) {
                plcData = await plcResponse.json();
            } else {
                console.log('⚠️  PLC tags not available yet');
            }
            
            this.processData(activeStoppages, shiftSummary, plcData);
            
            // Update connection status
            if (!this.isConnected) {
                console.log('✅ API connection restored');
                log('info', 'API connection restored');
                this.isConnected = true;
                updateConnectionStatus(true);
            }
            
        } catch (error) {
            console.error('❌ API polling error:', error);
            if (this.isConnected) {
                log('error', `API polling error: ${error.message}`);
                this.isConnected = false;
                updateConnectionStatus(false);
            }
        }
    }
    
    /**
     * Process active stoppages and shift summary data
     */
    processData(activeStoppages, shiftSummary, plcData) {
        // Reset both equipment to running
        this.equipmentStates.vp1 = { status: 'running', stoppage_start_time: null, duration_seconds: 0 };
        this.equipmentStates.vp2 = { status: 'running', stoppage_start_time: null, duration_seconds: 0 };
        
        // Update states for any active stoppages
        if (Array.isArray(activeStoppages) && activeStoppages.length > 0) {
            activeStoppages.forEach(stoppage => {
                const equipmentKey = stoppage.equipment_name.toLowerCase();
                if (this.equipmentStates[equipmentKey]) {
                    this.equipmentStates[equipmentKey] = {
                        status: 'stopped',
                        stoppage_start_time: stoppage.stoppage_start_time,
                        duration_seconds: stoppage.duration_seconds || 0
                    };
                }
            });
        }
        
        // Build data object in format expected by dashboard
        const data = {
            equipment: {
                vp1: {
                    status: this.equipmentStates.vp1.status,
                    batch_count: 0, // Not available from downtime tracker
                    shift_performance: this.buildShiftPerformance('VP1', shiftSummary, plcData)
                },
                vp2: {
                    status: this.equipmentStates.vp2.status,
                    batch_count: 0, // Not available from downtime tracker
                    shift_performance: this.buildShiftPerformance('VP2', shiftSummary, plcData)
                }
            },
            plc_tags: plcData && plcData.tags ? plcData.tags : null,
            timestamp: new Date().toISOString()
        };
        
        // Call data handler if set
        if (this.dataHandler) {
            this.dataHandler(data);
        }
    }
    
    /**
     * Build shift performance object from shift summary data
     */
    buildShiftPerformance(equipment, shiftSummary, plcData) {
        console.log(`📊 buildShiftPerformance called for ${equipment}`, { 
            hasShiftSummary: !!shiftSummary, 
            hasPlcData: !!plcData,
            plcDataKeys: plcData ? Object.keys(plcData) : []
        });
        
        if (!shiftSummary || !shiftSummary.equipment_stats) {
            console.warn(`⚠️  No shift summary for ${equipment}`);
            return null;
        }
        
        const stats = shiftSummary.equipment_stats[equipment];
        if (!stats) {
            console.warn(`⚠️  No stats for ${equipment} in shift summary`);
            return null;
        }
        
        // Convert shift type to display format
        const shiftDisplay = shiftSummary.shift_type || '';
        const shiftDate = shiftSummary.shift_date || '';
        
        console.log(`✅ Building shift performance: ${equipment}, shift: ${shiftDisplay}`);
        
        // CRITICAL: Array tags use DAY-OF-MONTH indexing [1-31], NOT cumulative historical!
        // Example: VP1_DS_Runtime[5] = runtime for the 5th day of THIS month
        // On August 5th, index [5] contains TODAY's accumulated shift data
        
        const currentDay = new Date().getDate(); // Get day of month (1-31)
        const shiftPrefix = shiftDisplay.toUpperCase().includes('DAY') ? 'DS' : 'NS';
        
        let runtimeMinutes = null;
        let pouchCount = null;
        let efficiency = null;
        let rate = null;
        
        // Extract values from PLC tags if available
        if (plcData && plcData.tags) {
            // Tag names: VP1_DS_Runtime[5], VP1_DS_Pouches[5], VP1_DS_Downtime[5]
            const runtimeTag = `${equipment}_${shiftPrefix}_Runtime[${currentDay}]`;
            const pouchTag = `${equipment}_${shiftPrefix}_Pouches[${currentDay}]`;
            const downtimeTag = `${equipment}_${shiftPrefix}_Downtime[${currentDay}]`;
            
            console.log(`🔍 Looking for tags: ${runtimeTag}, ${pouchTag}, ${downtimeTag}`);
            console.log(`🔍 PLC data has ${Object.keys(plcData.tags).length} tags`);
            
            const runtimeMs = plcData.tags[runtimeTag];
            const downtimeMs = plcData.tags[downtimeTag];
            const pouches = plcData.tags[pouchTag];
            
            console.log(`✅ Runtime: ${runtimeMs}, Downtime: ${downtimeMs}, Pouches: ${pouches}`);
            
            // DEBUG: Show in page title
            if (equipment === 'VP1') {
                document.title = `VP1: R=${runtimeMs} D=${downtimeMs} P=${pouches}`;
            }
            
            // Convert milliseconds to minutes
            if (typeof runtimeMs === 'number') {
                runtimeMinutes = Math.round(runtimeMs / 60000); // ms to minutes
            }
            
            if (typeof pouches === 'number') {
                pouchCount = pouches;
            }
            
            // Calculate efficiency: Runtime / (Runtime + Downtime) * 100
            if (typeof runtimeMs === 'number' && typeof downtimeMs === 'number') {
                const totalTime = runtimeMs + downtimeMs;
                if (totalTime > 0) {
                    efficiency = Math.round((runtimeMs / totalTime) * 100);
                }
            }
            
            // Calculate rate: pouches per hour
            if (typeof pouches === 'number' && typeof runtimeMs === 'number' && runtimeMs > 0) {
                const runtimeHours = runtimeMs / 3600000; // ms to hours
                rate = Math.round(pouches / runtimeHours);
            }
        }
        
        return {
            shift_type: shiftDisplay,
            shift_date: shiftDate,
            downtime_minutes: stats.total_downtime_minutes || 0,
            runtime_minutes: runtimeMinutes,
            pouch_count: pouchCount,
            efficiency: efficiency,
            rate: rate
        };
    }
    
    /**
     * Send message to server (not applicable for API polling)
     */
    send(message) {
        log('warn', 'send() not supported in API polling mode');
    }
    
    /**
     * Stop polling
     */
    close() {
        if (this.pollTimer) {
            clearInterval(this.pollTimer);
            this.pollTimer = null;
        }
        this.isConnected = false;
        updateConnectionStatus(false);
    }
    
    /**
     * Get connection status
     */
    getConnectionStatus() {
        return this.isConnected;
    }
}

// Create global client instance
let wsClient = null;

/**
 * Initialize API polling connection
 */
function initializeWebSocket() {
    if (wsClient) {
        wsClient.close();
    }
    
    wsClient = new WebSocketClient();
    return wsClient;
}

/**
 * Get the client instance
 */
function getWebSocketClient() {
    return wsClient;
}

// Add this function near the end of the file (after getWebSocketClient)
function handleAlarmNotificationDispatch(notification) {
    // If alarm manager is present on the page, notify it
    try {
        if (window.alarmManager && typeof window.alarmManager.loadActiveAlarms === 'function') {
            // Trigger a refresh of alarms and display a brief notification
            window.alarmManager.loadAlarmSummary();
            window.alarmManager.loadActiveAlarms();
        }

        // Skip UI toast to avoid red alarm banners on top of the page; data refresh still occurs.
        return;
    } catch (err) {
        console.warn('Failed to dispatch alarm notification to UI', err);
    }
}

// Wire up the class method to call the dispatcher
WebSocketClient.prototype.handleAlarmNotification = function(notification) {
    handleAlarmNotificationDispatch(notification);
};

console.log('✅ websocket.js fully loaded - WebSocketClient class available:', typeof WebSocketClient);