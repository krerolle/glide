.PHONY: build test lint run clean fmt vet test-integration

# Binary name
BINARY_NAME=glide
MAIN_PATH=./cmd/glide

# Go parameters
GOCMD=go
GOBUILD=CGO_ENABLED=0 $(GOCMD) build
GOTEST=$(GOCMD) test
GOVET=$(GOCMD) vet
GOFMT=$(GOCMD) fmt
GOMOD=$(GOCMD) mod

# Build flags
LDFLAGS=-ldflags "-s -w"

# Default target
all: build

# Build the binary
build:
	$(GOBUILD) $(LDFLAGS) -o $(BINARY_NAME) $(MAIN_PATH)

# Run the application
run: build
	./$(BINARY_NAME)

# Run all tests (requires -tags=tests build tag)
test:
	$(GOTEST) -tags=tests -v ./...

# Run integration tests only (requires vim, less, fzf)
test-integration:
	$(GOTEST) -tags=tests -v ./tests/integration/...

# Run tests with coverage (requires -tags=tests build tag)
test-cover:
	$(GOTEST) -tags=tests -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out -o coverage.html

# Run benchmarks
bench:
	$(GOTEST) -bench=. -benchmem ./tests/benchmark/...

# Run linter (requires golangci-lint)
lint:
	golangci-lint run ./...

# Format code
fmt:
	$(GOFMT) ./...

# Run go vet
vet:
	$(GOVET) ./...

# Tidy dependencies
tidy:
	$(GOMOD) tidy

# Clean build artifacts
clean:
	rm -f $(BINARY_NAME)
	rm -f coverage.out coverage.html
	rm -rf dist/

# Install development tools
tools:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Quick check before commit
check: fmt vet lint test
