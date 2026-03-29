# Makefile for Go-CRUD-API

.PHONY: help build build-all test clean install run docker-build docker-run release

# Default target
help:
	@echo "Go-CRUD-API - Makefile commands:"
	@echo ""
	@echo "  make build        - Build binary for current platform"
	@echo "  make build-all    - Build binaries for all platforms"
	@echo "  make test         - Run all tests"
	@echo "  make test-verbose - Run tests with verbose output"
	@echo "  make clean        - Remove build artifacts"
	@echo "  make install      - Install binary to /usr/local/bin"
	@echo "  make run          - Build and run the server"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-run   - Run in Docker with docker-compose"
	@echo "  make release      - Create release with goreleaser"
	@echo ""

# Build for current platform
build:
	@echo "Building go-crud-api..."
	@go build -o go-crud-api-server ./cmd/server/main.go
	@echo "✓ Binary created: go-crud-api-server"

# Build for all platforms
build-all:
	@echo "Building for all platforms..."
	@mkdir -p dist
	
	@echo "Building for Linux (amd64)..."
	@GOOS=linux GOARCH=amd64 go build -o dist/go-crud-api-linux-amd64 ./cmd/server/main.go
	
	@echo "Building for Linux (arm64)..."
	@GOOS=linux GOARCH=arm64 go build -o dist/go-crud-api-linux-arm64 ./cmd/server/main.go
	
	@echo "Building for macOS (amd64)..."
	@GOOS=darwin GOARCH=amd64 go build -o dist/go-crud-api-darwin-amd64 ./cmd/server/main.go
	
	@echo "Building for macOS (arm64)..."
	@GOOS=darwin GOARCH=arm64 go build -o dist/go-crud-api-darwin-arm64 ./cmd/server/main.go
	
	@echo "Building for Windows (amd64)..."
	@GOOS=windows GOARCH=amd64 go build -o dist/go-crud-api-windows-amd64.exe ./cmd/server/main.go
	
	@echo "✓ All binaries created in dist/"

# Run tests
test:
	@echo "Running tests..."
	@go test ./... -count=1

# Run tests with verbose output
test-verbose:
	@echo "Running tests (verbose)..."
	@go test -v ./... -count=1

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	@go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...
	@go tool cover -html=coverage.txt -o coverage.html
	@echo "✓ Coverage report: coverage.html"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -f go-crud-api-server
	@rm -rf dist/
	@rm -f coverage.txt coverage.html
	@echo "✓ Clean complete"

# Install to system
install: build
	@echo "Installing to /usr/local/bin..."
	@sudo cp go-crud-api-server /usr/local/bin/go-crud-api
	@sudo chmod +x /usr/local/bin/go-crud-api
	@echo "✓ Installed: /usr/local/bin/go-crud-api"

# Build and run
run: build
	@echo "Starting server..."
	@./go-crud-api-server

# Docker build
docker-build:
	@echo "Building Docker image..."
	@docker build -t go-crud-api:latest .
	@echo "✓ Docker image built: go-crud-api:latest"

# Docker run with compose
docker-run:
	@echo "Starting with docker-compose..."
	@docker-compose up -d
	@echo "✓ Server running at http://localhost:8080"
	@echo "  MySQL running at localhost:3307"

# Docker stop
docker-stop:
	@echo "Stopping docker-compose..."
	@docker-compose down
	@echo "✓ Stopped"

# Create release with goreleaser
release:
	@echo "Creating release..."
	@goreleaser release --clean
	@echo "✓ Release created"

# Create snapshot release (for testing)
snapshot:
	@echo "Creating snapshot release..."
	@goreleaser release --snapshot --clean
	@echo "✓ Snapshot created in dist/"

# Format code
fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@echo "✓ Code formatted"

# Lint code
lint:
	@echo "Linting code..."
	@golangci-lint run
	@echo "✓ Lint complete"

# Update dependencies
deps:
	@echo "Updating dependencies..."
	@go mod tidy
	@go mod download
	@echo "✓ Dependencies updated"

# Generate documentation
docs:
	@echo "Generating documentation..."
	@godoc -http=:6060
	@echo "✓ Documentation server running at http://localhost:6060"

# Quick setup for development
dev-setup:
	@echo "Setting up development environment..."
	@cp .env.example .env
	@echo "✓ Created .env file (edit with your database credentials)"
	@echo "✓ Run 'make run' to start the server"
