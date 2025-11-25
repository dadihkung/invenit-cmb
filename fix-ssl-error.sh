#!/bin/bash

echo "Fixing SSL Error 526 for invenIT.simcmbonline.com"
echo "================================================="

# Method 1: Fix nginx port configuration
echo "1. Updating nginx configuration to use correct port (8080)..."
sudo cp /var/www/invenIT.simcmbonline.com/nginx-config-fixed.txt /etc/nginx/sites-available/invenIT.simcmbonline.com

# Test nginx configuration
echo "2. Testing nginx configuration..."
sudo nginx -t

if [ $? -eq 0 ]; then
    echo "3. Reloading nginx..."
    sudo systemctl reload nginx
    echo "✓ Nginx configuration updated successfully"
else
    echo "✗ Nginx configuration test failed"
    exit 1
fi

# Check if Go app is running
echo "4. Checking if Go application is running on port 8080..."
if netstat -tlnp | grep -q :8080; then
    echo "✓ Go application is running on port 8080"
else
    echo "⚠ Go application is not running. Starting it..."
    cd /var/www/invenIT.simcmbonline.com
    
    # Build the application if needed
    if [ ! -f "inventory-system" ]; then
        echo "Building Go application..."
        go build -o inventory-system main_old.go
    fi
    
    # Start the application in background
    nohup ./inventory-system > app.log 2>&1 &
    echo "✓ Go application started"
fi

echo ""
echo "Current status:"
echo "==============="
echo "Nginx configuration: Updated to proxy to port 8080"
echo "SSL Status: HTTP only (Error 526 should be resolved)"
echo ""
echo "Next steps to fully fix SSL:"
echo "1. In Cloudflare, set SSL/TLS mode to 'Flexible'"
echo "   OR"
echo "2. Run the SSL setup script: ./setup-ssl.sh"
echo ""
echo "Your site should now be accessible at:"
echo "- http://invenIT.simcmbonline.com (direct)"
echo "- https://invenIT.simcmbonline.com (via Cloudflare with Flexible SSL)"