// Export Configuration JavaScript
console.log('Export Configuration Module Loaded');

// Available columns from inventory_items table
const availableColumns = [
    { key: 'id', label: 'ID', type: 'number' },
    { key: 'name', label: 'Name', type: 'text' },
    { key: 'category_name', label: 'Category', type: 'text' },
    { key: 'description', label: 'Description', type: 'text' },
    { key: 'serial_number', label: 'Serial Number', type: 'text' },
    { key: 'license_key', label: 'License Key', type: 'text' },
    { key: 'purchase_date', label: 'Purchase Date', type: 'date' },
    { key: 'warranty_expiry', label: 'Warranty Expiry', type: 'date' },
    { key: 'merek', label: 'Merek', type: 'text' },
    { key: 'cost', label: 'Cost', type: 'currency' },
    { key: 'manufacturer', label: 'Manufacturer', type: 'text' },
    { key: 'model_version', label: 'Model/Version', type: 'text' },
    { key: 'asset_tag', label: 'Asset Tag', type: 'text' },
    { key: 'room_or_sublocation', label: 'Room/Location', type: 'text' },
    { key: 'status', label: 'Status', type: 'text' },
    { key: 'ram_memory', label: 'RAM Memory', type: 'text' },
    { key: 'storage_capacity', label: 'Storage Capacity', type: 'text' },
    { key: 'operating_system', label: 'Operating System', type: 'text' },
    { key: 'processor_cpu', label: 'Processor/CPU', type: 'text' },
    { key: 'division_name', label: 'Division', type: 'text' },
    { key: 'branch_name', label: 'Branch', type: 'text' },
    { key: 'assigned_to', label: 'Assigned To', type: 'text' },
    { key: 'assigned_date', label: 'Assigned Date', type: 'date' },
    { key: 'return_date', label: 'Return Date', type: 'date' },
    { key: 'assignment_notes', label: 'Assignment Notes', type: 'text' },
    { key: 'created_at', label: 'Created At', type: 'datetime' },
    { key: 'updated_at', label: 'Updated At', type: 'datetime' }
];

let selectedColumns = ['name', 'category_name', 'status', 'assigned_to', 'division_name', 'branch_name', 'cost'];
let previewData = [];
let totalRecords = 0;

// Initialize page
function initializeExportConfig() {
    console.log('Initializing export configuration...');
    renderColumnSelection();
    loadFilterOptions();
    updateExportButton();
}

// Render column selection checkboxes
function renderColumnSelection() {
    const container = document.getElementById('columnSelection');
    container.innerHTML = '';
    
    availableColumns.forEach(column => {
        const isChecked = selectedColumns.includes(column.key);
        const colDiv = document.createElement('div');
        colDiv.className = 'col-md-4 col-lg-3 mb-2';
        colDiv.innerHTML = `
            <div class="form-check">
                <input class="form-check-input" type="checkbox" id="col_${column.key}" 
                       ${isChecked ? 'checked' : ''} onchange="toggleColumn('${column.key}')">
                <label class="form-check-label" for="col_${column.key}">
                    ${column.label}
                </label>
            </div>
        `;
        container.appendChild(colDiv);
    });
}

// Toggle column selection
function toggleColumn(columnKey) {
    const index = selectedColumns.indexOf(columnKey);
    if (index > -1) {
        selectedColumns.splice(index, 1);
    } else {
        selectedColumns.push(columnKey);
    }
    updateExportButton();
}

// Select all columns
function selectAllColumns() {
    selectedColumns = availableColumns.map(col => col.key);
    renderColumnSelection();
    updateExportButton();
}

// Deselect all columns
function deselectAllColumns() {
    selectedColumns = [];
    renderColumnSelection();
    updateExportButton();
}

// Load filter options
function loadFilterOptions() {
    // Load categories
    fetch('/api/categories')
        .then(response => response.json())
        .then(categories => {
            const select = document.getElementById('exportCategoryFilter');
            categories.forEach(cat => {
                select.innerHTML += `<option value="${cat.id}">${cat.name}</option>`;
            });
        })
        .catch(error => console.error('Error loading categories:', error));

    // Load branches
    fetch('/api/branches')
        .then(response => response.json())
        .then(branches => {
            const select = document.getElementById('exportBranchFilter');
            branches.forEach(branch => {
                select.innerHTML += `<option value="${branch.id}">${branch.name}</option>`;
            });
        })
        .catch(error => console.error('Error loading branches:', error));

    // Load divisions
    fetch('/api/divisions')
        .then(response => response.json())
        .then(divisions => {
            const select = document.getElementById('exportDivisionFilter');
            divisions.forEach(div => {
                select.innerHTML += `<option value="${div.id}">${div.name}</option>`;
            });
        })
        .catch(error => console.error('Error loading divisions:', error));
}

