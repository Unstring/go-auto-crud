# Deployment Guide

This guide covers deploying Go-CRUD-API in various environments.

## Deployment Options

1. **Binary Deployment** - Single executable, no dependencies
2. **Docker Deployment** - Containerized with Docker/Kubernetes
3. **Systemd Service** - Linux system service
4. **Cloud Platforms** - AWS, GCP, Azure, DigitalOcean

## 1. Binary Deployment

### Download and Setup

```bash
# Download binary
wget https://github.com/YOUR_USERNAME/go-crud-api/releases/latest/download/go-crud-api-linux-amd64
chmod +x go-crud-api-linux-amd64
mv go-crud-api-linux-amd64 /opt/go-crud-api/go-crud-api

# Create config directory
mkdir -p /opt/go-crud-api
cd /opt/go-crud-api

# Download config files
wget https://raw.githubusercontent.com/YOUR_USERNAME/go-crud-api/main/config.yaml
wget https://raw.githubusercontent.com/YOUR_USERNAME/go-crud-api/main/.env.example
wget https://raw.githubusercontent.com/YOUR_USERNAME/go-crud-api/main/cors.txt
wget https://raw.githubusercontent.com/YOUR_USERNAME/go-crud-api/main/firewall.txt

# Setup environment
cp .env.example .env
nano .env  # Edit with your credentials
```

### Production Configuration

**.env**
```bash
GO_CRUD_API_USERNAME=prod_user
GO_CRUD_API_PASSWORD=secure_password_here
GO_CRUD_API_JWT_SECRET=generate-with-openssl-rand-base64-32
```

**config.yaml**
```yaml
driver: mysql
address: your-db-host.com
port: 3306
database: production_db

listenAddr: ":8080"
debug: false

authEnabled: true
authRequired: true  # Require JWT for all requests

activityLogEnabled: true
activityLogPartition: daily  # More granular logging

poolMaxOpen: 50  # Adjust based on load
poolMaxIdle: 10
poolMaxLife: 600

joinLimits:
  depth: 3
  tables: 5
  records: 25

pageLimits:
  pages: 10
  records: 100
```

**cors.txt**
```
https://yourdomain.com
https://app.yourdomain.com
https://admin.yourdomain.com
```

**firewall.txt**
```
# Your application servers
10.0.1.0/24

# Your office IP
203.0.113.0/24
```

### Run

```bash
cd /opt/go-crud-api
./go-crud-api
```

## 2. Systemd Service (Linux)

### Create Service File

`/etc/systemd/system/go-crud-api.service`

```ini
[Unit]
Description=Go CRUD API Server
Documentation=https://github.com/YOUR_USERNAME/go-crud-api
After=network.target mysql.service
Wants=mysql.service

[Service]
Type=simple
User=www-data
Group=www-data
WorkingDirectory=/opt/go-crud-api
ExecStart=/opt/go-crud-api/go-crud-api
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal
SyslogIdentifier=go-crud-api

# Security hardening
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/opt/go-crud-api

# Resource limits
LimitNOFILE=65536
LimitNPROC=4096

[Install]
WantedBy=multi-user.target
```

### Enable and Start

```bash
# Reload systemd
sudo systemctl daemon-reload

# Enable on boot
sudo systemctl enable go-crud-api

# Start service
sudo systemctl start go-crud-api

# Check status
sudo systemctl status go-crud-api

# View logs
sudo journalctl -u go-crud-api -f
```

### Manage Service

```bash
# Stop
sudo systemctl stop go-crud-api

# Restart
sudo systemctl restart go-crud-api

# Reload config (if supported)
sudo systemctl reload go-crud-api

# Disable
sudo systemctl disable go-crud-api
```

## 3. Docker Deployment

### Using Docker Compose

**docker-compose.yml**
```yaml
version: '3.8'

services:
  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: root
      MYSQL_DATABASE: myapp_db
      MYSQL_USER: myapp_user
      MYSQL_PASSWORD: secure_password
    volumes:
      - mysql_data:/var/lib/mysql
    networks:
      - app-network

  api:
    image: ghcr.io/YOUR_USERNAME/go-crud-api:latest
    depends_on:
      - mysql
    environment:
      GO_CRUD_API_DRIVER: mysql
      GO_CRUD_API_ADDRESS: mysql
      GO_CRUD_API_PORT: 3306
      GO_CRUD_API_USERNAME: myapp_user
      GO_CRUD_API_PASSWORD: secure_password
      GO_CRUD_API_DATABASE: myapp_db
      GO_CRUD_API_JWT_SECRET: your-jwt-secret-here
      GO_CRUD_API_AUTH_ENABLED: "true"
      GO_CRUD_API_AUTH_REQUIRED: "true"
    ports:
      - "8080:8080"
    volumes:
      - ./config.yaml:/app/config.yaml:ro
      - ./cors.txt:/app/cors.txt:ro
    networks:
      - app-network
    restart: unless-stopped

volumes:
  mysql_data:

networks:
  app-network:
```

