# Go Coding Rules for /gen-method Command

**Purpose**: Rules for generating Go methods (receiver functions) following Go conventions and best practices.

**Base Rules**: This file extends [go-coding-rules.md](./go-coding-rules.md). All base rules apply.

---

## Command-Specific Rules

### Section 1: Receiver Rules

#### RULE-METHOD-001: Use pointer receivers for modification

**Enforcement**: Methods that modify receiver state MUST use pointer receiver

**CORRECT**:
```go
type Ticket struct {
    ID     string
    Title  string
    Status TicketStatus
}

// Pointer receiver - modifies state
func (t *Ticket) Close() {
    t.Status = StatusClosed  // ✓ Modifies t.Status
}

// Pointer receiver - modifies state
func (t *Ticket) UpdateTitle(title string) {
    t.Title = title  // ✓ Modifies t.Title
}

// Pointer receiver - modifies state
func (t *Ticket) Assign(userID string) {
    t.AssigneeID = userID  // ✓ Modifies t.AssigneeID
}
```

**WRONG**:
```go
// ✗ WRONG: Value receiver but modifying state
func (t Ticket) Close() {
    t.Status = StatusClosed  // ✗ Modifies copy, original unchanged
}

// ✗ WRONG: Value receiver but modifying state
func (t Ticket) UpdateTitle(title string) {
    t.Title = title  // ✗ Caller won't see the change
}
```

**Why**: Value receivers work on copies. Modifications don't affect the original.

---

#### RULE-METHOD-002: Use value receivers for read-only methods

**Enforcement**: Methods that only read receiver state SHOULD use value receiver (unless type is large)

**CORRECT**:
```go
type Priority int

const (
    PriorityLow Priority = iota
    PriorityMedium
    PriorityHigh
    PriorityCritical
)

// Value receiver - read-only, small type
func (p Priority) String() string {
    switch p {
    case PriorityLow:
        return "low"
    case PriorityMedium:
        return "medium"
    case PriorityHigh:
        return "high"
    case PriorityCritical:
        return "critical"
    default:
        return "unknown"
    }
}

type TicketID string

// Value receiver - read-only, small type
func (id TicketID) Validate() error {
    if id == "" {
        return errors.New("ticket ID cannot be empty")
    }
    return nil
}

// BUT: Pointer receiver for large struct, even if read-only
type LargeConfig struct {
    // ... many fields (>100 bytes)
}

// Pointer receiver - read-only but large type (avoid copying)
func (c *LargeConfig) GetDatabaseURL() string {
    return c.DatabaseURL
}
```

**Exception**:
```go
type Ticket struct {
    // Large struct with many fields
}

// Pointer receiver even for read-only (consistency + avoid copy)
func (t *Ticket) IsOpen() bool {
    return t.Status == StatusOpen  // Read-only but pointer receiver
}
```

**Why**: Value receivers for small read-only methods. Pointer receivers for consistency or large types.

---

#### RULE-METHOD-003: Receiver name MUST be consistent and short

**Enforcement**: Use 1-2 letter abbreviation, consistent across all methods

**CORRECT**:
```go
type TicketService struct {
    repo       Repository
    publisher  EventPublisher
}

// Consistent receiver name "s" for TicketService
func (s *TicketService) Create(ctx context.Context, input *CreateTicketInput) (*Ticket, error) {
    // ...
}

func (s *TicketService) GetByID(ctx context.Context, id string) (*Ticket, error) {
    // ...
}

func (s *TicketService) Update(ctx context.Context, ticket *Ticket) error {
    // ...
}

type Ticket struct {
    ID     string
    Status TicketStatus
}

// Consistent receiver name "t" for Ticket
func (t *Ticket) IsOpen() bool {
    return t.Status == StatusOpen
}

func (t *Ticket) Close() {
    t.Status = StatusClosed
}
```

**WRONG**:
```go
type TicketService struct{}

// ✗ WRONG: Inconsistent receiver names
func (service *TicketService) Create() {}       // "service"
func (s *TicketService) GetByID() {}            // "s"
func (ticketService *TicketService) Update() {} // "ticketService"

// ✗ WRONG: Long receiver name
func (ticketService *TicketService) Delete() {}

// ✗ WRONG: Using "this" or "self" (not Go convention)
func (this *TicketService) List() {}
func (self *TicketService) Count() {}
```

**Why**: Consistent short names improve readability. "this"/"self" are not Go conventions.

---

#### RULE-METHOD-004: Pointer vs value receiver MUST be consistent

