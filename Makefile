.PHONY: help build run clean docker-up docker-down test tidy

# Default target
help:
	@echo "Available commands:"
	@echo "  build       - Build the application"
	@echo "  run         - Run the application"
	@echo "  clean       - Clean build artifacts"
	@echo "  docker-up   - Start MongoDB with Docker Compose"
	@echo "  docker-down - Stop MongoDB containers"
	@echo "  test        - Run tests"
	@echo "  tidy        - Run go mod tidy"
	@echo "  generate    - Regenerate code from API definition"

# Build the application
build:
	go build -o bin/blog-api blog.go

# Run the application
run:
	go run blog.go

# Clean build artifacts
clean:
	rm -rf bin/

# Start MongoDB with Docker Compose
docker-up:
	docker-compose up -d

# Stop MongoDB containers
docker-down:
	docker-compose down

# Run tests
test:
	go test ./...

# Run go mod tidy
tidy:
	go mod tidy

# Regenerate code from API definition
generate:
	goctl api go -api blog.api -dir .

# Install dependencies
deps:
	go mod download

# Run with live reload (requires air)
dev:
	air
