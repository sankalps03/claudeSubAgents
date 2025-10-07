# Go Coding Rules for /gen-go-code Command

**Purpose**: Rules for generating general Go code (functions, utilities, helpers) following Go conventions and best practices.

**Base Rules**: This file extends [go-coding-rules.md](./go-coding-rules.md). All base rules apply.

---

## Command-Specific Rules

### Section 1: Function Design Rules

#### RULE-CODE-001: Functions MUST have single responsibility

**Enforcement**: Each function does one thing well

**CORRECT**:
```go
// Good: Single responsibility - validates ticket input
func validateTicketInput(input *CreateTicketInput) error {
    if input.Title == "" {
        return fmt.Errorf("title is required")
    }
    if len(input.Title) > 200 {
        return fmt.Errorf("title must be max 200 characters")
    }
    if input.Description == "" {
        return fmt.Errorf("description is required")
    }
    return nil
}

// Good: Single responsibility - creates ticket entity
func createTicketEntity(input *CreateTicketInput, userID string) *Ticket {
    return &Ticket{
        ID:          generateID(),
        Title:       input.Title,
        Description: input.Description,
        Status:      StatusOpen,
        CreatedBy:   userID,
        CreatedAt:   time.Now().UTC(),
    }
}

// Good: Single responsibility - saves ticket
func (r *ticketRepository) save(ctx context.Context, ticket *Ticket) error {
    // Save logic only
    return r.db.Save(ctx, ticket)
}
```

**WRONG**:
```go
// WRONG: Multiple responsibilities in one function
func CreateTicket(input *CreateTicketInput, userID string) (*Ticket, error) {
    // ✗ Validation
    if input.Title == "" {
        return nil, errors.New("title required")
    }

    // ✗ Business logic
    ticket := &Ticket{
        ID:        generateID(),
        Title:     input.Title,
        CreatedBy: userID,
    }

    // ✗ Persistence
    if err := db.Save(ticket); err != nil {
        return nil, err
    }

    // ✗ Event publishing
    publishEvent("TicketCreated", ticket)

    return ticket, nil
}
```

**Why**: Single responsibility makes functions testable, reusable, and maintainable.

---

#### RULE-CODE-002: Prefer pure functions when possible

**Enforcement**: Functions with no side effects, deterministic output

**CORRECT**:
```go
// Pure function - same input always produces same output
func calculatePriority(urgency, impact int) string {
    score := urgency * impact
    switch {
    case score >= 20:
        return "critical"
    case score >= 10:
        return "high"
    case score >= 5:
        return "medium"
    default:
        return "low"
    }
}

// Pure function - no side effects
func formatTicketID(prefix string, number int) string {
    return fmt.Sprintf("%s-%06d", prefix, number)
}

// Pure function - transformation
func ticketToDTO(ticket *Ticket) *TicketDTO {
    return &TicketDTO{
        ID:          ticket.ID,
        Title:       ticket.Title,
        Description: ticket.Description,
        Status:      string(ticket.Status),
    }
}
```

**WRONG**:
```go
var counter int  // ✗ Global state

// WRONG: Not pure, depends on global state
func generateTicketNumber() int {
    counter++  // ✗ Side effect, non-deterministic
    return counter
}

// WRONG: Not pure, has side effect
func logAndFormatID(id string) string {
    log.Println("Formatting ID:", id)  // ✗ Side effect
    return strings.ToUpper(id)
}
```

**Why**: Pure functions are easier to test, reason about, and parallelize.

---

#### RULE-CODE-003: Use functional options pattern for complex initialization

**Enforcement**: When function has >3 parameters or optional config, use options

