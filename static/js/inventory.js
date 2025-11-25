// Inventory Management JavaScript
console.log('Inventory Management Module Loaded');

// Global variables
let inventory = [];
let categories = [];
let branches = [];
let divisions = [];
let currentPage = 1;
let itemsPerPage = 10;
let totalPages = 1;
let totalItems = 0;
let sortOrder = 'asc';
let sortBy = 'name';

// Initialize inventory page
function initializeInventory() {
    console.log('Initializing inventory page...');
    
    // Load initial data
    loadCategories();
    loadBranches();
    loadDivisions();
    loadInventory();
    
    // Setup event listeners
    setupEventListeners();
}

// Setup event listeners
function setupEventListeners() {
    // Filter listeners
    const statusFilter = document.getElementById('statusFilter');
    const categoryFilter = document.getElementById('categoryFilter');
    const branchFilter = document.getElementById('branchFilter');
    const searchInput = document.getElementById('searchInput');
    const itemsPerPageSelect = document.getElementById('itemsPerPage');
    
    if (statusFilter) statusFilter.addEventListener('change', filterInventory);
    if (categoryFilter) categoryFilter.addEventListener('change', filterInventory);
    if (branchFilter) branchFilter.addEventListener('change', filterInventory);
    
    // Debounced search
    if (searchInput) {
        let searchTimeout;
        searchInput.addEventListener('input', function() {
            clearTimeout(searchTimeout);
            searchTimeout = setTimeout(filterInventory, 300);
        });
    }
    
    if (itemsPerPageSelect) {
        itemsPerPageSelect.addEventListener('change', function() {
            itemsPerPage = parseInt(this.value);
            currentPage = 1;
            loadInventory();
        });
    }
}

// Load categories
function loadCategories() {
    fetch('/api/categories')
        .then(response => {
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            return response.text().then(text => {
                try {
                    return JSON.parse(text);
                } catch (e) {
                    console.error('Invalid JSON response:', text);
                    throw new Error('Server returned invalid JSON');
                }
            });
        })
        .then(data => {
            categories = data || [];
            populateCategoryDropdowns();
        })
        .catch(error => {
            console.error('Error loading categories:', error);
            showNotification(`Error loading categories: ${error.message}`, 'error');
        });
}

// Load branches
function loadBranches() {
    fetch('/api/branches')
        .then(response => {
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            return response.text().then(text => {
                try {
                    return JSON.parse(text);
                } catch (e) {
                    console.error('Invalid JSON response:', text);
                    throw new Error('Server returned invalid JSON');
                }
            });
        })
        .then(data => {
            branches = data || [];
            populateBranchDropdowns();
        })
        .catch(error => {
            console.error('Error loading branches:', error);
            showNotification(`Error loading branches: ${error.message}`, 'error');
        });
}

// Load divisions
function loadDivisions() {
    fetch('/api/divisions')
        .then(response => {
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            return response.text().then(text => {
                try {
                    return JSON.parse(text);
                } catch (e) {
                    console.error('Invalid JSON response:', text);
                    throw new Error('Server returned invalid JSON');
                }
            });
        })
        .then(data => {
            divisions = data || [];
            populateDivisionDropdowns();
        })
        .catch(error => {
            console.error('Error loading divisions:', error);
            showNotification(`Error loading divisions: ${error.message}`, 'error');
        });
}

// Populate category dropdowns
function populateCategoryDropdowns() {
    const selects = ['itemCategory', 'categoryFilter'];
    selects.forEach(selectId => {
        const select = document.getElementById(selectId);
        if (!select) return;
        
        if (selectId === 'categoryFilter') {
            select.innerHTML = '<option value="">All Categories</option>';
        } else {
            select.innerHTML = '<option value="">Select Category</option>';
        }
        
        categories.forEach(cat => {
            select.innerHTML += `<option value="${cat.id}">${cat.name}</option>`;
        });
    });
}

