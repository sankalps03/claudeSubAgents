# UC-001 Implementation Tasks: User Registration & Onboarding

**Granularity**: Code-Block Level
**Total Tasks**: 98 tasks
**Approach**: TDD (Tests → Implementation → Refactoring)
**Generated**: 2025-10-07

---

## Task Summary

| Category | Task Count | Effort Estimate |
|----------|------------|-----------------|
| Database Schema & Migrations | 8 tasks | 3 hours |
| Contract Tests (TDD - Fail First) | 12 tasks | 4 hours |
| Repository Interface & Code Blocks | 38 tasks | 14 hours |
| Service Code Blocks | 22 tasks | 9 hours |
| HTTP Handlers Code Blocks | 10 tasks | 4 hours |
| Integration Tests | 8 tasks | 4 hours |
| **Total** | **98 tasks** | **38 hours** |

---

## Category 1: Database Schema & Migrations

### TASK-UC001-001: Create migration file structure

**Type**: setup
**Component**: Database Migrations
**Gen Agent**: /gen-structure

**Description**: Create up/down migration files for users and audit_logs tables

**Acceptance Criteria**:
- [ ] File created: `migrations/001_create_users_table.up.sql`
- [ ] File created: `migrations/001_create_users_table.down.sql`
- [ ] Migration version 001 in correct format
- [ ] Files follow PostgreSQL syntax

**Dependencies**: None
**Effort**: 15 minutes
**Parallel**: [P]

---

### TASK-UC001-002: Define User entity struct

**Type**: code-block
**Component**: Domain Model
**Gen Agent**: /gen-go-code --type=entity

**Description**: Create User domain entity with all fields and validation tags

**Code Specification**:
```go
type User struct {
    UserID            uuid.UUID              `db:"user_id" json:"user_id"`
    TenantID          uuid.UUID              `db:"tenant_id" json:"tenant_id" validate:"required"`
    Email             string                 `db:"email" json:"email" validate:"required,email,max=255"`
    DisplayName       string                 `db:"display_name" json:"display_name" validate:"required,min=2,max=255"`
    Status            UserStatus             `db:"status" json:"status"`
    UserType          UserType               `db:"user_type" json:"user_type"`
    AuthMethod        *AuthMethod            `db:"auth_method" json:"auth_method,omitempty"`
    ProfileAttributes map[string]interface{} `db:"profile_attributes" json:"profile_attributes,omitempty"`
    CreatedAt         time.Time              `db:"created_at" json:"created_at"`
    UpdatedAt         time.Time              `db:"updated_at" json:"updated_at"`
    DeactivatedAt     *time.Time             `db:"deactivated_at" json:"deactivated_at,omitempty"`
}

type UserStatus string
const (
    UserStatusInactive  UserStatus = "inactive"
    UserStatusActive    UserStatus = "active"
    UserStatusSuspended UserStatus = "suspended"
)

type UserType string
const (
    UserTypeHuman          UserType = "human"
    UserTypeServiceAccount UserType = "service_account"
)
```

**Acceptance Criteria**:
- [ ] All 11 fields defined with correct types
- [ ] JSON and DB tags present
- [ ] Validation tags for required fields
- [ ] Enums defined for Status, UserType, AuthMethod
- [ ] Lifecycle states documented in comments

**Dependencies**: TASK-UC001-001
**Effort**: 30 minutes
**Parallel**: [P]

---

### TASK-UC001-003: Define value objects (CreateUserInput, UpdateUserInput)

**Type**: code-block
**Component**: Domain Model
**Gen Agent**: /gen-go-code --type=value-object

**Description**: Create input/output value objects for user operations

**Code Specification**:
```go
type CreateUserInput struct {
    TenantID          uuid.UUID              `json:"tenant_id" validate:"required,uuid"`
    Email             string                 `json:"email" validate:"required,email,max=255"`
    DisplayName       string                 `json:"display_name" validate:"required,min=2,max=255"`
    UserType          UserType               `json:"user_type" validate:"omitempty,oneof=human service_account"`
    AuthMethod        AuthMethod             `json:"auth_method" validate:"omitempty"`
    ProfileAttributes map[string]interface{} `json:"profile_attributes"`
    RoleIDs           []uuid.UUID            `json:"role_ids" validate:"omitempty,dive,uuid"`
}

type UpdateUserInput struct {
    DisplayName       *string                `json:"display_name,omitempty" validate:"omitempty,min=2,max=255"`
    ProfileAttributes map[string]interface{} `json:"profile_attributes,omitempty"`
}

type BulkUserInput struct {
    Operation string            `json:"operation" validate:"required,oneof=create update deactivate"`
    DryRun    bool              `json:"dry_run"`
    Users     []CreateUserInput `json:"users" validate:"required,min=1,max=10000,dive"`
}
```

**Acceptance Criteria**:
- [ ] CreateUserInput with all fields and validation
- [ ] UpdateUserInput for partial updates
- [ ] BulkUserInput with operation enum and dry_run flag
- [ ] Validation tags match business rules

**Dependencies**: TASK-UC001-002
**Effort**: 30 minutes
**Parallel**: No

---

### TASK-UC001-004: Write users table migration (up.sql)

**Type**: code-block
**Component**: Database Migration
**Gen Agent**: /gen-migration --type=create-table

**Description**: SQL to create users table with constraints, indexes, and RLS

**Code Specification**:
See UC-001/data-model.md lines 50-100 for complete SQL

**Acceptance Criteria**:
- [ ] CREATE TABLE users with all 11 columns
- [ ] PRIMARY KEY on user_id
- [ ] UNIQUE constraint (tenant_id, email)
- [ ] 4 indexes created (tenant_id, email, status, created_at)
- [ ] RLS enabled with tenant isolation policy
- [ ] Trigger for updated_at auto-update

**Dependencies**: TASK-UC001-002
**Effort**: 45 minutes
**Parallel**: No

---

### TASK-UC001-005: Write audit_logs table migration (up.sql)

