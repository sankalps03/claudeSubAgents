# Go Coding Rules for /gen-structure Command

**Purpose**: Rules for generating Go project and service structures following Go conventions and best practices.

**Base Rules**: This file extends [go-coding-rules.md](./go-coding-rules.md). All base rules apply.

---

## Command-Specific Rules

### Section 1: Project Layout Rules

#### RULE-STRUCT-001: MUST follow standard Go project layout

**Enforcement**: Verify directory structure matches Go standards

**Standard Layout**:
```
project-root/
├── cmd/                    # Main applications
│   └── servicename/
│       └── main.go
├── internal/               # Private application code
│   ├── domain/            # Business logic
│   ├── application/       # Use cases
│   ├── infrastructure/    # External dependencies
│   └── interfaces/        # API handlers, gRPC
├── pkg/                   # Public library code (optional)
├── api/                   # API contracts (OpenAPI, protobuf)
├── configs/               # Configuration files
├── scripts/               # Build and deployment scripts
├── tests/                 # Additional test files
│   ├── contract/
│   ├── integration/
│   └── e2e/
├── docs/                  # Documentation
├── go.mod
├── go.sum
├── README.md
├── Makefile
└── .gitignore
```

**CORRECT**:
```bash
# Creating microservice structure
/gen-structure ticket-service --template=microservice --pattern=hexagonal

# Generates:
ticket-service/
├── cmd/
│   └── ticket-service/
│       └── main.go
├── internal/
│   ├── domain/
│   ├── application/
│   ├── infrastructure/
│   └── interfaces/
```

**WRONG**:
```bash
# Non-standard structure
ticket-service/
├── src/              # WRONG: No 'src' in Go
├── lib/              # WRONG: Use 'pkg' not 'lib'
├── bin/              # WRONG: Generated, not committed
└── main.go           # WRONG: Should be in cmd/
```

**Why**: Go has established community conventions for project layout that tools and developers expect.

---

#### RULE-STRUCT-002: Package names MUST match directory names

**Enforcement**: Directory name == package declaration

**CORRECT**:
```
internal/domain/ticket/
└── ticket.go

// File: internal/domain/ticket/ticket.go
package ticket  // ✓ Matches directory name
```

**WRONG**:
```
internal/domain/ticket/
└── ticket.go

// File: internal/domain/ticket/ticket.go
package ticketdomain  // ✗ Does not match directory
```

**Why**: Go requires package name to match directory for import resolution.

---

#### RULE-STRUCT-003: Use internal/ for private code

**Enforcement**: Private application code MUST be in internal/

**CORRECT**:
```
project/
├── internal/
│   ├── domain/           # Private business logic
│   ├── application/      # Private use cases
│   └── infrastructure/   # Private implementations
└── pkg/
    └── client/           # Public API client
```

**WRONG**:
```
project/
├── domain/               # WRONG: Exposed as public API
├── application/          # WRONG: Should be internal
└── pkg/
    └── internal/         # WRONG: internal must be at root or module level
```

**Why**: `internal/` prevents external packages from importing private code. Go compiler enforces this.

---

#### RULE-STRUCT-004: cmd/ MUST contain main packages only

**Enforcement**: Each subdirectory of cmd/ contains exactly one main.go with package main

**CORRECT**:
```
cmd/
├── ticket-service/
│   └── main.go         // package main
├── migrator/
│   └── main.go         // package main (tool)
└── worker/
    └── main.go         // package main (background worker)
```

**WRONG**:
```
cmd/
├── main.go             // WRONG: No subdirectory
├── ticket-service/
│   ├── main.go
│   └── config.go       // WRONG: Business logic in cmd/
└── shared/             // WRONG: Shared code should be in internal/
    └── utils.go
```

**Why**: `cmd/` is for entry points only. Business logic belongs in `internal/` or `pkg/`.

---

#### RULE-STRUCT-005: Repository interface MUST be in domain layer

**Enforcement**: Repository interfaces defined in domain/, implementations in infrastructure/

**CORRECT**:
```
internal/
├── domain/
│   └── ticket/
│       ├── ticket.go
│       └── repository.go    // Interface definition
└── infrastructure/
    └── persistence/
        └── ticket_repository.go  // Implementation
```

