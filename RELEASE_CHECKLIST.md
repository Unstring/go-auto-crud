# Release Checklist

Before making your first open source release, complete these steps:

## Pre-Release

### 1. Code Quality
- [x] All tests passing (`make test`)
- [x] Code formatted (`go fmt ./...`)
- [x] No hardcoded values (everything configurable)
- [x] Documentation complete
- [ ] Run linter (`golangci-lint run`)
- [ ] Security audit (`gosec ./...`)

### 2. Documentation
- [x] README.md with quick start
- [x] QUICKSTART.md for new users
- [x] CONFIGURATION.md with all options
- [x] DEPLOYMENT.md for production
- [x] CONTRIBUTING.md for contributors
- [x] LICENSE file (MIT)
- [x] Code of Conduct (optional)

### 3. Configuration Files
- [x] config.yaml with sensible defaults
- [x] .env.example with all variables
- [x] .gitignore to prevent committing secrets
- [x] cors.txt example
- [x] firewall.txt example

### 4. Build System
- [x] Makefile with common commands
- [x] .goreleaser.yml for releases
- [x] GitHub Actions for CI/CD
- [x] Dockerfile for containers
- [x] docker-compose.yml for easy setup

### 5. Repository Setup
- [ ] Create GitHub repository
- [ ] Add repository description
- [ ] Add topics/tags (go, rest-api, crud, mysql, postgresql)
- [ ] Enable GitHub Discussions
- [ ] Enable GitHub Issues
- [ ] Add repository banner/logo (optional)
- [ ] Setup branch protection rules

### 6. Update Placeholders
Replace `YOUR_USERNAME` in these files:
- [ ] README.md
- [ ] QUICKSTART.md
- [ ] DEPLOYMENT.md
- [ ] CONTRIBUTING.md
- [ ] .goreleaser.yml
- [ ] .github/workflows/release.yml
- [ ] scripts/install.sh
- [ ] scripts/build-release.sh

### 7. Security
- [ ] Change default admin password in docs
- [ ] Generate strong JWT secret example
- [ ] Add security policy (SECURITY.md)
- [ ] Setup Dependabot for dependency updates
- [ ] Enable GitHub security advisories

## First Release

### 1. Version Tag
```bash
git tag -a v1.0.0 -m "Initial release v1.0.0"
git push origin v1.0.0
```

### 2. GitHub Release
- [ ] Create release from tag
- [ ] Write release notes
- [ ] Upload binaries (automated via GitHub Actions)
- [ ] Verify download links work

### 3. Docker Images
- [ ] Push to GitHub Container Registry
- [ ] Push to Docker Hub (optional)
- [ ] Verify images work

### 4. Documentation
- [ ] Update README with actual release links
- [ ] Add badges (build status, coverage, etc.)
- [ ] Create GitHub Wiki (optional)
- [ ] Add examples directory

### 5. Community
- [ ] Announce on social media
- [ ] Post on Reddit (r/golang, r/programming)
- [ ] Submit to awesome-go list
- [ ] Create project website (optional)

## Post-Release

### 1. Monitoring
- [ ] Setup GitHub notifications
- [ ] Monitor issues and discussions
- [ ] Respond to community feedback

### 2. Maintenance
- [ ] Setup automated dependency updates
- [ ] Plan roadmap for next version
- [ ] Triage and label issues
- [ ] Review and merge pull requests

### 3. Marketing
- [ ] Write blog post about the project
- [ ] Create demo video
- [ ] Add to package managers (Homebrew, etc.)
- [ ] Submit to product hunt (optional)

## Ongoing

### For Each Release
1. Update CHANGELOG.md
2. Bump version in code
3. Run full test suite
4. Create git tag
5. Push tag (triggers automated release)
6. Verify release artifacts
7. Update documentation
8. Announce release

### Monthly
- Review and close stale issues
- Update dependencies
- Check security advisories
- Review analytics/usage

### Quarterly
- Major version planning
- Community survey
- Documentation review
- Performance benchmarks

## Quick Commands

```bash
# Run all tests
make test

# Build for all platforms
make build-all

# Create release (manual)
./scripts/build-release.sh v1.0.0

# Test Docker build
make docker-build

# Format code
go fmt ./...

# Run linter
golangci-lint run

# Security check
gosec ./...

# Update dependencies
go get -u ./...
go mod tidy

# Generate coverage report
make test-coverage
```

## Release Announcement Template

```markdown
# Go-CRUD-API v1.0.0 Released! 🎉

Turn any MySQL/PostgreSQL/SQLite database into a REST API in seconds!

## What's New

- Full CRUD operations with automatic endpoints
- Built-in JWT authentication with RBAC/ABAC/ACL
- Activity logging with partitioned tables
- Smart joins with automatic relation detection
- 18+ filter operators with AND/OR logic
- Batch operations support
- OpenAPI 3.0 documentation
- 100% configurable (no hardcoded values)

## Quick Start

Download the binary for your platform:
- Linux: [go-crud-api-linux-amd64](link)
- macOS: [go-crud-api-darwin-amd64](link)
- Windows: [go-crud-api-windows-amd64.exe](link)

Or use Docker:
```bash
docker run -p 8080:8080 ghcr.io/YOUR_USERNAME/go-crud-api:latest
```

## Documentation

- [Quick Start Guide](link)
- [Configuration Reference](link)
- [Deployment Guide](link)

## Feedback

We'd love to hear from you! Open an issue or start a discussion.

⭐ Star the repo if you find it useful!
```

## Success Metrics

Track these to measure project success:

- GitHub stars
- Downloads/releases
- Docker pulls
- Issues opened/closed
- Pull requests merged
- Contributors
- Community discussions
- Documentation views

## Resources

- [Semantic Versioning](https://semver.org/)
- [Keep a Changelog](https://keepachangelog.com/)
- [Conventional Commits](https://www.conventionalcommits.org/)
- [GitHub Docs](https://docs.github.com/)
- [Go Release Best Practices](https://goreleaser.com/quick-start/)
