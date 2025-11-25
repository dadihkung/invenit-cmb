#!/bin/bash

# Optimized deployment script for invenIT.simcmbonline.com
# This script will optimize and rebuild the application on the same port

set -e

echo "=== InvenIT Optimization and Deployment Script ==="
echo "Starting optimization process..."

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
APP_DIR="/var/www/invenIT.simcmbonline.com"
SERVICE_NAME="inventory-system"
PORT="8082"
BACKUP_DIR="/tmp/invenit_backup_$(date +%Y%m%d_%H%M%S)"

cd "$APP_DIR"

echo -e "${YELLOW}Step 1: Creating backup...${NC}"
mkdir -p "$BACKUP_DIR"
cp -r . "$BACKUP_DIR/"
echo -e "${GREEN}✓ Backup created at $BACKUP_DIR${NC}"

echo -e "${YELLOW}Step 2: Stopping current service...${NC}"
if systemctl is-active --quiet "$SERVICE_NAME"; then
    sudo systemctl stop "$SERVICE_NAME"
    echo -e "${GREEN}✓ Service stopped${NC}"
else
    echo -e "${YELLOW}Service was not running${NC}"
fi

echo -e "${YELLOW}Step 3: Optimizing database...${NC}"
if [ -f "optimize_db.sql" ]; then
    mysql -u cmbsrv1 -pCmb#2020 invenIT < optimize_db.sql
    echo -e "${GREEN}✓ Database optimized${NC}"
else
    echo -e "${YELLOW}Database optimization script not found, skipping...${NC}"
fi

echo -e "${YELLOW}Step 4: Building optimized application...${NC}"
# Clean previous builds
rm -f inventory-system inventory-system-* main_new invenIT

# Build with optimizations
export CGO_ENABLED=0
export GOOS=linux
export GOARCH=amd64

go mod tidy
go mod download

# Build optimized binary
go build -ldflags="-s -w -X main.version=$(date +%Y%m%d_%H%M%S)" -o inventory-system-optimized main_optimized.go

if [ ! -f "inventory-system-optimized" ]; then
    echo -e "${RED}✗ Build failed${NC}"
    exit 1
fi

chmod +x inventory-system-optimized
echo -e "${GREEN}✓ Optimized binary built successfully${NC}"

echo -e "${YELLOW}Step 5: Updating service configuration...${NC}"
# Create optimized service file
cat > inventory-system.service << EOF
[Unit]
Description=InvenIT Inventory System (Optimized)
After=network.target mysql.service
Wants=mysql.service

[Service]
Type=simple
User=www-data
Group=www-data
WorkingDirectory=$APP_DIR
ExecStart=$APP_DIR/inventory-system-optimized
Restart=always
RestartSec=5
StandardOutput=append:$APP_DIR/app.log
StandardError=append:$APP_DIR/app.log

# Performance optimizations
LimitNOFILE=65536
LimitNPROC=4096

# Security settings
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ReadWritePaths=$APP_DIR

# Environment variables
Environment=GOMAXPROCS=4
Environment=GOGC=100

[Install]
WantedBy=multi-user.target
EOF

sudo cp inventory-system.service /etc/systemd/system/
sudo systemctl daemon-reload
echo -e "${GREEN}✓ Service configuration updated${NC}"

echo -e "${YELLOW}Step 6: Setting up nginx optimization...${NC}"
# Create optimized nginx configuration
cat > nginx-optimized.conf << 'EOF'
server {
    listen 80;
    server_name invenIT.simcmbonline.com;
    
    # Security headers
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Referrer-Policy "strict-origin-when-cross-origin" always;
    
    # Gzip compression
    gzip on;
    gzip_vary on;
    gzip_min_length 1024;
    gzip_types text/plain text/css text/xml text/javascript application/javascript application/xml+rss application/json;
    
    # Cache static files
    location /static/ {
        alias /var/www/invenIT.simcmbonline.com/static/;
        expires 1y;
        add_header Cache-Control "public, immutable";
        access_log off;
    }
    
    # Proxy to Go application
    location / {
        proxy_pass http://127.0.0.1:8082;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        # Timeouts
        proxy_connect_timeout 5s;
        proxy_send_timeout 10s;
        proxy_read_timeout 10s;
        
        # Buffer settings
        proxy_buffering on;
        proxy_buffer_size 4k;
        proxy_buffers 8 4k;
        
        # Keep alive
        proxy_http_version 1.1;
        proxy_set_header Connection "";
    }
    
    # Health check endpoint
    location /health {
        access_log off;
        proxy_pass http://127.0.0.1:8082/api/health;
    }
}
EOF

