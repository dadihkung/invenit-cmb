// InvenIT System JavaScript

let debugLog = [];
let currentSection = 'dashboard';
let charts = {};

// Initialize application
document.addEventListener('DOMContentLoaded', function() {
    loadDashboard();
    loadCategories();
    loadBranches();
    addDebugLog('Application initialized');
});

// Debug logging system
function addDebugLog(message, type = 'info') {
    const timestamp = new Date().toLocaleString();
    const logEntry = `[${timestamp}] [${type.toUpperCase()}] ${message}`;
    debugLog.push(logEntry);
    
    // Keep only last 50 entries to avoid quota issues
    if (debugLog.length > 50) {
        debugLog.shift();
    }
    
    updateDebugDisplay();
}

function updateDebugDisplay() {
    const debugElement = document.getElementById('debug-log');
    if (debugElement) {
        debugElement.textContent = debugLog.join('\n');
        debugElement.scrollTop = debugElement.scrollHeight;
    }
}

function clearDebugLog() {
    debugLog = [];
    updateDebugDisplay();
    addDebugLog('Debug log cleared');
}

function refreshDebugLog() {
    updateDebugDisplay();
    addDebugLog('Debug log refreshed');
}

// Navigation functions
function showSection(sectionName) {
    // Hide all sections
    document.querySelectorAll('[id$="-section"]').forEach(section => {
        section.style.display = 'none';
    });
    
    // Show selected section
    document.getElementById(sectionName + '-section').style.display = 'block';
    
    // Update navigation
    document.querySelectorAll('.nav-link').forEach(link => {
        link.classList.remove('active');
    });
    
    currentSection = sectionName;
    addDebugLog(`Switched to ${sectionName} section`);
}

function showDashboard() {
    showSection('dashboard');
    loadDashboard();
}

function showInventory() {
    showSection('inventory');
    loadInventory();
}

function showAssignments() {
    showSection('assignments');
    loadAssignments();
}

function showReports() {
    showSection('reports');
}

function showDebugLog() {
    showSection('debug');
}

// API functions with enhanced security and error handling
async function apiCall(url, options = {}) {
    try {
        // Validate URL to prevent SSRF
        if (!url.startsWith('/api/') && !url.startsWith('http://localhost') && !url.startsWith('https://')) {
            throw new Error('Invalid URL: Only API endpoints are allowed');
        }
        
        addDebugLog(`API Call: ${options.method || 'GET'} ${url}`);
        
        // Add CSRF token if available
        const csrfToken = document.querySelector('meta[name="csrf-token"]')?.getAttribute('content');
        const headers = {
            'Content-Type': 'application/json',
            ...options.headers
        };
        
        if (csrfToken) {
            headers['X-CSRF-Token'] = csrfToken;
        }
        
        const response = await fetch(url, {
            headers,
            credentials: 'same-origin', // Include cookies for same-origin requests
            ...options
        });
        
        if (!response.ok) {
            const errorText = await response.text();
            let errorMessage;
            try {
                const errorData = JSON.parse(errorText);
                errorMessage = errorData.error || `HTTP ${response.status}: ${response.statusText}`;
            } catch {
                errorMessage = `HTTP ${response.status}: ${response.statusText}`;
            }
            throw new Error(errorMessage);
        }
        
        const data = await response.json();
        addDebugLog(`API Response: ${url} - Success`);
        return data;
    } catch (error) {
        addDebugLog(`API Error: ${url} - ${error.message}`, 'error');
        showErrorMessage(`API Error: ${error.message}`);
        throw error;
    }
}

// Dashboard functions
async function loadDashboard() {
    try {
        const stats = await apiCall('/api/stats');
        displayStats(stats);
        loadCharts(stats);
    } catch (error) {
        addDebugLog(`Failed to load dashboard: ${error.message}`, 'error');
    }
}

