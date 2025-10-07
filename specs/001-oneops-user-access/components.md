# Component Catalog: OneOps User & Access Management

**Feature**: 001-oneops-user-access
**Date**: 2025-10-07
**Architecture**: Hexagonal Architecture (Ports & Adapters)
**Total Components**: 17

---

## Component Overview

| Component | Type | Layer | Use Cases | Phase | Status |
|-----------|------|-------|-----------|-------|--------|
| UserRepository | Repository | Infrastructure | UC-001, UC-002, UC-004, UC-010, UC-011, UC-012 | 1 | Pending |
| RoleRepository | Repository | Infrastructure | UC-004, UC-005 | 1 | Pending |
| ScopeRepository | Repository | Infrastructure | UC-006, UC-007 | 2 | Pending |
| SessionRepository | Repository | Infrastructure | UC-002, UC-003, UC-009 | 1, 2 | Pending |
| AuditRepository | Repository | Infrastructure | All UCs | 1 | Pending |
| UserService | Service | Application | UC-001, UC-010 | 1, 2 | Pending |
| RoleService | Service | Application | UC-004 | 1 | Pending |
| AuthorizationService | Service | Application | UC-005, UC-007, UC-008 | 1, 2 | Pending |
| AuthenticationService | Service | Application | UC-002, UC-003 | 1 | Pending |
| SessionService | Service | Application | UC-009 | 2 | Pending |
| MagicLinkProvider | Auth Provider | Infrastructure | UC-002 | 1 | Pending |
| TOTPProvider | Auth Provider | Infrastructure | UC-002 | 1 | Pending |
| WebAuthnProvider | Auth Provider | Infrastructure | UC-002 | 1 | Pending |
| SAMLProvider | Auth Provider | Infrastructure | UC-003 | 1 | Pending |
| OIDCProvider | Auth Provider | Infrastructure | UC-003 | 1 | Pending |
| LDAPClient | External Client | Infrastructure | UC-012 | 3 | Pending |
| SCIMHandler | External Client | Infrastructure | UC-011 | 3 | Pending |

---

## Architecture Layers

### Domain Layer
Entities, value objects, domain logic (business rules)

**Components**:
- User (entity)
- Role (entity)
- Scope (entity)
- Session (entity)
- AuditLogEntry (entity)
- Permission (value object)
- TenantContext (value object)

### Application Layer
Use case handlers, service orchestration, business workflows

**Components**:
- UserService
- RoleService
- AuthorizationService
- AuthenticationService
- SessionService
- BulkOperationService
- CertificationService
- AIRecommendationService

### Infrastructure Layer
Database repositories, external clients, cache, auth providers

**Components**:
- UserRepository (PostgreSQL)
- RoleRepository (PostgreSQL)
- ScopeRepository (PostgreSQL)
- SessionRepository (Redis)
- AuditRepository (PostgreSQL append-only)
- MagicLinkProvider (Email + Token)
- TOTPProvider (Time-based OTP)
- WebAuthnProvider (FIDO2)
- SAMLProvider (SAML 2.0)
- OIDCProvider (OIDC)
- LDAPClient (LDAP/AD)
- SCIMHandler (SCIM 2.0)

### Interface Layer
HTTP API handlers, event publishers/subscribers

**Components**:
- UserHandler (HTTP)
- RoleHandler (HTTP)
- AuthHandler (HTTP)
- AuthzHandler (HTTP)
- SessionHandler (HTTP)
- AuditHandler (HTTP)
- SCIMHandler (HTTP)
- TenantContextMiddleware (HTTP middleware)

---

## Component Details

### 1. UserRepository

**Type**: Repository
**Layer**: Infrastructure
**Technology**: PostgreSQL 15+ with Row-Level Security (RLS)

**Responsibilities**:
- User CRUD operations with tenant isolation
- Email uniqueness validation (per tenant)
- Bulk user creation with batch transactions
- User deactivation (soft delete)

**Interface**:
```go
type UserRepository interface {
    Create(ctx context.Context, user *User) error
    FindByID(ctx context.Context, userID, tenantID uuid.UUID) (*User, error)
    FindByEmail(ctx context.Context, email string, tenantID uuid.UUID) (*User, error)
    FindByTenantID(ctx context.Context, tenantID uuid.UUID, filters Filters) ([]*User, error)
    Update(ctx context.Context, user *User) error
    Deactivate(ctx context.Context, userID, tenantID uuid.UUID) error
    BulkCreate(ctx context.Context, users []*User) error
}
```