### Deploy

```bash
docker-compose up -d
```

### Using Pre-built Image

```bash
docker pull ghcr.io/YOUR_USERNAME/go-crud-api:latest

docker run -d \
  --name go-crud-api \
  -p 8080:8080 \
  -e GO_CRUD_API_DRIVER=mysql \
  -e GO_CRUD_API_ADDRESS=your-db-host \
  -e GO_CRUD_API_PORT=3306 \
  -e GO_CRUD_API_USERNAME=user \
  -e GO_CRUD_API_PASSWORD=pass \
  -e GO_CRUD_API_DATABASE=mydb \
  -e GO_CRUD_API_JWT_SECRET=secret \
  -v $(pwd)/config.yaml:/app/config.yaml:ro \
  ghcr.io/YOUR_USERNAME/go-crud-api:latest
```

## 4. Kubernetes Deployment

### ConfigMap

**configmap.yaml**
```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: go-crud-api-config
data:
  config.yaml: |
    driver: mysql
    address: mysql-service
    port: 3306
    database: myapp_db
    listenAddr: ":8080"
    authEnabled: true
    authRequired: true
    activityLogEnabled: true
```

### Secret

**secret.yaml**
```yaml
apiVersion: v1
kind: Secret
metadata:
  name: go-crud-api-secret
type: Opaque
stringData:
  username: myapp_user
  password: secure_password
  jwt-secret: your-jwt-secret-min-32-chars
```

### Deployment

**deployment.yaml**
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: go-crud-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: go-crud-api
  template:
    metadata:
      labels:
        app: go-crud-api
    spec:
      containers:
      - name: api
        image: ghcr.io/YOUR_USERNAME/go-crud-api:latest
        ports:
        - containerPort: 8080
        env:
        - name: GO_CRUD_API_USERNAME
          valueFrom:
            secretKeyRef:
              name: go-crud-api-secret
              key: username
        - name: GO_CRUD_API_PASSWORD
          valueFrom:
            secretKeyRef:
              name: go-crud-api-secret
              key: password
        - name: GO_CRUD_API_JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: go-crud-api-secret
              key: jwt-secret
        volumeMounts:
        - name: config
          mountPath: /app/config.yaml
          subPath: config.yaml
        livenessProbe:
          httpGet:
            path: /status
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 30
        readinessProbe:
          httpGet:
            path: /status
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 10
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "512Mi"
            cpu: "500m"
      volumes:
      - name: config
        configMap:
          name: go-crud-api-config
---
apiVersion: v1
kind: Service
metadata:
  name: go-crud-api
spec:
  selector:
    app: go-crud-api
  ports:
  - port: 80
    targetPort: 8080
  type: LoadBalancer
```

### Deploy to Kubernetes

```bash
kubectl apply -f secret.yaml
kubectl apply -f configmap.yaml
kubectl apply -f deployment.yaml

# Check status
kubectl get pods
kubectl logs -f deployment/go-crud-api

# Get service URL
kubectl get service go-crud-api
```

## 5. Reverse Proxy Setup

### Nginx

**/etc/nginx/sites-available/go-crud-api**
```nginx
upstream go_crud_api {
    server localhost:8080;
    keepalive 32;
}

server {
    listen 80;
    server_name api.yourdomain.com;

    # Redirect to HTTPS
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name api.yourdomain.com;

    # SSL certificates
    ssl_certificate /etc/letsencrypt/live/api.yourdomain.com/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/api.yourdomain.com/privkey.pem;
    
    # SSL settings
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;
    ssl_prefer_server_ciphers on;

    # Security headers
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-XSS-Protection "1; mode=block" always;
    add_header Strict-Transport-Security "max-age=31536000" always;

    # Logging
    access_log /var/log/nginx/go-crud-api-access.log;
    error_log /var/log/nginx/go-crud-api-error.log;

    # Proxy settings
    location / {
        proxy_pass http://go_crud_api;
        proxy_http_version 1.1;
        
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header Connection "";
        
        # Timeouts
        proxy_connect_timeout 60s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;
        
        # Buffering
        proxy_buffering off;
        proxy_request_buffering off;
    }

    # Rate limiting (optional)
    limit_req_zone $binary_remote_addr zone=api_limit:10m rate=10r/s;
    limit_req zone=api_limit burst=20 nodelay;
}
```

Enable and reload:
```bash
sudo ln -s /etc/nginx/sites-available/go-crud-api /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

### Apache

