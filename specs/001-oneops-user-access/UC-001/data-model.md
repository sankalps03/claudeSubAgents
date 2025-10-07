# Data Model Design: UC-001 User Registration & Onboarding

**Use Case**: UC-001
**Priority**: Critical
**Phase**: 1

---

## Entities

### User Entity

**Purpose**: Represents a user in the OneOps IAM system.

**Fields**:
- `user_id`: UUID (primary key, auto-generated via `gen_random_uuid()`)
- `tenant_id`: UUID (foreign key to tenants table, non-nullable, indexed)
- `email`: VARCHAR(255) (unique per tenant, case-insensitive, indexed)
- `display_name`: VARCHAR(255) (required, min 2 chars, max 255 chars)
- `status`: VARCHAR(20) (enum: 'inactive', 'active', 'suspended', default 'inactive')
- `user_type`: VARCHAR(20) (enum: 'human', 'service_account', default 'human')
- `auth_method`: VARCHAR(20) (enum: 'sso', 'passwordless', 'ldap', nullable until first auth)
- `profile_attributes`: JSONB (extensible attributes, validated against tenant schema if defined)
- `created_at`: TIMESTAMP (auto-generated, default NOW())
- `updated_at`: TIMESTAMP (auto-updated, default NOW())
- `deactivated_at`: TIMESTAMP (nullable, set when status changes to 'suspended')

**Validation Rules**:
- Email must match regex: `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
- Email must be unique per tenant (not globally unique across all tenants)
- Display name required, min length 2 characters, max length 255 characters
- Status starts as 'inactive' until first successful authentication
- Profile attributes must follow tenant-specific JSON schema if tenant has schema defined
- User type cannot be changed after creation (immutable field)

**Relationships**:
- `belongs_to Tenant` (via tenant_id foreign key)
- `has_many Roles` (via user_roles join table)
- `has_many Sessions` (via sessions table)
- `has_many AuditLogEntries` (via audit_logs table, actor_user_id)

**Lifecycle States**:
```
[Created] ─(status='inactive')→ [Inactive] ─(first_login)→ [Active] ─(admin_suspend)→ [Suspended]
                                                ↑                              │
                                                └─────(admin_reactivate)───────┘
```

**Database Schema**:
```sql
CREATE TABLE users (
    user_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    email VARCHAR(255) NOT NULL,
    display_name VARCHAR(255) NOT NULL CHECK (length(display_name) >= 2),
    status VARCHAR(20) NOT NULL DEFAULT 'inactive' CHECK (status IN ('inactive', 'active', 'suspended')),
    user_type VARCHAR(20) NOT NULL DEFAULT 'human' CHECK (user_type IN ('human', 'service_account')),
    auth_method VARCHAR(20) CHECK (auth_method IN ('sso', 'passwordless', 'ldap')),
    profile_attributes JSONB DEFAULT '{}',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deactivated_at TIMESTAMP,
    CONSTRAINT unique_email_per_tenant UNIQUE(tenant_id, email)
);

-- Indexes
CREATE INDEX idx_users_tenant_id ON users(tenant_id);
CREATE INDEX idx_users_email ON users(tenant_id, LOWER(email)); -- case-insensitive email lookup
CREATE INDEX idx_users_status ON users(tenant_id, status);
CREATE INDEX idx_users_created_at ON users(tenant_id, created_at DESC); -- for pagination

-- Row-Level Security (RLS)
ALTER TABLE users ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON users
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

-- MSP operator override (cross-tenant access with audit)
CREATE POLICY msp_operator_override ON users
    USING (
        tenant_id = current_setting('app.tenant_id')::uuid
        OR current_setting('app.user_role') = 'msp_operator'
    );

