package controllers

import (
	"crypto/rand"
	"encoding/hex"
	"html/template"
	"log"
	"net/http"
	"sync"
	"inventory-system/models"
	"golang.org/x/crypto/bcrypt"
)

var (
	tmpl *template.Template
	sessions = make(map[string]int)
	sessionMutex sync.RWMutex
)

const SessionTimeout = 30 * 60

func init() {
	// Initialize empty template - each page will parse individually
	tmpl = template.New("")
}

func RequireAuth(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[DEBUG] Auth: Checking authentication for %s %s", r.Method, r.URL.Path)
		cookie, err := r.Cookie("session_key")
		if err != nil {
			log.Printf("[DEBUG] Auth: No session cookie found: %v", err)
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		
		sessionMutex.RLock()
		userID, exists := sessions[cookie.Value]
		sessionMutex.RUnlock()
		
		if !exists {
			log.Printf("[DEBUG] Auth: Invalid session key: %s", cookie.Value)
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		
		log.Printf("[DEBUG] Auth: Session valid for user %d", userID)
		handler(w, r)
	}
}

func LoginPage(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_key")
	if err == nil {
		sessionMutex.RLock()
		_, exists := sessions[cookie.Value]
		sessionMutex.RUnlock()
		if exists {
			http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
			return
		}
	}
	t := template.Must(template.ParseFiles("templates/login.html"))
	t.ExecuteTemplate(w, "login.html", nil)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("[DEBUG] Auth: Login attempt from %s", r.RemoteAddr)
	username := r.FormValue("username")
	password := r.FormValue("password")

	if username == "" || password == "" {
		log.Printf("[ERROR] Auth: Empty username or password")
		t := template.Must(template.ParseFiles("templates/login.html"))
		t.ExecuteTemplate(w, "login.html", map[string]string{"error": "Username and password are required"})
		return
	}

	log.Printf("[DEBUG] Auth: Attempting login for username: %s", username)
	var user models.User
	var passwordHash string

	err := db.QueryRow(`
		SELECT u.id, u.username, fu.password_hash, u.full_name, u.email, u.role, u.branch_id 
		FROM users u 
		JOIN fore_app.users fu ON u.username = fu.username 
		WHERE u.username = ?`, username).Scan(
		&user.ID, &user.Username, &passwordHash, &user.FullName, &user.Email, &user.Role, &user.BranchID)

	if err != nil {
		log.Printf("[ERROR] Auth: Database query failed for user %s: %v", username, err)
		t := template.Must(template.ParseFiles("templates/login.html"))
		t.ExecuteTemplate(w, "login.html", map[string]string{"error": "Invalid credentials"})
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(password)) != nil {
		log.Printf("[ERROR] Auth: Password verification failed for user %s", username)
		t := template.Must(template.ParseFiles("templates/login.html"))
		t.ExecuteTemplate(w, "login.html", map[string]string{"error": "Invalid credentials"})
		return
	}

	sessionKey := generateSessionKey()
	sessionMutex.Lock()
	sessions[sessionKey] = user.ID
	sessionMutex.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:   "session_key",
		Value:  sessionKey,
		Path:   "/",
		MaxAge: SessionTimeout,
		HttpOnly: true,
		Secure: false, // Set to true in production with HTTPS
	})

	log.Printf("[INFO] Auth: Login successful for user: %s (ID: %d)", username, user.ID)
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("[DEBUG] Auth: Logout request from %s", r.RemoteAddr)
	cookie, err := r.Cookie("session_key")
	if err == nil {
		log.Printf("[DEBUG] Auth: Removing session: %s", cookie.Value)
		sessionMutex.Lock()
		delete(sessions, cookie.Value)
		sessionMutex.Unlock()
	} else {
		log.Printf("[DEBUG] Auth: No session cookie found during logout")
	}

	http.SetCookie(w, &http.Cookie{
		Name:   "session_key",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
		HttpOnly: true,
	})

	log.Printf("[INFO] Auth: User logged out successfully")
	http.Redirect(w, r, "https://drc.simcmbonline.com/erp/logout.php", http.StatusSeeOther)
}

func generateSessionKey() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}