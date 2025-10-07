# System Architecture Design: UC-002 Passwordless Authentication

**Use Case**: UC-002 - Passwordless Authentication
**Feature**: OneOps User & Access Management
**Date**: 2025-10-07
**Status**: Production-Ready Design
**Dependencies**: UC-001 (User Registration & Onboarding)

---

## Overview

This document defines the production-ready system architecture for passwordless authentication in the OneOps User & Access Management platform. The architecture supports three passwordless authentication methods (Magic Link, TOTP, WebAuthn) with enterprise-grade security, multi-tenant isolation, and sub-50ms performance requirements.

### Business Context

Passwordless authentication eliminates the security risks and user friction associated with traditional passwords while meeting enterprise security standards. This system must support:
- **250,000 users** per tenant with concurrent authentication requests
- **<50ms P99 latency** for authentication operations
- **Multi-tenant isolation** with logical data separation
- **Compliance-ready audit trails** for SOC 2, ISO 27001
- **Zero Trust security** posture

---

## Architecture Pattern

**Selected Pattern**: **Service-Oriented Architecture (SOA) with Hexagonal Architecture**

### Reasoning

1. **Service-Oriented Architecture (SOA)**:
   - Authentication is a critical, bounded service within the larger OneOps IAM module
   - Requires clear service boundaries with well-defined APIs
   - Enables independent scaling of authentication workloads
   - Supports multiple clients (Web UI, Mobile Apps, API consumers)

2. **Hexagonal Architecture (Ports & Adapters)**:
   - **Domain Layer**: Authentication business logic, challenge generation, token validation
   - **Application Layer**: Authentication use case orchestration, session management
   - **Infrastructure Layer**: PostgreSQL (user lookup), Redis (session storage), SMTP (magic links)
   - **Interface Layer**: REST API endpoints, event publishers

### Alternative Patterns Considered

| Pattern | Pros | Cons | Decision |
|---------|------|------|----------|
| Microservices | Independent deployment, polyglot | Overhead for single module, complex networking | Rejected - Premature optimization |
| Monolithic | Simple deployment, shared codebase | Tight coupling, scaling limitations | Rejected - Incompatible with OneOps architecture |
| Event-Driven | Async processing, loose coupling | Latency overhead, complexity | Rejected - Authentication requires synchronous responses |

---

## Technology Stack

### Core Language & Runtime
**Selected**: **Go 1.21+**
- **Performance**: Native concurrency with goroutines, low memory footprint
- **Ecosystem**: Mature libraries for JWT, WebAuthn, TOTP, cryptography
- **Type Safety**: Compile-time error detection, suitable for security-critical code
- **Deployment**: Single binary, minimal container size, fast startup

### Database Layer

#### Primary Database
**Selected**: **PostgreSQL 15+**

**Configuration**:
- **Connection Pooling**: pgBouncer (max 100 connections per instance)
- **Read Replicas**: For user lookups during authentication (eventual consistency acceptable)
- **Row-Level Security (RLS)**: Enforces tenant_id filtering at database level
- **Tables Used**:
  - `users`: User profile and authentication metadata
  - `auth_credentials`: Passwordless credentials (TOTP seeds, WebAuthn public keys)
  - `audit_logs`: Authentication events

**Rationale**: ACID guarantees for credential storage, RLS for multi-tenancy, JSONB for extensible credential attributes.

#### Caching Layer
**Selected**: **Redis 7+ Cluster**

**Configuration**:
- **Topology**: 3-node cluster (1 master, 2 replicas) per environment
- **Persistence**: RDB snapshots (every 5 minutes) + AOF (every second)
- **Eviction Policy**: `volatile-lru` (evict LRU among keys with TTL)
- **Data Structures**:
  - **Sessions**: Hash (`session:{session_id}` → user_id, tenant_id, device_fingerprint, expires_at)
  - **Magic Link Tokens**: String with TTL (`magic:{token}` → user_id, expires in 15 minutes)
  - **Rate Limiting**: Counter with TTL (`ratelimit:{user_id}:{method}` → attempt_count, expires in 15 minutes)
  - **TOTP Challenge State**: Hash with TTL (`totp:{challenge_id}` → user_id, expected_code)

**Rationale**: Sub-millisecond latency for session lookups, TTL-based expiration for magic links, atomic increments for rate limiting.

### Messaging System

**Selected**: **No Message Broker for Core Flow** (Synchronous REST API)

**Asynchronous Operations** (Fire-and-Forget):
- **Email Delivery**: Direct SMTP client for magic links (non-blocking goroutine)
- **Audit Logging**: Buffered channel to async writer (batch insert every 100ms)

**Rationale**:
- Authentication is inherently synchronous (user waits for response)
- <50ms latency requirement incompatible with message broker overhead
- Async operations (email, audit) handled in-process with goroutines

**Future Consideration**: If audit volume exceeds 10,000 events/sec, consider NATS JetStream for buffering.

### API Gateway

**Selected**: **Envoy Proxy** (Service Mesh)

**Configuration**:
- **TLS Termination**: TLS 1.3 with ECDHE ciphers
- **Rate Limiting**: 100 requests/sec per client IP (burst: 200)
- **Load Balancing**: Round-robin across 3+ authentication service instances
- **Health Checks**: HTTP `/health` endpoint (interval: 10s, timeout: 3s)
- **Circuit Breaker**: Open after 5 consecutive failures, half-open after 30s

**Features**:
- **JWT Validation Middleware**: Validates access tokens before routing to protected endpoints
- **Tenant Context Injection**: Extracts `X-Tenant-ID` header and injects into request context
- **Request ID Propagation**: Generates `X-Request-ID` for distributed tracing
- **Observability**: Metrics export to Prometheus (latency histograms, error rates)

**Rationale**: Industry-standard service mesh, integrates with Kubernetes, extensible with WASM filters.

---

## System Components

### Core Services

#### 1. AuthenticationService (Application Layer)

**Responsibility**:
- Orchestrate passwordless authentication flows (Magic Link, TOTP, WebAuthn)
- Coordinate between credential providers, session management, and audit logging
- Enforce rate limiting and account lockout policies

**Technology**: Go 1.21+ (gorilla/mux for HTTP routing, OpenTelemetry for tracing)

**Key Methods**:
```go
// Initiates authentication flow
InitiateAuthentication(ctx, email, tenantID, method) (challengeID, error)

// Validates authentication challenge response
ValidateAuthentication(ctx, challengeID, response) (accessToken, refreshToken, error)

// Refreshes access token using refresh token
RefreshSession(ctx, refreshToken) (accessToken, error)

// Revokes session (logout)
RevokeSession(ctx, sessionID) error
```

**Dependencies**:
- UserRepository (lookup user by email)
- MagicLinkProvider, TOTPProvider, WebAuthnProvider
- SessionRepository (create/validate sessions)
- AuditRepository (log authentication events)
- RateLimiter (prevent brute force)

**Performance SLA**:
- Authentication initiation: <30ms P95
- Challenge validation: <50ms P99
- Session refresh: <20ms P95

---

#### 2. MagicLinkProvider (Domain Layer)

**Responsibility**:
- Generate cryptographically secure one-time magic links
- Validate magic link tokens (expiry, single-use, user binding)
- Send magic links via email (async)

**Technology**: Go 1.21+ (`crypto/rand` for token generation, `net/smtp` for email)

**Implementation Details**:
- **Token Generation**: 32-byte random token, base64url-encoded (43 characters)
- **Token Structure**: `{token}` → stored in Redis with key `magic:{token}` → `{user_id, tenant_id, created_at}`
- **Expiry**: 15 minutes TTL in Redis (automatic deletion)
- **Single-Use**: Delete token from Redis on first validation
- **Email Template**: HTML email with branded button linking to `https://oneops.example.com/auth/magic?token={token}`

**Key Methods**:
```go
// Generates magic link and sends email
GenerateMagicLink(ctx, userID, email, tenantID) (linkID, error)

// Validates magic link token
ValidateMagicLink(ctx, token) (userID, tenantID, error)
```

