# Quick Start Guide

Get your REST API running in 5 minutes with just a binary, config file, and MySQL database.

## Prerequisites

- MySQL 5.7+ / MariaDB 10.0+ / PostgreSQL 9.5+ / SQLite 3.16+
- No Go installation required!

## Installation

### Option 1: Download Pre-built Binary

Download the latest binary for your platform from [Releases](https://github.com/YOUR_USERNAME/go-crud-api/releases):

**Linux (x64)**
```bash
wget https://github.com/YOUR_USERNAME/go-crud-api/releases/latest/download/go-crud-api-linux-amd64
chmod +x go-crud-api-linux-amd64
mv go-crud-api-linux-amd64 go-crud-api
```

**macOS (Intel)**
```bash
wget https://github.com/YOUR_USERNAME/go-crud-api/releases/latest/download/go-crud-api-darwin-amd64
chmod +x go-crud-api-darwin-amd64
mv go-crud-api-darwin-amd64 go-crud-api
```

**macOS (Apple Silicon)**
```bash
wget https://github.com/YOUR_USERNAME/go-crud-api/releases/latest/download/go-crud-api-darwin-arm64
chmod +x go-crud-api-darwin-arm64
mv go-crud-api-darwin-arm64 go-crud-api
```

**Windows**
```powershell
# Download go-crud-api-windows-amd64.exe from releases
```

### Option 2: Build from Source

```bash
git clone https://github.com/YOUR_USERNAME/go-crud-api.git
cd go-crud-api
go build -o go-crud-api ./cmd/server/main.go
```

## Setup

### 1. Create Configuration Files

**config.yaml**
```yaml
driver:   mysql
address:  localhost
port:     3306
database: myapp_db

listenAddr: ":8080"
debug:      false

middlewares: cors,pageLimits,joinLimits
controllers: records,openapi,status

authEnabled: true
authRequired: false

activityLogEnabled: true
activityLogPartition: monthly
```

**.env**
```bash
GO_CRUD_API_USERNAME=your_db_user
GO_CRUD_API_PASSWORD=your_db_password
GO_CRUD_API_JWT_SECRET=your-super-secret-jwt-key-min-32-chars
```

**cors.txt** (optional)
```
*
```

**firewall.txt** (optional)
```
# Leave empty to allow all IPs
```

### 2. Prepare Your Database

Create your application database:

```sql
CREATE DATABASE myapp_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

Create your tables:

```sql
USE myapp_db;

CREATE TABLE users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE posts (
    id INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NOT NULL,
    title VARCHAR(255) NOT NULL,
    content TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
```

### 3. Start the Server

```bash
./go-crud-api
```

You should see:

```
2024/03/29 10:00:00 Go-CRUD-API  listen=:8080  driver=mysql  db=myapp_db  debug=false
2024/03/29 10:00:00   middlewares=[cors pageLimits joinLimits]  softDelete=false
2024/03/29 10:00:00   cors origins=1 (from cors.txt)  firewall IPs=0 (from firewall.txt)
2024/03/29 10:00:00   pool maxOpen=25  maxIdle=5  maxLife=300s
```

**Note:** The auth database (`myapp_db_auth`) and activity log database (`myapp_db_activity`) are automatically created!

## Test Your API

### 1. Check Status

```bash
curl http://localhost:8080/status
```

Response:
```json
{
  "db": "myapp_db",
  "tables": 2
}
```

### 2. View OpenAPI Documentation

```bash
curl http://localhost:8080/openapi
```

Or open in browser: http://localhost:8080/openapi

### 3. Login (Default Admin)

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"identifier":"admin","password":"changeme"}'
```

Response:
```json
{
  "access_token": "eyJhbGc...",
  "refresh_token": "7828345c...",
  "expires_in": 3600,
  "token_type": "Bearer"
}
```

**Important:** Change the default admin password immediately!

### 4. Create a Record

```bash
TOKEN="your_access_token_here"

curl -X POST http://localhost:8080/records/users \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"name":"John Doe","email":"john@example.com"}'
```

Response:
```json
1
```

### 5. List Records

```bash
curl http://localhost:8080/records/users
```

Response:
```json
{
  "records": [
    {
      "id": "1",
      "name": "John Doe",
      "email": "john@example.com",
      "created_at": "2024-03-29T10:05:00Z"
    }
  ],
  "results": -1
}
```

### 6. Read with Joins

```bash
curl http://localhost:8080/records/posts?join=users
```

Response:
```json
{
  "records": [
    {
      "id": "1",
      "user_id": {
        "id": "1",
        "name": "John Doe",
        "email": "john@example.com"
      },
      "title": "My First Post",
      "content": "Hello World!"
    }
  ]
}
```

## Directory Structure

```
your-project/
├── go-crud-api          # Binary (executable)
├── config.yaml          # Main configuration
├── .env                 # Secrets (DO NOT COMMIT)
├── cors.txt             # Allowed origins
└── firewall.txt         # Allowed IPs
```

## What Gets Auto-Created

When you start the server, these databases are automatically created:

1. **Auth Database** (`myapp_db_auth`)
   - 7 tables for authentication & authorization
   - Default admin user (admin/changeme)
   - 5 default roles (superadmin, admin, user, readonly, public)

2. **Activity Log Database** (`myapp_db_activity`)
   - Partitioned tables for audit logging
   - All API requests are logged

## Common Operations

### Change Admin Password

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"identifier":"admin","password":"changeme"}'

# Get the access token, then:

curl -X POST http://localhost:8080/auth/password \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"username":"admin","password":"changeme","newPassword":"NewSecurePass123!"}'
```

### Register New User

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"identifier":"newuser","password":"SecurePass123!","display_name":"New User"}'
```

### Sync Schema (After Adding Tables)

After adding new tables to your database:

```bash
curl -X POST http://localhost:8080/auth/sync \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

This updates permissions for all roles to include the new tables.

### View Activity Logs

```bash
curl http://localhost:8080/activity-log?limit=10 \
  -H "Authorization: Bearer $ADMIN_TOKEN"
```

## Production Deployment

### 1. Use Strong Secrets

```bash
# Generate a strong JWT secret
openssl rand -base64 32
```

Update `.env`:
```bash
GO_CRUD_API_JWT_SECRET=your-generated-secret-here
```

### 2. Change Default Admin Password

Either set in config.yaml:
```yaml
authDefaultAdminPassword: YourStrongPassword123!
```

Or change after first login via API.

### 3. Enable Auth Required

```yaml
authRequired: true  # All /records/* requests need JWT
```

### 4. Configure CORS

Edit `cors.txt`:
```
https://yourdomain.com
https://app.yourdomain.com
```

### 5. Configure Firewall (Optional)

Edit `firewall.txt`:
```
192.168.1.0/24
10.0.0.0/8
```

### 6. Run as Service

**systemd (Linux)**

Create `/etc/systemd/system/go-crud-api.service`:

```ini
[Unit]
Description=Go CRUD API
After=network.target mysql.service

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/go-crud-api
ExecStart=/opt/go-crud-api/go-crud-api
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

Enable and start:
```bash
sudo systemctl enable go-crud-api
sudo systemctl start go-crud-api
sudo systemctl status go-crud-api
```

### 7. Use Reverse Proxy

**nginx**

```nginx
server {
    listen 80;
    server_name api.yourdomain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

## Troubleshooting

### Database Connection Failed

```
Error: failed to connect to database: Error 1045 (28000): Access denied
```

**Solution:** Check username/password in `.env` file.

### Auth Database Not Created

```
Error: auth db: auth db connect to "myapp_db_auth": Unknown database
```

**Solution:** Ensure your database user has `CREATE DATABASE` permission:

```sql
GRANT ALL PRIVILEGES ON `myapp_db_%`.* TO 'your_user'@'localhost';
FLUSH PRIVILEGES;
```

### Port Already in Use

```
Error: listen tcp :8080: bind: address already in use
```

**Solution:** Change port in config.yaml:

```yaml
listenAddr: ":8081"
```

### CORS Errors in Browser

**Solution:** Add your frontend URL to `cors.txt`:

```
http://localhost:3000
https://yourdomain.com
```

## Next Steps

- Read [CONFIGURATION.md](CONFIGURATION.md) for advanced configuration
- Read [README.md](README.md) for full API documentation
- Check [examples/](examples/) for client integration examples
- Join our community for support

## Support

- GitHub Issues: https://github.com/YOUR_USERNAME/go-crud-api/issues
- Documentation: https://github.com/YOUR_USERNAME/go-crud-api/wiki
- Discussions: https://github.com/YOUR_USERNAME/go-crud-api/discussions

## License

MIT License - see [LICENSE](LICENSE) file for details.
