// InvenIT Application JavaScript - Updated for New Structure
console.log('InvenIT App Loaded - New Structure');

let currentSection = 'dashboard';
let inventoryData = [];
let divisionsData = [];
let branchesData = [];
let categoriesData = [];

// Initialize application
document.addEventListener('DOMContentLoaded', function() {
    loadDashboard();
    setupNavigation();
    loadInitialData();
});

// Setup navigation
function setupNavigation() {
    document.querySelectorAll('.nav-link').forEach(link => {
        link.addEventListener('click', function(e) {
            e.preventDefault();
            const href = this.getAttribute('href');
            if (href.startsWith('/')) {
                const section = href.substring(1) || 'dashboard';
                showSection(section);
            }
        });
    });
}

// Show specific section
function showSection(section) {
    // Hide all sections
    document.querySelectorAll('[id$="-section"]').forEach(el => {
        el.style.display = 'none';
    });
    
    // Show target section
    const targetSection = document.getElementById(section + '-section');
    if (targetSection) {
        targetSection.style.display = 'block';
        currentSection = section;
        
        // Load section data
        switch(section) {
            case 'dashboard':
                loadDashboard();
                break;
            case 'inventory':
                loadInventory();
                break;
            case 'divisions':
                loadDivisions();
                break;
            case 'branches':
                loadBranches();
                break;
            case 'categories':
                loadCategories();
                break;
            case 'reports':
                loadReports();
                break;
        }
    }
    
    // Update active nav
    document.querySelectorAll('.nav-link').forEach(link => {
        link.classList.remove('active');
        if (link.getAttribute('href') === '/' + section) {
            link.classList.add('active');
        }
    });
}

// Load initial data
function loadInitialData() {
    Promise.all([
        fetch('/api/branches').then(r => r.json()),
        fetch('/api/categories').then(r => r.json()),
        fetch('/api/divisions').then(r => r.json())
    ]).then(([branches, categories, divisions]) => {
        branchesData = branches;
        categoriesData = categories;
        divisionsData = divisions;
        populateDropdowns();
    }).catch(error => {
        console.error('Error loading initial data:', error);
    });
}

// Populate dropdowns
function populateDropdowns() {
    // Categories
    const categorySelects = document.querySelectorAll('select[name="category_id"]');
    categorySelects.forEach(select => {
        select.innerHTML = '<option value="">Select Category</option>';
        categoriesData.forEach(cat => {
            select.innerHTML += `<option value="${cat.id}">${cat.name} (${cat.type})</option>`;
        });
    });
    
    // Branches
    const branchSelects = document.querySelectorAll('select[name="branch_id"]');
    branchSelects.forEach(select => {
        select.innerHTML = '<option value="">Select Branch</option>';
        branchesData.forEach(branch => {
            select.innerHTML += `<option value="${branch.id}">${branch.name}</option>`;
        });
    });
    
    // Divisions
    const divisionSelects = document.querySelectorAll('select[name="division_id"]');
    divisionSelects.forEach(select => {
        select.innerHTML = '<option value="">Select Division</option>';
        divisionsData.forEach(division => {
            select.innerHTML += `<option value="${division.id}">${division.name}</option>`;
        });
    });
}

// Dashboard functions
function loadDashboard() {
    fetch('/api/stats')
        .then(response => response.json())
        .then(data => {
            updateStatsCards(data);
            updateCharts(data);
        })
        .catch(error => {
            console.error('Error loading dashboard:', error);
        });
}

function updateStatsCards(stats) {
    const cards = [
        { id: 'total-items', value: stats.total_items, title: 'Total Items' },
        { id: 'planning-items', value: stats.planning_items, title: 'Planning' },
        { id: 'using-items', value: stats.using_items, title: 'Aktif' },
        { id: 'maintaining-items', value: stats.maintaining_items, title: 'Maintenance' }
    ];
    
    const container = document.getElementById('stats-cards');
    container.innerHTML = '';
    
    cards.forEach(card => {
        container.innerHTML += `
            <div class="col-md-3">
                <div class="card text-center">
                    <div class="card-body">
                        <h5 class="card-title">${card.title}</h5>
                        <h2 class="text-primary">${card.value}</h2>
                    </div>
                </div>
            </div>
        `;
    });
}

function updateCharts(stats) {
    // Status chart would be implemented here with Chart.js
    console.log('Charts updated with:', stats);
}

// Inventory functions
function loadInventory() {
    fetch('/api/inventory')
        .then(response => response.json())
        .then(data => {
            inventoryData = data;
            displayInventoryTable(data);
        })
        .catch(error => {
            console.error('Error loading inventory:', error);
        });
}

function displayInventoryTable(data) {
    const tbody = document.querySelector('#inventory-table tbody');
    tbody.innerHTML = '';
    
    data.forEach(item => {
        tbody.innerHTML += `
            <tr>
                <td>${item.id}</td>
                <td>${item.name}</td>
                <td>${item.category_name}</td>
                <td>${item.serial_number || '-'}</td>
                <td>${item.manufacturer || '-'}</td>
                <td>$${item.cost || 0}</td>
                <td>
                    <button class="btn btn-sm btn-primary" onclick="editItem(${item.id})">Edit</button>
                    <button class="btn btn-sm btn-info" onclick="showHistory(${item.id})">History</button>
                    <button class="btn btn-sm btn-danger" onclick="deleteItem(${item.id})">Delete</button>
                </td>
            </tr>
        `;
    });
}

