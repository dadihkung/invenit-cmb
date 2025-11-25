// Generic table filter and search functionality
function initTableFilter(tableId, searchInputId, filterSelectId = null) {
    const table = document.getElementById(tableId);
    const searchInput = document.getElementById(searchInputId);
    const filterSelect = filterSelectId ? document.getElementById(filterSelectId) : null;
    
    if (!table || !searchInput) return;
    
    const tbody = table.querySelector('tbody');
    const rows = Array.from(tbody.querySelectorAll('tr'));
    
    function filterTable() {
        const searchTerm = searchInput.value.toLowerCase();
        const filterValue = filterSelect ? filterSelect.value.toLowerCase() : '';
        
        rows.forEach(row => {
            const cells = Array.from(row.querySelectorAll('td'));
            const rowText = cells.map(cell => cell.textContent.toLowerCase()).join(' ');
            
            const matchesSearch = searchTerm === '' || rowText.includes(searchTerm);
            const matchesFilter = filterValue === '' || rowText.includes(filterValue);
            
            row.style.display = matchesSearch && matchesFilter ? '' : 'none';
        });
        
        updateRowCount();
    }
    
    function updateRowCount() {
        const visibleRows = rows.filter(row => row.style.display !== 'none');
        const countElement = document.getElementById('row-count');
        if (countElement) {
            countElement.textContent = `Showing ${visibleRows.length} of ${rows.length} entries`;
        }
    }
    
    searchInput.addEventListener('input', filterTable);
    if (filterSelect) {
        filterSelect.addEventListener('change', filterTable);
    }
    
    // Initial count
    updateRowCount();
}

// Multiple filters support
function initMultipleFilters(tableId, searchInputId, filterSelectIds = []) {
    const table = document.getElementById(tableId);
    const searchInput = document.getElementById(searchInputId);
    const filterSelects = filterSelectIds.map(id => document.getElementById(id)).filter(el => el);
    
    if (!table || !searchInput) return;
    
    function filterTable() {
        const tbody = table.querySelector('tbody');
        const rows = Array.from(tbody.querySelectorAll('tr'));
        
        if (rows.length === 0) return;
        
        const searchTerm = searchInput.value.toLowerCase();
        const filterValues = filterSelects.map(select => select.value.toLowerCase());
        
        rows.forEach(row => {
            const cells = Array.from(row.querySelectorAll('td'));
            const rowText = cells.map(cell => cell.textContent.toLowerCase()).join(' ');
            
            const matchesSearch = searchTerm === '' || rowText.includes(searchTerm);
            const matchesFilters = filterValues.every(filterValue => 
                filterValue === '' || rowText.includes(filterValue)
            );
            
            row.style.display = matchesSearch && matchesFilters ? '' : 'none';
        });
        
        updateRowCount(rows);
    }
    
    function updateRowCount(rows) {
        const visibleRows = rows.filter(row => row.style.display !== 'none');
        const countElement = document.getElementById('row-count');
        if (countElement) {
            countElement.textContent = `Showing ${visibleRows.length} of ${rows.length} entries`;
        }
    }
    
    // Remove existing listeners to prevent duplicates
    searchInput.removeEventListener('input', filterTable);
    filterSelects.forEach(select => {
        select.removeEventListener('change', filterTable);
    });
    
    // Add new listeners
    searchInput.addEventListener('input', filterTable);
    filterSelects.forEach(select => {
        select.addEventListener('change', filterTable);
    });
    
    // Initial count
    filterTable();
}

// Export to Excel functionality
function exportToExcel(tableId, filename) {
    const table = document.getElementById(tableId);
    const rows = Array.from(table.querySelectorAll('tr')).filter(row => row.style.display !== 'none');
    
    let csv = [];
    rows.forEach(row => {
        const cells = Array.from(row.querySelectorAll('th, td'));
        const rowData = cells.map(cell => `"${cell.textContent.replace(/"/g, '""')}"`);
        csv.push(rowData.join(','));
    });
    
    const csvContent = csv.join('\n');
    const blob = new Blob([csvContent], { type: 'text/csv' });
    const url = window.URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = filename + '.csv';
    a.click();
    window.URL.revokeObjectURL(url);
}