**CORRECT**:
```go
// Option function type
type ClientOption func(*Client)

// Client with reasonable defaults
type Client struct {
    baseURL    string
    timeout    time.Duration
    maxRetries int
    logger     *slog.Logger
}

// Constructor with options
func NewClient(baseURL string, opts ...ClientOption) *Client {
    // Defaults
    c := &Client{
        baseURL:    baseURL,
        timeout:    30 * time.Second,
        maxRetries: 3,
        logger:     slog.Default(),
    }

    // Apply options
    for _, opt := range opts {
        opt(c)
    }

    return c
}

// Option functions
func WithTimeout(timeout time.Duration) ClientOption {
    return func(c *Client) {
        c.timeout = timeout
    }
}

func WithMaxRetries(retries int) ClientOption {
    return func(c *Client) {
        c.maxRetries = retries
    }
}

func WithLogger(logger *slog.Logger) ClientOption {
    return func(c *Client) {
        c.logger = logger
    }
}

// Usage
client := NewClient("https://api.example.com",
    WithTimeout(60*time.Second),
    WithMaxRetries(5),
    WithLogger(customLogger),
)
```

**WRONG**:
```go
// WRONG: Too many parameters, hard to use
func NewClient(
    baseURL string,
    timeout time.Duration,
    maxRetries int,
    logger *slog.Logger,
    enableMetrics bool,
    metricsPort int,
    authToken string,
) *Client {
    // ...
}

// WRONG: Multiple constructor functions
func NewClientWithTimeout(baseURL string, timeout time.Duration) *Client { /* ... */ }
func NewClientWithRetries(baseURL string, retries int) *Client { /* ... */ }
func NewClientWithLogger(baseURL string, logger *slog.Logger) *Client { /* ... */ }
```

**Why**: Functional options provide flexibility, backward compatibility, and clear intent.

---

#### RULE-CODE-004: Return early to reduce nesting

**Enforcement**: Handle errors and edge cases first, main logic last

**CORRECT**:
```go
func ProcessTicket(ctx context.Context, ticketID string) (*Result, error) {
    // Early returns for validation
    if ticketID == "" {
        return nil, errors.New("ticket ID is required")
    }

    // Early return for context cancellation
    if ctx.Err() != nil {
        return nil, ctx.Err()
    }

    // Early return for error
    ticket, err := fetchTicket(ctx, ticketID)
    if err != nil {
        return nil, fmt.Errorf("fetching ticket: %w", err)
    }

    // Early return for invalid state
    if ticket.Status == StatusClosed {
        return nil, errors.New("cannot process closed ticket")
    }

    // Main logic (not nested)
    result := processLogic(ticket)
    return result, nil
}
```

**WRONG**:
```go
func ProcessTicket(ctx context.Context, ticketID string) (*Result, error) {
    // WRONG: Deep nesting, hard to follow
    if ticketID != "" {
        if ctx.Err() == nil {
            ticket, err := fetchTicket(ctx, ticketID)
            if err == nil {
                if ticket.Status != StatusClosed {
                    result := processLogic(ticket)
                    return result, nil
                } else {
                    return nil, errors.New("cannot process closed ticket")
                }
            } else {
                return nil, fmt.Errorf("fetching ticket: %w", err)
            }
        } else {
            return nil, ctx.Err()
        }
    } else {
        return nil, errors.New("ticket ID is required")
    }
}
```

**Why**: Early returns reduce cognitive load, improve readability, prevent deep nesting.

---

### Section 2: Error Handling Rules

#### RULE-CODE-005: Use sentinel errors for expected conditions

**Enforcement**: Define package-level errors for known error conditions

**CORRECT**:
```go
// File: internal/domain/ticket/errors.go
package ticket

import "errors"

// Sentinel errors for known conditions
var (
    ErrNotFound      = errors.New("ticket not found")
    ErrAlreadyExists = errors.New("ticket already exists")
    ErrInvalidStatus = errors.New("invalid ticket status")
    ErrClosed        = errors.New("ticket is closed")
    ErrUnauthorized  = errors.New("unauthorized to modify ticket")
)

// Usage
func (s *Service) GetByID(ctx context.Context, id string) (*Ticket, error) {
    ticket, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return nil, ErrNotFound  // Sentinel error
    }
    return ticket, nil
}

// Checking errors
func ProcessTicket(ctx context.Context, id string) error {
    ticket, err := service.GetByID(ctx, id)
    if errors.Is(err, ticket.ErrNotFound) {
        // Handle not found
        return nil
    }
    if errors.Is(err, ticket.ErrClosed) {
        // Handle closed ticket
        return nil
    }
    // ...
}
```

