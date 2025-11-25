// Theme and Language Management
let currentLang = localStorage.getItem('language') || 'en';
let isDarkMode = localStorage.getItem('darkMode') === 'true';

// Language translations
const translations = {
    en: {
        // Navigation
        'Dashboard': 'Dashboard',
        'Inventory': 'Inventory',
        'Assignments': 'Assignments',
        'Branches': 'Branches',
        'Categories': 'Categories',
        'Reports': 'Reports',
        'Dark Mode': 'Dark Mode',
        'Light Mode': 'Light Mode',
        'Logout': 'Logout',
        
        // Inventory Page
        'Inventory Management': 'Inventory Management',
        'Add Item': 'Add Item',
        'Search inventory...': 'Search inventory...',
        'All Types': 'All Types',
        'All Categories': 'All Categories',
        'All Ages': 'All Ages',
        'Export': 'Export',
        'View': 'View',
        'Edit': 'Edit',
        'Delete': 'Delete',
        
        // Table Headers
        'ID': 'ID',
        'Name': 'Name',
        'Category': 'Category',
        'Type': 'Type',
        'Age': 'Age',
        'Serial Number': 'Serial Number',
        'Vendor': 'Vendor',
        'Cost': 'Cost',
        'Actions': 'Actions',
        
        // Form Labels
        'Select Category': 'Select Category',
        'Description': 'Description',
        'Manufacturer': 'Manufacturer',
        'Model/Version': 'Model/Version',
        'Asset Tag': 'Asset Tag',
        'Location': 'Location',
        'Status': 'Status',
        'License Key': 'License Key',
        'RAM Memory': 'RAM Memory',
        'Storage Capacity': 'Storage Capacity',
        'Processor/CPU': 'Processor/CPU',
        'Operating System': 'Operating System',
        'Purchase Date': 'Purchase Date',
        'Warranty Expiry': 'Warranty Expiry',
        'Cancel': 'Cancel',
        'Save': 'Save',
        'Close': 'Close',
        
        // Status Options
        'Available': 'Available',
        'In Use': 'In Use',
        'In Repair': 'In Repair',
        'Retired': 'Retired',
        'Missing': 'Missing',
        
        // Age Filters
        '0-1 Years': '0-1 Years',
        '1-3 Years': '1-3 Years',
        '3-5 Years': '3-5 Years',
        '5+ Years': '5+ Years',
        
        // Assignment Page
        'Assignment Management': 'Assignment Management',
        'Add Assignment': 'Add Assignment',
        'Search assignments & users...': 'Search assignments & users...',
        'All Status': 'All Status',
        'All Branches': 'All Branches',
        'Item': 'Item',
        'Branch': 'Branch',
        'Assigned To': 'Assigned To',
        'Assigned Date': 'Assigned Date',
        
        // Branch Page
        'Branch Management': 'Branch Management',
        'Add Branch': 'Add Branch',
        'Code': 'Code',
        
        // Category Page
        'Category Management': 'Category Management',
        'Add Category': 'Add Category',
        
        // Dashboard
        'Welcome': 'Welcome',
        'Role': 'Role',
        'You have access to Inventory System': 'You have access to Inventory System',
        'Total Value': 'Total Value',
        'Utilization': 'Utilization',
        'Expiring': 'Expiring',
        'Avg Age': 'Avg Age',
        'Inventory Status Distribution': 'Inventory Status Distribution',
        'Items by Category': 'Items by Category',
        'Recent Activity': 'Recent Activity',
        'Most Valuable Items': 'Most Valuable Items',
        'Date': 'Date',
        'Action': 'Action',
        'User': 'User',
        
        // Reports
        'Reports & Analytics': 'Reports & Analytics',
        'Inventory Reports': 'Inventory Reports',
        'Assignment Reports': 'Assignment Reports',
        'Export complete inventory data with costs in IDR format.': 'Export complete inventory data with costs in IDR format.',
        'Export assignment history and current status.': 'Export assignment history and current status.',
        'Export Excel': 'Export Excel',
        'Export PDF': 'Export PDF',
        'Cost Analysis by Category': 'Cost Analysis by Category',
        'Asset Value by Branch': 'Asset Value by Branch',
        'Assignment History Report': 'Assignment History Report',
        
        // Common
        'Search': 'Search',
        'Filter': 'Filter',
        'Showing': 'Showing',
        'of': 'of',
        'entries': 'entries'
    },
    id: {
        // Navigation
        'Dashboard': 'Dasbor',
        'Inventory': 'Inventaris',
        'Assignments': 'Penugasan',
        'Branches': 'Cabang',
        'Categories': 'Kategori',
        'Reports': 'Laporan',
        'Dark Mode': 'Mode Gelap',
        'Light Mode': 'Mode Terang',
        'Logout': 'Keluar',
        
        // Inventory Page
        'Inventory Management': 'Manajemen Inventaris',
        'Add Item': 'Tambah Item',
        'Search inventory...': 'Cari inventaris...',
        'All Types': 'Semua Tipe',
        'All Categories': 'Semua Kategori',
        'All Ages': 'Semua Umur',
        'Export': 'Ekspor',
        'View': 'Lihat',
        'Edit': 'Edit',
        'Delete': 'Hapus',
        
        // Table Headers
        'ID': 'ID',
        'Name': 'Nama',
        'Category': 'Kategori',
        'Type': 'Tipe',
        'Age': 'Umur',
        'Serial Number': 'Nomor Seri',
        'Vendor': 'Vendor',
        'Cost': 'Biaya',
        'Actions': 'Aksi',
        
        // Form Labels
        'Select Category': 'Pilih Kategori',
        'Description': 'Deskripsi',
        'Manufacturer': 'Produsen',
        'Model/Version': 'Model/Versi',
        'Asset Tag': 'Tag Aset',
        'Location': 'Lokasi',
        'Status': 'Status',
        'License Key': 'Kunci Lisensi',
        'RAM Memory': 'Memori RAM',
        'Storage Capacity': 'Kapasitas Penyimpanan',
        'Processor/CPU': 'Prosesor/CPU',
        'Operating System': 'Sistem Operasi',
        'Purchase Date': 'Tanggal Pembelian',
        'Warranty Expiry': 'Berakhir Garansi',
        'Cancel': 'Batal',
        'Save': 'Simpan',
        'Close': 'Tutup',
        
        // Status Options
        'Available': 'Tersedia',
        'In Use': 'Digunakan',
        'In Repair': 'Diperbaiki',
        'Retired': 'Pensiun',
        'Missing': 'Hilang',
        
        // Age Filters
        '0-1 Years': '0-1 Tahun',
        '1-3 Years': '1-3 Tahun',
        '3-5 Years': '3-5 Tahun',
        '5+ Years': '5+ Tahun',
        
        // Assignment Page
        'Assignment Management': 'Manajemen Penugasan',
        'Add Assignment': 'Tambah Penugasan',
        'Search assignments & users...': 'Cari penugasan & pengguna...',
        'All Status': 'Semua Status',
        'All Branches': 'Semua Cabang',
        'Item': 'Item',
        'Branch': 'Cabang',
        'Assigned To': 'Ditugaskan Kepada',
        'Assigned Date': 'Tanggal Penugasan',
        
        // Branch Page
        'Branch Management': 'Manajemen Cabang',
        'Add Branch': 'Tambah Cabang',
        'Code': 'Kode',
        
        // Category Page
        'Category Management': 'Manajemen Kategori',
        'Add Category': 'Tambah Kategori',
        
        // Dashboard
        'Welcome': 'Selamat datang',
        'Role': 'Peran',
        'You have access to Inventory System': 'Anda memiliki akses ke Sistem Inventaris',
        'Total Value': 'Total Nilai',
        'Utilization': 'Pemanfaatan',
        'Expiring': 'Berakhir',
        'Avg Age': 'Rata-rata Umur',
        'Inventory Status Distribution': 'Distribusi Status Inventaris',
        'Items by Category': 'Item per Kategori',
        'Recent Activity': 'Aktivitas Terbaru',
        'Most Valuable Items': 'Item Paling Berharga',
        'Date': 'Tanggal',
        'Action': 'Aksi',
        'User': 'Pengguna',
        
        // Reports
        'Reports & Analytics': 'Laporan & Analitik',
        'Inventory Reports': 'Laporan Inventaris',
        'Assignment Reports': 'Laporan Penugasan',
        'Export complete inventory data with costs in IDR format.': 'Ekspor data inventaris lengkap dengan biaya dalam format IDR.',
        'Export assignment history and current status.': 'Ekspor riwayat penugasan dan status saat ini.',
        'Export Excel': 'Ekspor Excel',
        'Export PDF': 'Ekspor PDF',
        'Cost Analysis by Category': 'Analisis Biaya per Kategori',
        'Asset Value by Branch': 'Nilai Aset per Cabang',
        'Assignment History Report': 'Laporan Riwayat Penugasan',
        
        // Common
        'Search': 'Cari',
        'Filter': 'Filter',
        'Showing': 'Menampilkan',
        'of': 'dari',
        'entries': 'entri'
    }
};

