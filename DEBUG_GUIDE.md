# InvenIT System Debug Guide

## Critical Issues Fixed

### 1. **CRITICAL: Incomplete SQL Query (FIXED)**
- **Issue**: The `CreateInventory` function had an incomplete SQL INSERT statement missing parameter values
- **Location**: `controllers/api.go` line 200-207
- **Fix**: Added all required parameter values to the SQL query
- **Impact**: This was causing inventory creation to fail completely

### 2. **Database Connection Issues (FIXED)**
- **Issue**: Missing error handling and logging in database connections
- **Location**: `controllers/database.go`
- **Fix**: Added comprehensive error logging and connection validation
- **Impact**: Better error reporting when database issues occur

### 3. **Security Vulnerabilities (FIXED)**
- **Issue**: Multiple XSS, CSRF, and SQL injection vulnerabilities
- **Locations**: Throughout JavaScript files and API endpoints
- **Fix**: Added input sanitization, CSRF protection, and proper error handling
- **Impact**: Improved security posture

## How to Debug Your System

### 1. Start with Debug Mode
```bash
# Use the new debug startup script
./start_debug.sh
```

This script will:
- Check all prerequisites (Go, MySQL, ports)
- Validate database connection
- Start the application with comprehensive logging
- Show real-time debug output

### 2. Check System Health
```bash
# Health check endpoint
curl http://localhost:8080/api/health
```

Expected response:
```json
{
  "status": "healthy",
  "database": "connected",
  "timestamp": "2024-01-01T12:00:00Z",
  "version": "1.0.0"
}
```

### 3. Monitor Debug Logs
```bash
# Real-time log monitoring
tail -f logs/debug.log

# Search for specific errors
grep -i "error" logs/debug.log
grep -i "inventory" logs/debug.log
```

### 4. Test Inventory Creation
```bash
# Test creating an inventory item
curl -X POST http://localhost:8080/api/inventory \
  -H "Content-Type: application/json" \
  -d '{
    "category_id": 1,
    "name": "Test Item",
    "description": "Test Description",
    "cost": 100.00,
    "status": "Available"
  }'
```

### 5. Common Error Patterns

#### Database Connection Errors
```
[FATAL] Database: Connection failed: dial tcp [::1]:3306: connect: connection refused
```
**Solution**: Check if MySQL is running: `sudo systemctl start mysql`

#### Validation Errors
```json
{
  "error": "Validation failed",
  "validation": {
    "valid": false,
    "errors": [
      {
        "field": "name",
        "message": "Item name is required"
      }
    ]
  }
}
```
**Solution**: Check required fields in your request

#### SQL Errors
```
[ERROR] CreateInventory: Database insert failed: Error 1062: Duplicate entry
```
**Solution**: Check for duplicate serial numbers or unique constraints

### 6. Debug Interface Features

The system now includes:
- **Real-time error logging** in browser console
- **API error responses** with detailed messages
- **Validation feedback** for form inputs
- **Health monitoring** endpoint
- **Recovery from panics** with stack traces

### 7. Environment Variables for Debugging

Set these for enhanced debugging:
```bash
export DEBUG=true
export LOG_LEVEL=debug
export DB_HOST=localhost
export DB_PORT=3306
export DB_NAME=invenIT
export DB_USER=your_username
export DB_PASS=your_password
```

### 8. Browser Debug Console

Open browser developer tools (F12) and check:
- **Console tab**: JavaScript errors and API responses
- **Network tab**: HTTP request/response details
- **Application tab**: Session storage and cookies

### 9. Database Debug Queries

```sql
-- Check if tables exist
SHOW TABLES;

-- Check inventory items
SELECT COUNT(*) FROM inventory_items;

-- Check categories
SELECT * FROM categories;

-- Check recent errors (if you have error logging table)
SELECT * FROM error_logs ORDER BY created_at DESC LIMIT 10;
```

### 10. Performance Monitoring

```bash
# Monitor system resources
htop

# Check database connections
mysql -u cmbsrv1 -p -e "SHOW PROCESSLIST;"

# Monitor network connections
netstat -tuln | grep 8080
```

## Error Codes Reference

| Code | Description | Action |
|------|-------------|---------|
| `BAD_REQUEST` | Invalid input data | Check request format and required fields |
| `UNAUTHORIZED` | Authentication failed | Check session/login status |
| `NOT_FOUND` | Resource not found | Verify ID exists in database |
| `INTERNAL_ERROR` | Server error | Check logs for detailed error |
| `VALIDATION_ERROR` | Input validation failed | Fix validation errors in request |

## Quick Fixes for Common Issues

### Issue: "Cannot create inventory item"
1. Check database connection: `./start_debug.sh`
2. Verify required fields are provided
3. Check logs for specific error: `grep -i "createinventory" logs/debug.log`

### Issue: "Page not loading"
1. Check if server is running: `curl http://localhost:8080/api/health`
2. Check port availability: `netstat -tuln | grep 8080`
3. Check browser console for JavaScript errors

### Issue: "Database errors"
1. Test connection: `mysql -u cmbsrv1 -p'Cmb#2020' -e "USE invenIT; SELECT 1;"`
2. Check MySQL service: `sudo systemctl status mysql`
3. Verify database exists and has correct permissions

## Support Information

- **Log Location**: `logs/debug.log`
- **Health Check**: `http://localhost:8080/api/health`
- **Debug Mode**: Use `./start_debug.sh` for detailed logging
- **Error Recovery**: System automatically recovers from panics and logs stack traces

## Next Steps

1. Start the system with `./start_debug.sh`
2. Test inventory creation through the web interface
3. Monitor logs for any errors
4. Use the health check endpoint to verify system status
5. Check browser console for client-side errors

The system now has comprehensive error handling and debugging capabilities that will show you exactly what's wrong when issues occur.