# Contributing to Go-CRUD-API

Thank you for your interest in contributing! This document provides guidelines and instructions for contributing.

## Code of Conduct

Be respectful, inclusive, and professional. We're all here to build something great together.

## How to Contribute

### Reporting Bugs

1. Check if the bug has already been reported in [Issues](https://github.com/YOUR_USERNAME/go-crud-api/issues)
2. If not, create a new issue with:
   - Clear title and description
   - Steps to reproduce
   - Expected vs actual behavior
   - Your environment (OS, Go version, database)
   - Relevant logs or error messages

### Suggesting Features

1. Check [Issues](https://github.com/YOUR_USERNAME/go-crud-api/issues) for existing feature requests
2. Create a new issue with:
   - Clear description of the feature
   - Use case / why it's needed
   - Proposed implementation (if you have ideas)

### Pull Requests

1. **Fork the repository**
   ```bash
   git clone https://github.com/YOUR_USERNAME/go-crud-api.git
   cd go-crud-api
   ```

2. **Create a feature branch**
   ```bash
   git checkout -b feature/your-feature-name
   ```

3. **Make your changes**
   - Write clean, readable code
   - Follow existing code style
   - Add tests for new features
   - Update documentation

4. **Test your changes**
   ```bash
   make test
   ```

5. **Commit with clear messages**
   ```bash
   git commit -m "feat: add support for PostgreSQL arrays"
   ```

   Use conventional commits:
   - `feat:` - New feature
   - `fix:` - Bug fix
   - `docs:` - Documentation changes
   - `test:` - Test changes
   - `refactor:` - Code refactoring
   - `chore:` - Maintenance tasks

6. **Push and create PR**
   ```bash
   git push origin feature/your-feature-name
   ```
   
   Then create a Pull Request on GitHub with:
   - Clear description of changes
   - Link to related issues
   - Screenshots (if UI changes)

## Development Setup

### Prerequisites

- Go 1.21 or higher
- MySQL 5.7+ / PostgreSQL 9.5+ / SQLite 3.16+
- Make (optional, for convenience)

### Setup

1. **Clone and install dependencies**
   ```bash
   git clone https://github.com/YOUR_USERNAME/go-crud-api.git
   cd go-crud-api
   go mod download
   ```

2. **Setup test database**
   ```bash
   mysql -u root -p
   ```
   ```sql
   CREATE DATABASE test_db;
   CREATE USER 'test_user'@'localhost' IDENTIFIED BY 'test_pass';
   GRANT ALL PRIVILEGES ON test_db.* TO 'test_user'@'localhost';
   GRANT ALL PRIVILEGES ON `test_db_%`.* TO 'test_user'@'localhost';
   FLUSH PRIVILEGES;
   ```

3. **Create .env for testing**
   ```bash
   cp .env.example .env
   # Edit .env with your test database credentials
   ```

4. **Run tests**
   ```bash
   make test
   # or
   go test ./...
   ```

5. **Build and run**
   ```bash
   make build
   ./go-crud-api-server
   ```

## Project Structure

```
go-crud-api/
├── cmd/
│   └── server/          # Main application entry point
├── internal/
│   ├── api/             # API initialization
│   ├── auth/            # Authentication & authorization
│   ├── activitylog/     # Activity logging
│   ├── cache/           # Caching layer
│   ├── config/          # Configuration management
│   ├── controller/      # HTTP controllers
│   ├── database/        # Database operations
│   ├── middleware/      # HTTP middleware
│   ├── record/          # Record service
│   └── reqctx/          # Request context
├── test/                # Integration tests
├── testdata/            # Test fixtures
├── examples/            # Usage examples
├── config.yaml          # Default configuration
├── .env.example         # Environment template
└── README.md
```

## Coding Guidelines

### Go Style

- Follow [Effective Go](https://golang.org/doc/effective_go)
- Use `gofmt` for formatting
- Run `golangci-lint` before committing
- Keep functions small and focused
- Write self-documenting code

### Testing

- Write tests for all new features
- Maintain test coverage above 80%
- Use table-driven tests where appropriate
- Test edge cases and error conditions

Example test:
```go
func TestCreateRecord(t *testing.T) {
    tests := []struct {
        name    string
        input   map[string]interface{}
        want    int
        wantErr bool
    }{
        {
            name:  "valid record",
            input: map[string]interface{}{"name": "test"},
            want:  1,
        },
        {
            name:    "missing required field",
            input:   map[string]interface{}{},
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := CreateRecord(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("CreateRecord() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if got != tt.want {
                t.Errorf("CreateRecord() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### Documentation

- Add comments for exported functions
- Update README.md for user-facing changes
- Update CONFIGURATION.md for new config options
- Add examples for new features

### Configuration

When adding new configuration options:

1. Add to `Config` struct in `internal/config/config.go`
2. Add default value in `defaults()` function
3. Add to `setKV()` switch statement
4. Add environment variable mapping in `envVarToKey()`
5. Add to `applyDriverDefaults()` if needed
6. Document in `config.yaml` with comments
7. Document in `CONFIGURATION.md`
8. Add example in `README.md` if user-facing

## Testing

### Run All Tests

```bash
make test
```

### Run Specific Tests

```bash
go test ./test/intensive/... -v -run TestAuth
```

### Run with Coverage

```bash
make test-coverage
```

### Test Against Different Databases

```bash
# MySQL
TEST_DB_DRIVER=mysql go test ./...

# PostgreSQL
TEST_DB_DRIVER=pgsql go test ./...

# SQLite
TEST_DB_DRIVER=sqlite go test ./...
```

## Building

### Build for Current Platform

```bash
make build
```

### Build for All Platforms

```bash
make build-all
```

### Build Docker Image

```bash
make docker-build
```

## Release Process

Releases are automated via GitHub Actions when a tag is pushed:

```bash
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin v1.0.0
```

This triggers:
1. Run all tests
2. Build binaries for all platforms
3. Create Docker images
4. Generate changelog
5. Create GitHub release

## Getting Help

- 💬 [GitHub Discussions](https://github.com/YOUR_USERNAME/go-crud-api/discussions) - Ask questions
- 🐛 [GitHub Issues](https://github.com/YOUR_USERNAME/go-crud-api/issues) - Report bugs
- 📖 [Documentation](https://github.com/YOUR_USERNAME/go-crud-api/wiki) - Read the docs

## Recognition

Contributors are recognized in:
- [CONTRIBUTORS.md](CONTRIBUTORS.md)
- GitHub contributors page
- Release notes

Thank you for contributing! 🎉