**Enforcement**: Don't mix pointer and value receivers for same type

**CORRECT**:
```go
type Ticket struct {
    ID     string
    Status TicketStatus
}

// All pointer receivers (consistent)
func (t *Ticket) Close() {
    t.Status = StatusClosed
}

func (t *Ticket) Reopen() {
    t.Status = StatusOpen
}

func (t *Ticket) IsOpen() bool {  // Pointer even though read-only (consistency)
    return t.Status == StatusOpen
}

func (t *Ticket) String() string {  // Pointer for consistency
    return fmt.Sprintf("Ticket(%s): %s", t.ID, t.Status)
}
```

**WRONG**:
```go
type Ticket struct {
    ID     string
    Status TicketStatus
}

// ✗ WRONG: Mixing pointer and value receivers
func (t *Ticket) Close() {        // Pointer receiver
    t.Status = StatusClosed
}

func (t Ticket) IsOpen() bool {   // ✗ Value receiver (inconsistent)
    return t.Status == StatusOpen
}

func (t *Ticket) String() string { // Pointer receiver
    return fmt.Sprintf("%s", t.ID)
}

func (t Ticket) Validate() error { // ✗ Value receiver (inconsistent)
    return nil
}
```

**Why**: Consistency prevents confusion, enables interface implementation, avoids surprises.

---

### Section 2: Method Design Rules

#### RULE-METHOD-005: Methods MUST have single responsibility

**Enforcement**: Each method does one thing, name reflects single action

**CORRECT**:
```go
type TicketService struct {
    repo      Repository
    publisher EventPublisher
    validator Validator
}

// Single responsibility: create ticket
func (s *TicketService) Create(ctx context.Context, input *CreateTicketInput) (*Ticket, error) {
    // Validate
    if err := s.validator.ValidateInput(input); err != nil {
        return nil, err
    }

    // Create entity
    ticket := newTicket(input)

    // Save
    if err := s.repo.Save(ctx, ticket); err != nil {
        return nil, fmt.Errorf("saving ticket: %w", err)
    }

    // Publish event
    if err := s.publisher.PublishCreated(ctx, ticket); err != nil {
        // Log but don't fail (eventual consistency)
        slog.ErrorContext(ctx, "Failed to publish event", "error", err)
    }

    return ticket, nil
}

// Single responsibility: close ticket
func (s *TicketService) Close(ctx context.Context, id string) error {
    ticket, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return err
    }

    ticket.Close()

    return s.repo.Save(ctx, ticket)
}

// Single responsibility: validate ticket
func (s *TicketService) Validate(ctx context.Context, ticket *Ticket) error {
    return s.validator.Validate(ticket)
}
```

**WRONG**:
```go
// ✗ WRONG: Multiple responsibilities
func (s *TicketService) ProcessTicket(ctx context.Context, input *CreateTicketInput, shouldClose bool, notify bool) (*Ticket, error) {
    // ✗ Creating
    ticket := newTicket(input)
    s.repo.Save(ctx, ticket)

    // ✗ Closing (conditional logic)
    if shouldClose {
        ticket.Close()
        s.repo.Save(ctx, ticket)
    }

    // ✗ Notifying (conditional logic)
    if notify {
        s.notifier.Notify(ticket)
    }

    // ✗ Generating reports
    report := s.generateReport(ticket)
    s.reportRepo.Save(ctx, report)

    return ticket, nil
}
```

**Why**: Single responsibility makes methods testable, reusable, and maintainable.

---

#### RULE-METHOD-006: Method parameters MUST include context

**Enforcement**: Methods that perform I/O or long operations accept context.Context

**CORRECT**:
```go
// I/O operation - requires context
func (s *TicketService) Create(ctx context.Context, input *CreateTicketInput) (*Ticket, error) {
    // Can propagate cancellation to repository
    ticket, err := s.repo.Save(ctx, newTicket(input))
    if err != nil {
        return nil, err
    }
    return ticket, nil
}

// Network call - requires context
func (s *TicketService) SyncWithRemote(ctx context.Context, ticketID string) error {
    // Can timeout/cancel network call
    return s.remoteClient.Sync(ctx, ticketID)
}

// Pure computation - no context needed
func (t *Ticket) CalculatePriority() Priority {
    // No I/O, no context needed
    return calculatePriority(t.Urgency, t.Impact)
}
```

