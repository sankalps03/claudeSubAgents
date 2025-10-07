# Go Coding Rules for /gen-test Command

**Purpose**: Rules for generating Go tests (unit, integration, contract) following Go conventions and best practices.

**Base Rules**: This file extends [go-coding-rules.md](./go-coding-rules.md). All base rules apply.

---

## Command-Specific Rules

### Section 1: Test File Organization Rules

#### RULE-TEST-001: Test files MUST be named *_test.go

**Enforcement**: Test files have _test.go suffix, in same package as code

**CORRECT**:
```
internal/domain/ticket/
├── ticket.go
├── ticket_test.go          // ✓ Unit tests for ticket.go
├── repository.go
├── repository_test.go      // ✓ Unit tests for repository.go
└── service.go
    └── service_test.go     // ✓ Unit tests for service.go

tests/
├── integration/
│   └── ticket_repository_test.go  // ✓ Integration tests
└── contract/
    └── api_contract_test.go       // ✓ Contract tests
```

**WRONG**:
```
internal/domain/ticket/
├── ticket.go
├── test_ticket.go          // ✗ Wrong prefix
├── ticket_tests.go         // ✗ Wrong suffix (tests vs test)
└── tests/                  // ✗ Separate directory in package
    └── ticket_test.go
```

**Why**: Go discovers tests by _test.go suffix. Same package enables testing unexported functions.

---

#### RULE-TEST-002: Use package_test for black-box testing

**Enforcement**: Test public API from external perspective using package_test

**CORRECT**:
```go
// File: internal/domain/ticket/ticket_test.go
package ticket_test  // ✓ External package, black-box testing

import (
    "testing"
    "yourproject/internal/domain/ticket"
)

// Can only access exported functions
func TestTicket_Close(t *testing.T) {
    tkt := ticket.New("Test", "Description")  // Using public API
    err := tkt.Close()
    assert.NoError(t, err)
}

// Alternative: White-box testing for internal details
// File: internal/domain/ticket/internal_test.go
package ticket  // ✓ Same package, white-box testing

func TestInternalFunction(t *testing.T) {
    // Can access unexported functions
    result := calculatePriority(5, 5)
    assert.Equal(t, "critical", result)
}
```

**WRONG**:
```go
// File: tests/ticket/ticket_test.go  ✗ Separate directory
package ticket_test

import "yourproject/internal/domain/ticket"

func TestTicket(t *testing.T) {
    // This works but violates convention
}
```

**Why**: package_test forces testing through public API, encourages good encapsulation.

---

### Section 2: Table-Driven Test Rules

#### RULE-TEST-003: Use table-driven tests for multiple scenarios

**Enforcement**: Test with struct slice containing test cases

**CORRECT**:
```go
func TestCalculatePriority(t *testing.T) {
    tests := []struct {
        name     string
        urgency  int
        impact   int
        expected Priority
    }{
        {
            name:     "critical priority",
            urgency:  5,
            impact:   5,
            expected: PriorityCritical,
        },
        {
            name:     "high priority",
            urgency:  4,
            impact:   3,
            expected: PriorityHigh,
        },
        {
            name:     "medium priority",
            urgency:  2,
            impact:   3,
            expected: PriorityMedium,
        },
        {
            name:     "low priority - zero urgency",
            urgency:  0,
            impact:   5,
            expected: PriorityLow,
        },
        {
            name:     "low priority - zero impact",
            urgency:  5,
            impact:   0,
            expected: PriorityLow,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := calculatePriority(tt.urgency, tt.impact)
            assert.Equal(t, tt.expected, result)
        })
    }
}
```

**WRONG**:
```go
// ✗ WRONG: Separate test function for each scenario
func TestCalculatePriority_Critical(t *testing.T) {
    result := calculatePriority(5, 5)
    assert.Equal(t, PriorityCritical, result)
}

func TestCalculatePriority_High(t *testing.T) {
    result := calculatePriority(4, 3)
    assert.Equal(t, PriorityHigh, result)
}

func TestCalculatePriority_Medium(t *testing.T) {
    result := calculatePriority(2, 3)
    assert.Equal(t, PriorityMedium, result)
}
```

