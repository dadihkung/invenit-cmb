package controllers

import (
	"encoding/json"
	"fmt"
	"inventory-system/models"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// Helper function to validate JSON or return null
func getValidJSON(jsonStr string) interface{} {
	if jsonStr == "" {
		return nil
	}
	var js json.RawMessage
	if err := json.Unmarshal([]byte(jsonStr), &js); err != nil {
		return nil
	}
	return jsonStr
}



// Helper function to get ORDER BY clause
func getOrderByClause(sort, order string) string {
	if sort == "name" {
		if order == "desc" {
			return "i.name DESC, i.id DESC"
		}
		return "i.name ASC, i.id ASC"
	}
	return "i.updated_at DESC, i.id DESC"
}

func GetStats(w http.ResponseWriter, r *http.Request) {
	log.Printf("[DEBUG] GetStats: Starting optimized stats retrieval")
	var stats models.DashboardStats

	// Single optimized query to get all stats at once
	statsQuery := `
		SELECT 
			(SELECT COUNT(*) FROM inventory_items) as total_items,
			(SELECT COUNT(*) FROM inventory_items WHERE status = 'PLANNING') as planning_items,
			(SELECT COUNT(*) FROM inventory_items WHERE status = 'ACQUITING') as acquiting_items,
			(SELECT COUNT(*) FROM inventory_items WHERE status = 'AKTIF') as using_items,
			(SELECT COUNT(*) FROM inventory_items WHERE status = 'MAINTAINING') as maintaining_items,
			(SELECT COUNT(*) FROM inventory_items WHERE status = 'DISPOSED') as disposing_items,
			(SELECT COUNT(*) FROM branches) as total_branches,
			(SELECT COUNT(*) FROM categories) as total_categories,
			(SELECT COUNT(*) FROM divisions) as total_divisions
	`

	stmt, err := GetPreparedStmt("stats_query", statsQuery)
	if err != nil {
		log.Printf("[ERROR] GetStats: Failed to prepare statement: %v", err)
		http.Error(w, "Database preparation error", http.StatusInternalServerError)
		return
	}

	err = stmt.QueryRow().Scan(
		&stats.TotalItems, &stats.PlanningItems, &stats.AcquitingItems,
		&stats.UsingItems, &stats.MaintainingItems, &stats.DisposingItems,
		&stats.TotalBranches, &stats.TotalCategories, &stats.TotalDivisions)

	if err != nil {
		log.Printf("[ERROR] GetStats: Failed to get stats: %v", err)
		http.Error(w, "Database query error", http.StatusInternalServerError)
		return
	}

	log.Printf("[DEBUG] GetStats: Successfully retrieved stats: %+v", stats)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=60") // Cache for 1 minute
	json.NewEncoder(w).Encode(stats)
}

func GetAnalytics(w http.ResponseWriter, r *http.Request) {
	var totalValue float64
	var utilizationRate float64
	var expiringWarranties int
	var averageAgeDays float64

	db.QueryRow("SELECT COALESCE(SUM(cost), 0) FROM inventory_items").Scan(&totalValue)

	var totalItems, inUseItems int
	db.QueryRow("SELECT COUNT(*) FROM inventory_items").Scan(&totalItems)
	db.QueryRow("SELECT COUNT(*) FROM inventory_items WHERE status = 'AKTIF'").Scan(&inUseItems)
	if totalItems > 0 {
		utilizationRate = float64(inUseItems) / float64(totalItems) * 100
	}

	db.QueryRow(`
		SELECT COUNT(*) FROM inventory_items 
		WHERE warranty_expiry IS NOT NULL 
		AND warranty_expiry BETWEEN CURDATE() AND DATE_ADD(CURDATE(), INTERVAL 30 DAY)
	`).Scan(&expiringWarranties)

	db.QueryRow(`
		SELECT COALESCE(AVG(DATEDIFF(CURDATE(), purchase_date)), 0) 
		FROM inventory_items 
		WHERE purchase_date IS NOT NULL
	`).Scan(&averageAgeDays)

	analytics := map[string]interface{}{
		"total_value":         totalValue,
		"utilization_rate":    utilizationRate,
		"expiring_warranties": expiringWarranties,
		"average_age_days":    averageAgeDays,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(analytics)
}

func GetBranches(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Try different column names for branches table
	rows, err := db.Query("SELECT kode_cabang as id, kode_cabang as code, nama_cabang as name FROM branches ORDER BY nama_cabang")
	if err != nil {
		// Fallback to standard column names
		rows, err = db.Query("SELECT id, code, name FROM branches ORDER BY name")
	}
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Database query failed"})
		return
	}
	defer rows.Close()

	var branches []models.Branch
	for rows.Next() {
		var b models.Branch
		if err := rows.Scan(&b.ID, &b.Code, &b.Name); err != nil {
			continue
		}
		branches = append(branches, b)
	}

	json.NewEncoder(w).Encode(branches)
}

func GetCategories(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := db.Query("SELECT id, type, name FROM categories ORDER BY type, name")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Database query failed"})
		return
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Type, &c.Name); err != nil {
			continue
		}
		categories = append(categories, c)
	}

	json.NewEncoder(w).Encode(categories)
}

