#!/bin/bash

# InvenIT System Startup Script with Debugging
# This script starts the inventory system with comprehensive error checking

set -e  # Exit on any error

echo "========================================="
echo "InvenIT System Startup with Debug Mode"
echo "========================================="

# Color codes for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if running as root
if [ "$EUID" -eq 0 ]; then
    print_warning "Running as root. Consider using a non-root user for security."
fi

# Set working directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"
print_status "Working directory: $SCRIPT_DIR"

# Check if Go is installed
if ! command -v go &> /dev/null; then
    print_error "Go is not installed or not in PATH"
    print_status "Please install Go from https://golang.org/dl/"
    exit 1
fi

GO_VERSION=$(go version | awk '{print $3}')
print_success "Go found: $GO_VERSION"

# Check if MySQL is running
if ! systemctl is-active --quiet mysql; then
    print_error "MySQL service is not running"
    print_status "Starting MySQL service..."
    if sudo systemctl start mysql; then
        print_success "MySQL service started"
    else
        print_error "Failed to start MySQL service"
        exit 1
    fi
else
    print_success "MySQL service is running"
fi

# Check database connection
print_status "Testing database connection..."
if mysql -u cmbsrv1 -p'Cmb#2020' -e "USE invenIT; SELECT 1;" &> /dev/null; then
    print_success "Database connection successful"
else
    print_error "Database connection failed"
    print_status "Please check database credentials and ensure the database exists"
    exit 1
fi

# Check if port 8080 is available
if netstat -tuln | grep -q ":8080 "; then
    print_warning "Port 8080 is already in use"
    print_status "Attempting to stop existing process..."
    pkill -f "inventory-system" || true
    sleep 2
fi

# Set environment variables for debugging
export DEBUG=true
export LOG_LEVEL=debug
export DB_HOST=localhost
export DB_PORT=3306
export DB_NAME=invenIT
export DB_USER=cmbsrv1
export DB_PASS='Cmb#2020'

print_status "Environment variables set for debugging"

# Build the application
print_status "Building application..."
if go build -o inventory-system main_new.go; then
    print_success "Application built successfully"
else
    print_error "Failed to build application"
    exit 1
fi

# Check if binary was created
if [ ! -f "./inventory-system" ]; then
    print_error "Binary file not found after build"
    exit 1
fi

# Make binary executable
chmod +x ./inventory-system
print_success "Binary made executable"

# Create logs directory if it doesn't exist
mkdir -p logs
print_status "Logs directory created/verified"

# Start the application with logging
print_status "Starting InvenIT System..."
print_status "Access URL: http://localhost:8080"
print_status "Health Check: http://localhost:8080/api/health"
print_status "Debug Logs: tail -f logs/debug.log"

echo "========================================="
echo "Starting application with debug logging..."
echo "Press Ctrl+C to stop the server"
echo "========================================="

# Start with output redirection to both console and log file
./inventory-system 2>&1 | tee logs/debug.log