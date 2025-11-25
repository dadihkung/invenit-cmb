package controllers

import (
	"html/template"
	"net/http"
)

func DashboardPage(w http.ResponseWriter, r *http.Request) {
	sessionData := getSessionData(r)
	sessionData["Title"] = "Dashboard"
	sessionData["Cards"] = []map[string]string{
		{"Title": "Total Items", "TitleID": "Total Item", "ID": "total-items", "BgClass": "bg-primary"},
		{"Title": "Available", "TitleID": "Tersedia", "ID": "available-items", "BgClass": "bg-success"},
		{"Title": "In Use", "TitleID": "Digunakan", "ID": "in-use-items", "BgClass": "bg-warning"},
		{"Title": "Maintenance", "TitleID": "Pemeliharaan", "ID": "maintenance-items", "BgClass": "bg-danger"},
	}
	t := template.Must(template.ParseFiles("templates/base.html", "templates/dashboard_new.html"))
	t.ExecuteTemplate(w, "dashboard_new.html", sessionData)
}

func getSessionData(r *http.Request) map[string]interface{} {
	username := r.Header.Get("X-ERP-Username")
	nama := r.Header.Get("X-ERP-Name")
	role_name := r.Header.Get("X-ERP-Role")
	
	// Fallback to URL parameters if headers not set
	if username == "" {
		username = r.URL.Query().Get("username")
		nama = r.URL.Query().Get("nama")
		role_name = r.URL.Query().Get("role_name")
	}
	
	if username == "" {
		username = "Guest"
		nama = "Guest User"
		role_name = "Guest"
	}
	
	return map[string]interface{}{
		"Username": username,
		"Nama":     nama,
		"RoleName": role_name,
		"RoleID":   r.URL.Query().Get("role_id"),
		"IdCabang": r.URL.Query().Get("id_cabang"),
		"Email":    r.URL.Query().Get("email"),
	}
}

func InventoryPage(w http.ResponseWriter, r *http.Request) {
	sessionData := getSessionData(r)
	sessionData["Title"] = "Inventory"
	t := template.Must(template.ParseFiles("templates/base.html", "templates/inventory_new.html"))
	t.ExecuteTemplate(w, "base.html", sessionData)
}

func AssignmentsPage(w http.ResponseWriter, r *http.Request) {
	sessionData := getSessionData(r)
	sessionData["Title"] = "Assignments"
	t := template.Must(template.ParseFiles("templates/base.html", "templates/assignments.html"))
	t.ExecuteTemplate(w, "assignments.html", sessionData)
}

func BranchesPage(w http.ResponseWriter, r *http.Request) {
	sessionData := getSessionData(r)
	sessionData["Title"] = "Branches"
	t := template.Must(template.ParseFiles("templates/base.html", "templates/branches.html"))
	t.ExecuteTemplate(w, "branches.html", sessionData)
}

func CategoriesPage(w http.ResponseWriter, r *http.Request) {
	sessionData := getSessionData(r)
	sessionData["Title"] = "Categories"
	t := template.Must(template.ParseFiles("templates/base.html", "templates/categories.html"))
	t.ExecuteTemplate(w, "categories.html", sessionData)
}

func ReportsPage(w http.ResponseWriter, r *http.Request) {
	sessionData := getSessionData(r)
	sessionData["Title"] = "Reports"
	t := template.Must(template.ParseFiles("templates/base.html", "templates/reports.html"))
	t.ExecuteTemplate(w, "reports.html", sessionData)
}

func DivisionsPage(w http.ResponseWriter, r *http.Request) {
	sessionData := getSessionData(r)
	sessionData["Title"] = "Divisions"
	t := template.Must(template.ParseFiles("templates/base.html", "templates/divisions.html"))
	t.ExecuteTemplate(w, "base.html", sessionData)
}

func ExportConfigPage(w http.ResponseWriter, r *http.Request) {
	sessionData := getSessionData(r)
	sessionData["Title"] = "Export Configuration"
	t := template.Must(template.ParseFiles("templates/base.html", "templates/export_config.html"))
	t.ExecuteTemplate(w, "base.html", sessionData)
}