**Type**: code-block
**Component**: Database Migration

**Description**: SQL to create append-only audit_logs table with immutability triggers

**Acceptance Criteria**:
- [ ] CREATE TABLE audit_logs with signature field
- [ ] 5 indexes for compliance queries
- [ ] Prevent UPDATE/DELETE triggers
- [ ] HMAC signature validation function

**Dependencies**: TASK-UC001-004
**Effort**: 45 minutes
**Parallel**: No

---

### TASK-UC001-006: Write down migration (rollback)

**Type**: code-block
**Component**: Database Migration

**Description**: SQL to drop all objects in reverse order

**Acceptance Criteria**:
- [ ] DROP triggers
- [ ] DROP functions
- [ ] DROP tables (audit_logs, users)
- [ ] Clean rollback with IF EXISTS

**Dependencies**: TASK-UC001-005
**Effort**: 15 minutes
**Parallel**: No

---

### TASK-UC001-007: Create AuditLogEntry entity

**Type**: code-block
**Component**: Domain Model

**Description**: Define AuditLogEntry entity for immutable audit trail

**Code Specification**:
```go
type AuditLogEntry struct {
    LogID            uuid.UUID              `db:"log_id" json:"log_id"`
    TenantID         uuid.UUID              `db:"tenant_id" json:"tenant_id"`
    Timestamp        time.Time              `db:"timestamp" json:"timestamp"`
    ActorUserID      *uuid.UUID             `db:"actor_user_id" json:"actor_user_id,omitempty"`
    Action           string                 `db:"action" json:"action"`
    ResourceType     string                 `db:"resource_type" json:"resource_type"`
    ResourceID       *uuid.UUID             `db:"resource_id" json:"resource_id,omitempty"`
    ResourceSnapshot map[string]interface{} `db:"resource_snapshot" json:"resource_snapshot,omitempty"`
    Signature        string                 `db:"signature" json:"signature"`
    Metadata         map[string]interface{} `db:"metadata" json:"metadata,omitempty"`
}
```

**Dependencies**: TASK-UC001-002
**Effort**: 20 minutes
**Parallel**: [P]

---

### TASK-UC001-008: Define Filters and BulkResult structs

**Type**: code-block
**Component**: Domain Model

**Description**: Create query filter and bulk operation result types

**Code Specification**: See UC-001/data-model.md lines 268-290

**Dependencies**: TASK-UC001-002
**Effort**: 15 minutes
**Parallel**: [P]

---

## Category 2: Contract Tests (TDD - Write First, Fail Initially)

### TASK-UC001-010: Contract test - POST /v1/users request schema

**Type**: test-contract
**Component**: CreateUserHandler
**Gen Agent**: /gen-test --type=contract

**Description**: Validate POST /v1/users request body matches OpenAPI schema

**Test Specification**:
```go
func TestCreateUserContract_RequestSchema(t *testing.T) {
    // Load OpenAPI spec
    spec := loadOpenAPISpec("UC-001/api-contracts.yaml")

    // Valid request
    validReq := CreateUserRequest{
        TenantID: uuid.New(),
        Email: "test@example.com",
        DisplayName: "Test User",
    }
    assert.True(t, validateAgainstSchema(spec, "CreateUserRequest", validReq))

    // Invalid: missing email
    invalidReq := CreateUserRequest{TenantID: uuid.New()}
    assert.False(t, validateAgainstSchema(spec, "CreateUserRequest", invalidReq))

    // Invalid: email too long (>255 chars)
    longEmailReq := CreateUserRequest{Email: strings.Repeat("a", 256) + "@example.com"}
    assert.False(t, validateAgainstSchema(spec, "CreateUserRequest", longEmailReq))
}
```

**Acceptance Criteria**:
- [ ] Test validates required fields (tenant_id, email, display_name)
- [ ] Test validates email format
- [ ] Test validates max lengths
- [ ] Test FAILS initially (no handler implementation yet)
- [ ] Uses api-contracts.yaml as source of truth

**Dependencies**: TASK-UC001-003
**Effort**: 45 minutes
**Parallel**: [P]

---

### TASK-UC001-011: Contract test - POST /v1/users 201 response schema

**Type**: test-contract
**Component**: CreateUserHandler

**Description**: Validate successful user creation returns correct 201 response

**Test Specification**:
```go
func TestCreateUserContract_201Response(t *testing.T) {
    spec := loadOpenAPISpec("UC-001/api-contracts.yaml")

    response := UserResponse{
        UserID: uuid.New(),
        TenantID: uuid.New(),
        Email: "test@example.com",
        DisplayName: "Test User",
        Status: "inactive",
        CreatedAt: time.Now(),
    }

    assert.True(t, validateAgainstSchema(spec, "UserResponse", response))

    // Must include user_id
    assert.NotEmpty(t, response.UserID)

    // Status should be 'inactive' for new user
    assert.Equal(t, "inactive", response.Status)
}
```

**Acceptance Criteria**:
- [ ] Test validates response includes user_id, email, created_at
- [ ] Test validates status is 'inactive' for new users
- [ ] Test FAILS initially (TDD)

**Dependencies**: TASK-UC001-010
**Effort**: 30 minutes
**Parallel**: [P]

---

### TASK-UC001-012: Contract test - POST /v1/users 409 Conflict

**Type**: test-contract
**Component**: CreateUserHandler

**Description**: Validate duplicate email returns 409 with correct error response

**Test Specification**:
```go
func TestCreateUserContract_409DuplicateEmail(t *testing.T) {
    spec := loadOpenAPISpec("UC-001/api-contracts.yaml")

    errorResponse := ErrorResponse{
        Error: "email_already_exists",
        Message: "A user with email test@example.com already exists in this tenant",
        StatusCode: 409,
    }

    assert.True(t, validateAgainstSchema(spec, "ErrorResponse", errorResponse))
    assert.Equal(t, 409, errorResponse.StatusCode)
}
```

