.PHONY: build run test test-verbose test-coverage clean fmt deps help

build:
	@echo "Building application..."
	@go build -o ./bin/api ./src/cmd/api

run:
	@echo "Starting server..."
	@go run ./src/cmd/api/main.go

test:
	@echo "Running tests..."
	@go test ./...

test-verbose:
	@echo "Running tests (verbose)..."
	@go test -v ./...

test-coverage:
	@echo "Running tests with coverage..."
	@go test -cover ./...

clean:
	@echo "Cleaning..."
	@rm -f coverage.out coverage.html ./bin/api
	@go clean

fmt:
	@echo "Formatting code..."
	@go fmt ./...


deps:
	@echo "Downloading dependencies..."
	@go mod download
	@go mod tidy

help:
	@echo "Available targets:"
	@echo "  build           - Build the application binary"
	@echo "  run             - Run the application"
	@echo "  test            - Run all tests"
	@echo "  test-verbose    - Run tests with verbose output"
	@echo "  test-coverage   - Run tests with coverage"
	@echo "  clean           - Remove build artifacts"
	@echo "  fmt             - Format code"
	@echo "  deps            - Download and tidy dependencies"
	@echo "  help            - Show this help message"