**/etc/apache2/sites-available/go-crud-api.conf**
```apache
<VirtualHost *:80>
    ServerName api.yourdomain.com
    
    # Redirect to HTTPS
    Redirect permanent / https://api.yourdomain.com/
</VirtualHost>

<VirtualHost *:443>
    ServerName api.yourdomain.com
    
    # SSL
    SSLEngine on
    SSLCertificateFile /etc/letsencrypt/live/api.yourdomain.com/fullchain.pem
    SSLCertificateKeyFile /etc/letsencrypt/live/api.yourdomain.com/privkey.pem
    
    # Proxy
    ProxyPreserveHost On
    ProxyPass / http://localhost:8080/
    ProxyPassReverse / http://localhost:8080/
    
    # Headers
    RequestHeader set X-Forwarded-Proto "https"
    RequestHeader set X-Forwarded-Port "443"
    
    # Logging
    ErrorLog ${APACHE_LOG_DIR}/go-crud-api-error.log
    CustomLog ${APACHE_LOG_DIR}/go-crud-api-access.log combined
</VirtualHost>
```

Enable and reload:
```bash
sudo a2enmod proxy proxy_http ssl headers
sudo a2ensite go-crud-api
sudo apache2ctl configtest
sudo systemctl reload apache2
```

## 6. Cloud Platform Deployment

### AWS EC2

1. **Launch EC2 instance** (Ubuntu 22.04 LTS)
2. **Install binary**
   ```bash
   wget https://github.com/YOUR_USERNAME/go-crud-api/releases/latest/download/go-crud-api-linux-amd64
   chmod +x go-crud-api-linux-amd64
   sudo mv go-crud-api-linux-amd64 /usr/local/bin/go-crud-api
   ```

3. **Setup RDS database** (MySQL/PostgreSQL)
4. **Configure security groups**
   - Inbound: Port 8080 (or 80/443 with nginx)
   - Outbound: Port 3306 (MySQL) or 5432 (PostgreSQL)

5. **Create systemd service** (see above)
6. **Setup nginx** (see above)
7. **Configure SSL** with Let's Encrypt

### DigitalOcean App Platform

**app.yaml**
```yaml
name: go-crud-api
services:
- name: api
  github:
    repo: YOUR_USERNAME/go-crud-api
    branch: main
    deploy_on_push: true
  build_command: go build -o go-crud-api ./cmd/server/main.go
  run_command: ./go-crud-api
  http_port: 8080
  instance_count: 2
  instance_size_slug: basic-xs
  envs:
  - key: GO_CRUD_API_DRIVER
    value: mysql
  - key: GO_CRUD_API_ADDRESS
    value: ${db.HOSTNAME}
  - key: GO_CRUD_API_PORT
    value: ${db.PORT}
  - key: GO_CRUD_API_USERNAME
    value: ${db.USERNAME}
  - key: GO_CRUD_API_PASSWORD
    value: ${db.PASSWORD}
    type: SECRET
  - key: GO_CRUD_API_DATABASE
    value: ${db.DATABASE}
  - key: GO_CRUD_API_JWT_SECRET
    value: ${JWT_SECRET}
    type: SECRET

databases:
- name: db
  engine: MYSQL
  version: "8"
```

### Heroku

**Procfile**
```
web: ./go-crud-api
```

Deploy:
```bash
heroku create your-app-name
heroku addons:create jawsdb:kitefin  # MySQL addon
heroku config:set GO_CRUD_API_JWT_SECRET=$(openssl rand -base64 32)
git push heroku main
```

### Google Cloud Run

```bash
# Build and push image
gcloud builds submit --tag gcr.io/YOUR_PROJECT/go-crud-api

# Deploy
gcloud run deploy go-crud-api \
  --image gcr.io/YOUR_PROJECT/go-crud-api \
  --platform managed \
  --region us-central1 \
  --allow-unauthenticated \
  --set-env-vars GO_CRUD_API_DRIVER=mysql \
  --set-env-vars GO_CRUD_API_ADDRESS=your-cloud-sql-ip \
  --set-env-vars GO_CRUD_API_DATABASE=mydb \
  --set-secrets GO_CRUD_API_USERNAME=db-user:latest \
  --set-secrets GO_CRUD_API_PASSWORD=db-pass:latest \
  --set-secrets GO_CRUD_API_JWT_SECRET=jwt-secret:latest
```

## 7. Database Setup

### MySQL/MariaDB

```sql
-- Create database
CREATE DATABASE myapp_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;

-- Create user
CREATE USER 'myapp_user'@'%' IDENTIFIED BY 'secure_password';

-- Grant permissions (including auth and activity databases)
GRANT ALL PRIVILEGES ON myapp_db.* TO 'myapp_user'@'%';
GRANT ALL PRIVILEGES ON `myapp_db_%`.* TO 'myapp_user'@'%';
FLUSH PRIVILEGES;
```

### PostgreSQL