**Acceptance Criteria**:
- [ ] Test validates 409 status code
- [ ] Test validates error response schema
- [ ] Test expects specific error code: "email_already_exists"

**Dependencies**: TASK-UC001-010
**Effort**: 30 minutes
**Parallel**: [P]

---

### TASK-UC001-013: Contract test - POST /v1/users 400 validation errors

**Type**: test-contract

**Description**: Validate malformed requests return 400 with validation errors

**Dependencies**: TASK-UC001-010
**Effort**: 30 minutes
**Parallel**: [P]

---

### TASK-UC001-014: Contract test - POST /v1/users/bulk request schema

**Type**: test-contract

**Description**: Validate bulk operation request schema

**Dependencies**: TASK-UC001-010
**Effort**: 45 minutes
**Parallel**: [P]

---

### TASK-UC001-015: Contract test - POST /v1/users/bulk 200 response with results

**Type**: test-contract

**Description**: Validate bulk operation returns success/failure counts

**Dependencies**: TASK-UC001-014
**Effort**: 30 minutes
**Parallel**: No

---

### TASK-UC001-016: Contract test - GET /v1/users response schema

**Type**: test-contract

**Description**: Validate list users returns paginated response

**Dependencies**: TASK-UC001-010
**Effort**: 30 minutes
**Parallel**: [P]

---

### TASK-UC001-017: Contract test - GET /v1/users/{user_id} response

**Type**: test-contract

**Description**: Validate get user by ID response schema

**Dependencies**: TASK-UC001-010
**Effort**: 20 minutes
**Parallel**: [P]

---

### TASK-UC001-018: Contract test - PATCH /v1/users/{user_id} schemas

**Type**: test-contract

**Description**: Validate update user request/response schemas

**Dependencies**: TASK-UC001-010
**Effort**: 30 minutes
**Parallel**: [P]

---

### TASK-UC001-019: Contract test - DELETE /v1/users/{user_id} response

**Type**: test-contract

**Description**: Validate deactivate user returns 204 No Content

**Dependencies**: TASK-UC001-010
**Effort**: 15 minutes
**Parallel**: [P]

---

## Category 3: Repository Code Blocks

### TASK-UC001-020: Define UserRepository interface

**Type**: code-block
**Component**: UserRepository
**Gen Agent**: /gen-go-code --type=interface

**Description**: Create repository interface with 9 method signatures

**Code Specification**: See UC-001/data-model.md lines 208-266

**Acceptance Criteria**:
- [ ] Interface with 9 methods defined
- [ ] Method signatures match specifications
- [ ] Comments include performance targets
- [ ] Error return types documented

**Dependencies**: TASK-UC001-002
**Effort**: 30 minutes
**Parallel**: No

---

### TASK-UC001-021: UserRepository.Create - Email normalization code block

**Type**: code-block
**Method**: UserRepository.Create
**Component**: UserRepository

**Description**: Normalize email to lowercase before persistence

**Code Specification**:
- **Input**: user.Email (may have mixed case)
- **Output**: user.Email (lowercase)
- **Logic**: `user.Email = strings.ToLower(user.Email)`

**Implementation Hint**:
```go
func (r *PostgresUserRepository) Create(ctx context.Context, user *User) error {
    // Email normalization - ensure case-insensitive uniqueness
    user.Email = strings.ToLower(user.Email)

    // ... rest of Create implementation
}
```

**Acceptance Criteria**:
- [ ] Email converted to lowercase
- [ ] Works with Unicode characters
- [ ] Applied before uniqueness check

**Dependencies**: TASK-UC001-020
**Unit Tests**:
- TestUserRepository_Create_EmailNormalization_MixedCase
- TestUserRepository_Create_EmailNormalization_AllCaps

**Effort**: 15 minutes
**Parallel**: No

---

### TASK-UC001-022: UserRepository.Create - UUID generation code block

**Type**: code-block
**Method**: UserRepository.Create
**Component**: UserRepository

**Description**: Generate UUID v4 for user_id if not provided

**Code Specification**:
- **Input**: user.UserID (may be nil/empty)
- **Output**: user.UserID (valid UUID v4)
- **Logic**:
  ```
  if user.UserID == uuid.Nil {
      user.UserID = uuid.New()
  }
  ```

**Acceptance Criteria**:
- [ ] UUID generated if user_id is nil
- [ ] Existing UUID preserved if provided
- [ ] Uses crypto/rand for randomness

**Dependencies**: TASK-UC001-021
**Effort**: 15 minutes
**Parallel**: No

---

### TASK-UC001-023: UserRepository.Create - Timestamp generation code block

**Type**: code-block
**Method**: UserRepository.Create

**Description**: Set created_at and updated_at timestamps

**Code Specification**:
```go
now := time.Now()
user.CreatedAt = now
user.UpdatedAt = now
```

**Acceptance Criteria**:
- [ ] created_at set to current time
- [ ] updated_at set to current time
- [ ] Timestamps in UTC

**Dependencies**: TASK-UC001-022
**Effort**: 10 minutes
**Parallel**: No

---

### TASK-UC001-024: UserRepository.Create - SQL INSERT statement code block

**Type**: code-block
**Method**: UserRepository.Create

**Description**: Execute INSERT query with ON CONFLICT handling

**Code Specification**:
```sql
INSERT INTO users (
    user_id, tenant_id, email, display_name, status,
    user_type, auth_method, profile_attributes,
    created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
)
ON CONFLICT (tenant_id, email) DO NOTHING
RETURNING user_id;
```

**Implementation Hint**:
```go
query := `INSERT INTO users (...) VALUES (...) ON CONFLICT (tenant_id, email) DO NOTHING RETURNING user_id`

var returnedID uuid.UUID
err := r.db.QueryRow(ctx, query,
    user.UserID, user.TenantID, user.Email, user.DisplayName,
    user.Status, user.UserType, user.AuthMethod, user.ProfileAttributes,
    user.CreatedAt, user.UpdatedAt,
).Scan(&returnedID)

if err == pgx.ErrNoRows {
    return ErrEmailExists
}
```