**Database Schema**:
```sql
CREATE TABLE users (
    user_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id),
    email VARCHAR(255) NOT NULL,
    display_name VARCHAR(255) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'inactive', -- inactive, active, suspended
    user_type VARCHAR(20) NOT NULL DEFAULT 'human', -- human, service_account
    auth_method VARCHAR(20), -- sso, passwordless, ldap
    profile_attributes JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deactivated_at TIMESTAMP,
    UNIQUE(tenant_id, email)
);

CREATE INDEX idx_users_tenant_id ON users(tenant_id);
CREATE INDEX idx_users_email ON users(tenant_id, email);
CREATE INDEX idx_users_status ON users(tenant_id, status);

-- Row-Level Security
ALTER TABLE users ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON users
    USING (tenant_id = current_setting('app.tenant_id')::uuid);
```

**Dependencies**:
- Database connection pool
- TenantContext (for RLS session variable)

**Shared Across Use Cases**: UC-001, UC-002, UC-004, UC-010, UC-011, UC-012

---

### 2. RoleRepository

**Type**: Repository
**Layer**: Infrastructure
**Technology**: PostgreSQL 15+

**Responsibilities**:
- Role CRUD operations
- Role inheritance resolution (parent_role_id)
- Permission aggregation
- Role assignment to users (user_roles join table)

**Interface**:
```go
type RoleRepository interface {
    Create(ctx context.Context, role *Role) error
    FindByID(ctx context.Context, roleID, tenantID uuid.UUID) (*Role, error)
    FindByUserID(ctx context.Context, userID, tenantID uuid.UUID) ([]*Role, error)
    FindWithInheritance(ctx context.Context, roleID, tenantID uuid.UUID) ([]*Role, error)
    AssignToUser(ctx context.Context, userID, roleID, tenantID uuid.UUID, metadata AssignmentMetadata) error
    RevokeFromUser(ctx context.Context, userID, roleID, tenantID uuid.UUID) error
    BulkAssign(ctx context.Context, assignments []RoleAssignment) error
}
```

**Database Schema**:
```sql
CREATE TABLE roles (
    role_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id),
    role_name VARCHAR(100) NOT NULL,
    parent_role_id UUID REFERENCES roles(role_id), -- for role inheritance
    permissions JSONB NOT NULL, -- array of permission strings
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, role_name)
);

CREATE TABLE user_roles (
    user_id UUID NOT NULL REFERENCES users(user_id),
    role_id UUID NOT NULL REFERENCES roles(role_id),
    assigned_at TIMESTAMP NOT NULL DEFAULT NOW(),
    assigned_by_user_id UUID REFERENCES users(user_id),
    valid_until TIMESTAMP, -- for time-bound assignments
    PRIMARY KEY (user_id, role_id)
);

CREATE INDEX idx_user_roles_user_id ON user_roles(user_id);
CREATE INDEX idx_user_roles_role_id ON user_roles(role_id);
CREATE INDEX idx_user_roles_valid_until ON user_roles(valid_until) WHERE valid_until IS NOT NULL;
```

**Dependencies**:
- Database connection pool
- TenantContext

**Shared Across Use Cases**: UC-004, UC-005

---

### 3. ScopeRepository

**Type**: Repository
**Layer**: Infrastructure
**Technology**: PostgreSQL 15+

**Responsibilities**:
- ABAC scope CRUD operations
- Scope rule validation
- Scope assignment to roles
- Attribute catalog management

**Interface**:
```go
type ScopeRepository interface {
    Create(ctx context.Context, scope *Scope) error
    FindByID(ctx context.Context, scopeID, tenantID uuid.UUID) (*Scope, error)
    FindByRoleID(ctx context.Context, roleID, tenantID uuid.UUID) ([]*Scope, error)
    ValidateAttributes(ctx context.Context, attributes []string, tenantID uuid.UUID) error
}
```