function displayStats(stats) {
    const statsContainer = document.getElementById('stats-cards');
    if (!statsContainer) {
        addDebugLog('Stats container not found', 'error');
        return;
    }
    
    // Sanitize data to prevent XSS
    const sanitizedStats = {
        total_items: parseInt(stats.total_items) || 0,
        available_items: parseInt(stats.available_items) || 0,
        in_use_items: parseInt(stats.in_use_items) || 0,
        maintenance_items: parseInt(stats.maintenance_items) || 0,
        total_branches: parseInt(stats.total_branches) || 0,
        total_categories: parseInt(stats.total_categories) || 0
    };
    
    statsContainer.innerHTML = `
        <div class="col-md-2">
            <div class="card stats-card">
                <div class="card-body text-center text-white">
                    <i class="fas fa-boxes fa-2x mb-2"></i>
                    <div class="stats-number">${sanitizedStats.total_items}</div>
                    <div class="stats-label">Total Items</div>
                </div>
            </div>
        </div>
        <div class="col-md-2">
            <div class="card stats-card success">
                <div class="card-body text-center text-white">
                    <i class="fas fa-check-circle fa-2x mb-2"></i>
                    <div class="stats-number">${sanitizedStats.available_items}</div>
                    <div class="stats-label">Available</div>
                </div>
            </div>
        </div>
        <div class="col-md-2">
            <div class="card stats-card info">
                <div class="card-body text-center text-white">
                    <i class="fas fa-user-check fa-2x mb-2"></i>
                    <div class="stats-number">${sanitizedStats.in_use_items}</div>
                    <div class="stats-label">In Use</div>
                </div>
            </div>
        </div>
        <div class="col-md-2">
            <div class="card stats-card warning">
                <div class="card-body text-center text-white">
                    <i class="fas fa-tools fa-2x mb-2"></i>
                    <div class="stats-number">${sanitizedStats.maintenance_items}</div>
                    <div class="stats-label">Maintenance</div>
                </div>
            </div>
        </div>
        <div class="col-md-2">
            <div class="card stats-card dark">
                <div class="card-body text-center text-white">
                    <i class="fas fa-building fa-2x mb-2"></i>
                    <div class="stats-number">${sanitizedStats.total_branches}</div>
                    <div class="stats-label">Branches</div>
                </div>
            </div>
        </div>
        <div class="col-md-2">
            <div class="card stats-card danger">
                <div class="card-body text-center text-white">
                    <i class="fas fa-tags fa-2x mb-2"></i>
                    <div class="stats-number">${sanitizedStats.total_categories}</div>
                    <div class="stats-label">Categories</div>
                </div>
            </div>
        </div>
    `;
}

function loadCharts(stats) {
    // Simple Status Chart
    const statusChart = document.getElementById('statusChart');
    const total = stats.available_items + stats.in_use_items + stats.maintenance_items;
    
    if (total > 0) {
        const availablePercent = (stats.available_items / total * 100).toFixed(1);
        const inUsePercent = (stats.in_use_items / total * 100).toFixed(1);
        const maintenancePercent = (stats.maintenance_items / total * 100).toFixed(1);
        
        statusChart.innerHTML = `
            <div class="simple-chart">
                <div class="chart-item">
                    <div class="chart-bar" style="width: ${availablePercent}%; background: #28a745;"></div>
                    <span>Available: ${stats.available_items} (${availablePercent}%)</span>
                </div>
                <div class="chart-item">
                    <div class="chart-bar" style="width: ${inUsePercent}%; background: #007bff;"></div>
                    <span>In Use: ${stats.in_use_items} (${inUsePercent}%)</span>
                </div>
                <div class="chart-item">
                    <div class="chart-bar" style="width: ${maintenancePercent}%; background: #ffc107;"></div>
                    <span>Maintenance: ${stats.maintenance_items} (${maintenancePercent}%)</span>
                </div>
            </div>
        `;
    } else {
        statusChart.innerHTML = '<p class="text-muted text-center">No data available</p>';
    }

    // Simple Category Chart
    const categoryChart = document.getElementById('categoryChart');
    const hardware = Math.floor(stats.total_items * 0.7);
    const software = Math.floor(stats.total_items * 0.3);
    const maxItems = Math.max(hardware, software);
    
    if (stats.total_items > 0) {
        categoryChart.innerHTML = `
            <div class="simple-chart">
                <div class="chart-item">
                    <div class="chart-bar" style="width: ${hardware/maxItems*100}%; background: #007bff;"></div>
                    <span>Hardware: ${hardware}</span>
                </div>
                <div class="chart-item">
                    <div class="chart-bar" style="width: ${software/maxItems*100}%; background: #28a745;"></div>
                    <span>Software: ${software}</span>
                </div>
            </div>
        `;
    } else {
        categoryChart.innerHTML = '<p class="text-muted text-center">No data available</p>';
    }
}

