// Debug interface for InvenIT
class DebugInterface {
    constructor() {
        this.debugPanel = null;
        this.logs = [];
        this.init();
    }

    init() {
        this.createDebugPanel();
        this.interceptConsole();
        this.interceptFetch();
    }

    createDebugPanel() {
        // Create debug panel
        this.debugPanel = document.createElement('div');
        this.debugPanel.id = 'debug-panel';
        this.debugPanel.innerHTML = `
            <div id="debug-header">
                <h4>🐛 Debug Console</h4>
                <button id="debug-toggle">Hide</button>
                <button id="debug-clear">Clear</button>
            </div>
            <div id="debug-content">
                <div id="debug-logs"></div>
            </div>
        `;
        
        // Add styles
        const style = document.createElement('style');
        style.textContent = `
            #debug-panel {
                position: fixed;
                bottom: 0;
                right: 0;
                width: 400px;
                height: 300px;
                background: #1a1a1a;
                color: #00ff00;
                border: 1px solid #333;
                font-family: 'Courier New', monospace;
                font-size: 12px;
                z-index: 9999;
                display: flex;
                flex-direction: column;
            }
            #debug-header {
                background: #333;
                padding: 5px 10px;
                display: flex;
                justify-content: space-between;
                align-items: center;
                border-bottom: 1px solid #555;
            }
            #debug-header h4 {
                margin: 0;
                color: #fff;
            }
            #debug-header button {
                background: #555;
                color: #fff;
                border: none;
                padding: 2px 8px;
                cursor: pointer;
                margin-left: 5px;
            }
            #debug-content {
                flex: 1;
                overflow-y: auto;
                padding: 10px;
            }
            .debug-log {
                margin-bottom: 5px;
                padding: 2px 0;
                border-bottom: 1px solid #333;
            }
            .debug-error { color: #ff4444; }
            .debug-warn { color: #ffaa00; }
            .debug-info { color: #00aaff; }
            .debug-success { color: #00ff00; }
            .debug-timestamp { color: #888; font-size: 10px; }
        `;
        document.head.appendChild(style);
        document.body.appendChild(this.debugPanel);

        // Add event listeners
        document.getElementById('debug-toggle').onclick = () => this.toggle();
        document.getElementById('debug-clear').onclick = () => this.clear();
    }

    log(message, type = 'info') {
        const timestamp = new Date().toLocaleTimeString();
        const logEntry = {
            timestamp,
            message,
            type
        };
        
        this.logs.push(logEntry);
        this.displayLog(logEntry);
    }

    displayLog(logEntry) {
        const logsContainer = document.getElementById('debug-logs');
        const logDiv = document.createElement('div');
        logDiv.className = `debug-log debug-${logEntry.type}`;
        logDiv.innerHTML = `
            <span class="debug-timestamp">[${logEntry.timestamp}]</span>
            <span>${logEntry.message}</span>
        `;
        logsContainer.appendChild(logDiv);
        logsContainer.scrollTop = logsContainer.scrollHeight;
    }

    interceptConsole() {
        const originalLog = console.log;
        const originalError = console.error;
        const originalWarn = console.warn;

        console.log = (...args) => {
            this.log(args.join(' '), 'info');
            originalLog.apply(console, args);
        };

        console.error = (...args) => {
            this.log(args.join(' '), 'error');
            originalError.apply(console, args);
        };

        console.warn = (...args) => {
            this.log(args.join(' '), 'warn');
            originalWarn.apply(console, args);
        };
    }

    interceptFetch() {
        const originalFetch = window.fetch;
        
        window.fetch = async (...args) => {
            const [url, options] = args;
            this.log(`🌐 REQUEST: ${options?.method || 'GET'} ${url}`, 'info');
            
            try {
                const response = await originalFetch(...args);
                
                if (response.ok) {
                    this.log(`✅ RESPONSE: ${response.status} ${url}`, 'success');
                } else {
                    this.log(`❌ RESPONSE: ${response.status} ${response.statusText} ${url}`, 'error');
                }
                
                return response;
            } catch (error) {
                this.log(`💥 FETCH ERROR: ${error.message} ${url}`, 'error');
                throw error;
            }
        };
    }

    toggle() {
        const content = document.getElementById('debug-content');
        const button = document.getElementById('debug-toggle');
        
        if (content.style.display === 'none') {
            content.style.display = 'block';
            button.textContent = 'Hide';
        } else {
            content.style.display = 'none';
            button.textContent = 'Show';
        }
    }

    clear() {
        this.logs = [];
        document.getElementById('debug-logs').innerHTML = '';
    }
}

// Initialize debug interface
const debugInterface = new DebugInterface();

// Add global debug functions
window.debugLog = (message, type) => debugInterface.log(message, type);
window.debugError = (message) => debugInterface.log(message, 'error');
window.debugSuccess = (message) => debugInterface.log(message, 'success');

// Log initialization
debugInterface.log('🚀 Debug interface initialized', 'success');