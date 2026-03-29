# Project Structure

This document describes the organization of the Go-CRUD-API codebase.

## Directory Layout

```
go-crud-api/
├── .github/
│   └── workflows/           # GitHub Actions CI/CD
│       ├── release.yml      # Automated releases
│       └── test.yml         # Automated testing
│
├── cmd/
│   └── server/
│       └── main.go          # Application entry point
│
├── internal/                # Private application code
│   ├── activitylog/         # Activity logging system
│   │   └── activitylog.go   # Partitioned log tables
│   │
│   ├── api/                 # API initialization
│   │   └── api.go           # Wire up all components
│   │
│   ├── auth/                # Authentication & authorization
│   │   ├── db.go            # Auth database operations
│   │   ├── enforcer.go      # RBAC/ABAC/ACL enforcement
│   │   ├── jwt.go           # JWT token service
│   │   ├── schema.go        # Auth database schema (deprecated)
│   │   └── sync.go          # Schema sync logic
│   │
│   ├── cache/               # Caching layer
│   │   └── cache.go         # Cache interface
│   │
│   ├── config/              # Configuration management
│   │   └── config.go        # Config loading & validation
│   │
│   ├── controller/          # HTTP controllers
│   │   ├── activitylog.go   # Activity log query endpoint
│   │   ├── auth.go          # Auth endpoints (login, register, etc.)
│   │   ├── errors.go        # Error codes & messages
│   │   ├── openapi.go       # OpenAPI spec generation
│   │   ├── records.go       # CRUD operations
│   │   ├── responder.go     # HTTP response helper
│   │   ├── status.go        # Health check endpoint
│   │   └── sync.go          # Schema sync endpoint
│   │
│   ├── database/            # Database operations
│   │   ├── conditions.go    # Query condition builder
│   │   ├── db.go            # Core database operations
│   │   ├── mapper.go        # Table/column name mapping
│   │   ├── reflection.go    # Database schema reflection
│   │   └── typeconverter.go # Type conversion utilities
│   │
│   ├── middleware/          # HTTP middleware
│   │   ├── activitymw.go    # Activity logging middleware
│   │   ├── apikey.go        # API key authentication
│   │   ├── authmw.go        # JWT authentication
│   │   ├── authorization.go # Authorization checks
│   │   ├── cors.go          # CORS headers
│   │   ├── firewall.go      # IP allowlist
│   │   ├── joinlimits.go    # Join depth/count limits
│   │   └── pagelimits.go    # Pagination limits
│   │
│   ├── record/              # Record service
│   │   └── service.go       # Business logic for records
│   │
│   └── reqctx/              # Request context
│       └── reqctx.go        # Context keys & helpers
│
├── scripts/                 # Build & deployment scripts
│   ├── build-release.sh     # Build for all platforms
│   └── install.sh           # One-line installer
│
├── test/                    # Test suites
│   ├── authtest/            # Auth-specific tests
│   │   └── auth_test.go     # Isolated auth tests
│   ├── intensive/           # Comprehensive tests
│   │   ├── authrequired_test.go  # Auth required mode tests
│   │   ├── intensive_test.go     # Full feature tests
│   │   └── security_test.go      # Security & error tests
│   ├── bigtest_test.go      # 70-table schema tests
│   └── integration_test.go  # Basic integration tests
│
├── testdata/                # Test fixtures
│   ├── bigschema.sql        # 70-table e-commerce schema
│   ├── bigseed.sql          # Seed data for big schema
│   ├── schema.sql           # Basic test schema
│   ├── testapp_schema.sql   # Test app schema
│   └── testapp_seed.sql     # Test app seed data
│
├── .env.example             # Environment template
├── .gitignore               # Git ignore rules
├── .goreleaser.yml          # Release automation config
├── CHANGELOG.md             # Version history
├── CONFIGURATION.md         # Configuration reference
├── CONTRIBUTING.md          # Contributor guide
├── config.yaml              # Default configuration
├── cors.txt                 # CORS allowed origins
├── DEPLOYMENT.md            # Deployment guide
├── docker-compose.yml       # Docker Compose setup
├── Dockerfile               # Container definition
├── firewall.txt             # IP allowlist
├── go.mod                   # Go module definition
├── go.sum                   # Go module checksums
├── LICENSE                  # MIT License
├── Makefile                 # Build commands
├── PROJECT_STRUCTURE.md     # This file
├── QUICKSTART.md            # Quick start guide
├── README.md                # Main documentation
├── RELEASE_CHECKLIST.md     # Release process
└── SECURITY.md              # Security policy

```

## Key Components

### Entry Point
- `cmd/server/main.go` - Loads config, initializes API, starts HTTP server

### Core API
- `internal/api/api.go` - Wires up all components, middleware, and routes

### Database Layer
- `internal/database/` - Database abstraction, reflection, query building
- `internal/record/` - Business logic for CRUD operations

### Controllers
- `internal/controller/` - HTTP handlers for all endpoints
- Each controller handles one logical group (records, auth, status, etc.)