**Acceptance Criteria**:
- [ ] INSERT with all required fields
- [ ] ON CONFLICT returns DO NOTHING
- [ ] RETURNING clause for user_id verification
- [ ] pgx.ErrNoRows mapped to ErrEmailExists (409)

**Dependencies**: TASK-UC001-023
**Effort**: 1 hour
**Parallel**: No

---

### TASK-UC001-025: UserRepository.Create - RLS context setting code block

**Type**: code-block
**Method**: UserRepository.Create

**Description**: Set RLS session variable for tenant isolation

**Code Specification**:
```go
// Set RLS context before INSERT
_, err := r.db.Exec(ctx, "SET LOCAL app.tenant_id = $1", user.TenantID)
if err != nil {
    return fmt.Errorf("failed to set RLS context: %w", err)
}
```

**Acceptance Criteria**:
- [ ] RLS variable set before INSERT
- [ ] Uses SET LOCAL (transaction-scoped)
- [ ] Tenant ID from user entity
- [ ] Error handling for failed context set

**Dependencies**: TASK-UC001-023
**Effort**: 20 minutes
**Parallel**: No

---

### TASK-UC001-026: UserRepository.Create - Error mapping code block

**Type**: code-block
**Method**: UserRepository.Create

**Description**: Map database errors to application errors

**Code Specification**:
```go
if err != nil {
    if err == pgx.ErrNoRows {
        return ErrEmailExists // 409 Conflict
    }

    var pgErr *pgconn.PgError
    if errors.As(err, &pgErr) {
        if pgErr.Code == "23505" { // unique_violation
            return ErrEmailExists
        }
        if pgErr.Code == "23503" { // foreign_key_violation
            return ErrTenantNotFound
        }
    }

    return fmt.Errorf("database error: %w", err) // 500
}
```

**Acceptance Criteria**:
- [ ] pgx.ErrNoRows → ErrEmailExists (409)
- [ ] 23505 unique_violation → ErrEmailExists (409)
- [ ] 23503 foreign_key → ErrTenantNotFound (404)
- [ ] Other errors → generic database error (500)

**Dependencies**: TASK-UC001-024
**Effort**: 30 minutes
**Parallel**: No

---

### TASK-UC001-027: UserRepository.FindByEmail - Method implementation

**Type**: code-block
**Method**: UserRepository.FindByEmail

**Description**: Query user by email with case-insensitive comparison

**Code Specification**:
```sql
SELECT * FROM users
WHERE LOWER(email) = LOWER($1) AND tenant_id = $2
LIMIT 1;
```

**Implementation Hint**:
```go
func (r *PostgresUserRepository) FindByEmail(ctx context.Context, email string, tenantID uuid.UUID) (*User, error) {
    email = strings.ToLower(email)

    query := `SELECT user_id, tenant_id, email, display_name, status, user_type,
              auth_method, profile_attributes, created_at, updated_at, deactivated_at
              FROM users WHERE LOWER(email) = $1 AND tenant_id = $2`

    var user User
    err := r.db.QueryRow(ctx, query, email, tenantID).Scan(
        &user.UserID, &user.TenantID, &user.Email, &user.DisplayName,
        &user.Status, &user.UserType, &user.AuthMethod, &user.ProfileAttributes,
        &user.CreatedAt, &user.UpdatedAt, &user.DeactivatedAt,
    )

    if err == pgx.ErrNoRows {
        return nil, ErrNotFound
    }

    return &user, err
}
```

**Acceptance Criteria**:
- [ ] Case-insensitive email search (LOWER)
- [ ] Tenant isolation enforced
- [ ] Returns ErrNotFound if no match
- [ ] Uses idx_users_email index (<10ms P95)

**Dependencies**: TASK-UC001-020
**Effort**: 45 minutes
**Parallel**: No

---

### TASK-UC001-028: UserRepository.FindByID - Method implementation

**Type**: code-block
**Method**: UserRepository.FindByID

**Description**: Query user by primary key

**Dependencies**: TASK-UC001-020
**Effort**: 30 minutes
**Parallel**: No

---

### TASK-UC001-029: UserRepository.FindByTenantID - Method implementation

**Type**: code-block
**Method**: UserRepository.FindByTenantID

**Description**: List users with pagination and filtering

**Dependencies**: TASK-UC001-020
**Effort**: 1 hour
**Parallel**: No

---

### TASK-UC001-030: UserRepository.Update - Method implementation

**Type**: code-block
**Method**: UserRepository.Update

**Description**: Update user with partial update support

**Dependencies**: TASK-UC001-020
**Effort**: 1 hour
**Parallel**: No

---

### TASK-UC001-031: UserRepository.Deactivate - Method implementation

**Type**: code-block
**Method**: UserRepository.Deactivate

**Description**: Soft delete by setting status=suspended

**Code Specification**:
```sql
UPDATE users
SET status = 'suspended', deactivated_at = NOW()
WHERE user_id = $1 AND tenant_id = $2
RETURNING user_id;
```

**Dependencies**: TASK-UC001-020
**Effort**: 30 minutes
**Parallel**: No

---

### TASK-UC001-032: UserRepository.BulkCreate - Method skeleton

**Type**: code-block
**Method**: UserRepository.BulkCreate

**Description**: Setup transaction and batch processing logic

**Dependencies**: TASK-UC001-020
**Effort**: 1.5 hours
**Parallel**: No

---

### TASK-UC001-033: UserRepository.Exists - Method implementation

**Type**: code-block
**Method**: UserRepository.Exists

**Description**: Fast EXISTS check for email

**Code Specification**:
```sql
SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email) = LOWER($1) AND tenant_id = $2);
```

**Dependencies**: TASK-UC001-020
**Effort**: 20 minutes
**Parallel**: No

---

### TASK-UC001-034: UserRepository.Count - Method implementation

**Type**: code-block
**Method**: UserRepository.Count

**Description**: Count users for pagination metadata

