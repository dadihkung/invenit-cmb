# InvenIT Inventory Management System - Complete Documentation

## System Overview
InvenIT is a comprehensive inventory management system built with Go backend and Bootstrap 5 frontend. It manages IT assets, equipment, and resources across multiple branches and divisions with complete lifecycle tracking.

## Architecture
- **Backend**: Go with Gorilla Mux router
- **Frontend**: Bootstrap 5 with vanilla JavaScript
- **Database**: MySQL with transaction support
- **Authentication**: ERP integration via headers/parameters

## Database Schema

### Core Tables
1. **inventory_items** - Main inventory table with integrated assignment fields
2. **categories** - Item categorization (Hardware, Software, etc.)
3. **branches** - Company branch locations
4. **divisions** - Organizational divisions within branches
5. **inventory_logs** - Complete audit trail for all changes

## Menu Structure & Features

### 1. Dashboard (/)
**Purpose**: Executive overview and system statistics
**Features**:
- Real-time inventory statistics by lifecycle status
- Total value calculation in Indonesian Rupiah (Rp)
- Utilization rate percentage
- Warranty expiration alerts (30-day window)
- Average asset age calculation
- Interactive charts (Pie chart for status distribution, Bar chart for categories)
- Recent activity timeline
- Most valuable items list

**Key Queries**:
```sql
-- Total items by status
SELECT COUNT(*) FROM inventory_items WHERE status = 'PLANNING|ACQUITING|USING|MAINTAINING|DISPOSING'

-- Total value calculation
SELECT COALESCE(SUM(cost), 0) FROM inventory_items

-- Expiring warranties
SELECT COUNT(*) FROM inventory_items 
WHERE warranty_expiry BETWEEN CURDATE() AND DATE_ADD(CURDATE(), INTERVAL 30 DAY)
```

### 2. Inventory Management (/inventory)
**Purpose**: Complete asset lifecycle management with integrated assignments
**Features**:
- CRUD operations for inventory items
- Integrated assignment management (no separate assignments table)
- Advanced filtering by status, category, branch, and search
- Lifecycle status tracking: PLANNING → ACQUIRING → USING → MAINTAINING → DISPOSING
- Item details with technical specifications
- Assignment history tracking
- Transaction-based updates with automatic logging

**Key Fields**:
- Basic Info: Name, Description, Category, Serial Number, Asset Tag
- Technical: RAM, Storage, OS, Processor, Manufacturer, Model
- Financial: Cost (in Rupiah), Purchase Date, Warranty Expiry
- Assignment: Division, Branch, Assigned To, Assignment Dates, Notes
- Status: Current lifecycle stage

**Key Queries**:
```sql
-- Get inventory with all related data
SELECT i.*, c.name as category_name, d.name as division_name, b.name as branch_name
FROM inventory_items i 
JOIN categories c ON i.category_id = c.id 
LEFT JOIN divisions d ON i.division_id = d.id
LEFT JOIN branches b ON i.branch_id = b.id

-- Create with automatic logging
INSERT INTO inventory_items (...) VALUES (...)
INSERT INTO inventory_logs (inventory_id, event_type, detail_notes, ...) VALUES (...)
```

### 3. Divisions Management (/divisions)
**Purpose**: Manage organizational divisions
**Features**:
- Create, read, update, delete divisions
- Division codes and names
- Validation to prevent deletion if items are assigned
- Simple interface for organizational structure management

**Key Queries**:
```sql
-- Get all divisions
SELECT id, code, name FROM divisions ORDER BY name

-- Check assignments before deletion
SELECT COUNT(*) FROM inventory_items WHERE division_id = ?
```

### 4. Branches Management (/branches)
**Purpose**: Manage company branch locations
**Features**:
- Branch CRUD operations
- Branch codes and names
- Integration with inventory assignments
- Supports different database column naming conventions