**Database Schema**:
```sql
CREATE TABLE scopes (
    scope_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id),
    scope_name VARCHAR(100) NOT NULL,
    scope_rules JSONB NOT NULL, -- JSON-based policy language
    version INT NOT NULL DEFAULT 1,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE(tenant_id, scope_name, version)
);

CREATE TABLE role_scopes (
    role_id UUID NOT NULL REFERENCES roles(role_id),
    scope_id UUID NOT NULL REFERENCES scopes(scope_id),
    PRIMARY KEY (role_id, scope_id)
);

CREATE TABLE attribute_catalog (
    attribute_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id),
    attribute_name VARCHAR(100) NOT NULL,
    attribute_type VARCHAR(20) NOT NULL, -- string, number, array, boolean
    attribute_source VARCHAR(50) NOT NULL, -- user, resource, context
    UNIQUE(tenant_id, attribute_name)
);
```

**Dependencies**:
- Database connection pool
- TenantContext
- Scope rule parser/validator

**Shared Across Use Cases**: UC-006, UC-007

---

### 4. SessionRepository

**Type**: Repository
**Layer**: Infrastructure
**Technology**: Redis 7+

**Responsibilities**:
- Session storage and retrieval
- Session refresh (token rotation)
- Session revocation
- Multi-device session management

**Interface**:
```go
type SessionRepository interface {
    Create(ctx context.Context, session *Session) error
    FindByAccessToken(ctx context.Context, accessToken string) (*Session, error)
    FindByRefreshToken(ctx context.Context, refreshToken string) (*Session, error)
    FindByUserID(ctx context.Context, userID, tenantID uuid.UUID) ([]*Session, error)
    Update(ctx context.Context, session *Session) error
    Delete(ctx context.Context, sessionID string) error
    DeleteByUserID(ctx context.Context, userID, tenantID uuid.UUID) error
    AddToRevocationList(ctx context.Context, token string, expiry time.Duration) error
    IsRevoked(ctx context.Context, token string) (bool, error)
}
```

**Redis Schema**:
```
Key: session:{session_id}
Value: {
    "session_id": "uuid",
    "user_id": "uuid",
    "tenant_id": "uuid",
    "access_token": "jwt",
    "refresh_token": "jwt",
    "device_fingerprint": "string",
    "ip_address": "string",
    "created_at": "timestamp",
    "expires_at": "timestamp"
}
TTL: 7 days (refresh token expiry)

Key: revoked:{token_hash}
Value: "1"
TTL: token expiry duration
```

**Dependencies**:
- Redis connection pool
- JWT token generator/validator

**Shared Across Use Cases**: UC-002, UC-003, UC-009

---

### 5. AuditRepository

**Type**: Repository
**Layer**: Infrastructure
**Technology**: PostgreSQL 15+ (append-only table)

**Responsibilities**:
- Audit log creation (append-only)
- Audit log querying with filters
- Cryptographic signature generation/validation
- Compliance report generation

**Interface**:
```go
type AuditRepository interface {
    Create(ctx context.Context, entry *AuditLogEntry) error
    FindByFilters(ctx context.Context, filters AuditFilters) ([]*AuditLogEntry, error)
    FindByResourceID(ctx context.Context, resourceID, tenantID uuid.UUID) ([]*AuditLogEntry, error)
    GenerateComplianceReport(ctx context.Context, reportType string, tenantID uuid.UUID, timeRange TimeRange) ([]byte, error)
}
```

**Database Schema**:
```sql
CREATE TABLE audit_logs (
    log_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id),
    timestamp TIMESTAMP NOT NULL DEFAULT NOW(),
    actor_user_id UUID REFERENCES users(user_id),
    action VARCHAR(100) NOT NULL, -- user.create, role.assign, authz.check, etc.
    resource_type VARCHAR(50) NOT NULL,
    resource_id UUID,
    resource_snapshot JSONB, -- before/after state
    signature VARCHAR(512) NOT NULL, -- HMAC-SHA256
    metadata JSONB
);

CREATE INDEX idx_audit_logs_tenant_id ON audit_logs(tenant_id);
CREATE INDEX idx_audit_logs_timestamp ON audit_logs(tenant_id, timestamp DESC);
CREATE INDEX idx_audit_logs_actor ON audit_logs(tenant_id, actor_user_id);
CREATE INDEX idx_audit_logs_action ON audit_logs(tenant_id, action);
CREATE INDEX idx_audit_logs_resource ON audit_logs(tenant_id, resource_type, resource_id);

-- Prevent UPDATE/DELETE (append-only)
CREATE TRIGGER prevent_audit_log_modifications
BEFORE UPDATE OR DELETE ON audit_logs
FOR EACH ROW EXECUTE FUNCTION prevent_modifications();
```

**Dependencies**:
- Database connection pool
- HMAC signing service
- TenantContext