**WRONG**:
```go
// WRONG: String comparison, error strings as API
func (s *Service) GetByID(ctx context.Context, id string) (*Ticket, error) {
    ticket, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return nil, errors.New("ticket not found")  // ✗ New error each time
    }
    return ticket, nil
}

// WRONG: Fragile string comparison
if err != nil && err.Error() == "ticket not found" {  // ✗ Brittle
    // Handle not found
}
```

**Why**: Sentinel errors enable reliable error checking with errors.Is(), not string comparison.

---

#### RULE-CODE-006: Use custom error types for rich context

**Enforcement**: When errors need additional context, use custom types

**CORRECT**:
```go
// Custom error type with context
type ValidationError struct {
    Field   string
    Value   interface{}
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed for field '%s': %s", e.Field, e.Message)
}

// Check if error is specific type
func (e *ValidationError) Is(target error) bool {
    _, ok := target.(*ValidationError)
    return ok
}

// Usage
func validateTicket(ticket *Ticket) error {
    if ticket.Title == "" {
        return &ValidationError{
            Field:   "title",
            Value:   ticket.Title,
            Message: "title is required",
        }
    }
    if len(ticket.Title) > 200 {
        return &ValidationError{
            Field:   "title",
            Value:   ticket.Title,
            Message: "title must be max 200 characters",
        }
    }
    return nil
}

// Checking custom errors
err := validateTicket(ticket)
var validationErr *ValidationError
if errors.As(err, &validationErr) {
    fmt.Printf("Validation failed: field=%s, value=%v\n",
        validationErr.Field, validationErr.Value)
}
```

**WRONG**:
```go
// WRONG: No context, just string
func validateTicket(ticket *Ticket) error {
    if ticket.Title == "" {
        return errors.New("validation failed")  // ✗ No details
    }
    return nil
}
```

**Why**: Custom error types carry structured context, enable type-safe error handling.

---

#### RULE-CODE-007: Always wrap errors with context

**Enforcement**: Use fmt.Errorf with %w verb to preserve error chain

**CORRECT**:
```go
func ProcessTicket(ctx context.Context, id string) error {
    ticket, err := s.repo.FindByID(ctx, id)
    if err != nil {
        // Wrap error with context
        return fmt.Errorf("finding ticket %s: %w", id, err)
    }

    if err := validateTicket(ticket); err != nil {
        // Wrap error with operation context
        return fmt.Errorf("validating ticket: %w", err)
    }

    if err := s.publisher.Publish(ctx, ticket); err != nil {
        // Wrap error preserving chain
        return fmt.Errorf("publishing ticket event: %w", err)
    }

    return nil
}

// Error chain preserved, can check original errors
err := ProcessTicket(ctx, "ticket-123")
if errors.Is(err, ticket.ErrNotFound) {
    // Can still detect original error
}
```

**WRONG**:
```go
func ProcessTicket(ctx context.Context, id string) error {
    ticket, err := s.repo.FindByID(ctx, id)
    if err != nil {
        // ✗ WRONG: Using %v loses error chain
        return fmt.Errorf("finding ticket: %v", err)
    }

    if err := validateTicket(ticket); err != nil {
        // ✗ WRONG: Not adding context
        return err
    }

    if err := s.publisher.Publish(ctx, ticket); err != nil {
        // ✗ WRONG: Creating new error, losing original
        return errors.New("publish failed")
    }

    return nil
}
```

**Why**: Error wrapping preserves error chain for errors.Is/As, adds context for debugging.

---

### Section 3: Concurrency Rules

#### RULE-CODE-008: Pass context as first parameter

**Enforcement**: All functions accepting context have it as first parameter named ctx