// Populate branch dropdowns
function populateBranchDropdowns() {
    const selects = ['itemBranch', 'branchFilter'];
    selects.forEach(selectId => {
        const select = document.getElementById(selectId);
        if (!select) return;
        
        if (selectId === 'branchFilter') {
            select.innerHTML = '<option value="">All Branches</option>';
        } else {
            select.innerHTML = '<option value="">Select Branch</option>';
        }
        
        branches.forEach(branch => {
            select.innerHTML += `<option value="${branch.id}">${branch.name}</option>`;
        });
    });
}

// Populate division dropdowns
function populateDivisionDropdowns() {
    const select = document.getElementById('itemDivision');
    if (!select) return;
    
    select.innerHTML = '<option value="">Select Division</option>';
    divisions.forEach(div => {
        select.innerHTML += `<option value="${div.id}">${div.name}</option>`;
    });
}

// Load inventory with filters
function loadInventory() {
    console.log('loadInventory called');
    // Get filter values
    const status = document.getElementById('statusFilter')?.value || '';
    const category = document.getElementById('categoryFilter')?.value || '';
    const branch = document.getElementById('branchFilter')?.value || '';
    const search = document.getElementById('searchInput')?.value || '';
    
    // Build query parameters
    const params = new URLSearchParams({
        page: currentPage,
        limit: itemsPerPage,
        sort: sortBy,
        order: sortOrder
    });
    
    if (status) params.append('status', status);
    if (category) params.append('category', category);
    if (branch) params.append('branch', branch);
    if (search) params.append('search', search);
    
    const url = `/api/inventory?${params.toString()}`;
    console.log('Fetching:', url);
    
    fetch(url)
        .then(response => {
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }
            return response.text().then(text => {
                try {
                    return JSON.parse(text);
                } catch (e) {
                    console.error('Invalid JSON response:', text);
                    throw new Error('Server returned invalid JSON');
                }
            });
        })
        .then(data => {
            console.log('API Response:', data);
            inventory = data.items || [];
            totalItems = data.total || 0;
            totalPages = data.total_pages || 1;
            currentPage = data.page || 1;
            
            console.log('Items count:', inventory.length);
            console.log('Total items:', totalItems);
            
            displayInventory(inventory);
            updatePaginationInfo();
            renderPagination();
        })
        .catch(error => {
            console.error('Error loading inventory:', error);
            showNotification(`Error loading inventory: ${error.message}`, 'error');
        });
}

// Display inventory in table
function displayInventory(items) {
    console.log('displayInventory called with', items.length, 'items');
    const tbody = document.getElementById('inventoryTableBody');
    if (!tbody) {
        console.error('inventoryTableBody not found!');
        return;
    }
    
    tbody.innerHTML = '';
    
    if (items.length === 0) {
        console.log('No items to display');
        tbody.innerHTML = `
            <tr>
                <td colspan="9" class="text-center text-muted">
                    No items found
                </td>
            </tr>
        `;
        return;
    }
    
    console.log('Displaying', items.length, 'items');
    
    items.forEach(item => {
        // Calculate age display
        let ageText = '-';
        if (item.age_days && item.age_days > 0) {
            const totalDays = item.age_days;
            const years = Math.floor(totalDays / 365);
            const months = Math.floor((totalDays % 365) / 30);
            const days = totalDays % 30;
            
            if (years > 0) {
                ageText = `${years}y ${months}m`;
            } else if (months > 0) {
                ageText = `${months}m ${days}d`;
            } else {
                ageText = `${totalDays}d`;
            }
        }
        
        const row = `
            <tr>
                <td>${escapeHtml(item.name)}</td>
                <td>${escapeHtml(item.category_name)}</td>
                <td><span class="badge bg-${getStatusColor(item.status)}">${item.status}</span></td>
                <td><span class="badge bg-secondary">${ageText}</span></td>
                <td>${escapeHtml(item.assigned_to || '-')}</td>
                <td>${escapeHtml(item.division_name || '-')}</td>
                <td>${escapeHtml(item.branch_name || '-')}</td>
                <td>Rp ${new Intl.NumberFormat('id-ID').format(item.cost || 0)}</td>
                <td>
                    <button class="btn btn-sm btn-info" onclick="showDetails(${item.id})" title="View Details">
                        <i class="fas fa-eye"></i>
                    </button>
                    <button class="btn btn-sm btn-warning" onclick="editItem(${item.id})" title="Edit">
                        <i class="fas fa-edit"></i>
                    </button>
                    <button class="btn btn-sm btn-danger" onclick="deleteItem(${item.id})" title="Delete">
                        <i class="fas fa-trash"></i>
                    </button>
                </td>
            </tr>
        `;
        tbody.innerHTML += row;
    });
}