**Shared Across Use Cases**: All use cases (cross-cutting concern)

---

### 6. UserService

**Type**: Service
**Layer**: Application
**Technology**: Go application logic

**Responsibilities**:
- User registration and onboarding orchestration
- User validation (email format, uniqueness)
- Bulk user operations (create, update, deactivate)
- Email notification triggering

**Interface**:
```go
type UserService interface {
    CreateUser(ctx context.Context, input CreateUserInput) (*User, error)
    UpdateUser(ctx context.Context, userID uuid.UUID, input UpdateUserInput) (*User, error)
    DeactivateUser(ctx context.Context, userID, tenantID uuid.UUID) error
    BulkCreateUsers(ctx context.Context, users []CreateUserInput, dryRun bool) (*BulkResult, error)
    ValidateUserInput(input CreateUserInput) error
}
```

**Dependencies**:
- UserRepository
- AuditRepository
- EmailService (external)
- TenantContext

**Business Logic**:
- Email uniqueness validation (per tenant)
- User status lifecycle (inactive → active → suspended)
- Profile attributes validation (JSONB schema)
- Bulk operation dry-run validation

**Shared Across Use Cases**: UC-001, UC-010

---

### 7. RoleService

**Type**: Service
**Layer**: Application
**Technology**: Go application logic

**Responsibilities**:
- Role creation and management
- Role assignment to users
- Role inheritance resolution
- Permission aggregation

**Interface**:
```go
type RoleService interface {
    CreateRole(ctx context.Context, input CreateRoleInput) (*Role, error)
    AssignRoleToUser(ctx context.Context, userID, roleID, tenantID uuid.UUID, metadata AssignmentMetadata) error
    RevokeRoleFromUser(ctx context.Context, userID, roleID, tenantID uuid.UUID) error
    GetUserRoles(ctx context.Context, userID, tenantID uuid.UUID) ([]*Role, error)
    ResolveRoleInheritance(ctx context.Context, roleID, tenantID uuid.UUID) ([]*Role, error)
    BulkAssignRoles(ctx context.Context, assignments []RoleAssignment) (*BulkResult, error)
}
```

**Dependencies**:
- RoleRepository
- UserRepository
- AuditRepository
- Cache (Redis) for authorization cache invalidation

**Business Logic**:
- Role inheritance resolution (max depth 5)
- Time-bound assignment scheduling
- Permission union from multiple roles
- Authorization cache invalidation on assignment

**Shared Across Use Cases**: UC-004

---

### 8. AuthorizationService

**Type**: Service
**Layer**: Application
**Technology**: Go application logic

**Responsibilities**:
- RBAC permission evaluation
- ABAC scope rule evaluation
- Tenant isolation enforcement
- Authorization decision caching

**Interface**:
```go
type AuthorizationService interface {
    Authorize(ctx context.Context, request AuthzRequest) (bool, error)
    AuthorizeRBAC(ctx context.Context, userID, tenantID uuid.UUID, permission string) (bool, error)
    AuthorizeABAC(ctx context.Context, userID, tenantID uuid.UUID, resourceAttrs map[string]interface{}, permission string) (bool, error)
    InvalidateCache(ctx context.Context, userID, tenantID uuid.UUID) error
}

type AuthzRequest struct {
    UserID       uuid.UUID
    TenantID     uuid.UUID
    ResourceType string
    ResourceID   uuid.UUID
    Action       string
    UserAttrs    map[string]interface{}
    ResourceAttrs map[string]interface{}
    ContextAttrs map[string]interface{}
}
```

**Dependencies**:
- RoleRepository
- ScopeRepository
- SessionRepository (Redis cache)
- AuditRepository
- TenantContext

**Business Logic**:
- Deny by default (explicit permission required)
- RBAC evaluation (role permissions OR logic)
- ABAC evaluation (scope rules with attribute substitution)
- Cache key generation (includes attribute values)
- Performance optimization (<50ms P99 RBAC, <100ms P99 ABAC)

**Shared Across Use Cases**: UC-005, UC-007, UC-008

---

### 9. AuthenticationService

**Type**: Service
**Layer**: Application
**Technology**: Go application logic

**Responsibilities**:
- Passwordless authentication orchestration
- SSO authentication orchestration
- Session creation
- Multi-factor authentication

