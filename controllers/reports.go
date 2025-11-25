package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// GetCostAnalysisReport returns cost analysis data
func GetCostAnalysisReport(w http.ResponseWriter, r *http.Request) {
	// Cost by category
	categoryRows, err := db.Query(`
		SELECT c.name, c.type, COUNT(i.id) as item_count, COALESCE(SUM(i.cost), 0) as total_cost
		FROM categories c
		LEFT JOIN inventory_items i ON c.id = i.category_id
		GROUP BY c.id, c.name, c.type
		ORDER BY total_cost DESC`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer categoryRows.Close()

	var categoryData []map[string]interface{}
	var totalValue float64
	for categoryRows.Next() {
		var name, categoryType string
		var itemCount int
		var cost float64
		categoryRows.Scan(&name, &categoryType, &itemCount, &cost)
		
		categoryData = append(categoryData, map[string]interface{}{
			"name":           name,
			"type":           categoryType,
			"item_count":     itemCount,
			"total_cost":     cost,
			"formatted_cost": fmt.Sprintf("Rp %s", formatNumber(cost)),
		})
		totalValue += cost
	}

	// Cost by branch
	branchRows, err := db.Query(`
		SELECT COALESCE(b.name, 'Unassigned') as branch_name, 
		       COUNT(i.id) as assigned_items, 
		       COALESCE(SUM(i.cost), 0) as total_value
		FROM inventory_items i
		LEFT JOIN branches b ON i.branch_id = b.id
		GROUP BY b.id, b.name
		ORDER BY total_value DESC`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer branchRows.Close()

	var branchData []map[string]interface{}
	for branchRows.Next() {
		var branchName string
		var assignedItems int
		var totalBranchValue float64
		branchRows.Scan(&branchName, &assignedItems, &totalBranchValue)
		
		branchData = append(branchData, map[string]interface{}{
			"name":            branchName,
			"assigned_items":  assignedItems,
			"total_value":     totalBranchValue,
			"formatted_value": fmt.Sprintf("Rp %s", formatNumber(totalBranchValue)),
		})
	}

	response := map[string]interface{}{
		"summary": map[string]interface{}{
			"total_value":           totalValue,
			"formatted_total_value": fmt.Sprintf("Rp %s", formatNumber(totalValue)),
		},
		"by_category": categoryData,
		"by_branch":   branchData,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GetAssignmentHistoryReport returns assignment history data
func GetAssignmentHistoryReport(w http.ResponseWriter, r *http.Request) {
	// Get assignment history
	rows, err := db.Query(`
		SELECT i.name as item_name, c.name as category_name, 
		       COALESCE(b.name, 'Unassigned') as branch_name,
		       COALESCE(i.assigned_to, 'Unassigned') as assigned_to,
		       i.status, COALESCE(i.cost, 0) as cost,
		       COALESCE(i.assigned_date, i.created_at) as assigned_date
		FROM inventory_items i
		JOIN categories c ON i.category_id = c.id
		LEFT JOIN branches b ON i.branch_id = b.id
		ORDER BY i.updated_at DESC, i.assigned_date DESC
		LIMIT 50`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var assignments []map[string]interface{}
	var totalAssignments int
	var totalAssignmentValue float64

	for rows.Next() {
		var itemName, categoryName, branchName, assignedTo, status, assignedDate string
		var cost float64
		rows.Scan(&itemName, &categoryName, &branchName, &assignedTo, &status, &cost, &assignedDate)
		
		assignments = append(assignments, map[string]interface{}{
			"item_name":     itemName,
			"category_name": categoryName,
			"branch_name":   branchName,
			"assigned_to":   assignedTo,
			"status":        status,
			"cost":          cost,
			"formatted_cost": fmt.Sprintf("Rp %s", formatNumber(cost)),
			"assigned_date": assignedDate,
		})
		totalAssignments++
		totalAssignmentValue += cost
	}

	// Get status summary
	statusRows, err := db.Query(`
		SELECT status, COUNT(*) as count
		FROM inventory_items
		GROUP BY status
		ORDER BY count DESC`)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer statusRows.Close()

	var statusSummary []map[string]interface{}
	for statusRows.Next() {
		var status string
		var count int
		statusRows.Scan(&status, &count)
		statusSummary = append(statusSummary, map[string]interface{}{
			"status": status,
			"count":  count,
		})
	}

	response := map[string]interface{}{
		"summary": map[string]interface{}{
			"total_assignments":       totalAssignments,
			"total_value":            totalAssignmentValue,
			"formatted_total_value":  fmt.Sprintf("Rp %s", formatNumber(totalAssignmentValue)),
		},
		"status_summary": statusSummary,
		"assignments":    assignments,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// ExportInventoryExcel exports inventory to Excel
func ExportInventoryExcel(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=inventory_report.xlsx")
	w.Write([]byte("Excel export functionality - to be implemented"))
}

// ExportInventoryPDF exports inventory to Excel
func ExportInventoryPDF(w http.ResponseWriter, r *http.Request) {
	// Get filter parameters
	status := r.URL.Query().Get("status")
	category := r.URL.Query().Get("category")
	branch := r.URL.Query().Get("branch")
	search := r.URL.Query().Get("search")

	// Build WHERE clause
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

	// Query to get filtered data
	query := `
		SELECT i.name, c.name, i.status, 
		       COALESCE(i.assigned_to, ''), COALESCE(d.name, ''), COALESCE(b.name, ''),
		       COALESCE(i.cost, 0), COALESCE(DATEDIFF(CURDATE(), i.purchase_date), 0) as age_days
		FROM inventory_items i 
		INNER JOIN categories c ON i.category_id = c.id 
		LEFT JOIN divisions d ON i.division_id = d.id
		LEFT JOIN branches b ON i.branch_id = b.id
		` + whereClause + `
		ORDER BY i.name`

	rows, err := db.Query(query, args...)
	if err != nil {
		http.Error(w, "Database query failed", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// Set Excel headers
	w.Header().Set("Content-Type", "application/vnd.ms-excel")
	w.Header().Set("Content-Disposition", "attachment; filename=inventory_report.xls")
	w.Header().Set("Expires", "0")
	w.Header().Set("Cache-Control", "must-revalidate, post-check=0, pre-check=0")

	// Generate HTML table for Excel
	htmlContent := `<html><head><title>Inventory Report</title></head><body>
<table border="1">
<tr bgcolor="#808080">
<th>Name</th><th>Category</th><th>Status</th><th>Assigned To</th><th>Division</th><th>Branch</th><th>Cost</th><th>Age</th>
</tr>
`

	for rows.Next() {
		var name, category, status, assignedTo, division, branch string
		var cost float64
		var ageDays int

		if err := rows.Scan(&name, &category, &status, &assignedTo, &division, &branch, &cost, &ageDays); err != nil {
			continue
		}

		ageText := "-"
		if ageDays > 0 {
			years := ageDays / 365
			months := (ageDays % 365) / 30
			if years > 0 {
				ageText = fmt.Sprintf("%dy %dm", years, months)
			} else if months > 0 {
				ageText = fmt.Sprintf("%dm", months)
			} else {
				ageText = fmt.Sprintf("%dd", ageDays)
			}
		}

		costText := fmt.Sprintf("Rp %s", formatNumber(cost))
		htmlContent += fmt.Sprintf("<tr><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>\n",
			name, category, status, assignedTo, division, branch, costText, ageText)
	}

	htmlContent += "</table></body></html>"
	w.Write([]byte(htmlContent))
}

// ExportAssignmentsExcel exports assignments to Excel
func ExportAssignmentsExcel(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=assignments_report.xlsx")
	w.Write([]byte("Excel export functionality - to be implemented"))
}

// ExportAssignmentsPDF exports assignments to PDF
func ExportAssignmentsPDF(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=assignments_report.pdf")
	w.Write([]byte("PDF export functionality - to be implemented"))
}

// Helper function to format numbers with Indonesian locale
func formatNumber(num float64) string {
	if num == 0 {
		return "0"
	}
	
	// Simple number formatting for Indonesian locale
	str := fmt.Sprintf("%.0f", num)
	n := len(str)
	if n <= 3 {
		return str
	}
	
	result := ""
	for i, digit := range str {
		if i > 0 && (n-i)%3 == 0 {
			result += "."
		}
		result += string(digit)
	}
	return result
}

// Helper function to format timestamp
func formatTimestamp() string {
	now := time.Now()
	return now.Format("20060102_150405")
}

// Helper function to truncate strings for PDF display
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