-- Trigger for updated_at
CREATE TRIGGER update_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
```

**Performance Characteristics**:
- INSERT (Create): <50ms P95 (including unique email check via index)
- SELECT by email: <10ms P95 (uses idx_users_email)
- SELECT by user_id: <5ms P95 (primary key lookup)
- UPDATE: <30ms P95
- Bulk INSERT (100 users): <3 seconds P95 (batched transaction)

---

### UserRole Join Table

**Purpose**: Many-to-many relationship between users and roles.

**Fields**:
- `user_id`: UUID (foreign key to users, part of composite primary key)
- `role_id`: UUID (foreign key to roles, part of composite primary key)
- `assigned_at`: TIMESTAMP (auto-generated, default NOW())
- `assigned_by_user_id`: UUID (foreign key to users, who assigned this role)
- `valid_until`: TIMESTAMP (nullable, for time-bound role assignments)

**Database Schema**:
```sql
CREATE TABLE user_roles (
    user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(role_id) ON DELETE CASCADE,
    assigned_at TIMESTAMP NOT NULL DEFAULT NOW(),
    assigned_by_user_id UUID REFERENCES users(user_id),
    valid_until TIMESTAMP,
    PRIMARY KEY (user_id, role_id)
);

CREATE INDEX idx_user_roles_user_id ON user_roles(user_id);
CREATE INDEX idx_user_roles_role_id ON user_roles(role_id);
CREATE INDEX idx_user_roles_valid_until ON user_roles(valid_until) WHERE valid_until IS NOT NULL;

-- RLS for user_roles (inherits tenant_id from users table via JOIN)
ALTER TABLE user_roles ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation_user_roles ON user_roles
    USING (
        user_id IN (SELECT user_id FROM users WHERE tenant_id = current_setting('app.tenant_id')::uuid)
    );
```

---

### AuditLogEntry Entity

**Purpose**: Immutable audit trail for all user operations.

**Fields**:
- `log_id`: UUID (primary key, auto-generated)
- `tenant_id`: UUID (foreign key to tenants, indexed)
- `timestamp`: TIMESTAMP (auto-generated, default NOW(), indexed)
- `actor_user_id`: UUID (foreign key to users, who performed the action)
- `action`: VARCHAR(100) (e.g., 'user.create', 'user.update', 'user.deactivate')
- `resource_type`: VARCHAR(50) ('user')
- `resource_id`: UUID (user_id)
- `resource_snapshot`: JSONB (full user object before/after state)
- `signature`: VARCHAR(512) (HMAC-SHA256 signature for integrity verification)
- `metadata`: JSONB (IP address, user agent, etc.)

**Database Schema**:
```sql
CREATE TABLE audit_logs (
    log_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id),
    timestamp TIMESTAMP NOT NULL DEFAULT NOW(),
    actor_user_id UUID REFERENCES users(user_id),
    action VARCHAR(100) NOT NULL,
    resource_type VARCHAR(50) NOT NULL,
    resource_id UUID,
    resource_snapshot JSONB,
    signature VARCHAR(512) NOT NULL,
    metadata JSONB DEFAULT '{}'
);

-- Indexes for audit log queries
CREATE INDEX idx_audit_logs_tenant_id ON audit_logs(tenant_id);
CREATE INDEX idx_audit_logs_timestamp ON audit_logs(tenant_id, timestamp DESC); -- time range queries
CREATE INDEX idx_audit_logs_actor ON audit_logs(tenant_id, actor_user_id); -- "who did what"
CREATE INDEX idx_audit_logs_action ON audit_logs(tenant_id, action); -- filter by action type
CREATE INDEX idx_audit_logs_resource ON audit_logs(tenant_id, resource_type, resource_id); -- resource history

-- RLS
ALTER TABLE audit_logs ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation_audit ON audit_logs
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

-- Prevent UPDATE/DELETE (append-only table)
CREATE OR REPLACE FUNCTION prevent_audit_log_modifications()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Audit logs are immutable (no UPDATE or DELETE allowed)';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER prevent_audit_log_update
BEFORE UPDATE ON audit_logs
FOR EACH ROW EXECUTE FUNCTION prevent_audit_log_modifications();

CREATE TRIGGER prevent_audit_log_delete
BEFORE DELETE ON audit_logs
FOR EACH ROW EXECUTE FUNCTION prevent_audit_log_modifications();
```

---

## Repository Interfaces

### UserRepository

**Purpose**: Data access layer for User entity with tenant isolation.

**Interface Definition**:
```go
package repository

import (
    "context"
    "github.com/google/uuid"
    "time"
)