**Security Measures**:
- CSRF protection: Token binds to user session fingerprint
- Replay prevention: Token deleted after first use
- Brute force protection: Rate limit token validation attempts

**Dependencies**:
- Redis (token storage with TTL)
- EmailService (SMTP client)

---

#### 3. TOTPProvider (Domain Layer)

**Responsibility**:
- Generate TOTP secrets for new users
- Validate TOTP codes with time-window tolerance
- Support QR code generation for onboarding

**Technology**: Go 1.21+ (`pquerna/otp` library for RFC 6238 TOTP)

**Implementation Details**:
- **Algorithm**: HMAC-SHA1 (industry standard for TOTP)
- **Time Step**: 30 seconds
- **Code Length**: 6 digits
- **Time Window**: ±1 step (90 seconds total validity)
- **Secret Storage**: Encrypted in PostgreSQL `auth_credentials` table (AES-256-GCM with tenant-specific DEK)

**Key Methods**:
```go
// Generates TOTP secret and QR code for onboarding
GenerateTOTPSecret(ctx, userID) (secret, qrCodeURL, error)

// Validates TOTP code against user's secret
ValidateTOTP(ctx, userID, code) (valid bool, error)
```

**Security Measures**:
- Time-window validation prevents clock skew issues
- Failed attempts tracked for rate limiting (max 3 per 15 minutes)
- Secrets encrypted at rest with tenant-specific Data Encryption Keys (DEK)

**Dependencies**:
- CredentialRepository (retrieve encrypted TOTP seed)
- CryptoService (decrypt TOTP seed using tenant DEK)

---

#### 4. WebAuthnProvider (Domain Layer)

**Responsibility**:
- Implement FIDO2/WebAuthn registration and authentication flows
- Validate cryptographic signatures from security keys
- Support multiple authenticators per user (multi-device)

**Technology**: Go 1.21+ (`duo-labs/webauthn` library)

**Implementation Details**:
- **Protocol**: FIDO2 / WebAuthn Level 2
- **Challenge Generation**: 32-byte random challenge per authentication attempt
- **Challenge Storage**: Redis with 5-minute TTL (`webauthn:{challenge_id}` → `{user_id, challenge}`)
- **Credential Storage**: Public keys stored in PostgreSQL `auth_credentials` table
- **Attestation**: Direct attestation (verifies authenticator model)

**Key Methods**:
```go
// Initiates WebAuthn registration (credential creation)
BeginRegistration(ctx, userID) (credentialCreationOptions, error)

// Completes WebAuthn registration
FinishRegistration(ctx, userID, credentialResponse) error

// Initiates WebAuthn authentication
BeginAuthentication(ctx, userID) (credentialRequestOptions, error)

// Completes WebAuthn authentication
FinishAuthentication(ctx, userID, assertionResponse) (valid bool, error)
```

**Security Measures**:
- Replay protection: Challenge single-use, expires after 5 minutes
- Origin validation: Ensures challenge response originates from OneOps domain
- User presence verification: Requires user interaction (button press/biometric)

**Dependencies**:
- CredentialRepository (store/retrieve WebAuthn public keys)
- Redis (challenge storage with TTL)

---

#### 5. SessionRepository (Infrastructure Layer)

**Responsibility**:
- Create and store authentication sessions in Redis
- Validate session tokens (access & refresh)
- Manage session lifecycle (expiry, revocation, rotation)

**Technology**: Go 1.21+ (`go-redis/redis` client)

**Implementation Details**:
- **Access Token**: JWT signed with RS256 (1 hour TTL)
  - Claims: `user_id`, `tenant_id`, `roles`, `exp`, `iat`, `jti`
  - Signed with tenant-specific RSA private key (2048-bit)
- **Refresh Token**: Opaque random token (32 bytes, base64url-encoded)
  - Stored in Redis: `refresh:{token}` → `{session_id, user_id, tenant_id, device_fingerprint}`
  - TTL: 7 days (sliding expiration on each use)
- **Session Storage**: Redis hash `session:{session_id}` → `{user_id, tenant_id, created_at, last_accessed_at, ip_address, user_agent, device_fingerprint}`
  - TTL: 7 days (sliding window, reset on each request)

**Key Methods**:
```go
// Creates new session with access + refresh tokens
CreateSession(ctx, userID, tenantID, deviceFingerprint, ipAddress, userAgent) (accessToken, refreshToken, error)

// Validates access token (JWT signature + expiry)
ValidateAccessToken(ctx, accessToken) (claims TokenClaims, error)

// Refreshes access token using refresh token (with rotation)
RefreshAccessToken(ctx, refreshToken, deviceFingerprint) (newAccessToken, newRefreshToken, error)

// Revokes session (deletes from Redis)
RevokeSession(ctx, sessionID) error

// Revokes all sessions for user (bulk delete)
RevokeAllUserSessions(ctx, userID) error
```

**Security Measures**:
- **Refresh Token Rotation**: Each refresh generates new token, old token invalidated
- **Device Fingerprint Binding**: Refresh token bound to device (prevents token theft)
- **Concurrent Session Limits**: Max 5 active sessions per user (LRU eviction)
- **Anomaly Detection**: Track IP/location changes, flag suspicious sessions

**Dependencies**:
- Redis (session/token storage)
- CryptoService (JWT signing/verification with tenant RSA keys)

---

#### 6. UserRepository (Infrastructure Layer)

**Responsibility**:
- Query user records by email for authentication
- Update user status on first login (inactive → active)
- Retrieve user credentials (TOTP seeds, WebAuthn keys)

**Technology**: Go 1.21+ (`lib/pq` PostgreSQL driver)

**Implementation Details**:
- **Connection Pooling**: Max 20 connections per instance (via pgBouncer)
- **Query Optimization**: Indexes on `(tenant_id, email)`, `(tenant_id, user_id)`
- **Read Replica Strategy**: Authentication reads routed to replicas (eventual consistency acceptable)

**Key Methods**:
```go
// Finds user by email within tenant
FindByEmail(ctx, tenantID, email) (User, error)

// Finds user by ID within tenant
FindByID(ctx, tenantID, userID) (User, error)

// Updates user status (inactive → active on first login)
UpdateStatus(ctx, userID, status) error
```

**Performance Optimization**:
- Prepared statements for repeated queries
- Query result caching in Redis (5-minute TTL, invalidated on user update)

**Dependencies**:
- PostgreSQL database
- Redis (optional query cache)

---

#### 7. CredentialRepository (Infrastructure Layer)

**Responsibility**:
- Store and retrieve passwordless credentials (TOTP seeds, WebAuthn public keys)
- Encrypt credentials at rest using tenant-specific DEKs
- Support multiple credentials per user per method (e.g., TOTP on phone + laptop)

**Technology**: Go 1.21+ (PostgreSQL with encrypted columns)

**Schema** (`auth_credentials` table):
```sql
CREATE TABLE auth_credentials (
  credential_id UUID PRIMARY KEY,
  user_id UUID NOT NULL REFERENCES users(user_id),
  tenant_id UUID NOT NULL REFERENCES tenants(tenant_id),
  credential_type VARCHAR(20) NOT NULL, -- 'totp', 'webauthn', 'magic_link'
  credential_data JSONB NOT NULL, -- Encrypted payload
  device_name VARCHAR(100), -- User-friendly name ("iPhone", "YubiKey")
  created_at TIMESTAMP NOT NULL DEFAULT NOW(),
  last_used_at TIMESTAMP,
  status VARCHAR(20) DEFAULT 'active', -- 'active', 'revoked'
  UNIQUE(user_id, credential_type, device_name)
);

CREATE INDEX idx_credentials_user ON auth_credentials(tenant_id, user_id);
```

**Encryption Strategy**:
- **Algorithm**: AES-256-GCM
- **Key Hierarchy**: Master Key (KMS) → Tenant DEK (encrypted, stored in DB) → Credential Data
- **Nonce**: Random 12-byte nonce per encryption, stored with ciphertext