**Key Queries**:
```sql
-- Flexible branch query (supports different column names)
SELECT kode_cabang as id, kode_cabang as code, nama_cabang as name FROM branches
-- Fallback: SELECT id, code, name FROM branches
```

### 5. Categories Management (/categories)
**Purpose**: Manage inventory item categories
**Features**:
- Category types (Hardware, Software, Furniture, etc.)
- Category names and descriptions
- Used for inventory classification and reporting

**Key Queries**:
```sql
SELECT id, type, name FROM categories ORDER BY type, name
```

### 6. Reports (/reports)
**Purpose**: Generate various inventory reports
**Features**:
- Cost analysis reports
- Assignment history reports
- Excel and PDF export capabilities
- Custom date range filtering

## API Endpoints

### Statistics & Analytics
- `GET /api/stats` - Dashboard statistics
- `GET /api/analytics` - Advanced analytics data

### Inventory Management
- `GET /api/inventory` - List all inventory items
- `GET /api/inventory/{id}` - Get specific item
- `POST /api/inventory` - Create new item
- `PUT /api/inventory/{id}` - Update item (with transaction logging)
- `DELETE /api/inventory/{id}` - Delete item

### Master Data
- `GET /api/branches` - List branches
- `POST /api/branches` - Create branch
- `PUT /api/branches/{id}` - Update branch
- `DELETE /api/branches/{id}` - Delete branch

- `GET /api/categories` - List categories
- `POST /api/categories` - Create category
- `PUT /api/categories/{id}` - Update category
- `DELETE /api/categories/{id}` - Delete category

- `GET /api/divisions` - List divisions
- `POST /api/divisions` - Create division
- `PUT /api/divisions/{id}` - Update division
- `DELETE /api/divisions/{id}` - Delete division

### Audit Trail
- `GET /api/inventory/{id}/logs` - Get item history
- `POST /api/inventory/logs` - Create log entry

## Key Features

### 1. Integrated Assignment Management
- No separate assignments table - all assignment data is in inventory_items
- Assignment fields: division_id, branch_id, assigned_to, assigned_date, return_date, assignment_notes
- Automatic logging of assignment changes

### 2. Lifecycle Status Tracking
- **PLANNING**: Item planned for acquisition
- **ACQUIRING**: Item being purchased/procured
- **USING**: Item actively in use
- **MAINTAINING**: Item under maintenance
- **DISPOSING**: Item being disposed/retired

### 3. Transaction-Based Operations
- All create/update operations use database transactions
- Automatic rollback on errors
- Consistent data integrity

### 4. Comprehensive Audit Trail
- Every change logged in inventory_logs table
- Event types: CREATED, ASSIGNMENT, STATUS_CHANGE, MAINTENANCE, DISPOSAL, RETURN
- Complete history with user, date, and details

### 5. Multi-Currency Support
- All monetary values displayed in Indonesian Rupiah (Rp)
- Proper number formatting with Indonesian locale

### 6. Advanced Filtering & Search
- Filter by status, category, branch, division
- Text search across item names and assigned users
- Real-time filtering without page reload

### 7. Responsive Design
- Bootstrap 5 responsive layout
- Mobile-friendly interface
- Dark mode support
- Multi-language support (English/Indonesian)

## Security Features
- CORS middleware with restricted origins
- XSS protection headers
- Content type validation
- SQL injection prevention with prepared statements
- ERP authentication integration

## Performance Optimizations
- Database connection pooling
- Efficient queries with proper indexing
- Lazy loading for large datasets
- Optimized JavaScript for frontend interactions

## Error Handling
- Comprehensive error logging
- Graceful error responses
- Transaction rollback on failures
- User-friendly error messages

## Deployment
- Systemd service integration
- Graceful shutdown handling
- Health check endpoints
- Automated backup before migrations

This system provides a complete solution for IT asset management with full lifecycle tracking, assignment management, and comprehensive reporting capabilities.