**WRONG**:
```go
// ✗ WRONG: I/O operation without context
func (s *TicketService) Create(input *CreateTicketInput) (*Ticket, error) {
    // ✗ Cannot propagate cancellation
    ticket, err := s.repo.Save(context.Background(), newTicket(input))
    return ticket, err
}

// ✗ WRONG: Simple getter with context (unnecessary)
func (t *Ticket) GetTitle(ctx context.Context) string {
    return t.Title  // ✗ No I/O, context not needed
}
```

**Why**: Context enables cancellation, deadlines, and request-scoped values for I/O operations.

---

#### RULE-METHOD-007: Return errors as last return value

**Enforcement**: When method returns error, it's always the last return value

**CORRECT**:
```go
// Error as last return value
func (s *TicketService) Create(ctx context.Context, input *CreateTicketInput) (*Ticket, error) {
    // ...
    return ticket, nil
}

// Multiple return values, error last
func (s *TicketService) GetWithComments(ctx context.Context, id string) (*Ticket, []*Comment, error) {
    // ...
    return ticket, comments, nil
}

// Named return values, error last
func (s *TicketService) Process(ctx context.Context, id string) (result *Result, err error) {
    // ...
    return result, nil
}
```

**WRONG**:
```go
// ✗ WRONG: Error not last
func (s *TicketService) Create(ctx context.Context, input *CreateTicketInput) (error, *Ticket) {
    // ...
    return nil, ticket
}

// ✗ WRONG: Error in middle
func (s *TicketService) GetWithComments(ctx context.Context, id string) (*Ticket, error, []*Comment) {
    // ...
    return ticket, nil, comments
}
```

**Why**: Error-last is Go convention, enables consistent error handling pattern.

---

### Section 3: Constructor Method Rules

#### RULE-METHOD-008: Use New prefix for constructors

**Enforcement**: Constructor functions named NewTypeName or NewTypeName with options

**CORRECT**:
```go
// Simple constructor
func NewTicketService(repo Repository, publisher EventPublisher) *TicketService {
    return &TicketService{
        repo:      repo,
        publisher: publisher,
    }
}

// Constructor with validation
func NewTicket(id, title, description string) (*Ticket, error) {
    if title == "" {
        return nil, errors.New("title is required")
    }

    return &Ticket{
        ID:          id,
        Title:       title,
        Description: description,
        Status:      StatusOpen,
        CreatedAt:   time.Now().UTC(),
    }, nil
}

// Constructor with options
func NewClient(baseURL string, opts ...ClientOption) *Client {
    c := &Client{
        baseURL: baseURL,
        timeout: 30 * time.Second,  // Default
    }

    for _, opt := range opts {
        opt(c)
    }

    return c
}
```

**WRONG**:
```go
// ✗ WRONG: No "New" prefix
func CreateTicketService(repo Repository) *TicketService {
    return &TicketService{repo: repo}
}

// ✗ WRONG: Not returning pointer (except for small value types)
func NewTicket(id string) Ticket {
    return Ticket{ID: id}
}

// ✗ WRONG: Constructor that doesn't return the type
func InitializeService(repo Repository) error {
    service = &TicketService{repo: repo}
    return nil
}
```

**Why**: "New" prefix is Go convention for constructors, clear intent, consistent pattern.

---

### Section 4: Interface Implementation Rules

#### RULE-METHOD-009: Methods implementing interfaces MUST match signature exactly

**Enforcement**: Method signature must exactly match interface definition

**CORRECT**:
```go
// Interface definition
type TicketRepository interface {
    Save(ctx context.Context, ticket *Ticket) error
    FindByID(ctx context.Context, id string) (*Ticket, error)
    Delete(ctx context.Context, id string) error
}

// Implementation
type ticketRepository struct {
    db *sql.DB
}

// Exact signature match
func (r *ticketRepository) Save(ctx context.Context, ticket *Ticket) error {
    // Implementation
    return nil
}

// Exact signature match
func (r *ticketRepository) FindByID(ctx context.Context, id string) (*Ticket, error) {
    // Implementation
    return nil, nil
}

// Exact signature match
func (r *ticketRepository) Delete(ctx context.Context, id string) error {
    // Implementation
    return nil
}

// Compile-time interface check
var _ TicketRepository = (*ticketRepository)(nil)
```

