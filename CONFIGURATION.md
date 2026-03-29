# Configuration Guide

This document describes all configurable options in Go-CRUD-API. Everything is configurable - no hardcoded values.

## Configuration Sources

Settings are loaded in priority order (later overrides earlier):

1. **Default values** - Sensible defaults for all options
2. **config.yaml** - Main configuration file
3. **.env file** - Sensitive secrets
4. **OS environment variables** - With `GO_CRUD_API_` prefix
5. **CLI flags** - Command-line arguments

## Fully Configurable Components

### 1. Database Configuration

```yaml
driver: mysql          # mysql, pgsql, sqlsrv, sqlite
address: 127.0.0.1
port: 3307
database: crud_api
# username/password in .env

poolMaxOpen: 25
poolMaxIdle: 5
poolMaxLife: 300  # seconds
```

### 2. Authentication System

#### Database & Tables

```yaml
authEnabled: true
authDatabase: crud_api_auth  # Auto-created, default: {database}_auth

# All table names are configurable
authUsersTable: auth_users
authRolesTable: auth_roles
authUserRolesTable: auth_user_roles
authPermissionsTable: auth_permissions
authACLTable: auth_acl
authPublicResourcesTable: auth_public_resources
authTokensTable: auth_tokens
```

#### Column Names

```yaml
# All column names are configurable
authIdentifierColumn: identifier
authPasswordColumn: password
authDisplayNameColumn: display_name
authIsActiveColumn: is_active
```

#### Default Values

```yaml
authDefaultAdminUser: admin
authDefaultAdminPassword: changeme
authDefaultAdminRole: superadmin
authMinPasswordLength: 8
```

#### JWT Settings

```yaml
authRequired: false  # true = JWT required for all /records/* requests
jwtAccessTTL: 3600   # seconds
jwtRefreshTTL: 604800 # seconds
# jwtSecret in .env
```

#### API Routes

```yaml
authLoginRoute: /auth/login
authRegisterRoute: /auth/register
authMeRoute: /auth/me
authRefreshRoute: /auth/refresh
authLogoutRoute: /auth/logout
authSyncRoute: /auth/sync
```

### 3. Activity Logging

```yaml
activityLogEnabled: true
activityLogDatabase: crud_api_activity  # Auto-created, default: {database}_activity
activityLogPartition: monthly  # daily | weekly | monthly
activityLogTablePrefix: activity_log
activityLogRoute: /activity-log
```

### 4. API Endpoints

```yaml
recordsRoute: /records
openAPIRoute: /openapi
statusRoute: /status
```

### 5. Soft Delete

```yaml
softDelete: false
softDeleteColumn: is_active
```

### 6. CORS & Firewall

```yaml
corsFile: cors.txt      # one origin per line
firewallFile: firewall.txt  # one IP/CIDR per line
```

### 7. Limits

```yaml
joinLimits:
  depth: 3
  tables: 5
  records: 25

pageLimits:
  pages: 10
  records: 25
```

## Environment Variables

Every config option has a corresponding environment variable with `GO_CRUD_API_` prefix:

```bash
# Database
GO_CRUD_API_DRIVER=mysql
GO_CRUD_API_ADDRESS=localhost
GO_CRUD_API_PORT=3307
GO_CRUD_API_USERNAME=user
GO_CRUD_API_PASSWORD=pass
GO_CRUD_API_DATABASE=mydb

# Auth table names
GO_CRUD_API_AUTH_USERS_TABLE=users
GO_CRUD_API_AUTH_ROLES_TABLE=roles

# Auth column names
GO_CRUD_API_AUTH_IDENTIFIER_COLUMN=email
GO_CRUD_API_AUTH_PASSWORD_COLUMN=password_hash

# Auth defaults
GO_CRUD_API_AUTH_DEFAULT_ADMIN_USER=superuser
GO_CRUD_API_AUTH_DEFAULT_ADMIN_PASSWORD=secret123
GO_CRUD_API_AUTH_MIN_PASSWORD_LENGTH=12

# Auth routes
GO_CRUD_API_AUTH_LOGIN_ROUTE=/api/signin
GO_CRUD_API_AUTH_REGISTER_ROUTE=/api/signup

# Activity log
GO_CRUD_API_ACTIVITY_LOG_TABLE_PREFIX=audit
GO_CRUD_API_ACTIVITY_LOG_PARTITION=daily

# API routes
GO_CRUD_API_RECORDS_ROUTE=/api/data
GO_CRUD_API_OPENAPI_ROUTE=/api/docs
```