### Middleware
- `internal/middleware/` - HTTP middleware for cross-cutting concerns
- Applied in order: firewall → cors → auth → activity → controllers

### Authentication
- `internal/auth/` - Complete auth system with auto-created database
- JWT tokens, bcrypt passwords, RBAC/ABAC/ACL

### Activity Logging
- `internal/activitylog/` - Audit trail with partitioned tables
- Async logging for performance

### Configuration
- `internal/config/` - Unified config system
- Priority: defaults → yaml → .env → OS env → CLI flags

## Code Organization Principles

### 1. Internal Package
All application code is in `internal/` to prevent external imports.

### 2. Single Responsibility
Each package has one clear purpose:
- `auth` - Authentication only
- `activitylog` - Logging only
- `controller` - HTTP handling only
- `database` - Database operations only

### 3. Dependency Direction
```
main.go
  ↓
api.go
  ↓
controllers → middleware → services → database
```

### 4. Configuration
All components receive configuration, never read it directly.

### 5. Testing
- Unit tests alongside code
- Integration tests in `test/`
- Test fixtures in `testdata/`

## File Naming Conventions

- `*_test.go` - Test files
- `*.go` - Go source files
- `*.yaml` / `*.yml` - YAML configuration
- `*.md` - Markdown documentation
- `*.sh` - Shell scripts
- `*.sql` - SQL fixtures

## Import Paths

All internal imports use:
```go
import "github.com/go-crud-api/internal/..."
```

Update `go.mod` module path when forking.

## Adding New Features

### 1. New Controller

```go
// internal/controller/myfeature.go
package controller

type MyFeatureController struct {
    responder *Responder
}

func NewMyFeatureController(responder *Responder) *MyFeatureController {
    return &MyFeatureController{responder: responder}
}

func (c *MyFeatureController) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    // Handle request
}
```

Register in `internal/api/api.go`:
```go
mux.Handle(basePath+"/myfeature", myFeatureController)
```

### 2. New Middleware

```go
// internal/middleware/myfeature.go
package middleware

type MyFeatureMiddleware struct {
    // config
}

func NewMyFeatureMiddleware(cfg *config.Config) *MyFeatureMiddleware {
    return &MyFeatureMiddleware{}
}

func (m *MyFeatureMiddleware) Handle(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Pre-processing
        next.ServeHTTP(w, r)
        // Post-processing
    })
}
```

Register in `internal/api/api.go` middleware stack.

### 3. New Configuration Option

1. Add to `Config` struct in `internal/config/config.go`
2. Add default in `defaults()` function
3. Add to `setKV()` switch
4. Add env var mapping in `envVarToKey()`
5. Document in `config.yaml`
6. Document in `CONFIGURATION.md`

### 4. New Test

```go
// test/myfeature_test.go
package test

func TestMyFeature(t *testing.T) {
    // Setup
    // Execute
    // Assert
}
```

## Code Style

### Formatting
- Use `gofmt` (automatic)
- Use `goimports` for imports
- Follow [Effective Go](https://golang.org/doc/effective_go)

### Naming
- Exported: `PascalCase`
- Unexported: `camelCase`
- Constants: `PascalCase` or `SCREAMING_SNAKE_CASE`
- Interfaces: `-er` suffix (e.g., `Handler`, `Responder`)

### Comments
- Exported functions: Full sentence starting with function name
- Unexported: Brief description
- Complex logic: Explain why, not what

### Error Handling
- Always check errors
- Wrap errors with context: `fmt.Errorf("context: %w", err)`
- Return errors, don't panic (except in init/main)

## Dependencies

Minimal external dependencies:
- `golang.org/x/crypto/bcrypt` - Password hashing
- `github.com/golang-jwt/jwt/v5` - JWT tokens
- `gopkg.in/yaml.v3` - YAML parsing
- Database drivers (mysql, postgres, etc.)

## Performance Considerations

### Database
- Connection pooling configured
- Prepared statements for all queries
- Single query per join level
- Batch operations use transactions

### Memory
- Streaming responses for large datasets
- Async activity logging
- Configurable page limits

### Concurrency
- HTTP server handles concurrent requests
- Database pool manages concurrent connections
- Activity logger uses goroutines

## Security Layers

1. **Input Validation** - Type checking, length limits
2. **SQL Injection** - Parameterized queries only
3. **Authentication** - JWT with bcrypt passwords
4. **Authorization** - RBAC/ABAC/ACL enforcement
5. **Firewall** - IP allowlist
6. **CORS** - Origin restrictions
7. **Rate Limiting** - Page/join limits
8. **Audit Trail** - Activity logging

## Maintenance

### Regular Tasks
- Update dependencies monthly
- Review security advisories weekly
- Triage issues daily
- Release patches as needed

### Before Each Release
- Run full test suite
- Update CHANGELOG.md
- Update version numbers
- Test on all supported platforms
- Verify documentation is current

## Resources

- [Go Documentation](https://golang.org/doc/)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Effective Go](https://golang.org/doc/effective_go)
- [Go Proverbs](https://go-proverbs.github.io/)