**WRONG**:
```go
// Interface
type TicketRepository interface {
    Save(ctx context.Context, ticket *Ticket) error
}

// ✗ WRONG: Different parameter name (still works but inconsistent)
func (r *ticketRepository) Save(ctx context.Context, t *Ticket) error {
    return nil
}

// ✗ WRONG: Missing context parameter
func (r *ticketRepository) Save(ticket *Ticket) error {
    return nil
}

// ✗ WRONG: Different return type
func (r *ticketRepository) Save(ctx context.Context, ticket *Ticket) (bool, error) {
    return true, nil
}
```

**Why**: Interface implementation requires exact signature match. Use compile-time checks.

---

#### RULE-METHOD-010: Add compile-time interface checks

**Enforcement**: Add var _ Interface = (*Implementation)(nil) after type definition

**CORRECT**:
```go
type ticketRepository struct {
    db *sql.DB
}

// Compile-time check that ticketRepository implements TicketRepository
var _ TicketRepository = (*ticketRepository)(nil)

// If interface not implemented, compile error:
// cannot use (*ticketRepository)(nil) (type *ticketRepository) as type TicketRepository

func (r *ticketRepository) Save(ctx context.Context, ticket *Ticket) error {
    // Implementation
    return nil
}

// Multiple interface implementations
type ticketService struct {
    repo Repository
}

var _ TicketCreator = (*ticketService)(nil)
var _ TicketUpdater = (*ticketService)(nil)
var _ TicketDeleter = (*ticketService)(nil)
```

**WRONG**:
```go
type ticketRepository struct {
    db *sql.DB
}

// ✗ WRONG: No compile-time check
// Error only discovered when interface is used

func (r *ticketRepository) Save(ticket *Ticket) error {  // Missing ctx
    return nil
}
```

**Why**: Compile-time checks catch interface implementation errors immediately.

---

### Section 5: Specialized Method Rules

#### RULE-METHOD-011: Implement String() for debugging

**Enforcement**: Types benefit from String() method for debugging and logging

**CORRECT**:
```go
type Ticket struct {
    ID          string
    Title       string
    Status      TicketStatus
    Priority    Priority
    CreatedAt   time.Time
}

// String implements fmt.Stringer
func (t *Ticket) String() string {
    return fmt.Sprintf("Ticket{ID:%s, Title:%q, Status:%s, Priority:%s}",
        t.ID, t.Title, t.Status, t.Priority)
}

type TicketStatus int

const (
    StatusOpen TicketStatus = iota
    StatusInProgress
    StatusClosed
)

// String for enum types
func (s TicketStatus) String() string {
    switch s {
    case StatusOpen:
        return "open"
    case StatusInProgress:
        return "in_progress"
    case StatusClosed:
        return "closed"
    default:
        return fmt.Sprintf("TicketStatus(%d)", s)
    }
}

// Usage in logging
slog.Info("Processing ticket", "ticket", ticket)  // Uses String()
```

**Why**: String() enables readable debugging, logging, and fmt.Print* output.

---

#### RULE-METHOD-012: Implement MarshalJSON/UnmarshalJSON for custom serialization

**Enforcement**: Custom JSON serialization when default not suitable

**CORRECT**:
```go
type Ticket struct {
    ID        string
    CreatedAt time.Time
    ClosedAt  *time.Time  // nil if not closed
}

// MarshalJSON for custom JSON format
func (t *Ticket) MarshalJSON() ([]byte, error) {
    type Alias Ticket  // Prevent recursion

    return json.Marshal(&struct {
        *Alias
        CreatedAt string  `json:"created_at"`
        ClosedAt  *string `json:"closed_at,omitempty"`
    }{
        Alias:     (*Alias)(t),
        CreatedAt: t.CreatedAt.Format(time.RFC3339),
        ClosedAt:  formatTimePtr(t.ClosedAt),
    })
}

// UnmarshalJSON for custom JSON parsing
func (t *Ticket) UnmarshalJSON(data []byte) error {
    type Alias Ticket

    aux := &struct {
        *Alias
        CreatedAt string  `json:"created_at"`
        ClosedAt  *string `json:"closed_at"`
    }{
        Alias: (*Alias)(t),
    }

    if err := json.Unmarshal(data, aux); err != nil {
        return err
    }

    var err error
    t.CreatedAt, err = time.Parse(time.RFC3339, aux.CreatedAt)
    if err != nil {
        return fmt.Errorf("parsing created_at: %w", err)
    }

    if aux.ClosedAt != nil {
        closedAt, err := time.Parse(time.RFC3339, *aux.ClosedAt)
        if err != nil {
            return fmt.Errorf("parsing closed_at: %w", err)
        }
        t.ClosedAt = &closedAt
    }

    return nil
}
```

