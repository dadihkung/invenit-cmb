#!/bin/bash

# Performance monitoring script for optimized InvenIT application
echo "=== InvenIT Performance Monitor ==="
echo "Timestamp: $(date)"
echo ""

# Application status
echo "🔍 Application Status:"
if ps aux | grep inventory-system-final | grep -v grep > /dev/null; then
    PID=$(ps aux | grep inventory-system-final | grep -v grep | awk '{print $2}')
    echo "✅ Status: Running (PID: $PID)"
    
    # Memory and CPU usage
    MEMORY=$(ps -o pid,ppid,cmd,%mem,%cpu --sort=-%mem -C inventory-system-final | tail -1 | awk '{print $4"%"}')
    CPU=$(ps -o pid,ppid,cmd,%mem,%cpu --sort=-%mem -C inventory-system-final | tail -1 | awk '{print $5"%"}')
    echo "📊 Memory Usage: $MEMORY"
    echo "⚡ CPU Usage: $CPU"
else
    echo "❌ Status: Not Running"
    exit 1
fi

echo ""

# Port status
echo "🌐 Network Status:"
if netstat -tlnp | grep :8082 > /dev/null; then
    echo "✅ Port 8082: Listening"
else
    echo "❌ Port 8082: Not listening"
fi

echo ""

# Health check
echo "🏥 Health Check:"
HEALTH_RESPONSE=$(curl -s -w "%{http_code}:%{time_total}" http://localhost:8082/api/health)
HTTP_CODE=$(echo $HEALTH_RESPONSE | cut -d':' -f1 | tail -c 4)
RESPONSE_TIME=$(echo $HEALTH_RESPONSE | cut -d':' -f2)

if [ "$HTTP_CODE" = "200" ]; then
    echo "✅ Health: OK (${RESPONSE_TIME}s)"
else
    echo "❌ Health: Failed (HTTP $HTTP_CODE)"
fi

echo ""

# Performance tests
echo "⚡ Performance Tests:"

# Stats endpoint
STATS_TIME=$(curl -w "%{time_total}" -s -o /dev/null "http://localhost:8082/api/stats" 2>/dev/null)
echo "📈 Stats API: ${STATS_TIME}s"

# Inventory endpoint
INVENTORY_TIME=$(curl -w "%{time_total}" -s -o /dev/null "http://localhost:8082/api/inventory?limit=10" 2>/dev/null)
echo "📦 Inventory API: ${INVENTORY_TIME}s"

# Database stats
STATS_DATA=$(curl -s "http://localhost:8082/api/stats" 2>/dev/null)
if [ $? -eq 0 ]; then
    TOTAL_ITEMS=$(echo $STATS_DATA | jq -r '.total_items // "N/A"' 2>/dev/null)
    USING_ITEMS=$(echo $STATS_DATA | jq -r '.using_items // "N/A"' 2>/dev/null)
    echo "🗄️  Total Items: $TOTAL_ITEMS"
    echo "🔧 Items in Use: $USING_ITEMS"
fi

echo ""

# Recent logs
echo "📝 Recent Activity (last 5 lines):"
if [ -f "app_optimized.log" ]; then
    tail -5 app_optimized.log | sed 's/^/   /'
else
    echo "   No log file found"
fi

echo ""

# System resources
echo "💻 System Resources:"
echo "🧠 Memory: $(free -h | awk 'NR==2{printf "%.1f%% used", $3*100/$2}')"
echo "💾 Disk: $(df -h . | awk 'NR==2{printf "%s used", $5}')"
echo "⚙️  Load: $(uptime | awk -F'load average:' '{print $2}' | xargs)"

echo ""
echo "=== End Monitor ==="