func GetDivisions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rows, err := db.Query("SELECT id, code, name FROM divisions ORDER BY name")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Database query failed"})
		return
	}
	defer rows.Close()

	var divisions []models.Division
	for rows.Next() {
		var d models.Division
		if err := rows.Scan(&d.ID, &d.Code, &d.Name); err != nil {
			continue
		}
		divisions = append(divisions, d)
	}

	json.NewEncoder(w).Encode(divisions)
}

func GetInventoryItem(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	log.Printf("[DEBUG] GetInventoryItem: Fetching item ID %d", id)

	row := db.QueryRow(`
		SELECT i.id, i.category_id, c.name as category_name, c.type as category_type, i.name, i.description, 
		       COALESCE(i.serial_number, ''), COALESCE(i.license_key, ''), 
		       COALESCE(DATE_FORMAT(i.purchase_date, '%Y-%m-%d'), ''), 
		       COALESCE(DATE_FORMAT(i.warranty_expiry, '%Y-%m-%d'), ''), 
		       COALESCE(i.merek, ''), COALESCE(i.cost, 0),
		       COALESCE(i.manufacturer, ''), COALESCE(i.model_version, ''),
		       COALESCE(i.asset_tag, ''), COALESCE(i.room_or_sublocation, ''),
		       COALESCE(i.status, 'PLANNING'), '' as ram_memory,
		       '' as storage_capacity, '' as operating_system,
		       '' as processor_cpu, '' as custom_specs_json,
		       NULL as division_id, '' as division_name,
		       NULL as branch_id, '' as branch_name,
		       '' as assigned_to, 
		       '' as assigned_date,
		       '' as return_date, 
		       '' as assignment_notes,
		       COALESCE(DATEDIFF(CURDATE(), i.purchase_date), 0) as age_days
		FROM inventory_items i 
		JOIN categories c ON i.category_id = c.id 
		WHERE i.id = ?`, id)

	var item models.InventoryItem
	err := row.Scan(&item.ID, &item.CategoryID, &item.CategoryName, &item.CategoryType, &item.Name, &item.Description,
		&item.SerialNumber, &item.LicenseKey, &item.PurchaseDate, &item.WarrantyExpiry,
		&item.Merek, &item.Cost, &item.Manufacturer, &item.ModelVersion,
		&item.AssetTag, &item.RoomOrSublocation, &item.Status, &item.RamMemory,
		&item.StorageCapacity, &item.OperatingSystem, &item.ProcessorCpu, &item.CustomSpecsJSON,
		&item.DivisionID, &item.DivisionName, &item.BranchID, &item.BranchName,
		&item.AssignedTo, &item.AssignedDate, &item.ReturnDate, &item.AssignmentNotes, &item.AgeDays)

	if err != nil {
		log.Printf("[ERROR] GetInventoryItem: Database error for ID %d: %v", id, err)
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}

	log.Printf("[DEBUG] GetInventoryItem: Successfully retrieved item: %s", item.Name)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(item)
}

