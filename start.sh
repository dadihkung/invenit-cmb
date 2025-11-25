#!/bin/bash
# InvenIT Startup Script using systemd

echo "Starting InvenIT service..."

# Check if running as root for systemctl commands
if [ "$EUID" -eq 0 ]; then
    systemctl start inventory-system
    sleep 2
    if systemctl is-active --quiet inventory-system; then
        echo "✓ InvenIT service started successfully"
        echo "Access at: http://invenIT.simcmbonline.com"
        echo "Status: sudo systemctl status inventory-system"
    else
        echo "❌ Failed to start service"
        systemctl status inventory-system
    fi
else
    sudo systemctl start inventory-system
    sleep 2
    if sudo systemctl is-active --quiet inventory-system; then
        echo "✓ InvenIT service started successfully"
        echo "Access at: http://invenIT.simcmbonline.com"
        echo "Status: sudo systemctl status inventory-system"
    else
        echo "❌ Failed to start service"
        sudo systemctl status inventory-system
    fi
fi