**Interface**:
```go
type AuthenticationService interface {
    AuthenticateWithMagicLink(ctx context.Context, email string, tenantID uuid.UUID) error
    ValidateMagicLink(ctx context.Context, token string) (*Session, error)
    AuthenticateWithTOTP(ctx context.Context, email, code string, tenantID uuid.UUID) (*Session, error)
    AuthenticateWithWebAuthn(ctx context.Context, email string, assertion []byte, tenantID uuid.UUID) (*Session, error)
    AuthenticateWithSAML(ctx context.Context, samlResponse string, tenantID uuid.UUID) (*Session, error)
    AuthenticateWithOIDC(ctx context.Context, code string, tenantID uuid.UUID) (*Session, error)
}
```

**Dependencies**:
- UserRepository
- SessionRepository
- MagicLinkProvider
- TOTPProvider
- WebAuthnProvider
- SAMLProvider
- OIDCProvider
- AuditRepository

**Business Logic**:
- Authentication method selection
- Session creation with JWT tokens
- Failed attempt rate limiting (5 per 15 minutes)
- Account activation on first login (inactive → active)
- JIT provisioning via SSO

**Shared Across Use Cases**: UC-002, UC-003

---

### 10. SessionService

**Type**: Service
**Layer**: Application
**Technology**: Go application logic

**Responsibilities**:
- Session refresh with token rotation
- Session revocation (local and remote)
- Multi-device session management
- Session listing

**Interface**:
```go
type SessionService interface {
    RefreshSession(ctx context.Context, refreshToken string) (*Session, error)
    RevokeSession(ctx context.Context, sessionID string) error
    RevokeAllSessions(ctx context.Context, userID, tenantID uuid.UUID) error
    GetActiveSessions(ctx context.Context, userID, tenantID uuid.UUID) ([]*Session, error)
}
```

**Dependencies**:
- SessionRepository (Redis)
- AuditRepository
- JWT token generator

**Business Logic**:
- Refresh token rotation (single-use tokens)
- Max 5 concurrent sessions (oldest auto-revoked)
- Session inactivity timeout (30 days absolute expiry)
- Revocation list management (TTL = token expiry)

**Shared Across Use Cases**: UC-009

---

### 11. MagicLinkProvider

**Type**: Auth Provider
**Layer**: Infrastructure
**Technology**: Go + Email SMTP

**Responsibilities**:
- Magic link token generation (15-minute TTL)
- Magic link email sending
- Token validation (not expired, not used, correct user)

**Interface**:
```go
type MagicLinkProvider interface {
    GenerateLink(ctx context.Context, userID, tenantID uuid.UUID, email string) (string, error)
    SendEmail(ctx context.Context, email, link string) error
    ValidateToken(ctx context.Context, token string) (userID, tenantID uuid.UUID, error)
}
```

**Dependencies**:
- Email service (SMTP)
- Token generator (crypto/rand)
- Redis (token storage with TTL)

**Shared Across Use Cases**: UC-002

---

### 12. TOTPProvider

**Type**: Auth Provider
**Layer**: Infrastructure
**Technology**: Go + TOTP library

**Responsibilities**:
- TOTP seed generation and registration
- TOTP code validation (30-second windows, ±1 tolerance)
- Backup codes generation

**Interface**:
```go
type TOTPProvider interface {
    GenerateSeed(ctx context.Context, userID, tenantID uuid.UUID) (seed string, qrCode []byte, error)
    ValidateCode(ctx context.Context, userID, tenantID uuid.UUID, code string) (bool, error)
    GenerateBackupCodes(ctx context.Context, userID, tenantID uuid.UUID) ([]string, error)
}
```

**Dependencies**:
- TOTP library (e.g., pquerna/otp)
- Database (store TOTP seeds)
- QR code generator

**Shared Across Use Cases**: UC-002

---

### 13. WebAuthnProvider

**Type**: Auth Provider
**Layer**: Infrastructure
**Technology**: Go + WebAuthn library

**Responsibilities**:
- WebAuthn credential registration
- WebAuthn challenge generation
- WebAuthn assertion validation (FIDO2/U2F)

**Interface**:
```go
type WebAuthnProvider interface {
    BeginRegistration(ctx context.Context, userID, tenantID uuid.UUID) (challenge []byte, error)
    FinishRegistration(ctx context.Context, userID, tenantID uuid.UUID, credential []byte) error
    BeginAuthentication(ctx context.Context, userID, tenantID uuid.UUID) (challenge []byte, error)
    FinishAuthentication(ctx context.Context, userID, tenantID uuid.UUID, assertion []byte) (bool, error)
}
```