func GetInventory(w http.ResponseWriter, r *http.Request) {
	// Set JSON content type first
	w.Header().Set("Content-Type", "application/json")

	// Get pagination parameters with validation
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 { // Limit max results
		limit = 20 // Increased default for better UX
	}
	offset := (page - 1) * limit

	// Get filter parameters
	status := r.URL.Query().Get("status")
	category := r.URL.Query().Get("category")
	branch := r.URL.Query().Get("branch")
	search := r.URL.Query().Get("search")
	sort := r.URL.Query().Get("sort")
	order := r.URL.Query().Get("order")

	// Build optimized WHERE clause with indexed columns first
	var whereConditions []string
	var args []interface{}

	if status != "" {
		whereConditions = append(whereConditions, "i.status = ?")
		args = append(args, status)
	}
	if category != "" {
		whereConditions = append(whereConditions, "i.category_id = ?")
		args = append(args, category)
	}
	if branch != "" {
		whereConditions = append(whereConditions, "i.branch_id = ?")
		args = append(args, branch)
	}
	if search != "" {
		// Optimized search with FULLTEXT if available, fallback to LIKE
		whereConditions = append(whereConditions, "(i.name LIKE ? OR i.description LIKE ? OR i.serial_number LIKE ? OR i.assigned_to LIKE ?)")
		searchTerm := "%" + search + "%"
		args = append(args, searchTerm, searchTerm, searchTerm, searchTerm)
	}

	whereClause := ""
	if len(whereConditions) > 0 {
		whereClause = "WHERE " + whereConditions[0]
		for i := 1; i < len(whereConditions); i++ {
			whereClause += " AND " + whereConditions[i]
		}
	}

	// Optimized count query - use covering index
	countQuery := "SELECT COUNT(*) FROM inventory_items i " + whereClause
	var totalCount int
	if err := db.QueryRow(countQuery, args...).Scan(&totalCount); err != nil {
		log.Printf("[ERROR] GetInventory: Count query failed: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Database query failed"})
		return
	}

	// Query with proper joins to get division and branch names
	query := `
		SELECT i.id, i.category_id, c.name, c.type, i.name, i.description, 
		       COALESCE(i.serial_number, ''), COALESCE(i.license_key, ''), 
		       COALESCE(DATE_FORMAT(i.purchase_date, '%Y-%m-%d'), ''), 
		       COALESCE(DATE_FORMAT(i.warranty_expiry, '%Y-%m-%d'), ''), 
		       COALESCE(i.merek, ''), COALESCE(i.cost, 0),
		       COALESCE(i.manufacturer, ''), COALESCE(i.model_version, ''),
		       COALESCE(i.asset_tag, ''), COALESCE(i.room_or_sublocation, ''),
		       COALESCE(i.status, 'PLANNING'), COALESCE(i.ram_memory, ''),
		       COALESCE(i.storage_capacity, ''), COALESCE(i.operating_system, ''),
		       COALESCE(i.processor_cpu, ''), COALESCE(i.custom_specs_json, ''),
		       i.division_id, COALESCE(d.name, ''),
		       i.branch_id, COALESCE(b.name, ''),
		       COALESCE(i.assigned_to, ''), 
		       COALESCE(DATE_FORMAT(i.assigned_date, '%Y-%m-%d'), ''),
		       COALESCE(DATE_FORMAT(i.return_date, '%Y-%m-%d'), ''), 
		       COALESCE(i.assignment_notes, ''),
		       COALESCE(i.updated_at, i.created_at),
		       COALESCE(DATEDIFF(CURDATE(), i.purchase_date), 0) as age_days
		FROM inventory_items i 
		INNER JOIN categories c ON i.category_id = c.id 
		LEFT JOIN divisions d ON i.division_id = d.id
		LEFT JOIN branches b ON i.branch_id = b.id
		` + whereClause + `
		ORDER BY ` + getOrderByClause(sort, order) + `
		LIMIT ? OFFSET ?`

	// Add pagination parameters
	args = append(args, limit, offset)
	rows, err := db.Query(query, args...)
	if err != nil {
		log.Printf("[ERROR] GetInventory: Query failed: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Database query failed"})
		return
	}
	defer rows.Close()

	// Pre-allocate slice for better performance
	items := make([]models.InventoryItem, 0, limit)
	for rows.Next() {
		var item models.InventoryItem
		if err := rows.Scan(&item.ID, &item.CategoryID, &item.CategoryName, &item.CategoryType,
			&item.Name, &item.Description, &item.SerialNumber, &item.LicenseKey,
			&item.PurchaseDate, &item.WarrantyExpiry, &item.Merek, &item.Cost,
			&item.Manufacturer, &item.ModelVersion, &item.AssetTag, &item.RoomOrSublocation,
			&item.Status, &item.RamMemory, &item.StorageCapacity, &item.OperatingSystem,
			&item.ProcessorCpu, &item.CustomSpecsJSON, &item.DivisionID, &item.DivisionName,
			&item.BranchID, &item.BranchName, &item.AssignedTo, &item.AssignedDate,
			&item.ReturnDate, &item.AssignmentNotes, &item.UpdatedAt, &item.AgeDays); err != nil {
			log.Printf("[ERROR] GetInventory: Row scan failed: %v", err)
			continue
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		log.Printf("[ERROR] GetInventory: Rows iteration error: %v", err)
	}

	// Calculate pagination info
	totalPages := (totalCount + limit - 1) / limit
	response := map[string]interface{}{
		"items":       items,
		"total":       totalCount,
		"page":        page,
		"limit":       limit,
		"total_pages": totalPages,
		"has_next":    page < totalPages,
		"has_prev":    page > 1,
	}

	w.Header().Set("Cache-Control", "private, max-age=30") // Short cache
	json.NewEncoder(w).Encode(response)
}

