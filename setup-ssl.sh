#!/bin/bash

echo "Setting up SSL certificate for invenIT.simcmbonline.com"
echo "======================================================"

# Install certbot if not already installed
if ! command -v certbot &> /dev/null; then
    echo "Installing certbot..."
    sudo apt update
    sudo apt install -y certbot python3-certbot-nginx
fi

# Stop nginx temporarily
echo "Stopping nginx..."
sudo systemctl stop nginx

# Obtain SSL certificate
echo "Obtaining SSL certificate..."
sudo certbot certonly --standalone -d invenIT.simcmbonline.com

# Update nginx configuration
echo "Updating nginx configuration..."
sudo cp /var/www/invenIT.simcmbonline.com/nginx-ssl-config.txt /etc/nginx/sites-available/invenIT.simcmbonline.com

# Enable the site if not already enabled
sudo ln -sf /etc/nginx/sites-available/invenIT.simcmbonline.com /etc/nginx/sites-enabled/

# Test nginx configuration
echo "Testing nginx configuration..."
sudo nginx -t

if [ $? -eq 0 ]; then
    echo "Starting nginx..."
    sudo systemctl start nginx
    sudo systemctl reload nginx
    echo "SSL setup complete!"
    echo ""
    echo "Your site should now be accessible at https://invenIT.simcmbonline.com"
else
    echo "Nginx configuration test failed. Please check the configuration."
    exit 1
fi

# Setup auto-renewal
echo "Setting up SSL certificate auto-renewal..."
sudo systemctl enable certbot.timer
sudo systemctl start certbot.timer

echo ""
echo "Setup complete! Your SSL certificate will auto-renew."
echo "Make sure your Go application is running on port 8080"
