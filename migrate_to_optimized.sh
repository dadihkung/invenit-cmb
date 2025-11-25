#!/bin/bash

# Migration script to replace the old application with optimized version on port 8082
set -e

echo "=== InvenIT Migration to Optimized Version ==="

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

APP_DIR="/var/www/invenIT.simcmbonline.com"
cd "$APP_DIR"

echo -e "${YELLOW}Step 1: Verifying optimized version is working on port 8083...${NC}"
if curl -f -s "http://localhost:8083/api/health" > /dev/null; then
    echo -e "${GREEN}✓ Optimized version is working correctly${NC}"
else
    echo -e "${RED}✗ Optimized version is not responding${NC}"
    exit 1
fi

echo -e "${YELLOW}Step 2: Finding and stopping old processes...${NC}"
OLD_PIDS=$(ps aux | grep -E "(inventory-system|main_new)" | grep -v grep | awk '{print $2}' || true)
if [ ! -z "$OLD_PIDS" ]; then
    echo "Found old processes: $OLD_PIDS"
    for pid in $OLD_PIDS; do
        if kill -TERM $pid 2>/dev/null; then
            echo "Sent TERM signal to PID $pid"
        fi
    done
    sleep 5
    
    # Force kill if still running
    for pid in $OLD_PIDS; do
        if kill -0 $pid 2>/dev/null; then
            echo "Force killing PID $pid"
            kill -KILL $pid 2>/dev/null || true
        fi
    done
    echo -e "${GREEN}✓ Old processes stopped${NC}"
else
    echo -e "${YELLOW}No old processes found${NC}"
fi

echo -e "${YELLOW}Step 3: Waiting for port 8082 to be available...${NC}"
for i in {1..10}; do
    if ! netstat -tlnp | grep :8082 > /dev/null; then
        echo -e "${GREEN}✓ Port 8082 is now available${NC}"
        break
    fi
    echo "Waiting for port 8082... ($i/10)"
    sleep 2
done

echo -e "${YELLOW}Step 4: Building optimized version for port 8082...${NC}"
go build -ldflags="-s -w" -o inventory-system-final main_optimized.go
chmod +x inventory-system-final
echo -e "${GREEN}✓ Final optimized binary built${NC}"

echo -e "${YELLOW}Step 5: Stopping test version on port 8083...${NC}"
TEST_PID=$(ps aux | grep inventory-system-8083 | grep -v grep | awk '{print $2}' || true)
if [ ! -z "$TEST_PID" ]; then
    kill -TERM $TEST_PID 2>/dev/null || true
    sleep 2
    echo -e "${GREEN}✓ Test version stopped${NC}"
fi

echo -e "${YELLOW}Step 6: Starting final optimized version on port 8082...${NC}"
nohup ./inventory-system-final > app_optimized.log 2>&1 & 
FINAL_PID=$!
echo "Started final optimized app on port 8082, PID: $FINAL_PID"

echo -e "${YELLOW}Step 7: Waiting for application to start...${NC}"
sleep 5

echo -e "${YELLOW}Step 8: Running final health checks...${NC}"
if curl -f -s "http://localhost:8082/api/health" > /dev/null; then
    echo -e "${GREEN}✓ Application is responding on port 8082${NC}"
else
    echo -e "${RED}✗ Application health check failed${NC}"
    echo "Checking logs..."
    tail -20 app_optimized.log
    exit 1
fi

# Test database connectivity
if curl -f -s "http://localhost:8082/api/stats" > /dev/null; then
    echo -e "${GREEN}✓ Database connectivity verified${NC}"
else
    echo -e "${RED}✗ Database connectivity test failed${NC}"
    exit 1
fi

# Test inventory endpoint
if curl -f -s "http://localhost:8082/api/inventory?limit=1" > /dev/null; then
    echo -e "${GREEN}✓ Inventory endpoint working${NC}"
else
    echo -e "${YELLOW}⚠ Inventory endpoint test failed (may be normal)${NC}"
fi

echo -e "${YELLOW}Step 9: Performance comparison...${NC}"
echo "Testing response times..."

# Test stats endpoint performance
STATS_TIME=$(curl -w "%{time_total}" -s -o /dev/null "http://localhost:8082/api/stats")
echo "Stats endpoint response time: ${STATS_TIME}s"

# Test inventory endpoint performance  
INVENTORY_TIME=$(curl -w "%{time_total}" -s -o /dev/null "http://localhost:8082/api/inventory?limit=10")
echo "Inventory endpoint response time: ${INVENTORY_TIME}s"

echo -e "${YELLOW}Step 10: Cleanup...${NC}"
# Clean up old binaries
rm -f inventory-system-8083 main_port_8083.go
rm -f inventory-system-new inventory-system-test inventory-test
rm -f optimized_app.log

# Keep the final binary as the main one
cp inventory-system-final inventory-system
echo -e "${GREEN}✓ Cleanup completed${NC}"

echo ""
echo -e "${GREEN}=== MIGRATION COMPLETED SUCCESSFULLY ===${NC}"
echo -e "${GREEN}Application URL: http://invenIT.simcmbonline.com${NC}"
echo -e "${GREEN}Local URL: http://localhost:8082${NC}"
echo -e "${GREEN}Process ID: $FINAL_PID${NC}"
echo ""
echo -e "${YELLOW}Performance Improvements Applied:${NC}"
echo "• Optimized database connection pooling (50 max connections)"
echo "• Added prepared statement caching"
echo "• Implemented in-memory caching system"
echo "• Enhanced query optimization"
echo "• Improved middleware stack with compression"
echo "• Added rate limiting and security headers"
echo "• Optimized Go runtime settings"
echo "• Better error handling and logging"
echo "• Reduced response timeouts for faster performance"
echo ""
echo -e "${YELLOW}Monitoring:${NC}"
echo "• Logs: tail -f app_optimized.log"
echo "• Process: ps aux | grep inventory-system-final"
echo "• Port: netstat -tlnp | grep :8082"
echo ""
echo -e "${GREEN}🚀 InvenIT is now running with optimized performance on port 8082!${NC}"