**CORRECT**:
```go
// Context as first parameter
func ProcessTickets(ctx context.Context, ticketIDs []string) error {
    for _, id := range ticketIDs {
        // Check context cancellation
        if ctx.Err() != nil {
            return ctx.Err()
        }

        if err := processTicket(ctx, id); err != nil {
            return err
        }
    }
    return nil
}

// Context passed through call chain
func processTicket(ctx context.Context, id string) error {
    ticket, err := fetchTicket(ctx, id)  // Propagate context
    if err != nil {
        return err
    }

    return updateTicket(ctx, ticket)  // Propagate context
}
```

**WRONG**:
```go
// ✗ WRONG: Context not first parameter
func ProcessTickets(ticketIDs []string, ctx context.Context) error {
    // ...
}

// ✗ WRONG: Context not named 'ctx'
func ProcessTickets(context context.Context, ids []string) error {
    // ...
}

// ✗ WRONG: Not propagating context
func processTicket(id string) error {
    ticket, err := fetchTicket(context.Background(), id)  // ✗ New context
    // ...
}
```

**Why**: Context-first is Go convention. Propagating context enables cancellation and deadlines.

---

#### RULE-CODE-009: Use sync.Once for one-time initialization

**Enforcement**: Lazy initialization that must happen exactly once uses sync.Once

**CORRECT**:
```go
type Service struct {
    client *http.Client
    once   sync.Once
}

func (s *Service) getClient() *http.Client {
    s.once.Do(func() {
        // Initialize exactly once, even with concurrent calls
        s.client = &http.Client{
            Timeout: 30 * time.Second,
            Transport: &http.Transport{
                MaxIdleConns:        100,
                MaxIdleConnsPerHost: 10,
            },
        }
    })
    return s.client
}

// Safe concurrent usage
func (s *Service) MakeRequest(url string) error {
    client := s.getClient()  // Guaranteed initialized once
    // Use client...
    return nil
}
```

**WRONG**:
```go
type Service struct {
    client *http.Client
    mu     sync.Mutex
}

// WRONG: Manual lock check pattern (inefficient)
func (s *Service) getClient() *http.Client {
    s.mu.Lock()
    defer s.mu.Unlock()

    if s.client == nil {
        s.client = &http.Client{Timeout: 30 * time.Second}
    }
    return s.client
}

// WRONG: No synchronization (race condition)
func (s *Service) getClient() *http.Client {
    if s.client == nil {  // ✗ Race: multiple goroutines can initialize
        s.client = &http.Client{Timeout: 30 * time.Second}
    }
    return s.client
}
```

**Why**: sync.Once provides thread-safe, efficient one-time initialization.

---

#### RULE-CODE-010: Use sync.WaitGroup for goroutine coordination

**Enforcement**: When spawning goroutines, use WaitGroup to wait for completion

**CORRECT**:
```go
func ProcessTicketsBatch(ctx context.Context, tickets []*Ticket) error {
    var wg sync.WaitGroup
    errCh := make(chan error, len(tickets))

    for _, ticket := range tickets {
        wg.Add(1)
        go func(t *Ticket) {
            defer wg.Done()

            if err := processTicket(ctx, t); err != nil {
                errCh <- fmt.Errorf("processing ticket %s: %w", t.ID, err)
            }
        }(ticket)  // Pass ticket as parameter to avoid closure issue
    }

    // Wait for all goroutines
    wg.Wait()
    close(errCh)

    // Collect errors
    var errs []error
    for err := range errCh {
        errs = append(errs, err)
    }

    if len(errs) > 0 {
        return fmt.Errorf("batch processing failed: %v", errs)
    }

    return nil
}
```

**WRONG**:
```go
func ProcessTicketsBatch(ctx context.Context, tickets []*Ticket) error {
    for _, ticket := range tickets {
        // ✗ WRONG: Fire and forget, no way to know when complete
        go func() {
            processTicket(ctx, ticket)  // ✗ Also: closure bug
        }()
    }

    // ✗ Function returns immediately, goroutines still running
    return nil
}

// WRONG: sleep instead of proper synchronization
func ProcessTicketsBatch(ctx context.Context, tickets []*Ticket) error {
    for _, ticket := range tickets {
        go processTicket(ctx, ticket)
    }

    time.Sleep(5 * time.Second)  // ✗ Arbitrary wait, brittle
    return nil
}
```