**Why**: Table-driven tests reduce duplication, improve maintainability, ensure comprehensive coverage.

---

#### RULE-TEST-004: Use t.Run for subtests

**Enforcement**: Each table test case runs as subtest with descriptive name

**CORRECT**:
```go
func TestTicketService_Create(t *testing.T) {
    tests := []struct {
        name        string
        input       *CreateTicketInput
        setupMock   func(*mocks.Repository)
        expectError bool
        errorMsg    string
    }{
        {
            name: "success - valid input",
            input: &CreateTicketInput{
                Title:       "Test",
                Description: "Test description",
            },
            setupMock: func(m *mocks.Repository) {
                m.On("Save", mock.Anything, mock.Anything).Return(nil)
            },
            expectError: false,
        },
        {
            name: "error - empty title",
            input: &CreateTicketInput{
                Title:       "",
                Description: "Test description",
            },
            setupMock:   func(m *mocks.Repository) {},
            expectError: true,
            errorMsg:    "title is required",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {  // ✓ Subtest with name
            mockRepo := new(mocks.Repository)
            tt.setupMock(mockRepo)

            service := NewTicketService(mockRepo)
            ticket, err := service.Create(context.Background(), tt.input)

            if tt.expectError {
                assert.Error(t, err)
                assert.Contains(t, err.Error(), tt.errorMsg)
            } else {
                assert.NoError(t, err)
                assert.NotNil(t, ticket)
            }
        })
    }
}
```

**Output**:
```
=== RUN   TestTicketService_Create
=== RUN   TestTicketService_Create/success_-_valid_input
=== RUN   TestTicketService_Create/error_-_empty_title
--- PASS: TestTicketService_Create (0.00s)
    --- PASS: TestTicketService_Create/success_-_valid_input (0.00s)
    --- PASS: TestTicketService_Create/error_-_empty_title (0.00s)
```

**Why**: Subtests provide clear test output, enable running specific tests with -run flag.

---

### Section 3: Assertion Rules

#### RULE-TEST-005: Use testify/assert for assertions

**Enforcement**: Use assert package for readable assertions with good error messages

**CORRECT**:
```go
import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestTicket_Close(t *testing.T) {
    ticket := &Ticket{
        ID:     "test-123",
        Status: StatusOpen,
    }

    err := ticket.Close()

    // Use assert for non-critical checks
    assert.NoError(t, err)
    assert.Equal(t, StatusClosed, ticket.Status)
    assert.NotNil(t, ticket.ClosedAt)

    // Use require for critical checks (stops test on failure)
    require.NotNil(t, ticket)
    require.NoError(t, err)  // If this fails, don't continue
    assert.Equal(t, StatusClosed, ticket.Status)
}

func TestTicket_Validate(t *testing.T) {
    ticket := &Ticket{Title: ""}

    err := ticket.Validate()

    assert.Error(t, err)
    assert.Contains(t, err.Error(), "title is required")
    assert.ErrorIs(t, err, ErrInvalidInput)
}
```

**WRONG**:
```go
func TestTicket_Close(t *testing.T) {
    ticket := &Ticket{ID: "test-123", Status: StatusOpen}
    err := ticket.Close()

    // ✗ WRONG: Manual if checks (verbose, poor error messages)
    if err != nil {
        t.Errorf("expected no error, got %v", err)
    }

    if ticket.Status != StatusClosed {
        t.Errorf("expected status Closed, got %v", ticket.Status)
    }

    if ticket.ClosedAt == nil {
        t.Error("expected ClosedAt to be set")
    }
}
```

**Why**: assert/require provide clear error messages, better test output, less boilerplate.

---

#### RULE-TEST-006: Use require for critical assertions

**Enforcement**: require stops test on failure, assert continues