```go
// File: internal/domain/ticket/repository.go
package ticket

type Repository interface {
    Create(ctx context.Context, ticket *Ticket) error
    FindByID(ctx context.Context, id string) (*Ticket, error)
}

// File: internal/infrastructure/persistence/ticket_repository.go
package persistence

import "yourproject/internal/domain/ticket"

type ticketRepository struct {
    // implementation details
}

// Compile-time check
var _ ticket.Repository = (*ticketRepository)(nil)
```

**WRONG**:
```go
// File: internal/infrastructure/persistence/repository.go
package persistence

// WRONG: Repository interface defined in infrastructure layer
type TicketRepository interface {
    Create(ctx context.Context, ticket *Ticket) error
}
```

**Why**: Domain layer defines contracts. Infrastructure implements them. Dependency inversion principle.

---

### Section 2: File Organization Rules

#### RULE-STRUCT-006: One entity per file in domain layer

**Enforcement**: Each domain entity in separate file, named after entity (lowercase)

**CORRECT**:
```
internal/domain/ticket/
├── ticket.go        // type Ticket struct
├── comment.go       // type Comment struct
├── attachment.go    // type Attachment struct
├── repository.go    // type Repository interface
└── service.go       // type Service struct
```

```go
// File: internal/domain/ticket/ticket.go
package ticket

type Ticket struct {
    ID          string
    Title       string
    Description string
    Status      Status
    CreatedAt   time.Time
}
```

**WRONG**:
```
internal/domain/ticket/
└── models.go        // WRONG: All entities in one file

// File: internal/domain/ticket/models.go
package ticket

type Ticket struct { /* ... */ }
type Comment struct { /* ... */ }
type Attachment struct { /* ... */ }
```

**Why**: Smaller files are easier to navigate and maintain. Clear file-to-type mapping.

---

#### RULE-STRUCT-007: Test files MUST be adjacent to code

**Enforcement**: For file `foo.go`, test file `foo_test.go` MUST be in same directory

**CORRECT**:
```
internal/domain/ticket/
├── ticket.go
├── ticket_test.go       // Unit tests for ticket.go
├── repository.go
└── repository_test.go   // Unit tests for repository.go
```

**WRONG**:
```
internal/domain/ticket/
├── ticket.go
├── repository.go
└── tests/               // WRONG: Tests in separate directory
    ├── ticket_test.go
    └── repository_test.go
```

**Why**: Go convention. `go test` discovers tests in same package. Co-location improves maintainability.

---

#### RULE-STRUCT-008: Integration tests in tests/ directory

**Enforcement**: tests/ at project root for tests requiring external dependencies

**CORRECT**:
```
project-root/
├── internal/
│   └── domain/
│       └── ticket/
│           ├── ticket.go
│           └── ticket_test.go      // Unit tests (no dependencies)
└── tests/
    ├── integration/
    │   └── ticket_repository_test.go  // Integration tests (DB required)
    ├── contract/
    │   └── api_contract_test.go       // Contract tests
    └── e2e/
        └── create_ticket_test.go      // E2E tests
```

**WRONG**:
```
internal/infrastructure/persistence/
├── ticket_repository.go
└── ticket_repository_test.go    // WRONG: Integration test in internal/

// Test requires database but is in package structure
func TestTicketRepository_Create(t *testing.T) {
    db := setupTestDB()  // External dependency in unit test location
    // ...
}
```

**Why**: Separate slow integration tests from fast unit tests. Different build tags.

---

### Section 3: Dependency Rules

#### RULE-STRUCT-009: Layers MUST follow dependency direction

**Enforcement**: Dependency flow: interfaces → application → domain ← infrastructure

**CORRECT**:
```
Domain Layer (core business logic, no dependencies)
    ↑
    |
Application Layer (use cases, depends on domain)
    ↑
    |
Infrastructure Layer (implements domain interfaces)
    ↑
    |
Interfaces Layer (HTTP handlers, depends on application)
```

```go
// Domain layer (no dependencies)
package ticket

type Repository interface {
    Create(ctx context.Context, ticket *Ticket) error
}

// Application layer (depends on domain)
package application

import "yourproject/internal/domain/ticket"

type TicketService struct {
    repo ticket.Repository  // Depends on domain interface
}

// Infrastructure layer (implements domain)
package persistence

import "yourproject/internal/domain/ticket"

type ticketRepository struct { /* ... */ }

var _ ticket.Repository = (*ticketRepository)(nil)

// Interfaces layer (depends on application)
package http

import "yourproject/internal/application"

type TicketHandler struct {
    service *application.TicketService  // Depends on application
}
```