**Why**: WaitGroup properly synchronizes goroutine completion, prevents premature returns.

---

### Section 4: Data Structure Rules

#### RULE-CODE-011: Preallocate slices with known capacity

**Enforcement**: When final size known or estimatable, preallocate capacity

**CORRECT**:
```go
// Known size: preallocate exact capacity
func ConvertTickets(tickets []*Ticket) []*TicketDTO {
    dtos := make([]*TicketDTO, 0, len(tickets))  // ✓ Preallocate capacity

    for _, ticket := range tickets {
        dtos = append(dtos, ticketToDTO(ticket))
    }

    return dtos
}

// Estimated size: preallocate estimated capacity
func FilterActiveTickets(tickets []*Ticket) []*Ticket {
    // Estimate 70% are active
    active := make([]*Ticket, 0, len(tickets)*7/10)

    for _, ticket := range tickets {
        if ticket.Status != StatusClosed {
            active = append(active, ticket)
        }
    }

    return active
}
```

**WRONG**:
```go
// WRONG: No preallocation, multiple reallocations
func ConvertTickets(tickets []*Ticket) []*TicketDTO {
    var dtos []*TicketDTO  // ✗ nil slice, will reallocate multiple times

    for _, ticket := range tickets {
        dtos = append(dtos, ticketToDTO(ticket))
    }

    return dtos
}
```

**Why**: Preallocation avoids multiple memory allocations and copies, improves performance.

---

#### RULE-CODE-012: Use strings.Builder for string concatenation

**Enforcement**: When building strings in loop, use strings.Builder

**CORRECT**:
```go
func FormatTicketList(tickets []*Ticket) string {
    var builder strings.Builder

    // Preallocate capacity if size estimatable
    builder.Grow(len(tickets) * 50)  // Estimate 50 bytes per ticket

    builder.WriteString("Tickets:\n")
    for i, ticket := range tickets {
        builder.WriteString(fmt.Sprintf("%d. %s - %s\n", i+1, ticket.ID, ticket.Title))
    }

    return builder.String()
}
```

**WRONG**:
```go
func FormatTicketList(tickets []*Ticket) string {
    result := "Tickets:\n"  // ✗ String concatenation in loop

    for i, ticket := range tickets {
        // ✗ WRONG: Creates new string each iteration
        result += fmt.Sprintf("%d. %s - %s\n", i+1, ticket.ID, ticket.Title)
    }

    return result
}
```

**Why**: strings.Builder minimizes allocations, uses single buffer, much faster for loops.

---

### Section 5: Utility Function Rules

#### RULE-CODE-013: Helper functions MUST be unexported unless needed externally

**Enforcement**: Unexported (lowercase) unless part of public API

**CORRECT**:
```go
// Public function (exported)
func FormatTicketID(id string) string {
    return formatID("TICKET", id)
}

// Helper function (unexported)
func formatID(prefix, id string) string {
    return fmt.Sprintf("%s-%s", prefix, strings.ToUpper(id))
}

// Helper function (unexported)
func validateID(id string) error {
    if id == "" {
        return errors.New("ID cannot be empty")
    }
    return nil
}
```

**WRONG**:
```go
// ✗ WRONG: Helper exported unnecessarily
func FormatID(prefix, id string) string {  // Exported but just a helper
    return fmt.Sprintf("%s-%s", prefix, strings.ToUpper(id))
}

// ✗ WRONG: Everything exported
func ValidateID(id string) error {  // Too generic, shouldn't be exported
    // ...
}
```

**Why**: Minimize public API surface. Unexported functions can change without breaking consumers.

---

#### RULE-CODE-014: Use table-driven tests for functions

**Enforcement**: Test functions with multiple scenarios using table-driven approach

