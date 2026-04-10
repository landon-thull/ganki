.PHONY: all test test-verbose test-race lint lint-fix security tidy tidy-all clean build help

# Default target
all: test lint

#########################################
# Development
#########################################

# Install dependencies
tidy:
	go mod tidy
	go mod download

# Clean up dependencies
tidy-all: tidy
	go clean -modcache

#########################################
# Testing
#########################################

# Run all tests
test:
	go test ./...

# Run tests with verbose output
test-verbose:
	go test -v ./...

# Run tests with race detection
test-race:
	go test -race ./...

# Run tests with coverage
test-cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

#########################################
# Linting & Security
#########################################

# Run linter (installs if needed)
lint:
	@command -v golangci-lint >/dev/null 2>&1 || go install github.com/golangci/golangci-lint/cmd/golangci-lint@v2.3.0
	golangci-lint run ./...

# Fix linting issues automatically
lint-fix:
	@command -v golangci-lint >/dev/null 2>&1 || go install github.com/golangci/golangci-lint/cmd/golangci-lint@v2.3.0
	golangci-lint run ./... --fix

# Run security scan
security:
	@command -v gosec >/dev/null 2>&1 || go install github.com/securego/gosec/v2/cmd/gosec@latest
	gosec -no-fail ./...

#########################################
# Build
#########################################

# Build the library
build:
	go build ./...

# Run go vet
vet:
	go vet ./...

#########################################
# Cleanup
#########################################

# Remove build artifacts
clean:
	rm -f coverage.out
	go clean

#########################################
# Help
#########################################

help:
	@echo "Available targets:"
	@echo "  tidy        - Tidy Go modules (download dependencies)"
	@echo "  tidy-all    - Clean module cache and tidy"
	@echo "  test        - Run all tests"
	@echo "  test-verbose - Run tests with verbose output"
	@echo "  test-race   - Run tests with race detection"
	@echo "  test-cover  - Run tests with coverage report"
	@echo "  lint        - Run golangci-lint"
	@echo "  lint-fix    - Fix linting issues automatically"
	@echo "  security    - Run gosec security scan"
	@echo "  build       - Build the library"
	@echo "  vet         - Run go vet"
	@echo "  clean       - Remove build artifacts"
	@echo "  help        - Show this help message"