// UserRepository defines the contract for user data access
type UserRepository interface {
    // Create inserts a new user into the database
    // Returns error if email already exists in tenant (ErrEmailExists, HTTP 409)
    // Enforces tenant isolation via RLS
    Create(ctx context.Context, user *User) error

    // FindByID retrieves user by ID within tenant
    // Returns ErrNotFound if user doesn't exist or belongs to different tenant
    // Uses primary key index for fast lookup (<5ms P95)
    FindByID(ctx context.Context, userID, tenantID uuid.UUID) (*User, error)

    // FindByEmail retrieves user by email within tenant
    // Email comparison is case-insensitive (uses LOWER(email) index)
    // Returns ErrNotFound if user doesn't exist
    // Uses idx_users_email for fast lookup (<10ms P95)
    FindByEmail(ctx context.Context, email string, tenantID uuid.UUID) (*User, error)

    // FindByTenantID retrieves all users for a tenant with optional filters
    // Supports pagination via filters (limit, offset)
    // Supports filtering by status, user_type
    // Returns empty slice if no users found
    FindByTenantID(ctx context.Context, tenantID uuid.UUID, filters Filters) ([]*User, error)

    // Update modifies existing user (partial updates supported)
    // Returns ErrNotFound if user doesn't exist
    // Updates updated_at timestamp automatically via trigger
    // Validates email uniqueness if email is being changed
    Update(ctx context.Context, user *User) error

    // Deactivate soft-deletes user by setting status='suspended' and deactivated_at=NOW()
    // Does not physically delete the record (audit trail requirement)
    // Returns ErrNotFound if user doesn't exist
    Deactivate(ctx context.Context, userID, tenantID uuid.UUID) error

    // BulkCreate inserts multiple users in a single transaction
    // Returns BulkResult with success/failure details for each user
    // If any user fails validation, entire transaction rolls back
    // Batch size should be limited to 100-500 users per call for performance
    BulkCreate(ctx context.Context, users []*User) (*BulkResult, error)

    // Exists checks if user exists by email (faster than FindByEmail for existence checks)
    // Returns true if user exists, false otherwise
    // Uses idx_users_email with EXISTS query (<5ms P95)
    Exists(ctx context.Context, email string, tenantID uuid.UUID) (bool, error)

    // Count returns total number of users for tenant (with optional status filter)
    // Used for pagination metadata
    Count(ctx context.Context, tenantID uuid.UUID, filters Filters) (int64, error)
}

// Filters for querying users
type Filters struct {
    Status    *string    // 'inactive', 'active', 'suspended'
    UserType  *string    // 'human', 'service_account'
    Limit     int        // max results (default 100, max 1000)
    Offset    int        // pagination offset
    SortBy    string     // field to sort by (default 'created_at')
    SortOrder string     // 'asc' or 'desc' (default 'desc')
}

// BulkResult contains results of bulk operation
type BulkResult struct {
    Total      int            // total users processed
    Successful int            // successfully created
    Failed     int            // failed to create
    Errors     []BulkError    // errors for failed users
}