**WRONG**:
```go
// Domain depending on infrastructure (WRONG)
package ticket

import "yourproject/internal/infrastructure/persistence"  // ✗

type Service struct {
    repo *persistence.TicketRepository  // ✗ Domain depends on concrete implementation
}
```

**Why**: Hexagonal/Clean Architecture. Domain is independent, infrastructure adapts to domain.

---

#### RULE-STRUCT-010: No circular dependencies

**Enforcement**: Run `go build` - will fail if circular dependency exists

**CORRECT**:
```
package a
import "project/b"

package b
import "project/c"

package c
// No import of "project/a"
```

**WRONG**:
```
package a
import "project/b"

package b
import "project/a"  // ✗ Circular dependency
```

**Detection**:
```bash
go build ./...
# Error: import cycle not allowed
```

**Why**: Go compiler prohibits circular imports. Forces clean architecture.

---

### Section 4: Configuration Rules

#### RULE-STRUCT-011: go.mod MUST be at repository root

**Enforcement**: Single go.mod at root, not nested modules

**CORRECT**:
```
ticket-service/
├── go.mod           // Module: github.com/org/ticket-service
├── go.sum
├── cmd/
├── internal/
└── pkg/
```

**WRONG**:
```
ticket-service/
├── cmd/
│   └── go.mod       // ✗ Nested module
├── internal/
│   └── go.mod       // ✗ Nested module
└── go.mod
```

**Why**: Single module per repository is standard. Multi-module repos are complex.

---

#### RULE-STRUCT-012: README.md MUST exist at root

**Enforcement**: Check for README.md after structure generation

**Required Sections**:
```markdown
# Service Name

## Description
Brief description of the service

## Architecture
Architecture pattern used (hexagonal, clean, etc.)

## Project Structure
```
project-root/
├── cmd/          # Main applications
├── internal/     # Private code
└── ...
```

## Getting Started

### Prerequisites
- Go 1.21+
- NATS JetStream
- PostgreSQL (if applicable)

### Installation
```bash
go mod download
```

### Running
```bash
make run
# or
go run cmd/servicename/main.go
```

### Testing
```bash
make test              # Unit tests
make test-integration  # Integration tests
```

## Configuration
Environment variables or config file format

## API Documentation
Link to OpenAPI spec or gRPC proto files

## License
```

**Why**: Documentation is essential. README provides entry point for developers.

---

#### RULE-STRUCT-013: Makefile MUST provide common tasks

**Enforcement**: Generate Makefile with standard targets

**Required Targets**:
```makefile
.PHONY: help build test test-integration test-e2e run clean lint fmt

help:           ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

build:          ## Build the application
	go build -o bin/servicename cmd/servicename/main.go

test:           ## Run unit tests
	go test -race -coverprofile=coverage.txt -covermode=atomic ./...

test-integration: ## Run integration tests
	go test -v -tags=integration ./tests/integration/...

test-e2e:       ## Run E2E tests
	go test -v -tags=e2e ./tests/e2e/...

run:            ## Run the application
	go run cmd/servicename/main.go

clean:          ## Clean build artifacts
	rm -rf bin/ coverage.txt

lint:           ## Run linters
	golangci-lint run

fmt:            ## Format code
	gofmt -s -w .
	goimports -w .
```

**Why**: Standardized commands across projects. Easier onboarding.

---

### Section 5: Hexagonal Architecture Rules (if --pattern=hexagonal)

#### RULE-STRUCT-014: Port-Adapter structure for hexagonal pattern

**Enforcement**: When --pattern=hexagonal, use ports and adapters terminology

**CORRECT Structure**:
```
internal/
├── domain/              # Business entities and logic
│   └── ticket/
│       ├── ticket.go
│       └── ports.go     # Port interfaces (repositories, external services)
├── application/         # Use cases
│   └── ticket/
│       └── service.go   # Application service
├── adapters/            # Adapters implementing ports
│   ├── primary/         # Driving adapters (HTTP, gRPC, CLI)
│   │   ├── http/
│   │   └── grpc/
│   └── secondary/       # Driven adapters (DB, message broker)
│       ├── persistence/
│       └── messaging/
└── config/              # Configuration
```

