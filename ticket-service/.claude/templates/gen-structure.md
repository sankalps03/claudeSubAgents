# Project Structure: {{service-name}}

## Structure Overview
**Service Name**: {{service-name}}
**Template**: {{template}}
**Language**: {{language}}
**Framework**: {{framework}}
**Architecture Pattern**: {{pattern}}

## Directory Structure

{{#if language == "go"}}
```
{{service-name}}/
├── cmd/
│   └── {{service-name}}/
│       └── main.go                 # Application entry point
├── internal/
│   ├── domain/                     # Domain entities and business logic
│   │   ├── entity/                 # Domain entities
│   │   ├── repository/             # Repository interfaces
│   │   └── service/                # Domain services
│   ├── application/                # Application layer
│   │   ├── usecase/                # Use cases
│   │   └── dto/                    # Data transfer objects
│   ├── infrastructure/             # Infrastructure layer
│   │   ├── database/               # Database implementations
│   │   ├── messaging/              # Message broker implementations
│   │   ├── cache/                  # Cache implementations
│   │   └── external/               # External service clients
│   └── interfaces/                 # Interface adapters
│       ├── http/                   # HTTP handlers
│       │   ├── handler/            # Request handlers
│       │   ├── middleware/         # HTTP middleware
│       │   └── router/             # Router configuration
│       ├── grpc/                   # gRPC services
│       └── messaging/              # Message handlers
├── pkg/                            # Public libraries
│   ├── logger/                     # Logging utilities
│   ├── validator/                  # Validation utilities
│   └── errors/                     # Error types
├── config/                         # Configuration files
│   ├── config.yaml
│   ├── config.dev.yaml
│   └── config.prod.yaml
├── migrations/                     # Database migrations
│   └── {{database}}/
├── api/                            # API definitions
│   ├── openapi/                    # OpenAPI specifications
│   └── proto/                      # Protocol buffer definitions
├── scripts/                        # Build and deployment scripts
│   ├── build.sh
│   ├── deploy.sh
│   └── migrate.sh
├── test/                           # Test files
│   ├── integration/                # Integration tests
│   ├── e2e/                        # End-to-end tests
│   └── fixtures/                   # Test fixtures
├── docker/                         # Docker files
│   ├── Dockerfile
│   └── docker-compose.yaml
├── .github/                        # GitHub specific files
│   └── workflows/                  # CI/CD workflows
│       ├── ci.yaml
│       └── cd.yaml
├── docs/                           # Documentation
│   ├── architecture.md
│   ├── api.md
│   └── development.md
├── go.mod                          # Go module definition
├── go.sum                          # Go module checksums
├── Makefile                        # Build automation
└── README.md                       # Project documentation
```
{{/if}}

{{#if language == "typescript"}}
```
{{service-name}}/
├── src/
│   ├── domain/                     # Domain layer
│   │   ├── entities/               # Domain entities
│   │   ├── repositories/           # Repository interfaces
│   │   └── services/               # Domain services
│   ├── application/                # Application layer
│   │   ├── usecases/               # Use cases
│   │   └── dtos/                   # Data transfer objects
│   ├── infrastructure/             # Infrastructure layer
│   │   ├── database/               # Database implementations
│   │   ├── messaging/              # Message broker clients
│   │   ├── cache/                  # Cache implementations
│   │   └── external/               # External service clients
│   ├── presentation/               # Presentation layer
│   │   ├── http/                   # HTTP controllers
│   │   ├── middleware/             # Middleware
│   │   └── routes/                 # Route definitions
│   ├── config/                     # Configuration
│   │   └── index.ts
│   └── index.ts                    # Application entry point
├── tests/                          # Test files
│   ├── unit/
│   ├── integration/
│   └── e2e/
├── migrations/                     # Database migrations
├── docker/
│   ├── Dockerfile
│   └── docker-compose.yaml
├── .github/
│   └── workflows/
│       ├── ci.yaml
│       └── cd.yaml
├── docs/
├── package.json
├── tsconfig.json
├── jest.config.js
└── README.md
```
{{/if}}

{{#if language == "python"}}
```
{{service-name}}/
├── src/
│   └── {{service-name}}/
│       ├── domain/                 # Domain layer
│       │   ├── entities/
│       │   ├── repositories/
│       │   └── services/
│       ├── application/            # Application layer
│       │   ├── usecases/
│       │   └── dtos/
│       ├── infrastructure/         # Infrastructure layer
│       │   ├── database/
│       │   ├── messaging/
│       │   └── external/
│       ├── presentation/           # Presentation layer
│       │   ├── api/
│       │   ├── middleware/
│       │   └── routes/
│       └── config/
├── tests/
│   ├── unit/
│   ├── integration/
│   └── e2e/
├── migrations/
├── docker/
│   ├── Dockerfile
│   └── docker-compose.yaml
├── .github/
│   └── workflows/
├── docs/
├── pyproject.toml
├── requirements.txt
├── setup.py
└── README.md
```
{{/if}}

## Core Files Generation

### Main Entry Point (cmd/{{service-name}}/main.go)
```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "os/signal"
    "syscall"
    "time"

    "{{module-path}}/internal/infrastructure/database"
    "{{module-path}}/internal/interfaces/http/router"
    "{{module-path}}/pkg/logger"
)

func main() {
    // Initialize logger
    logger.Init()

    // Load configuration
    cfg, err := loadConfig()
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }

    // Initialize database
    db, err := database.NewConnection(cfg.Database)
    if err != nil {
        log.Fatalf("Failed to connect to database: %v", err)
    }
    defer db.Close()

    // Initialize HTTP server
    r := router.New(cfg)

    // Graceful shutdown
    srv := &http.Server{
        Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
        Handler: r,
    }

    go func() {
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("Server failed: %v", err)
        }
    }()

    // Wait for interrupt signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    // Shutdown gracefully
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    if err := srv.Shutdown(ctx); err != nil {
        log.Fatalf("Server forced to shutdown: %v", err)
    }

    log.Println("Server exited")
}
```

### Configuration (config/config.yaml)
```yaml
server:
  port: {{server-port}}
  read_timeout: 10s
  write_timeout: 10s
  idle_timeout: 120s

database:
  host: {{db-host}}
  port: {{db-port}}
  name: {{db-name}}
  user: {{db-user}}
  password: ${DB_PASSWORD}
  max_connections: 25
  max_idle_connections: 5
  connection_lifetime: 300s

{{#if database}}
{{database-config}}
{{/if}}

cache:
  enabled: true
  type: redis
  host: localhost
  port: 6379
  ttl: 300s

messaging:
  enabled: true
  broker: {{broker}}
  url: {{broker-url}}
  {{#if broker == "nats"}}
  cluster_id: {{cluster-id}}
  client_id: {{service-name}}
  {{/if}}

logging:
  level: info
  format: json
  output: stdout

metrics:
  enabled: true
  port: 9090
  path: /metrics

tracing:
  enabled: true
  endpoint: localhost:4318
  service_name: {{service-name}}
```

### Dockerfile
```dockerfile
# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/{{service-name}}

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/main .
COPY --from=builder /app/config ./config

EXPOSE {{server-port}}

CMD ["./main"]
```

### Docker Compose (docker/docker-compose.yaml)
```yaml
version: '3.8'

services:
  {{service-name}}:
    build:
      context: ..
      dockerfile: docker/Dockerfile
    ports:
      - "{{server-port}}:{{server-port}}"
      - "9090:9090"
    environment:
      - CONFIG_PATH=/app/config/config.yaml
      - DB_PASSWORD=${DB_PASSWORD}
    depends_on:
      {{#if database == "postgresql"}}
      - postgres
      {{/if}}
      {{#if cache}}
      - redis
      {{/if}}
    networks:
      - {{service-name}}-network

{{#if database == "postgresql"}}
  postgres:
    image: postgres:15-alpine
    environment:
      - POSTGRES_DB={{db-name}}
      - POSTGRES_USER={{db-user}}
      - POSTGRES_PASSWORD=${DB_PASSWORD}
    ports:
      - "5432:5432"
    volumes:
      - postgres-data:/var/lib/postgresql/data
    networks:
      - {{service-name}}-network
{{/if}}

{{#if cache}}
  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    networks:
      - {{service-name}}-network
{{/if}}

networks:
  {{service-name}}-network:
    driver: bridge

volumes:
  {{#if database == "postgresql"}}
  postgres-data:
  {{/if}}
```

### Makefile
```makefile
.PHONY: build test run clean docker-build docker-up docker-down migrate lint

# Build variables
SERVICE_NAME={{service-name}}
DOCKER_IMAGE={{docker-registry}}/$(SERVICE_NAME):latest

# Build the application
build:
	go build -o bin/$(SERVICE_NAME) ./cmd/$(SERVICE_NAME)

# Run tests
test:
	go test -v -race -coverprofile=coverage.out ./...

# Run the application
run:
	go run ./cmd/$(SERVICE_NAME)

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out

# Build docker image
docker-build:
	docker build -t $(DOCKER_IMAGE) -f docker/Dockerfile .

# Start docker compose
docker-up:
	docker-compose -f docker/docker-compose.yaml up -d

# Stop docker compose
docker-down:
	docker-compose -f docker/docker-compose.yaml down

# Run database migrations
migrate:
	./scripts/migrate.sh

# Run linter
lint:
	golangci-lint run ./...

# Install dependencies
deps:
	go mod download
	go mod tidy

# Generate mocks
mocks:
	mockgen -source=internal/domain/repository/user.go -destination=test/mocks/user_repository.go

# Run integration tests
integration-test:
	go test -v -tags=integration ./test/integration/...
```

### CI/CD Workflow (.github/workflows/ci.yaml)
```yaml
name: CI

on:
  push:
    branches: [ main, develop ]
  pull_request:
    branches: [ main, develop ]

jobs:
  test:
    runs-on: ubuntu-latest

    services:
      postgres:
        image: postgres:15
        env:
          POSTGRES_PASSWORD: postgres
          POSTGRES_DB: testdb
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
        ports:
          - 5432:5432

    steps:
    - uses: actions/checkout@v3

    - name: Set up Go
      uses: actions/setup-go@v4
      with:
        go-version: '1.21'

    - name: Install dependencies
      run: go mod download

    - name: Run linter
      run: |
        go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
        golangci-lint run

    - name: Run tests
      run: go test -v -race -coverprofile=coverage.out ./...

    - name: Upload coverage
      uses: codecov/codecov-action@v3
      with:
        files: ./coverage.out

  build:
    runs-on: ubuntu-latest
    needs: test

    steps:
    - uses: actions/checkout@v3

    - name: Set up Docker Buildx
      uses: docker/setup-buildx-action@v2

    - name: Build Docker image
      run: docker build -f docker/Dockerfile -t {{service-name}}:latest .
```

### README.md
```markdown
# {{service-name}}

{{service-description}}

## Architecture

This service follows {{pattern}} architecture pattern with the following layers:

- **Domain Layer**: Contains business entities, repository interfaces, and domain services
- **Application Layer**: Contains use cases and application-specific business rules
- **Infrastructure Layer**: Contains implementations of repositories, external services, and frameworks
- **Presentation Layer**: Contains HTTP handlers, gRPC services, and message handlers

## Prerequisites

- Go 1.21+
{{#if database == "postgresql"}}
- PostgreSQL 15+
{{/if}}
{{#if cache}}
- Redis 7+
{{/if}}
- Docker & Docker Compose

## Getting Started

### Local Development

1. Clone the repository
   ```bash
   git clone {{repo-url}}
   cd {{service-name}}
   ```

2. Install dependencies
   ```bash
   make deps
   ```

3. Set up environment variables
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

4. Run database migrations
   ```bash
   make migrate
   ```

5. Run the service
   ```bash
   make run
   ```

### Docker Development

```bash
make docker-up
```

## Testing

Run all tests:
```bash
make test
```

Run integration tests:
```bash
make integration-test
```

## API Documentation

API documentation is available at:
- OpenAPI: `http://localhost:{{server-port}}/swagger`
- Postman Collection: `docs/postman_collection.json`

## Configuration

Configuration is managed through YAML files in the `config/` directory:
- `config.yaml`: Base configuration
- `config.dev.yaml`: Development overrides
- `config.prod.yaml`: Production overrides

Environment variables can override any configuration value.

## Deployment

### Docker

```bash
make docker-build
docker push {{docker-registry}}/{{service-name}}:latest
```

### Kubernetes

```bash
kubectl apply -f k8s/
```

## Monitoring

- Metrics: `http://localhost:9090/metrics`
- Health: `http://localhost:{{server-port}}/health`
- Readiness: `http://localhost:{{server-port}}/ready`

## Contributing

Please read [CONTRIBUTING.md](CONTRIBUTING.md) for details on our code of conduct and the process for submitting pull requests.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
```

## Additional Files

### .gitignore
```
# Binaries
bin/
*.exe
*.dll
*.so
*.dylib

# Test coverage
*.out
coverage.html

# Dependencies
vendor/

# IDE
.idea/
.vscode/
*.swp
*.swo

# Environment
.env
.env.local

# OS
.DS_Store
Thumbs.db

# Build artifacts
dist/
build/
```

### .env.example
```
# Server Configuration
SERVER_PORT={{server-port}}

# Database Configuration
DB_HOST=localhost
DB_PORT={{db-port}}
DB_NAME={{db-name}}
DB_USER={{db-user}}
DB_PASSWORD=changeme

# Cache Configuration
REDIS_HOST=localhost
REDIS_PORT=6379

# Messaging
{{broker|upper}}_URL={{broker-url}}

# Logging
LOG_LEVEL=info

# Observability
JAEGER_ENDPOINT=http://localhost:14268/api/traces
```