type BulkError struct {
    Index   int    // index in input slice
    Email   string // user email that failed
    Error   string // error message
}
```

---

### Method Specifications

#### Create Method

**Signature**: `Create(ctx context.Context, user *User) error`

**Purpose**: Insert a new user into the database with validation and tenant isolation.

**Business Logic**:
1. Extract tenant_id from context (set by middleware)
2. Validate user fields:
   - user_id must be non-zero UUID
   - tenant_id must match context tenant_id (security check)
   - email must match email regex
   - display_name must be non-empty and >= 2 chars
   - status must be valid enum value
3. Normalize email to lowercase
4. Execute INSERT query with ON CONFLICT handling
5. If unique constraint violation on (tenant_id, email) → return ErrEmailExists
6. Return user with populated fields (created_at, updated_at set by database)

**SQL Query**:
```sql
INSERT INTO users (user_id, tenant_id, email, display_name, status, user_type, auth_method, profile_attributes, created_at, updated_at)
VALUES ($1, $2, LOWER($3), $4, $5, $6, $7, $8, NOW(), NOW())
ON CONFLICT (tenant_id, email) DO NOTHING
RETURNING user_id, created_at, updated_at;
```

**Error Cases**:
- `ErrEmailExists` (409 Conflict): Email already exists in tenant (ON CONFLICT triggered, 0 rows inserted)
- `ErrValidation` (400 Bad Request): Invalid user fields (email format, display_name empty, etc.)
- `ErrForbidden` (403 Forbidden): tenant_id mismatch (user.TenantID != ctx.TenantID)
- `ErrDatabase` (500 Internal Server Error): Database connection failure, constraint violation

**Performance**:
- Target: <50ms P95 latency
- Optimization: Uses idx_users_email for conflict detection
- Transaction: Single INSERT statement (no explicit BEGIN/COMMIT needed)

**Unit Tests Required**:
```go
func TestUserRepository_Create_HappyPath(t *testing.T)
func TestUserRepository_Create_EmailAlreadyExists(t *testing.T)
func TestUserRepository_Create_InvalidEmailFormat(t *testing.T)
func TestUserRepository_Create_MissingRequiredFields(t *testing.T)
func TestUserRepository_Create_TenantIDMismatch(t *testing.T)
func TestUserRepository_Create_RLSEnforcement(t *testing.T) // cross-tenant access blocked
```

---

#### FindByEmail Method

**Signature**: `FindByEmail(ctx context.Context, email string, tenantID uuid.UUID) (*User, error)`

**Purpose**: Retrieve user by email within tenant (case-insensitive).

**Business Logic**:
1. Normalize email to lowercase
2. Execute SELECT query with tenant_id and email filters
3. RLS policy automatically enforces tenant isolation
4. Return ErrNotFound if query returns 0 rows
5. Unmarshal profile_attributes JSONB to map[string]interface{}

**SQL Query**:
```sql
SELECT user_id, tenant_id, email, display_name, status, user_type, auth_method, profile_attributes, created_at, updated_at, deactivated_at
FROM users
WHERE tenant_id = $1 AND LOWER(email) = LOWER($2);
```

**Error Cases**:
- `ErrNotFound` (404 Not Found): No user with that email in tenant
- `ErrDatabase` (500 Internal Server Error): Database query failure

**Performance**:
- Target: <10ms P95 latency
- Optimization: Uses idx_users_email (tenant_id, LOWER(email)) for index-only scan
- RLS overhead: <2ms (session variable check)

**Unit Tests Required**:
```go
func TestUserRepository_FindByEmail_HappyPath(t *testing.T)
func TestUserRepository_FindByEmail_CaseInsensitive(t *testing.T) // "John@example.com" == "john@example.com"
func TestUserRepository_FindByEmail_NotFound(t *testing.T)
func TestUserRepository_FindByEmail_CrossTenantBlocked(t *testing.T) // RLS enforcement
```

---

#### BulkCreate Method

**Signature**: `BulkCreate(ctx context.Context, users []*User) (*BulkResult, error)`

**Purpose**: Insert multiple users in a single transaction for bulk operations.

**Business Logic**:
1. Begin database transaction
2. For each user:
   - Validate user fields (same as Create)
   - Execute INSERT query
   - If error (e.g., email exists), record in BulkError but continue
3. Commit transaction if at least one user succeeded
4. Rollback if all users failed
5. Return BulkResult with success/failure counts

**SQL Query** (using prepared statement):
```sql
INSERT INTO users (user_id, tenant_id, email, display_name, status, user_type, auth_method, profile_attributes)
VALUES ($1, $2, LOWER($3), $4, $5, $6, $7, $8)
ON CONFLICT (tenant_id, email) DO NOTHING
RETURNING user_id;
```

**Error Cases**:
- `ErrValidation` (400 Bad Request): Invalid input (empty slice, invalid user fields)
- `ErrDatabase` (500 Internal Server Error): Transaction failure
- Partial success: Some users created, some failed (returned in BulkResult)

**Performance**:
- Target: <30 seconds for 1000 users (P95)
- Optimization: Single transaction with batched INSERTs
- Batch size limit: 500 users per call (prevent long-running transactions)

**Unit Tests Required**:
```go
func TestUserRepository_BulkCreate_AllSuccess(t *testing.T)
func TestUserRepository_BulkCreate_PartialFailure(t *testing.T) // some emails exist
func TestUserRepository_BulkCreate_AllFailure(t *testing.T)
func TestUserRepository_BulkCreate_TransactionRollback(t *testing.T)
```

---

### AuditRepository

**Purpose**: Append-only audit log for compliance and security.

**Interface Definition**:
```go
type AuditRepository interface {
    // Create appends a new audit log entry (immutable, no UPDATE/DELETE)
    // Generates HMAC-SHA256 signature for entry integrity
    // Returns error if signature generation fails
    Create(ctx context.Context, entry *AuditLogEntry) error

    // FindByFilters queries audit logs with filters (time range, actor, action, resource)
    // Supports cursor-based pagination (not offset) for performance
    // Returns empty slice if no logs match filters
    FindByFilters(ctx context.Context, filters AuditFilters) ([]*AuditLogEntry, error)

    // FindByResourceID retrieves all audit logs for a specific resource (e.g., user_id)
    // Ordered by timestamp DESC (most recent first)
    // Used for "who accessed this user" queries
    FindByResourceID(ctx context.Context, resourceID, tenantID uuid.UUID) ([]*AuditLogEntry, error)

    // VerifySignature validates the HMAC signature of an audit log entry
    // Returns true if signature is valid, false if tampered
    VerifySignature(ctx context.Context, entry *AuditLogEntry) (bool, error)
}

