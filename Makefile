.PHONY: help build run test clean docker-build docker-run lint fmt

help:
	@echo "DSA Profile Analyzer - Available Commands"
	@echo "=========================================="
	@echo "make build          - Build the application"
	@echo "make run            - Run the application"
	@echo "make test           - Run all tests"
	@echo "make test-coverage  - Run tests with coverage report"
	@echo "make clean          - Clean build artifacts"
	@echo "make lint           - Run linter (requires golangci-lint)"
	@echo "make fmt            - Format code"
	@echo "make docker-build   - Build Docker image"
	@echo "make docker-run     - Run Docker container"
	@echo "make install-deps   - Install Go dependencies"

build:
	@echo "Building the application..."
	go build -o bin/server ./cmd/server
	@echo "Build complete. Binary at ./bin/server"

run: build
	@echo "Running the application..."
	./bin/server

test:
	@echo "Running tests..."
	go test -v ./...

test-coverage:
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated at coverage.html"

clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	@echo "Clean complete"

lint:
	@echo "Running linter..."
	golangci-lint run ./...

fmt:
	@echo "Formatting code..."
	go fmt ./...
	goimports -w .
	@echo "Format complete"

install-deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy
	@echo "Dependencies installed"

docker-build:
	@echo "Building Docker image..."
	docker build -t dsa-profile-analyzer:latest .
	@echo "Docker image built successfully"

docker-run: docker-build
	@echo "Running Docker container..."
	docker run -p 8080:8080 \
		-e ENV=production \
		-e PORT=8080 \
		-e LOG_LEVEL=info \
		dsa-profile-analyzer:latest

docker-run-dev:
	@echo "Running Docker container in dev mode..."
	docker run -p 8080:8080 \
		-e ENV=development \
		-e PORT=8080 \
		-e LOG_LEVEL=debug \
		dsa-profile-analyzer:latest

dev:
	@echo "Running in development mode..."
	ENV=development LOG_LEVEL=debug go run ./cmd/server

.DEFAULT_GOAL := help
