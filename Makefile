# Variables
IMAGE_NAME = mockman
TAG = latest
FULL_IMAGE = $(IMAGE_NAME):$(TAG)

# Default target
.PHONY: help
help:
	@echo "Available commands:"
	@echo "  build        - Build Docker image"
	@echo "  run          - Run container with basic configuration"
	@echo "  run-versioned - Run container with versioning enabled"
	@echo "  run-proxy    - Run container with proxy enabled"
	@echo "  stop         - Stop all containers"
	@echo "  clean        - Remove containers and images"
	@echo "  logs         - Show container logs"
	@echo "  test         - Test the API endpoints"
	@echo ""
	@echo "Testing commands:"
	@echo "  test-unit    - Run all unit tests"
	@echo "  test-coverage - Run tests with coverage report"
	@echo "  test-race    - Run tests with race detection"
	@echo "  benchmark    - Run benchmarks"
	@echo "  test-matcher - Run matcher tests only"
	@echo "  test-handler - Run handler tests only"
	@echo "  test-models  - Run models tests only"
	@echo "  test-server  - Run server tests only"
	@echo "  test-main    - Run main tests only"

# Build Docker image
.PHONY: build
build:
	docker build -t $(FULL_IMAGE) .

# Run basic container
.PHONY: run
run:
	docker-compose up -d mockman

# Run container with versioning
.PHONY: run-versioned
run-versioned:
	docker-compose --profile versioned up -d mockman-versioned

# Run container with proxy
.PHONY: run-proxy
run-proxy:
	docker-compose --profile proxy up -d mockman-proxy

# Stop all containers
.PHONY: stop
stop:
	docker-compose down

# Clean up
.PHONY: clean
clean:
	docker-compose down -v
	docker rmi $(FULL_IMAGE) 2>/dev/null || true

# Show logs
.PHONY: logs
logs:
	docker-compose logs -f

# Test API endpoints
.PHONY: test
test:
	@echo "Testing health endpoint..."
	@curl -s http://localhost:8080/health | jq .
	@echo ""
	@echo "Testing mock endpoint..."
	@curl -s http://localhost:8080/auth/login | jq .
	@echo ""
	@echo "Testing unknown endpoint..."
	@curl -s http://localhost:8080/unknown | jq .

# Test versioned endpoints
.PHONY: test-versioned
test-versioned:
	@echo "Testing v1 endpoint..."
	@curl -s http://localhost:8081/v1/auth/login | jq .
	@echo ""
	@echo "Testing v2 endpoint..."
	@curl -s http://localhost:8081/v2/auth/login | jq .

# Test proxy endpoints
.PHONY: test-proxy
test-proxy:
	@echo "Testing proxy endpoint..."
	@curl -s http://localhost:8082/external/posts/1 | jq .
	@echo ""
	@echo "Testing mock endpoint (should still work)..."
	@curl -s http://localhost:8082/v1/auth/login | jq .

# Development
.PHONY: dev
dev:
	go run main.go

# Build binary
.PHONY: binary
binary:
	go build -o mockman .

# Install dependencies
.PHONY: deps
deps:
	go mod tidy
	go mod download

# Run unit tests
.PHONY: test-unit
test-unit:
	go test -v ./...

# Run unit tests with coverage
.PHONY: test-coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run unit tests with race detection
.PHONY: test-race
test-race:
	go test -race -v ./...

# Run benchmarks
.PHONY: benchmark
benchmark:
	go test -bench=. -benchmem ./...

# Run specific test package
.PHONY: test-matcher
test-matcher:
	go test -v ./internal/matcher

.PHONY: test-handler
test-handler:
	go test -v ./internal/handler

.PHONY: test-models
test-models:
	go test -v ./internal/models

.PHONY: test-server
test-server:
	go test -v ./internal/server

.PHONY: test-main
test-main:
	go test -v ./main 