// Get status color for badges
function getStatusColor(status) {
    const colors = {
        'PLANNING': 'secondary',
        'ACQUITING': 'warning',
        'AKTIF': 'success',
        'MAINTAINING': 'info',
        'DISPOSED': 'danger'
    };
    return colors[status] || 'secondary';
}

// Filter inventory
function filterInventory() {
    currentPage = 1;
    loadInventory();
}

// Update pagination info
function updatePaginationInfo() {
    const start = totalItems === 0 ? 0 : (currentPage - 1) * itemsPerPage + 1;
    const end = Math.min(currentPage * itemsPerPage, totalItems);
    
    const showingStart = document.getElementById('showingStart');
    const showingEnd = document.getElementById('showingEnd');
    const totalItemsSpan = document.getElementById('totalItems');
    
    if (showingStart) showingStart.textContent = start;
    if (showingEnd) showingEnd.textContent = end;
    if (totalItemsSpan) totalItemsSpan.textContent = totalItems;
}

// Render pagination controls
function renderPagination() {
    const pagination = document.getElementById('paginationControls');
    if (!pagination) return;
    
    pagination.innerHTML = '';
    
    if (totalPages <= 1) return;
    
    // Previous button
    const prevLi = document.createElement('li');
    prevLi.className = `page-item ${currentPage === 1 ? 'disabled' : ''}`;
    prevLi.innerHTML = `<a class="page-link" href="#" onclick="changePage(${currentPage - 1})">&laquo;</a>`;
    pagination.appendChild(prevLi);
    
    // Page numbers
    const startPage = Math.max(1, currentPage - 2);
    const endPage = Math.min(totalPages, currentPage + 2);
    
    if (startPage > 1) {
        const firstLi = document.createElement('li');
        firstLi.className = 'page-item';
        firstLi.innerHTML = `<a class="page-link" href="#" onclick="changePage(1)">1</a>`;
        pagination.appendChild(firstLi);
        
        if (startPage > 2) {
            const dotsLi = document.createElement('li');
            dotsLi.className = 'page-item disabled';
            dotsLi.innerHTML = '<span class="page-link">...</span>';
            pagination.appendChild(dotsLi);
        }
    }
    
    for (let i = startPage; i <= endPage; i++) {
        const li = document.createElement('li');
        li.className = `page-item ${i === currentPage ? 'active' : ''}`;
        li.innerHTML = `<a class="page-link" href="#" onclick="changePage(${i})">${i}</a>`;
        pagination.appendChild(li);
    }
    
    if (endPage < totalPages) {
        if (endPage < totalPages - 1) {
            const dotsLi = document.createElement('li');
            dotsLi.className = 'page-item disabled';
            dotsLi.innerHTML = '<span class="page-link">...</span>';
            pagination.appendChild(dotsLi);
        }
        
        const lastLi = document.createElement('li');
        lastLi.className = 'page-item';
        lastLi.innerHTML = `<a class="page-link" href="#" onclick="changePage(${totalPages})">${totalPages}</a>`;
        pagination.appendChild(lastLi);
    }
    
    // Next button
    const nextLi = document.createElement('li');
    nextLi.className = `page-item ${currentPage === totalPages ? 'disabled' : ''}`;
    nextLi.innerHTML = `<a class="page-link" href="#" onclick="changePage(${currentPage + 1}))">&raquo;</a>`;
    pagination.appendChild(nextLi);
}