// Division functions
function loadDivisions() {
    fetch('/api/divisions')
        .then(response => response.json())
        .then(data => {
            divisionsData = data;
            displayDivisionsTable(data);
        })
        .catch(error => {
            console.error('Error loading divisions:', error);
        });
}

function displayDivisionsTable(data) {
    const tbody = document.querySelector('#divisions-table tbody');
    tbody.innerHTML = '';
    
    data.forEach(division => {
        tbody.innerHTML += `
            <tr>
                <td>${division.id}</td>
                <td>${division.code}</td>
                <td>${division.name}</td>
                <td>${division.branch_name || '-'}</td>
                <td>
                    <button class="btn btn-sm btn-primary" onclick="editDivision(${division.id})">Edit</button>
                    <button class="btn btn-sm btn-danger" onclick="deleteDivision(${division.id})">Delete</button>
                </td>
            </tr>
        `;
    });
}

// Modal functions
function showAddItemModal() {
    populateDropdowns();
    document.getElementById('addItemForm').reset();
    new bootstrap.Modal(document.getElementById('addItemModal')).show();
}

function showAddDivisionModal() {
    populateDropdowns();
    document.getElementById('addDivisionForm').reset();
    new bootstrap.Modal(document.getElementById('addDivisionModal')).show();
}

function showHistory(inventoryId) {
    fetch(`/api/inventory/${inventoryId}/logs`)
        .then(response => response.json())
        .then(data => {
            displayHistoryTable(data);
            new bootstrap.Modal(document.getElementById('inventoryHistoryModal')).show();
        })
        .catch(error => {
            console.error('Error loading history:', error);
        });
}

function displayHistoryTable(data) {
    const tbody = document.querySelector('#history-table tbody');
    tbody.innerHTML = '';
    
    data.forEach(log => {
        tbody.innerHTML += `
            <tr>
                <td>${new Date(log.effective_date).toLocaleDateString()}</td>
                <td>${log.event_type}</td>
                <td>${log.related_user || '-'}</td>
                <td>${log.related_branch_name || '-'}</td>
                <td>${log.related_division_name || '-'}</td>
                <td>${log.detail_notes || '-'}</td>
            </tr>
        `;
    });
}

// Save functions
function saveItem() {
    const form = document.getElementById('addItemForm');
    const formData = new FormData(form);
    const data = Object.fromEntries(formData.entries());
    
    // Convert empty strings to null for optional fields
    ['division_id', 'branch_id', 'assigned_date', 'return_date'].forEach(field => {
        if (data[field] === '') data[field] = null;
    });
    
    fetch('/api/inventory', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
    })
    .then(response => response.json())
    .then(result => {
        if (result.error) {
            alert('Error: ' + result.error);
        } else {
            bootstrap.Modal.getInstance(document.getElementById('addItemModal')).hide();
            loadInventory();
            
            // Log the creation
            logInventoryChange(result.id, 'CREATED', 'Item created', 'system');
        }
    })
    .catch(error => {
        console.error('Error saving item:', error);
        alert('Error saving item');
    });
}

function saveDivision() {
    const form = document.getElementById('addDivisionForm');
    const formData = new FormData(form);
    const data = Object.fromEntries(formData.entries());
    
    if (data.branch_id === '') data.branch_id = null;
    
    fetch('/api/divisions', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data)
    })
    .then(response => response.json())
    .then(result => {
        if (result.error) {
            alert('Error: ' + result.error);
        } else {
            bootstrap.Modal.getInstance(document.getElementById('addDivisionModal')).hide();
            loadDivisions();
            loadInitialData(); // Refresh dropdowns
        }
    })
    .catch(error => {
        console.error('Error saving division:', error);
        alert('Error saving division');
    });
}

// Helper function to log inventory changes
function logInventoryChange(inventoryId, eventType, notes, user) {
    fetch('/api/inventory/logs', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
            inventory_id: inventoryId,
            event_type: eventType,
            detail_notes: notes,
            related_user: user
        })
    })
    .catch(error => {
        console.error('Error logging change:', error);
    });
}

// Edit and delete functions
function editItem(id) {
    // Implementation for editing items
    console.log('Edit item:', id);
}

function deleteItem(id) {
    if (confirm('Are you sure you want to delete this item?')) {
        fetch(`/api/inventory/${id}`, { method: 'DELETE' })
            .then(response => response.json())
            .then(result => {
                if (result.error) {
                    alert('Error: ' + result.error);
                } else {
                    loadInventory();
                }
            })
            .catch(error => {
                console.error('Error deleting item:', error);
            });
    }
}

function editDivision(id) {
    console.log('Edit division:', id);
}

function deleteDivision(id) {
    if (confirm('Are you sure you want to delete this division?')) {
        fetch(`/api/divisions/${id}`, { method: 'DELETE' })
            .then(response => response.json())
            .then(result => {
                if (result.error) {
                    alert('Error: ' + result.error);
                } else {
                    loadDivisions();
                    loadInitialData(); // Refresh dropdowns
                }
            })
            .catch(error => {
                console.error('Error deleting division:', error);
            });
    }
}

// Placeholder functions for other sections
function loadBranches() {
    console.log('Loading branches...');
}

function loadCategories() {
    console.log('Loading categories...');
}

function loadReports() {
    console.log('Loading reports...');
}

function showDebugLog() {
    showSection('debug');
}