**Port Definition**:
```go
// File: internal/domain/ticket/ports.go
package ticket

// Secondary port (driven)
type Repository interface {
    Create(ctx context.Context, ticket *Ticket) error
    FindByID(ctx context.Context, id string) (*Ticket, error)
}

// Secondary port (driven)
type EventPublisher interface {
    PublishTicketCreated(ctx context.Context, ticket *Ticket) error
}

// Primary port (driving) - optional, often just the application service
type TicketService interface {
    CreateTicket(ctx context.Context, input CreateTicketInput) (*Ticket, error)
}
```

**Adapter Implementation**:
```go
// File: internal/adapters/secondary/persistence/ticket_repository.go
package persistence

import "yourproject/internal/domain/ticket"

type ticketRepository struct {
    db *sql.DB
}

// NewTicketRepository creates adapter
func NewTicketRepository(db *sql.DB) ticket.Repository {
    return &ticketRepository{db: db}
}

// File: internal/adapters/primary/http/ticket_handler.go
package http

import "yourproject/internal/application/ticket"

type TicketHandler struct {
    service ticket.Service  // Depends on application service
}
```

**Why**: Hexagonal architecture isolates business logic from external concerns through ports and adapters.

---

### Section 6: Initial File Generation Rules

#### RULE-STRUCT-015: main.go MUST be minimal

**Enforcement**: main.go only wires dependencies and starts server

**CORRECT**:
```go
// File: cmd/ticket-service/main.go
package main

import (
    "context"
    "fmt"
    "log"
    "os"
    "os/signal"
    "syscall"

    "yourproject/internal/adapters/primary/http"
    "yourproject/internal/adapters/secondary/persistence"
    "yourproject/internal/application/ticket"
)

func main() {
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    // Load configuration
    cfg, err := loadConfig()
    if err != nil {
        log.Fatalf("Failed to load config: %v", err)
    }

    // Initialize dependencies (secondary adapters)
    db, err := persistence.NewDatabase(cfg.DatabaseURL)
    if err != nil {
        log.Fatalf("Failed to connect to database: %v", err)
    }
    defer db.Close()

    ticketRepo := persistence.NewTicketRepository(db)

    // Initialize application services
    ticketService := ticket.NewService(ticketRepo)

    // Initialize primary adapters
    handler := http.NewTicketHandler(ticketService)
    server := http.NewServer(cfg.Port, handler)

    // Graceful shutdown
    go func() {
        sigCh := make(chan os.Signal, 1)
        signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
        <-sigCh
        fmt.Println("Shutting down...")
        cancel()
        server.Shutdown(ctx)
    }()

    // Start server
    fmt.Printf("Starting server on :%s\n", cfg.Port)
    if err := server.Start(); err != nil {
        log.Fatalf("Server error: %v", err)
    }
}
```

**WRONG**:
```go
// File: cmd/ticket-service/main.go
package main

import "net/http"

func main() {
    // WRONG: Business logic in main
    http.HandleFunc("/tickets", func(w http.ResponseWriter, r *http.Request) {
        // Business logic here...  ✗
    })

    http.ListenAndServe(":8080", nil)  // ✗ No graceful shutdown
}
```

**Why**: main.go is just a wiring layer. Business logic belongs in domain/application layers.

---

#### RULE-STRUCT-016: Generate .gitignore for Go projects

**Enforcement**: Always create .gitignore with Go-specific patterns

**Required Entries**:
```gitignore
# Binaries
bin/
*.exe
*.exe~
*.dll
*.so
*.dylib

# Test and coverage
*.test
*.out
coverage.txt
coverage.html

# Dependencies
vendor/

# Go workspace file
go.work

# IDE
.vscode/
.idea/
*.swp
*.swo
*~

# OS
.DS_Store
Thumbs.db

# Environment
.env
.env.local
*.pem
*.key

# Build artifacts
dist/
build/
```

**Why**: Prevents committing generated files, secrets, and OS-specific files.

---

#### RULE-STRUCT-017: Generate initial config structure

**Enforcement**: Create config package with environment variable loading