**CORRECT**:
```go
func TestTicketService_Create(t *testing.T) {
    service := setupService(t)
    require.NotNil(t, service)  // ✓ Critical: can't proceed without service

    input := &CreateTicketInput{Title: "Test", Description: "Desc"}
    ticket, err := service.Create(context.Background(), input)

    require.NoError(t, err)      // ✓ Critical: can't check ticket if error
    require.NotNil(t, ticket)    // ✓ Critical: can't access fields if nil

    // Now safe to use assert
    assert.Equal(t, "Test", ticket.Title)
    assert.Equal(t, StatusOpen, ticket.Status)
    assert.NotEmpty(t, ticket.ID)
}
```

**WRONG**:
```go
func TestTicketService_Create(t *testing.T) {
    service := setupService(t)
    assert.NotNil(t, service)    // ✗ Continue even if nil

    ticket, err := service.Create(context.Background(), input)
    assert.NoError(t, err)       // ✗ Continue even if error
    // ✗ PANIC: ticket is nil if creation failed
    assert.Equal(t, "Test", ticket.Title)
}
```

**Why**: require prevents cascading failures and panics from nil pointer dereferences.

---

### Section 4: Mock and Stub Rules

#### RULE-TEST-007: Use testify/mock for mocking interfaces

**Enforcement**: Mock dependencies with testify/mock

**CORRECT**:
```go
// File: internal/domain/ticket/mocks/repository.go
package mocks

import (
    "context"
    "github.com/stretchr/testify/mock"
    "yourproject/internal/domain/ticket"
)

type Repository struct {
    mock.Mock
}

func (m *Repository) Save(ctx context.Context, t *ticket.Ticket) error {
    args := m.Called(ctx, t)
    return args.Error(0)
}

func (m *Repository) FindByID(ctx context.Context, id string) (*ticket.Ticket, error) {
    args := m.Called(ctx, id)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*ticket.Ticket), args.Error(1)
}

// Usage in test
func TestTicketService_Create(t *testing.T) {
    mockRepo := new(mocks.Repository)

    // Setup expectations
    mockRepo.On("Save", mock.Anything, mock.MatchedBy(func(t *ticket.Ticket) bool {
        return t.Title == "Test"
    })).Return(nil)

    service := NewTicketService(mockRepo)
    ticket, err := service.Create(context.Background(), &CreateTicketInput{
        Title: "Test",
    })

    require.NoError(t, err)
    assert.NotNil(t, ticket)

    // Verify expectations met
    mockRepo.AssertExpectations(t)
}
```

**WRONG**:
```go
// ✗ WRONG: Manual mock (verbose, error-prone)
type fakeRepository struct {
    saveFunc func(ctx context.Context, t *Ticket) error
}

func (f *fakeRepository) Save(ctx context.Context, t *Ticket) error {
    if f.saveFunc != nil {
        return f.saveFunc(ctx, t)
    }
    return nil
}
```

**Why**: testify/mock provides type-safe mocking, expectation verification, call matching.

---

### Section 5: Test Setup and Teardown Rules

#### RULE-TEST-008: Use t.Cleanup for resource cleanup

**Enforcement**: Register cleanup functions with t.Cleanup instead of defer

**CORRECT**:
```go
func TestTicketRepository_Integration(t *testing.T) {
    // Setup database
    db := setupTestDB(t)
    t.Cleanup(func() {
        db.Close()  // ✓ Cleanup runs even if test panics
    })

    // Setup repository
    repo := NewTicketRepository(db)

    // Create test data
    ticket := &Ticket{ID: "test-123", Title: "Test"}
    err := repo.Save(context.Background(), ticket)
    require.NoError(t, err)

    // Cleanup test data
    t.Cleanup(func() {
        repo.Delete(context.Background(), "test-123")
    })

    // Test logic
    found, err := repo.FindByID(context.Background(), "test-123")
    require.NoError(t, err)
    assert.Equal(t, "Test", found.Title)
}

func setupTestDB(t *testing.T) *sql.DB {
    db, err := sql.Open("postgres", "test_dsn")
    require.NoError(t, err)

    // Register cleanup
    t.Cleanup(func() {
        db.Close()
    })

    return db
}
```

