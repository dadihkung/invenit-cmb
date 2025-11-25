package controllers

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"sync"
	"time"
	_ "github.com/go-sql-driver/mysql"
)

var (
	db *sql.DB
	dbMutex sync.RWMutex
	preparedStmts = make(map[string]*sql.Stmt)
	stmtMutex sync.RWMutex
)

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetDB returns the database connection for external use
func GetDB() *sql.DB {
	dbMutex.RLock()
	defer dbMutex.RUnlock()
	return db
}

// GetPreparedStmt returns a prepared statement, creating it if necessary
func GetPreparedStmt(key, query string) (*sql.Stmt, error) {
	stmtMutex.RLock()
	stmt, exists := preparedStmts[key]
	stmtMutex.RUnlock()
	
	if exists {
		return stmt, nil
	}
	
	stmtMutex.Lock()
	defer stmtMutex.Unlock()
	
	// Double-check after acquiring write lock
	if stmt, exists := preparedStmts[key]; exists {
		return stmt, nil
	}
	
	stmt, err := db.Prepare(query)
	if err != nil {
		return nil, err
	}
	
	preparedStmts[key] = stmt
	return stmt, nil
}

// CheckDBConnection verifies database connectivity
func CheckDBConnection() error {
	log.Printf("[DEBUG] Database: Checking database connection")
	dbMutex.RLock()
	defer dbMutex.RUnlock()
	
	if db == nil {
		return fmt.Errorf("database connection is nil")
	}
	
	if err := db.Ping(); err != nil {
		log.Printf("[ERROR] Database: Connection check failed: %v", err)
		return fmt.Errorf("database ping failed: %v", err)
	}
	
	log.Printf("[DEBUG] Database: Connection check successful")
	return nil
}

func init() {
	log.Printf("[DEBUG] Database: Initializing database connection")
	
	// Get database credentials from environment variables or use defaults
	dbUser := getEnvOrDefault("DB_USER", "cmbsrv1")
	dbPass := getEnvOrDefault("DB_PASS", "Cmb#2020")
	dbHost := getEnvOrDefault("DB_HOST", "localhost")
	dbPort := getEnvOrDefault("DB_PORT", "3306")
	dbName := getEnvOrDefault("DB_NAME", "invenIT")
	
	// Optimized DSN with performance settings
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true&timeout=5s&readTimeout=10s&writeTimeout=10s&charset=utf8mb4&collation=utf8mb4_unicode_ci&interpolateParams=true&multiStatements=true",
		dbUser, dbPass, dbHost, dbPort, dbName)
	
	log.Printf("[DEBUG] Database: Connecting to %s:%s/%s", dbHost, dbPort, dbName)
	
	var err error
	dbMutex.Lock()
	db, err = sql.Open("mysql", dsn)
	dbMutex.Unlock()
	
	if err != nil {
		log.Printf("[FATAL] Database: Connection failed: %v", err)
		log.Fatal("Database connection failed:", err)
	}

	// Optimized connection pool settings
	db.SetMaxOpenConns(50)  // Increased for better concurrency
	db.SetMaxIdleConns(10)  // More idle connections
	db.SetConnMaxLifetime(10 * time.Minute)  // Longer lifetime
	db.SetConnMaxIdleTime(5 * time.Minute)   // Idle timeout

	log.Printf("[DEBUG] Database: Testing connection with ping")
	if err = db.Ping(); err != nil {
		log.Printf("[FATAL] Database: Ping failed: %v", err)
		log.Fatal("Database ping failed:", err)
	}
	
	log.Printf("[INFO] Database: Successfully connected to database with optimized settings")
}