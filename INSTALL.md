# Quick Installation Guide

## Prerequisites
- Go 1.21+ installed
- MySQL/MariaDB running
- Existing `fore_app` and `invenIT` databases

## Installation Steps

### 1. Database Setup
Run the following SQL commands in your MySQL client:

```sql
-- Connect to MySQL
mysql -u root -p

-- Run the setup script
source /var/www/invenIT.simcmbonline.com/setup_manual.sql;
```

Or manually copy and paste the contents of `setup_manual.sql` into your MySQL client.

### 2. Start the Application
```bash
cd /var/www/invenIT.simcmbonline.com
./start.sh
```

### 3. Access the System
- Open your browser
- Go to `http://localhost:8080`
- Login with existing credentials:
  - Username: `developer` or `monitoring`
  - Password: (same as in your fore_app database)

## Troubleshooting

### Database Connection Issues
If you get database connection errors:

1. **Check MySQL is running:**
   ```bash
   sudo systemctl status mysql
   ```

2. **Verify databases exist:**
   ```sql
   SHOW DATABASES;
   ```

3. **Check user permissions:**
   ```sql
   SELECT User, Host FROM mysql.user WHERE User = 'root';
   ```

### Port Already in Use
If port 8080 is already in use, edit `main.go` and change:
```go
log.Fatal(http.ListenAndServe(":8080", r))
```
to:
```go
log.Fatal(http.ListenAndServe(":8081", r))  // or any other port
```

### Go Dependencies
If you get import errors:
```bash
go mod tidy
go mod download
```

## Default Login Credentials

Based on your database dump:
- **Username:** `developer`
  - **Full Name:** Usamah Ikhwana Fadhlih
  - **Role:** admin
  - **Branch:** Pusat

- **Username:** `monitoring`
  - **Full Name:** Idris
  - **Role:** admin
  - **Branch:** Monitoring

## Features Available

✅ **Secure Login System**
- Integration with existing fore_app users
- Login attempt tracking
- Session management

✅ **Dashboard**
- Real-time statistics cards
- Interactive charts (Chart.js)
- Inventory status overview

✅ **Inventory Management**
- Add/Edit/Delete items
- Category management
- Serial number tracking
- Cost tracking

✅ **Assignment System**
- Assign items to users/branches
- Track assignment status
- Assignment history

✅ **Debug System**
- Real-time error logging
- API call monitoring
- JavaScript error tracking

✅ **Responsive Design**
- Bootstrap 5 interface
- Mobile-friendly
- Professional UI

## Next Steps

After successful installation:

1. **Add more inventory items** through the web interface
2. **Create assignments** for existing items
3. **Explore the debug log** to monitor system activity
4. **Customize the interface** by modifying CSS/JS files
5. **Set up production deployment** using nginx reverse proxy

## Production Deployment

For production use:

1. **Build the binary:**
   ```bash
   go build -o inventory-system main.go
   ```

2. **Create systemd service:**
   ```bash
   sudo cp inventory-system.service /etc/systemd/system/
   sudo systemctl enable inventory-system
   sudo systemctl start inventory-system
   ```

3. **Set up nginx reverse proxy** (see README.md for configuration)

## Support

- Check the debug log in the web interface for errors
- Review the console output when running the application
- Ensure all database tables are properly created
- Verify Go dependencies are installed correctly