**WRONG**:
```go
func TestTicketRepository_Integration(t *testing.T) {
    db := setupTestDB(t)
    defer db.Close()  // ✗ defer doesn't run on t.FailNow()

    repo := NewTicketRepository(db)
    // ...
}
```

**Why**: t.Cleanup runs even if test fails with t.FailNow(), ensures proper cleanup.

---

#### RULE-TEST-009: Use test helpers with t.Helper()

**Enforcement**: Mark helper functions with t.Helper() for better error reporting

**CORRECT**:
```go
func createTestTicket(t *testing.T, title string) *Ticket {
    t.Helper()  // ✓ Marks this as helper function

    ticket := &Ticket{
        ID:    uuid.New().String(),
        Title: title,
    }

    if title == "" {
        t.Fatal("title cannot be empty")  // Error reports caller's line
    }

    return ticket
}

func TestTicketService_Create(t *testing.T) {
    ticket := createTestTicket(t, "Test")  // Error points to this line, not inside helper
    assert.NotNil(t, ticket)
}
```

**WRONG**:
```go
func createTestTicket(t *testing.T, title string) *Ticket {
    // ✗ Missing t.Helper()
    ticket := &Ticket{ID: uuid.New().String(), Title: title}
    if title == "" {
        t.Fatal("title cannot be empty")  // ✗ Error points to this line
    }
    return ticket
}
```

**Why**: t.Helper() improves error messages by pointing to actual test code, not helper.

---

### Section 6: Integration Test Rules

#### RULE-TEST-010: Use build tags for integration tests

**Enforcement**: Integration tests use // +build integration tag

**CORRECT**:
```go
// File: tests/integration/ticket_repository_test.go
// +build integration

package integration

import (
    "context"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestTicketRepository_Integration(t *testing.T) {
    // Setup real database
    db := setupTestDatabase(t)
    t.Cleanup(func() { db.Close() })

    repo := NewTicketRepository(db)

    // Test with real database
    ticket := &Ticket{
        ID:          "test-123",
        Title:       "Test",
        Description: "Test description",
    }

    err := repo.Save(context.Background(), ticket)
    require.NoError(t, err)

    found, err := repo.FindByID(context.Background(), "test-123")
    require.NoError(t, err)
    assert.Equal(t, ticket.Title, found.Title)
}
```

**Running tests**:
```bash
# Run only unit tests (default)
go test ./...

# Run integration tests
go test -tags=integration ./...

# Run all tests
go test -tags=integration ./...
```

**Why**: Build tags separate fast unit tests from slow integration tests.

---

#### RULE-TEST-011: Use testcontainers for integration tests

**Enforcement**: Integration tests use testcontainers for dependencies

**CORRECT**:
```go
// +build integration

package integration

import (
    "context"
    "testing"
    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/wait"
)

func setupPostgres(t *testing.T) string {
    t.Helper()

    ctx := context.Background()

    req := testcontainers.ContainerRequest{
        Image:        "postgres:15-alpine",
        ExposedPorts: []string{"5432/tcp"},
        Env: map[string]string{
            "POSTGRES_USER":     "test",
            "POSTGRES_PASSWORD": "test",
            "POSTGRES_DB":       "testdb",
        },
        WaitingFor: wait.ForLog("database system is ready to accept connections"),
    }

    postgresC, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
        ContainerRequest: req,
        Started:          true,
    })
    require.NoError(t, err)

    t.Cleanup(func() {
        postgresC.Terminate(ctx)
    })

    host, _ := postgresC.Host(ctx)
    port, _ := postgresC.MappedPort(ctx, "5432")

    dsn := fmt.Sprintf("postgres://test:test@%s:%s/testdb?sslmode=disable",
        host, port.Port())

    return dsn
}

func TestTicketRepository_WithPostgres(t *testing.T) {
    dsn := setupPostgres(t)
    db, err := sql.Open("postgres", dsn)
    require.NoError(t, err)
    t.Cleanup(func() { db.Close() })

    // Run migrations
    runMigrations(t, db)

    // Test repository with real Postgres
    repo := NewTicketRepository(db)
    // ... test logic
}
```

