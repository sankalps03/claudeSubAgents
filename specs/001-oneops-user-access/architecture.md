# System Architecture: OneOps User & Access Management

**Feature**: 001-oneops-user-access
**Date**: 2025-10-07
**Architecture Pattern**: Hexagonal Architecture (Ports & Adapters)
**Technology Stack**: Go 1.21+, PostgreSQL 15+, Redis 7+

---

## Table of Contents

1. [System Architecture Diagram](#system-architecture-diagram)
2. [Technology Stack Rationale](#technology-stack-rationale)
3. [Communication Patterns](#communication-patterns)
4. [Data Flow Diagrams](#data-flow-diagrams)
5. [Security Architecture](#security-architecture)
6. [Layer Architecture](#layer-architecture)
7. [Component Interaction Patterns](#component-interaction-patterns)
8. [Performance Architecture](#performance-architecture)
9. [Deployment Architecture](#deployment-architecture)

---

## System Architecture Diagram

### High-Level System Architecture

```mermaid
graph TB
    subgraph "External Systems"
        IdP[Identity Provider<br/>Okta/Azure AD/OneLogin]
        LDAP[LDAP/Active Directory]
        Email[Email Service SMTP]
    end

    subgraph "Interface Layer - HTTP API"
        UserAPI[User API Handler]
        RoleAPI[Role API Handler]
        AuthAPI[Authentication API Handler]
        AuthzAPI[Authorization API Handler]
        SessionAPI[Session API Handler]
        SCIMAPI[SCIM API Handler]
        AuditAPI[Audit API Handler]
        Middleware[Tenant Context Middleware]
    end

    subgraph "Application Layer - Services"
        UserSvc[UserService]
        RoleSvc[RoleService]
        AuthNSvc[AuthenticationService]
        AuthZSvc[AuthorizationService]
        SessionSvc[SessionService]
        BulkSvc[BulkOperationService]
        CertSvc[CertificationService]
        AISvc[AI Recommendation Service]
    end

    subgraph "Domain Layer - Entities"
        User[User Entity]
        Role[Role Entity]
        Scope[Scope Entity]
        Session[Session Entity]
        Audit[AuditLogEntry Entity]
    end

    subgraph "Infrastructure Layer - Auth Providers"
        MagicLink[MagicLinkProvider]
        TOTP[TOTPProvider]
        WebAuthn[WebAuthnProvider]
        SAML[SAMLProvider]
        OIDC[OIDCProvider]
    end

    subgraph "Infrastructure Layer - Repositories"
        UserRepo[(UserRepository<br/>PostgreSQL)]
        RoleRepo[(RoleRepository<br/>PostgreSQL)]
        ScopeRepo[(ScopeRepository<br/>PostgreSQL)]
        SessionRepo[(SessionRepository<br/>Redis)]
        AuditRepo[(AuditRepository<br/>PostgreSQL)]
    end

    subgraph "Infrastructure Layer - External Clients"
        LDAPClient[LDAP Client]
        EmailClient[Email Client]
    end

    subgraph "Data Layer"
        PostgreSQL[(PostgreSQL 15+<br/>with RLS)]
        Redis[(Redis 7+<br/>Cache & Sessions)]
    end

    %% External to Interface
    IdP --> AuthAPI
    LDAP --> LDAPClient
    Email <--> EmailClient

    %% Interface to Application
    UserAPI --> UserSvc
    RoleAPI --> RoleSvc
    AuthAPI --> AuthNSvc
    AuthzAPI --> AuthZSvc
    SessionAPI --> SessionSvc
    SCIMAPI --> UserSvc
    AuditAPI --> AuditRepo
    Middleware --> UserSvc
    Middleware --> RoleSvc
    Middleware --> AuthNSvc
    Middleware --> AuthZSvc

    %% Application to Domain
    UserSvc --> User
    RoleSvc --> Role
    AuthZSvc --> Scope
    SessionSvc --> Session
    UserSvc --> Audit

    %% Application to Auth Providers
    AuthNSvc --> MagicLink
    AuthNSvc --> TOTP
    AuthNSvc --> WebAuthn
    AuthNSvc --> SAML
    AuthNSvc --> OIDC

    %% Application to Repositories
    UserSvc --> UserRepo
    RoleSvc --> RoleRepo
    AuthZSvc --> ScopeRepo
    SessionSvc --> SessionRepo
    UserSvc --> AuditRepo
    RoleSvc --> AuditRepo
    AuthNSvc --> AuditRepo
    AuthZSvc --> AuditRepo

    %% Auth Providers to External
    MagicLink --> EmailClient
    SAML --> IdP
    OIDC --> IdP

    %% Application to External Clients
    BulkSvc --> LDAPClient
    UserSvc --> EmailClient

    %% Repositories to Data
    UserRepo --> PostgreSQL
    RoleRepo --> PostgreSQL
    ScopeRepo --> PostgreSQL
    AuditRepo --> PostgreSQL
    SessionRepo --> Redis
    AuthZSvc --> Redis
```

### Component Distribution Across Layers

```mermaid
graph LR
    subgraph "Domain Layer"
        D1[User]
        D2[Role]
        D3[Scope]
        D4[Session]
        D5[AuditLogEntry]
    end

    subgraph "Application Layer"
        A1[UserService]
        A2[RoleService]
        A3[AuthenticationService]
        A4[AuthorizationService]
        A5[SessionService]
        A6[BulkOperationService]
        A7[CertificationService]
        A8[AI Recommendation Service]
    end

    subgraph "Infrastructure Layer"
        I1[UserRepository]
        I2[RoleRepository]
        I3[ScopeRepository]
        I4[SessionRepository]
        I5[AuditRepository]
        I6[MagicLinkProvider]
        I7[TOTPProvider]
        I8[WebAuthnProvider]
        I9[SAMLProvider]
        I10[OIDCProvider]
        I11[LDAPClient]
        I12[SCIMHandler]
    end

    subgraph "Interface Layer"
        IF1[UserHandler]
        IF2[RoleHandler]
        IF3[AuthHandler]
        IF4[AuthzHandler]
        IF5[SessionHandler]
        IF6[AuditHandler]
        IF7[TenantContextMiddleware]
    end

    D1 --> A1
    D2 --> A2
    D3 --> A4
    D4 --> A5
    D5 --> A1

    A1 --> I1
    A2 --> I2
    A4 --> I3
    A5 --> I4
    A1 --> I5

    A3 --> I6
    A3 --> I7
    A3 --> I8
    A3 --> I9
    A3 --> I10

    IF1 --> A1
    IF2 --> A2
    IF3 --> A3
    IF4 --> A4
    IF5 --> A5
    IF6 --> I5
    IF7 --> A1
```

---

## Technology Stack Rationale

### Why PostgreSQL 15+ with Row-Level Security?

**Decision**: Use PostgreSQL as the primary database for all IAM data.

**Rationale**:
1. **ACID Compliance**: IAM requires strong consistency for security-critical operations (user creation, role assignment, permission checks). PostgreSQL provides full ACID guarantees.
2. **Row-Level Security (RLS)**: Multi-tenant isolation enforced at the database level prevents cross-tenant data access even if application code has bugs. RLS policies are immutable (cannot be disabled by application).
3. **JSONB Support**: Extensible user profiles and audit log snapshots stored as JSONB for schema flexibility without sacrificing query performance.
4. **Advanced Indexing**: Supports B-tree, GIN, and partial indexes for optimizing permission queries (user_roles joins, audit log filtering).
5. **Mature Ecosystem**: Battle-tested in enterprise IAM systems, extensive Go driver support (pgx, pq).

**Alternative Considered**: In-memory database
- **Rejected**: No persistence, no ACID guarantees, unsuitable for security-critical IAM data.

**Performance Characteristics**:
- User creation: <100ms P95 (including RLS enforcement)
- Permission query: <50ms P99 (with proper indexing)
- Audit log append: <10ms P99 (append-only table)

**Configuration**:
```yaml
database:
  host: postgres.example.com
  port: 5432
  database: oneops_iam
  max_connections: 100
  connection_timeout: 30s
  statement_timeout: 5s
  rls_enabled: true
```

---

### Why Redis 7+ for Caching and Sessions?

**Decision**: Use Redis for distributed caching and session storage.

**Rationale**:
1. **Sub-millisecond Latency**: Authorization cache hits require <5ms response time to meet <50ms P99 latency target.
2. **TTL Support**: Automatic expiration for sessions (7 days) and authorization cache (5 minutes RBAC, 1 minute ABAC).
3. **Atomic Operations**: SETEX, EXPIRE, DEL ensure race-condition-free session management.
4. **Distributed Architecture**: Supports multi-instance deployment with Redis Cluster for high availability.
5. **Revocation Lists**: Efficiently stores revoked tokens with automatic expiry (TTL = token expiry).

**Alternative Considered**: PostgreSQL for sessions
- **Rejected**: Too slow for sub-50ms authorization latency, lacks built-in TTL, requires manual cleanup jobs.

**Performance Characteristics**:
- Cache read: <1ms P99
- Session create: <2ms P99
- Authorization cache hit: <5ms P99
- Cache hit ratio target: >90%

**Configuration**:
```yaml
redis:
  host: redis.example.com
  port: 6379
  db: 0
  max_connections: 50
  session_ttl: 168h # 7 days
  authz_cache_ttl_rbac: 5m
  authz_cache_ttl_abac: 1m
```

---

### Why Hexagonal Architecture (Ports & Adapters)?

**Decision**: Use Hexagonal Architecture to separate business logic from infrastructure.

**Rationale**:
1. **Testability**: Domain logic and application services can be unit tested without database, HTTP, or external services. Repositories and providers are interfaces with mock implementations.
2. **Technology Independence**: Changing from PostgreSQL to another database (e.g., CockroachDB) only requires new repository implementation, not service refactoring.
3. **Clear Boundaries**: Domain layer contains only business rules (user lifecycle, permission evaluation). Infrastructure layer handles I/O (database, HTTP, LDAP).
4. **Parallel Development**: Teams can work on different layers simultaneously (API handlers, service logic, repository implementation).

**Layer Responsibilities**:
- **Domain Layer**: Entities (User, Role, Scope), value objects (Permission, TenantContext), business rules (validation, lifecycle).
- **Application Layer**: Services (UserService, AuthorizationService), use case orchestration, transaction management.
- **Infrastructure Layer**: Repositories (PostgreSQL, Redis), auth providers (SAML, OIDC), external clients (LDAP, Email).
- **Interface Layer**: HTTP handlers, middleware, request/response DTOs, OpenAPI schemas.

**Dependency Rule**: Dependencies flow inward (Interface → Application → Domain). Domain layer has zero dependencies on outer layers.

---

### Why Synchronous HTTP/REST over Async Messaging?

**Decision**: Use synchronous HTTP/REST for all IAM operations, no event-driven architecture (no NATS/Kafka).

**Rationale**:
1. **Latency Requirements**: Authorization checks must complete in <50ms P99. Adding message broker latency (10-50ms) and asynchronous processing violates this requirement.
2. **Request/Response Semantics**: IAM operations are inherently synchronous (user logs in, gets token immediately; permission check returns allow/deny immediately).
3. **Consistency**: User creation must return user_id to caller synchronously for immediate role assignment. Async provisioning creates race conditions.
4. **Simplicity**: No need for event schema versioning, no consumer lag monitoring, no message ordering concerns.

**Alternative Considered**: Event-driven with NATS
- **Rejected**: Adds latency (50-100ms), complicates authorization flow, unsuitable for sub-50ms requirement.

**When Async is Used**:
- **Email notifications**: Fire-and-forget (failure does not block user creation).
- **Bulk operations**: Background job for processing 1000+ users (job status tracked via polling).
- **LDAP sync**: Scheduled job (daily/hourly), not real-time.

**Performance Characteristics**:
- Authorization latency budget: 50ms total (5ms cache, 20ms DB query, 10ms RBAC eval, 15ms network)
- User creation latency budget: 100ms total (30ms validation, 40ms DB insert, 20ms audit log, 10ms network)

---

## Communication Patterns

### Synchronous HTTP/REST

**All API operations are synchronous request/response**:

```mermaid
sequenceDiagram
    participant Client
    participant API Handler
    participant Service
    participant Repository
    participant Database

    Client->>API Handler: POST /v1/users
    API Handler->>Service: CreateUser(input)
    Service->>Repository: Create(user)
    Repository->>Database: INSERT INTO users
    Database-->>Repository: user_id
    Repository-->>Service: user
    Service-->>API Handler: user
    API Handler-->>Client: 201 Created (user)
```

**Latency Targets**:
- User CRUD: <100ms P95
- Authentication: <2 seconds P95 (includes external IdP roundtrip)
- Authorization (RBAC): <50ms P99
- Authorization (ABAC): <100ms P99
- Session refresh: <100ms P95

---

### Authorization Cache Invalidation Strategy

**Problem**: When user roles change, cached authorization decisions become stale.

**Solution**: Proactive cache invalidation on role assignment/revocation.

```mermaid
sequenceDiagram
    participant Admin
    participant RoleService
    participant RoleRepository
    participant Redis
    participant Database

    Admin->>RoleService: AssignRole(userID, roleID)
    RoleService->>RoleRepository: AssignToUser(userID, roleID)
    RoleRepository->>Database: INSERT INTO user_roles
    Database-->>RoleRepository: OK
    RoleRepository-->>RoleService: OK
    RoleService->>Redis: DELETE authz:user:{userID}:*
    Redis-->>RoleService: OK
    RoleService-->>Admin: Success
```

**Cache Key Pattern**:
- RBAC: `authz:rbac:{tenant_id}:{user_id}:{permission}`
- ABAC: `authz:abac:{tenant_id}:{user_id}:{permission}:{attr_hash}`

**Cache TTL**:
- RBAC: 5 minutes (roles change infrequently)
- ABAC: 1 minute (attributes change more frequently)

**Invalidation Events**:
- User role assigned → Delete all keys matching `authz:*:{user_id}:*`
- User role revoked → Delete all keys matching `authz:*:{user_id}:*`
- User deactivated → Delete all keys matching `authz:*:{user_id}:*`
- Role permissions modified → Delete all keys matching `authz:*:*:{permission}` (expensive, rare)

---

### Session Management Pattern

**Session Lifecycle**:

```mermaid
stateDiagram-v2
    [*] --> Active: User Authenticates
    Active --> Active: Refresh Token (rotation)
    Active --> Revoked: User Logs Out
    Active --> Revoked: Admin Revokes
    Active --> Expired: TTL Expires (7 days)
    Revoked --> [*]
    Expired --> [*]
```

**Refresh Token Rotation**:
1. User sends refresh token to `/v1/auth/refresh`
2. System validates refresh token (not expired, not revoked)
3. System generates new access token (1 hour TTL)
4. System generates new refresh token (7 days TTL)
5. System adds old refresh token to revocation list (TTL = old token expiry)
6. System returns new access token + new refresh token
7. Old refresh token is now invalid (single-use)

**Why Rotation?**
- Prevents stolen refresh tokens from being reused indefinitely.
- If refresh token is compromised, attacker can only use it once before victim's next refresh invalidates it.

---

## Data Flow Diagrams

### User Registration Flow (UC-001)

```mermaid
sequenceDiagram
    participant Admin
    participant UserAPI
    participant UserService
    participant UserRepository
    participant AuditRepository
    participant EmailService
    participant PostgreSQL

    Admin->>UserAPI: POST /v1/users {email, display_name}
    UserAPI->>UserService: CreateUser(input)
    UserService->>UserService: ValidateUserInput(input)
    UserService->>UserRepository: FindByEmail(email, tenant_id)
    UserRepository->>PostgreSQL: SELECT * FROM users WHERE email=? AND tenant_id=?
    PostgreSQL-->>UserRepository: NULL (not found)
    UserRepository-->>UserService: nil, ErrNotFound
    UserService->>UserService: Create User entity (user_id=UUID, status=inactive)
    UserService->>UserRepository: Create(user)
    UserRepository->>PostgreSQL: INSERT INTO users (user_id, tenant_id, email, ...)
    PostgreSQL-->>UserRepository: user_id
    UserRepository-->>UserService: user
    UserService->>AuditRepository: Create(AuditLogEntry{action: user.create})
    AuditRepository->>PostgreSQL: INSERT INTO audit_logs
    PostgreSQL-->>AuditRepository: log_id
    AuditRepository-->>UserService: log
    UserService->>EmailService: SendWelcome(user.email) [async]
    EmailService-->>UserService: OK (or log error)
    UserService-->>UserAPI: user
    UserAPI-->>Admin: 201 Created (user)
```

**Performance**:
- Total latency: <100ms P95 (excluding email send)
- Email send is fire-and-forget (does not block response)

**Error Cases**:
- Email already exists → 409 Conflict (at FindByEmail step)
- Invalid email format → 400 Bad Request (at ValidateUserInput step)
- Database failure → 500 Internal Server Error (retry)

---

### Passwordless Authentication Flow (UC-002)

**Magic Link Flow**:

```mermaid
sequenceDiagram
    participant User
    participant AuthAPI
    participant AuthNService
    participant MagicLinkProvider
    participant EmailService
    participant Redis
    participant UserRepository
    participant SessionRepository

    User->>AuthAPI: POST /v1/auth/magic-link {email}
    AuthAPI->>AuthNService: AuthenticateWithMagicLink(email, tenant_id)
    AuthNService->>UserRepository: FindByEmail(email, tenant_id)
    UserRepository-->>AuthNService: user
    AuthNService->>MagicLinkProvider: GenerateLink(user.user_id, tenant_id, email)
    MagicLinkProvider->>MagicLinkProvider: Generate token (crypto/rand)
    MagicLinkProvider->>Redis: SETEX magic_link:{token} {user_id, tenant_id} 900 (15 min)
    Redis-->>MagicLinkProvider: OK
    MagicLinkProvider->>EmailService: SendEmail(email, link)
    EmailService-->>MagicLinkProvider: OK
    MagicLinkProvider-->>AuthNService: link
    AuthNService-->>AuthAPI: OK
    AuthAPI-->>User: 200 OK {message: "Check your email"}

    Note over User: User clicks link in email

    User->>AuthAPI: GET /v1/auth/magic-link/verify?token={token}
    AuthAPI->>AuthNService: ValidateMagicLink(token)
    AuthNService->>MagicLinkProvider: ValidateToken(token)
    MagicLinkProvider->>Redis: GET magic_link:{token}
    Redis-->>MagicLinkProvider: {user_id, tenant_id}
    MagicLinkProvider->>Redis: DEL magic_link:{token} (single-use)
    Redis-->>MagicLinkProvider: OK
    MagicLinkProvider-->>AuthNService: user_id, tenant_id
    AuthNService->>SessionRepository: Create(session{user_id, access_token, refresh_token})
    SessionRepository->>Redis: SETEX session:{session_id} {...} 604800 (7 days)
    Redis-->>SessionRepository: OK
    SessionRepository-->>AuthNService: session
    AuthNService-->>AuthAPI: session
    AuthAPI-->>User: 200 OK {access_token, refresh_token}
```

**Performance**:
- Magic link generation: <500ms P95 (includes email send)
- Token validation: <100ms P95 (Redis lookup + session creation)

**Security**:
- Magic link token: 256-bit random (crypto/rand)
- Single-use: Token deleted from Redis after first use
- Expiry: 15 minutes TTL
- Rate limiting: Max 5 magic link requests per email per hour

---

### SSO Authentication Flow (UC-003)

**SAML Flow**:

```mermaid
sequenceDiagram
    participant User
    participant AuthAPI
    participant SAMLProvider
    participant IdP[Identity Provider]
    participant AuthNService
    participant UserRepository
    participant SessionRepository

    User->>AuthAPI: GET /v1/auth/saml/login
    AuthAPI->>SAMLProvider: GenerateAuthnRequest(tenant_id)
    SAMLProvider-->>AuthAPI: saml_request (signed)
    AuthAPI-->>User: 302 Redirect to IdP with saml_request

    User->>IdP: SAML AuthnRequest
    IdP->>IdP: User authenticates
    IdP->>IdP: Generate SAML Response (signed assertion)
    IdP-->>User: 302 Redirect to /v1/auth/saml/acs with SAML Response

    User->>AuthAPI: POST /v1/auth/saml/acs {saml_response}
    AuthAPI->>SAMLProvider: ValidateResponse(saml_response, tenant_id)
    SAMLProvider->>SAMLProvider: Validate signature (IdP public key)
    SAMLProvider->>SAMLProvider: Validate audience, expiry
    SAMLProvider->>SAMLProvider: Extract attributes (email, name, groups)
    SAMLProvider-->>AuthAPI: assertion{email, attributes}
    AuthAPI->>AuthNService: AuthenticateWithSAML(assertion)
    AuthNService->>UserRepository: FindByEmail(email, tenant_id)
    alt User exists
        UserRepository-->>AuthNService: user
    else JIT Provisioning enabled
        AuthNService->>UserRepository: Create(user{email, attributes})
        UserRepository-->>AuthNService: user (newly created)
    end
    AuthNService->>SessionRepository: Create(session)
    SessionRepository-->>AuthNService: session
    AuthNService-->>AuthAPI: session
    AuthAPI-->>User: 200 OK {access_token, refresh_token}
```

**Performance**:
- Total SSO flow: <3 seconds P95 (includes IdP roundtrip)
- SAML validation: <200ms P95
- JIT provisioning: <500ms P95 (if user creation needed)

**Security**:
- SAML assertion signature validated with IdP public key
- Assertion expiry validated (max 5 minutes)
- Audience restriction validated (SP entity ID)
- Replay protection via assertion ID cache (5-minute TTL)

---

### Authorization Flow (UC-005 RBAC, UC-007 ABAC)

**RBAC Authorization Check**:

```mermaid
sequenceDiagram
    participant App
    participant AuthzAPI
    participant AuthZService
    participant Redis
    participant RoleRepository
    participant AuditRepository
    participant PostgreSQL

    App->>AuthzAPI: POST /v1/authz/check {user_id, permission}
    AuthzAPI->>AuthZService: Authorize(user_id, tenant_id, permission)
    AuthZService->>Redis: GET authz:rbac:{tenant_id}:{user_id}:{permission}
    alt Cache hit
        Redis-->>AuthZService: {allowed: true}
        AuthZService->>AuditRepository: Create(AuditLogEntry{action: authz.check, decision: allow})
        AuditRepository-->>AuthZService: OK
        AuthZService-->>AuthzAPI: {allowed: true}
    else Cache miss
        Redis-->>AuthZService: NULL
        AuthZService->>RoleRepository: FindByUserID(user_id, tenant_id)
        RoleRepository->>PostgreSQL: SELECT roles.* FROM roles JOIN user_roles ...
        PostgreSQL-->>RoleRepository: [role1, role2]
        RoleRepository-->>AuthZService: [role1, role2]
        AuthZService->>AuthZService: Evaluate: ANY role has permission?
        alt Permission granted
            AuthZService->>Redis: SETEX authz:rbac:{tenant_id}:{user_id}:{permission} {allowed: true} 300
            Redis-->>AuthZService: OK
            AuthZService->>AuditRepository: Create(AuditLogEntry{decision: allow})
            AuditRepository-->>AuthZService: OK
            AuthZService-->>AuthzAPI: {allowed: true}
        else Permission denied
            AuthZService->>Redis: SETEX authz:rbac:{tenant_id}:{user_id}:{permission} {allowed: false} 300
            Redis-->>AuthZService: OK
            AuthZService->>AuditRepository: Create(AuditLogEntry{decision: deny})
            AuditRepository-->>AuthZService: OK
            AuthZService-->>AuthzAPI: {allowed: false}
        end
    end
    AuthzAPI-->>App: {allowed: true/false}
```

**Performance**:
- Cache hit: <5ms P99 (Redis lookup + audit log)
- Cache miss: <50ms P99 (DB query + RBAC eval + cache write + audit log)
- Cache hit ratio target: >90%

**ABAC Authorization Check** (extends RBAC):
1. RBAC evaluation first (if RBAC denies, return denied immediately, skip ABAC)
2. If RBAC allows, load scope rules from ScopeRepository
3. Fetch user attributes, resource attributes, contextual attributes
4. Evaluate scope rule conditions (attribute substitution)
5. If ANY scope matches, return allowed
6. Cache decision with attribute-aware key (includes attribute values hash)

**ABAC Performance**:
- Cache hit: <10ms P99
- Cache miss: <100ms P99 (RBAC + scope eval + attribute fetching)
- Cache TTL: 1 minute (shorter due to dynamic attributes)

---

### SCIM Provisioning Flow (UC-011)

```mermaid
sequenceDiagram
    participant IdP[Identity Provider]
    participant SCIMAPI
    participant UserService
    participant UserRepository
    participant RoleRepository
    participant AuditRepository

    IdP->>SCIMAPI: POST /scim/v2/Users {userName, name, emails, groups}
    SCIMAPI->>SCIMAPI: Validate bearer token
    SCIMAPI->>SCIMAPI: Validate SCIM schema (RFC 7643)
    SCIMAPI->>UserService: CreateUser(input{email, display_name})
    UserService->>UserRepository: FindByEmail(email, tenant_id)
    alt User exists
        UserRepository-->>UserService: user, ErrEmailExists
        UserService-->>SCIMAPI: ErrConflict
        SCIMAPI-->>IdP: 409 Conflict {scimType: "uniqueness"}
    else User not found
        UserRepository-->>UserService: nil, ErrNotFound
        UserService->>UserRepository: Create(user)
        UserRepository-->>UserService: user
        UserService->>RoleRepository: BulkAssign(user_id, role_ids) [from SCIM groups]
        RoleRepository-->>UserService: OK
        UserService->>AuditRepository: Create(AuditLogEntry{action: scim.provision})
        AuditRepository-->>UserService: OK
        UserService-->>SCIMAPI: user
        SCIMAPI->>SCIMAPI: Map User to SCIM schema
        SCIMAPI-->>IdP: 201 Created {id, userName, name, meta}
    end
```

**Performance**:
- SCIM user creation: <500ms P95
- SCIM bulk operations: 100 users in <30 seconds

**SCIM Compliance**:
- RFC 7643: SCIM Core Schema
- RFC 7644: SCIM Protocol
- Supported resource types: User, Group
- Supported operations: POST, GET, PUT, PATCH, DELETE, POST /Bulk
- Filtering: userName eq "john.smith@example.com"

---

### LDAP Sync Flow (UC-012)

```mermaid
sequenceDiagram
    participant CronJob
    participant LDAPSyncService
    participant LDAPClient
    participant LDAP[LDAP Server]
    participant UserRepository
    participant RoleRepository
    participant AuditRepository

    CronJob->>LDAPSyncService: SyncUsers(tenant_id, mode: delta)
    LDAPSyncService->>LDAPClient: Connect(ldap_config)
    LDAPClient->>LDAP: Bind(bind_dn, password)
    LDAP-->>LDAPClient: OK
    LDAPClient-->>LDAPSyncService: connection
    LDAPSyncService->>LDAPClient: QueryDelta(base_dn, last_sync_time)
    LDAPClient->>LDAP: SEARCH base_dn FILTER modifyTimestamp >= last_sync_time
    LDAP-->>LDAPClient: [ldap_user1, ldap_user2, ...]
    LDAPClient-->>LDAPSyncService: [ldap_user1, ldap_user2]

    loop For each LDAP user
        LDAPSyncService->>UserRepository: FindByEmail(ldap_user.email, tenant_id)
        alt User exists
            UserRepository-->>LDAPSyncService: user
            LDAPSyncService->>UserRepository: Update(user{display_name, attributes})
            UserRepository-->>LDAPSyncService: OK
        else User not found
            UserRepository-->>LDAPSyncService: nil, ErrNotFound
            LDAPSyncService->>UserRepository: Create(user{email, display_name})
            UserRepository-->>LDAPSyncService: user (created)
        end
        LDAPSyncService->>RoleRepository: BulkAssign(user_id, role_ids) [from LDAP groups]
        RoleRepository-->>LDAPSyncService: OK
    end

    LDAPSyncService->>AuditRepository: Create(AuditLogEntry{action: ldap.sync, summary: {added, updated}})
    AuditRepository-->>LDAPSyncService: OK
    LDAPSyncService-->>CronJob: SyncResult{added: 10, updated: 5}
```

**Performance**:
- Full sync: 10k users in <5 minutes (batch size 100)
- Delta sync: <30 seconds (typically <100 changed users)

**Sync Modes**:
- **Full sync**: Query all users in base DN, create/update all
- **Delta sync**: Query only users with modifyTimestamp >= last_sync_time
- **Scheduled**: Daily full sync (2 AM), hourly delta sync

---

## Security Architecture

### Multi-Tenant Isolation

**Row-Level Security (RLS) Enforcement**:

```sql
-- Enable RLS on all user-data tables
ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_roles ENABLE ROW LEVEL SECURITY;
ALTER TABLE scopes ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_logs ENABLE ROW LEVEL SECURITY;

-- RLS policy: Only return rows matching session tenant_id
CREATE POLICY tenant_isolation ON users
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

CREATE POLICY tenant_isolation ON roles
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

-- ... similar policies for all tables

-- Set tenant context at session start
SET app.tenant_id = '123e4567-e89b-12d3-a456-426614174000';
```

**Middleware Enforcement**:

```go
func TenantContextMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Extract tenant_id from JWT
        tenantID := extractTenantIDFromJWT(r.Header.Get("Authorization"))

        // Validate tenant exists and is active
        tenant, err := tenantRepo.FindByID(r.Context(), tenantID)
        if err != nil || tenant.Status != "active" {
            http.Error(w, "Forbidden", http.StatusForbidden)
            return
        }

        // Inject tenant_id into request context
        ctx := context.WithValue(r.Context(), "tenant_id", tenantID)

        // Set PostgreSQL session variable for RLS
        db.Exec("SET app.tenant_id = $1", tenantID)

        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

**Defense in Depth**:
1. **Layer 1**: JWT validation (tenant_id in claims)
2. **Layer 2**: Middleware validation (tenant exists, active)
3. **Layer 3**: Application logic (tenant_id in all queries)
4. **Layer 4**: Database RLS (immutable, cannot be bypassed)

**MSP Cross-Tenant Access**:
- MSP operators have `msp_operator` role
- Middleware allows tenant_id override for MSP role
- RLS policy allows cross-tenant access for MSP role
- All cross-tenant access audited (audit log: `action: msp.cross_tenant_access`)

---

### Authentication Methods

**1. Passwordless - Magic Link**:
- Token: 256-bit random (crypto/rand)
- Storage: Redis with 15-minute TTL
- Single-use: Token deleted after first use
- Delivery: Email (SMTP with TLS 1.2+)
- Rate limit: 5 requests per email per hour

**2. Passwordless - TOTP**:
- Algorithm: HMAC-SHA1 (RFC 6238)
- Time step: 30 seconds
- Window: ±1 step (90 seconds total)
- Secret: 160-bit random, stored encrypted in database
- QR code: Generated on registration

**3. Passwordless - WebAuthn**:
- Protocol: FIDO2/U2F
- Challenge: Cryptographic nonce (256-bit random)
- Credential: Public key stored in database
- Attestation: Supported (optional)
- User verification: Required

**4. SSO - SAML 2.0**:
- Profile: Web Browser SSO
- Binding: HTTP-POST
- Signature: RSA-SHA256 or ECDSA-SHA256
- Assertion expiry: Max 5 minutes
- Replay protection: Assertion ID cache (5-minute TTL)

**5. SSO - OIDC**:
- Flow: Authorization Code Flow
- Token validation: Signature (RS256/ES256), issuer, audience
- ID token: JWT with claims (sub, email, name)
- Userinfo endpoint: Fetches additional user attributes

---

### Authorization Model (RBAC + ABAC Hybrid)

**RBAC (Role-Based Access Control)**:
- **Roles**: Collections of permissions (e.g., `incident-responder` role has `read:incident`, `update:incident`)
- **Inheritance**: Roles can inherit from parent roles (max depth 5)
- **Assignment**: Users can have multiple roles (union of permissions)
- **Evaluation**: Deny by default, any role grants permission → allow

**ABAC (Attribute-Based Access Control)**:
- **Scopes**: Rules defined using attributes (user, resource, context)
- **Operators**: =, !=, IN, NOT IN, <, >, <=, >=
- **Logical operators**: AND, OR, NOT
- **Example**: `user.department = resource.owner_department AND resource.sensitivity <= user.clearance_level`
- **Evaluation**: RBAC allows first, then ABAC scope rules evaluated

**Hybrid Model**:
1. Check RBAC: Does any user role grant permission?
   - If RBAC denies → Return denied (skip ABAC)
2. If RBAC allows, check ABAC: Do any scope rules match?
   - Fetch user attributes, resource attributes, contextual attributes
   - Evaluate each scope rule
   - If ANY scope matches → Return allowed
   - If NO scopes match → Return denied

**Performance Optimization**:
- Cache RBAC decisions (TTL 5 minutes)
- Cache ABAC decisions with attribute hash (TTL 1 minute)
- Cache key includes attribute values to prevent stale data

---

### Audit Trail (Cryptographic Signatures)

**Audit Log Entry**:
```json
{
  "log_id": "123e4567-e89b-12d3-a456-426614174000",
  "tenant_id": "acme-corp-uuid",
  "timestamp": "2025-10-07T14:32:10Z",
  "actor_user_id": "admin-user-uuid",
  "action": "role.assign",
  "resource_type": "user_role",
  "resource_id": "user-uuid",
  "resource_snapshot": {
    "before": {"roles": ["viewer"]},
    "after": {"roles": ["viewer", "incident-responder"]}
  },
  "signature": "abc123...def456", // HMAC-SHA256
  "metadata": {
    "ip_address": "192.168.1.1",
    "user_agent": "Mozilla/5.0..."
  }
}
```

**Signature Generation**:
```go
func GenerateSignature(entry AuditLogEntry, secret []byte) string {
    // Canonical JSON (sorted keys, no whitespace)
    canonical := canonicalJSON(entry)

    // HMAC-SHA256
    mac := hmac.New(sha256.New, secret)
    mac.Write([]byte(canonical))
    signature := hex.EncodeToString(mac.Sum(nil))

    return signature
}
```

**Integrity Verification**:
```go
func VerifySignature(entry AuditLogEntry, secret []byte) bool {
    storedSignature := entry.Signature
    expectedSignature := GenerateSignature(entry, secret)
    return hmac.Equal([]byte(storedSignature), []byte(expectedSignature))
}
```

**Immutability**:
- Append-only table (UPDATE/DELETE blocked by database trigger)
- Signatures prevent tampering (any modification invalidates signature)
- Retention: 7 years (compliance requirement)

---

## Layer Architecture

### Domain Layer

**Entities**:
```go
// User entity
type User struct {
    UserID            uuid.UUID
    TenantID          uuid.UUID
    Email             string
    DisplayName       string
    Status            UserStatus // inactive, active, suspended
    UserType          UserType   // human, service_account
    AuthMethod        AuthMethod // sso, passwordless, ldap
    ProfileAttributes map[string]interface{}
    CreatedAt         time.Time
    UpdatedAt         time.Time
    DeactivatedAt     *time.Time
}

// Role entity
type Role struct {
    RoleID      uuid.UUID
    TenantID    uuid.UUID
    RoleName    string
    ParentRoleID *uuid.UUID // for inheritance
    Permissions []string
    Description string
    CreatedAt   time.Time
}

// Scope entity (ABAC)
type Scope struct {
    ScopeID    uuid.UUID
    TenantID   uuid.UUID
    ScopeName  string
    ScopeRules map[string]interface{} // JSON-based policy language
    Version    int
    CreatedAt  time.Time
}
```

**Business Rules**:
- Email must be unique per tenant (not globally)
- User status lifecycle: inactive → active → suspended
- Role inheritance max depth 5
- Scope rules validated at creation time

---

### Application Layer

**Services**:
```go
type UserService interface {
    CreateUser(ctx context.Context, input CreateUserInput) (*User, error)
    UpdateUser(ctx context.Context, userID uuid.UUID, input UpdateUserInput) (*User, error)
    DeactivateUser(ctx context.Context, userID, tenantID uuid.UUID) error
    BulkCreateUsers(ctx context.Context, users []CreateUserInput, dryRun bool) (*BulkResult, error)
}

type AuthorizationService interface {
    Authorize(ctx context.Context, request AuthzRequest) (bool, error)
    AuthorizeRBAC(ctx context.Context, userID, tenantID uuid.UUID, permission string) (bool, error)
    AuthorizeABAC(ctx context.Context, userID, tenantID uuid.UUID, resourceAttrs map[string]interface{}, permission string) (bool, error)
    InvalidateCache(ctx context.Context, userID, tenantID uuid.UUID) error
}
```

**Transaction Management**:
- Services coordinate transactions across repositories
- Example: CreateUser → UserRepository.Create + AuditRepository.Create (single transaction)

---

### Infrastructure Layer

**Repositories**:
```go
type UserRepository interface {
    Create(ctx context.Context, user *User) error
    FindByID(ctx context.Context, userID, tenantID uuid.UUID) (*User, error)
    FindByEmail(ctx context.Context, email string, tenantID uuid.UUID) (*User, error)
    Update(ctx context.Context, user *User) error
    Deactivate(ctx context.Context, userID, tenantID uuid.UUID) error
}
```

**External Clients**:
```go
type LDAPClient interface {
    Connect(ctx context.Context, config LDAPConfig) error
    QueryUsers(ctx context.Context, baseDN string, filters LDAPFilters) ([]*LDAPUser, error)
}
```

---

### Interface Layer

**HTTP Handlers**:
```go
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
    var input CreateUserInput
    json.NewDecoder(r.Body).Decode(&input)

    tenantID := r.Context().Value("tenant_id").(uuid.UUID)
    input.TenantID = tenantID

    user, err := h.userService.CreateUser(r.Context(), input)
    if err != nil {
        handleError(w, err)
        return
    }

    json.NewEncoder(w).Encode(user)
}
```

---

## Component Interaction Patterns

### Repository Pattern

All database access goes through repository interfaces:

```go
// Interface defined in domain layer
type UserRepository interface {
    Create(ctx context.Context, user *User) error
}

// Implementation in infrastructure layer
type PostgreSQLUserRepository struct {
    db *sql.DB
}

func (r *PostgreSQLUserRepository) Create(ctx context.Context, user *User) error {
    query := "INSERT INTO users (user_id, tenant_id, email, ...) VALUES ($1, $2, $3, ...)"
    _, err := r.db.ExecContext(ctx, query, user.UserID, user.TenantID, user.Email, ...)
    return err
}
```

**Benefits**:
- Testability: Mock repository for unit tests
- Technology independence: Swap PostgreSQL for CockroachDB by changing repository implementation
- Clear separation: Domain layer has no SQL

---

### Service Orchestration Pattern

Services orchestrate multiple repositories and external clients:

```go
func (s *UserService) CreateUser(ctx context.Context, input CreateUserInput) (*User, error) {
    // 1. Validate input
    if err := s.ValidateUserInput(input); err != nil {
        return nil, err
    }

    // 2. Check email uniqueness
    existing, _ := s.userRepo.FindByEmail(ctx, input.Email, input.TenantID)
    if existing != nil {
        return nil, ErrEmailExists
    }

    // 3. Create user entity
    user := &User{
        UserID:      uuid.New(),
        TenantID:    input.TenantID,
        Email:       strings.ToLower(input.Email),
        DisplayName: input.DisplayName,
        Status:      UserStatusInactive,
        CreatedAt:   time.Now(),
        UpdatedAt:   time.Now(),
    }

    // 4. Persist user (transaction start)
    tx := s.db.BeginTx(ctx)
    defer tx.Rollback()

    if err := s.userRepo.Create(ctx, user); err != nil {
        return nil, err
    }

    // 5. Audit log (same transaction)
    audit := &AuditLogEntry{
        LogID:        uuid.New(),
        TenantID:     input.TenantID,
        Timestamp:    time.Now(),
        Action:       "user.create",
        ResourceType: "user",
        ResourceID:   user.UserID,
        ResourceSnapshot: user,
    }
    if err := s.auditRepo.Create(ctx, audit); err != nil {
        return nil, err
    }

    tx.Commit()

    // 6. Send welcome email (fire-and-forget)
    go s.emailService.SendWelcome(user.Email)

    return user, nil
}
```

---

## Performance Architecture

### Latency Budget (Target: <50ms P99 for Authorization)

| Operation | Latency Budget | Optimization Strategy |
|-----------|----------------|----------------------|
| Redis cache read | <1ms | Use pipelining for batch reads |
| PostgreSQL query | <20ms | Indexes on (tenant_id, user_id), (tenant_id, email) |
| RBAC evaluation | <10ms | In-memory evaluation (roles already loaded) |
| ABAC evaluation | <50ms | Cache scope rules, lazy attribute fetching |
| Audit log write | <5ms | Async write (buffered channel) |
| Network overhead | <10ms | HTTP/2, connection pooling |
| **Total** | **<50ms P99** | Cache hit: <5ms, Cache miss: <50ms |

### Caching Strategy

**Authorization Cache**:
- **Key**: `authz:{type}:{tenant_id}:{user_id}:{permission}:{attr_hash}`
- **Value**: `{allowed: bool, expires_at: timestamp}`
- **TTL**: RBAC 5 minutes, ABAC 1 minute
- **Eviction**: LRU (Redis maxmemory-policy)

**Session Cache**:
- **Key**: `session:{session_id}`
- **Value**: `{user_id, tenant_id, access_token, refresh_token, device_fingerprint, expires_at}`
- **TTL**: 7 days (refresh token expiry)

**Cache Sizing**:
- Authorization cache: 1KB per entry, 250k users × 10 permissions × 0.5 hit ratio = 1.25GB
- Session cache: 2KB per entry, 250k users × 2 sessions avg = 1GB
- Total Redis memory: 3GB (with 25% overhead)

---

### Database Indexing Strategy

**Users Table**:
```sql
CREATE INDEX idx_users_tenant_id ON users(tenant_id);
CREATE INDEX idx_users_email ON users(tenant_id, email); -- for FindByEmail (UNIQUE)
CREATE INDEX idx_users_status ON users(tenant_id, status); -- for filtering active users
CREATE INDEX idx_users_created_at ON users(tenant_id, created_at DESC); -- for pagination
```

**Roles Table**:
```sql
CREATE INDEX idx_roles_tenant_id ON roles(tenant_id);
CREATE INDEX idx_roles_parent_id ON roles(parent_role_id); -- for inheritance resolution
```

**User_Roles Table**:
```sql
CREATE INDEX idx_user_roles_user_id ON user_roles(user_id); -- for FindByUserID
CREATE INDEX idx_user_roles_role_id ON user_roles(role_id); -- for FindUsersByRole
CREATE INDEX idx_user_roles_valid_until ON user_roles(valid_until) WHERE valid_until IS NOT NULL; -- for time-bound assignments
```

**Audit_Logs Table**:
```sql
CREATE INDEX idx_audit_logs_tenant_id ON audit_logs(tenant_id);
CREATE INDEX idx_audit_logs_timestamp ON audit_logs(tenant_id, timestamp DESC); -- for time range queries
CREATE INDEX idx_audit_logs_actor ON audit_logs(tenant_id, actor_user_id); -- for "who did what"
CREATE INDEX idx_audit_logs_resource ON audit_logs(tenant_id, resource_type, resource_id); -- for resource history
```

**Query Performance**:
- FindByEmail: <10ms P95 (index on tenant_id, email)
- FindRolesByUserID: <20ms P95 (index on user_id in user_roles, JOIN with roles)
- Audit log time range: <5 seconds P95 for 90 days (index on tenant_id, timestamp)

---

### Connection Pooling

**PostgreSQL Connection Pool**:
```yaml
database:
  max_connections: 100
  max_idle_connections: 25
  max_connection_lifetime: 1h
  connection_timeout: 30s
```

**Redis Connection Pool**:
```yaml
redis:
  max_connections: 50
  max_idle_connections: 10
  idle_timeout: 5m
```

**Why Pooling?**
- Avoid connection setup overhead (TCP handshake, auth)
- Reuse connections across requests
- Limit max connections to database (prevent overwhelming DB)

---

## Deployment Architecture

### Single-Region Deployment

```mermaid
graph TB
    subgraph "Load Balancer"
        LB[Load Balancer<br/>NGINX/HAProxy]
    end

    subgraph "Application Tier (3 instances)"
        App1[IAM Service 1]
        App2[IAM Service 2]
        App3[IAM Service 3]
    end

    subgraph "Cache Tier"
        Redis1[Redis Primary]
        Redis2[Redis Replica]
    end

    subgraph "Database Tier"
        PG1[PostgreSQL Primary]
        PG2[PostgreSQL Standby]
    end

    LB --> App1
    LB --> App2
    LB --> App3

    App1 --> Redis1
    App2 --> Redis1
    App3 --> Redis1
    Redis1 --> Redis2

    App1 --> PG1
    App2 --> PG1
    App3 --> PG1
    PG1 --> PG2
```

**Characteristics**:
- **High Availability**: 3 application instances, Redis replication, PostgreSQL standby
- **Scalability**: Horizontal scaling (add more app instances)
- **Failover**: Automatic failover for Redis and PostgreSQL
- **Performance**: <50ms P99 latency within region

**Resource Requirements per Instance**:
- Application: 2 CPU, 4GB RAM
- Redis: 2 CPU, 4GB RAM
- PostgreSQL: 4 CPU, 16GB RAM

---

### Multi-Region Deployment (Future)

```mermaid
graph TB
    subgraph "Region 1 (Primary)"
        LB1[Load Balancer]
        App1[IAM Service]
        Redis1[Redis]
        PG1[PostgreSQL Primary]
    end

    subgraph "Region 2 (Secondary)"
        LB2[Load Balancer]
        App2[IAM Service]
        Redis2[Redis]
        PG2[PostgreSQL Replica]
    end

    GlobalLB[Global Load Balancer<br/>GeoDNS]
    GlobalLB --> LB1
    GlobalLB --> LB2

    PG1 -.-> PG2
    Redis1 -.-> Redis2
```

**Characteristics**:
- **Disaster Recovery**: Secondary region for failover
- **Geographic Distribution**: Low latency for global users
- **Data Replication**: Async replication for PostgreSQL (eventual consistency)
- **Cache Replication**: Redis replication across regions

---

## Summary

**Architecture Highlights**:
- **Hexagonal Architecture**: Clear separation of domain, application, infrastructure, interface layers
- **Multi-Tenant Isolation**: Database RLS + middleware enforcement + application logic
- **Hybrid Authorization**: RBAC for simplicity + ABAC for fine-grained control
- **Performance**: <50ms P99 authorization (Redis cache + PostgreSQL indexing)
- **Security**: Cryptographic audit logs, passwordless-first auth, SSO integration
- **Scalability**: Horizontal scaling (stateless app tier), Redis clustering, PostgreSQL replication

**Technology Decisions**:
- **PostgreSQL**: ACID, RLS, JSONB (security + flexibility)
- **Redis**: Sub-millisecond cache, sessions, TTL (performance)
- **Hexagonal Architecture**: Testability, technology independence
- **Synchronous HTTP/REST**: Latency requirements, request/response semantics

**Performance Targets**:
- Authorization: <50ms P99
- User operations: <100ms P95
- SSO authentication: <3 seconds P95
- LDAP sync: 10k users in <5 minutes

---

*Generated for feature 001-oneops-user-access*
*Architecture review date: 2025-10-07*
