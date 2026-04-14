# Makefile
.PHONY: help build run test clean migrate-up migrate-down docker-up docker-down

# Default target
help:
	@echo "Available commands:"
	@echo "  build        - Build the application"
	@echo "  run          - Run the application"
	@echo "  test         - Run tests"
	@echo "  clean        - Clean build artifacts"
	@echo "  migrate-up   - Run database migrations"
	@echo "  migrate-down - Rollback database migrations"
	@echo "  docker-up    - Start services with Docker Compose"
	@echo "  docker-down  - Stop services with Docker Compose"
	@echo "  sqlc-gen     - Generate sqlc code"

# Build the application
build:
	go build -o bin/pos cmd/pos/main.go

# Run the application
run:
	go run cmd/pos/main.go

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/

# Database migrations
migrate-up:
	go run migrate.go -database-url "postgres://postgres:password@localhost/pancake_pos?sslmode=disable" -command up

migrate-down:
	go run migrate.go -database-url "postgres://postgres:password@localhost/pancake_pos?sslmode=disable" -command down -steps 1

# Docker commands
docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

# Generate sqlc code
sqlc-gen:
	sqlc generate

# Install dependencies
deps:
	go mod tidy
	go mod download

# Development setup
dev-setup: deps sqlc-gen migrate-up
	@echo "Development environment ready!"

# Production build
prod-build:
	CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/pos cmd/pos/main.go