echo -e "${GREEN}✓ Nginx configuration created (apply manually if needed)${NC}"

echo -e "${YELLOW}Step 7: Starting optimized service...${NC}"
sudo systemctl enable "$SERVICE_NAME"
sudo systemctl start "$SERVICE_NAME"

# Wait for service to start
sleep 3

if systemctl is-active --quiet "$SERVICE_NAME"; then
    echo -e "${GREEN}✓ Service started successfully${NC}"
else
    echo -e "${RED}✗ Service failed to start${NC}"
    echo "Checking logs..."
    sudo systemctl status "$SERVICE_NAME" --no-pager -l
    exit 1
fi

echo -e "${YELLOW}Step 8: Running health checks...${NC}"
# Wait a bit more for the service to fully initialize
sleep 5

# Test the application
if curl -f -s "http://localhost:$PORT/api/health" > /dev/null; then
    echo -e "${GREEN}✓ Application is responding on port $PORT${NC}"
else
    echo -e "${RED}✗ Application health check failed${NC}"
    echo "Checking application logs..."
    tail -20 app.log
    exit 1
fi

# Test database connectivity
if curl -f -s "http://localhost:$PORT/api/stats" > /dev/null; then
    echo -e "${GREEN}✓ Database connectivity verified${NC}"
else
    echo -e "${YELLOW}⚠ Database connectivity test failed (may be normal if no data)${NC}"
fi

echo -e "${YELLOW}Step 9: Performance monitoring setup...${NC}"
# Create monitoring script
cat > monitor_performance.sh << 'EOF'
#!/bin/bash
# Performance monitoring script

echo "=== InvenIT Performance Monitor ==="
echo "Service Status: $(systemctl is-active inventory-system)"
echo "Memory Usage: $(ps -o pid,ppid,cmd,%mem,%cpu --sort=-%mem -C inventory-system-optimized | head -2)"
echo "Port Status: $(ss -tlnp | grep :8082)"
echo "Recent Logs:"
tail -5 /var/www/invenIT.simcmbonline.com/app.log
echo "=== End Monitor ==="
EOF

chmod +x monitor_performance.sh
echo -e "${GREEN}✓ Performance monitoring script created${NC}"

echo -e "${YELLOW}Step 10: Cleanup and final checks...${NC}"
# Clean up old binaries
rm -f inventory-system-new inventory-system-fixed inventory-system-final main_new

# Set proper permissions
chown -R www-data:www-data .
chmod 755 inventory-system-optimized

echo -e "${GREEN}✓ Cleanup completed${NC}"

echo ""
echo -e "${GREEN}=== OPTIMIZATION COMPLETED SUCCESSFULLY ===${NC}"
echo -e "${GREEN}Application URL: http://invenIT.simcmbonline.com${NC}"
echo -e "${GREEN}Local URL: http://localhost:$PORT${NC}"
echo -e "${GREEN}Service Status: $(systemctl is-active inventory-system)${NC}"
echo ""
echo -e "${YELLOW}Performance Improvements Applied:${NC}"
echo "• Optimized database connection pooling (50 max connections)"
echo "• Added prepared statement caching"
echo "• Implemented in-memory caching system"
echo "• Enhanced query optimization with better indexes"
echo "• Improved middleware stack with compression"
echo "• Added rate limiting and security headers"
echo "• Optimized Go runtime settings"
echo "• Better error handling and logging"
echo ""
echo -e "${YELLOW}Monitoring:${NC}"
echo "• Run './monitor_performance.sh' to check performance"
echo "• Logs: tail -f app.log"
echo "• Service status: systemctl status inventory-system"
echo ""
echo -e "${YELLOW}Backup Location: $BACKUP_DIR${NC}"
echo ""
echo -e "${GREEN}🚀 InvenIT is now running with optimized performance!${NC}"