## Use Cases

### Legacy System Integration

Adapt to existing database schema:

```yaml
authUsersTable: tbl_users
authRolesTable: tbl_user_groups
authIdentifierColumn: username
authPasswordColumn: pwd_hash
authDisplayNameColumn: fullname
authIsActiveColumn: status
```

### Multi-Tenant Setup

Different table prefixes per tenant:

```yaml
authUsersTable: tenant1_users
authRolesTable: tenant1_roles
activityLogTablePrefix: tenant1_activity
```

### Custom API Design

Match your API conventions:

```yaml
recordsRoute: /api/v1/data
openAPIRoute: /api/v1/spec
statusRoute: /api/v1/health
authLoginRoute: /api/v1/auth/signin
authRegisterRoute: /api/v1/auth/signup
activityLogRoute: /api/v1/audit
```

### High Security

```yaml
authRequired: true
authMinPasswordLength: 16
jwtAccessTTL: 900  # 15 minutes
jwtRefreshTTL: 3600  # 1 hour
activityLogEnabled: true
activityLogPartition: daily
```

## No Hardcoded Values

The following are all configurable:

✅ Database table names (auth, activity log)
✅ Database column names (identifier, password, etc.)
✅ API endpoint paths (/auth/login, /records, etc.)
✅ Default admin credentials
✅ Password requirements
✅ JWT token lifetimes
✅ Activity log partition strategy
✅ Soft delete column name
✅ Connection pool settings
✅ All middleware settings

## Configuration Validation

The application validates configuration at startup:

- Required fields (database name, etc.)
- Valid enum values (partition: daily/weekly/monthly)
- Numeric ranges (TTL > 0, etc.)
- Table/column name format

Invalid configuration will cause startup failure with clear error messages.

## Best Practices

1. **Use config.yaml for structure** - Non-sensitive, version-controlled settings
2. **Use .env for secrets** - Never commit, use .env.example as template
3. **Use env vars in production** - Override config.yaml in deployment
4. **Document custom values** - Comment why you changed defaults
5. **Test configuration changes** - Run tests after modifying config
6. **Keep defaults when possible** - Only customize what you need
7. **Use meaningful names** - If customizing table/column names, keep them clear

## Migration from Defaults

If you need to migrate from default names to custom names:

1. **Backup your databases** - Always backup before schema changes
2. **Update config.yaml** - Set new table/column names
3. **Restart application** - New tables will be created with new names
4. **Migrate data** - Copy data from old tables to new tables
5. **Verify** - Test all functionality with new configuration
6. **Drop old tables** - After verification, clean up old tables

## Troubleshooting

### Configuration not loading

- Check file paths (config.yaml, .env)
- Verify YAML syntax (use YAML validator)
- Check environment variable names (must have GO_CRUD_API_ prefix)
- Review startup logs for config errors

### Auth database not created

- Verify authEnabled: true
- Check database credentials
- Ensure user has CREATE DATABASE permission
- Review logs for specific error messages

### Custom routes not working

- Ensure routes start with /
- Check for conflicts with existing routes
- Verify basePath configuration
- Test with curl to isolate issue

### Activity log not recording

- Verify activityLogEnabled: true
- Check activity database was created
- Ensure partition strategy is valid
- Review middleware order in config
