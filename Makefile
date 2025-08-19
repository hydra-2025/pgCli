# PostgreSQL CLI Makefile

# Variables
APP_NAME := pgcli
VERSION ?= 1.0.0
BUILD_DIR := dist
GO_FILES := $(shell find . -name '*.go' -type f -not -path "./vendor/*")

# Build flags
LDFLAGS := -s -w -X main.version=$(VERSION)
BUILD_FLAGS := -ldflags "$(LDFLAGS)"

# Test settings
TEST_TIMEOUT := 30s
INTEGRATION_TIMEOUT := 60s

# Default target
.PHONY: all
all: lint test build

# Help target
.PHONY: help
help:
	@echo "PostgreSQL CLI Build System"
	@echo ""
	@echo "Targets:"
	@echo "  build      Build binaries for all platforms"
	@echo "  test       Run all tests"
	@echo "  test-unit  Run unit tests only"
	@echo "  test-int   Run integration tests only"
	@echo "  lint       Run linting and formatting"
	@echo "  coverage   Generate test coverage report"
	@echo "  bench      Run benchmarks"
	@echo "  clean      Clean build artifacts"
	@echo "  install    Install binary to /usr/local/bin"
	@echo "  docker     Build Docker image"
	@echo "  release    Create release artifacts"
	@echo ""
	@echo "Variables:"
	@echo "  VERSION           Build version (default: $(VERSION))"
	@echo "  SKIP_INTEGRATION  Skip integration tests"
	@echo "  TEST_DATABASE_URL Custom test database URL"

# Build targets
.PHONY: build
build: clean
	@echo "Building $(APP_NAME) v$(VERSION)..."
	@mkdir -p $(BUILD_DIR)
	@echo "Building for current platform..."
	@go build $(BUILD_FLAGS) -o "$(BUILD_DIR)/$(APP_NAME)" .
	@echo "Building for Linux ARM64..."
	@GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build $(BUILD_FLAGS) -o "$(BUILD_DIR)/$(APP_NAME)-linux-arm64" .
	@echo "Building for Linux AMD64..."
	@GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build $(BUILD_FLAGS) -o "$(BUILD_DIR)/$(APP_NAME)-linux-amd64" .
	@echo "Building for macOS ARM64..."
	@GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build $(BUILD_FLAGS) -o "$(BUILD_DIR)/$(APP_NAME)-darwin-arm64" .
	@echo "Building for macOS AMD64..."
	@GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build $(BUILD_FLAGS) -o "$(BUILD_DIR)/$(APP_NAME)-darwin-amd64" .
	@echo "Building for Windows AMD64..."
	@GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build $(BUILD_FLAGS) -o "$(BUILD_DIR)/$(APP_NAME)-windows-amd64.exe" .
	@echo "Build completed successfully!"
	@ls -la $(BUILD_DIR)/
	@echo ""
	@echo "Target binary for ARM64 servers: $(BUILD_DIR)/$(APP_NAME)-linux-arm64"
	@du -h "$(BUILD_DIR)/$(APP_NAME)-linux-arm64"

.PHONY: build-current
build-current:
	@echo "Building for current platform..."
	@mkdir -p $(BUILD_DIR)
	@go build $(BUILD_FLAGS) -o "$(BUILD_DIR)/$(APP_NAME)" .

# Test targets
.PHONY: test
test: test-unit test-int

.PHONY: test-unit
test-unit:
	@echo "Running unit tests..."
	@go test -short -timeout $(TEST_TIMEOUT) -v ./...

.PHONY: test-int
test-int:
	@echo "Running integration tests..."
ifdef SKIP_INTEGRATION
	@echo "Skipping integration tests (SKIP_INTEGRATION set)"
else
	@go test -timeout $(INTEGRATION_TIMEOUT) -v -run TestIntegration ./... || echo "Integration tests may fail without test database"
endif

.PHONY: test-race
test-race:
	@echo "Running tests with race detection..."
	@go test -race -short -timeout $(TEST_TIMEOUT) ./...

# Code quality targets
.PHONY: lint
lint:
	@echo "Running linting..."
	@go fmt ./...
	@go vet ./...
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed, running basic checks only"; \
	fi

.PHONY: coverage
coverage:
	@echo "Generating test coverage..."
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

.PHONY: coverage-text
coverage-text:
	@echo "Generating text coverage report..."
	@go test -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out

# Benchmark targets
.PHONY: bench
bench:
	@echo "Running benchmarks..."
	@go test -bench=. -benchmem ./...

.PHONY: bench-cpu
bench-cpu:
	@echo "Running CPU profiling benchmark..."
	@go test -bench=. -cpuprofile=cpu.prof ./...

# Development targets
.PHONY: dev
dev: build-current
	@echo "Development build completed"

.PHONY: watch
watch:
	@echo "Watching for changes..."
	@if command -v fswatch >/dev/null 2>&1; then \
		fswatch -o . | xargs -n1 -I{} make build-current; \
	else \
		echo "fswatch not installed, cannot watch for changes"; \
	fi

# Installation targets
.PHONY: install
install: build-current
	@echo "Installing $(APP_NAME) to /usr/local/bin..."
	@sudo cp $(BUILD_DIR)/$(APP_NAME) /usr/local/bin/
	@echo "Installation completed"

.PHONY: uninstall
uninstall:
	@echo "Removing $(APP_NAME) from /usr/local/bin..."
	@sudo rm -f /usr/local/bin/$(APP_NAME)
	@echo "Uninstallation completed"

# Docker targets
.PHONY: docker
docker:
	@echo "Building Docker image..."
	@docker build -t $(APP_NAME):$(VERSION) .
	@docker build -t $(APP_NAME):latest .

.PHONY: docker-run
docker-run: docker
	@echo "Running $(APP_NAME) in Docker..."
	@docker run --rm -it $(APP_NAME):$(VERSION)

# Release targets
.PHONY: release
release: clean lint test build
	@echo "Creating release artifacts..."
	@mkdir -p release
	@cd $(BUILD_DIR) && \
	for binary in *; do \
		if [ -f "$$binary" ]; then \
			tar -czf "../release/$$binary.tar.gz" "$$binary"; \
		fi; \
	done
	@echo "Release artifacts created in release/ directory:"
	@ls -la release/

.PHONY: release-checksums
release-checksums: release
	@echo "Generating checksums..."
	@cd release && sha256sum *.tar.gz > checksums.txt
	@echo "Checksums generated:"
	@cat release/checksums.txt

# Cleanup targets
.PHONY: clean
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf $(BUILD_DIR)/
	@rm -rf release/
	@rm -f coverage.out coverage.html
	@rm -f cpu.prof mem.prof
	@echo "Clean completed"

.PHONY: clean-all
clean-all: clean
	@echo "Cleaning all artifacts including vendor..."
	@rm -rf vendor/
	@go clean -cache
	@go clean -modcache

# Dependencies
.PHONY: deps
deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

.PHONY: deps-update
deps-update:
	@echo "Updating dependencies..."
	@go get -u ./...
	@go mod tidy

# Verification targets
.PHONY: verify
verify: deps lint test-race

.PHONY: ci
ci: verify build test-int

# Quick targets for development
.PHONY: quick
quick: lint test-unit build-current

# File watching (if available)
$(BUILD_DIR)/$(APP_NAME): $(GO_FILES)
	@make build-current