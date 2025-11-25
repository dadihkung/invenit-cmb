package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Debug function to check database tables
func DebugTables(w http.ResponseWriter, r *http.Request) {
	tables := []string{"branches", "categories", "inventory_items", "inventory_assignments", "users"}
	result := make(map[string]interface{})
	
	for _, table := range tables {
		var count int
		err := db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s", table)).Scan(&count)
		if err != nil {
			result[table] = map[string]interface{}{
				"exists": false,
				"error": err.Error(),
			}
		} else {
			result[table] = map[string]interface{}{
				"exists": true,
				"count": count,
			}
		}
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}