// Show notification
function showNotification(message, type = 'info') {
    // Create notification element
    const notification = document.createElement('div');
    notification.className = `alert alert-${type === 'error' ? 'danger' : type} alert-dismissible fade show position-fixed`;
    notification.style.cssText = 'top: 20px; right: 20px; z-index: 9999; min-width: 300px;';
    notification.innerHTML = `
        ${message}
        <button type="button" class="btn-close" data-bs-dismiss="alert"></button>
    `;
    
    document.body.appendChild(notification);
    
    // Auto remove after 5 seconds
    setTimeout(() => {
        if (notification.parentNode) {
            notification.parentNode.removeChild(notification);
        }
    }, 5000);
}

// Escape HTML to prevent XSS
function escapeHtml(text) {
    if (!text) return '';
    const map = {
        '&': '&amp;',
        '<': '&lt;',
        '>': '&gt;',
        '"': '&quot;',
        "'": '&#039;'
    };
    return text.toString().replace(/[&<>"']/g, function(m) { return map[m]; });
}

// Global functions that need to be accessible from HTML
window.showAddModal = function() {
    const modalTitle = document.getElementById('modalTitle');
    modalTitle.setAttribute('data-lang-en', 'Add Item');
    modalTitle.setAttribute('data-lang-id', 'Tambah Item');
    modalTitle.textContent = (typeof currentLang !== 'undefined' && currentLang === 'id') ? 'Tambah Item' : 'Add Item';
    document.getElementById('itemForm').reset();
    document.getElementById('itemId').value = '';
    new bootstrap.Modal(document.getElementById('itemModal')).show();
};

window.editItem = function(id) {
    const item = inventory.find(i => i.id === id);
    if (!item) return;
    
    const modalTitle = document.getElementById('modalTitle');
    modalTitle.setAttribute('data-lang-en', 'Edit Item');
    modalTitle.setAttribute('data-lang-id', 'Edit Item');
    modalTitle.textContent = (typeof currentLang !== 'undefined' && currentLang === 'id') ? 'Edit Item' : 'Edit Item';
    document.getElementById('itemId').value = item.id;
    document.getElementById('itemName').value = item.name;
    document.getElementById('itemCategory').value = item.category_id;
    document.getElementById('itemDescription').value = item.description;
    document.getElementById('itemSerial').value = item.serial_number;
    document.getElementById('itemLicenseKey').value = item.license_key;
    document.getElementById('itemAssetTag').value = item.asset_tag;
    document.getElementById('itemManufacturer').value = item.manufacturer;
    document.getElementById('itemMerek').value = item.merek;
    document.getElementById('itemModelVersion').value = item.model_version;
    document.getElementById('itemRamMemory').value = item.ram_memory;
    document.getElementById('itemStorageCapacity').value = item.storage_capacity;
    document.getElementById('itemOperatingSystem').value = item.operating_system;
    document.getElementById('itemProcessorCpu').value = item.processor_cpu;
    document.getElementById('itemCost').value = item.cost;
    document.getElementById('itemPurchaseDate').value = item.purchase_date;
    document.getElementById('itemWarrantyExpiry').value = item.warranty_expiry;
    document.getElementById('itemRoomOrSublocation').value = item.room_or_sublocation;
    document.getElementById('itemStatus').value = item.status;
    document.getElementById('itemDivision').value = item.division_id || '';
    document.getElementById('itemBranch').value = item.branch_id || '';
    document.getElementById('itemAssignedTo').value = item.assigned_to;
    document.getElementById('itemAssignedDate').value = item.assigned_date;
    document.getElementById('itemReturnDate').value = item.return_date;
    document.getElementById('itemAssignmentNotes').value = item.assignment_notes;
    document.getElementById('itemCustomSpecs').value = item.custom_specs_json;
    
    new bootstrap.Modal(document.getElementById('itemModal')).show();
};

window.saveItem = function() {
    const id = document.getElementById('itemId').value;
    const data = {
        category_id: parseInt(document.getElementById('itemCategory').value),
        name: document.getElementById('itemName').value || '',
        description: document.getElementById('itemDescription').value || '',
        serial_number: document.getElementById('itemSerial').value || '',
        license_key: document.getElementById('itemLicenseKey').value || '',
        asset_tag: document.getElementById('itemAssetTag').value || '',
        manufacturer: document.getElementById('itemManufacturer').value || '',
        merek: document.getElementById('itemMerek').value || '',
        model_version: document.getElementById('itemModelVersion').value || '',
        ram_memory: document.getElementById('itemRamMemory').value || '',
        storage_capacity: document.getElementById('itemStorageCapacity').value || '',
        operating_system: document.getElementById('itemOperatingSystem').value || '',
        processor_cpu: document.getElementById('itemProcessorCpu').value || '',
        cost: parseFloat(document.getElementById('itemCost').value) || 0,
        purchase_date: document.getElementById('itemPurchaseDate').value || '',
        warranty_expiry: document.getElementById('itemWarrantyExpiry').value || '',
        room_or_sublocation: document.getElementById('itemRoomOrSublocation').value || '',
        status: document.getElementById('itemStatus').value || 'PLANNING',
        division_id: document.getElementById('itemDivision').value ? parseInt(document.getElementById('itemDivision').value) : null,
        branch_id: document.getElementById('itemBranch').value ? parseInt(document.getElementById('itemBranch').value) : null,
        assigned_to: document.getElementById('itemAssignedTo').value || '',
        assigned_date: document.getElementById('itemAssignedDate').value || '',
        return_date: document.getElementById('itemReturnDate').value || '',
        assignment_notes: document.getElementById('itemAssignmentNotes').value || '',
        custom_specs_json: document.getElementById('itemCustomSpecs').value || ''
    };
    
    const url = id ? `/api/inventory/${id}` : '/api/inventory';
    const method = id ? 'PUT' : 'POST';
    
    fetch(url, {
        method: method,
        headers: {'Content-Type': 'application/json'},
        body: JSON.stringify(data)
    })
    .then(response => {
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }
        return response.text().then(text => {
            try {
                return JSON.parse(text);
            } catch (e) {
                console.error('Invalid JSON response:', text);
                throw new Error('Server returned invalid JSON');
            }
        });
    })
    .then(() => {
        bootstrap.Modal.getInstance(document.getElementById('itemModal')).hide();
        loadInventory();
        showNotification('Item saved successfully', 'success');
    })
    .catch(error => {
        console.error('Error saving item:', error);
        showNotification(`Error saving item: ${error.message}`, 'error');
    });
};

window.showDetails = function(id) {
    const item = inventory.find(i => i.id === id);
    if (!item) return;
    
    // Show comprehensive item specifications
    let customSpecs = {};
    try {
        customSpecs = item.custom_specs_json ? JSON.parse(item.custom_specs_json) : {};
    } catch (e) {
        customSpecs = {};
    }
    
    document.getElementById('itemDetails').innerHTML = `
        <div class="row">
            <div class="col-md-6">
                <h6><i class="fas fa-info-circle"></i> Basic Information</h6>
                <table class="table table-sm table-borderless">
                    <tr><td><strong>Name:</strong></td><td>${escapeHtml(item.name)}</td></tr>
                    <tr><td><strong>Category:</strong></td><td>${escapeHtml(item.category_name)} (${escapeHtml(item.category_type)})</td></tr>
                    <tr><td><strong>Status:</strong></td><td><span class="badge bg-${getStatusColor(item.status)}">${item.status}</span></td></tr>
                    <tr><td><strong>Description:</strong></td><td>${escapeHtml(item.description || '-')}</td></tr>
                    <tr><td><strong>Serial Number:</strong></td><td><code>${escapeHtml(item.serial_number || '-')}</code></td></tr>
                    <tr><td><strong>Asset Tag:</strong></td><td><code>${escapeHtml(item.asset_tag || '-')}</code></td></tr>
                    <tr><td><strong>License Key:</strong></td><td><code>${escapeHtml(item.license_key || '-')}</code></td></tr>
                </table>
                
                <h6><i class="fas fa-building"></i> Manufacturer Details</h6>
                <table class="table table-sm table-borderless">
                    <tr><td><strong>Manufacturer:</strong></td><td>${escapeHtml(item.manufacturer || '-')}</td></tr>
                    <tr><td><strong>Merek:</strong></td><td>${escapeHtml(item.merek || '-')}</td></tr>
                    <tr><td><strong>Model/Version:</strong></td><td>${escapeHtml(item.model_version || '-')}</td></tr>
                </table>
            </div>
            <div class="col-md-6">
                <h6><i class="fas fa-microchip"></i> Technical Specifications</h6>
                <table class="table table-sm table-borderless">
                    <tr><td><strong>RAM Memory:</strong></td><td>${escapeHtml(item.ram_memory || '-')}</td></tr>
                    <tr><td><strong>Storage:</strong></td><td>${escapeHtml(item.storage_capacity || '-')}</td></tr>
                    <tr><td><strong>Processor/CPU:</strong></td><td>${escapeHtml(item.processor_cpu || '-')}</td></tr>
                    <tr><td><strong>Operating System:</strong></td><td>${escapeHtml(item.operating_system || '-')}</td></tr>
                </table>
                
                ${Object.keys(customSpecs).length > 0 ? `
                <h6><i class="fas fa-cogs"></i> Additional Specifications</h6>
                <table class="table table-sm table-borderless">
                    ${Object.entries(customSpecs).map(([key, value]) => 
                        `<tr><td><strong>${escapeHtml(key.charAt(0).toUpperCase() + key.slice(1))}:</strong></td><td>${escapeHtml(value)}</td></tr>`
                    ).join('')}
                </table>` : ''}
                
                <h6><i class="fas fa-dollar-sign"></i> Financial & Dates</h6>
                <table class="table table-sm table-borderless">
                    <tr><td><strong>Cost:</strong></td><td><span class="text-success fw-bold">Rp ${new Intl.NumberFormat('id-ID').format(item.cost || 0)}</span></td></tr>
                    <tr><td><strong>Purchase Date:</strong></td><td>${item.purchase_date || '-'}</td></tr>
                    <tr><td><strong>Age:</strong></td><td><span class="badge bg-info">${(() => {
                        if (item.age_days && item.age_days > 0) {
                            const totalDays = item.age_days;
                            const years = Math.floor(totalDays / 365);
                            const months = Math.floor((totalDays % 365) / 30);
                            const days = totalDays % 30;
                            if (years > 0) return `${years} years ${months} months`;
                            if (months > 0) return `${months} months ${days} days`;
                            return `${totalDays} days`;
                        }
                        return 'Unknown';
                    })()}</span></td></tr>
                    <tr><td><strong>Warranty Expiry:</strong></td><td>${item.warranty_expiry || '-'}</td></tr>
                </table>
            </div>
        </div>
        
        <div class="row mt-3">
            <div class="col-md-6">
                <h6><i class="fas fa-map-marker-alt"></i> Location & Assignment</h6>
                <table class="table table-sm table-borderless">
                    <tr><td><strong>Room/Location:</strong></td><td>${escapeHtml(item.room_or_sublocation || '-')}</td></tr>
                    <tr><td><strong>Branch:</strong></td><td>${escapeHtml(item.branch_name || '-')}</td></tr>
                    <tr><td><strong>Division:</strong></td><td>${escapeHtml(item.division_name || '-')}</td></tr>
                    <tr><td><strong>Assigned To:</strong></td><td>${escapeHtml(item.assigned_to || 'Unassigned')}</td></tr>
                    <tr><td><strong>Assigned Date:</strong></td><td>${item.assigned_date || '-'}</td></tr>
                    <tr><td><strong>Return Date:</strong></td><td>${item.return_date || '-'}</td></tr>
                </table>
            </div>
            <div class="col-md-6">
                ${item.assignment_notes ? `
                <h6><i class="fas fa-sticky-note"></i> Assignment Notes</h6>
                <div class="alert alert-info">
                    ${escapeHtml(item.assignment_notes)}
                </div>` : ''}
            </div>
        </div>
    `;
    
    // Load history
    fetch(`/api/inventory/${id}/logs`)
        .then(response => response.json())
        .then(logs => {
            const tbody = document.getElementById('historyTableBody');
            tbody.innerHTML = '';
            logs.forEach(log => {
                tbody.innerHTML += `
                    <tr>
                        <td>${new Date(log.effective_date).toLocaleDateString()}</td>
                        <td>${escapeHtml(log.event_type)}</td>
                        <td>${escapeHtml(log.detail_notes)}</td>
                        <td>${escapeHtml(log.related_user || '-')}</td>
                    </tr>
                `;
            });
        })
        .catch(error => {
            console.error('Error loading history:', error);
        });
    
    new bootstrap.Modal(document.getElementById('detailModal')).show();
};

window.deleteItem = function(id) {
    const confirmMsg = (typeof currentLang !== 'undefined' && currentLang === 'id') ? 'Apakah Anda yakin ingin menghapus item ini?' : 'Are you sure you want to delete this item?';
    if (confirm(confirmMsg)) {
        fetch(`/api/inventory/${id}`, {method: 'DELETE'})
            .then(() => {
                loadInventory();
                showNotification('Item deleted successfully', 'success');
            })
            .catch(error => {
                console.error('Error deleting item:', error);
                showNotification('Error deleting item', 'error');
            });
    }
};

window.changePage = function(page) {
    if (page < 1 || page > totalPages || page === currentPage) return;
    currentPage = page;
    loadInventory();
};

window.exportToPDF = function() {
    console.log('exportToPDF called - generating XLSX');
    console.log('Current inventory data:', inventory);
    
    // Get current inventory data
    const data = [];
    const headers = ['Name', 'Category', 'Status', 'Assigned To', 'Division', 'Branch', 'Cost', 'Age'];
    data.push(headers);
    
    // Add inventory data
    inventory.forEach(item => {
        let ageText = '-';
        if (item.age_days && item.age_days > 0) {
            const totalDays = item.age_days;
            const years = Math.floor(totalDays / 365);
            const months = Math.floor((totalDays % 365) / 30);
            if (years > 0) {
                ageText = `${years}y ${months}m`;
            } else if (months > 0) {
                ageText = `${months}m`;
            } else {
                ageText = `${totalDays}d`;
            }
        }
        
        data.push([
            item.name || '',
            item.category_name || '',
            item.status || '',
            item.assigned_to || item.room_or_sublocation || '-',
            item.division_name || '-',
            item.branch_name || item.room_or_sublocation || '-',
            `Rp ${new Intl.NumberFormat('id-ID').format(item.cost || 0)}`,
            ageText
        ]);
    });
    
    // Create workbook and worksheet
    const wb = XLSX.utils.book_new();
    const ws = XLSX.utils.aoa_to_sheet(data);
    
    // Add worksheet to workbook
    XLSX.utils.book_append_sheet(wb, ws, 'Inventory');
    
    // Generate filename with timestamp
    const now = new Date();
    const filename = `inventory_report_${now.getFullYear()}${(now.getMonth()+1).toString().padStart(2,'0')}${now.getDate().toString().padStart(2,'0')}.xlsx`;
    
    // Save file
    XLSX.writeFile(wb, filename);
    showNotification('Excel file downloaded!', 'success');
};

window.sortByName = function() {
    sortOrder = sortOrder === 'asc' ? 'desc' : 'asc';
    currentPage = 1;
    loadInventory();
    // Update icon after data loads
    setTimeout(() => {
        const icon = document.getElementById('sortIcon');
        if (icon) {
            icon.className = sortOrder === 'asc' ? 'fas fa-sort-up' : 'fas fa-sort-down';
        }
    }, 100);
};

// Initialize when DOM is loaded
if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', initializeInventory);
} else {
    initializeInventory();
}