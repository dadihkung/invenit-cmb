// Enhanced inventory functions with debug logging
function debugUpdateInventory(id, formData) {
    debugLog(`🔧 Starting update for inventory ID: ${id}`, 'info');
    debugLog(`📝 Form data: ${JSON.stringify(formData, null, 2)}`, 'info');
    
    return fetch(`/api/inventory/${id}`, {
        method: 'PUT',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify(formData)
    })
    .then(response => {
        debugLog(`📡 Response status: ${response.status}`, response.ok ? 'success' : 'error');
        return response.json();
    })
    .then(data => {
        if (data.message) {
            debugSuccess(`✅ Update successful: ${data.message}`);
        } else if (data.error) {
            debugError(`❌ Update failed: ${data.error}`);
        }
        return data;
    })
    .catch(error => {
        debugError(`💥 Network error: ${error.message}`);
        throw error;
    });
}

// Enhanced form submission with debug
function debugSubmitForm(formId, itemId) {
    debugLog(`📋 Submitting form: ${formId} for item: ${itemId}`, 'info');
    
    const form = document.getElementById(formId);
    if (!form) {
        debugError(`❌ Form not found: ${formId}`);
        return;
    }
    
    const formData = new FormData(form);
    const jsonData = {};
    
    // Convert FormData to JSON with debug logging
    for (let [key, value] of formData.entries()) {
        jsonData[key] = value;
        debugLog(`🔑 ${key}: ${value}`, 'info');
    }
    
    // Add ID to data
    jsonData.id = itemId;
    
    debugLog(`📤 Sending data to server...`, 'info');
    
    return debugUpdateInventory(itemId, jsonData)
        .then(result => {
            debugSuccess(`🎉 Form submission completed`);
            return result;
        })
        .catch(error => {
            debugError(`💀 Form submission failed: ${error.message}`);
            throw error;
        });
}

// Debug function to test specific inventory ID
function debugTestInventoryId(id) {
    debugLog(`🧪 Testing inventory ID: ${id}`, 'info');
    
    // First, get the item
    fetch(`/api/inventory/${id}`)
        .then(response => {
            debugLog(`📥 GET response: ${response.status}`, response.ok ? 'success' : 'error');
            return response.json();
        })
        .then(item => {
            debugLog(`📦 Item data: ${JSON.stringify(item, null, 2)}`, 'info');
            
            // Try to update it
            const testData = {
                ...item,
                name: `DEBUG TEST - ${new Date().toLocaleTimeString()}`,
                description: 'Debug test update'
            };
            
            return debugUpdateInventory(id, testData);
        })
        .then(result => {
            debugSuccess(`✅ Test completed for ID ${id}`);
        })
        .catch(error => {
            debugError(`❌ Test failed for ID ${id}: ${error.message}`);
        });
}

// Add debug buttons to interface
function addDebugButtons() {
    const debugButtons = document.createElement('div');
    debugButtons.innerHTML = `
        <div style="position: fixed; top: 10px; right: 10px; z-index: 9998; background: #333; padding: 10px; border-radius: 5px;">
            <button onclick="debugTestInventoryId(76)" style="margin: 2px; padding: 5px; background: #007bff; color: white; border: none; cursor: pointer;">Test ID 76</button>
            <button onclick="debugTestInventoryId(100)" style="margin: 2px; padding: 5px; background: #28a745; color: white; border: none; cursor: pointer;">Test ID 100</button>
            <button onclick="debugTestInventoryId(149)" style="margin: 2px; padding: 5px; background: #ffc107; color: black; border: none; cursor: pointer;">Test ID 149</button>
            <button onclick="debugInterface.clear()" style="margin: 2px; padding: 5px; background: #dc3545; color: white; border: none; cursor: pointer;">Clear Debug</button>
        </div>
    `;
    document.body.appendChild(debugButtons);
}

// Initialize debug buttons when page loads
document.addEventListener('DOMContentLoaded', function() {
    addDebugButtons();
    debugLog('🎯 Inventory debug functions loaded', 'success');
});