**Dependencies**: TASK-UC001-020
**Effort**: 30 minutes
**Parallel**: No

---

### TASK-UC001-035: Define AuditRepository interface

**Type**: code-block
**Component**: AuditRepository

**Description**: Create audit repository interface

**Dependencies**: TASK-UC001-007
**Effort**: 20 minutes
**Parallel**: [P]

---

### TASK-UC001-036: AuditRepository.Create - HMAC signature generation

**Type**: code-block
**Method**: AuditRepository.Create

**Description**: Generate cryptographic signature for audit entry

**Code Specification**:
```go
// Generate HMAC-SHA256 signature
mac := hmac.New(sha256.New, r.signingKey)
data := fmt.Sprintf("%s:%s:%s:%v",
    entry.Action, entry.ResourceType, entry.ResourceID, entry.Timestamp)
mac.Write([]byte(data))
entry.Signature = hex.EncodeToString(mac.Sum(nil))
```

**Dependencies**: TASK-UC001-035
**Effort**: 45 minutes
**Parallel**: No

---

### TASK-UC001-037: AuditRepository.Create - INSERT audit log

**Type**: code-block
**Method**: AuditRepository.Create

**Description**: Insert append-only audit log entry

**Dependencies**: TASK-UC001-036
**Effort**: 30 minutes
**Parallel**: No

---

### TASK-UC001-038: AuditRepository.FindByFilters - Query implementation

**Type**: code-block
**Method**: AuditRepository.FindByFilters

**Description**: Query audit logs with filters

**Dependencies**: TASK-UC001-035
**Effort**: 1 hour
**Parallel**: No

---

## Category 4: Service Code Blocks

### TASK-UC001-040: Define UserService interface

**Type**: code-block
**Component**: UserService

**Description**: Create service interface with business logic methods

**Code Specification**:
```go
type UserService interface {
    CreateUser(ctx context.Context, input CreateUserInput) (*User, error)
    UpdateUser(ctx context.Context, userID uuid.UUID, input UpdateUserInput) (*User, error)
    DeactivateUser(ctx context.Context, userID, tenantID uuid.UUID) error
    BulkCreateUsers(ctx context.Context, users []CreateUserInput, dryRun bool) (*BulkResult, error)
    ValidateUserInput(input CreateUserInput) error
}
```

**Dependencies**: TASK-UC001-003
**Effort**: 20 minutes
**Parallel**: No

---

### TASK-UC001-041: UserService.CreateUser - Extract tenant from context

**Type**: code-block
**Method**: UserService.CreateUser

**Description**: Extract tenant_id from request context (set by middleware)

**Code Specification**:
```go
tenantID, ok := ctx.Value("tenant_id").(uuid.UUID)
if !ok || tenantID == uuid.Nil {
    return nil, ErrMissingTenantContext // 400 Bad Request
}
```

**Dependencies**: TASK-UC001-040
**Effort**: 15 minutes
**Parallel**: No

---

### TASK-UC001-042: UserService.CreateUser - Validate user input

**Type**: code-block
**Method**: UserService.CreateUser

**Description**: Call validation function and return errors

**Code Specification**:
```go
if err := s.ValidateUserInput(input); err != nil {
    return nil, err // 400 Bad Request with validation details
}
```

**Dependencies**: TASK-UC001-041
**Effort**: 10 minutes
**Parallel**: No

---

### TASK-UC001-043: UserService.CreateUser - Check email uniqueness

**Type**: code-block
**Method**: UserService.CreateUser

**Description**: Query repository to verify email doesn't exist

**Code Specification**:
```go
exists, err := s.userRepo.Exists(ctx, input.Email, input.TenantID)
if err != nil {
    return nil, fmt.Errorf("failed to check email uniqueness: %w", err)
}
if exists {
    return nil, ErrEmailExists // 409 Conflict
}
```

**Dependencies**: TASK-UC001-042
**Effort**: 20 minutes
**Parallel**: No

---

### TASK-UC001-044: UserService.CreateUser - Create User entity from input

**Type**: code-block
**Method**: UserService.CreateUser

**Description**: Map input DTO to domain entity

**Code Specification**:
```go
user := &User{
    UserID:            uuid.New(),
    TenantID:          input.TenantID,
    Email:             strings.ToLower(input.Email),
    DisplayName:       input.DisplayName,
    Status:            UserStatusInactive,
    UserType:          input.UserType,
    AuthMethod:        &input.AuthMethod,
    ProfileAttributes: input.ProfileAttributes,
    CreatedAt:         time.Now(),
    UpdatedAt:         time.Now(),
}
```

**Dependencies**: TASK-UC001-043
**Effort**: 20 minutes
**Parallel**: No

---

### TASK-UC001-045: UserService.CreateUser - Persist user via repository

**Type**: code-block
**Method**: UserService.CreateUser

**Description**: Call userRepo.Create and handle errors

**Code Specification**:
```go
if err := s.userRepo.Create(ctx, user); err != nil {
    if errors.Is(err, ErrEmailExists) {
        return nil, err // 409 Conflict
    }
    return nil, fmt.Errorf("failed to create user: %w", err) // 500
}
```

**Dependencies**: TASK-UC001-044
**Effort**: 15 minutes
**Parallel**: No

---

### TASK-UC001-046: UserService.CreateUser - Assign default roles

**Type**: code-block
**Method**: UserService.CreateUser

**Description**: Assign roles if provided in input

**Code Specification**:
```go
if len(input.RoleIDs) > 0 {
    for _, roleID := range input.RoleIDs {
        if err := s.roleService.AssignRoleToUser(ctx, user.UserID, roleID, user.TenantID); err != nil {
            // Log error but don't fail user creation
            log.Error("failed to assign role", "user_id", user.UserID, "role_id", roleID, "error", err)
        }
    }
}
```

**Dependencies**: TASK-UC001-045
**Effort**: 30 minutes
**Parallel**: No

---

### TASK-UC001-047: UserService.CreateUser - Create audit log entry

**Type**: code-block
**Method**: UserService.CreateUser

