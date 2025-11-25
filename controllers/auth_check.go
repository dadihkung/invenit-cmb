package controllers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

type ERPSession struct {
	Username  string `json:"username"`
	Nama      string `json:"nama"`
	RoleID    string `json:"role_id"`
	RoleName  string `json:"role_name"`
	IdCabang  string `json:"id_cabang"`
	Email     string `json:"email"`
	Token     string `json:"token"`
	IsActive  bool   `json:"is_active"`
	HasAccess bool   `json:"has_access"`
}

var erpDB *sql.DB

func init() {
	var err error
	erpDB, err = sql.Open("mysql", "cmb:Cmb#2020@tcp(localhost:3306)/cmb_admin2")
	if err != nil {
		log.Fatal("Failed to connect to ERP database:", err)
	}
}

func CheckERPSession(sessionToken string) (*ERPSession, error) {
	if sessionToken == "" {
		return nil, fmt.Errorf("no session token provided")
	}

	query := `
		SELECT u.username, u.nama, u.role_id, r.nama_role, u.id_cabang, u.email, u.token, u.status_aktif
		FROM adm_user u
		LEFT JOIN adm_role r ON u.role_id = r.role_id
		WHERE u.token = ? AND u.status_aktif = 0
	`

	var session ERPSession
	var roleID sql.NullString
	var roleName sql.NullString
	var idCabang sql.NullString
	var email sql.NullString

	err := erpDB.QueryRow(query, sessionToken).Scan(
		&session.Username,
		&session.Nama,
		&roleID,
		&roleName,
		&idCabang,
		&email,
		&session.Token,
		&session.IsActive,
	)

	if err != nil {
		return nil, fmt.Errorf("session not found or expired")
	}

	session.RoleID = roleID.String
	session.RoleName = roleName.String
	session.IdCabang = idCabang.String
	session.Email = email.String

	// Check if user has access to inventory system based on username
	allowedUsers := []string{"developer", "admin_it", "superadmin", "RachmanS"}
	session.HasAccess = false

	for _, user := range allowedUsers {
		if strings.ToLower(session.Username) == strings.ToLower(user) {
			session.HasAccess = true
			break
		}
	}

	return &session, nil
}

func RequireERPAuth(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Check if username is directly provided in URL (from ERP)
		username := r.URL.Query().Get("username")
		if username != "" {
			// Check if username is allowed
			allowedUsers := []string{"cmb_pusat", "developer", "admin_it", "superadmin", "test", "RachmanS"}
			hasAccess := false
			for _, user := range allowedUsers {
				if strings.ToLower(username) == strings.ToLower(user) {
					hasAccess = true
					break
				}
			}
			if !hasAccess {
				w.WriteHeader(http.StatusForbidden)
				w.Write([]byte(`
					<!DOCTYPE html>
					<html>
					<head><title>Access Denied</title></head>
					<body>
						<h1>Access Denied</h1>
						<p>You don't have permission to access this application.</p>
						<p>Only authorized users can access this system.</p>
						<a href="https://drc.simcmbonline.com/erp/">Back to ERP</a>
					</body>
					</html>
				`))
				return
			}
			// Set headers for session data
			r.Header.Set("X-ERP-Username", username)
			r.Header.Set("X-ERP-Name", r.URL.Query().Get("nama"))
			r.Header.Set("X-ERP-Role", r.URL.Query().Get("role_name"))
			handler(w, r)
			return
		}

		// Try to get session token from various sources
		sessionToken := r.URL.Query().Get("token")
		if sessionToken == "" {
			cookie, err := r.Cookie("erp_session")
			if err == nil {
				sessionToken = cookie.Value
			}
		}

		session, err := CheckERPSession(sessionToken)
		if err != nil {
			http.Redirect(w, r, "https://drc.simcmbonline.com/erp/", http.StatusSeeOther)
			return
		}

		if !session.HasAccess {
			w.WriteHeader(http.StatusForbidden)
			w.Write([]byte(`
				<!DOCTYPE html>
				<html>
				<head><title>Access Denied</title></head>
				<body>
					<h1>Access Denied</h1>
					<p>You don't have permission to access this application.</p>
					<p>Only authorized users can access this system.</p>
					<a href="https://drc.simcmbonline.com/erp/">Back to ERP</a>
				</body>
				</html>
			`))
			return
		}

		// Set session cookie for future requests
		http.SetCookie(w, &http.Cookie{
			Name:     "erp_session",
			Value:    sessionToken,
			Path:     "/",
			MaxAge:   3600,
			HttpOnly: true,
		})

		// Add session to request context
		r.Header.Set("X-ERP-Username", session.Username)
		r.Header.Set("X-ERP-Name", session.Nama)
		r.Header.Set("X-ERP-Role", session.RoleName)

		handler(w, r)
	}
}

func GetSessionFromERP(w http.ResponseWriter, r *http.Request) {
	username := r.URL.Query().Get("username")
	if username == "" {
		http.Error(w, "Username required", http.StatusBadRequest)
		return
	}

	query := `
		SELECT u.username, u.nama, u.role_id, r.nama_role, u.id_cabang, u.email, u.token, u.status_aktif
		FROM adm_user u
		LEFT JOIN adm_role r ON u.role_id = r.role_id
		WHERE u.username = ? AND u.status_aktif = 0
	`

	var session ERPSession
	var roleID sql.NullString
	var roleName sql.NullString
	var idCabang sql.NullString
	var email sql.NullString

	err := erpDB.QueryRow(query, username).Scan(
		&session.Username,
		&session.Nama,
		&roleID,
		&roleName,
		&idCabang,
		&email,
		&session.Token,
		&session.IsActive,
	)

	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	session.RoleID = roleID.String
	session.RoleName = roleName.String
	session.IdCabang = idCabang.String
	session.Email = email.String

	// Check access based on username
	allowedUsers := []string{"cmb_pusat", "developer", "admin_it", "superadmin", "test", "RachmanS"}
	session.HasAccess = false

	for _, user := range allowedUsers {
		if strings.ToLower(session.Username) == strings.ToLower(user) {
			session.HasAccess = true
			break
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(session)
}