```sql
-- Create database
CREATE DATABASE myapp_db WITH ENCODING 'UTF8';

-- Create user
CREATE USER myapp_user WITH PASSWORD 'secure_password';

-- Grant permissions
GRANT ALL PRIVILEGES ON DATABASE myapp_db TO myapp_user;
GRANT ALL PRIVILEGES ON DATABASE myapp_db_auth TO myapp_user;
GRANT ALL PRIVILEGES ON DATABASE myapp_db_activity TO myapp_user;
```

## 8. SSL/TLS Setup

### Let's Encrypt (Certbot)

```bash
# Install certbot
sudo apt install certbot python3-certbot-nginx

# Get certificate
sudo certbot --nginx -d api.yourdomain.com

# Auto-renewal
sudo certbot renew --dry-run
```

### Custom Certificate

```nginx
ssl_certificate /path/to/your/certificate.crt;
ssl_certificate_key /path/to/your/private.key;
```

## 9. Monitoring

### Health Check Endpoint

```bash
curl http://localhost:8080/status
```

Response:
```json
{
  "db": "myapp_db",
  "tables": 15
}
```

### Prometheus Metrics (Optional)

Add to config.yaml:
```yaml
metricsEnabled: true
metricsRoute: /metrics
```

### Log Monitoring

```bash
# Systemd logs
sudo journalctl -u go-crud-api -f

# Docker logs
docker logs -f go-crud-api

# File logs (if configured)
tail -f /var/log/go-crud-api/app.log
```

## 10. Backup Strategy

### Database Backups

```bash
# MySQL
mysqldump -u root -p myapp_db > backup_$(date +%Y%m%d).sql
mysqldump -u root -p myapp_db_auth >> backup_$(date +%Y%m%d).sql
mysqldump -u root -p myapp_db_activity >> backup_$(date +%Y%m%d).sql

# PostgreSQL
pg_dump myapp_db > backup_$(date +%Y%m%d).sql
```

### Automated Backups

**backup.sh**
```bash
#!/bin/bash
BACKUP_DIR="/backups"
DATE=$(date +%Y%m%d_%H%M%S)

mysqldump -u root -p${MYSQL_ROOT_PASSWORD} --all-databases | \
  gzip > ${BACKUP_DIR}/backup_${DATE}.sql.gz

# Keep only last 7 days
find ${BACKUP_DIR} -name "backup_*.sql.gz" -mtime +7 -delete
```

Add to crontab:
```bash
0 2 * * * /opt/scripts/backup.sh
```

## 11. Performance Tuning

### Database Connection Pool

```yaml
poolMaxOpen: 100  # Max concurrent connections
poolMaxIdle: 25   # Idle connections to keep
poolMaxLife: 600  # Max lifetime in seconds
```

### Rate Limiting

Use nginx rate limiting or add middleware.

### Caching

```yaml
cacheType: Memory
cacheTime: 60  # seconds
```

## 12. Security Checklist

- [ ] Change default admin password
- [ ] Use strong JWT secret (32+ random characters)
- [ ] Enable `authRequired: true` in production
- [ ] Configure CORS with specific origins (not `*`)
- [ ] Setup firewall rules (IP allowlist)
- [ ] Use HTTPS (SSL/TLS)
- [ ] Enable activity logging
- [ ] Regular database backups
- [ ] Keep software updated
- [ ] Monitor logs for suspicious activity
- [ ] Use environment variables for secrets
- [ ] Restrict database user permissions
- [ ] Setup fail2ban or similar
- [ ] Configure rate limiting

## 13. Troubleshooting

### High Memory Usage

- Reduce `poolMaxOpen`
- Reduce `pageLimits.records`
- Enable caching

### Slow Queries

- Add database indexes
- Reduce `joinLimits.depth`
- Optimize database schema

### Connection Pool Exhausted

- Increase `poolMaxOpen`
- Check for connection leaks
- Monitor active connections

### Auth Database Not Created

- Verify user has `CREATE DATABASE` permission
- Check logs for specific errors
- Manually create database if needed

## 14. Scaling

### Horizontal Scaling

Run multiple instances behind a load balancer:

```bash
# Instance 1
./go-crud-api -listen :8081

# Instance 2
./go-crud-api -listen :8082

# Instance 3
./go-crud-api -listen :8083
```

Configure load balancer (nginx, HAProxy, AWS ALB, etc.)

### Database Scaling

- Use read replicas for read-heavy workloads
- Partition activity log tables
- Archive old activity logs
- Use connection pooling

## Support

- 📖 [Documentation](https://github.com/YOUR_USERNAME/go-crud-api)
- 💬 [Discussions](https://github.com/YOUR_USERNAME/go-crud-api/discussions)
- 🐛 [Issues](https://github.com/YOUR_USERNAME/go-crud-api/issues)
