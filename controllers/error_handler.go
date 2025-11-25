package controllers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"runtime"
	"time"
)

// ErrorResponse represents a standardized error response
type ErrorResponse struct {
	Error     string    `json:"error"`
	Code      string    `json:"code,omitempty"`
	Details   string    `json:"details,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	RequestID string    `json:"request_id,omitempty"`
}

// ErrorHandler provides centralized error handling
func ErrorHandler(w http.ResponseWriter, r *http.Request, err error, statusCode int, userMessage string) {
	// Log the error with stack trace
	pc, file, line, _ := runtime.Caller(1)
	funcName := runtime.FuncForPC(pc).Name()
	
	log.Printf("[ERROR] %s:%d %s - %v", file, line, funcName, err)
	
	// Create error response
	errorResp := ErrorResponse{
		Error:     userMessage,
		Details:   err.Error(),
		Timestamp: time.Now(),
		RequestID: generateRequestID(),
	}
	
	// Set appropriate error code based on status
	switch statusCode {
	case http.StatusBadRequest:
		errorResp.Code = "BAD_REQUEST"
	case http.StatusUnauthorized:
		errorResp.Code = "UNAUTHORIZED"
	case http.StatusForbidden:
		errorResp.Code = "FORBIDDEN"
	case http.StatusNotFound:
		errorResp.Code = "NOT_FOUND"
	case http.StatusInternalServerError:
		errorResp.Code = "INTERNAL_ERROR"
	default:
		errorResp.Code = "UNKNOWN_ERROR"
	}
	
	// Send JSON error response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(errorResp)
}

// DatabaseErrorHandler handles database-specific errors
func DatabaseErrorHandler(w http.ResponseWriter, r *http.Request, err error, operation string) {
	log.Printf("[ERROR] Database operation '%s' failed: %v", operation, err)
	
	userMessage := fmt.Sprintf("Database operation failed: %s", operation)
	ErrorHandler(w, r, err, http.StatusInternalServerError, userMessage)
}

// ValidationErrorHandler handles input validation errors
func ValidationErrorHandler(w http.ResponseWriter, r *http.Request, field string, message string) {
	err := fmt.Errorf("validation failed for field '%s': %s", field, message)
	userMessage := fmt.Sprintf("Invalid input for %s: %s", field, message)
	ErrorHandler(w, r, err, http.StatusBadRequest, userMessage)
}

// AuthErrorHandler handles authentication/authorization errors
func AuthErrorHandler(w http.ResponseWriter, r *http.Request, message string) {
	err := fmt.Errorf("authentication error: %s", message)
	ErrorHandler(w, r, err, http.StatusUnauthorized, "Authentication required")
}

// generateRequestID creates a unique request identifier
func generateRequestID() string {
	return fmt.Sprintf("req_%d", time.Now().UnixNano())
}

// RecoveryMiddleware recovers from panics and logs them
func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("[PANIC] %s %s - %v", r.Method, r.URL.Path, err)
				
				// Print stack trace
				buf := make([]byte, 1024)
				for {
					n := runtime.Stack(buf, false)
					if n < len(buf) {
						buf = buf[:n]
						break
					}
					buf = make([]byte, 2*len(buf))
				}
				log.Printf("[PANIC] Stack trace:\n%s", buf)
				
				// Send error response
				errorResp := ErrorResponse{
					Error:     "Internal server error occurred",
					Code:      "PANIC_RECOVERY",
					Timestamp: time.Now(),
					RequestID: generateRequestID(),
				}
				
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				json.NewEncoder(w).Encode(errorResp)
			}
		}()
		
		next.ServeHTTP(w, r)
	})
}

// HealthCheck endpoint for monitoring
func HealthCheck(w http.ResponseWriter, r *http.Request) {
	log.Printf("[DEBUG] HealthCheck: Performing health check")
	
	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now(),
		"version":   "1.0.0",
	}
	
	// Check database connection
	if err := CheckDBConnection(); err != nil {
		log.Printf("[ERROR] HealthCheck: Database unhealthy: %v", err)
		health["status"] = "unhealthy"
		health["database"] = "disconnected"
		health["error"] = err.Error()
		w.WriteHeader(http.StatusServiceUnavailable)
	} else {
		health["database"] = "connected"
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}