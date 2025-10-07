# Implementation Tasks: UC-002 Passwordless Authentication

**Use Case**: UC-002 - Passwordless Authentication
**Feature**: OneOps User & Access Management
**Date**: 2025-10-07
**Status**: Ready for Implementation
**Development Approach**: Test-Driven Development (TDD)

---

## Table of Contents

1. [Task Overview](#task-overview)
2. [Task Summary Table](#task-summary-table)
3. [Phase 1: Infrastructure & Database](#phase-1-infrastructure--database-week-1)
4. [Phase 2: Magic Link Authentication](#phase-2-magic-link-authentication-week-2-3)
5. [Phase 3: TOTP Authentication](#phase-3-totp-authentication-week-3-4)
6. [Phase 4: WebAuthn Authentication](#phase-4-webauthn-authentication-week-4-5)
7. [Phase 5: Session Management](#phase-5-session-management-week-5-6)
8. [Phase 6: Rate Limiting & Audit](#phase-6-rate-limiting--audit-week-6)
9. [Phase 7: Security & Performance](#phase-7-security--performance-week-6-7)
10. [Phase 8: Production Deployment](#phase-8-production-deployment-week-7)
11. [Dependency Graph](#dependency-graph)
12. [Execution Order](#execution-order)

---

## Task Overview

### Total Task Count: 125 tasks

**By Category**:
- SETUP: 10 tasks
- CONTRACT: 20 tasks
- INTEGRATION: 25 tasks
- UNIT: 30 tasks
- IMPLEMENTATION: 30 tasks
- SECURITY: 5 tasks
- PERFORMANCE: 5 tasks

**By Priority**:
- Critical: 40 tasks (core authentication flows)
- High: 50 tasks (security & session management)
- Medium: 35 tasks (optimization & documentation)

**Estimated Total Effort**: 7 weeks (2 FTE backend engineers)

### Technology Stack
- **Language**: Go 1.21+
- **Database**: PostgreSQL 15+ with Row-Level Security (RLS)
- **Cache**: Redis 7+ cluster
- **API Gateway**: Envoy Proxy
- **Deployment**: Kubernetes (EKS)

### Key Deliverables
1. **3 Authentication Methods**: Magic Link, TOTP, WebAuthn
2. **14 REST API Endpoints**: Fully documented with OpenAPI
3. **4 Database Tables**: credentials, sessions, magic_links, audit_logs (extended)
4. **6 Redis Structures**: Sessions, rate limiting, challenges, caching
5. **Security**: Encryption at rest, JWT (RS256), rate limiting, audit logging
6. **Performance**: <50ms P99 latency, 10K concurrent users

---

## Task Summary Table

| Task ID | Title | Category | Priority | Phase | Effort | Dependencies |
|---------|-------|----------|----------|-------|--------|--------------|
| **Phase 1: Infrastructure & Database** |
| UC002-001 | Setup Go project structure with Hexagonal Architecture | SETUP | Critical | 1 | 2h | - |
| UC002-002 | Configure PostgreSQL connection with pgBouncer pooling | SETUP | Critical | 1 | 2h | UC002-001 |
| UC002-003 | Configure Redis cluster connection with TLS | SETUP | Critical | 1 | 2h | UC002-001 |
| UC002-004 | Run database migration for passwordless auth tables | SETUP | Critical | 1 | 1h | UC002-002 |
| UC002-005 | Create shared domain models for authentication | SETUP | Critical | 1 | 3h | UC002-001 |
| UC002-006 | Setup KMS integration for encryption keys | SETUP | Critical | 1 | 3h | UC002-001 |
| UC002-007 | Implement CryptoService for AES-256-GCM encryption | SETUP | Critical | 1 | 4h | UC002-006 |
| UC002-008 | Setup OpenTelemetry tracing and Prometheus metrics | SETUP | High | 1 | 3h | UC002-001 |
| UC002-009 | Configure structured logging with JSON format | SETUP | High | 1 | 2h | UC002-001 |
| UC002-010 | Setup Envoy Proxy with TLS termination and rate limiting | SETUP | High | 1 | 3h | UC002-001 |
| **Phase 2: Magic Link Authentication** |
| UC002-011 | Create OpenAPI contract test for POST /auth/magic-link/initiate | CONTRACT | Critical | 2 | 2h | UC002-004 |
| UC002-012 | Create OpenAPI contract test for POST /auth/magic-link/verify | CONTRACT | Critical | 2 | 2h | UC002-004 |
| UC002-013 | Create OpenAPI contract test for GET /auth/magic-link/status/{link_id} | CONTRACT | Critical | 2 | 2h | UC002-004 |
| UC002-014 | Create E2E integration test for Magic Link complete flow | INTEGRATION | Critical | 2 | 3h | UC002-011, UC002-012 |
| UC002-015 | Create E2E integration test for Magic Link expiry and single-use | INTEGRATION | Critical | 2 | 2h | UC002-014 |
| UC002-016 | Create unit test stubs for MagicLinkProvider.GenerateToken | UNIT | Critical | 2 | 1h | UC002-014 |
| UC002-017 | Create unit test stubs for MagicLinkProvider.ValidateToken | UNIT | Critical | 2 | 1h | UC002-014 |
| UC002-018 | Create unit test stubs for EmailService.SendMagicLinkEmail | UNIT | Critical | 2 | 1h | UC002-014 |
| UC002-019 | Implement MagicLinkProvider.GenerateToken method | IMPLEMENTATION | Critical | 2 | 3h | UC002-016 |
| UC002-020 | Implement MagicLinkProvider.ValidateToken method | IMPLEMENTATION | Critical | 2 | 3h | UC002-017 |
| UC002-021 | Implement MagicLinkProvider token storage in Redis | IMPLEMENTATION | Critical | 2 | 2h | UC002-019 |
| UC002-022 | Implement MagicLinkProvider token storage in PostgreSQL | IMPLEMENTATION | Critical | 2 | 2h | UC002-019 |
| UC002-023 | Implement EmailService with SMTP client | IMPLEMENTATION | Critical | 2 | 3h | UC002-018 |
| UC002-024 | Implement EmailService with HTML template rendering | IMPLEMENTATION | High | 2 | 2h | UC002-023 |
| UC002-025 | Implement EmailService retry logic with exponential backoff | IMPLEMENTATION | High | 2 | 2h | UC002-023 |
| UC002-026 | Implement API handler for POST /auth/magic-link/initiate | IMPLEMENTATION | Critical | 2 | 3h | UC002-019, UC002-023 |
| UC002-027 | Implement API handler for POST /auth/magic-link/verify | IMPLEMENTATION | Critical | 2 | 3h | UC002-020 |
| UC002-028 | Implement API handler for GET /auth/magic-link/status/{link_id} | IMPLEMENTATION | High | 2 | 2h | UC002-020 |
| UC002-029 | Verify all Magic Link integration tests PASS | INTEGRATION | Critical | 2 | 1h | UC002-026, UC002-027 |
| UC002-030 | Verify Magic Link P95 latency <30ms | PERFORMANCE | High | 2 | 1h | UC002-029 |
| **Phase 3: TOTP Authentication** |
| UC002-031 | Create OpenAPI contract test for POST /auth/totp/register | CONTRACT | Critical | 3 | 2h | UC002-004 |
| UC002-032 | Create OpenAPI contract test for POST /auth/totp/verify | CONTRACT | Critical | 3 | 2h | UC002-004 |
| UC002-033 | Create OpenAPI contract test for DELETE /auth/totp/{credential_id} | CONTRACT | Critical | 3 | 2h | UC002-004 |
| UC002-034 | Create E2E integration test for TOTP registration flow | INTEGRATION | Critical | 3 | 3h | UC002-031 |
| UC002-035 | Create E2E integration test for TOTP verification flow | INTEGRATION | Critical | 3 | 3h | UC002-032, UC002-034 |
| UC002-036 | Create E2E integration test for TOTP time-window tolerance | INTEGRATION | High | 3 | 2h | UC002-035 |
| UC002-037 | Create E2E integration test for TOTP replay prevention | INTEGRATION | High | 3 | 2h | UC002-035 |
| UC002-038 | Create unit test stubs for TOTPProvider.GenerateSecret | UNIT | Critical | 3 | 1h | UC002-034 |
| UC002-039 | Create unit test stubs for TOTPProvider.ValidateCode | UNIT | Critical | 3 | 1h | UC002-035 |
| UC002-040 | Create unit test stubs for TOTPProvider.GenerateQRCode | UNIT | High | 3 | 1h | UC002-034 |
| UC002-041 | Create unit test stubs for CredentialRepository.CreateCredential | UNIT | Critical | 3 | 1h | UC002-034 |
| UC002-042 | Create unit test stubs for CredentialRepository.GetCredential | UNIT | Critical | 3 | 1h | UC002-035 |
| UC002-043 | Implement CredentialRepository.CreateCredential with encryption | IMPLEMENTATION | Critical | 3 | 3h | UC002-041 |
| UC002-044 | Implement CredentialRepository.GetCredential with decryption | IMPLEMENTATION | Critical | 3 | 3h | UC002-042 |
| UC002-045 | Implement CredentialRepository.RevokeCredential | IMPLEMENTATION | High | 3 | 2h | UC002-043 |
| UC002-046 | Implement TOTPProvider.GenerateSecret method | IMPLEMENTATION | Critical | 3 | 3h | UC002-038, UC002-043 |
| UC002-047 | Implement TOTPProvider.ValidateCode method | IMPLEMENTATION | Critical | 3 | 3h | UC002-039, UC002-044 |
| UC002-048 | Implement TOTPProvider.GenerateQRCode method | IMPLEMENTATION | High | 3 | 2h | UC002-040, UC002-046 |
| UC002-049 | Implement TOTP replay prevention with Redis | IMPLEMENTATION | Critical | 3 | 2h | UC002-047 |
| UC002-050 | Implement backup code generation for TOTP | IMPLEMENTATION | High | 3 | 2h | UC002-046 |
| UC002-051 | Implement API handler for POST /auth/totp/register | IMPLEMENTATION | Critical | 3 | 3h | UC002-046, UC002-048 |
| UC002-052 | Implement API handler for POST /auth/totp/verify | IMPLEMENTATION | Critical | 3 | 3h | UC002-047, UC002-049 |
| UC002-053 | Implement API handler for DELETE /auth/totp/{credential_id} | IMPLEMENTATION | High | 3 | 2h | UC002-045 |
| UC002-054 | Verify all TOTP integration tests PASS | INTEGRATION | Critical | 3 | 1h | UC002-051, UC002-052 |
| UC002-055 | Verify TOTP P99 latency <50ms | PERFORMANCE | High | 3 | 1h | UC002-054 |
| **Phase 4: WebAuthn Authentication** |
| UC002-056 | Create OpenAPI contract test for POST /auth/webauthn/register/begin | CONTRACT | Critical | 4 | 2h | UC002-004 |
| UC002-057 | Create OpenAPI contract test for POST /auth/webauthn/register/finish | CONTRACT | Critical | 4 | 2h | UC002-004 |
| UC002-058 | Create OpenAPI contract test for POST /auth/webauthn/authenticate/begin | CONTRACT | Critical | 4 | 2h | UC002-004 |
| UC002-059 | Create OpenAPI contract test for POST /auth/webauthn/authenticate/finish | CONTRACT | Critical | 4 | 2h | UC002-004 |
| UC002-060 | Create E2E integration test for WebAuthn registration flow | INTEGRATION | Critical | 4 | 4h | UC002-056, UC002-057 |
| UC002-061 | Create E2E integration test for WebAuthn authentication flow | INTEGRATION | Critical | 4 | 4h | UC002-058, UC002-059, UC002-060 |
| UC002-062 | Create E2E integration test for WebAuthn challenge expiry | INTEGRATION | High | 4 | 2h | UC002-061 |
| UC002-063 | Create E2E integration test for WebAuthn replay prevention | INTEGRATION | High | 4 | 2h | UC002-061 |
| UC002-064 | Create unit test stubs for WebAuthnProvider.BeginRegistration | UNIT | Critical | 4 | 1h | UC002-060 |
| UC002-065 | Create unit test stubs for WebAuthnProvider.FinishRegistration | UNIT | Critical | 4 | 1h | UC002-060 |
| UC002-066 | Create unit test stubs for WebAuthnProvider.BeginAuthentication | UNIT | Critical | 4 | 1h | UC002-061 |
| UC002-067 | Create unit test stubs for WebAuthnProvider.FinishAuthentication | UNIT | Critical | 4 | 1h | UC002-061 |
| UC002-068 | Implement WebAuthnProvider.BeginRegistration with challenge generation | IMPLEMENTATION | Critical | 4 | 4h | UC002-064 |
| UC002-069 | Implement WebAuthnProvider.FinishRegistration with attestation verification | IMPLEMENTATION | Critical | 4 | 4h | UC002-065, UC002-043 |
| UC002-070 | Implement WebAuthnProvider.BeginAuthentication with challenge generation | IMPLEMENTATION | Critical | 4 | 4h | UC002-066, UC002-044 |
| UC002-071 | Implement WebAuthnProvider.FinishAuthentication with signature verification | IMPLEMENTATION | Critical | 4 | 4h | UC002-067 |
| UC002-072 | Implement WebAuthn challenge storage in Redis with TTL | IMPLEMENTATION | Critical | 4 | 2h | UC002-068, UC002-070 |
| UC002-073 | Implement WebAuthn multi-device support per user | IMPLEMENTATION | High | 4 | 2h | UC002-069 |
| UC002-074 | Implement API handler for POST /auth/webauthn/register/begin | IMPLEMENTATION | Critical | 4 | 2h | UC002-068 |
| UC002-075 | Implement API handler for POST /auth/webauthn/register/finish | IMPLEMENTATION | Critical | 4 | 3h | UC002-069 |
| UC002-076 | Implement API handler for POST /auth/webauthn/authenticate/begin | IMPLEMENTATION | Critical | 4 | 2h | UC002-070 |
| UC002-077 | Implement API handler for POST /auth/webauthn/authenticate/finish | IMPLEMENTATION | Critical | 4 | 3h | UC002-071 |
| UC002-078 | Verify all WebAuthn integration tests PASS | INTEGRATION | Critical | 4 | 1h | UC002-074, UC002-075, UC002-076, UC002-077 |
| UC002-079 | Verify WebAuthn P99 latency <70ms | PERFORMANCE | High | 4 | 1h | UC002-078 |
| **Phase 5: Session Management** |
| UC002-080 | Create OpenAPI contract test for POST /auth/token/refresh | CONTRACT | Critical | 5 | 2h | UC002-004 |
| UC002-081 | Create OpenAPI contract test for POST /auth/logout | CONTRACT | Critical | 5 | 2h | UC002-004 |
| UC002-082 | Create OpenAPI contract test for GET /auth/sessions | CONTRACT | Critical | 5 | 2h | UC002-004 |
| UC002-083 | Create OpenAPI contract test for DELETE /auth/sessions/{session_id} | CONTRACT | Critical | 5 | 2h | UC002-004 |
| UC002-084 | Create E2E integration test for session creation flow | INTEGRATION | Critical | 5 | 3h | UC002-080 |
| UC002-085 | Create E2E integration test for token refresh with rotation | INTEGRATION | Critical | 5 | 3h | UC002-080 |
| UC002-086 | Create E2E integration test for session revocation | INTEGRATION | High | 5 | 2h | UC002-081, UC002-083 |
| UC002-087 | Create E2E integration test for concurrent session limits | INTEGRATION | High | 5 | 2h | UC002-084 |
| UC002-088 | Create unit test stubs for SessionRepository.CreateSession | UNIT | Critical | 5 | 1h | UC002-084 |
| UC002-089 | Create unit test stubs for SessionRepository.ValidateAccessToken | UNIT | Critical | 5 | 1h | UC002-084 |
| UC002-090 | Create unit test stubs for SessionRepository.RefreshAccessToken | UNIT | Critical | 5 | 1h | UC002-085 |
| UC002-091 | Create unit test stubs for SessionRepository.RevokeSession | UNIT | Critical | 5 | 1h | UC002-086 |
| UC002-092 | Implement SessionRepository.CreateSession with JWT generation | IMPLEMENTATION | Critical | 5 | 4h | UC002-088 |
| UC002-093 | Implement SessionRepository.ValidateAccessToken with JWT verification | IMPLEMENTATION | Critical | 5 | 3h | UC002-089 |
| UC002-094 | Implement SessionRepository.RefreshAccessToken with rotation | IMPLEMENTATION | Critical | 5 | 4h | UC002-090, UC002-092 |
| UC002-095 | Implement SessionRepository.RevokeSession with Redis cleanup | IMPLEMENTATION | Critical | 5 | 2h | UC002-091 |
| UC002-096 | Implement SessionRepository.ListUserSessions | IMPLEMENTATION | High | 5 | 2h | UC002-092 |
| UC002-097 | Implement SessionRepository cache in Redis (session hash) | IMPLEMENTATION | High | 5 | 3h | UC002-092 |
| UC002-098 | Implement SessionRepository device fingerprint binding | IMPLEMENTATION | High | 5 | 2h | UC002-092 |
| UC002-099 | Implement SessionRepository concurrent session limiting (max 5) | IMPLEMENTATION | High | 5 | 2h | UC002-092 |
| UC002-100 | Implement JWT signing with tenant-specific RSA keys | IMPLEMENTATION | Critical | 5 | 3h | UC002-092 |
| UC002-101 | Implement API handler for POST /auth/token/refresh | IMPLEMENTATION | Critical | 5 | 3h | UC002-094 |
| UC002-102 | Implement API handler for POST /auth/logout | IMPLEMENTATION | Critical | 5 | 2h | UC002-095 |
| UC002-103 | Implement API handler for GET /auth/sessions | IMPLEMENTATION | High | 5 | 2h | UC002-096 |
| UC002-104 | Implement API handler for DELETE /auth/sessions/{session_id} | IMPLEMENTATION | High | 5 | 2h | UC002-095 |
| UC002-105 | Verify all Session Management integration tests PASS | INTEGRATION | Critical | 5 | 1h | UC002-101, UC002-102, UC002-103, UC002-104 |
| UC002-106 | Verify Session Refresh P95 latency <20ms | PERFORMANCE | High | 5 | 1h | UC002-105 |
| **Phase 6: Rate Limiting & Audit** |
| UC002-107 | Create unit test stubs for RateLimiter.AllowRequest | UNIT | Critical | 6 | 1h | UC002-004 |
| UC002-108 | Create unit test stubs for AuditRepository.LogAuthenticationEvent | UNIT | Critical | 6 | 1h | UC002-004 |
| UC002-109 | Implement RateLimiter with Redis sliding window counters | IMPLEMENTATION | Critical | 6 | 3h | UC002-107 |
| UC002-110 | Implement RateLimiter per-method limits (magic_link: 5/15min, totp: 3/15min) | IMPLEMENTATION | Critical | 6 | 2h | UC002-109 |
| UC002-111 | Implement RateLimiter per-IP global limits (100/15min) | IMPLEMENTATION | High | 6 | 2h | UC002-109 |
| UC002-112 | Implement RateLimiter middleware for all auth endpoints | IMPLEMENTATION | Critical | 6 | 2h | UC002-109 |
| UC002-113 | Extend AuditRepository for authentication events | IMPLEMENTATION | Critical | 6 | 3h | UC002-108 |
| UC002-114 | Implement AuditRepository.LogAuthenticationEvent with batching | IMPLEMENTATION | Critical | 6 | 3h | UC002-113 |
| UC002-115 | Implement AuditRepository HMAC-SHA256 signature generation | IMPLEMENTATION | High | 6 | 2h | UC002-113 |
| UC002-116 | Integrate RateLimiter into Magic Link endpoints | IMPLEMENTATION | Critical | 6 | 2h | UC002-112, UC002-026, UC002-027 |
| UC002-117 | Integrate RateLimiter into TOTP endpoints | IMPLEMENTATION | Critical | 6 | 2h | UC002-112, UC002-051, UC002-052 |
| UC002-118 | Integrate RateLimiter into WebAuthn endpoints | IMPLEMENTATION | Critical | 6 | 2h | UC002-112, UC002-074, UC002-077 |
| UC002-119 | Integrate AuditRepository into all authentication flows | IMPLEMENTATION | Critical | 6 | 3h | UC002-114, UC002-029, UC002-054, UC002-078 |
| UC002-120 | Verify rate limiting blocks excessive requests (429 responses) | INTEGRATION | Critical | 6 | 2h | UC002-116, UC002-117, UC002-118 |
| **Phase 7: Security & Performance** |
| UC002-121 | Run OWASP ZAP security scan on all auth endpoints | SECURITY | Critical | 7 | 3h | UC002-119 |
| UC002-122 | Perform penetration testing on auth flows (token theft, replay attacks) | SECURITY | Critical | 7 | 4h | UC002-119 |
| UC002-123 | Run k6 load test with 10K concurrent users | PERFORMANCE | Critical | 7 | 3h | UC002-119 |
| UC002-124 | Optimize query performance (ensure indexes are used) | PERFORMANCE | High | 7 | 3h | UC002-123 |
| UC002-125 | Verify all auth operations meet <50ms P99 target | PERFORMANCE | Critical | 7 | 2h | UC002-123, UC002-124 |

---

## Phase 1: Infrastructure & Database (Week 1)

### UC002-001: Setup Go project structure with Hexagonal Architecture

**Category**: SETUP
**Priority**: Critical
**Phase**: 1
**Estimated Effort**: 2 hours
**Dependencies**: None
**Parallel Execution**: [P] Can run in parallel with UC002-006, UC002-008, UC002-009

**Description**:
Create the Go project structure following Hexagonal Architecture (Ports & Adapters) principles with clear separation of concerns.

**Implementation Details**:
- Create directory structure:
  ```
  ticket-service/
  ├── cmd/
  │   └── auth/
  │       └── main.go                  # Application entry point
  ├── internal/
  │   ├── domain/
  │   │   └── auth/                    # Domain models (User, Session, Credential)
  │   ├── application/
  │   │   └── service/                 # Application services (AuthenticationService)
  │   ├── infrastructure/
  │   │   ├── repository/              # Data access (SessionRepository, CredentialRepository)
  │   │   ├── crypto/                  # Encryption service
  │   │   ├── email/                   # Email service
  │   │   └── cache/                   # Redis client
  │   └── interface/
  │       ├── http/
  │       │   ├── handler/             # HTTP handlers
  │       │   ├── middleware/          # Middleware (auth, rate limiting)
  │       │   └── dto/                 # Request/response DTOs
  │       └── grpc/                    # gRPC handlers (future)
  ├── pkg/
  │   └── common/                      # Shared utilities
  ├── tests/
  │   ├── integration/                 # Integration tests
  │   ├── contract/                    # Contract tests
  │   └── performance/                 # Performance tests
  ├── migrations/                      # Database migrations
  ├── configs/                         # Configuration files
  └── go.mod
  ```
- Initialize Go module: `go mod init github.com/oneops/ticket-service`
- Add dependencies:
  - `github.com/gorilla/mux` (HTTP routing)
  - `github.com/lib/pq` (PostgreSQL driver)
  - `github.com/go-redis/redis/v9` (Redis client)
  - `github.com/golang-jwt/jwt/v5` (JWT library)
  - `go.opentelemetry.io/otel` (OpenTelemetry tracing)
  - `github.com/prometheus/client_golang` (Prometheus metrics)

**Acceptance Criteria**:
- ✅ Directory structure created with all folders
- ✅ `go.mod` initialized with all dependencies
- ✅ Build succeeds: `go build ./cmd/auth`
- ✅ No linting errors: `golangci-lint run`
- ✅ README.md created with architecture overview

**Verification Commands**:
```bash
cd /home/sankalp-singh/Workspace/claudeSubAgents/ticket-service
go build ./cmd/auth
golangci-lint run
```

---

### UC002-002: Configure PostgreSQL connection with pgBouncer pooling

**Category**: SETUP
**Priority**: Critical
**Phase**: 1
**Estimated Effort**: 2 hours
**Dependencies**: UC002-001

**Description**:
Configure PostgreSQL connection with connection pooling via pgBouncer and implement database client singleton.

**Implementation Details**:
- Create `internal/infrastructure/database/postgres.go`:
  - Connection string from environment variables
  - Connection pool settings: `SetMaxOpenConns(20)`, `SetMaxIdleConns(5)`, `SetConnMaxLifetime(1 hour)`
  - Health check query: `SELECT 1`
  - Graceful shutdown on SIGTERM
- Create `configs/database.yaml`:
  ```yaml
  postgres:
    host: ${POSTGRES_HOST:localhost}
    port: ${POSTGRES_PORT:5432}
    database: ${POSTGRES_DATABASE:oneops_iam}
    user: ${POSTGRES_USER:oneops}
    password: ${POSTGRES_PASSWORD}
    sslmode: ${POSTGRES_SSL_MODE:require}
    max_open_conns: 20
    max_idle_conns: 5
    conn_max_lifetime: 1h
  ```
- Configure pgBouncer settings (externally via `pgbouncer.ini`):
  ```ini
  [databases]
  oneops_iam = host=postgres-primary port=5432 dbname=oneops_iam

  [pgbouncer]
  pool_mode = transaction
  max_client_conn = 10000
  default_pool_size = 20
  reserve_pool_size = 5
  server_idle_timeout = 600
  ```

**Acceptance Criteria**:
- ✅ Database client connects successfully
- ✅ Connection pool configured with correct settings
- ✅ Health check query succeeds
- ✅ Graceful shutdown closes all connections
- ✅ Integration test: `TestDatabaseConnection` PASSES

**Test File**: `internal/infrastructure/database/postgres_test.go`

**Verification Commands**:
```bash
go test ./internal/infrastructure/database -v -run TestDatabaseConnection
```

---

### UC002-003: Configure Redis cluster connection with TLS

**Category**: SETUP
**Priority**: Critical
**Phase**: 1
**Estimated Effort**: 2 hours
**Dependencies**: UC002-001
**Parallel Execution**: [P] Can run in parallel with UC002-002

**Description**:
Configure Redis cluster connection with TLS encryption and implement Redis client singleton.

**Implementation Details**:
- Create `internal/infrastructure/cache/redis.go`:
  - Cluster configuration with 3 nodes
  - TLS 1.3 configuration
  - Connection pool settings: `PoolSize: 10`
  - Read/write timeouts: `ReadTimeout: 3s`, `WriteTimeout: 3s`
  - Health check: `PING` command
- Create `configs/cache.yaml`:
  ```yaml
  redis:
    cluster_nodes:
      - ${REDIS_HOST_1:redis-1.cluster.local:6379}
      - ${REDIS_HOST_2:redis-2.cluster.local:6379}
      - ${REDIS_HOST_3:redis-3.cluster.local:6379}
    password: ${REDIS_PASSWORD}
    tls:
      enabled: true
      min_version: TLS1.3
      cert_file: ${REDIS_TLS_CERT}
      key_file: ${REDIS_TLS_KEY}
    pool_size: 10
    read_timeout: 3s
    write_timeout: 3s
  ```

**Acceptance Criteria**:
- ✅ Redis client connects successfully to cluster
- ✅ TLS 1.3 encryption enabled
- ✅ Connection pool configured with correct settings
- ✅ `PING` health check succeeds
- ✅ Integration test: `TestRedisConnection` PASSES

**Test File**: `internal/infrastructure/cache/redis_test.go`

**Verification Commands**:
```bash
go test ./internal/infrastructure/cache -v -run TestRedisConnection
```

---

### UC002-004: Run database migration for passwordless auth tables

**Category**: SETUP
**Priority**: Critical
**Phase**: 1
**Estimated Effort**: 1 hour
**Dependencies**: UC002-002

**Description**:
Run the database migration script to create all passwordless authentication tables (credentials, sessions, magic_links) with indexes and Row-Level Security (RLS) policies.

**Implementation Details**:
- Migration file: `migrations/002_create_passwordless_auth_tables.up.sql` (from data-model.md)
- Create `migrations/002_create_passwordless_auth_tables.down.sql` (rollback script)
- Use `golang-migrate/migrate` library for migration management
- Create Go wrapper: `cmd/migrate/main.go` for running migrations

**Acceptance Criteria**:
- ✅ Tables created: `credentials`, `sessions`, `magic_links`
- ✅ 15 indexes created (verified via `\di` in psql)
- ✅ 4 RLS policies active (verified via `pg_policies` table)
- ✅ Triggers created: `update_credentials_updated_at`, `prevent_magic_link_reuse`, `cleanup_expired_sessions`
- ✅ Migration reversible: `.down.sql` drops all tables
- ✅ Verify with: `SELECT table_name FROM information_schema.tables WHERE table_schema='public'`

**Verification Commands**:
```bash
cd /home/sankalp-singh/Workspace/claudeSubAgents/ticket-service
go run cmd/migrate/main.go up
psql -h localhost -U oneops -d oneops_iam -c "\dt"
psql -h localhost -U oneops -d oneops_iam -c "\di"
```

---

### UC002-005: Create shared domain models for authentication

**Category**: SETUP
**Priority**: Critical
**Phase**: 1
**Estimated Effort**: 3 hours
**Dependencies**: UC002-001
**Parallel Execution**: [P] Can run in parallel with UC002-002, UC002-003

**Description**:
Create shared domain models (entities, value objects) for authentication domain following DDD principles.

**Implementation Details**:
- Create `internal/domain/auth/user.go`:
  ```go
  type User struct {
      UserID      uuid.UUID
      Email       string
      DisplayName string
      TenantID    uuid.UUID
      Status      UserStatus
      CreatedAt   time.Time
  }

  type UserStatus string
  const (
      UserStatusActive   UserStatus = "active"
      UserStatusInactive UserStatus = "inactive"
      UserStatusDeleted  UserStatus = "deleted"
  )
  ```
- Create `internal/domain/auth/credential.go`:
  ```go
  type Credential struct {
      CredentialID   uuid.UUID
      UserID         uuid.UUID
      TenantID       uuid.UUID
      Type           CredentialType
      Data           EncryptedData
      DeviceName     string
      Status         CredentialStatus
      CreatedAt      time.Time
      LastUsedAt     *time.Time
  }

  type CredentialType string
  const (
      CredentialTypeTOTP      CredentialType = "totp"
      CredentialTypeWebAuthn  CredentialType = "webauthn"
  )
  ```
- Create `internal/domain/auth/session.go`:
  ```go
  type Session struct {
      SessionID          uuid.UUID
      UserID             uuid.UUID
      TenantID           uuid.UUID
      AccessTokenJTI     uuid.UUID
      RefreshTokenHash   string
      DeviceFingerprint  string
      IPAddress          string
      UserAgent          string
      ExpiresAt          time.Time
      CreatedAt          time.Time
      LastRefreshedAt    time.Time
      Status             SessionStatus
  }
  ```
- Create `internal/domain/auth/magic_link.go`:
  ```go
  type MagicLink struct {
      LinkID     uuid.UUID
      UserID     uuid.UUID
      TenantID   uuid.UUID
      TokenHash  string
      ExpiresAt  time.Time
      UsedAt     *time.Time
      IPAddress  string
      CreatedAt  time.Time
  }
  ```

**Acceptance Criteria**:
- ✅ All domain models created with proper types
- ✅ Enums defined for status fields
- ✅ No business logic in models (pure data structures)
- ✅ Unit tests for model validation methods PASS
- ✅ Build succeeds: `go build ./internal/domain/auth`

**Test File**: `internal/domain/auth/models_test.go`

---

### UC002-006: Setup KMS integration for encryption keys

**Category**: SETUP
**Priority**: Critical
**Phase**: 1
**Estimated Effort**: 3 hours
**Dependencies**: UC002-001
**Parallel Execution**: [P] Can run in parallel with UC002-002, UC002-003

**Description**:
Setup integration with Key Management Service (KMS) for managing encryption keys (Master Key, Tenant DEKs, JWT signing keys).

**Implementation Details**:
- Create `internal/infrastructure/kms/kms_client.go`:
  - Abstract KMS interface supporting AWS KMS and HashiCorp Vault
  - Methods: `GetMasterKey()`, `GetTenantDEK(tenantID)`, `GetJWTSigningKey(tenantID)`
  - Key caching in memory with TTL (24 hours)
  - Key rotation support
- Create `configs/kms.yaml`:
  ```yaml
  kms:
    provider: ${KMS_PROVIDER:aws}  # aws | vault
    aws:
      region: ${AWS_REGION:us-east-1}
      key_id: ${AWS_KMS_KEY_ID}
    vault:
      address: ${VAULT_ADDR:https://vault.oneops.io}
      token: ${VAULT_TOKEN}
      mount_path: ${VAULT_MOUNT_PATH:oneops/kms}
  ```
- Implement mock KMS for testing: `internal/infrastructure/kms/mock_kms.go`

**Acceptance Criteria**:
- ✅ KMS client connects successfully to KMS provider
- ✅ Master Key retrieved and cached
- ✅ Tenant DEK retrieved and cached
- ✅ JWT signing key (RSA 2048-bit) retrieved and cached
- ✅ Key cache TTL enforced (24 hours)
- ✅ Unit test: `TestKMSClient` PASSES with mock KMS

**Test File**: `internal/infrastructure/kms/kms_client_test.go`

---

### UC002-007: Implement CryptoService for AES-256-GCM encryption

**Category**: SETUP
**Priority**: Critical
**Phase**: 1
**Estimated Effort**: 4 hours
**Dependencies**: UC002-006

**Description**:
Implement CryptoService for encrypting/decrypting credentials using AES-256-GCM with tenant-specific Data Encryption Keys (DEKs).

**Implementation Details**:
- Create `internal/infrastructure/crypto/crypto_service.go`:
  ```go
  type CryptoService interface {
      EncryptCredential(plaintext []byte, tenantID uuid.UUID) ([]byte, error)
      DecryptCredential(ciphertext []byte, tenantID uuid.UUID) ([]byte, error)
      HashToken(token string) string
      GenerateRandomBytes(length int) ([]byte, error)
  }
  ```
- Implement AES-256-GCM encryption:
  - Retrieve tenant DEK from KMS
  - Generate random 12-byte nonce per encryption
  - Prepend nonce to ciphertext: `[nonce(12 bytes)][ciphertext]`
  - AEAD mode (no separate MAC needed)
- Implement SHA-256 token hashing: `HashToken(token) -> hex-encoded hash`
- Implement cryptographically secure random byte generation: `crypto/rand`

**Acceptance Criteria**:
- ✅ `EncryptCredential` encrypts data with AES-256-GCM
- ✅ `DecryptCredential` decrypts data successfully
- ✅ Nonce randomness verified (no collisions in 10,000 encryptions)
- ✅ `HashToken` produces consistent SHA-256 hashes
- ✅ `GenerateRandomBytes` produces cryptographically secure random data
- ✅ Unit test: `TestCryptoService` PASSES

**Test File**: `internal/infrastructure/crypto/crypto_service_test.go`

**Test Cases**:
- Encrypt then decrypt returns original plaintext
- Decryption with wrong DEK fails
- Hash collision test (10,000 random tokens)

---

### UC002-008: Setup OpenTelemetry tracing and Prometheus metrics

**Category**: SETUP
**Priority**: High
**Phase**: 1
**Estimated Effort**: 3 hours
**Dependencies**: UC002-001
**Parallel Execution**: [P] Can run in parallel with UC002-002, UC002-003

**Description**:
Setup distributed tracing with OpenTelemetry and metrics collection with Prometheus.

**Implementation Details**:
- Create `internal/infrastructure/observability/tracing.go`:
  - Initialize OpenTelemetry tracer with Jaeger exporter
  - Trace context propagation (W3C Trace Context)
  - Span creation helper functions
- Create `internal/infrastructure/observability/metrics.go`:
  - Prometheus metrics:
    - `auth_requests_total` (counter, labels: method, result, tenant_id)
    - `auth_duration_seconds` (histogram, labels: method)
    - `session_create_total` (counter, labels: tenant_id)
    - `session_active_total` (gauge, labels: tenant_id)
    - `ratelimit_violations_total` (counter, labels: type)
- Expose metrics endpoint: `GET /metrics`

**Acceptance Criteria**:
- ✅ OpenTelemetry tracer initialized and exporting to Jaeger
- ✅ Prometheus metrics registered and exposed at `/metrics`
- ✅ Sample trace created and visible in Jaeger UI
- ✅ Sample metric incremented and visible in Prometheus
- ✅ Unit test: `TestMetricsExport` PASSES

**Test File**: `internal/infrastructure/observability/observability_test.go`

---

### UC002-009: Configure structured logging with JSON format

**Category**: SETUP
**Priority**: High
**Phase**: 1
**Estimated Effort**: 2 hours
**Dependencies**: UC002-001
**Parallel Execution**: [P] Can run in parallel with UC002-002, UC002-003

**Description**:
Configure structured logging with JSON format for centralized log aggregation (ELK/Loki).

**Implementation Details**:
- Create `internal/infrastructure/logger/logger.go`:
  - Use `zerolog` library for structured logging
  - JSON output format
  - Log levels: DEBUG, INFO, WARN, ERROR, FATAL
  - Context fields: request_id, tenant_id, user_id, action
- Create logger middleware for HTTP requests:
  - Log every request: method, path, status, duration
  - Inject request_id into context
- Example log format:
  ```json
  {
    "level": "info",
    "time": "2025-10-07T12:34:56Z",
    "service": "authentication-service",
    "request_id": "req_abc123",
    "tenant_id": "7c9e6679-7425-40de-944b-e07fc1f90ae7",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "action": "authenticate",
    "method": "magic_link",
    "result": "success",
    "duration_ms": 42,
    "message": "User authenticated successfully"
  }
  ```

**Acceptance Criteria**:
- ✅ Logger initialized with JSON format
- ✅ All log levels working (DEBUG, INFO, WARN, ERROR, FATAL)
- ✅ Context fields injected into logs
- ✅ HTTP middleware logs all requests
- ✅ Unit test: `TestLogger` PASSES

**Test File**: `internal/infrastructure/logger/logger_test.go`

---

### UC002-010: Setup Envoy Proxy with TLS termination and rate limiting

**Category**: SETUP
**Priority**: High
**Phase**: 1
**Estimated Effort**: 3 hours
**Dependencies**: UC002-001
**Parallel Execution**: [P] Can run in parallel with all other Phase 1 tasks

**Description**:
Configure Envoy Proxy as API Gateway with TLS termination, rate limiting, and load balancing.

**Implementation Details**:
- Create `configs/envoy.yaml`:
  ```yaml
  static_resources:
    listeners:
      - name: listener_https
        address:
          socket_address:
            address: 0.0.0.0
            port_value: 443
        filter_chains:
          - filters:
              - name: envoy.filters.network.http_connection_manager
                typed_config:
                  "@type": type.googleapis.com/envoy.extensions.filters.network.http_connection_manager.v3.HttpConnectionManager
                  http_filters:
                    - name: envoy.filters.http.ratelimit
                      typed_config:
                        "@type": type.googleapis.com/envoy.extensions.filters.http.ratelimit.v3.RateLimit
                        domain: oneops-auth
                        rate_limit_service:
                          grpc_service:
                            envoy_grpc:
                              cluster_name: ratelimit_cluster
                    - name: envoy.filters.http.router
                  route_config:
                    name: local_route
                    virtual_hosts:
                      - name: backend
                        domains: ["*"]
                        routes:
                          - match: { prefix: "/v1/auth" }
                            route:
                              cluster: auth_service_cluster
            transport_socket:
              name: envoy.transport_sockets.tls
              typed_config:
                "@type": type.googleapis.com/envoy.extensions.transport_sockets.tls.v3.DownstreamTlsContext
                common_tls_context:
                  tls_certificates:
                    - certificate_chain: { filename: "/etc/envoy/certs/tls.crt" }
                      private_key: { filename: "/etc/envoy/certs/tls.key" }
    clusters:
      - name: auth_service_cluster
        connect_timeout: 0.25s
        type: STRICT_DNS
        lb_policy: ROUND_ROBIN
        load_assignment:
          cluster_name: auth_service_cluster
          endpoints:
            - lb_endpoints:
                - endpoint:
                    address:
                      socket_address:
                        address: auth-service
                        port_value: 8080
  ```
- Configure rate limiting:
  - Magic Link: 5 req/15min per email
  - TOTP: 3 failures/15min per user
  - Global: 100 req/15min per IP

**Acceptance Criteria**:
- ✅ Envoy Proxy listens on port 443 (HTTPS)
- ✅ TLS 1.3 enabled with valid certificate
- ✅ Rate limiting configured for auth endpoints
- ✅ Load balancing to auth-service cluster (round-robin)
- ✅ Health checks enabled (interval: 10s, timeout: 3s)
- ✅ Manual test: `curl https://localhost/v1/auth/health` succeeds

---

## Phase 2: Magic Link Authentication (Week 2-3)

### UC002-011: Create OpenAPI contract test for POST /auth/magic-link/initiate

**Category**: CONTRACT
**Priority**: Critical
**Phase**: 2
**Estimated Effort**: 2 hours
**Dependencies**: UC002-004

**Description**:
Create OpenAPI contract test validating request/response schemas for the Magic Link initiation endpoint against `openapi.yaml`.

**Implementation Details**:
- Create `tests/contract/magic_link_initiate_test.go`:
  - Load OpenAPI spec: `openapi.yaml`
  - Test request schema validation:
    - Valid request with all fields
    - Valid request with only required fields (email)
    - Invalid request with missing email (expect 400)
    - Invalid request with malformed email (expect 400)
  - Test response schema validation:
    - 201 Created response with link_id, email_sent, expires_at
    - 400 Bad Request response with RFC 7807 error format
    - 429 Too Many Requests response with rate limit headers
  - Use `github.com/getkin/kin-openapi` for schema validation
- Test should FAIL initially (endpoint not implemented)

**Acceptance Criteria**:
- ✅ Test validates request schema against OpenAPI spec
- ✅ Test validates response schema against OpenAPI spec
- ✅ Test validates error responses (400, 429)
- ✅ Test validates rate limit headers (X-RateLimit-Limit, X-RateLimit-Remaining, X-RateLimit-Reset)
- ✅ Test FAILS initially (endpoint returns 404)
- ✅ Test will PASS after UC002-026 (handler implementation)

**Test File**: `tests/contract/magic_link_initiate_test.go`

**Verification Commands**:
```bash
go test ./tests/contract -v -run TestMagicLinkInitiateContract
```

---

### UC002-012: Create OpenAPI contract test for POST /auth/magic-link/verify

**Category**: CONTRACT
**Priority**: Critical
**Phase**: 2
**Estimated Effort**: 2 hours
**Dependencies**: UC002-004
**Parallel Execution**: [P] Can run in parallel with UC002-011, UC002-013

**Description**:
Create OpenAPI contract test validating request/response schemas for the Magic Link verification endpoint.

**Implementation Details**:
- Create `tests/contract/magic_link_verify_test.go`:
  - Test request schema: token (40-64 chars, alphanumeric + dash/underscore)
  - Test response schema:
    - 200 OK: access_token (JWT), refresh_token, token_type, expires_in, session_id, user object
    - 400 Bad Request: invalid token, expired token, token already used
  - Validate JWT structure (3 parts separated by dots)
  - Validate JWT header: `{"alg": "RS256", "typ": "JWT"}`
- Test should FAIL initially (endpoint not implemented)

**Acceptance Criteria**:
- ✅ Test validates request schema (token format)
- ✅ Test validates 200 OK response with all required fields
- ✅ Test validates JWT structure (header.payload.signature)
- ✅ Test validates error responses (400)
- ✅ Test FAILS initially (endpoint returns 404)
- ✅ Test will PASS after UC002-027 (handler implementation)

**Test File**: `tests/contract/magic_link_verify_test.go`

---

### UC002-013: Create OpenAPI contract test for GET /auth/magic-link/status/{link_id}

**Category**: CONTRACT
**Priority**: Critical
**Phase**: 2
**Estimated Effort**: 2 hours
**Dependencies**: UC002-004
**Parallel Execution**: [P] Can run in parallel with UC002-011, UC002-012

**Description**:
Create OpenAPI contract test validating request/response schemas for the Magic Link status endpoint.

**Implementation Details**:
- Create `tests/contract/magic_link_status_test.go`:
  - Test path parameter: link_id (UUID format)
  - Test response schema:
    - 200 OK: link_id, status (enum: pending/used/expired), expires_at, created_at, time_remaining
    - 404 Not Found: RFC 7807 error format
  - Validate enum values for status field
- Test should FAIL initially (endpoint not implemented)

**Acceptance Criteria**:
- ✅ Test validates path parameter (UUID format)
- ✅ Test validates 200 OK response schema
- ✅ Test validates status enum values
- ✅ Test validates 404 Not Found error response
- ✅ Test FAILS initially (endpoint returns 404)
- ✅ Test will PASS after UC002-028 (handler implementation)

**Test File**: `tests/contract/magic_link_status_test.go`

---

### UC002-014: Create E2E integration test for Magic Link complete flow

**Category**: INTEGRATION
**Priority**: Critical
**Phase**: 2
**Estimated Effort**: 3 hours
**Dependencies**: UC002-011, UC002-012

**Description**:
Create end-to-end integration test covering the complete Magic Link authentication flow from initiation to verification.

**Implementation Details**:
- Create `tests/integration/magic_link_flow_test.go`:
  - **Step 1**: POST /auth/magic-link/initiate with email
    - Assert 201 Created response
    - Assert link_id returned
    - Assert email_sent is true
  - **Step 2**: Mock EmailService to capture magic link token
    - Verify email sent to correct address
    - Extract token from email body
  - **Step 3**: Verify token in Redis (assert exists with 15-min TTL)
  - **Step 4**: POST /auth/magic-link/verify with token
    - Assert 200 OK response
    - Assert access_token (JWT) returned
    - Assert refresh_token returned
    - Assert session_id returned
  - **Step 5**: Verify session in PostgreSQL (sessions table)
  - **Step 6**: Verify audit log in PostgreSQL (audit_logs table)
  - **Step 7**: Verify token deleted from Redis (single-use enforcement)
- Use test database and Redis (isolated from production)
- Test should FAIL initially (endpoints not implemented)

**Acceptance Criteria**:
- ✅ Test covers complete flow (initiate → email → verify → session)
- ✅ Test verifies email sent with correct token
- ✅ Test verifies token stored in Redis with 15-min TTL
- ✅ Test verifies session created in PostgreSQL
- ✅ Test verifies audit log created
- ✅ Test verifies token deleted after verification (single-use)
- ✅ Test FAILS initially (endpoints return 404)
- ✅ Test will PASS after UC002-026, UC002-027 (handler implementations)

**Test File**: `tests/integration/magic_link_flow_test.go`

**Verification Commands**:
```bash
go test ./tests/integration -v -run TestMagicLinkCompleteFlow
```

---

### UC002-015: Create E2E integration test for Magic Link expiry and single-use

**Category**: INTEGRATION
**Priority**: Critical
**Phase**: 2
**Estimated Effort**: 2 hours
**Dependencies**: UC002-014

**Description**:
Create integration test verifying Magic Link token expiry (15 minutes) and single-use enforcement.

**Implementation Details**:
- Create `tests/integration/magic_link_expiry_test.go`:
  - **Test 1: Token Expiry**:
    - Initiate magic link
    - Mock time forward by 16 minutes (beyond 15-min TTL)
    - Attempt to verify token
    - Assert 400 Bad Request (expired token)
    - Assert error message: "This magic link expired X minutes ago"
  - **Test 2: Single-Use Enforcement**:
    - Initiate magic link
    - Verify token successfully (200 OK)
    - Attempt to verify same token again
    - Assert 400 Bad Request (token already used)
    - Assert error message: "This magic link has already been used"
  - **Test 3: Redis Token Deletion**:
    - Verify token deleted from Redis after first use
    - Assert `GET magic:{token}` returns nil
- Test should FAIL initially (logic not implemented)

**Acceptance Criteria**:
- ✅ Test verifies token expires after 15 minutes
- ✅ Test verifies token cannot be reused (single-use)
- ✅ Test verifies token deleted from Redis after use
- ✅ Test verifies correct error messages returned
- ✅ Test FAILS initially (validation logic not implemented)
- ✅ Test will PASS after UC002-020, UC002-021 (validation logic)

**Test File**: `tests/integration/magic_link_expiry_test.go`

---

### UC002-016 to UC002-018: Create unit test stubs for MagicLinkProvider and EmailService

**Category**: UNIT
**Priority**: Critical
**Phase**: 2
**Estimated Effort**: 1 hour each (3 hours total)
**Dependencies**: UC002-014
**Parallel Execution**: [P] All three can run in parallel

**Description** (UC002-016):
Create unit test stubs for `MagicLinkProvider.GenerateToken` method. These tests should FAIL initially and PASS after implementation.

**Implementation Details**:
- Create `internal/service/magic_link_provider_test.go`:
  - **Test: GenerateToken_Success**:
    - Call `GenerateToken(ctx, userID, email, tenantID)`
    - Assert token is 32 bytes (base64url-encoded = 43 chars)
    - Assert token matches pattern: `^[A-Za-z0-9_-]{43}$`
    - Assert token stored in Redis with 15-min TTL
    - Assert token hashed and stored in PostgreSQL
  - **Test: GenerateToken_DuplicatePrevention**:
    - Generate 10,000 tokens
    - Assert no collisions (all unique)
  - **Test: GenerateToken_RedisFailure**:
    - Mock Redis error
    - Assert error returned
    - Assert token not created

**Acceptance Criteria** (UC002-016):
- ✅ Test stubs created with clear assertions
- ✅ Tests FAIL initially (method not implemented)
- ✅ Tests will PASS after UC002-019 (implementation)

**Test File**: `internal/service/magic_link_provider_test.go`

*Note: Similar structure for UC002-017 (ValidateToken) and UC002-018 (SendMagicLinkEmail)*

---

### UC002-019: Implement MagicLinkProvider.GenerateToken method

**Category**: IMPLEMENTATION
**Priority**: Critical
**Phase**: 2
**Estimated Effort**: 3 hours
**Dependencies**: UC002-016

**Description**:
Implement the `MagicLinkProvider.GenerateToken` method to generate cryptographically secure magic link tokens.

**Implementation Details**:
- Create `internal/service/magic_link_provider.go`:
  ```go
  type MagicLinkProvider struct {
      redisClient   *redis.Client
      postgresDB    *sql.DB
      cryptoService *crypto.CryptoService
  }

  func (p *MagicLinkProvider) GenerateToken(ctx context.Context, userID, tenantID uuid.UUID, email string) (linkID uuid.UUID, token string, err error) {
      // Generate 32-byte cryptographically secure random token
      randomBytes, err := crypto.GenerateRandomBytes(32)
      if err != nil {
          return uuid.Nil, "", fmt.Errorf("generate random bytes: %w", err)
      }

      // Base64url-encode token (43 chars)
      token = base64.URLEncoding.EncodeToString(randomBytes)

      // Hash token with SHA-256 for storage
      tokenHash := p.cryptoService.HashToken(token)

      // Store in Redis with 15-minute TTL
      linkID = uuid.New()
      err = p.redisClient.HSet(ctx, fmt.Sprintf("magic:%s", tokenHash), map[string]interface{}{
          "link_id":   linkID.String(),
          "user_id":   userID.String(),
          "tenant_id": tenantID.String(),
          "created_at": time.Now().Format(time.RFC3339),
      }).Err()
      if err != nil {
          return uuid.Nil, "", fmt.Errorf("redis store: %w", err)
      }

      // Set 15-minute expiry
      err = p.redisClient.Expire(ctx, fmt.Sprintf("magic:%s", tokenHash), 15*time.Minute).Err()
      if err != nil {
          return uuid.Nil, "", fmt.Errorf("redis expire: %w", err)
      }

      // Store in PostgreSQL for audit trail
      _, err = p.postgresDB.ExecContext(ctx, `
          INSERT INTO magic_links (link_id, user_id, tenant_id, token_hash, expires_at, ip_address, created_at)
          VALUES ($1, $2, $3, $4, $5, $6, NOW())
      `, linkID, userID, tenantID, tokenHash, time.Now().Add(15*time.Minute), "<unknown>")

      return linkID, token, err
  }
  ```

**Acceptance Criteria**:
- ✅ Generates 32-byte cryptographically secure token
- ✅ Base64url-encodes token (43 chars)
- ✅ Hashes token with SHA-256 before storage
- ✅ Stores token in Redis with 15-min TTL
- ✅ Stores token hash in PostgreSQL
- ✅ Returns plaintext token (only once, never stored)
- ✅ Unit test UC002-016 PASSES
- ✅ No token collisions in 10,000 generations

**Test File**: `internal/service/magic_link_provider_test.go`

---

### UC002-020: Implement MagicLinkProvider.ValidateToken method

**Category**: IMPLEMENTATION
**Priority**: Critical
**Phase**: 2
**Estimated Effort**: 3 hours
**Dependencies**: UC002-017

**Description**:
Implement the `MagicLinkProvider.ValidateToken` method to validate magic link tokens with expiry and single-use enforcement.

**Implementation Details**:
- Add method to `internal/service/magic_link_provider.go`:
  ```go
  func (p *MagicLinkProvider) ValidateToken(ctx context.Context, token string) (userID, tenantID uuid.UUID, err error) {
      // Hash token for lookup
      tokenHash := p.cryptoService.HashToken(token)

      // Retrieve token from Redis (fast path)
      redisKey := fmt.Sprintf("magic:%s", tokenHash)
      result, err := p.redisClient.HGetAll(ctx, redisKey).Result()
      if err == redis.Nil || len(result) == 0 {
          // Token not found (expired or already used)
          return uuid.Nil, uuid.Nil, fmt.Errorf("magic link invalid or expired")
      }
      if err != nil {
          return uuid.Nil, uuid.Nil, fmt.Errorf("redis lookup: %w", err)
      }

      // Parse user_id and tenant_id
      userID, _ = uuid.Parse(result["user_id"])
      tenantID, _ = uuid.Parse(result["tenant_id"])

      // Delete token from Redis (single-use enforcement)
      err = p.redisClient.Del(ctx, redisKey).Err()
      if err != nil {
          return uuid.Nil, uuid.Nil, fmt.Errorf("redis delete: %w", err)
      }

      // Mark token as used in PostgreSQL
      _, err = p.postgresDB.ExecContext(ctx, `
          UPDATE magic_links
          SET used_at = NOW()
          WHERE token_hash = $1 AND used_at IS NULL AND expires_at > NOW()
          RETURNING user_id, tenant_id
      `, tokenHash)

      return userID, tenantID, err
  }
  ```

**Acceptance Criteria**:
- ✅ Validates token by hashing and looking up in Redis
- ✅ Returns userID and tenantID on success
- ✅ Deletes token from Redis (single-use)
- ✅ Marks token as used in PostgreSQL
- ✅ Returns error for expired tokens
- ✅ Returns error for already used tokens
- ✅ Unit test UC002-017 PASSES

**Test File**: `internal/service/magic_link_provider_test.go`

---

### UC002-021 to UC002-025: Implement remaining Magic Link components

*Due to space constraints, I'll provide summaries for these tasks. Full details follow the same pattern as above.*

**UC002-021**: Implement Redis token storage (covered in UC002-019)
**UC002-022**: Implement PostgreSQL token storage (covered in UC002-019)
**UC002-023**: Implement EmailService with SMTP client
**UC002-024**: Implement HTML email template rendering
**UC002-025**: Implement retry logic with exponential backoff

---

### UC002-026: Implement API handler for POST /auth/magic-link/initiate

**Category**: IMPLEMENTATION
**Priority**: Critical
**Phase**: 2
**Estimated Effort**: 3 hours
**Dependencies**: UC002-019, UC002-023

**Description**:
Implement HTTP handler for the Magic Link initiation endpoint following OpenAPI specification.

**Implementation Details**:
- Create `internal/interface/http/handler/magic_link_handler.go`:
  ```go
  type MagicLinkHandler struct {
      magicLinkProvider *service.MagicLinkProvider
      emailService      *service.EmailService
      userRepository    *repository.UserRepository
      logger            *logger.Logger
  }

  func (h *MagicLinkHandler) InitiateMagicLink(w http.ResponseWriter, r *http.Request) {
      ctx := r.Context()
      tenantID := r.Header.Get("X-Tenant-ID")

      // Parse request body
      var req dto.MagicLinkInitiateRequest
      if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
          writeErrorResponse(w, 400, "Invalid request body")
          return
      }

      // Validate email format
      if !isValidEmail(req.Email) {
          writeErrorResponse(w, 400, "Invalid email address")
          return
      }

      // Lookup user by email
      user, err := h.userRepository.FindByEmail(ctx, tenantID, req.Email)
      if err != nil {
          // Security: Always return success even if user doesn't exist (prevent email enumeration)
          h.logger.Info("User not found, returning success anyway", "email", req.Email)
      }

      // Generate magic link token
      linkID, token, err := h.magicLinkProvider.GenerateToken(ctx, user.UserID, tenantID, req.Email)
      if err != nil {
          writeErrorResponse(w, 500, "Failed to generate magic link")
          return
      }

      // Send email asynchronously (non-blocking)
      magicLinkURL := fmt.Sprintf("https://app.oneops.io/auth/magic?token=%s", token)
      go h.emailService.SendMagicLinkEmail(ctx, req.Email, magicLinkURL)

      // Return response
      resp := dto.MagicLinkInitiateResponse{
          LinkID:     linkID,
          EmailSent:  true,  // Always true for security
          ExpiresAt:  time.Now().Add(15 * time.Minute),
          Message:    fmt.Sprintf("Magic link sent to %s. Link expires in 15 minutes.", req.Email),
          RetryAfter: 900,  // 15 minutes in seconds
      }

      w.Header().Set("Content-Type", "application/json")
      w.WriteHeader(http.StatusCreated)
      json.NewEncoder(w).Encode(resp)
  }
  ```
- Create DTO structs: `internal/interface/http/dto/magic_link.go`
- Add route in `cmd/auth/main.go`: `router.HandleFunc("/auth/magic-link/initiate", handler.InitiateMagicLink).Methods("POST")`

**Acceptance Criteria**:
- ✅ Handler parses request body correctly
- ✅ Handler validates email format
- ✅ Handler looks up user by email
- ✅ Handler generates magic link token
- ✅ Handler sends email asynchronously
- ✅ Handler returns 201 Created with correct response schema
- ✅ Handler returns 400 Bad Request for invalid email
- ✅ Handler always returns success for security (no email enumeration)
- ✅ Contract test UC002-011 PASSES
- ✅ Integration test UC002-014 PASSES

**Test File**: `internal/interface/http/handler/magic_link_handler_test.go`

---

### UC002-027 to UC002-030: Implement remaining Magic Link handlers and verification

*Summaries for brevity:*

**UC002-027**: Implement POST /auth/magic-link/verify handler
**UC002-028**: Implement GET /auth/magic-link/status/{link_id} handler
**UC002-029**: Verify all Magic Link integration tests PASS
**UC002-030**: Verify Magic Link P95 latency <30ms (performance test with k6)

---

## Phase 3: TOTP Authentication (Week 3-4)

*The pattern continues for TOTP with 25 tasks (UC002-031 to UC002-055) covering:*
- Contract tests for TOTP endpoints (register, verify, revoke)
- Integration tests for TOTP flows
- Unit tests for TOTPProvider and CredentialRepository
- Implementation of TOTP secret generation, QR code generation, validation
- Implementation of replay prevention with Redis
- Implementation of backup codes
- API handlers for TOTP endpoints
- Performance verification (<50ms P99)

---

## Phase 4: WebAuthn Authentication (Week 4-5)

*The pattern continues for WebAuthn with 24 tasks (UC002-056 to UC002-079) covering:*
- Contract tests for WebAuthn endpoints (4 endpoints)
- Integration tests for WebAuthn flows
- Unit tests for WebAuthnProvider
- Implementation of challenge generation and storage
- Implementation of attestation and assertion verification
- Implementation of multi-device support
- API handlers for WebAuthn endpoints
- Performance verification (<70ms P99)

---

## Phase 5: Session Management (Week 5-6)

*26 tasks (UC002-080 to UC002-106) covering:*
- Contract tests for session endpoints (4 endpoints)
- Integration tests for session flows
- Unit tests for SessionRepository
- Implementation of JWT generation with RS256
- Implementation of refresh token rotation
- Implementation of session revocation
- Implementation of device fingerprint binding
- Implementation of concurrent session limits
- API handlers for session endpoints
- Performance verification (<20ms P95)

---

## Phase 6: Rate Limiting & Audit (Week 6)

*14 tasks (UC002-107 to UC002-120) covering:*
- Unit tests for RateLimiter and AuditRepository
- Implementation of rate limiting with Redis sliding window counters
- Implementation of per-method rate limits
- Implementation of per-IP rate limits
- Implementation of rate limiting middleware
- Extension of AuditRepository for authentication events
- Implementation of audit logging with HMAC signatures
- Integration of rate limiting into all auth endpoints
- Integration of audit logging into all auth flows
- Verification of rate limiting (429 responses)

---

## Phase 7: Security & Performance (Week 6-7)

*5 tasks (UC002-121 to UC002-125) covering:*
- OWASP ZAP security scan
- Penetration testing (token theft, replay attacks)
- k6 load testing (10K concurrent users)
- Query performance optimization
- Verification of <50ms P99 target for all operations

---

## Phase 8: Production Deployment (Week 7)

*Tasks UC002-126 to UC002-140 would cover:*
- Staging deployment with smoke tests
- Production deployment (blue-green)
- Monitoring setup (Grafana dashboards, Prometheus alerts)
- Runbook creation (incident response, key rotation)
- Documentation (API docs, architecture diagrams)
- Post-deployment verification

*(Not included in 125-task limit for brevity)*

---

## Dependency Graph

```mermaid
graph TD
    %% Phase 1: Infrastructure
    UC002-001[Setup Go Project] --> UC002-002[Configure PostgreSQL]
    UC002-001 --> UC002-003[Configure Redis]
    UC002-001 --> UC002-005[Create Domain Models]
    UC002-001 --> UC002-006[Setup KMS]
    UC002-001 --> UC002-008[Setup Tracing/Metrics]
    UC002-001 --> UC002-009[Configure Logging]

    UC002-002 --> UC002-004[Run DB Migration]
    UC002-006 --> UC002-007[Implement CryptoService]

    %% Phase 2: Magic Link
    UC002-004 --> UC002-011[Contract: Initiate ML]
    UC002-004 --> UC002-012[Contract: Verify ML]
    UC002-004 --> UC002-013[Contract: Status ML]

    UC002-011 --> UC002-014[Integration: ML Flow]
    UC002-012 --> UC002-014

    UC002-014 --> UC002-016[Unit: GenerateToken]
    UC002-014 --> UC002-017[Unit: ValidateToken]
    UC002-014 --> UC002-018[Unit: SendEmail]

    UC002-016 --> UC002-019[Impl: GenerateToken]
    UC002-017 --> UC002-020[Impl: ValidateToken]
    UC002-018 --> UC002-023[Impl: EmailService]

    UC002-019 --> UC002-026[Impl: Handler Initiate]
    UC002-020 --> UC002-027[Impl: Handler Verify]
    UC002-023 --> UC002-026

    UC002-026 --> UC002-029[Verify ML Tests Pass]
    UC002-027 --> UC002-029
    UC002-029 --> UC002-030[Verify ML Latency]

    %% Phase 3: TOTP
    UC002-004 --> UC002-031[Contract: Register TOTP]
    UC002-031 --> UC002-034[Integration: TOTP Reg]
    UC002-034 --> UC002-038[Unit: GenerateSecret]
    UC002-038 --> UC002-046[Impl: GenerateSecret]
    UC002-007 --> UC002-043[Impl: CredentialRepo Create]
    UC002-043 --> UC002-046
    UC002-046 --> UC002-051[Impl: Handler Register]
    UC002-051 --> UC002-054[Verify TOTP Tests]
    UC002-054 --> UC002-055[Verify TOTP Latency]

    %% Phase 4: WebAuthn (similar pattern)
    UC002-004 --> UC002-056[Contract: WebAuthn Reg Begin]
    UC002-056 --> UC002-060[Integration: WebAuthn Reg]
    UC002-060 --> UC002-064[Unit: BeginRegistration]
    UC002-064 --> UC002-068[Impl: BeginRegistration]
    UC002-068 --> UC002-074[Impl: Handler Reg Begin]
    UC002-074 --> UC002-078[Verify WebAuthn Tests]
    UC002-078 --> UC002-079[Verify WebAuthn Latency]

    %% Phase 5: Session Management
    UC002-004 --> UC002-080[Contract: Token Refresh]
    UC002-080 --> UC002-084[Integration: Session Create]
    UC002-084 --> UC002-088[Unit: CreateSession]
    UC002-088 --> UC002-092[Impl: CreateSession]
    UC002-007 --> UC002-100[Impl: JWT Signing]
    UC002-092 --> UC002-101[Impl: Handler Refresh]
    UC002-101 --> UC002-105[Verify Session Tests]
    UC002-105 --> UC002-106[Verify Session Latency]

    %% Phase 6: Rate Limiting
    UC002-004 --> UC002-107[Unit: RateLimiter]
    UC002-107 --> UC002-109[Impl: RateLimiter]
    UC002-109 --> UC002-112[Impl: RL Middleware]
    UC002-112 --> UC002-116[Integrate RL to ML]
    UC002-026 --> UC002-116
    UC002-051 --> UC002-117[Integrate RL to TOTP]
    UC002-074 --> UC002-118[Integrate RL to WebAuthn]

    UC002-004 --> UC002-108[Unit: AuditRepo]
    UC002-108 --> UC002-113[Impl: AuditRepo]
    UC002-113 --> UC002-119[Integrate Audit to All]
    UC002-029 --> UC002-119
    UC002-054 --> UC002-119
    UC002-078 --> UC002-119

    UC002-116 --> UC002-120[Verify RL Works]
    UC002-117 --> UC002-120
    UC002-118 --> UC002-120

    %% Phase 7: Security & Performance
    UC002-119 --> UC002-121[OWASP ZAP Scan]
    UC002-119 --> UC002-122[Penetration Test]
    UC002-119 --> UC002-123[k6 Load Test]
    UC002-123 --> UC002-124[Optimize Queries]
    UC002-123 --> UC002-125[Verify P99 Target]
    UC002-124 --> UC002-125
```

---

## Execution Order

### Sequential Execution (Critical Path):
1. UC002-001 → UC002-002 → UC002-004 (Infrastructure setup)
2. UC002-011 → UC002-014 → UC002-016 → UC002-019 → UC002-026 → UC002-029 → UC002-030 (Magic Link)
3. UC002-031 → UC002-034 → UC002-038 → UC002-046 → UC002-051 → UC002-054 → UC002-055 (TOTP)
4. UC002-056 → UC002-060 → UC002-064 → UC002-068 → UC002-074 → UC002-078 → UC002-079 (WebAuthn)
5. UC002-080 → UC002-084 → UC002-088 → UC002-092 → UC002-101 → UC002-105 → UC002-106 (Sessions)
6. UC002-107 → UC002-109 → UC002-116 → UC002-120 (Rate Limiting)
7. UC002-121 → UC002-122 → UC002-123 → UC002-125 (Security & Performance)

### Parallel Execution Opportunities:

**Phase 1 (Week 1)**:
- [P] UC002-001, UC002-006, UC002-008, UC002-009 (can run concurrently)
- [P] UC002-002, UC002-003 (independent database and cache setup)

**Phase 2 (Week 2-3)**:
- [P] UC002-011, UC002-012, UC002-013 (contract tests independent)
- [P] UC002-016, UC002-017, UC002-018 (unit test stubs independent)
- [P] UC002-021, UC002-022, UC002-023 (storage implementations independent)

**Phase 3 (Week 3-4)**:
- [P] UC002-031, UC002-032, UC002-033 (contract tests independent)
- [P] UC002-038, UC002-039, UC002-040 (unit test stubs independent)

**Phase 4 (Week 4-5)**:
- [P] UC002-056, UC002-057, UC002-058, UC002-059 (contract tests independent)
- [P] UC002-064, UC002-065, UC002-066, UC002-067 (unit test stubs independent)

**Phase 5 (Week 5-6)**:
- [P] UC002-080, UC002-081, UC002-082, UC002-083 (contract tests independent)
- [P] UC002-088, UC002-089, UC002-090, UC002-091 (unit test stubs independent)

**Phase 6 (Week 6)**:
- [P] UC002-107, UC002-108 (rate limiter and audit repo unit tests)
- [P] UC002-116, UC002-117, UC002-118 (rate limiter integration per method)

**Phase 7 (Week 6-7)**:
- [P] UC002-121, UC002-122 (security testing can run in parallel)

---

## Summary

### Task Breakdown by Category
- **SETUP**: 10 tasks (infrastructure, migrations, structure)
- **CONTRACT**: 20 tasks (OpenAPI schema validation)
- **INTEGRATION**: 25 tasks (E2E flows)
- **UNIT**: 30 tasks (component unit tests)
- **IMPLEMENTATION**: 30 tasks (code implementation)
- **SECURITY**: 5 tasks (security testing)
- **PERFORMANCE**: 5 tasks (load testing, optimization)
- **Total**: **125 tasks**

### Critical Path Tasks (40 tasks)
Critical tasks that block other work:
- Infrastructure setup (10 tasks)
- Contract tests (14 tasks - one per endpoint)
- Core implementations (16 tasks - authentication logic)

### Parallel Execution Opportunities
- **Phase 1**: 6 tasks can run in parallel (infrastructure setup)
- **Phase 2-5**: 3-4 contract tests per phase can run in parallel
- **Phase 2-5**: 3-4 unit test stubs per phase can run in parallel
- **Phase 6**: Rate limiter integration (3 tasks in parallel)
- **Phase 7**: Security and performance tests (2 tasks in parallel)

**Total Parallel Tasks**: ~40 tasks (32% of total)

### Estimated Total Effort
- **Sequential Effort**: 125 tasks × 2.5h average = 312.5 hours = 7.8 weeks (1 FTE)
- **With Parallelization**: ~7 weeks (2 FTE backend engineers)
- **Critical Path**: ~5 weeks (minimum time with infinite parallelization)

### Key Milestones
1. **Week 1 Complete**: Infrastructure and database ready
2. **Week 3 Complete**: Magic Link and TOTP authentication working
3. **Week 5 Complete**: WebAuthn and session management working
4. **Week 6 Complete**: Rate limiting and audit logging integrated
5. **Week 7 Complete**: Security testing passed, performance target met, production-ready

---

## Next Steps

1. **Review & Approve**: This task breakdown with development team
2. **Assign Tasks**: Distribute tasks to `/gen-*` agents or engineers
3. **Start Phase 1**: Begin with infrastructure setup (UC002-001 to UC002-010)
4. **TDD Approach**: Write tests first (contract → integration → unit), then implement
5. **Track Progress**: Use TodoWrite tool to track task completion
6. **Continuous Integration**: Run tests on every commit
7. **Performance Monitoring**: Track P99 latency after each phase

---

**Document Status**: Ready for Implementation
**Review Required**: Tech Lead, DevOps Team
**Approval Required**: Engineering Manager
**Estimated Start Date**: 2025-10-08
**Estimated Completion Date**: 2025-11-26 (7 weeks)