func CreateInventory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var item models.InventoryItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON data"})
		return
	}

	if item.Status == "" {
		item.Status = "PLANNING"
	}
	// Handle any remaining USING status from old frontend
	if item.Status == "USING" {
		item.Status = "AKTIF"
	}

	// Start transaction
	tx, err := db.Begin()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Transaction error"})
		return
	}
	defer tx.Rollback()

	// Handle nullable fields
	var categoryID, itemName interface{}
	var purchaseDate, warrantyExpiry, assignedDate, returnDate interface{}
	var divisionID, branchID interface{}
	var customSpecsJSON interface{}

	if item.CategoryID == nil || *item.CategoryID == 0 {
		categoryID = nil
	} else {
		categoryID = item.CategoryID
	}
	if item.Name == nil || *item.Name == "" {
		itemName = nil
	} else {
		itemName = *item.Name
	}
	if item.PurchaseDate == "" {
		purchaseDate = nil
	} else {
		purchaseDate = item.PurchaseDate
	}
	if item.WarrantyExpiry == "" {
		warrantyExpiry = nil
	} else {
		warrantyExpiry = item.WarrantyExpiry
	}
	if item.AssignedDate == "" {
		assignedDate = nil
	} else {
		assignedDate = item.AssignedDate
	}
	if item.ReturnDate == "" {
		returnDate = nil
	} else {
		returnDate = item.ReturnDate
	}
	if item.DivisionID == nil || *item.DivisionID == 0 {
		divisionID = nil
	} else {
		divisionID = item.DivisionID
	}
	if item.BranchID == nil || *item.BranchID == 0 {
		branchID = nil
	} else {
		branchID = item.BranchID
	}

	var assetTag interface{}
	if item.AssetTag == "" {
		assetTag = nil
	} else {
		assetTag = item.AssetTag
	}

	// Handle custom_specs_json - must be NULL or valid JSON
	if item.CustomSpecsJSON == "" {
		customSpecsJSON = nil
	} else {
		customSpecsJSON = getValidJSON(item.CustomSpecsJSON)
	}

	result, err := tx.Exec(`
		INSERT INTO inventory_items (
			category_id, name, description, serial_number, license_key, purchase_date, warranty_expiry,
			merek, cost, manufacturer, model_version, asset_tag, room_or_sublocation, status,
			ram_memory, storage_capacity, operating_system, processor_cpu, custom_specs_json,
			division_id, branch_id, assigned_to, assigned_date, return_date, assignment_notes
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		categoryID, itemName, item.Description, item.SerialNumber, item.LicenseKey,
		purchaseDate, warrantyExpiry, item.Merek, item.Cost, item.Manufacturer,
		item.ModelVersion, assetTag, item.RoomOrSublocation, item.Status,
		item.RamMemory, item.StorageCapacity, item.OperatingSystem, item.ProcessorCpu,
		customSpecsJSON, divisionID, branchID,
		item.AssignedTo, assignedDate, returnDate, item.AssignmentNotes)

	if err != nil {
		log.Printf("[ERROR] CreateInventory: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": fmt.Sprintf("Database error: %v", err)})
		return
	}

	id, _ := result.LastInsertId()
	tx.Commit()
	json.NewEncoder(w).Encode(map[string]interface{}{"id": id, "message": "Item created successfully"})
}

func UpdateInventory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	log.Printf("[DEBUG] UpdateInventory: Starting update for ID %d", id)

	var item models.InventoryItem
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		log.Printf("[ERROR] UpdateInventory: JSON decode error: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid JSON data"})
		return
	}

	log.Printf("[DEBUG] UpdateInventory: Decoded item: %+v", item)
	
	// Handle any remaining USING status from old frontend
	if item.Status == "USING" {
		item.Status = "AKTIF"
	}

	// Start transaction
	tx, err := db.Begin()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Transaction error"})
		return
	}
	defer tx.Rollback()

	// Handle empty dates and nullable fields
	var purchaseDate, warrantyExpiry, assignedDate, returnDate interface{}
	var divisionID, branchID interface{}
	var customSpecsJSON interface{}

	if item.PurchaseDate == "" {
		purchaseDate = nil
	} else {
		purchaseDate = item.PurchaseDate
	}
	if item.WarrantyExpiry == "" {
		warrantyExpiry = nil
	} else {
		warrantyExpiry = item.WarrantyExpiry
	}
	if item.AssignedDate == "" {
		assignedDate = nil
	} else {
		assignedDate = item.AssignedDate
	}
	if item.ReturnDate == "" {
		returnDate = nil
	} else {
		returnDate = item.ReturnDate
	}
	if item.DivisionID == nil || *item.DivisionID == 0 {
		divisionID = nil
	} else {
		divisionID = item.DivisionID
	}
	if item.BranchID == nil || *item.BranchID == 0 {
		branchID = nil
	} else {
		branchID = item.BranchID
	}

	// Handle custom_specs_json - must be NULL or valid JSON
	if item.CustomSpecsJSON == "" {
		customSpecsJSON = nil
	} else {
		customSpecsJSON = getValidJSON(item.CustomSpecsJSON)
	}

	log.Printf("[DEBUG] UpdateInventory: Executing UPDATE query for ID %d", id)
	log.Printf("[DEBUG] UpdateInventory: Values - Name: %s, Description: %s, Status: %s", item.Name, item.Description, item.Status)

	// Handle asset_tag - use NULL for empty values
	var assetTagUpdate interface{}
	if item.AssetTag == "" {
		assetTagUpdate = nil
	} else {
		assetTagUpdate = item.AssetTag
	}

	result, err := tx.Exec(`
		UPDATE inventory_items SET 
			category_id=?, name=?, description=?, serial_number=?, license_key=?, purchase_date=?, warranty_expiry=?,
			merek=?, cost=?, manufacturer=?, model_version=?, asset_tag=?, room_or_sublocation=?, status=?,
			ram_memory=?, storage_capacity=?, operating_system=?, processor_cpu=?, custom_specs_json=?,
			division_id=?, branch_id=?, assigned_to=?, assigned_date=?, return_date=?, assignment_notes=?,
			updated_at=NOW()
		WHERE id=?`,
		item.CategoryID, item.Name, item.Description, item.SerialNumber, item.LicenseKey,
		purchaseDate, warrantyExpiry, item.Merek, item.Cost, item.Manufacturer,
		item.ModelVersion, assetTagUpdate, item.RoomOrSublocation, item.Status,
		item.RamMemory, item.StorageCapacity, item.OperatingSystem, item.ProcessorCpu,
		customSpecsJSON, divisionID, branchID,
		item.AssignedTo, assignedDate, returnDate, item.AssignmentNotes, id)

	if err != nil {
		log.Printf("[ERROR] UpdateInventory: Database update error: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": fmt.Sprintf("Database error: %v", err)})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	log.Printf("[DEBUG] UpdateInventory: Rows affected: %d", rowsAffected)

	// Log the update
	_, err = tx.Exec(`
		INSERT INTO inventory_logs (inventory_id, event_type, detail_notes, effective_date)
		VALUES (?, 'UPDATED', ?, NOW())`,
		id, fmt.Sprintf("Item '%s' updated to status %s", item.Name, item.Status))

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Logging error"})
		return
	}

	if err := tx.Commit(); err != nil {
		log.Printf("[ERROR] UpdateInventory: Transaction commit error: %v", err)
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Transaction commit failed"})
		return
	}

	log.Printf("[DEBUG] UpdateInventory: Successfully updated item ID %d", id)
	json.NewEncoder(w).Encode(map[string]string{"message": "Item updated successfully"})
}

func DeleteInventory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	// Start transaction to ensure data consistency
	tx, err := db.Begin()
	if err != nil {
		http.Error(w, "Transaction error", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback()

	// First delete related logs
	_, err = tx.Exec("DELETE FROM inventory_logs WHERE inventory_id = ?", id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error deleting logs: %v", err), http.StatusInternalServerError)
		return
	}

	// Then delete the inventory item
	result, err := tx.Exec("DELETE FROM inventory_items WHERE id = ?", id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error deleting item: %v", err), http.StatusInternalServerError)
		return
	}

	// Check if item was actually deleted
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}

	// Commit transaction
	tx.Commit()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Item deleted successfully"})
}

// Branch CRUD
func CreateBranch(w http.ResponseWriter, r *http.Request) {
	var branch models.Branch
	if err := json.NewDecoder(r.Body).Decode(&branch); err != nil {
		http.Error(w, "Invalid JSON data", http.StatusBadRequest)
		return
	}

	result, err := db.Exec("INSERT INTO branches (code, name) VALUES (?, ?)", branch.Code, branch.Name)
	if err != nil {
		http.Error(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	branch.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(branch)
}

func UpdateBranch(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	var branch models.Branch
	if err := json.NewDecoder(r.Body).Decode(&branch); err != nil {
		http.Error(w, "Invalid JSON data", http.StatusBadRequest)
		return
	}

	_, err := db.Exec("UPDATE branches SET code=?, name=? WHERE id=?", branch.Code, branch.Name, id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Branch updated successfully"})
}

func DeleteBranch(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	_, err := db.Exec("DELETE FROM branches WHERE id=?", id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Branch deleted successfully"})
}

// Category CRUD
func CreateCategory(w http.ResponseWriter, r *http.Request) {
	var category models.Category
	if err := json.NewDecoder(r.Body).Decode(&category); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := db.Exec("INSERT INTO categories (type, name) VALUES (?, ?)", category.Type, category.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	category.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(category)
}

func UpdateCategory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	var category models.Category
	if err := json.NewDecoder(r.Body).Decode(&category); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := db.Exec("UPDATE categories SET type=?, name=? WHERE id=?", category.Type, category.Name, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Category updated successfully"})
}

func DeleteCategory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	_, err := db.Exec("DELETE FROM categories WHERE id=?", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Category deleted successfully"})
}

// Division CRUD
func CreateDivision(w http.ResponseWriter, r *http.Request) {
	var division models.Division
	if err := json.NewDecoder(r.Body).Decode(&division); err != nil {
		http.Error(w, "Invalid JSON data", http.StatusBadRequest)
		return
	}

	result, err := db.Exec("INSERT INTO divisions (code, name) VALUES (?, ?)", division.Code, division.Name)
	if err != nil {
		http.Error(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
		return
	}

	id, _ := result.LastInsertId()
	division.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(division)
}

func UpdateDivision(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	var division models.Division
	if err := json.NewDecoder(r.Body).Decode(&division); err != nil {
		http.Error(w, "Invalid JSON data", http.StatusBadRequest)
		return
	}

	_, err := db.Exec("UPDATE divisions SET code=?, name=? WHERE id=?", division.Code, division.Name, id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Division updated successfully"})
}

func DeleteDivision(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, _ := strconv.Atoi(vars["id"])

	_, err := db.Exec("DELETE FROM divisions WHERE id=?", id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Division deleted successfully"})
}

// Inventory Logs
func GetInventoryLogs(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	inventoryID, _ := strconv.Atoi(vars["inventory_id"])

	rows, err := db.Query(`
		SELECT id, event_type, detail_notes, related_user, effective_date 
		FROM inventory_logs 
		WHERE inventory_id = ? 
		ORDER BY effective_date DESC`, inventoryID)
	if err != nil {
		http.Error(w, "Database query failed", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var logs []map[string]interface{}
	for rows.Next() {
		var id int
		var eventType, detailNotes, relatedUser, effectiveDate string
		if err := rows.Scan(&id, &eventType, &detailNotes, &relatedUser, &effectiveDate); err != nil {
			continue
		}
		logs = append(logs, map[string]interface{}{
			"id":             id,
			"event_type":     eventType,
			"detail_notes":   detailNotes,
			"related_user":   relatedUser,
			"effective_date": effectiveDate,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}

func CreateInventoryLog(w http.ResponseWriter, r *http.Request) {
	var log map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&log); err != nil {
		http.Error(w, "Invalid JSON data", http.StatusBadRequest)
		return
	}

	_, err := db.Exec(`
		INSERT INTO inventory_logs (inventory_id, event_type, detail_notes, related_user, effective_date)
		VALUES (?, ?, ?, ?, NOW())`,
		log["inventory_id"], log["event_type"], log["detail_notes"], log["related_user"])

	if err != nil {
		http.Error(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Log created successfully"})
}