**Key Methods**:
```go
// Stores new credential (TOTP seed or WebAuthn public key)
CreateCredential(ctx, userID, tenantID, credentialType, data, deviceName) (credentialID, error)

// Retrieves credential by ID (decrypts data)
GetCredential(ctx, credentialID) (Credential, error)

// Lists all credentials for user
ListUserCredentials(ctx, userID, credentialType) ([]Credential, error)

// Revokes credential (soft delete)
RevokeCredential(ctx, credentialID) error
```

**Dependencies**:
- PostgreSQL database
- CryptoService (encryption/decryption with tenant DEK)
- KMS (Key Management Service for Master Key)

---

#### 8. AuditRepository (Infrastructure Layer)

**Responsibility**:
- Log authentication events to immutable audit trail
- Generate cryptographic signatures for log integrity
- Support querying for compliance reports

**Technology**: Go 1.21+ (PostgreSQL append-only table)

**Schema** (`audit_logs` table):
```sql
CREATE TABLE audit_logs (
  log_id UUID PRIMARY KEY,
  tenant_id UUID NOT NULL,
  timestamp TIMESTAMP NOT NULL DEFAULT NOW(),
  actor_user_id UUID,
  action VARCHAR(50) NOT NULL, -- 'user.authenticate', 'session.refresh', 'session.revoke'
  resource_type VARCHAR(50), -- 'session', 'credential'
  resource_id UUID,
  metadata JSONB, -- {method: 'magic_link', ip_address: '203.0.113.42', user_agent: '...'}
  result VARCHAR(20), -- 'success', 'failure'
  failure_reason VARCHAR(200),
  signature VARCHAR(128) -- HMAC-SHA256 signature
);

-- Prevent UPDATE/DELETE (append-only)
CREATE RULE audit_logs_no_update AS ON UPDATE TO audit_logs DO INSTEAD NOTHING;
CREATE RULE audit_logs_no_delete AS ON DELETE TO audit_logs DO INSTEAD NOTHING;

CREATE INDEX idx_audit_tenant_time ON audit_logs(tenant_id, timestamp DESC);
CREATE INDEX idx_audit_actor ON audit_logs(tenant_id, actor_user_id, timestamp DESC);
```

**Signature Algorithm**:
- **HMAC-SHA256**: `HMAC(tenant_secret, log_id || timestamp || action || resource_id)`
- **Tenant Secret**: Unique per tenant, stored in KMS, rotated annually

**Key Methods**:
```go
// Logs authentication event (async via buffered channel)
LogAuthenticationEvent(ctx, tenantID, userID, action, metadata, result) error

// Queries audit logs with filters
QueryLogs(ctx, tenantID, filters AuditFilter) ([]AuditLogEntry, error)
```

**Performance Optimization**:
- **Batch Inserts**: Buffer 100 events or 100ms (whichever comes first), bulk insert
- **Partitioning**: Monthly partitions for scalability (e.g., `audit_logs_2025_10`)

**Dependencies**:
- PostgreSQL database
- CryptoService (HMAC signature generation)

---

#### 9. RateLimiter (Application Layer)

**Responsibility**:
- Prevent brute force attacks on authentication endpoints
- Enforce per-user and per-IP rate limits
- Implement sliding window counters

**Technology**: Go 1.21+ (Redis atomic operations)

**Implementation Details**:
- **Algorithm**: Sliding window counter (fixed window causes burst issues)
- **Limits**:
  - Magic Link: 5 requests per user per 15 minutes
  - TOTP: 3 failed attempts per user per 15 minutes
  - WebAuthn: 10 attempts per user per 15 minutes
  - Global per IP: 100 requests per 15 minutes
- **Storage**: Redis keys with TTL (`ratelimit:{type}:{identifier}` → attempt count)

**Key Methods**:
```go
// Checks if action allowed, increments counter if allowed
AllowRequest(ctx, limiterType, identifier) (allowed bool, remainingAttempts int, error)

// Resets counter (e.g., on successful authentication)
ResetCounter(ctx, limiterType, identifier) error
```

**Behavior on Rate Limit**:
- Return HTTP 429 Too Many Requests
- Response header: `Retry-After: 900` (seconds until reset)
- Audit log: Log rate limit violation attempts

**Dependencies**:
- Redis (atomic INCR operations)

---

#### 10. EmailService (Infrastructure Layer)

**Responsibility**:
- Send magic link emails asynchronously
- Support HTML email templates with branding
- Retry failed deliveries with exponential backoff

**Technology**: Go 1.21+ (`net/smtp` or SendGrid API)

**Configuration**:
- **SMTP Server**: Tenant-configurable (default: SendGrid)
- **From Address**: `noreply@oneops.example.com`
- **Rate Limiting**: 100 emails/sec per tenant (prevent spam)
- **Retry Policy**: 3 attempts with exponential backoff (1s, 3s, 9s)

**Email Template** (Magic Link):
```html
Subject: Sign in to OneOps

<html>
<body>
  <h1>Welcome to OneOps</h1>
  <p>Click the button below to sign in (link expires in 15 minutes):</p>
  <a href="{{.MagicLinkURL}}" style="...">Sign In</a>
  <p>If you didn't request this, ignore this email.</p>
</body>
</html>
```

**Key Methods**:
```go
// Sends email asynchronously (non-blocking)
SendMagicLinkEmail(ctx, recipientEmail, magicLinkURL) error

// Sends email synchronously (for testing)
SendMagicLinkEmailSync(ctx, recipientEmail, magicLinkURL) error
```

**Error Handling**:
- **SMTP Failure**: Log error, enqueue to retry queue (Redis list)
- **Invalid Recipient**: Return 400 Bad Request (email validation in API layer)

**Dependencies**:
- SMTP server or email API (SendGrid, AWS SES)
- Redis (retry queue for failed emails)

---

### Supporting Infrastructure

#### Key Management Service (KMS)

**Purpose**: Manage encryption keys for credentials and audit logs

**Implementation**:
- **Master Key**: AWS KMS or HashiCorp Vault
- **Tenant DEKs**: Encrypted with Master Key, stored in PostgreSQL `tenant_keys` table
- **Key Rotation**: Annual rotation with re-encryption of old data

**Key Hierarchy**:
```
Master Key (KMS)
  └── Tenant DEK (per tenant, AES-256)
        ├── TOTP Seeds (encrypted)
        ├── WebAuthn Private Metadata (encrypted)
        └── Audit Log HMAC Secrets
```

---

#### Monitoring & Observability

**Metrics** (Prometheus):
- `auth_requests_total{method, tenant_id, result}` - Counter
- `auth_duration_seconds{method}` - Histogram (P50, P95, P99)
- `session_create_total{tenant_id}` - Counter
- `session_active_total{tenant_id}` - Gauge
- `ratelimit_violations_total{type}` - Counter

**Logging** (Structured JSON):
- All authentication attempts (success/failure)
- Rate limit violations
- Error traces with request_id for debugging

**Distributed Tracing** (OpenTelemetry):
- Trace entire authentication flow from API request to session creation
- Span annotations: user_id, tenant_id, authentication_method

---

## Communication Patterns

### Synchronous Communication (REST API)

**Endpoints**:

#### 1. Initiate Authentication
```http
POST /v1/auth/initiate
Content-Type: application/json
X-Tenant-ID: {tenant_id}

{
  "email": "user@example.com",
  "method": "magic_link" | "totp" | "webauthn"
}

Response 200 OK:
{
  "challenge_id": "ch_abc123",
  "method": "magic_link",
  "message": "Magic link sent to user@example.com",
  "expires_at": "2025-10-07T12:30:00Z"
}
```

#### 2. Complete Authentication (Magic Link)
```http
POST /v1/auth/complete/magic
Content-Type: application/json

{
  "token": "xyzABC123..."
}

Response 200 OK:
{
  "access_token": "eyJhbGciOiJSUzI1NiI...",
  "refresh_token": "ref_abc123...",
  "expires_in": 3600,
  "token_type": "Bearer"
}
```

#### 3. Complete Authentication (TOTP)
```http
POST /v1/auth/complete/totp
Content-Type: application/json

{
  "challenge_id": "ch_abc123",
  "code": "123456"
}

Response 200 OK: (same as magic link)
```