type AuditFilters struct {
    TenantID     uuid.UUID
    ActorUserID  *uuid.UUID // who performed the action
    Action       *string    // e.g., 'user.create'
    ResourceType *string    // e.g., 'user'
    ResourceID   *uuid.UUID
    StartTime    *time.Time // time range start
    EndTime      *time.Time // time range end (max 90 days from start)
    Limit        int        // max results (default 100, max 1000)
    Cursor       *string    // cursor for pagination (log_id)
}
```

**Create Method Specification**:
```go
func (r *AuditRepository) Create(ctx context.Context, entry *AuditLogEntry) error {
    // 1. Generate HMAC-SHA256 signature
    signature := generateSignature(entry, r.secretKey)
    entry.Signature = signature

    // 2. Insert into audit_logs table
    query := `
        INSERT INTO audit_logs (log_id, tenant_id, timestamp, actor_user_id, action, resource_type, resource_id, resource_snapshot, signature, metadata)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
    `
    _, err := r.db.ExecContext(ctx, query,
        entry.LogID, entry.TenantID, entry.Timestamp, entry.ActorUserID,
        entry.Action, entry.ResourceType, entry.ResourceID,
        entry.ResourceSnapshot, entry.Signature, entry.Metadata,
    )
    return err
}

// HMAC signature generation
func generateSignature(entry *AuditLogEntry, secretKey []byte) string {
    // Canonical JSON (sorted keys, no whitespace)
    canonical := canonicalJSON(entry)

    // HMAC-SHA256
    mac := hmac.New(sha256.New, secretKey)
    mac.Write([]byte(canonical))
    signature := hex.EncodeToString(mac.Sum(nil))

    return signature
}
```

---

## Value Objects

### CreateUserInput

**Purpose**: Input DTO for user creation with validation rules.

```go
type CreateUserInput struct {
    TenantID          uuid.UUID              `json:"tenant_id" validate:"required,uuid"`
    Email             string                 `json:"email" validate:"required,email,max=255"`
    DisplayName       string                 `json:"display_name" validate:"required,min=2,max=255"`
    UserType          UserType               `json:"user_type" validate:"omitempty,oneof=human service_account"`
    AuthMethod        *AuthMethod            `json:"auth_method" validate:"omitempty,oneof=sso passwordless ldap"`
    ProfileAttributes map[string]interface{} `json:"profile_attributes"`
    RoleIDs           []uuid.UUID            `json:"role_ids" validate:"omitempty,dive,uuid"`
}

// UserType enum
type UserType string

const (
    UserTypeHuman          UserType = "human"
    UserTypeServiceAccount UserType = "service_account"
)

// AuthMethod enum
type AuthMethod string

const (
    AuthMethodSSO          AuthMethod = "sso"
    AuthMethodPasswordless AuthMethod = "passwordless"
    AuthMethodLDAP         AuthMethod = "ldap"
)

// UserStatus enum
type UserStatus string

