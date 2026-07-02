# Backend Service

A comprehensive Go backend service with support for REST API, gRPC, PostgreSQL, Redis, Kafka, worker pools, and job scheduling.

## Features

- **REST API** with Gin framework
- **gRPC** server for high-performance communication
- **PostgreSQL** database with repository pattern
- **Redis** caching layer
- **Kafka** message queue for async processing
- **Worker Pool** for background job processing
- **Job Scheduler** with cron-based scheduling
- **Docker** support with docker-compose
- **Structured logging** with logrus
- **Configuration management** with environment variables

## Project Structure

```
backend-service/
├── cmd/server/           # Main application entry point
├── internal/             # Private application code
│   ├── config/          # Configuration management
│   ├── database/        # Database connection
│   ├── repository/      # Data access layer
│   ├── handler/         # HTTP handlers
│   ├── grpc/           # gRPC service implementations
│   ├── worker/         # Worker pool system
│   ├── scheduler/      # Job scheduler
│   ├── cache/          # Redis caching
│   └── queue/          # Kafka message queue
├── api/                 # API definitions
│   ├── rest/           # REST API server
│   └── grpc/           # gRPC definitions and server
├── pkg/                 # Public packages
│   ├── logger/         # Logging utilities
│   └── utils/          # Common utilities
├── migrations/          # Database migrations
├── scripts/            # Utility scripts
└── docs/               # Documentation
```

## Quick Start

### Prerequisites

- Go 1.23+
- Docker and Docker Compose
- Make (optional)

### Using Docker Compose (Recommended)

1. Clone the repository and navigate to the project directory
2. Copy the environment file:
   ```bash
   cp env.example .env
   ```
3. Start all services:
   ```bash
   docker-compose up -d
   ```

This will start:
- PostgreSQL database
- Redis cache
- Kafka message broker
- Backend service

### Manual Setup

1. Install dependencies:
   ```bash
   go mod download
   ```

2. Set up environment variables:
   ```bash
   cp env.example .env
   # Edit .env with your configuration
   ```

3. Start required services (PostgreSQL, Redis, Kafka)

4. Run database migrations:
   ```bash
   # Using golang-migrate
   migrate -path migrations -database "postgres://postgres:password@localhost:5432/backend_service?sslmode=disable" up
   ```

5. Run the application:
   ```bash
   go run cmd/server/main.go
   ```

## API Endpoints

### REST API (Port 8080)

- `GET /api/v1/health` - Health check
- `POST /api/v1/users` - Create user
- `GET /api/v1/users/:id` - Get user by ID
- `PUT /api/v1/users/:id` - Update user
- `DELETE /api/v1/users/:id` - Delete user
- `GET /api/v1/users` - List users (with pagination)

### gRPC API (Port 9090)

- `UserService.CreateUser` - Create user
- `UserService.GetUser` - Get user by ID
- `UserService.UpdateUser` - Update user
- `UserService.DeleteUser` - Delete user
- `UserService.ListUsers` - List users

## Configuration

The application uses environment variables for configuration. See `env.example` for all available options.

Key configuration sections:
- **Server**: Ports, timeouts
- **Database**: PostgreSQL connection details
- **Redis**: Cache configuration
- **Kafka**: Message broker settings
- **Worker**: Background job processing
- **Logger**: Logging level and format

## Development

### Running Tests

```bash
go test ./...
```

### Building

```bash
go build -o bin/backend-service cmd/server/main.go
```

### Docker Build

```bash
docker build -t backend-service .
```

## Architecture

The service follows a clean architecture pattern:

1. **Handlers** - HTTP/gRPC request handling
2. **Services** - Business logic layer
3. **Repository** - Data access layer
4. **Database** - PostgreSQL with connection pooling
5. **Cache** - Redis for caching frequently accessed data
6. **Queue** - Kafka for async message processing
7. **Worker** - Background job processing
8. **Scheduler** - Cron-based job scheduling

## Monitoring and Logging

- Structured JSON logging with logrus
- Health check endpoints
- Worker pool metrics
- Job execution tracking

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## License

MIT License