**Dependencies**:
- WebAuthn library (e.g., duo-labs/webauthn)
- Database (store public keys)
- Cryptographic nonce generator

**Shared Across Use Cases**: UC-002

---

### 14. SAMLProvider

**Type**: Auth Provider
**Layer**: Infrastructure
**Technology**: Go + SAML library

**Responsibilities**:
- SAML AuthnRequest generation
- SAML Response validation (signature, audience, expiry)
- User attribute extraction from SAML assertion
- JIT provisioning via SAML attributes

**Interface**:
```go
type SAMLProvider interface {
    GenerateAuthnRequest(ctx context.Context, tenantID uuid.UUID) (string, error)
    ValidateResponse(ctx context.Context, samlResponse string, tenantID uuid.UUID) (*SAMLAssertion, error)
    ExtractAttributes(assertion *SAMLAssertion) (map[string]interface{}, error)
}

type SAMLAssertion struct {
    NameID     string
    Email      string
    Attributes map[string]string
    Groups     []string
}
```

**Dependencies**:
- SAML library (e.g., crewjam/saml)
- IdP metadata store (per tenant)
- XML signature validator

**Shared Across Use Cases**: UC-003

---

### 15. OIDCProvider

**Type**: Auth Provider
**Layer**: Infrastructure
**Technology**: Go + OIDC library

**Responsibilities**:
- OIDC authorization request generation
- OIDC token exchange (code → access token + ID token)
- ID token validation (signature, issuer, audience)
- User profile fetching from userinfo endpoint

**Interface**:
```go
type OIDCProvider interface {
    GenerateAuthzURL(ctx context.Context, tenantID uuid.UUID) (string, error)
    ExchangeCode(ctx context.Context, code string, tenantID uuid.UUID) (*OIDCTokens, error)
    ValidateIDToken(ctx context.Context, idToken string, tenantID uuid.UUID) (*OIDCClaims, error)
    FetchUserProfile(ctx context.Context, accessToken string, tenantID uuid.UUID) (map[string]interface{}, error)
}

type OIDCTokens struct {
    AccessToken  string
    IDToken      string
    RefreshToken string
}

type OIDCClaims struct {
    Subject string
    Email   string
    Name    string
}
```

**Dependencies**:
- OIDC library (e.g., coreos/go-oidc)
- IdP configuration store (per tenant)
- JWT validator

**Shared Across Use Cases**: UC-003

---

### 16. LDAPClient

**Type**: External Client
**Layer**: Infrastructure
**Technology**: Go + LDAP library

**Responsibilities**:
- LDAP connection and binding
- User and group querying (full sync, delta sync)
- Attribute mapping (LDAP ↔ User model)
- Nested group resolution (max depth 5)

**Interface**:
```go
type LDAPClient interface {
    Connect(ctx context.Context, config LDAPConfig) error
    QueryUsers(ctx context.Context, baseDN string, filters LDAPFilters) ([]*LDAPUser, error)
    QueryGroups(ctx context.Context, baseDN string) ([]*LDAPGroup, error)
    QueryDelta(ctx context.Context, baseDN string, lastSyncTime time.Time) ([]*LDAPUser, error)
    ResolveNestedGroups(ctx context.Context, groupDN string, maxDepth int) ([]string, error)
}

type LDAPUser struct {
    DN              string
    UID             string
    Email           string
    DisplayName     string
    MemberOf        []string
    Attributes      map[string]string
    ModifyTimestamp time.Time
}
```

**Dependencies**:
- LDAP library (e.g., go-ldap/ldap)
- LDAP server configuration (per tenant)
- Attribute mapping configuration

**Shared Across Use Cases**: UC-012

---

### 17. SCIMHandler

**Type**: External Client
**Layer**: Infrastructure
**Technology**: Go + SCIM 2.0 implementation

**Responsibilities**:
- SCIM 2.0 protocol implementation (RFC 7643, 7644)
- SCIM User resource handling (POST, GET, PATCH, DELETE)
- SCIM Group resource handling
- SCIM bulk operations
- Attribute mapping (SCIM ↔ User model)