**Why**: Testcontainers provide isolated, reproducible test environments with real dependencies.

---

### Section 7: Benchmark Rules

#### RULE-TEST-012: Write benchmarks for performance-critical code

**Enforcement**: Benchmark functions named Benchmark* with b *testing.B parameter

**CORRECT**:
```go
func BenchmarkCalculatePriority(b *testing.B) {
    for i := 0; i < b.N; i++ {
        calculatePriority(4, 3)
    }
}

func BenchmarkTicket_Validate(b *testing.B) {
    ticket := &Ticket{
        ID:          "test-123",
        Title:       "Test ticket title",
        Description: "Test description",
    }

    b.ResetTimer()  // Reset timer after setup

    for i := 0; i < b.N; i++ {
        ticket.Validate()
    }
}

func BenchmarkTicketService_Create(b *testing.B) {
    mockRepo := new(mocks.Repository)
    mockRepo.On("Save", mock.Anything, mock.Anything).Return(nil)

    service := NewTicketService(mockRepo)
    input := &CreateTicketInput{
        Title:       "Test",
        Description: "Test description",
    }

    b.ResetTimer()

    for i := 0; i < b.N; i++ {
        service.Create(context.Background(), input)
    }
}

// Benchmark with sub-benchmarks
func BenchmarkFormatting(b *testing.B) {
    ticket := &Ticket{ID: "test-123", Title: "Test"}

    b.Run("fmt.Sprintf", func(b *testing.B) {
        for i := 0; i < b.N; i++ {
            _ = fmt.Sprintf("Ticket: %s - %s", ticket.ID, ticket.Title)
        }
    })

    b.Run("strings.Builder", func(b *testing.B) {
        for i := 0; i < b.N; i++ {
            var builder strings.Builder
            builder.WriteString("Ticket: ")
            builder.WriteString(ticket.ID)
            builder.WriteString(" - ")
            builder.WriteString(ticket.Title)
            _ = builder.String()
        }
    })
}
```

**Running benchmarks**:
```bash
# Run benchmarks
go test -bench=. -benchmem

# Run specific benchmark
go test -bench=BenchmarkCalculatePriority

# With memory profiling
go test -bench=. -benchmem -memprofile=mem.out

# With CPU profiling
go test -bench=. -cpuprofile=cpu.out
```

**Why**: Benchmarks measure performance, identify bottlenecks, prevent regressions.

---

### Section 8: Coverage Rules

#### RULE-TEST-013: Aim for 80%+ code coverage

**Enforcement**: Run tests with coverage report, aim for >80%

**Commands**:
```bash
# Generate coverage report
go test -coverprofile=coverage.out ./...

# View coverage in browser
go tool cover -html=coverage.out

# Check coverage percentage
go test -cover ./...

# Coverage per package
go test -coverprofile=coverage.out ./... && \
    go tool cover -func=coverage.out
```

**CORRECT Coverage Report**:
```
yourproject/internal/domain/ticket           coverage: 85.2% of statements
yourproject/internal/application/ticket      coverage: 90.1% of statements
yourproject/internal/infrastructure/persistence  coverage: 78.5% of statements
```

**Test Coverage Guidelines**:
```go
// File: internal/domain/ticket/ticket.go
package ticket

type Ticket struct {
    ID     string
    Title  string
    Status TicketStatus
}

// ✓ Should be tested (business logic)
func (t *Ticket) Close() error {
    if t.Status == StatusClosed {
        return ErrAlreadyClosed
    }
    t.Status = StatusClosed
    return nil
}

// ✓ Should be tested (validation)
func (t *Ticket) Validate() error {
    if t.Title == "" {
        return ErrInvalidInput
    }
    return nil
}

// ✓ Should be tested (calculation)
func (t *Ticket) CalculatePriority() Priority {
    return calculatePriority(t.Urgency, t.Impact)
}

// Coverage excludes:
// - Simple getters/setters
// - Generated code
// - Main function
```