**Why**: Custom JSON methods enable control over serialization format, validation, transformation.

---

### Section 6: Testing Rules for Methods

#### RULE-METHOD-013: Test methods with table-driven tests

**Enforcement**: Test each method with multiple scenarios

**CORRECT**:
```go
func TestTicket_Close(t *testing.T) {
    tests := []struct {
        name          string
        initialStatus TicketStatus
        expectedStatus TicketStatus
        expectError   bool
    }{
        {
            name:          "close open ticket",
            initialStatus: StatusOpen,
            expectedStatus: StatusClosed,
            expectError:   false,
        },
        {
            name:          "close in-progress ticket",
            initialStatus: StatusInProgress,
            expectedStatus: StatusClosed,
            expectError:   false,
        },
        {
            name:          "close already closed ticket",
            initialStatus: StatusClosed,
            expectedStatus: StatusClosed,
            expectError:   true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            ticket := &Ticket{
                ID:     "test-123",
                Status: tt.initialStatus,
            }

            err := ticket.Close()

            if tt.expectError {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
                assert.Equal(t, tt.expectedStatus, ticket.Status)
            }
        })
    }
}
```

**Why**: Table-driven tests ensure comprehensive coverage of method behavior.

---

#### RULE-METHOD-014: Mock dependencies for service methods

**Enforcement**: Test service methods with mocked dependencies

**CORRECT**:
```go
func TestTicketService_Create(t *testing.T) {
    tests := []struct {
        name        string
        input       *CreateTicketInput
        mockSetup   func(*mocks.Repository, *mocks.EventPublisher)
        expectError bool
    }{
        {
            name: "success",
            input: &CreateTicketInput{
                Title:       "Test",
                Description: "Test desc",
            },
            mockSetup: func(repo *mocks.Repository, pub *mocks.EventPublisher) {
                repo.On("Save", mock.Anything, mock.Anything).Return(nil)
                pub.On("PublishCreated", mock.Anything, mock.Anything).Return(nil)
            },
            expectError: false,
        },
        {
            name: "repository error",
            input: &CreateTicketInput{
                Title:       "Test",
                Description: "Test desc",
            },
            mockSetup: func(repo *mocks.Repository, pub *mocks.EventPublisher) {
                repo.On("Save", mock.Anything, mock.Anything).
                    Return(errors.New("db error"))
            },
            expectError: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            mockRepo := new(mocks.Repository)
            mockPub := new(mocks.EventPublisher)
            tt.mockSetup(mockRepo, mockPub)

            service := NewTicketService(mockRepo, mockPub)

            ticket, err := service.Create(context.Background(), tt.input)

            if tt.expectError {
                assert.Error(t, err)
                assert.Nil(t, ticket)
            } else {
                assert.NoError(t, err)
                assert.NotNil(t, ticket)
            }

            mockRepo.AssertExpectations(t)
            mockPub.AssertExpectations(t)
        })
    }
}
```

**Why**: Mocking isolates unit under test, enables testing error paths, improves speed.

---

## Enforcement Checklist for /gen-method

Before returning generated method code, verify:

- [ ] **METHOD-001**: Pointer receivers for modification
- [ ] **METHOD-002**: Value receivers for read-only (small types)
- [ ] **METHOD-003**: Receiver name consistent and short (1-2 letters)
- [ ] **METHOD-004**: Pointer/value receiver consistent across type
- [ ] **METHOD-005**: Methods have single responsibility
- [ ] **METHOD-006**: Methods with I/O accept context
- [ ] **METHOD-007**: Error returned as last value
- [ ] **METHOD-008**: Constructors use "New" prefix
- [ ] **METHOD-009**: Interface implementations match signature exactly
- [ ] **METHOD-010**: Compile-time interface checks added
- [ ] **METHOD-011**: String() implemented for debugging
- [ ] **METHOD-012**: Custom JSON methods if needed
- [ ] **METHOD-013**: Table-driven tests written
- [ ] **METHOD-014**: Dependencies mocked in tests

## Validation Commands

Run these commands before returning generated method code:

```bash
# Verify code compiles
go build ./...

# Run tests
go test -v ./...

# Check test coverage
go test -cover ./...

# Verify formatting
gofmt -l .

# Run linter
golangci-lint run ./...

# Check for race conditions
go test -race ./...
```

---

**Summary**: /gen-method MUST create idiomatic Go methods with proper receiver types, consistent naming, single responsibility, context propagation, interface compliance, and comprehensive tests.