**CORRECT**:
```go
// File: internal/config/config.go
package config

import (
    "fmt"
    "os"
    "strconv"
)

type Config struct {
    ServiceName string
    Port        string
    DatabaseURL string
    NATSUrl     string
    LogLevel    string
}

func Load() (*Config, error) {
    cfg := &Config{
        ServiceName: getEnv("SERVICE_NAME", "ticket-service"),
        Port:        getEnv("PORT", "8080"),
        DatabaseURL: getEnv("DATABASE_URL", ""),
        NATSUrl:     getEnv("NATS_URL", "nats://localhost:4222"),
        LogLevel:    getEnv("LOG_LEVEL", "info"),
    }

    // Validate required fields
    if cfg.DatabaseURL == "" {
        return nil, fmt.Errorf("DATABASE_URL is required")
    }

    return cfg, nil
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
    if value := os.Getenv(key); value != "" {
        if intVal, err := strconv.Atoi(value); err == nil {
            return intVal
        }
    }
    return defaultValue
}
```

**WRONG**:
```go
// WRONG: Hardcoded configuration
package main

const (
    Port = "8080"                              // ✗ Hardcoded
    DatabaseURL = "postgres://localhost/db"    // ✗ Hardcoded, contains credentials
)
```

**Why**: Configuration must be externalized. 12-factor app principles.

---

### Section 7: Validation Rules

#### RULE-STRUCT-018: Validate structure after generation

**Enforcement**: Run validation checklist after /gen-structure completes

**Validation Checklist**:
```bash
# 1. Verify Go module initialized
[ -f go.mod ] || echo "FAIL: go.mod missing"

# 2. Verify standard directories exist
for dir in cmd internal; do
    [ -d "$dir" ] || echo "FAIL: $dir directory missing"
done

# 3. Verify main.go exists
[ -f cmd/*/main.go ] || echo "FAIL: main.go missing"

# 4. Verify package main in main.go
grep -q "^package main" cmd/*/main.go || echo "FAIL: main.go must have 'package main'"

# 5. Verify README exists
[ -f README.md ] || echo "FAIL: README.md missing"

# 6. Verify .gitignore exists
[ -f .gitignore ] || echo "FAIL: .gitignore missing"

# 7. Verify Makefile exists
[ -f Makefile ] || echo "FAIL: Makefile missing"

# 8. Verify no circular dependencies
go build ./... 2>&1 | grep -q "import cycle" && echo "FAIL: Circular dependency detected"

# 9. Verify all packages compile
go build ./... || echo "FAIL: Build failed"

# 10. Verify gofmt compliance
gofmt -l . | grep -q ".go" && echo "FAIL: Code not formatted with gofmt"
```

**Why**: Catch structural issues immediately after generation.

---

## Enforcement Checklist for /gen-structure

Before returning generated structure, verify:

- [ ] **STRUCT-001**: Standard Go project layout used
- [ ] **STRUCT-002**: Package names match directory names
- [ ] **STRUCT-003**: Private code in internal/
- [ ] **STRUCT-004**: cmd/ contains only main packages
- [ ] **STRUCT-005**: Repository interfaces in domain layer
- [ ] **STRUCT-006**: One entity per file in domain
- [ ] **STRUCT-007**: Test files adjacent to code
- [ ] **STRUCT-008**: Integration tests in tests/
- [ ] **STRUCT-009**: Layer dependencies correct
- [ ] **STRUCT-010**: No circular dependencies (verified with `go build ./...`)
- [ ] **STRUCT-011**: Single go.mod at root
- [ ] **STRUCT-012**: README.md exists with required sections
- [ ] **STRUCT-013**: Makefile with standard targets
- [ ] **STRUCT-014**: Hexagonal structure if --pattern=hexagonal
- [ ] **STRUCT-015**: main.go is minimal (wiring only)
- [ ] **STRUCT-016**: .gitignore exists with Go patterns
- [ ] **STRUCT-017**: Config package with env loading
- [ ] **STRUCT-018**: All validation checks pass

## Validation Commands

Run these commands before returning generated structure:

```bash
# Verify structure compiles
go build ./...

# Verify formatting
gofmt -l .

# Verify imports
goimports -l .

# Verify no common issues
go vet ./...

# Verify module is valid
go mod verify
```

---

**Summary**: /gen-structure MUST create idiomatic Go project layout following standard conventions, with clear layer separation, proper dependency direction, and all essential files (go.mod, README, Makefile, .gitignore).