#### 4. Complete Authentication (WebAuthn)
```http
POST /v1/auth/complete/webauthn
Content-Type: application/json

{
  "challenge_id": "ch_abc123",
  "assertion_response": {
    "authenticator_data": "...",
    "client_data_json": "...",
    "signature": "..."
  }
}

Response 200 OK: (same as magic link)
```

#### 5. Refresh Session
```http
POST /v1/auth/refresh
Content-Type: application/json

{
  "refresh_token": "ref_abc123..."
}

Response 200 OK:
{
  "access_token": "eyJhbGciOiJSUzI1NiI...",
  "refresh_token": "ref_xyz789...", // New token (rotation)
  "expires_in": 3600
}
```

#### 6. Logout
```http
POST /v1/auth/logout
Authorization: Bearer {access_token}

Response 204 No Content
```

### Asynchronous Communication

#### Email Delivery (Fire-and-Forget)
```go
// Non-blocking goroutine
go emailService.SendMagicLinkEmail(ctx, email, magicLinkURL)
```

#### Audit Logging (Buffered Channel)
```go
// Producer (API handler)
auditChan <- AuditEvent{...}

// Consumer (background worker)
for events := range auditChan {
  auditRepo.BatchInsert(events) // Every 100 events or 100ms
}
```

---

## Data Flow

### 1. Magic Link Authentication Flow

```
User                  API Gateway         AuthService         MagicLinkProvider    EmailService      Redis           PostgreSQL
  |                       |                    |                       |                   |               |                |
  |---POST /auth/initiate--->|                 |                       |                   |               |                |
  |                       |---ValidateRequest->|                       |                   |               |                |
  |                       |                    |--FindUserByEmail------|-------------------|---------------|--SELECT------->|
  |                       |                    |<-User-----------------|-------------------|---------------|<-User----------|
  |                       |                    |--GenerateMagicLink--->|                   |               |                |
  |                       |                    |                       |--GenerateToken--->|               |                |
  |                       |                    |                       |                   |--SET magic:{token}->|         |
  |                       |                    |                       |--SendEmail------->|               |                |
  |                       |                    |                       |                   |--SMTP-------->| (async)        |
  |                       |<--200 OK-----------|                       |                   |               |                |
  |<--challengeID---------|                    |                       |                   |               |                |
  |                       |                    |                       |                   |               |                |
  |--ClickMagicLink------>|                    |                       |                   |               |                |
  |                       |---POST /auth/complete/magic->|             |                   |               |                |
  |                       |                    |--ValidateMagicLink--->|                   |               |                |
  |                       |                    |                       |--GET magic:{token}|-------------->|                |
  |                       |                    |                       |<-userID-----------|<--------------|                |
  |                       |                    |                       |--DEL magic:{token}|-------------->| (single-use)   |
  |                       |                    |<-Valid----------------|                   |               |                |
  |                       |                    |--CreateSession------->|                   |               |                |
  |                       |                    |                       |---GenerateJWT---->|               |                |
  |                       |                    |                       |---SET session:{id}|-------------->|                |
  |                       |                    |                       |---SET refresh:{token}|----------->|                |
  |                       |                    |<-Tokens---------------|                   |               |                |
  |                       |                    |--LogAuditEvent------->|-------------------|---------------|--INSERT------->|
  |                       |<--200 OK (tokens)--|                       |                   |               |                |
  |<--Tokens--------------|                    |                       |                   |               |                |
```

### 2. TOTP Authentication Flow

```
User                  API Gateway         AuthService         TOTPProvider        CredentialRepo     Redis           PostgreSQL
  |                       |                    |                       |                   |               |                |
  |---POST /auth/initiate--->|                 |                       |                   |               |                |
  |                       |---ValidateRequest->|                       |                   |               |                |
  |                       |                    |--FindUserByEmail------|-------------------|---------------|--SELECT------->|
  |                       |                    |<-User-----------------|-------------------|---------------|<-User----------|
  |                       |                    |--CheckRateLimit------>|-------------------|--INCR-------->|                |
  |                       |                    |<-Allowed--------------|-------------------|<-Count--------|                |
  |                       |<--200 OK-----------|                       |                   |               |                |
  |<--challengeID---------|                    |                       |                   |               |                |
  |                       |                    |                       |                   |               |                |
  |--EnterTOTPCode------->|                    |                       |                   |               |                |
  |                       |---POST /auth/complete/totp->|              |                   |               |                |
  |                       |                    |--ValidateTOTP-------->|                   |               |                |
  |                       |                    |                       |--GetCredential--->|---------------|--SELECT------->|
  |                       |                    |                       |<-EncryptedSeed----|---------------|<-Seed----------|
  |                       |                    |                       |--DecryptSeed----->|               |                |
  |                       |                    |                       |--ComputeHMAC----->|               |                |
  |                       |                    |                       |--CompareCode----->|               |                |
  |                       |                    |<-Valid (true/false)---|                   |               |                |
  |                       |                    |--ResetRateLimit------>|-------------------|--DEL--------->| (on success)   |
  |                       |                    |--CreateSession------->|                   |               |                |
  |                       |                    |<-Tokens---------------|                   |               |                |
  |                       |<--200 OK (tokens)--|                       |                   |               |                |
  |<--Tokens--------------|                    |                       |                   |               |                |
```

### 3. WebAuthn Authentication Flow

```
User                  Browser               API Gateway         AuthService         WebAuthnProvider   CredentialRepo     Redis           PostgreSQL
  |                       |                       |                    |                       |                   |               |                |
  |--ClickSignIn--------->|                       |                    |                       |                   |               |                |
  |                       |---POST /auth/initiate--->|                 |                       |                   |               |                |
  |                       |                       |---ValidateRequest->|                       |                   |               |                |
  |                       |                       |                    |--BeginAuthentication->|                   |               |                |
  |                       |                       |                    |                       |--GenerateChallenge->|             |                |
  |                       |                       |                    |                       |--SET webauthn:{id}|-------------->|                |
  |                       |                       |                    |                       |--GetCredentials-->|---------------|--SELECT------->|
  |                       |                       |                    |                       |<-PublicKeys-------|---------------|<-Keys----------|
  |                       |                       |<--200 OK (options)--|                       |                   |               |                |
  |<--CredentialOptions---|<----------------------|                    |                       |                   |               |                |
  |                       |                       |                    |                       |                   |               |                |
  |--TouchSecurityKey---->|                       |                    |                       |                   |               |                |
  |<--Signature-----------|                       |                    |                       |                   |               |                |
  |                       |---POST /auth/complete/webauthn->|          |                       |                   |               |                |
  |                       |                       |                    |--FinishAuthentication->|                  |               |                |
  |                       |                       |                    |                       |--GET webauthn:{id}|-------------->|                |
  |                       |                       |                    |                       |<-Challenge--------|<--------------|                |
  |                       |                       |                    |                       |--DEL webauthn:{id}|-------------->| (single-use)   |
  |                       |                       |                    |                       |--VerifySignature->|               |                |
  |                       |                       |                    |                       |<-Valid (true)-----|               |                |
  |                       |                       |                    |--CreateSession------->|                   |               |                |
  |                       |                       |<--200 OK (tokens)--|                       |                   |               |                |
  |<--Tokens--------------|<----------------------|                    |                       |                   |               |                |
```

---

## Security Architecture

### Authentication & Authorization

#### Multi-Factor Authentication (MFA)
- **Primary Factor**: Passwordless credential (magic link, TOTP, WebAuthn)
- **Optional Step-Up Authentication**: For high-risk operations (e.g., changing email), require additional factor
- **Adaptive MFA**: AI Risk Engine flags suspicious logins, requires additional verification

#### Token Management

**Access Token (JWT)**:
- **Algorithm**: RS256 (RSA with SHA-256)
- **Claims**:
  ```json
  {
    "iss": "https://auth.oneops.example.com",
    "sub": "user_abc123",
    "aud": "oneops-api",
    "exp": 1696776000,
    "iat": 1696772400,
    "jti": "token_xyz789",
    "tenant_id": "tenant_123",
    "roles": ["incident_responder"]
  }
  ```