**Why**: High coverage ensures code is tested, catches regressions, improves confidence.

---

### Section 9: Contract Test Rules

#### RULE-TEST-014: Write contract tests for API schemas

**Enforcement**: Validate request/response schemas with JSON Schema

**CORRECT**:
```go
// +build contract

package contract

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/xeipuuv/gojsonschema"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

const createTicketRequestSchema = `{
    "type": "object",
    "required": ["title", "description"],
    "properties": {
        "title": {
            "type": "string",
            "minLength": 1,
            "maxLength": 200
        },
        "description": {
            "type": "string",
            "minLength": 1,
            "maxLength": 5000
        },
        "priority": {
            "type": "string",
            "enum": ["low", "medium", "high", "critical"]
        }
    },
    "additionalProperties": false
}`

const createTicketResponseSchema = `{
    "type": "object",
    "required": ["id", "title", "status", "created_at"],
    "properties": {
        "id": {"type": "string"},
        "title": {"type": "string"},
        "description": {"type": "string"},
        "status": {"type": "string"},
        "priority": {"type": "string"},
        "created_at": {
            "type": "string",
            "format": "date-time"
        }
    }
}`

func TestCreateTicketContract(t *testing.T) {
    server := setupTestServer()
    defer server.Close()

    reqBody := `{
        "title": "Test ticket",
        "description": "Test description",
        "priority": "high"
    }`

    req, _ := http.NewRequest("POST", server.URL+"/api/v1/tickets",
        strings.NewReader(reqBody))
    req.Header.Set("Content-Type", "application/json")

    resp, err := http.DefaultClient.Do(req)
    require.NoError(t, err)
    defer resp.Body.Close()

    assert.Equal(t, http.StatusCreated, resp.StatusCode)

    // Validate response schema
    var responseBody map[string]interface{}
    err = json.NewDecoder(resp.Body).Decode(&responseBody)
    require.NoError(t, err)

    schemaLoader := gojsonschema.NewStringLoader(createTicketResponseSchema)
    documentLoader := gojsonschema.NewGoLoader(responseBody)

    result, err := gojsonschema.Validate(schemaLoader, documentLoader)
    require.NoError(t, err)

    if !result.Valid() {
        t.Error("Response schema validation failed:")
        for _, err := range result.Errors() {
            t.Errorf("- %s", err)
        }
    }
}
```

**Why**: Contract tests catch breaking API changes, ensure schema compliance.

---

## Enforcement Checklist for /gen-test

Before returning generated test code, verify:

- [ ] **TEST-001**: Test files named *_test.go
- [ ] **TEST-002**: package_test for black-box tests when appropriate
- [ ] **TEST-003**: Table-driven tests for multiple scenarios
- [ ] **TEST-004**: t.Run for subtests with descriptive names
- [ ] **TEST-005**: testify/assert used for assertions
- [ ] **TEST-006**: require used for critical assertions
- [ ] **TEST-007**: testify/mock for interface mocking
- [ ] **TEST-008**: t.Cleanup for resource cleanup
- [ ] **TEST-009**: t.Helper() in test helpers
- [ ] **TEST-010**: Build tags for integration tests
- [ ] **TEST-011**: Testcontainers for integration dependencies
- [ ] **TEST-012**: Benchmarks for performance-critical code
- [ ] **TEST-013**: Coverage >80% targeted
- [ ] **TEST-014**: Contract tests for API schemas

## Validation Commands

Run these commands before returning generated test code:

```bash
# Run all unit tests
go test ./...

# Run with race detector
go test -race ./...

# Run integration tests
go test -tags=integration ./...

# Run contract tests
go test -tags=contract ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out

# Run benchmarks
go test -bench=. -benchmem

# Verify tests compile
go test -c ./...
```

---

**Summary**: /gen-test MUST create comprehensive Go tests using table-driven approach, proper mocking, adequate coverage, build tags for test types, and benchmarks for performance-critical code.
