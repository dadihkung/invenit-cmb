#!/bin/bash

# InvenIT Migration Deployment Script
# This script migrates the system to the new consolidated structure

set -e

echo "=== InvenIT Migration Deployment ==="
echo "Starting migration to consolidated database structure..."

# Stop the current service
echo "1. Stopping current service..."
sudo systemctl stop inventory-system.service || echo "Service not running"

# Backup current database
echo "2. Creating database backup..."
mysqldump -u cmbsrv1 -p'Cmb#2020' invenIT > backup_before_migration_$(date +%Y%m%d_%H%M%S).sql
echo "Database backup created"

# Run migration
echo "3. Running database migration..."
go run run_migration.go

# Build new application
echo "4. Building new application..."
go build -o inventory-system-new main_new.go

# Replace old binary
echo "5. Replacing application binary..."
sudo cp inventory-system-new inventory-system
sudo chown www-data:www-data inventory-system
sudo chmod +x inventory-system

# Start service
echo "6. Starting service..."
sudo systemctl start inventory-system.service
sudo systemctl enable inventory-system.service

# Check service status
echo "7. Checking service status..."
sleep 3
sudo systemctl status inventory-system.service --no-pager

echo ""
echo "=== Migration Complete ==="
echo "✅ Database migrated to new structure"
echo "✅ Assignment functionality integrated into Inventory Management"
echo "✅ Divisions management added"
echo "✅ Inventory logs system implemented"
echo "✅ Service restarted successfully"
echo ""
echo "Access the system at: http://localhost:8082"
echo "New features:"
echo "- Integrated assignment fields in inventory forms"
echo "- Division management menu"
echo "- Item history tracking"
echo "- New lifecycle status values (PLANNING, ACQUIRING, USING, MAINTAINING, DISPOSING)"