// Initialize theme and language on page load
document.addEventListener('DOMContentLoaded', function() {
    initializeTheme();
    initializeLanguage();
    
    // Apply theme to any existing dynamic content
    setTimeout(() => {
        // Ensure all existing elements have proper styling
        if (isDarkMode) {
            document.body.classList.add('dark-mode');
        }
        
        // Force repaint untuk browser yang lambat
        document.body.style.display = 'none';
        document.body.offsetHeight; // Trigger reflow
        document.body.style.display = '';
    }, 50);
    
    // Tambahan untuk memastikan tema diterapkan pada load
    window.addEventListener('load', function() {
        if (isDarkMode) {
            document.body.classList.add('dark-mode');
        }
    });
});

// Fallback untuk browser lama
if (typeof localStorage === 'undefined') {
    // Gunakan cookie sebagai fallback
    function setCookie(name, value, days) {
        const expires = new Date();
        expires.setTime(expires.getTime() + (days * 24 * 60 * 60 * 1000));
        document.cookie = name + '=' + value + ';expires=' + expires.toUTCString() + ';path=/';
    }
    
    function getCookie(name) {
        const nameEQ = name + '=';
        const ca = document.cookie.split(';');
        for (let i = 0; i < ca.length; i++) {
            let c = ca[i];
            while (c.charAt(0) === ' ') c = c.substring(1, c.length);
            if (c.indexOf(nameEQ) === 0) return c.substring(nameEQ.length, c.length);
        }
        return null;
    }
    
    // Override localStorage methods
    window.localStorage = {
        getItem: getCookie,
        setItem: setCookie
    };
}