**Interface**:
```go
type SCIMHandler interface {
    CreateUser(ctx context.Context, scimUser *SCIMUser) (*SCIMUser, error)
    GetUser(ctx context.Context, userID string) (*SCIMUser, error)
    UpdateUser(ctx context.Context, userID string, patchOps []PatchOperation) (*SCIMUser, error)
    DeleteUser(ctx context.Context, userID string) error
    CreateGroup(ctx context.Context, scimGroup *SCIMGroup) (*SCIMGroup, error)
    BulkOperation(ctx context.Context, bulkRequest *BulkRequest) (*BulkResponse, error)
}

type SCIMUser struct {
    ID         string
    UserName   string
    Name       SCIMName
    Emails     []SCIMEmail
    Active     bool
    Groups     []SCIMGroupMembership
    Attributes map[string]interface{}
}
```

**Dependencies**:
- UserRepository
- RoleRepository
- SCIM attribute mapper
- Bearer token validator

**Shared Across Use Cases**: UC-011

---

## Component Dependencies Graph

```mermaid
graph TD
    %% Domain Layer
    User[User Entity] --> UserRepo[UserRepository]
    Role[Role Entity] --> RoleRepo[RoleRepository]
    Scope[Scope Entity] --> ScopeRepo[ScopeRepository]
    Session[Session Entity] --> SessionRepo[SessionRepository]
    AuditLog[AuditLogEntry Entity] --> AuditRepo[AuditRepository]

    %% Application Layer Services
    UserRepo --> UserService[UserService]
    RoleRepo --> RoleService[RoleService]
    UserRepo --> AuthNService[AuthenticationService]
    RoleRepo --> AuthZService[AuthorizationService]
    ScopeRepo --> AuthZService
    SessionRepo --> SessionService[SessionService]

    %% Infrastructure - Auth Providers
    MagicLink[MagicLinkProvider] --> AuthNService
    TOTP[TOTPProvider] --> AuthNService
    WebAuthn[WebAuthnProvider] --> AuthNService
    SAML[SAMLProvider] --> AuthNService
    OIDC[OIDCProvider] --> AuthNService

    %% Infrastructure - External Clients
    UserRepo --> SCIM[SCIMHandler]
    RoleRepo --> SCIM
    UserRepo --> LDAP[LDAPClient]

    %% Cross-cutting
    AuditRepo --> UserService
    AuditRepo --> RoleService
    AuditRepo --> AuthZService
    AuditRepo --> AuthNService
    AuditRepo --> SessionService

    %% Cache
    Redis[(Redis Cache)] --> AuthZService
    Redis --> SessionRepo
```

---

## Shared Components

### AuthorizationService (Critical Path)
**Used By**: UC-005 (RBAC), UC-007 (ABAC), UC-008 (Tenant Isolation)

**Why Shared**:
- Central to all access control decisions
- Performance critical (<50ms P99)
- Caching strategy shared across use cases

**Implementation Priority**: Phase 1 (foundational)

**Performance Requirements**:
- RBAC: <50ms P99 latency
- ABAC: <100ms P99 latency
- Cache hit ratio: >90%
- Supports 250k users at scale

---

### AuditRepository (Cross-Cutting)
**Used By**: All use cases

**Why Shared**:
- Compliance and audit trail for all operations
- Append-only with cryptographic signatures
- Immutable (no UPDATE/DELETE)

**Implementation Priority**: Phase 1 (foundational)

**Performance Requirements**:
- Write latency: <10ms P99
- Query latency: <5 seconds for 90-day range
- Retention: 7 years
- Integrity: HMAC-SHA256 signatures

---

### UserRepository (Foundation)
**Used By**: UC-001, UC-002, UC-003, UC-004, UC-010, UC-011, UC-012

**Why Shared**:
- Foundation for all user-related operations
- Multi-tenant isolation via RLS
- High-frequency access (authorization checks)

**Implementation Priority**: Phase 1 (foundational)

**Performance Requirements**:
- Create: <100ms P95
- FindByEmail: <50ms P95
- BulkCreate: 1000 users in <30 seconds
- Tenant isolation: Zero cross-tenant leaks

---

## Component Implementation Order

### Phase 1 (Weeks 1-3)

**Week 1**:
1. User (domain model)
2. UserRepository (PostgreSQL + RLS)
3. AuditRepository (append-only)
4. TenantContextMiddleware

**Week 2**:
5. Role (domain model)
6. RoleRepository
7. UserService
8. MagicLinkProvider
9. TOTPProvider
10. WebAuthnProvider
11. AuthenticationService

