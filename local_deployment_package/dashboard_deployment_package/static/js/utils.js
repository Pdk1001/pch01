// Utility functions for the dashboard

/**
 * Formats seconds into hours and minutes display
 * @param {number} totalSeconds - Total seconds to format
 * @returns {string} Formatted time string (e.g., "2h 30m")
 */
function formatTime(totalSeconds) {
    if (!totalSeconds || totalSeconds === 0) {
        return "0h 0m";
    }
    
    const hours = Math.floor(totalSeconds / 3600);
    const minutes = Math.floor((totalSeconds % 3600) / 60);
    
    return `${hours}h ${minutes}m`;
}

/**
 * Formats a timestamp for display
 * @param {string|Date} timestamp - Timestamp to format
 * @returns {string} Formatted time string (HH:MM:SS)
 */
function formatTimestamp(timestamp) {
    const date = new Date(timestamp);
    if (isNaN(date.getTime())) {
        return "--:--:--";
    }
    
    return date.toLocaleTimeString('en-GB', {
        timeZone: 'Africa/Johannesburg',
        hour12: false,
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit'
    });
}

/**
 * Formats efficiency percentage for display
 * @param {number} efficiency - Efficiency percentage (0-100)
 * @returns {string} Formatted percentage string
 */
function formatEfficiency(efficiency) {
    if (!efficiency || isNaN(efficiency)) {
        return "0%";
    }
    
    return Math.round(efficiency) + "%";
}

/**
 * Updates the status indicator elements
 * @param {string} elementId - Base element ID (without suffix)
 * @param {string} status - Status value ("running", "stopped", "unknown")
 */
function updateStatusIndicator(elementId, status) {
    const dotElement = document.getElementById(elementId + '-dot');
    const textElement = document.getElementById(elementId + '-text');
    
    if (dotElement && textElement) {
        // Remove all status classes
        dotElement.className = 'status-dot';
        textElement.className = 'status-text';
        
        // Add current status class
        dotElement.classList.add(status);
        textElement.classList.add(status);
        textElement.textContent = status.toUpperCase();
    }
}

/**
 * Updates a text element safely
 * @param {string} elementId - Element ID
 * @param {string|number} value - Value to set
 */
function updateElement(elementId, value) {
    const element = document.getElementById(elementId);
    if (element) {
        element.textContent = value;
    }
}

/**
 * Updates the connection status indicator
 * @param {boolean} isConnected - Whether connected to WebSocket
 */
function updateConnectionStatus(isConnected) {
    const statusDot = document.getElementById('status-dot');
    const statusText = document.getElementById('connection-text');
    
    if (statusDot && statusText) {
        statusDot.className = 'status-dot';
        
        if (isConnected) {
            statusDot.classList.add('online');
            statusText.textContent = 'Online';
        } else {
            statusDot.classList.add('offline');
            statusText.textContent = 'Offline';
        }
    }
}

/**
 * Updates the system time display
 */
function updateSystemTime() {
    const timeElement = document.getElementById('system-time');
    if (timeElement) {
        const now = new Date();
        timeElement.textContent = now.toLocaleString('en-GB', {
            timeZone: 'Africa/Johannesburg',
            year: 'numeric',
            month: '2-digit',
            day: '2-digit',
            hour: '2-digit',
            minute: '2-digit',
            second: '2-digit',
            hour12: false
        });
    }
}

/**
 * Logs messages with timestamp for debugging
 * @param {string} level - Log level (info, warn, error)
 * @param {string} message - Message to log
 */
function log(level, message) {
    const timestamp = new Date().toISOString();
    console[level](`[${timestamp}] ${message}`);
}

/**
 * Safely parses JSON with error handling
 * @param {string} jsonString - JSON string to parse
 * @returns {object|null} Parsed object or null if invalid
 */
function safeJsonParse(jsonString) {
    try {
        return JSON.parse(jsonString);
    } catch (error) {
        log('error', `JSON parse error: ${error.message}`);
        return null;
    }
}

/**
 * Debounce function to limit rapid calls
 * @param {Function} func - Function to debounce
 * @param {number} wait - Wait time in milliseconds
 * @returns {Function} Debounced function
 */
function debounce(func, wait) {
    let timeout;
    return function executedFunction(...args) {
        const later = () => {
            clearTimeout(timeout);
            func(...args);
        };
        clearTimeout(timeout);
        timeout = setTimeout(later, wait);
    };
}

// Start system time updates
setInterval(updateSystemTime, 1000);
updateSystemTime(); // Initial call