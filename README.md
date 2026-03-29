# Go CRUD API

[![Tests](https://github.com/YOUR_USERNAME/go-crud-api/workflows/Tests/badge.svg)](https://github.com/YOUR_USERNAME/go-crud-api/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/YOUR_USERNAME/go-crud-api)](https://goreportcard.com/report/github.com/YOUR_USERNAME/go-crud-api)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Release](https://img.shields.io/github/release/YOUR_USERNAME/go-crud-api.svg)](https://github.com/YOUR_USERNAME/go-crud-api/releases/latest)

Turn any MySQL database into a full-featured REST API — no coding required. Download the binary, point it at your database, and go.

Inspired by [php-crud-api](https://github.com/mevdschee/php-crud-api).

---

## Features

- **Zero dependencies** — single static binary, nothing to install
- **Instant REST API** — automatic endpoints for every table
- **JWT authentication** — built-in auth with RBAC/ABAC/ACL, auto-creates its own database
- **Activity logging** — full audit trail, partitioned by day/week/month, auto-creates its own database
- **Smart joins** — auto-detects belongsTo, hasMany, HABTM from foreign keys
- **Advanced filtering** — 12 operators (`eq`, `neq`, `cs`, `sw`, `ew`, `lt`, `le`, `gt`, `ge`, `bt`, `in`, `is`) plus negations
- **Batch operations** — create/read/update/delete multiple records in one request
- **OpenAPI 3.0** — auto-generated spec at `/openapi`
- **Soft delete** — configurable, transparent to clients
- **CORS + firewall** — origin allowlist and IP allowlist from plain text files
- **100% configurable** — every table name, column name, and route is overridable

---

## Quick Start

### 1. Download the binary

```bash
# Linux
wget https://github.com/YOUR_USERNAME/go-crud-api/releases/latest/download/go-crud-api-linux-amd64
chmod +x go-crud-api-linux-amd64

# macOS (Apple Silicon)
wget https://github.com/YOUR_USERNAME/go-crud-api/releases/latest/download/go-crud-api-darwin-arm64
chmod +x go-crud-api-darwin-arm64
```

Or build from source:
```bash
git clone https://github.com/YOUR_USERNAME/go-crud-api.git
cd go-crud-api
go build -o go-crud-api ./cmd/server/main.go
```

### 2. Configure

`config.yaml`:
```yaml
driver:   mysql
address:  localhost
port:     3306
database: myapp

authEnabled:        true
activityLogEnabled: true
```

`.env` (secrets only — never commit this):
```bash
GO_CRUD_API_USERNAME=db_user
GO_CRUD_API_PASSWORD=db_pass
GO_CRUD_API_JWT_SECRET=your-secret-key-at-least-32-chars
```

### 3. Run

```bash
./go-crud-api
# Server running at http://localhost:8080
```

That's it. Every table in your database is now a REST endpoint.

---

## API Reference

### CRUD

```bash
GET    /records/{table}        # list with filtering, sorting, pagination
GET    /records/{table}/{id}   # single record (or comma-separated IDs for batch)
POST   /records/{table}        # create (or array for batch create)
PUT    /records/{table}/{id}   # replace
PATCH  /records/{table}/{id}   # atomic increment numeric fields
DELETE /records/{table}/{id}   # delete (or comma-separated IDs for batch)
```

### Filtering

```bash
GET /records/products?filter=price,lt,100
GET /records/products?filter=name,cs,widget
GET /records/products?filter=id,bt,1,50
GET /records/products?filter=status,in,active,pending
GET /records/products?filter1=category,eq,books&filter2=price,lt,20   # AND
```

All operators: `eq` `neq` `lt` `le` `gt` `ge` `bt` `in` `is` `cs` `sw` `ew` — prefix with `n` to negate (`ncs`, `nsw`, etc.)

### Sorting, pagination, columns

```bash
GET /records/users?order=created_at,desc
GET /records/users?page=2,20          # page 2, 20 per page
GET /records/users?include=id,name,email
GET /records/users?exclude=password_hash
```

### Joins

```bash
GET /records/posts?join=users           # belongsTo (post.user_id → users.id)
GET /records/users?join=posts           # hasMany
GET /records/products?join=tags         # HABTM via junction table
GET /records/orders?join=customers,items
```

### Authentication

```bash
POST /auth/login      {"identifier":"admin","password":"changeme"}
POST /auth/register   {"identifier":"user","password":"secret","display_name":"Alice"}
GET  /auth/me         # requires Bearer token
POST /auth/refresh    {"refresh_token":"..."}
POST /auth/logout     {"refresh_token":"..."}
POST /auth/sync       # re-sync permissions after schema changes (admin only)
```

### Other endpoints

```bash
GET /status     # server + database info
GET /openapi    # OpenAPI 3.0 spec
GET /activity-log?from=2026-01-01&to=2026-03-31&limit=100   # admin only
```

---

## Configuration

All options can be set in `config.yaml`, `.env`, or as environment variables (`GO_CRUD_API_*` prefix).

See [CONFIGURATION.md](CONFIGURATION.md) for the full reference (80+ options).

Key options:

| Option | Default | Description |
|--------|---------|-------------|
| `driver` | `mysql` | `mysql`, `pgsql`, `sqlsrv`, `sqlite` |
| `address` | `localhost` | Database host |
| `port` | `3306` | Database port |
| `database` | — | Database name (required) |
| `listenAddr` | `:8080` | HTTP listen address |
| `authEnabled` | `false` | Enable JWT auth system |
| `authRequired` | `false` | Require JWT for all `/records/*` requests |
| `softDelete` | `false` | Soft delete mode |
| `softDeleteColumn` | `is_active` | Column used for soft delete |
| `activityLogEnabled` | `false` | Enable activity logging |
| `activityLogPartition` | `monthly` | `daily`, `weekly`, or `monthly` |

---

## Docker

```bash
docker-compose up -d
# API at http://localhost:8080, MySQL at localhost:3307
```

Or with a custom image:
```bash
docker run -p 8080:8080 \
  -e GO_CRUD_API_USERNAME=user \
  -e GO_CRUD_API_PASSWORD=pass \
  -e GO_CRUD_API_DATABASE=mydb \
  -e GO_CRUD_API_JWT_SECRET=secret \
  -v $(pwd)/config.yaml:/app/config.yaml:ro \
  ghcr.io/YOUR_USERNAME/go-crud-api:latest
```

---

## Documentation

- [QUICKSTART.md](QUICKSTART.md) — step-by-step setup guide
- [CONFIGURATION.md](CONFIGURATION.md) — all configuration options
- [DEPLOYMENT.md](DEPLOYMENT.md) — production deployment (systemd, Docker, Kubernetes)
- [CONTRIBUTING.md](CONTRIBUTING.md) — how to contribute
- [SECURITY.md](SECURITY.md) — security policy

---

## Contributing

PRs and issues are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

MIT — see [LICENSE](LICENSE).