**Week 3**:
12. SAMLProvider
13. OIDCProvider
14. SessionRepository (Redis)
15. SessionService
16. RoleService
17. AuthorizationService (RBAC only)

### Phase 2 (Weeks 4-5)

**Week 4**:
18. Scope (domain model)
19. ScopeRepository
20. Refactor AuthorizationService (RBAC + ABAC)
21. BulkOperationService

**Week 5**:
22. SessionService enhancements
23. BulkUserHandler

### Phase 3 (Weeks 6-7)

**Week 6**:
24. SCIMHandler
25. LDAPClient

**Week 7**:
26. AuditQueryService
27. ComplianceReportService

### Phase 4 (Weeks 8-9)

**Week 8**:
28. CertificationService
29. AIRecommendationEngine

**Week 9**:
30. ExplainabilityService
31. AnomalyDetectionService

---

## Testing Strategy per Component

### Repository Components
**Test Types**:
- Unit tests with mock database
- Integration tests with test database (PostgreSQL/Redis)
- Contract tests for interface compliance

**Example (UserRepository)**:
```go
// Unit test
func TestUserRepository_Create_EmailUniqueness(t *testing.T)

// Integration test
func TestUserRepository_Create_RLSEnforcement(t *testing.T)

// Contract test
func TestUserRepository_ImplementsInterface(t *testing.T)
```

### Service Components
**Test Types**:
- Unit tests with mock repositories
- Integration tests with real repositories + test database
- E2E tests for use case flows

**Example (AuthorizationService)**:
```go
// Unit test
func TestAuthorizationService_RBAC_DenyByDefault(t *testing.T)

// Integration test
func TestAuthorizationService_RBAC_CacheHit(t *testing.T)

// Performance test
func TestAuthorizationService_RBAC_Latency(t *testing.T) // <50ms P99
```

### Auth Provider Components
**Test Types**:
- Unit tests with mock external services
- Integration tests with real IdP (test environment)
- E2E tests for authentication flows

**Example (SAMLProvider)**:
```go
// Unit test
func TestSAMLProvider_ValidateSignature(t *testing.T)

// Integration test (with mock IdP)
func TestSAMLProvider_EndToEndFlow(t *testing.T)
```

---

## Component Metrics and Monitoring

### Performance Metrics per Component

**AuthorizationService**:
- `authz.latency` (P50, P95, P99) - Target: <50ms P99 (RBAC), <100ms P99 (ABAC)
- `authz.cache_hit_ratio` - Target: >90%
- `authz.decisions_total` (counter, labeled by decision: allow/deny)

**UserRepository**:
- `user.create.latency` (P95) - Target: <100ms
- `user.query.latency` (P95) - Target: <50ms
- `user.bulk_create.latency` - Target: <30s for 1000 users

**SessionRepository**:
- `session.create.latency` (P95) - Target: <50ms
- `session.refresh.latency` (P95) - Target: <100ms
- `session.active_count` (gauge) - Alert if >5 per user

**AuditRepository**:
- `audit.write.latency` (P99) - Target: <10ms
- `audit.query.latency` (P95) - Target: <5s for 90-day range
- `audit.log_count` (counter)

---

## Configuration Management per Component

### UserRepository
```yaml
database:
  host: postgres.example.com
  port: 5432
  database: oneops_iam
  max_connections: 100
  connection_timeout: 30s
```

### SessionRepository
```yaml
redis:
  host: redis.example.com
  port: 6379
  db: 0
  max_connections: 50
  session_ttl: 7d
  access_token_ttl: 1h
```

### SAMLProvider
```yaml
saml:
  tenant_id: acme-corp
  idp_metadata_url: https://idp.example.com/metadata
  sp_entity_id: https://oneops.example.com
  assertion_consumer_service_url: https://oneops.example.com/auth/saml/acs
  metadata_refresh_interval: 24h
```

### LDAPClient
```yaml
ldap:
  tenant_id: acme-corp
  server_url: ldaps://ldap.example.com:636
  bind_dn: cn=admin,dc=example,dc=com
  bind_password: secret
  base_dn: ou=users,dc=example,dc=com
  sync_schedule: "0 2 * * *" # Daily at 2 AM
```

---

*Generated from plan.md component catalog*
*Use case-driven planning approach applied*
*Total Components: 17 | Shared Components: 3 (AuthorizationService, AuditRepository, UserRepository)*