**Description**: Log user creation to audit trail

**Code Specification**:
```go
actorID := ctx.Value("actor_user_id").(uuid.UUID)

auditEntry := &AuditLogEntry{
    TenantID:         user.TenantID,
    Timestamp:        time.Now(),
    ActorUserID:      &actorID,
    Action:           "user.create",
    ResourceType:     "user",
    ResourceID:       &user.UserID,
    ResourceSnapshot: map[string]interface{}{
        "email": user.Email,
        "display_name": user.DisplayName,
        "status": user.Status,
    },
}

if err := s.auditRepo.Create(ctx, auditEntry); err != nil {
    log.Error("failed to create audit log", "error", err)
    // Don't fail request if audit fails
}
```

**Dependencies**: TASK-UC001-046
**Effort**: 30 minutes
**Parallel**: No

---

### TASK-UC001-048: UserService.CreateUser - Trigger welcome email

**Type**: code-block
**Method**: UserService.CreateUser

**Description**: Send welcome email (fire-and-forget)

**Code Specification**:
```go
// Fire-and-forget - don't block on email
go func() {
    if err := s.emailService.SendWelcome(user.Email, user.DisplayName); err != nil {
        log.Error("failed to send welcome email", "user_id", user.UserID, "error", err)
    }
}()
```

**Dependencies**: TASK-UC001-047
**Effort**: 20 minutes
**Parallel**: No

---

### TASK-UC001-049: UserService.CreateUser - Return created user

**Type**: code-block
**Method**: UserService.CreateUser

**Description**: Return successfully created user

**Code Specification**:
```go
return user, nil
```

**Dependencies**: TASK-UC001-048
**Effort**: 5 minutes
**Parallel**: No

---

### TASK-UC001-050: UserService.ValidateUserInput - Email validation

**Type**: code-block
**Method**: UserService.ValidateUserInput

**Description**: Validate email format and length

**Code Specification**:
```go
func (s *UserService) ValidateUserInput(input CreateUserInput) error {
    // Email validation
    if input.Email == "" {
        return &ValidationError{Field: "email", Message: "email is required"}
    }

    emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
    if !emailRegex.MatchString(input.Email) {
        return &ValidationError{Field: "email", Message: "invalid email format"}
    }

    if len(input.Email) > 255 {
        return &ValidationError{Field: "email", Message: "email too long (max 255)"}
    }

    // ... continue to display_name validation
}
```

**Dependencies**: TASK-UC001-040
**Effort**: 30 minutes
**Parallel**: No

---

### TASK-UC001-051: UserService.ValidateUserInput - Display name validation

**Type**: code-block
**Method**: UserService.ValidateUserInput

**Description**: Validate display name length

**Dependencies**: TASK-UC001-050
**Effort**: 15 minutes
**Parallel**: No

---

### TASK-UC001-052: UserService.ValidateUserInput - Tenant ID validation

**Type**: code-block
**Method**: UserService.ValidateUserInput

**Description**: Validate tenant_id is not nil

**Dependencies**: TASK-UC001-051
**Effort**: 10 minutes
**Parallel**: No

---

### TASK-UC001-053: UserService.BulkCreateUsers - Dry-run check

**Type**: code-block
**Method**: UserService.BulkCreateUsers

**Description**: Check dry_run flag and validate without persisting

**Dependencies**: TASK-UC001-040
**Effort**: 30 minutes
**Parallel**: No

---

### TASK-UC001-054: UserService.BulkCreateUsers - Validation loop

**Type**: code-block
**Method**: UserService.BulkCreateUsers

**Description**: Validate all users before batch insert

**Dependencies**: TASK-UC001-053
**Effort**: 45 minutes
**Parallel**: No

---

### TASK-UC001-055: UserService.BulkCreateUsers - Batch processing

**Type**: code-block
**Method**: UserService.BulkCreateUsers

**Description**: Process users in batches of 100

**Dependencies**: TASK-UC001-054
**Effort**: 1 hour
**Parallel**: No

---

### TASK-UC001-056: UserService.BulkCreateUsers - Result aggregation

**Type**: code-block
**Method**: UserService.BulkCreateUsers

**Description**: Build BulkResult with success/failure counts

**Dependencies**: TASK-UC001-055
**Effort**: 30 minutes
**Parallel**: No

---

### TASK-UC001-057: UserService.UpdateUser - Implementation

**Type**: code-block
**Method**: UserService.UpdateUser

**Description**: Update user with partial update support

**Dependencies**: TASK-UC001-040
**Effort**: 1 hour
**Parallel**: No

---

### TASK-UC001-058: UserService.DeactivateUser - Implementation

**Type**: code-block
**Method**: UserService.DeactivateUser

**Description**: Deactivate user and revoke sessions

**Dependencies**: TASK-UC001-040
**Effort**: 45 minutes
**Parallel**: No

---

## Category 5: HTTP Handlers Code Blocks

### TASK-UC001-060: CreateUserHandler - Request parsing

**Type**: code-block
**Component**: CreateUserHandler

**Description**: Parse and bind JSON request body

**Code Specification**:
```go
func (h *CreateUserHandler) Handle(c *gin.Context) {
    var req CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, ErrorResponse{
            Error: "invalid_request",
            Message: err.Error(),
        })
        return
    }

    // ... continue
}
```

**Dependencies**: TASK-UC001-003
**Effort**: 20 minutes
**Parallel**: No

---

### TASK-UC001-061: CreateUserHandler - Extract tenant from JWT

**Type**: code-block
**Component**: CreateUserHandler

**Description**: Extract tenant_id from JWT claims

**Code Specification**:
```go
claims := c.MustGet("claims").(*JWTClaims)
tenantID := claims.TenantID

ctx := context.WithValue(c.Request.Context(), "tenant_id", tenantID)
ctx = context.WithValue(ctx, "actor_user_id", claims.UserID)
```

**Dependencies**: TASK-UC001-060
**Effort**: 20 minutes
**Parallel**: No