// Preview data with current filters
function previewData() {
    if (selectedColumns.length === 0) {
        alert('Please select at least one column to preview');
        return;
    }

    const filters = getFilters();
    const params = new URLSearchParams({
        page: 1,
        limit: 10,
        ...filters
    });

    fetch(`/api/inventory?${params.toString()}`)
        .then(response => response.json())
        .then(data => {
            previewData = data.items || [];
            totalRecords = data.total || 0;
            renderPreviewTable();
            updateExportButton();
        })
        .catch(error => {
            console.error('Error loading preview data:', error);
            alert('Error loading preview data');
        });
}

// Get current filter values
function getFilters() {
    const filters = {};
    
    const status = document.getElementById('exportStatusFilter').value;
    if (status) filters.status = status;
    
    const category = document.getElementById('exportCategoryFilter').value;
    if (category) filters.category = category;
    
    const branch = document.getElementById('exportBranchFilter').value;
    if (branch) filters.branch = branch;
    
    const division = document.getElementById('exportDivisionFilter').value;
    if (division) filters.division = division;
    
    const search = document.getElementById('exportSearchInput').value;
    if (search) filters.search = search;
    
    const dateFrom = document.getElementById('exportDateFrom').value;
    if (dateFrom) filters.date_from = dateFrom;
    
    const dateTo = document.getElementById('exportDateTo').value;
    if (dateTo) filters.date_to = dateTo;
    
    return filters;
}

// Render preview table
function renderPreviewTable() {
    const thead = document.getElementById('previewTableHead');
    const tbody = document.getElementById('previewTableBody');
    
    // Render header
    thead.innerHTML = '<tr>' + 
        selectedColumns.map(colKey => {
            const column = availableColumns.find(col => col.key === colKey);
            return `<th>${column ? column.label : colKey}</th>`;
        }).join('') + 
        '</tr>';
    
    // Render body
    tbody.innerHTML = '';
    if (previewData.length === 0) {
        tbody.innerHTML = '<tr><td colspan="' + selectedColumns.length + '" class="text-center text-muted">No data found</td></tr>';
    } else {
        previewData.forEach(item => {
            const row = document.createElement('tr');
            row.innerHTML = selectedColumns.map(colKey => {
                let value = item[colKey] || '';
                const column = availableColumns.find(col => col.key === colKey);
                
                // Format value based on type
                if (column && column.type === 'currency' && value) {
                    value = 'Rp ' + new Intl.NumberFormat('id-ID').format(value);
                } else if (column && column.type === 'date' && value) {
                    value = new Date(value).toLocaleDateString();
                } else if (column && column.type === 'datetime' && value) {
                    value = new Date(value).toLocaleString();
                }
                
                return `<td>${value}</td>`;
            }).join('');
            tbody.appendChild(row);
        });
    }
    
    // Update total records display
    document.getElementById('totalRecords').textContent = totalRecords;
}

// Update export button state
function updateExportButton() {
    const exportBtn = document.getElementById('exportBtn');
    const canExport = selectedColumns.length > 0 && previewData.length > 0;
    exportBtn.disabled = !canExport;
}

// Export to XLSX
function exportToXLSX() {
    if (selectedColumns.length === 0) {
        alert('Please select at least one column to export');
        return;
    }

    // Get all data with current filters
    const filters = getFilters();
    const params = new URLSearchParams({
        page: 1,
        limit: 10000, // Get all records
        ...filters
    });

    fetch(`/api/inventory?${params.toString()}`)
        .then(response => response.json())
        .then(data => {
            const items = data.items || [];
            
            // Prepare data for export
            const exportData = [];
            
            // Add headers
            const headers = selectedColumns.map(colKey => {
                const column = availableColumns.find(col => col.key === colKey);
                return column ? column.label : colKey;
            });
            exportData.push(headers);
            
            // Add data rows
            items.forEach(item => {
                const row = selectedColumns.map(colKey => {
                    let value = item[colKey] || '';
                    const column = availableColumns.find(col => col.key === colKey);
                    
                    // Format value for export
                    if (column && column.type === 'currency' && value) {
                        return parseFloat(value);
                    } else if (column && column.type === 'date' && value) {
                        return value;
                    } else if (column && column.type === 'datetime' && value) {
                        return value;
                    }
                    
                    return value;
                });
                exportData.push(row);
            });
            
            // Create workbook and worksheet
            const wb = XLSX.utils.book_new();
            const ws = XLSX.utils.aoa_to_sheet(exportData);
            
            // Add worksheet to workbook
            XLSX.utils.book_append_sheet(wb, ws, 'Inventory Export');
            
            // Generate filename with timestamp
            const now = new Date();
            const filename = `inventory_export_${now.getFullYear()}${(now.getMonth()+1).toString().padStart(2,'0')}${now.getDate().toString().padStart(2,'0')}_${now.getHours().toString().padStart(2,'0')}${now.getMinutes().toString().padStart(2,'0')}.xlsx`;
            
            // Save file
            XLSX.writeFile(wb, filename);
            
            alert(`Export completed! ${items.length} records exported to ${filename}`);
        })
        .catch(error => {
            console.error('Error exporting data:', error);
            alert('Error exporting data');
        });
}

// Initialize when DOM is loaded
document.addEventListener('DOMContentLoaded', initializeExportConfig);