const (
    UserStatusInactive  UserStatus = "inactive"
    UserStatusActive    UserStatus = "active"
    UserStatusSuspended UserStatus = "suspended"
)
```

### UpdateUserInput

```go
type UpdateUserInput struct {
    DisplayName       *string                `json:"display_name" validate:"omitempty,min=2,max=255"`
    ProfileAttributes map[string]interface{} `json:"profile_attributes"`
    // Email cannot be updated (immutable after creation)
}
```

---

## Database Migrations

### Migration: 001_create_users_table.up.sql

```sql
-- Create tenants table (dependency)
CREATE TABLE IF NOT EXISTS tenants (
    tenant_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_name VARCHAR(100) NOT NULL UNIQUE,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create users table
CREATE TABLE users (
    user_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    email VARCHAR(255) NOT NULL,
    display_name VARCHAR(255) NOT NULL CHECK (length(display_name) >= 2),
    status VARCHAR(20) NOT NULL DEFAULT 'inactive' CHECK (status IN ('inactive', 'active', 'suspended')),
    user_type VARCHAR(20) NOT NULL DEFAULT 'human' CHECK (user_type IN ('human', 'service_account')),
    auth_method VARCHAR(20) CHECK (auth_method IN ('sso', 'passwordless', 'ldap')),
    profile_attributes JSONB DEFAULT '{}',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deactivated_at TIMESTAMP,
    CONSTRAINT unique_email_per_tenant UNIQUE(tenant_id, email)
);

-- Indexes
CREATE INDEX idx_users_tenant_id ON users(tenant_id);
CREATE INDEX idx_users_email ON users(tenant_id, LOWER(email));
CREATE INDEX idx_users_status ON users(tenant_id, status);
CREATE INDEX idx_users_created_at ON users(tenant_id, created_at DESC);

-- Row-Level Security
ALTER TABLE users ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON users
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

-- Trigger for updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

-- Create audit_logs table
CREATE TABLE audit_logs (
    log_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id),
    timestamp TIMESTAMP NOT NULL DEFAULT NOW(),
    actor_user_id UUID REFERENCES users(user_id),
    action VARCHAR(100) NOT NULL,
    resource_type VARCHAR(50) NOT NULL,
    resource_id UUID,
    resource_snapshot JSONB,
    signature VARCHAR(512) NOT NULL,
    metadata JSONB DEFAULT '{}'
);

CREATE INDEX idx_audit_logs_tenant_id ON audit_logs(tenant_id);
CREATE INDEX idx_audit_logs_timestamp ON audit_logs(tenant_id, timestamp DESC);
CREATE INDEX idx_audit_logs_actor ON audit_logs(tenant_id, actor_user_id);
CREATE INDEX idx_audit_logs_resource ON audit_logs(tenant_id, resource_type, resource_id);

ALTER TABLE audit_logs ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation_audit ON audit_logs
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

-- Prevent audit log modifications
CREATE OR REPLACE FUNCTION prevent_audit_log_modifications()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Audit logs are immutable';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER prevent_audit_log_update
BEFORE UPDATE ON audit_logs
FOR EACH ROW EXECUTE FUNCTION prevent_audit_log_modifications();

CREATE TRIGGER prevent_audit_log_delete
BEFORE DELETE ON audit_logs
FOR EACH ROW EXECUTE FUNCTION prevent_audit_log_modifications();
```

### Migration: 001_create_users_table.down.sql

```sql
DROP TRIGGER IF EXISTS prevent_audit_log_delete ON audit_logs;
DROP TRIGGER IF EXISTS prevent_audit_log_update ON audit_logs;
DROP FUNCTION IF EXISTS prevent_audit_log_modifications();
DROP TABLE IF EXISTS audit_logs;
DROP TRIGGER IF EXISTS update_users_updated_at ON users;
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS tenants;
```

---

## Performance Considerations

**Query Optimization**:
- Email lookup uses partial index on `LOWER(email)` for case-insensitive search
- Tenant isolation uses indexed tenant_id for fast filtering
- RLS policies add <2ms overhead (session variable check)
- JSONB profile_attributes supports GIN index for attribute queries (if needed)

**Scalability**:
- Table partitioning by tenant_id for >1M users (future optimization)
- Read replicas for audit log queries (reduce load on primary)
- Audit logs archived to cold storage after 1 year (7-year retention requirement)

**Caching Strategy**:
- User lookups by email not cached (changes frequently with registration)
- User lookups by user_id cached in Redis (5-minute TTL) for authorization
- Audit logs not cached (append-only, query infrequent)

---

*Generated for UC-001: User Registration & Onboarding*
*Data model supports phases 1, 2, 3 (user CRUD, bulk operations, SCIM/LDAP sync)*
