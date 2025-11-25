#!/bin/bash

echo "Updating InvenIT application with fixes..."

# Build the new version
go build -o inventory-system-fixed main_new.go

if [ $? -eq 0 ]; then
    echo "Build successful"
    
    # Copy the fixed version over the current one
    cp inventory-system-fixed inventory-system
    
    echo "Application updated successfully"
    echo "The fixed version is now ready"
    echo "Key fixes applied:"
    echo "- Fixed incomplete SQL query in CreateInventory"
    echo "- Added default status 'Available'"
    echo "- Added unique asset tag generation"
    echo "- Added comprehensive error handling and logging"
    
    # Test the API
    echo ""
    echo "Testing API..."
    timeout 5s ./inventory-system > /dev/null 2>&1 &
    sleep 2
    
    RESPONSE=$(curl -s -X POST http://localhost:8080/api/inventory -H "Content-Type: application/json" -d '{"category_id":1,"name":"Test Fix","description":"Testing fix","cost":50}' 2>/dev/null)
    
    pkill -f inventory-system 2>/dev/null
    
    if echo "$RESPONSE" | grep -q '"id"'; then
        echo "✅ API test successful - inventory creation working"
    else
        echo "❌ API test failed - check logs"
    fi
    
else
    echo "Build failed"
    exit 1
fi