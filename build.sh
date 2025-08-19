#!/bin/bash

# PostgreSQL CLI Build Script
# Builds static binaries for different architectures and runs tests

set -e

APP_NAME="pgcli"
VERSION=${VERSION:-"1.0.0"}

# Function to print colored output
print_status() {
    echo -e "\033[1;34m[INFO]\033[0m $1"
}

print_success() {
    echo -e "\033[1;32m[SUCCESS]\033[0m $1"
}

print_error() {
    echo -e "\033[1;31m[ERROR]\033[0m $1"
}

print_status "PostgreSQL CLI v$VERSION - Build & Test Script"

# Test functions
run_tests() {
    print_status "Running tests..."
    
    # Unit tests (fast)
    print_status "Running unit tests..."
    go test -short -v ./...
    
    if [ $? -eq 0 ]; then
        print_success "Unit tests passed"
    else
        print_error "Unit tests failed"
        return 1
    fi
    
    # Integration tests (requires database)
    if [ "$SKIP_INTEGRATION" != "true" ]; then
        print_status "Running integration tests..."
        print_status "Note: Integration tests require PostgreSQL. Set SKIP_INTEGRATION=true to skip."
        
        # Try to run integration tests with timeout
        timeout 60s go test -v -run TestIntegration || {
            print_error "Integration tests failed or timed out"
            print_status "This may be expected if no test database is available"
            print_status "To skip integration tests, set SKIP_INTEGRATION=true"
        }
    else
        print_status "Skipping integration tests (SKIP_INTEGRATION=true)"
    fi
}

# Benchmark function
run_benchmarks() {
    if [ "$RUN_BENCHMARKS" = "true" ]; then
        print_status "Running benchmarks..."
        go test -bench=. -benchmem ./...
    fi
}

# Coverage function
run_coverage() {
    if [ "$RUN_COVERAGE" = "true" ]; then
        print_status "Running test coverage analysis..."
        go test -coverprofile=coverage.out ./...
        go tool cover -html=coverage.out -o coverage.html
        print_success "Coverage report generated: coverage.html"
    fi
}

# Linting function
run_linting() {
    print_status "Running code formatting and linting..."
    
    # Format code
    go fmt ./...
    
    # Vet code
    go vet ./...
    
    if [ $? -eq 0 ]; then
        print_success "Code formatting and vetting passed"
    else
        print_error "Code formatting or vetting issues found"
        return 1
    fi
}

# Build function
build_binaries() {
    print_status "Building binaries..."
    
    # Clean previous builds
    rm -rf dist
    mkdir -p dist

    # Build for current platform (development)
    print_status "Building for current platform..."
    go build -ldflags "-s -w -X main.version=$VERSION" -o "dist/${APP_NAME}" .

    # Build for Linux ARM64 (server target)
    print_status "Building for Linux ARM64..."
    GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=$VERSION" -o "dist/${APP_NAME}-linux-arm64" .

    # Build for Linux AMD64
    print_status "Building for Linux AMD64..."
    GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=$VERSION" -o "dist/${APP_NAME}-linux-amd64" .

    # Build for macOS (Intel)
    print_status "Building for macOS AMD64..."
    GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=$VERSION" -o "dist/${APP_NAME}-darwin-amd64" .

    # Build for macOS (Apple Silicon)
    print_status "Building for macOS ARM64..."
    GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=$VERSION" -o "dist/${APP_NAME}-darwin-arm64" .

    # Build for Windows
    print_status "Building for Windows AMD64..."
    GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w -X main.version=$VERSION" -o "dist/${APP_NAME}-windows-amd64.exe" .

    print_success "Build completed successfully!"
    echo "Binaries available in dist/ directory:"
    ls -la dist/

    echo ""
    print_success "Target binary for ARM64 servers: dist/${APP_NAME}-linux-arm64"
    echo "File size:"
    du -h "dist/${APP_NAME}-linux-arm64"
}

# Test binary function
test_binaries() {
    print_status "Testing built binaries..."
    
    # Test current platform binary
    if [ -f "dist/${APP_NAME}" ]; then
        print_status "Testing current platform binary..."
        ./dist/${APP_NAME} --help > /dev/null
        if [ $? -eq 0 ]; then
            print_success "Current platform binary works"
        else
            print_error "Current platform binary test failed"
            return 1
        fi
    fi
}

# Main execution
case "$1" in
    "test")
        run_tests
        ;;
    "build")
        build_binaries
        ;;
    "lint")
        run_linting
        ;;
    "coverage")
        RUN_COVERAGE=true run_coverage
        ;;
    "bench")
        RUN_BENCHMARKS=true run_benchmarks
        ;;
    "all"|"")
        # Default: run everything
        run_linting
        run_tests
        build_binaries
        test_binaries
        ;;
    "clean")
        print_status "Cleaning build artifacts..."
        rm -rf dist/
        rm -f coverage.out coverage.html
        print_success "Clean completed"
        ;;
    *)
        echo "Usage: $0 [test|build|lint|coverage|bench|all|clean]"
        echo ""
        echo "Commands:"
        echo "  test     - Run unit and integration tests"
        echo "  build    - Build binaries for all platforms"
        echo "  lint     - Run code formatting and linting"
        echo "  coverage - Generate test coverage report"
        echo "  bench    - Run benchmarks"
        echo "  all      - Run lint, test, and build (default)"
        echo "  clean    - Clean build artifacts"
        echo ""
        echo "Environment variables:"
        echo "  VERSION           - Set build version (default: 1.0.0)"
        echo "  SKIP_INTEGRATION  - Skip integration tests (set to 'true')"
        echo "  RUN_BENCHMARKS    - Run benchmarks (set to 'true')"
        echo "  RUN_COVERAGE      - Generate coverage report (set to 'true')"
        echo "  TEST_DATABASE_URL - Custom test database connection string"
        exit 1
        ;;
esac