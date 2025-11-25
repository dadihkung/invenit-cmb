#!/bin/bash
# InvenIT Stop Script using systemd

echo "Stopping InvenIT service..."

# Check if running as root for systemctl commands
if [ "$EUID" -eq 0 ]; then
    systemctl stop inventory-system
    if systemctl is-active --quiet inventory-system; then
        echo "❌ Failed to stop service"
        systemctl status inventory-system
    else
        echo "✓ InvenIT service stopped successfully"
    fi
else
    sudo systemctl stop inventory-system
    if sudo systemctl is-active --quiet inventory-system; then
        echo "❌ Failed to stop service"
        sudo systemctl status inventory-system
    else
        echo "✓ InvenIT service stopped successfully"
    fi
fi
