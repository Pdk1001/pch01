// WebSocket client for dashboard

console.log('✅ websocket.js loaded');

class WebSocketClient {
    constructor() {
        console.log('🔌 WebSocketClient constructor called');
        this.ws = null;
        this.reconnectInterval = 5000; // 5 seconds
        this.reconnectAttempts = 0;
        this.maxReconnectAttempts = 10;
        this.isConnected = false;
        this.url = this.getWebSocketURL();
        this.dataHandler = null;
        
        this.connect();
    }
    
    /**
     * Get WebSocket URL based on current page location
     */
    getWebSocketURL() {
        const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
        const host = window.location.host;
        return `${protocol}//${host}/ws`;
    }
    
    /**
     * Set the data handler callback
     */
    setDataHandler(handler) {
        this.dataHandler = handler;
    }
    
    /**
     * Connect to WebSocket server
     */
    connect() {
        try {
            console.log(`🔌 Attempting WebSocket connection to: ${this.url}`);
            log('info', `Connecting to WebSocket at ${this.url}`);
            this.ws = new WebSocket(this.url);
            
            this.ws.onopen = () => {
                console.log('✅ WebSocket CONNECTED successfully');
                log('info', 'WebSocket connected');
                this.isConnected = true;
                this.reconnectAttempts = 0;
                updateConnectionStatus(true);
            };
            
            this.ws.onmessage = (event) => {
                this.handleMessage(event);
            };
            
            this.ws.onclose = (event) => {
                console.log(`❌ WebSocket CLOSED: code=${event.code}, reason=${event.reason}`);
                log('warn', `WebSocket closed: ${event.code} - ${event.reason}`);
                this.isConnected = false;
                updateConnectionStatus(false);
                this.scheduleReconnect();
            };
            
            this.ws.onerror = (error) => {
                console.error('❌ WebSocket ERROR:', error);
                log('error', `WebSocket error: ${error}`);
                this.isConnected = false;
                updateConnectionStatus(false);
            };
            
        } catch (error) {
            console.error('❌ WebSocket connection exception:', error);
            log('error', `WebSocket connection error: ${error.message}`);
            this.scheduleReconnect();
        }
    }
    
    /**
     * Handle incoming WebSocket messages
     */
    handleMessage(event) {
        const message = safeJsonParse(event.data);
        if (!message) {
            log('warn', 'Invalid JSON received from WebSocket');
            return;
        }
        
        switch (message.type) {
            case 'data_update':
                if (this.dataHandler && message.data) {
                    this.dataHandler(message.data);
                    updateElement('last-update', formatTimestamp(message.timestamp));
                }
                break;
                
            case 'alarm_notification':
                if (message.data) {
                    this.handleAlarmNotification(message.data);
                }
                break;
                
            case 'ping':
                // Server ping - connection is alive
                break;
                
            case 'error':
                log('error', `Server error: ${message.error}`);
                break;
                
            default:
                log('warn', `Unknown message type: ${message.type}`);
        }
    }
    
    /**
     * Schedule reconnection attempt
     */
    scheduleReconnect() {
        if (this.reconnectAttempts >= this.maxReconnectAttempts) {
            log('error', 'Max reconnection attempts reached');
            return;
        }
        
        this.reconnectAttempts++;
        const delay = this.reconnectInterval * Math.min(this.reconnectAttempts, 5); // Exponential backoff
        
        log('info', `Scheduling reconnection attempt ${this.reconnectAttempts} in ${delay}ms`);
        
        setTimeout(() => {
            if (!this.isConnected) {
                this.connect();
            }
        }, delay);
    }
    
    /**
     * Send message to server
     */
    send(message) {
        if (this.ws && this.ws.readyState === WebSocket.OPEN) {
            this.ws.send(JSON.stringify(message));
        } else {
            log('warn', 'WebSocket not connected, cannot send message');
        }
    }
    
    /**
     * Close WebSocket connection
     */
    close() {
        if (this.ws) {
            this.ws.close();
        }
    }
    
    /**
     * Get connection status
     */
    getConnectionStatus() {
        return this.isConnected;
    }
}

// Create global WebSocket client instance
let wsClient = null;

/**
 * Initialize WebSocket connection
 */
function initializeWebSocket() {
    if (wsClient) {
        wsClient.close();
    }
    
    wsClient = new WebSocketClient();
    return wsClient;
}

/**
 * Get the WebSocket client instance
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