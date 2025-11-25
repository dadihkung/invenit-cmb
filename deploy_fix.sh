#!/bin/bash

echo "🚀 Deploying InvenIT Inventory System Fix"
echo "=========================================="

# Build the fixed version
echo "Building fixed application..."
go build -o inventory-system-fixed main_new.go

if [ $? -eq 0 ]; then
    echo "✅ Build successful"
    
    # Test the fix first
    echo "🧪 Testing the fix..."
    ./inventory-system-fixed > test_deploy.log 2>&1 &
    DEPLOY_PID=$!
    sleep 3
    
    # Test inventory creation
    RESPONSE=$(curl -s -X POST http://localhost:8082/api/inventory \
        -H "Content-Type: application/json" \
        -d '{"category_id":1,"name":"Deploy Test","description":"Testing deployment","cost":1}')
    
    kill $DEPLOY_PID 2>/dev/null
    
    if echo "$RESPONSE" | grep -q '"id"'; then
        echo "✅ Fix verified - inventory creation working"
        
        # Replace the current application
        echo "📦 Deploying to production..."
        cp inventory-system-fixed inventory-system
        
        echo ""
        echo "🎉 DEPLOYMENT COMPLETE!"
        echo "========================"
        echo "✅ Fixed incomplete SQL query in CreateInventory"
        echo "✅ Fixed asset_tag unique constraint issue"
        echo "✅ Added default status 'Available'"
        echo "✅ Enhanced error handling and logging"
        echo ""
        echo "Your inventory creation issue is now RESOLVED!"
        echo ""
        echo "To restart the service:"
        echo "sudo systemctl restart inventory-system"
        echo ""
        echo "Or start manually:"
        echo "./inventory-system"
        
    else
        echo "❌ Fix test failed - not deploying"
        echo "Response: $RESPONSE"
        exit 1
    fi
    
else
    echo "❌ Build failed"
    exit 1
fi