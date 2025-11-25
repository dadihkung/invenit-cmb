package routes

import (
	"log"
	"net/http"
	"github.com/gorilla/mux"
	"inventory-system/controllers"
)

func SetupRoutes() *mux.Router {
	log.Printf("[DEBUG] Routes: Setting up application routes")
	r := mux.NewRouter()

	// CSRF protection will be added later when dependency is available

	// Add recovery and logging middleware
	r.Use(controllers.RecoveryMiddleware)
	r.Use(loggingMiddleware)

	// Static files
	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static/"))))

	// Auth check endpoint
	r.HandleFunc("/auth/session", controllers.GetSessionFromERP).Methods("GET")

	// Protected routes - require ERP authentication
	r.HandleFunc("/", controllers.RequireERPAuth(controllers.DashboardPage)).Methods("GET")
	r.HandleFunc("/logout", controllers.LogoutHandler).Methods("GET")
	r.HandleFunc("/dashboard", controllers.RequireERPAuth(controllers.DashboardPage)).Methods("GET")
	r.HandleFunc("/inventory", controllers.RequireERPAuth(controllers.InventoryPage)).Methods("GET")
	r.HandleFunc("/divisions", controllers.RequireERPAuth(controllers.DivisionsPage)).Methods("GET")
	r.HandleFunc("/branches", controllers.RequireERPAuth(controllers.BranchesPage)).Methods("GET")
	r.HandleFunc("/categories", controllers.RequireERPAuth(controllers.CategoriesPage)).Methods("GET")
	r.HandleFunc("/reports", controllers.RequireERPAuth(controllers.ReportsPage)).Methods("GET")
	r.HandleFunc("/export-config", controllers.RequireERPAuth(controllers.ExportConfigPage)).Methods("GET")

	// Page routes (no auth)
	r.HandleFunc("/api/stats", controllers.GetStats).Methods("GET")
	r.HandleFunc("/api/analytics", controllers.GetAnalytics).Methods("GET")
	r.HandleFunc("/api/branches", controllers.GetBranches).Methods("GET")
	r.HandleFunc("/api/branches", controllers.CreateBranch).Methods("POST")
	r.HandleFunc("/api/branches/{id}", controllers.UpdateBranch).Methods("PUT")
	r.HandleFunc("/api/branches/{id}", controllers.DeleteBranch).Methods("DELETE")
	r.HandleFunc("/api/categories", controllers.GetCategories).Methods("GET")
	r.HandleFunc("/api/categories", controllers.CreateCategory).Methods("POST")
	r.HandleFunc("/api/categories/{id}", controllers.UpdateCategory).Methods("PUT")
	r.HandleFunc("/api/categories/{id}", controllers.DeleteCategory).Methods("DELETE")
	r.HandleFunc("/api/inventory", controllers.GetInventory).Methods("GET")
	r.HandleFunc("/api/inventory", controllers.CreateInventory).Methods("POST")
	r.HandleFunc("/api/inventory/{id}", controllers.UpdateInventory).Methods("PUT")
	r.HandleFunc("/api/inventory/{id}", controllers.DeleteInventory).Methods("DELETE")
	// Division routes
	r.HandleFunc("/api/divisions", controllers.GetDivisions).Methods("GET")
	r.HandleFunc("/api/divisions", controllers.CreateDivision).Methods("POST")
	r.HandleFunc("/api/divisions/{id}", controllers.UpdateDivision).Methods("PUT")
	r.HandleFunc("/api/divisions/{id}", controllers.DeleteDivision).Methods("DELETE")
	
	// Inventory logs routes
	r.HandleFunc("/api/inventory/{inventory_id}/logs", controllers.GetInventoryLogs).Methods("GET")
	r.HandleFunc("/api/inventory/logs", controllers.CreateInventoryLog).Methods("POST")

	// Export and Reporting routes (no auth)
	r.HandleFunc("/api/export/inventory/pdf", controllers.ExportInventoryPDF).Methods("GET")
	r.HandleFunc("/api/export/inventory/excel", controllers.ExportInventoryPDF).Methods("GET")
	r.HandleFunc("/api/export/assignments/excel", controllers.ExportAssignmentsExcel).Methods("GET")
	r.HandleFunc("/api/export/assignments/pdf", controllers.ExportAssignmentsPDF).Methods("GET")
	r.HandleFunc("/api/reports/cost-analysis", controllers.GetCostAnalysisReport).Methods("GET")
	r.HandleFunc("/api/reports/assignment-history", controllers.GetAssignmentHistoryReport).Methods("GET")
	r.HandleFunc("/api/reports/cost-analysis", controllers.GetCostAnalysisReport).Methods("GET")
	r.HandleFunc("/api/reports/assignment-history", controllers.GetAssignmentHistoryReport).Methods("GET")

	// Debug and health routes
	r.HandleFunc("/debug", controllers.DebugPage).Methods("GET")
	r.HandleFunc("/api/debug/tables", controllers.DebugTables).Methods("GET")
	r.HandleFunc("/api/health", controllers.HealthCheck).Methods("GET")

	// Get single inventory item
	r.HandleFunc("/api/inventory/{id}", controllers.GetInventoryItem).Methods("GET")

	log.Printf("[INFO] Routes: Successfully configured all routes")
	return r
}

// loggingMiddleware logs all HTTP requests
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[DEBUG] HTTP: %s %s from %s", r.Method, r.URL.Path, r.RemoteAddr)
		next.ServeHTTP(w, r)
	})
}

// errorHandler provides consistent error responses
func errorHandler(w http.ResponseWriter, r *http.Request, err error, statusCode int) {
	log.Printf("[ERROR] HTTP: %s %s - %v", r.Method, r.URL.Path, err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write([]byte(`{"error": "` + err.Error() + `"}`))
}