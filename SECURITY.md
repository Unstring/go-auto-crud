# Security Policy

## Supported Versions

We release patches for security vulnerabilities for the following versions:

| Version | Supported          |
| ------- | ------------------ |
| 1.x.x   | :white_check_mark: |
| < 1.0   | :x:                |

## Reporting a Vulnerability

We take security seriously. If you discover a security vulnerability, please follow these steps:

### 1. Do NOT Open a Public Issue

Please do not open a public GitHub issue for security vulnerabilities.

### 2. Report Privately

Send an email to: **security@yourdomain.com** (or use GitHub Security Advisories)

Include:
- Description of the vulnerability
- Steps to reproduce
- Potential impact
- Suggested fix (if any)

### 3. Response Timeline

- **24 hours**: Initial response acknowledging receipt
- **72 hours**: Assessment of severity and impact
- **7 days**: Patch development and testing
- **14 days**: Public disclosure (coordinated with reporter)

### 4. Disclosure Policy

- We will acknowledge your contribution in the security advisory
- We will credit you in the release notes (unless you prefer to remain anonymous)
- We will coordinate disclosure timing with you

## Security Best Practices

### For Users

1. **Change Default Credentials**
   - Change default admin password immediately
   - Use strong, unique passwords (16+ characters)

2. **Secure JWT Secret**
   - Generate with: `openssl rand -base64 32`
   - Never commit to version control
   - Rotate periodically

3. **Enable Authentication**
   ```yaml
   authEnabled: true
   authRequired: true  # Require JWT for all requests
   ```

4. **Configure CORS Properly**
   - Never use `*` in production
   - List specific allowed origins in cors.txt

5. **Use Firewall**
   - Restrict access to known IPs
   - Use firewall.txt for IP allowlist

6. **Enable HTTPS**
   - Use reverse proxy (nginx/Apache) with SSL
   - Use Let's Encrypt for free certificates

7. **Keep Updated**
   - Subscribe to release notifications
   - Apply security patches promptly

8. **Monitor Activity Logs**
   ```yaml
   activityLogEnabled: true
   activityLogPartition: daily
   ```

9. **Limit Exposure**
   ```yaml
   pageLimits:
     pages: 10
     records: 25
   joinLimits:
     depth: 3
     tables: 5
   ```

10. **Use Environment Variables**
    - Never hardcode credentials
    - Use .env for secrets
    - Never commit .env files

### For Developers

1. **Input Validation**
   - All user input is validated
   - SQL injection protection via parameterized queries
   - Type checking on all inputs

2. **Authentication**
   - Bcrypt for password hashing (cost 10)
   - JWT with HS256 algorithm
   - Refresh token rotation
   - Token revocation support

3. **Authorization**
   - RBAC (Role-Based Access Control)
   - ABAC (Attribute-Based Access Control)
   - ACL (Access Control Lists)
   - Row-level security support

4. **Database Security**
   - Prepared statements (no SQL injection)
   - Connection pooling with limits
   - Automatic database creation with proper charset

5. **Rate Limiting**
   - Page limits prevent scraping
   - Join limits prevent DoS
   - Use reverse proxy for additional rate limiting

## Known Security Considerations

### 1. Default Admin Account

The system creates a default admin account (`admin/changeme`). 

**Action Required:** Change this password immediately after first deployment!

```bash
# Login as admin
curl -X POST http://localhost:8080/auth/login \
  -d '{"identifier":"admin","password":"changeme"}'

# Change password (implement this endpoint or change in database)
```

Or set in config before first run:
```yaml
authDefaultAdminPassword: YourStrongPassword123!
```

### 2. JWT Secret

Default JWT secret is weak for development.

**Action Required:** Set a strong secret in .env:

```bash
GO_CRUD_API_JWT_SECRET=$(openssl rand -base64 32)
```

### 3. Database Permissions

The application user needs CREATE DATABASE permission to auto-create auth and activity databases.

**Recommendation:** Use a dedicated user with limited permissions:

```sql
GRANT ALL PRIVILEGES ON myapp_db.* TO 'myapp_user'@'%';
GRANT ALL PRIVILEGES ON `myapp_db_%`.* TO 'myapp_user'@'%';
```

### 4. CORS Configuration

Default CORS allows all origins (`*`).

**Action Required:** Configure specific origins in cors.txt:

```
https://yourdomain.com
https://app.yourdomain.com
```

### 5. Soft Delete

When soft delete is enabled, deleted records remain in the database.

**Consideration:** Implement data retention policies and periodic cleanup.

## Security Features

### Built-in Protection

- ✅ SQL injection prevention (parameterized queries)
- ✅ XSS protection (JSON encoding)
- ✅ CSRF protection (stateless JWT)
- ✅ Password hashing (bcrypt)
- ✅ Token expiration and rotation
- ✅ IP-based firewall
- ✅ CORS configuration
- ✅ Rate limiting (page/join limits)
- ✅ Activity logging (audit trail)
- ✅ Input validation
- ✅ Type checking

### Optional Security Layers

- Reverse proxy (nginx/Apache) with rate limiting
- WAF (Web Application Firewall)
- DDoS protection (Cloudflare, AWS Shield)
- Database encryption at rest
- Network encryption (SSL/TLS)
- VPN or private network
- Container security scanning

## Compliance

### GDPR Considerations

If handling EU user data:

1. **Right to be Forgotten**
   - Use hard delete (softDelete: false)
   - Or implement data purge functionality

2. **Data Portability**
   - API provides JSON export of all user data

3. **Audit Trail**
   - Activity logging tracks all data access

4. **Data Minimization**
   - Only expose necessary tables/columns
   - Use authorization middleware

### HIPAA Considerations

If handling healthcare data:

1. Enable activity logging
2. Use encryption in transit (HTTPS)
3. Use encryption at rest (database level)
4. Implement access controls (RBAC)
5. Regular security audits
6. Business Associate Agreement required

## Security Checklist

Before going to production:

- [ ] Changed default admin password
- [ ] Set strong JWT secret (32+ chars)
- [ ] Configured CORS with specific origins
- [ ] Enabled HTTPS/SSL
- [ ] Configured firewall (IP allowlist)
- [ ] Set `authRequired: true`
- [ ] Enabled activity logging
- [ ] Reviewed and limited exposed tables
- [ ] Set appropriate page/join limits
- [ ] Configured database user with minimal permissions
- [ ] Setup automated backups
- [ ] Configured monitoring and alerts
- [ ] Reviewed all configuration options
- [ ] Tested authentication flow
- [ ] Tested authorization rules
- [ ] Performed security scan

## Vulnerability Disclosure

We believe in responsible disclosure. If you report a vulnerability:

1. We will acknowledge receipt within 24 hours
2. We will provide regular updates on progress
3. We will credit you in the security advisory (if desired)
4. We will coordinate public disclosure with you
5. We may offer a bug bounty (if program is active)

## Security Updates

Subscribe to security updates:

- Watch the repository for releases
- Enable GitHub security advisories
- Follow [@YOUR_USERNAME](https://twitter.com/YOUR_USERNAME) for announcements

## Contact

For security issues: **security@yourdomain.com**

For general questions: [GitHub Discussions](https://github.com/YOUR_USERNAME/go-crud-api/discussions)

---

**Last Updated:** March 2024