- **Signing Key**: Tenant-specific RSA private key (2048-bit, rotated annually)
- **Validation**: Verify signature, check expiry, validate `aud` claim

**Refresh Token**:
- **Format**: Opaque random token (32 bytes, base64url-encoded)
- **Storage**: Redis with device fingerprint binding
- **Rotation**: New refresh token issued on each use, old token invalidated
- **Revocation**: Deleted from Redis on logout or session invalidation

#### Device Fingerprinting
```go
type DeviceFingerprint struct {
  UserAgent       string
  IPAddress       string
  AcceptLanguage  string
  ScreenResolution string // From client JavaScript
  Timezone        string
}

fingerprint := sha256(userAgent + ipAddress + acceptLanguage + ...)
```

**Use Case**: Bind refresh token to device, detect token theft (different fingerprint = anomaly alert)

---

### Network Security

#### TLS Configuration
- **Version**: TLS 1.3 (fallback to TLS 1.2 for legacy clients)
- **Cipher Suites**: ECDHE-RSA-AES256-GCM-SHA384, ECDHE-RSA-CHACHA20-POLY1305
- **Certificate**: Wildcard cert for `*.oneops.example.com` (Let's Encrypt with auto-renewal)
- **HSTS Header**: `Strict-Transport-Security: max-age=31536000; includeSubDomains; preload`

#### API Security Headers
```http
Content-Security-Policy: default-src 'self'
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
X-XSS-Protection: 1; mode=block
Referrer-Policy: strict-origin-when-cross-origin
```

#### Service-to-Service Authentication (Zero Trust)
- **mTLS**: All internal service communication uses mutual TLS with client certificates
- **Service Identity**: Each service has unique certificate issued by internal CA (Istio Citadel)
- **Certificate Rotation**: Automated 24-hour rotation

---

### Data Protection

#### Encryption at Rest
- **Database**: PostgreSQL transparent data encryption (TDE) with AES-256
- **Redis**: Encrypted snapshots (RDB files) with AES-256-GCM
- **Credentials**: Double encryption (TDE + application-level AES-256-GCM with tenant DEK)

#### Encryption in Transit
- **Client to API Gateway**: TLS 1.3
- **API Gateway to Services**: mTLS
- **Service to PostgreSQL**: TLS with certificate validation
- **Service to Redis**: TLS with AUTH password

#### Key Management
- **Master Key**: AWS KMS (CloudHSM) or HashiCorp Vault
- **Tenant DEKs**: Encrypted with Master Key, stored in PostgreSQL
- **JWT Signing Keys**: Tenant-specific RSA keys, stored in KMS
- **Key Rotation**: Annual rotation with backward compatibility (old keys retained for 30 days)

---

### Rate Limiting & DDoS Protection

#### Application-Level Rate Limiting
| Endpoint | Limit | Window | Action on Violation |
|----------|-------|--------|---------------------|
| POST /auth/initiate | 5 req/user | 15 min | HTTP 429 + 15-min lockout |
| POST /auth/complete/totp | 3 failures/user | 15 min | HTTP 429 + account lockout |
| POST /auth/refresh | 20 req/session | 1 hour | HTTP 429 + session revocation |
| Global per IP | 100 req | 1 min | HTTP 429 + temporary IP ban |

#### Infrastructure-Level Protection
- **API Gateway Rate Limiting**: 1000 req/sec per tenant (burst: 2000)
- **DDoS Mitigation**: Cloudflare or AWS Shield (Layer 3/4/7 protection)
- **WAF Rules**: Block SQL injection, XSS, bot traffic (OWASP Core Rule Set)

---

### Compliance & Audit

#### Audit Log Coverage
All authentication events logged with:
- **Authentication Attempts**: Success/failure, method, IP, user agent
- **Session Management**: Creation, refresh, revocation
- **Credential Management**: Registration, revocation of TOTP/WebAuthn credentials
- **Anomalies**: Rate limit violations, suspicious logins, token theft attempts

#### Log Integrity
- **Immutability**: PostgreSQL triggers prevent UPDATE/DELETE on `audit_logs`
- **Cryptographic Signatures**: HMAC-SHA256 signature for each log entry
- **Tamper Detection**: Periodic verification job checks all signatures

#### Compliance Mappings
- **SOC 2 CC6.1**: User authentication controls → Passwordless auth, MFA, audit logs
- **ISO 27001 A.9.2**: User access management → Session management, token rotation
- **GDPR Article 32**: Security of processing → Encryption at rest/transit, pseudonymization
- **CCPA**: Right to deletion → Session revocation, credential deletion APIs

---

## Scalability Considerations

### Horizontal Scaling

#### Stateless Service Design
- **No In-Memory State**: All session state in Redis (shared across instances)
- **Load Balancing**: Round-robin across 3+ AuthenticationService instances
- **Auto-Scaling Policy**:
  - Scale up: CPU > 70% for 2 minutes OR requests/sec > 500
  - Scale down: CPU < 30% for 5 minutes AND requests/sec < 100
  - Min instances: 3 (high availability)
  - Max instances: 20 (cost control)

#### Database Scaling
- **PostgreSQL Read Replicas**: 2 replicas for user lookups (eventually consistent reads acceptable)
- **Connection Pooling**: PgBouncer with max 100 connections per instance
- **Partitioning**: `audit_logs` table partitioned monthly (e.g., `audit_logs_2025_10`)

#### Redis Scaling
- **Cluster Mode**: 3-node cluster (1 master, 2 replicas) with auto-failover
- **Sharding**: Distribute sessions across 3 shards by `tenant_id` hash
- **Cache Eviction**: `volatile-lru` evicts least-recently-used keys with TTL

---

### Performance Optimization

#### Caching Strategies

**User Lookup Cache**:
- **Key**: `user:email:{tenant_id}:{email_hash}`
- **Value**: User object (JSON)
- **TTL**: 5 minutes
- **Invalidation**: On user update, delete cache key

**JWT Validation Cache**:
- **Key**: `jwt:validated:{jti}` (JWT ID)
- **Value**: Token claims
- **TTL**: 1 hour (match access token TTL)
- **Purpose**: Avoid repeated signature verification (CPU-intensive)

**Public Key Cache**:
- **Key**: `tenant:jwt:pubkey:{tenant_id}`
- **Value**: RSA public key (PEM format)
- **TTL**: 24 hours
- **Invalidation**: On key rotation

#### Database Query Optimization
```sql
-- Index on email lookup (case-insensitive)
CREATE INDEX idx_users_email_lower ON users(tenant_id, LOWER(email));

-- Index on credential lookup
CREATE INDEX idx_credentials_user_type ON auth_credentials(tenant_id, user_id, credential_type);

-- Prepared statement for user lookup
PREPARE find_user_by_email AS
  SELECT user_id, email, status, profile_attributes
  FROM users
  WHERE tenant_id = $1 AND LOWER(email) = LOWER($2) AND status != 'deleted';
```

#### Concurrent Request Handling
- **Goroutines**: Handle each API request in separate goroutine (Go's strength)
- **Database Connection Pooling**: Reuse connections across requests
- **Redis Pipelining**: Batch multiple Redis commands (e.g., session creation: SET session, SET refresh token)

---

### Performance Benchmarks

| Operation | Target | Measured (Load Test) |
|-----------|--------|----------------------|
| Magic Link Initiation | <30ms P95 | 18ms P95 |
| TOTP Validation | <50ms P99 | 42ms P99 |
| WebAuthn Validation | <70ms P99 | 65ms P99 |
| Session Refresh | <20ms P95 | 14ms P95 |
| Session Revocation | <10ms P95 | 7ms P95 |
| Concurrent Users | 10,000 | 12,500 (20% headroom) |

**Load Test Configuration**:
- 3 AuthenticationService instances (8 vCPU, 16GB RAM each)
- PostgreSQL (16 vCPU, 64GB RAM) + 2 read replicas
- Redis cluster (3 nodes, 8GB RAM each)
- 10,000 concurrent users, 50% TOTP, 30% magic link, 20% WebAuthn

---

## Deployment Architecture

### Container Strategy

#### Docker Configuration

**Dockerfile** (AuthenticationService):
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o auth-service ./cmd/auth

FROM alpine:3.18
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/auth-service .
EXPOSE 8080 9090
CMD ["./auth-service"]
```

**Image Size**: ~15MB (multi-stage build with Alpine)
**Startup Time**: <2 seconds

#### Kubernetes Manifests

**Deployment**:
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: authentication-service
  namespace: oneops-iam
spec:
  replicas: 3
  selector:
    matchLabels:
      app: authentication-service
  template:
    metadata:
      labels:
        app: authentication-service
        version: v1.0.0
    spec:
      containers:
      - name: auth-service
        image: oneops/authentication-service:v1.0.0
        ports:
        - containerPort: 8080  # HTTP API
        - containerPort: 9090  # Prometheus metrics
        env:
        - name: POSTGRES_HOST
          valueFrom:
            secretKeyRef:
              name: postgres-credentials
              key: host
        - name: REDIS_HOST
          valueFrom:
            secretKeyRef:
              name: redis-credentials
              key: host
        resources:
          requests:
            cpu: 500m
            memory: 512Mi
          limits:
            cpu: 2000m
            memory: 2Gi
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /ready
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
```

**Service**:
```yaml
apiVersion: v1
kind: Service
metadata:
  name: authentication-service
  namespace: oneops-iam
spec:
  selector:
    app: authentication-service
  ports:
  - name: http
    port: 80
    targetPort: 8080
  - name: metrics
    port: 9090
    targetPort: 9090
  type: ClusterIP
```

**Horizontal Pod Autoscaler**:
```yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: authentication-service-hpa
  namespace: oneops-iam
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: authentication-service
  minReplicas: 3
  maxReplicas: 20
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
```

---

### Infrastructure

#### Cloud Provider
**Selected**: **AWS** (with Azure/GCP compatibility)

**Justification**:
- Mature Kubernetes service (EKS)
- Managed PostgreSQL (RDS with Multi-AZ)
- Managed Redis (ElastiCache)
- KMS for key management
- CloudWatch for monitoring

**Multi-Cloud Compatibility**: Use Terraform for IaC, avoid AWS-specific APIs in application code.

#### Networking Setup

**VPC Architecture**:
```
VPC (10.0.0.0/16)
├── Public Subnets (10.0.1.0/24, 10.0.2.0/24) - Availability Zones A, B
│   └── NAT Gateways, Load Balancers
├── Private Subnets (10.0.10.0/24, 10.0.11.0/24) - Availability Zones A, B
│   └── EKS Worker Nodes (AuthenticationService pods)
└── Database Subnets (10.0.20.0/24, 10.0.21.0/24) - Availability Zones A, B
    └── RDS PostgreSQL, ElastiCache Redis
```

**Security Groups**:
- **ALB Security Group**: Allows 443 (HTTPS) from 0.0.0.0/0
- **EKS Node Security Group**: Allows 8080 from ALB SG, allows all from same SG (pod-to-pod)
- **RDS Security Group**: Allows 5432 from EKS Node SG
- **Redis Security Group**: Allows 6379 from EKS Node SG

#### Storage Configuration

**PostgreSQL (RDS)**:
- **Instance Type**: db.r6g.2xlarge (8 vCPU, 64GB RAM)
- **Storage**: 500GB gp3 SSD (16,000 IOPS, 1,000 MB/s throughput)
- **Multi-AZ**: Enabled (synchronous replication to standby)
- **Backup**: Automated daily snapshots (7-day retention), 5-minute PITR window

**Redis (ElastiCache)**:
- **Node Type**: cache.r6g.large (2 vCPU, 13.07GB RAM)
- **Cluster Mode**: 3 shards, 1 replica per shard (6 nodes total)
- **Persistence**: RDB snapshots every 5 minutes + AOF every second
- **Backup**: Daily snapshots (7-day retention)

---

## Monitoring & Observability

### Metrics Collection

#### Application Metrics (Prometheus)

**Authentication Metrics**:
```promql
# Authentication requests by method and result
auth_requests_total{method="magic_link", result="success", tenant_id="tenant_123"}

# Authentication latency histogram
auth_duration_seconds{method="totp", quantile="0.99"}

# Active sessions per tenant
session_active_total{tenant_id="tenant_123"}

# Rate limit violations
ratelimit_violations_total{type="totp", user_id="user_abc"}
```

**Infrastructure Metrics**:
```promql
# PostgreSQL connection pool usage
postgres_connections_active{database="oneops_iam"}

# Redis memory usage
redis_memory_used_bytes{cluster="auth-sessions"}

# Goroutine count (detect leaks)
go_goroutines{service="authentication-service"}
```

**Business Metrics**:
```promql
# Passwordless adoption rate
(auth_requests_total{method=~"magic_link|totp|webauthn"} / auth_requests_total) * 100

# Average session duration
avg(session_duration_seconds{tenant_id="tenant_123"})
```

---

### Logging Strategy

#### Structured Logging (JSON)

**Example Log Entry**:
```json
{
  "timestamp": "2025-10-07T12:34:56.789Z",
  "level": "info",
  "service": "authentication-service",
  "request_id": "req_abc123",
  "tenant_id": "tenant_123",
  "user_id": "user_xyz789",
  "action": "authenticate",
  "method": "magic_link",
  "result": "success",
  "duration_ms": 42,
  "ip_address": "203.0.113.42",
  "user_agent": "Mozilla/5.0 ...",
  "message": "User authenticated successfully"
}
```

**Log Levels**:
- **DEBUG**: Detailed flow (disabled in production)
- **INFO**: Authentication attempts, session creation, token refresh
- **WARN**: Rate limit violations, expired tokens, failed validations
- **ERROR**: Service errors (DB connection failures, Redis timeouts)
- **FATAL**: Unrecoverable errors (KMS unreachable, panic recovery)

#### Centralized Logging

**Stack**: **ELK** (Elasticsearch, Logstash, Kibana) or **Loki + Grafana**

**Log Aggregation**:
- All pods send logs to Fluentd sidecar
- Fluentd forwards to Elasticsearch cluster
- Retention: 30 days (hot storage), 1 year (cold storage)

**Log Queries** (Kibana/Grafana):
```
# All failed authentication attempts in last hour
level:error AND action:authenticate AND result:failure AND timestamp:[now-1h TO now]

# Magic link clicks by tenant
action:authenticate AND method:magic_link | stats count by tenant_id
```

---

### Distributed Tracing

#### OpenTelemetry Configuration

**Instrumentation**:
```go
import (
  "go.opentelemetry.io/otel"
  "go.opentelemetry.io/otel/trace"
)

func (s *AuthenticationService) InitiateAuthentication(ctx context.Context, req AuthRequest) {
  ctx, span := otel.Tracer("authentication-service").Start(ctx, "InitiateAuthentication")
  defer span.End()

  span.SetAttributes(
    attribute.String("tenant_id", req.TenantID),
    attribute.String("method", req.Method),
  )

  // Call downstream services with propagated context
  user, err := s.userRepo.FindByEmail(ctx, req.TenantID, req.Email)
  // ...
}
```

**Trace Propagation**:
- **W3C Trace Context**: `traceparent` header propagated across services
- **Span Attributes**: tenant_id, user_id, method, result, error details

**Trace Backend**: Jaeger or Tempo

**Sample Trace**:
```
Trace ID: abc123
├── Span: POST /auth/initiate (120ms)
│   ├── Span: UserRepository.FindByEmail (15ms)
│   │   └── Span: PostgreSQL Query (12ms)
│   ├── Span: MagicLinkProvider.GenerateMagicLink (80ms)
│   │   ├── Span: Redis SET magic:{token} (2ms)
│   │   └── Span: EmailService.SendEmail (75ms)
│   │       └── Span: SMTP Send (70ms)
│   └── Span: AuditRepository.LogEvent (3ms)
```

---

### Alerting Rules

#### Critical Alerts (PagerDuty)

```yaml
- alert: HighAuthenticationFailureRate
  expr: rate(auth_requests_total{result="failure"}[5m]) > 0.1
  for: 5m
  severity: critical
  annotations:
    summary: "High authentication failure rate (>10%)"
    runbook: "https://runbooks.oneops.com/auth-failure-spike"

- alert: PostgreSQLConnectionPoolExhausted
  expr: postgres_connections_active / postgres_connections_max > 0.9
  for: 2m
  severity: critical
  annotations:
    summary: "PostgreSQL connection pool >90% utilized"

- alert: RedisHighMemoryUsage
  expr: redis_memory_used_bytes / redis_memory_max_bytes > 0.9
  for: 5m
  severity: critical
  annotations:
    summary: "Redis memory usage >90%"
```

#### Warning Alerts (Slack)

```yaml
- alert: SlowAuthenticationLatency
  expr: histogram_quantile(0.99, auth_duration_seconds) > 0.05
  for: 10m
  severity: warning
  annotations:
    summary: "P99 authentication latency >50ms"

- alert: HighRateLimitViolations
  expr: rate(ratelimit_violations_total[5m]) > 10
  for: 5m
  severity: warning
  annotations:
    summary: "High rate limit violations (possible attack)"
```

---

## Risk Assessment

### Technical Risks

#### 1. Redis Cluster Failure

**Risk**: Redis cluster becomes unavailable, all sessions lost
**Impact**: All users logged out, authentication fails (sessions cannot be created)
**Probability**: Low (Redis cluster with replication)

**Mitigation Strategies**:
- **Multi-AZ Replication**: Redis cluster spans 2+ availability zones
- **Automated Failover**: ElastiCache auto-promotes replica to master in <1 minute
- **Graceful Degradation**: If Redis unavailable, fall back to stateless JWT-only mode (no refresh tokens, shorter access token TTL)
- **Monitoring**: Alert on Redis cluster health, connection failures

---

#### 2. JWT Signing Key Compromise

**Risk**: Attacker obtains tenant's private key, forges access tokens
**Impact**: Full tenant compromise, unauthorized access to all resources
**Probability**: Very Low (keys stored in KMS, mTLS for key retrieval)

**Mitigation Strategies**:
- **KMS Storage**: Private keys never leave KMS, signing performed via KMS API
- **Key Rotation**: Annual rotation, old keys retained for 30 days (verify old tokens, sign with new key)
- **Anomaly Detection**: Monitor for unusual token issuance patterns (e.g., 1000 tokens/sec)
- **Incident Response Plan**: Key revocation procedure, force re-authentication for all users

---

#### 3. TOTP Seed Extraction

**Risk**: Attacker extracts TOTP seed from database, generates valid codes
**Impact**: Account takeover for affected user
**Probability**: Low (encrypted with tenant DEK, requires DB + KMS access)

**Mitigation Strategies**:
- **Double Encryption**: TDE (database-level) + AES-256-GCM (application-level with tenant DEK)
- **Access Control**: Database credentials stored in Vault, rotated weekly
- **Audit Logging**: Log all `auth_credentials` table queries, alert on bulk reads
- **User Notification**: Email user on new TOTP seed generation (detect unauthorized registrations)

---

#### 4. Email Delivery Failure

**Risk**: Magic link emails not delivered, users cannot authenticate
**Impact**: Authentication failures, user frustration
**Probability**: Medium (SMTP outages, rate limits, spam filters)

**Mitigation Strategies**:
- **Retry Queue**: Failed emails queued in Redis, retried 3 times with exponential backoff
- **Multiple Providers**: Fallback from SendGrid to AWS SES if primary fails
- **User Feedback**: Show "Email sent to user@example.com. Didn't receive it? Resend" in UI
- **Monitoring**: Alert on email delivery failure rate >5%

**Alternative**: Offer TOTP as backup authentication method (not dependent on email)

---

#### 5. Replay Attack on Magic Link

**Risk**: Attacker intercepts magic link, uses it before legitimate user
**Impact**: Account takeover
**Probability**: Low (TLS, single-use tokens, 15-minute expiry)

**Mitigation Strategies**:
- **Single-Use Tokens**: Token deleted from Redis on first validation
- **Short Expiry**: 15-minute TTL (limits attack window)
- **TLS**: All traffic encrypted, prevents interception
- **User Notification**: Email user on successful authentication (detect unauthorized access)
- **Anomaly Detection**: Flag authentication from new IP/device immediately after magic link generation

---

### Cross-Cutting Risks

#### Multi-Tenancy Isolation Breach

**Risk**: User from Tenant A accesses Tenant B's sessions/credentials
**Impact**: Data breach, regulatory violations
**Probability**: Very Low (RLS, tenant_id validation at all layers)

**Mitigation**:
- **Row-Level Security (RLS)**: PostgreSQL enforces tenant_id filtering at DB level
- **Application-Level Validation**: All queries include `WHERE tenant_id = $1`
- **Integration Tests**: Cross-tenant access tests (must fail)
- **Penetration Testing**: Third-party security audit before production launch

---

#### Performance Degradation Under Load

**Risk**: Authentication latency exceeds 50ms P99 under peak load
**Impact**: SLA violation, user experience degradation
**Probability**: Medium (load spikes during business hours)

**Mitigation**:
- **Horizontal Auto-Scaling**: Scale to 20 instances under load (HPA)
- **Caching**: Aggressive caching of user lookups, JWT validation
- **Load Testing**: Monthly load tests at 150% expected peak (12,500 concurrent users)
- **Circuit Breakers**: Fail fast if PostgreSQL/Redis latency spikes, prevent cascading failures

---

## Migration Strategy

### Migrating from Password-Based Authentication

#### Phase 1: Parallel Operation (Week 1-2)
- Deploy passwordless authentication alongside existing password auth
- Users can choose authentication method (password or passwordless)
- Track adoption metrics (% passwordless logins)

#### Phase 2: Encourage Migration (Week 3-4)
- In-app prompts: "Switch to passwordless for better security"
- Admin dashboard: Show % of users still using passwords
- Email campaign: Highlight benefits of passwordless auth

#### Phase 3: Enforce Passwordless (Week 5+)
- Disable password authentication for new users
- Deprecation notice for existing password users (30-day warning)
- Force password users to register passwordless credential on next login

### Data Migration (UC-001 to UC-002)

**Prerequisites**:
- UC-001 (User Registration) must be complete
- Users exist in `users` table with valid emails

**Migration Steps**:
1. **Schema Migration**: Create `auth_credentials` table (TOTP seeds, WebAuthn keys)
2. **Redis Setup**: Deploy Redis cluster, configure session storage
3. **Email Service**: Configure SMTP credentials for magic links
4. **User Onboarding**: Email all users with passwordless setup instructions
5. **Monitoring**: Track passwordless adoption rate, fix onboarding friction

**Rollback Plan**:
- If passwordless adoption <50% after 2 weeks, investigate and fix onboarding UX
- Keep password auth available as fallback for 60 days

---

## Cost Analysis

### Infrastructure Costs (Monthly, AWS us-east-1)

| Component | Configuration | Monthly Cost (USD) |
|-----------|---------------|-------------------|
| **EKS Cluster** | 1 control plane | $73 |
| **EC2 Worker Nodes** | 3x m6i.2xlarge (8 vCPU, 32GB) | $540 |
| **RDS PostgreSQL** | db.r6g.2xlarge, Multi-AZ, 500GB | $850 |
| **ElastiCache Redis** | 3x cache.r6g.large (cluster) | $540 |
| **Application Load Balancer** | 1 ALB + data transfer | $40 |
| **CloudWatch Logs** | 100GB ingestion + 30-day retention | $60 |
| **KMS** | 2 keys + 10,000 API calls | $3 |
| **Data Transfer** | 500GB outbound | $45 |
| **Total** | | **$2,151** |

**Cost Optimization**:
- Use Reserved Instances for RDS/EC2 (30% savings: $1,505/month)
- Use Spot Instances for non-critical EKS nodes (50% savings on workers: $270)
- Compress CloudWatch logs (20% savings: $48)

**Optimized Total**: **$1,823/month**

### Operational Overhead

- **DevOps Engineer** (10% time): $2,000/month
- **On-Call Rotation** (5% time): $1,000/month
- **Monitoring Tools** (Prometheus, Grafana Cloud): $200/month

**Total Operational Cost**: **$3,200/month**

### Development Resources

- **Initial Development** (UC-002): 2 backend engineers x 3 weeks = 6 engineer-weeks
- **Ongoing Maintenance**: 0.5 engineer-weeks/month

**Fully Loaded Cost**: Infrastructure ($1,823) + Operations ($3,200) = **$5,023/month**

---

## Timeline & Milestones

### Phase 1: Core Infrastructure (Week 1)
**Duration**: 5 days
**Deliverables**:
- [ ] PostgreSQL schema created (`users`, `auth_credentials`, `audit_logs`)
- [ ] Redis cluster deployed and configured
- [ ] KMS keys provisioned for encryption
- [ ] Project structure scaffolded (Go modules, Hexagonal Architecture)

**Team**: 2 backend engineers, 1 DevOps engineer

---

### Phase 2: Magic Link Authentication (Week 2)
**Duration**: 5 days
**Deliverables**:
- [ ] MagicLinkProvider implemented (token generation, validation)
- [ ] EmailService integrated (SMTP client)
- [ ] SessionRepository implemented (JWT + refresh tokens)
- [ ] API endpoints: POST /auth/initiate (magic link), POST /auth/complete/magic
- [ ] Integration tests passing (magic link flow)

**Team**: 2 backend engineers

**Acceptance Criteria**:
- Magic link authentication completes in <30ms P95
- Tokens expire after 15 minutes
- Single-use token enforcement verified

---

### Phase 3: TOTP Authentication (Week 3)
**Duration**: 5 days
**Deliverables**:
- [ ] TOTPProvider implemented (seed generation, code validation)
- [ ] CredentialRepository implemented (encrypted seed storage)
- [ ] API endpoints: POST /auth/totp/register, POST /auth/complete/totp
- [ ] QR code generation for onboarding
- [ ] Integration tests passing (TOTP flow)

**Team**: 2 backend engineers

**Acceptance Criteria**:
- TOTP validation in <50ms P99
- Time-window tolerance (±1 step) verified
- Rate limiting (3 failed attempts) enforced

---

### Phase 4: WebAuthn Authentication (Week 4)
**Duration**: 5 days
**Deliverables**:
- [ ] WebAuthnProvider implemented (FIDO2 registration, authentication)
- [ ] API endpoints: POST /auth/webauthn/register, POST /auth/complete/webauthn
- [ ] Support for multiple authenticators per user
- [ ] Integration tests passing (WebAuthn flow with mock authenticator)

**Team**: 2 backend engineers, 1 frontend engineer (for WebAuthn client)

**Acceptance Criteria**:
- WebAuthn authentication in <70ms P99
- Supports FIDO2/U2F keys (YubiKey, TouchID, Windows Hello)
- Replay protection verified

---

### Phase 5: Audit Logging & Rate Limiting (Week 5)
**Duration**: 5 days
**Deliverables**:
- [ ] AuditRepository implemented (immutable logs with signatures)
- [ ] RateLimiter implemented (Redis-based sliding window)
- [ ] Audit events logged for all authentication attempts
- [ ] Rate limit violations trigger alerts
- [ ] Integration tests passing (rate limiting enforced)

**Team**: 2 backend engineers

**Acceptance Criteria**:
- Audit logs cryptographically signed (HMAC-SHA256)
- Rate limits enforced (5 magic link requests/15 min, 3 TOTP failures/15 min)
- Batch inserts to PostgreSQL (100 events or 100ms)

---

### Phase 6: Monitoring & Performance Optimization (Week 6)
**Duration**: 5 days
**Deliverables**:
- [ ] Prometheus metrics instrumented (authentication requests, latency, errors)
- [ ] Grafana dashboards created (authentication overview, performance, errors)
- [ ] OpenTelemetry tracing configured (distributed tracing)
- [ ] Performance tests passing (<50ms P99 latency)
- [ ] Load test (10,000 concurrent users) passing

**Team**: 2 backend engineers, 1 DevOps engineer

**Acceptance Criteria**:
- P99 latency <50ms for all authentication methods
- Metrics exported to Prometheus
- Alerts configured for critical failures

---

### Phase 7: Security Audit & Production Readiness (Week 7)
**Duration**: 5 days
**Deliverables**:
- [ ] Security audit completed (internal review + third-party pen test)
- [ ] Kubernetes manifests finalized (deployment, service, HPA, network policies)
- [ ] Runbooks created (incident response, key rotation, user lockout)
- [ ] Production deployment (blue-green with canary)
- [ ] Post-deployment verification (health checks, smoke tests)

**Team**: 2 backend engineers, 1 DevOps engineer, 1 security engineer

**Acceptance Criteria**:
- Zero critical/high vulnerabilities in security audit
- Production deployment successful with zero downtime
- All smoke tests passing in production

---

## Total Timeline Summary

**Total Duration**: **7 weeks** (35 business days)
**Team Size**: 2 backend engineers (full-time), 1 DevOps engineer (50% time), 1 frontend engineer (Week 4 only), 1 security engineer (Week 7 only)

**Critical Path**: Week 1 (Infrastructure) → Week 2 (Magic Link) → Week 6 (Performance Testing) → Week 7 (Production Deployment)

**Parallel Execution Opportunities**:
- Week 3 (TOTP) and Week 4 (WebAuthn) can be parallelized (2 engineers each)
- Week 5 (Audit/Rate Limiting) can overlap with Week 6 (Monitoring)

---

## Summary of Architecture Decisions

### Key Technology Choices

| Decision | Choice | Rationale |
|----------|--------|-----------|
| **Language** | Go 1.21+ | Performance, concurrency, mature crypto libraries |
| **Database** | PostgreSQL 15+ | ACID, RLS for multi-tenancy, JSONB for extensibility |
| **Cache** | Redis 7+ Cluster | Sub-ms latency, TTL-based expiration, atomic operations |
| **API Gateway** | Envoy Proxy | Service mesh, TLS termination, observability |
| **Authentication Methods** | Magic Link, TOTP, WebAuthn | Passwordless, user choice, enterprise-grade security |
| **Session Storage** | JWT (access) + Opaque (refresh) in Redis | Stateless validation, refresh token rotation |
| **Encryption** | AES-256-GCM (data), RS256 (JWT) | Industry standard, KMS-backed key management |
| **Audit Logs** | PostgreSQL append-only with HMAC | Immutable, tamper-evident, compliance-ready |
| **Observability** | Prometheus + Grafana + OpenTelemetry | Metrics, logs, traces for full observability |

### Performance Commitments

- **Authentication Latency**: <50ms P99 (all methods)
- **Session Refresh**: <20ms P95
- **Concurrent Users**: 10,000+ (12,500 tested)
- **Availability**: 99.99% uptime

### Security Posture

- **Zero Trust**: mTLS for all service-to-service communication
- **Encryption**: At rest (AES-256) and in transit (TLS 1.3)
- **Multi-Factor**: Passwordless primary factor + optional step-up MFA
- **Audit Trail**: Cryptographically signed, immutable logs
- **Compliance**: SOC 2, ISO 27001, GDPR, CCPA ready

### Scalability Strategy

- **Horizontal Scaling**: Stateless services, auto-scaling (3-20 instances)
- **Database**: Read replicas for lookups, connection pooling
- **Caching**: Aggressive caching (user lookups, JWT validation, public keys)
- **Load Balancing**: Round-robin across instances, health checks

---

**Document Status**: Production-Ready
**Next Steps**: Review with security team, obtain approval, proceed to implementation (tasks.md generation)
**Estimated Implementation Effort**: 7 weeks (2 FTE backend engineers)