// Dark Mode Functions
function toggleDarkMode() {
    isDarkMode = !isDarkMode;
    localStorage.setItem('darkMode', isDarkMode);
    applyTheme();
}

function initializeTheme() {
    applyTheme();
}

function applyTheme() {
    const body = document.body;
    const darkModeIcon = document.getElementById('darkModeIcon');
    const darkModeText = darkModeIcon?.parentElement.querySelector('span');
    
    if (isDarkMode) {
        // Apply dark mode class to body - this will handle all styling via CSS
        body.classList.add('dark-mode');
        
        // Update icon and text
        if (darkModeIcon) {
            darkModeIcon.className = 'fas fa-sun';
            if (darkModeText) {
                darkModeText.textContent = currentLang === 'id' ? 'Mode Terang' : 'Light Mode';
            }
        }
    } else {
        // Remove dark mode class - return to light mode
        body.classList.remove('dark-mode');
        
        // Update icon and text
        if (darkModeIcon) {
            darkModeIcon.className = 'fas fa-moon';
            if (darkModeText) {
                darkModeText.textContent = currentLang === 'id' ? 'Mode Gelap' : 'Dark Mode';
            }
        }
    }
    
    // Handle dynamic content that might be added after page load
    setTimeout(() => {
        // Re-apply theme to any newly added elements
        const newElements = document.querySelectorAll('.modal, .dropdown-menu, .table, .card');
        // The CSS classes will automatically handle the styling
        
        // Force refresh of any charts or dynamic content
        // Chart refresh is handled by individual chart components
    }, 100);
    
    // Create observer for dynamically added content
    if (typeof MutationObserver !== 'undefined') {
        const observer = new MutationObserver((mutations) => {
            mutations.forEach((mutation) => {
                if (mutation.type === 'childList') {
                    mutation.addedNodes.forEach((node) => {
                        if (node.nodeType === 1) { // Element node
                            // The dark-mode class on body will automatically style new elements
                            // No additional action needed due to CSS cascade
                        }
                    });
                }
            });
        });
        
        observer.observe(document.body, {
            childList: true,
            subtree: true
        });
    }
}

// Language Functions
function changeLanguage(lang) {
    currentLang = lang;
    localStorage.setItem('language', lang);
    applyLanguage();
    updateLanguageDisplay();
}

function initializeLanguage() {
    applyLanguage();
    updateLanguageDisplay();
}

function applyLanguage() {
    const elements = document.querySelectorAll('[data-lang-en], [data-lang-id]');
    elements.forEach(element => {
        const key = element.getAttribute(`data-lang-${currentLang}`);
        if (key) {
            element.textContent = key;
        }
    });
    
    // Update placeholders
    const placeholders = document.querySelectorAll('[data-placeholder-en], [data-placeholder-id]');
    placeholders.forEach(element => {
        const key = element.getAttribute(`data-placeholder-${currentLang}`);
        if (key) {
            element.placeholder = key;
        }
    });
    
    // Update text content using translations
    Object.keys(translations[currentLang]).forEach(key => {
        const elements = document.querySelectorAll(`[data-translate="${key}"]`);
        elements.forEach(element => {
            element.textContent = translations[currentLang][key];
        });
    });
}

function updateLanguageDisplay() {
    const currentLangElement = document.getElementById('currentLang');
    if (currentLangElement) {
        currentLangElement.textContent = currentLang === 'en' ? 'English' : 'Bahasa Indonesia';
    }
}