# InvenIT - Professional Inventory Management System

A complete inventory management system built with Go and Bootstrap 5, featuring secure authentication, real-time dashboard, and comprehensive asset tracking.

## Features

- **Secure Authentication**: Integration with existing user database and login attempt tracking
- **Real-time Dashboard**: Interactive charts and statistics cards showing inventory status
- **Inventory Management**: Complete CRUD operations for inventory items
- **Assignment Tracking**: Track item assignments across different branches
- **Debug System**: Built-in debug logging system for error tracking
- **Responsive Design**: Modern Bootstrap 5 interface that works on all devices
- **Professional UI**: Clean, modern interface with intuitive navigation

## Prerequisites

- Go 1.21 or higher
- MySQL/MariaDB database
- Existing `fore_app` and `invenIT` databases

## Installation

1. **Clone or download the project files to `/var/www/invenIT.simcmbonline.com/`**

2. **Install Go dependencies:**
   ```bash
   cd /var/www/invenIT.simcmbonline.com
   go mod tidy
   ```

3. **Set up the database:**
   ```bash
   mysql -u root -p < setup.sql
   ```

4. **Configure database connection in `main.go` if needed:**
   ```go
   db, err = sql.Open("mysql", "username:password@tcp(localhost:3306)/invenIT?parseTime=true")
   ```

5. **Run the application:**
   ```bash
   go run main.go
   ```

6. **Access the system:**
   - Open your browser and go to `http://localhost:8080`
   - Login with existing credentials from the `fore_app.users` table
   - Default users: `developer` or `monitoring`

## Project Structure

```
invenIT.simcmbonline.com/
├── main.go              # Main application file
├── go.mod               # Go module dependencies
├── setup.sql            # Database setup script
├── templates/           # HTML templates
│   ├── login.html       # Login page
│   └── dashboard.html   # Main dashboard
├── static/              # Static assets
│   ├── css/
│   │   └── style.css    # Custom styles
│   └── js/
│       └── app.js       # JavaScript application logic
└── README.md           # This file
```

## API Endpoints

- `GET /` - Login page
- `POST /login` - Authentication
- `GET /logout` - Logout
- `GET /dashboard` - Main dashboard
- `GET /api/stats` - Dashboard statistics
- `GET /api/branches` - List branches
- `GET /api/categories` - List categories
- `GET /api/inventory` - List inventory items
- `POST /api/inventory` - Create inventory item
- `PUT /api/inventory/{id}` - Update inventory item
- `DELETE /api/inventory/{id}` - Delete inventory item
- `GET /api/assignments` - List assignments
- `POST /api/assignments` - Create assignment
- `PUT /api/assignments/{id}` - Update assignment

## Database Schema

The system uses two databases:
- `fore_app`: User authentication and login tracking
- `invenIT`: Inventory management data

Key tables:
- `users`: User accounts and roles
- `branches`: Company branches/locations
- `categories`: Item categories (hardware/software)
- `inventory_items`: Main inventory items
- `inventory_assignments`: Item assignments to users/branches
- `login_attempts`: Security logging

## Security Features

- Password hashing with bcrypt
- Session management
- Login attempt tracking
- IP address logging
- Role-based access control
- CSRF protection via sessions

## Debug System

The application includes a comprehensive debug logging system:
- Real-time error tracking
- API call monitoring
- User action logging
- JavaScript error capture
- Network error handling

Access the debug log through the user menu in the dashboard.

## Customization

### Adding New Features
1. Add new routes in `main.go`
2. Create corresponding API handlers
3. Update the frontend JavaScript in `app.js`
4. Add new UI components to `dashboard.html`

### Styling
- Modify `static/css/style.css` for custom styles
- Bootstrap 5 classes are available throughout
- Chart.js for data visualization

### Database
- Add new tables/columns as needed
- Update the Go structs accordingly
- Modify API handlers for new data

## Production Deployment

1. **Build the application:**
   ```bash
   go build -o inventory-system main.go
   ```

2. **Set up reverse proxy (nginx example):**
   ```nginx
   server {
       listen 80;
       server_name invenIT.simcmbonline.com;
       
       location / {
           proxy_pass http://localhost:8080;
           proxy_set_header Host $host;
           proxy_set_header X-Real-IP $remote_addr;
       }
   }
   ```

3. **Set up systemd service:**
   ```ini
   [Unit]
   Description=InvenIT Inventory System
   After=network.target
   
   [Service]
   Type=simple
   User=www-data
   WorkingDirectory=/var/www/invenIT.simcmbonline.com
   ExecStart=/var/www/invenIT.simcmbonline.com/inventory-system
   Restart=always
   
   [Install]
   WantedBy=multi-user.target
   ```

## Troubleshooting

1. **Database Connection Issues:**
   - Check MySQL service is running
   - Verify database credentials
   - Ensure databases exist and are accessible

2. **Permission Issues:**
   - Check file permissions for the application directory
   - Ensure Go binary has execute permissions

3. **Port Conflicts:**
   - Change the port in `main.go` if 8080 is in use
   - Update any reverse proxy configurations

4. **Debug Information:**
   - Check the debug log in the application interface
   - Monitor console output when running the application
   - Check MySQL error logs for database issues

## License

This project is proprietary software for internal use.

## Support

For technical support or feature requests, contact the development team.