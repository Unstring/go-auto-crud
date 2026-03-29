# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Initial release preparation

## [1.0.0] - 2024-03-29

### Added
- Full CRUD operations (GET, POST, PUT, DELETE, PATCH)
- Automatic REST endpoints for all database tables
- 18+ filter operators (eq, neq, cs, sw, ew, lt, gt, bt, in, is, etc.)
- Multiple filters with AND/OR logic
- Column selection (include/exclude)
- Multi-column ordering
- Pagination with total count
- Batch operations (create, read, update, delete multiple records)
- Smart joins with automatic relation detection
  - belongsTo relationships
  - hasMany relationships
  - hasAndBelongsToMany (HABTM) relationships
- Single database query per join level (optimized)
- OpenAPI 3.0 specification generation
- Status endpoint for health checks
- JWT-based authentication system
  - Login, register, logout, refresh endpoints
  - Access tokens (1 hour default TTL)
  - Refresh tokens (7 days default TTL)
  - Token rotation on refresh
  - Token revocation support
- Authorization system
  - RBAC (Role-Based Access Control)
  - ABAC (Attribute-Based Access Control)
  - ACL (Access Control Lists)
  - Row-level security with SQL conditions
- Activity logging system
  - Automatic audit trail of all operations
  - Partitioned tables (daily/weekly/monthly)
  - Query endpoint for log analysis
  - Async logging for performance
- Auto-created auth database with 7 tables
- Auto-created activity log database with partitioned tables
- Default roles: superadmin, admin, user, readonly, public
- Default admin user (admin/changeme)
- Schema sync endpoint for permission updates
- CORS middleware with configurable origins
- Firewall middleware with IP allowlist
- Soft delete support
- Connection pool configuration
- 100% configurable (80+ configuration options)
  - All table names configurable
  - All column names configurable
  - All route paths configurable
  - All default values configurable
- Configuration via YAML, .env, environment variables, or CLI flags
- Support for MySQL, PostgreSQL, SQLite, SQL Server
- Docker support with pre-built images
- Kubernetes deployment manifests
- Comprehensive test suite (176 tests)

### Documentation
- README.md with quick start and examples
- QUICKSTART.md for 5-minute setup
- CONFIGURATION.md with all options documented
- DEPLOYMENT.md for production deployment
- CONTRIBUTING.md for contributors
- SECURITY.md for security policy
- RELEASE_CHECKLIST.md for maintainers

### Build & Release
- Makefile with common commands
- GoReleaser configuration for multi-platform builds
- GitHub Actions for CI/CD
- Automated releases for Linux, macOS, Windows (amd64, arm64)
- Docker images for amd64 and arm64
- Installation script for easy setup

## [0.1.0] - Development

### Added
- Initial development version
- Core CRUD functionality
- Basic authentication
- Database reflection

---

## Release Notes

### v1.0.0 - Initial Release

This is the first stable release of Go-CRUD-API!

**Highlights:**
- Zero dependencies - single binary deployment
- Instant REST API for any database
- Enterprise features included (auth, logging, RBAC)
- 100% configurable - no hardcoded values
- Production-ready with comprehensive tests

**Breaking Changes:**
- None (initial release)

**Migration Guide:**
- None (initial release)

**Known Issues:**
- None

**Upgrade Instructions:**
- Download binary for your platform
- Copy config.yaml and .env.example
- Configure your database
- Run the binary

---

## Version History

- **v1.0.0** (2024-03-29) - Initial stable release
- **v0.1.0** (2024-03-26) - Development version

---

## Future Roadmap

### v1.1.0 (Planned)
- [ ] GraphQL support
- [ ] WebSocket support for real-time updates
- [ ] Built-in caching (Redis, Memcached)
- [ ] Rate limiting middleware
- [ ] Request validation middleware
- [ ] Response transformation hooks
- [ ] Custom middleware support
- [ ] Plugin system

### v1.2.0 (Planned)
- [ ] Multi-database support (connect to multiple databases)
- [ ] Database migration tools
- [ ] Backup/restore endpoints
- [ ] Bulk import/export (CSV, JSON)
- [ ] Full-text search
- [ ] Aggregation queries (sum, avg, count, etc.)
- [ ] Stored procedure support

### v2.0.0 (Future)
- [ ] Admin UI (web-based management)
- [ ] API versioning
- [ ] Webhook support
- [ ] Event streaming
- [ ] Advanced caching strategies
- [ ] Distributed tracing
- [ ] Metrics and monitoring dashboard

---

**Note:** Dates and features in the roadmap are subject to change based on community feedback and priorities.

[Unreleased]: https://github.com/YOUR_USERNAME/go-crud-api/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/YOUR_USERNAME/go-crud-api/releases/tag/v1.0.0
[0.1.0]: https://github.com/YOUR_USERNAME/go-crud-api/releases/tag/v0.1.0
