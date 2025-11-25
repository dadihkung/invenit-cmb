#!/bin/bash

echo "Setting up InvenIT as a systemd service..."
echo "==========================================="

# Check if running as root
if [ "$EUID" -ne 0 ]; then
    echo "Please run this script with sudo privileges:"
    echo "sudo ./setup-service.sh"
    exit 1
fi

# Build the application
echo "1. Building the Go application..."
cd /var/www/invenIT.simcmbonline.com
go build -o inventory-system main_new.go

if [ $? -ne 0 ]; then
    echo "❌ Failed to build the application"
    exit 1
fi

echo "✓ Application built successfully"

# Stop any existing service
echo "2. Stopping any existing InvenIT service..."
systemctl stop inventory-system 2>/dev/null
systemctl stop invenIT 2>/dev/null

# Kill any running processes
pkill -f "inventory-system" 2>/dev/null
pkill -f "invenIT" 2>/dev/null

# Copy service file
echo "3. Installing systemd service..."
cp /var/www/invenIT.simcmbonline.com/inventory-system.service /etc/systemd/system/

# Set proper permissions
chown www-data:www-data /var/www/invenIT.simcmbonline.com/inventory-system
chmod +x /var/www/invenIT.simcmbonline.com/inventory-system

# Reload systemd
systemctl daemon-reload

# Enable and start the service
echo "4. Enabling and starting the service..."
systemctl enable inventory-system

if systemctl start inventory-system; then
    echo "✓ Service started successfully"
else
    echo "❌ Failed to start service"
    echo "Checking service status..."
    systemctl status inventory-system
    exit 1
fi

# Check service status
echo "5. Checking service status..."
sleep 2
if systemctl is-active --quiet inventory-system; then
    echo "✓ InvenIT service is running"
    echo ""
    echo "Service Information:"
    echo "==================="
    echo "Service Name: inventory-system"
    echo "Status: $(systemctl is-active inventory-system)"
    echo "Port: 8080"
    echo "Logs: journalctl -u inventory-system -f"
    echo ""
    echo "Management Commands:"
    echo "===================="
    echo "Start:   sudo systemctl start inventory-system"
    echo "Stop:    sudo systemctl stop inventory-system"
    echo "Restart: sudo systemctl restart inventory-system"
    echo "Status:  sudo systemctl status inventory-system"
    echo "Logs:    sudo journalctl -u inventory-system -f"
    echo ""
    echo "The application will now start automatically on server boot!"
else
    echo "❌ Service failed to start"
    systemctl status inventory-system
fi