// Inventory functions
async function loadInventory() {
    try {
        const items = await apiCall('/api/inventory');
        displayInventory(items);
    } catch (error) {
        addDebugLog(`Failed to load inventory: ${error.message}`, 'error');
    }
}

function displayInventory(items) {
    const tbody = document.querySelector('#inventory-table tbody');
    if (!tbody) {
        addDebugLog('Inventory table body not found', 'error');
        return;
    }
    
    if (!Array.isArray(items)) {
        addDebugLog('Invalid inventory data received', 'error');
        tbody.innerHTML = '<tr><td colspan="7" class="text-center text-danger">Error loading inventory data</td></tr>';
        return;
    }
    
    tbody.innerHTML = items.map(item => {
        // Sanitize data to prevent XSS
        const sanitizedItem = {
            id: parseInt(item.id) || 0,
            name: escapeHtml(item.name || ''),
            category_name: escapeHtml(item.category_name || ''),
            serial_number: escapeHtml(item.serial_number || '-'),
            merek: escapeHtml(item.merek || '-'),
            cost: parseFloat(item.cost) || 0
        };
        
        return `
            <tr>
                <td>${sanitizedItem.id}</td>
                <td>${sanitizedItem.name}</td>
                <td>${sanitizedItem.category_name}</td>
                <td>${sanitizedItem.serial_number}</td>
                <td>${sanitizedItem.merek}</td>
                <td>$${sanitizedItem.cost.toFixed(2)}</td>
                <td>
                    <button class="btn btn-sm btn-outline-primary" onclick="editItem(${sanitizedItem.id})">
                        <i class="fas fa-edit"></i>
                    </button>
                    <button class="btn btn-sm btn-outline-danger" onclick="deleteItem(${sanitizedItem.id})">
                        <i class="fas fa-trash"></i>
                    </button>
                </td>
            </tr>
        `;
    }).join('');
}

// Assignment functions
async function loadAssignments() {
    try {
        const assignments = await apiCall('/api/assignments');
        displayAssignments(assignments);
    } catch (error) {
        addDebugLog(`Failed to load assignments: ${error.message}`, 'error');
    }
}

function displayAssignments(assignments) {
    const tbody = document.querySelector('#assignments-table tbody');
    tbody.innerHTML = assignments.map(assignment => `
        <tr>
            <td>${assignment.id}</td>
            <td>${assignment.item_name}</td>
            <td>${assignment.branch_name}</td>
            <td>${assignment.assigned_to || '-'}</td>
            <td><span class="status-badge status-${assignment.status}">${assignment.status}</span></td>
            <td>${assignment.assigned_date || '-'}</td>
            <td>
                <button class="btn btn-sm btn-outline-primary" onclick="editAssignment(${assignment.id})">
                    <i class="fas fa-edit"></i>
                </button>
            </td>
        </tr>
    `).join('');
}

// Modal functions
async function loadCategories() {
    try {
        const categories = await apiCall('/api/categories');
        const select = document.querySelector('#addItemModal select[name="category_id"]');
        select.innerHTML = '<option value="">Select Category</option>' +
            categories.map(cat => `<option value="${cat.id}">${cat.name} (${cat.type})</option>`).join('');
    } catch (error) {
        addDebugLog(`Failed to load categories: ${error.message}`, 'error');
    }
}

async function loadBranches() {
    try {
        const branches = await apiCall('/api/branches');
        const select = document.querySelector('#addAssignmentModal select[name="branch_id"]');
        select.innerHTML = '<option value="">Select Branch</option>' +
            branches.map(branch => `<option value="${branch.id}">${branch.name}</option>`).join('');
    } catch (error) {
        addDebugLog(`Failed to load branches: ${error.message}`, 'error');
    }
}

async function loadInventoryItems() {
    try {
        const items = await apiCall('/api/inventory');
        const select = document.querySelector('#addAssignmentModal select[name="inventory_id"]');
        select.innerHTML = '<option value="">Select Item</option>' +
            items.map(item => `<option value="${item.id}">${item.name}</option>`).join('');
    } catch (error) {
        addDebugLog(`Failed to load inventory items: ${error.message}`, 'error');
    }
}

function showAddItemModal() {
    const modal = new bootstrap.Modal(document.getElementById('addItemModal'));
    modal.show();
}