**CORRECT**:
```go
func TestCalculatePriority(t *testing.T) {
    tests := []struct {
        name     string
        urgency  int
        impact   int
        expected string
    }{
        {
            name:     "critical priority",
            urgency:  5,
            impact:   5,
            expected: "critical",
        },
        {
            name:     "high priority",
            urgency:  4,
            impact:   3,
            expected: "high",
        },
        {
            name:     "medium priority",
            urgency:  2,
            impact:   3,
            expected: "medium",
        },
        {
            name:     "low priority",
            urgency:  1,
            impact:   2,
            expected: "low",
        },
        {
            name:     "edge case - zero urgency",
            urgency:  0,
            impact:   5,
            expected: "low",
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
// WRONG: Separate test for each case (verbose, duplicated)
func TestCalculatePriority_Critical(t *testing.T) {
    result := calculatePriority(5, 5)
    assert.Equal(t, "critical", result)
}

func TestCalculatePriority_High(t *testing.T) {
    result := calculatePriority(4, 3)
    assert.Equal(t, "high", result)
}

func TestCalculatePriority_Medium(t *testing.T) {
    result := calculatePriority(2, 3)
    assert.Equal(t, "medium", result)
}
```

**Why**: Table-driven tests reduce duplication, improve readability, ensure comprehensive coverage.

---

#### RULE-CODE-015: Document exported functions with examples

**Enforcement**: Exported functions have godoc comments with examples

**CORRECT**:
```go
// CalculatePriority determines ticket priority based on urgency and impact.
// Priority is calculated as urgency * impact, then mapped to a category.
//
// Priority mapping:
//   - critical: score >= 20
//   - high: score >= 10
//   - medium: score >= 5
//   - low: score < 5
//
// Example:
//   priority := CalculatePriority(4, 3)  // Returns "high" (4*3=12)
func CalculatePriority(urgency, impact int) string {
    score := urgency * impact
    switch {
    case score >= 20:
        return "critical"
    case score >= 10:
        return "high"
    case score >= 5:
        return "medium"
    default:
        return "low"
    }
}

// Example test (appears in godoc)
func ExampleCalculatePriority() {
    priority := CalculatePriority(4, 3)
    fmt.Println(priority)
    // Output: high
}
```

**WRONG**:
```go
// ✗ WRONG: No documentation
func CalculatePriority(urgency, impact int) string {
    // ...
}

// ✗ WRONG: Poor documentation (no details)
// CalculatePriority calculates priority
func CalculatePriority(urgency, impact int) string {
    // ...
}
```

**Why**: Good documentation helps users understand function behavior without reading code.

---

## Enforcement Checklist for /gen-go-code

Before returning generated Go code, verify:

- [ ] **CODE-001**: Functions have single responsibility
- [ ] **CODE-002**: Pure functions used where possible
- [ ] **CODE-003**: Functional options for complex initialization (>3 params)
- [ ] **CODE-004**: Early returns reduce nesting
- [ ] **CODE-005**: Sentinel errors for expected conditions
- [ ] **CODE-006**: Custom error types for rich context
- [ ] **CODE-007**: Errors wrapped with %w verb
- [ ] **CODE-008**: Context as first parameter (named ctx)
- [ ] **CODE-009**: sync.Once for one-time initialization
- [ ] **CODE-010**: sync.WaitGroup for goroutine coordination
- [ ] **CODE-011**: Slices preallocated when size known
- [ ] **CODE-012**: strings.Builder for string concatenation in loops
- [ ] **CODE-013**: Helper functions unexported
- [ ] **CODE-014**: Table-driven tests written
- [ ] **CODE-015**: Exported functions documented with examples

## Validation Commands

Run these commands before returning generated code:

```bash
# Verify code compiles
go build ./...

# Run tests
go test -race ./...

# Check test coverage
go test -cover ./...

# Verify formatting
gofmt -l .

# Check for common issues
go vet ./...

# Run linter
golangci-lint run ./...

# Check for race conditions
go test -race ./...
```

---

**Summary**: /gen-go-code MUST create idiomatic Go functions following single responsibility, proper error handling, concurrency patterns, performance best practices, and comprehensive tests with documentation.
