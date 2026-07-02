.PHONY: help build run test clean docker-build docker-up docker-down migrate-up migrate-down

# Default target
help:
	@echo "Available targets:"
	@echo "  build        - Build the application"
	@echo "  run          - Run the application locally"
	@echo "  test         - Run tests"
	@echo "  clean        - Clean build artifacts"
	@echo "  docker-build - Build Docker image"
	@echo "  docker-up    - Start services with Docker Compose"
	@echo "  docker-down  - Stop services with Docker Compose"
	@echo "  migrate-up   - Run database migrations"
	@echo "  migrate-down - Rollback database migrations"

# Build the application
build:
	go build -o bin/backend-service cmd/server/main.go

# Run the application
run:
	go run cmd/server/main.go

# Run tests
test:
	go test -v ./...

# Clean build artifacts
clean:
	rm -rf bin/

# Build Docker image
docker-build:
	docker build -t backend-service .

# Start services with Docker Compose
docker-up:
	docker-compose up -d

# Stop services with Docker Compose
docker-down:
	docker-compose down

# Run database migrations
migrate-up:
	migrate -path migrations -database "postgres://postgres:password@localhost:5432/backend_service?sslmode=disable" up

# Rollback database migrations
migrate-down:
	migrate -path migrations -database "postgres://postgres:password@localhost:5432/backend_service?sslmode=disable" down

# Install dependencies
deps:
	go mod download
	go mod tidy

# Format code
fmt:
	go fmt ./...

# Lint code
lint:
	golangci-lint run

# Generate gRPC code (requires protoc)
proto:
	protoc --go_out=api/grpc/pb --go_opt=paths=source_relative \
		--go-grpc_out=api/grpc/pb --go-grpc_opt=paths=source_relative \
		api/grpc/user.proto