---

### TASK-UC001-062: CreateUserHandler - Check permission

**Type**: code-block
**Component**: CreateUserHandler

**Description**: Verify user has user:create permission

**Code Specification**:
```go
allowed, err := h.authzService.Authorize(ctx, AuthzRequest{
    UserID: claims.UserID,
    TenantID: tenantID,
    Action: "user:create",
})

if err != nil || !allowed {
    c.JSON(403, ErrorResponse{Error: "forbidden", Message: "insufficient permissions"})
    return
}
```

**Dependencies**: TASK-UC001-061
**Effort**: 30 minutes
**Parallel**: No

---

### TASK-UC001-063: CreateUserHandler - Map request to service input

**Type**: code-block
**Component**: CreateUserHandler

**Description**: Convert HTTP request to service input DTO

**Code Specification**:
```go
input := CreateUserInput{
    TenantID: tenantID,
    Email: req.Email,
    DisplayName: req.DisplayName,
    UserType: req.UserType,
    AuthMethod: req.AuthMethod,
    ProfileAttributes: req.ProfileAttributes,
    RoleIDs: req.RoleIDs,
}
```

**Dependencies**: TASK-UC001-062
**Effort**: 15 minutes
**Parallel**: No

---

### TASK-UC001-064: CreateUserHandler - Call service

**Type**: code-block
**Component**: CreateUserHandler

**Description**: Invoke UserService.CreateUser

**Code Specification**:
```go
user, err := h.userService.CreateUser(ctx, input)
if err != nil {
    // Handle errors (next task)
}
```

**Dependencies**: TASK-UC001-063
**Effort**: 10 minutes
**Parallel**: No

---

### TASK-UC001-065: CreateUserHandler - Error response mapping

**Type**: code-block
**Component**: CreateUserHandler

**Description**: Map service errors to HTTP responses

**Code Specification**:
```go
if err != nil {
    switch {
    case errors.Is(err, ErrEmailExists):
        c.JSON(409, ErrorResponse{Error: "email_already_exists", Message: err.Error()})
    case errors.Is(err, ErrValidation):
        c.JSON(400, ErrorResponse{Error: "validation_error", Message: err.Error()})
    case errors.Is(err, ErrTenantNotFound):
        c.JSON(404, ErrorResponse{Error: "tenant_not_found", Message: err.Error()})
    default:
        c.JSON(500, ErrorResponse{Error: "internal_error", Message: "an error occurred"})
    }
    return
}
```

**Dependencies**: TASK-UC001-064
**Effort**: 30 minutes
**Parallel**: No

---

### TASK-UC001-066: CreateUserHandler - Success response mapping

**Type**: code-block
**Component**: CreateUserHandler

**Description**: Map User entity to HTTP response

**Code Specification**:
```go
response := UserResponse{
    UserID: user.UserID,
    TenantID: user.TenantID,
    Email: user.Email,
    DisplayName: user.DisplayName,
    Status: string(user.Status),
    UserType: string(user.UserType),
    CreatedAt: user.CreatedAt,
}

c.JSON(201, response)
```

**Dependencies**: TASK-UC001-065
**Effort**: 20 minutes
**Parallel**: No

---

### TASK-UC001-067: BulkUserHandler - Request parsing (multipart or JSON)

**Type**: code-block
**Component**: BulkUserHandler

**Description**: Parse bulk request (CSV file or JSON array)

**Dependencies**: TASK-UC001-003
**Effort**: 1 hour
**Parallel**: No

---

### TASK-UC001-068: BulkUserHandler - Dry-run flag handling

**Type**: code-block
**Component**: BulkUserHandler

**Description**: Check dry_run and return validation only

**Dependencies**: TASK-UC001-067
**Effort**: 20 minutes
**Parallel**: No

---

### TASK-UC001-069: BulkUserHandler - Call service and return results

**Type**: code-block
**Component**: BulkUserHandler

**Description**: Invoke BulkCreateUsers and map to response

**Dependencies**: TASK-UC001-068
**Effort**: 30 minutes
**Parallel**: No

---

## Category 6: Integration Tests

### TASK-UC001-070: Integration test - User registration happy path

**Type**: test-integration
**Component**: UC-001 E2E Flow

**Description**: Test complete user registration flow

**Test Specification**:
```go
func TestIntegration_UserRegistration_HappyPath(t *testing.T) {
    // Setup
    testDB := setupTestDatabase(t)
    defer testDB.Teardown()

    mockEmailService := &MockEmailService{}
    app := setupTestApp(testDB, mockEmailService)

    // Create tenant
    tenant := createTestTenant(testDB, "acme-corp")

    // Get admin JWT
    adminToken := generateAdminToken(tenant.TenantID)

    // Execute
    req := CreateUserRequest{
        Email: "jane.doe@example.com",
        DisplayName: "Jane Doe",
        UserType: "human",
    }

    resp := httptest.NewRequest("POST", "/v1/users", jsonBody(req))
    resp.Header.Set("Authorization", "Bearer "+adminToken)

    w := httptest.NewRecorder()
    app.ServeHTTP(w, resp)

    // Assert
    assert.Equal(t, 201, w.Code)

    var userResp UserResponse
    json.Unmarshal(w.Body.Bytes(), &userResp)
    assert.NotEmpty(t, userResp.UserID)
    assert.Equal(t, "jane.doe@example.com", userResp.Email)
    assert.Equal(t, "inactive", userResp.Status)

    // Verify database
    var dbUser User
    testDB.Get(&dbUser, "SELECT * FROM users WHERE user_id = $1", userResp.UserID)
    assert.Equal(t, "jane.doe@example.com", dbUser.Email)

    // Verify audit log
    var auditLog AuditLogEntry
    testDB.Get(&auditLog, "SELECT * FROM audit_logs WHERE resource_id = $1", userResp.UserID)
    assert.Equal(t, "user.create", auditLog.Action)

    // Verify email sent
    assert.True(t, mockEmailService.WelcomeEmailSent)
    assert.Equal(t, "jane.doe@example.com", mockEmailService.LastRecipient)
}
```