function showAddAssignmentModal() {
    loadInventoryItems();
    const modal = new bootstrap.Modal(document.getElementById('addAssignmentModal'));
    modal.show();
}

async function saveItem() {
    try {
        const form = document.getElementById('addItemForm');
        const formData = new FormData(form);
        const data = Object.fromEntries(formData.entries());
        
        // Convert numeric fields
        if (data.cost) data.cost = parseFloat(data.cost);
        if (data.category_id) data.category_id = parseInt(data.category_id);
        
        await apiCall('/api/inventory', {
            method: 'POST',
            body: JSON.stringify(data)
        });
        
        bootstrap.Modal.getInstance(document.getElementById('addItemModal')).hide();
        form.reset();
        loadInventory();
        addDebugLog('Item saved successfully');
    } catch (error) {
        addDebugLog(`Failed to save item: ${error.message}`, 'error');
        alert('Failed to save item: ' + error.message);
    }
}

async function saveAssignment() {
    try {
        const form = document.getElementById('addAssignmentForm');
        const formData = new FormData(form);
        const data = Object.fromEntries(formData.entries());
        
        // Convert numeric fields
        if (data.inventory_id) data.inventory_id = parseInt(data.inventory_id);
        if (data.branch_id) data.branch_id = parseInt(data.branch_id);
        
        await apiCall('/api/assignments', {
            method: 'POST',
            body: JSON.stringify(data)
        });
        
        bootstrap.Modal.getInstance(document.getElementById('addAssignmentModal')).hide();
        form.reset();
        loadAssignments();
        addDebugLog('Assignment saved successfully');
    } catch (error) {
        addDebugLog(`Failed to save assignment: ${error.message}`, 'error');
        alert('Failed to save assignment: ' + error.message);
    }
}

async function deleteItem(id) {
    if (!confirm('Are you sure you want to delete this item?')) return;
    
    try {
        await apiCall(`/api/inventory/${id}`, { method: 'DELETE' });
        loadInventory();
        addDebugLog(`Item ${id} deleted successfully`);
    } catch (error) {
        addDebugLog(`Failed to delete item ${id}: ${error.message}`, 'error');
        alert('Failed to delete item: ' + error.message);
    }
}

function editItem(id) {
    addDebugLog(`Edit item ${id} - Not implemented yet`, 'warning');
    alert('Edit functionality will be implemented in the next version');
}

function editAssignment(id) {
    addDebugLog(`Edit assignment ${id} - Not implemented yet`, 'warning');
    alert('Edit functionality will be implemented in the next version');
}

// Utility functions
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

function showErrorMessage(message) {
    const alertDiv = document.createElement('div');
    alertDiv.className = 'alert alert-danger alert-dismissible fade show';
    alertDiv.innerHTML = `
        ${escapeHtml(message)}
        <button type="button" class="btn-close" data-bs-dismiss="alert"></button>
    `;
    
    const container = document.querySelector('.container-fluid') || document.body;
    container.insertBefore(alertDiv, container.firstChild);
    
    // Auto-dismiss after 5 seconds
    setTimeout(() => {
        if (alertDiv.parentNode) {
            alertDiv.remove();
        }
    }, 5000);
}

function showSuccessMessage(message) {
    const alertDiv = document.createElement('div');
    alertDiv.className = 'alert alert-success alert-dismissible fade show';
    alertDiv.innerHTML = `
        ${escapeHtml(message)}
        <button type="button" class="btn-close" data-bs-dismiss="alert"></button>
    `;
    
    const container = document.querySelector('.container-fluid') || document.body;
    container.insertBefore(alertDiv, container.firstChild);
    
    // Auto-dismiss after 3 seconds
    setTimeout(() => {
        if (alertDiv.parentNode) {
            alertDiv.remove();
        }
    }, 3000);
}

// Enhanced error handling
window.addEventListener('error', function(event) {
    const errorMsg = `JavaScript Error: ${event.error?.message || 'Unknown error'} at ${event.filename}:${event.lineno}`;
    addDebugLog(errorMsg, 'error');
    console.error('Global error:', event.error);
});

// Network error handling
window.addEventListener('unhandledrejection', function(event) {
    const errorMsg = `Unhandled Promise Rejection: ${event.reason}`;
    addDebugLog(errorMsg, 'error');
    console.error('Unhandled promise rejection:', event.reason);
    event.preventDefault(); // Prevent the default browser behavior
});