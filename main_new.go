package main

import (
	"context"
	"inventory-system/controllers"
	"inventory-system/routes"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// CORS middleware with security improvements
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// More restrictive CORS for production
		origin := r.Header.Get("Origin")
		allowedOrigins := []string{
			"http://localhost:8080",
			"https://drc.simcmbonline.com",
			"https://invenIT.simcmbonline.com",
		}
		
		for _, allowedOrigin := range allowedOrigins {
			if origin == allowedOrigin {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				break
			}
		}
		
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, X-CSRF-Token")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	log.Printf("[INFO] Main: Starting InvenIT Inventory System")
	
	// Check database connection before starting server
	if err := controllers.CheckDBConnection(); err != nil {
		log.Fatalf("[FATAL] Main: Database connection failed: %v", err)
	}
	log.Printf("[INFO] Main: Database connection verified")
	
	r := routes.SetupRoutes()

	// Add CORS middleware
	handler := corsMiddleware(r)

	// Create server with timeouts
	srv := &http.Server{
		Addr:         ":8087",
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("[INFO] Main: InvenIT Server starting on :8087")
		log.Printf("[INFO] Main: Access at: http://localhost:8087")
		log.Printf("[INFO] Main: ERP Integration: https://drc.simcmbonline.com/erp/")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[FATAL] Main: Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Printf("[INFO] Main: Shutting down server...")

	// Give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("[ERROR] Main: Server forced to shutdown: %v", err)
	} else {
		log.Printf("[INFO] Main: Server gracefully stopped")
	}
}