**Acceptance Criteria**:
- [ ] POST /v1/users returns 201
- [ ] User persisted in database
- [ ] Audit log entry created
- [ ] Welcome email sent

**Dependencies**: TASK-UC001-066
**Effort**: 1.5 hours
**Parallel**: No

---

### TASK-UC001-071: Integration test - Duplicate email returns 409

**Type**: test-integration

**Description**: Test email uniqueness enforcement

**Dependencies**: TASK-UC001-070
**Effort**: 45 minutes
**Parallel**: No

---

### TASK-UC001-072: Integration test - Invalid email returns 400

**Type**: test-integration

**Description**: Test validation error responses

**Dependencies**: TASK-UC001-070
**Effort**: 30 minutes
**Parallel**: [P]

---

### TASK-UC001-073: Integration test - Missing permission returns 403

**Type**: test-integration

**Description**: Test authorization enforcement

**Dependencies**: TASK-UC001-070
**Effort**: 45 minutes
**Parallel**: [P]

---

### TASK-UC001-074: Integration test - Bulk user creation with dry-run

**Type**: test-integration

**Description**: Test bulk operation validation mode

**Dependencies**: TASK-UC001-069
**Effort**: 1 hour
**Parallel**: No

---

### TASK-UC001-075: Integration test - Bulk operation with partial failures

**Type**: test-integration

**Description**: Test partial failure handling in bulk operations

**Dependencies**: TASK-UC001-074
**Effort**: 1 hour
**Parallel**: No

---

### TASK-UC001-076: Integration test - User update

**Type**: test-integration

**Description**: Test PATCH /v1/users/{id} flow

**Dependencies**: TASK-UC001-070
**Effort**: 45 minutes
**Parallel**: [P]

---

### TASK-UC001-077: Integration test - User deactivation

**Type**: test-integration

**Description**: Test DELETE /v1/users/{id} flow

**Dependencies**: TASK-UC001-070
**Effort**: 30 minutes
**Parallel**: [P]

---

## Task Dependency Graph

```mermaid
graph TD
    T001[Migration Files] --> T002[User Entity]
    T002 --> T003[Value Objects]
    T002 --> T004[Users Table SQL]
    T004 --> T005[Audit Table SQL]
    T005 --> T006[Down Migration]

    T003 --> T010[Contract: POST /users Request]
    T010 --> T011[Contract: 201 Response]
    T010 --> T012[Contract: 409 Conflict]
    T010 --> T013[Contract: 400 Validation]

    T002 --> T020[UserRepository Interface]
    T020 --> T021[Create: Email Normalization]
    T021 --> T022[Create: UUID Generation]
    T022 --> T023[Create: Timestamps]
    T023 --> T024[Create: SQL INSERT]
    T023 --> T025[Create: RLS Context]
    T024 --> T026[Create: Error Mapping]

    T020 --> T027[FindByEmail Implementation]
    T020 --> T028[FindByID Implementation]

    T003 --> T040[UserService Interface]
    T040 --> T041[CreateUser: Extract Tenant]
    T041 --> T042[CreateUser: Validate]
    T042 --> T043[CreateUser: Check Email]
    T043 --> T044[CreateUser: Create Entity]
    T044 --> T045[CreateUser: Persist]
    T045 --> T046[CreateUser: Assign Roles]
    T046 --> T047[CreateUser: Audit Log]
    T047 --> T048[CreateUser: Email]
    T048 --> T049[CreateUser: Return]

    T040 --> T050[ValidateUserInput: Email]
    T050 --> T051[ValidateUserInput: Display Name]
    T051 --> T052[ValidateUserInput: Tenant ID]

    T049 --> T060[Handler: Parse Request]
    T060 --> T061[Handler: Extract Tenant]
    T061 --> T062[Handler: Check Permission]
    T062 --> T063[Handler: Map Input]
    T063 --> T064[Handler: Call Service]
    T064 --> T065[Handler: Error Mapping]
    T065 --> T066[Handler: Success Response]

    T066 --> T070[Integration: Happy Path]
    T070 --> T071[Integration: Duplicate Email]
    T070 --> T072[Integration: Invalid Email]
```

## Execution Strategy

### Week 1: Foundation (Database & Contracts)
**Days 1-2**: Database setup
- TASK-UC001-001 to TASK-UC001-008 [P] (8 tasks, 3 hours)

**Days 3-4**: Contract tests (TDD - all fail initially)
- TASK-UC001-010 to TASK-UC001-019 [P] (10 tasks, 4 hours)

### Week 2: Repository Layer
**Days 5-7**: Repository implementation
- TASK-UC001-020 to TASK-UC001-038 (19 tasks, 10 hours)

### Week 3: Service & Handler Layers
**Days 8-10**: Service logic
- TASK-UC001-040 to TASK-UC001-058 (19 tasks, 9 hours)

**Days 11-12**: HTTP handlers
- TASK-UC001-060 to TASK-UC001-069 (10 tasks, 4 hours)

### Week 4: Integration & Refinement
**Days 13-15**: Integration tests
- TASK-UC001-070 to TASK-UC001-077 (8 tasks, 6 hours)

**Days 16-17**: Bug fixes, refactoring, documentation

## Progress Tracking

- [ ] **Database Schema**: 0/8 tasks (0%)
- [ ] **Contract Tests**: 0/12 tasks (0%)
- [ ] **Repository Code Blocks**: 0/38 tasks (0%)
- [ ] **Service Code Blocks**: 0/22 tasks (0%)
- [ ] **HTTP Handlers**: 0/10 tasks (0%)
- [ ] **Integration Tests**: 0/8 tasks (0%)

**Total Progress**: 0/98 tasks (0%)
**Estimated Completion**: 4 weeks (with 1 developer)

---

*Generated for UC-001: User Registration & Onboarding*
*Code-block level granularity for method-level implementation*
*TDD approach: Tests written before implementation*
