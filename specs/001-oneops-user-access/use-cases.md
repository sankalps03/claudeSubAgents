# Use Cases: OneOps User & Access Management

**Feature**: 001-oneops-user-access
**Date**: 2025-10-07
**Source**: [spec.md](./spec.md) User Scenarios
**Total Use Cases**: 15

---

## Table of Contents

1. [UC-001: User Registration & Onboarding](#uc-001-user-registration--onboarding)
2. [UC-002: Passwordless Authentication](#uc-002-passwordless-authentication)
3. [UC-003: SSO Authentication (SAML/OIDC)](#uc-003-sso-authentication-samloic)
4. [UC-004: Role Assignment](#uc-004-role-assignment)
5. [UC-005: RBAC Permission Check](#uc-005-rbac-permission-check)
6. [UC-006: Scope Definition (ABAC)](#uc-006-scope-definition-abac)
7. [UC-007: ABAC Permission Check](#uc-007-abac-permission-check)
8. [UC-008: Tenant Isolation Enforcement](#uc-008-tenant-isolation-enforcement)
9. [UC-009: Session Management](#uc-009-session-management)
10. [UC-010: Bulk User Operations](#uc-010-bulk-user-operations)
11. [UC-011: SCIM Provisioning](#uc-011-scim-provisioning)
12. [UC-012: LDAP Sync](#uc-012-ldap-sync)
13. [UC-013: Audit Log Query](#uc-013-audit-log-query)
14. [UC-014: Access Certification Campaign](#uc-014-access-certification-campaign)
15. [UC-015: AI Permission Recommendations](#uc-015-ai-permission-recommendations)

---

## UC-001: User Registration & Onboarding

**Priority**: Critical | **Phase**: 1 | **Complexity**: Medium

### Description
Platform Administrator registers a new user in the system, assigns initial roles and access profiles, ensuring least-privilege access by default.

### Actors
- **Primary**: Platform Administrator
- **Secondary**: Audit System, Notification Service

### Preconditions
- Platform Admin is authenticated with `user:create` permission
- Tenant exists and is active
- Email address is unique within tenant

### Main Success Scenario
1. Platform Admin initiates user creation via API
2. System validates user data (email uniqueness, required fields)
3. System generates unique user_id (UUID)
4. System stores user with status=inactive (awaiting first login)
5. System assigns default roles if specified
6. System logs user creation event to audit log
7. System sends welcome email with authentication setup link
8. System returns user object with user_id

### Alternative Flows

**ALT-001A: Bulk User Creation**
1. Platform Admin uploads CSV with 100 users
2. System validates all entries (dry-run mode)
3. System reports validation results
4. On approval, system creates all users in batch
5. System generates bulk operation summary report

**ALT-001B: JIT Provisioning via SSO**
1. User authenticates via SSO (first login)
2. System receives SAML/OIDC assertion with user attributes
3. System auto-creates user account (if JIT enabled)
4. System maps IdP attributes to user profile
5. System assigns default roles based on IdP groups
6. Resume to step 6 of main flow

### Error Cases
- **ERR-001**: Email already exists → Return 409 Conflict with existing user_id
- **ERR-002**: Invalid email format → Return 400 Bad Request with validation error
- **ERR-003**: Tenant not found/inactive → Return 404 Not Found
- **ERR-004**: Platform Admin lacks permission → Return 403 Forbidden
- **ERR-005**: Email service failure → Log error, return 201 but flag notification failure

### Postconditions
- User record exists in database with status=inactive
- Audit log entry created (action: user.create)
- Welcome email queued for delivery
- User is ready for first authentication

### Acceptance Criteria
- [ ] User can be created with minimum required fields (email, display_name, tenant_id)
- [ ] Email uniqueness enforced per tenant (not globally)
- [ ] User record includes extensible profile_attributes (JSONB)
- [ ] Audit log captures: actor, timestamp, action, resource snapshot
- [ ] Bulk creation supports dry-run validation before execution
- [ ] Response time <100ms for single user creation (P95)
- [ ] JIT provisioning creates user on first SSO login
- [ ] Default roles assigned based on user_type (human vs service_account)

### Business Rules
- BR-001: Email must be unique per tenant (case-insensitive)
- BR-002: New users start with status=inactive until first authentication
- BR-003: Service accounts bypass email notification
- BR-004: Profile attributes follow tenant-specific schema if defined

---

## UC-002: Passwordless Authentication

**Priority**: Critical | **Phase**: 1 | **Complexity**: Medium

### Description
End User authenticates to the system using passwordless methods (magic link, TOTP, WebAuthn) without traditional password credentials.

### Actors
- **Primary**: End User
- **Secondary**: Email Service, Authenticator App, Security Key Device

### Preconditions
- User exists in system with status=active or inactive (first login)
- User has registered at least one passwordless credential (magic link requires email, TOTP requires app, WebAuthn requires hardware key)

### Main Success Scenario
1. User initiates authentication via API with email
2. System identifies user by email within tenant
3. System prompts for authentication method selection
4. User selects passwordless method (magic link/TOTP/WebAuthn)
5. System generates authentication challenge
6. User completes challenge (clicks link/enters code/uses security key)
7. System validates challenge response
8. System creates session with JWT tokens (access + refresh)
9. System logs authentication event to audit log
10. System returns access token and refresh token

### Alternative Flows

**ALT-002A: Magic Link Authentication**
1. System generates one-time magic link (valid 15 minutes)
2. System sends link to user's registered email
3. User clicks link
4. System validates token (not expired, not used, correct user)
5. Resume to step 8 of main flow

**ALT-002B: TOTP Authentication**
1. System prompts for TOTP code
2. User enters 6-digit code from authenticator app
3. System validates code against user's TOTP seed (30-second window)
4. Resume to step 8 of main flow

**ALT-002C: WebAuthn Authentication**
1. System generates WebAuthn challenge (cryptographic nonce)
2. System sends challenge to client
3. User authenticates with biometric/PIN on security key
4. Security key signs challenge
5. System validates signature with user's registered public key
6. Resume to step 8 of main flow

### Error Cases
- **ERR-001**: User not found → Return 401 Unauthorized (generic message to prevent enumeration)
- **ERR-002**: Account suspended → Return 403 Forbidden with reason
- **ERR-003**: Magic link expired → Return 401 with "Link expired" message
- **ERR-004**: TOTP code invalid → Return 401 with retry count (max 3 attempts)
- **ERR-005**: WebAuthn challenge failed → Return 401 with error details
- **ERR-006**: Too many failed attempts → Temporary account lock (15 minutes)

### Postconditions
- Active session created with access token (1 hour TTL) and refresh token (7 days TTL)
- Session stored in Redis with user_id, tenant_id, device fingerprint
- Audit log entry created (action: user.authenticate, method: passwordless)
- User status updated to active (if first login)

### Acceptance Criteria
- [ ] Magic link authentication completes in <2 seconds (P95)
- [ ] TOTP validation allows ±1 time window (90 seconds total)
- [ ] WebAuthn supports FIDO2/U2F keys
- [ ] Failed authentication attempts are rate-limited (5 per 15 minutes)
- [ ] Sessions include device fingerprint for anomaly detection
- [ ] Refresh token rotation on each use (prevents token theft)
- [ ] Audit log includes IP address, user agent, authentication method

### Business Rules
- BR-001: Magic links expire after 15 minutes or first use
- BR-002: TOTP codes valid for ±1 time step (30 seconds each)
- BR-003: WebAuthn credential can be registered per device (multi-device support)
- BR-004: First login automatically activates user account
- BR-005: Concurrent sessions allowed (max 5 per user)

---

## UC-003: SSO Authentication (SAML/OIDC)

**Priority**: Critical | **Phase**: 1 | **Complexity**: High

### Description
End User authenticates via enterprise SSO using SAML 2.0 or OIDC protocols, with support for JIT provisioning and attribute mapping.

### Actors
- **Primary**: End User
- **Secondary**: External IdP (Okta, Azure AD, OneLogin), SAML/OIDC Provider

### Preconditions
- Tenant has configured SAML or OIDC integration with IdP metadata
- IdP is reachable and operational
- User exists in IdP directory

### Main Success Scenario (SAML)
1. User initiates SSO login via API
2. System generates SAML AuthnRequest
3. System redirects user to IdP login page
4. User authenticates at IdP
5. IdP generates SAML Response with signed assertion
6. IdP redirects user back to system with SAML Response
7. System validates SAML assertion (signature, audience, not expired)
8. System extracts user attributes from assertion
9. System finds or creates user (JIT provisioning)
10. System creates session with JWT tokens
11. System logs authentication event to audit log
12. System returns access token and refresh token

### Alternative Flows

**ALT-003A: OIDC Authentication**
1. System redirects user to IdP authorization endpoint
2. User authenticates at IdP
3. IdP redirects user back with authorization code
4. System exchanges code for access token and ID token
5. System validates ID token (signature, issuer, audience)
6. System fetches user profile from IdP userinfo endpoint
7. Resume to step 9 of main flow

**ALT-003B: JIT Provisioning**
1. System searches for user by email from assertion
2. User not found in tenant
3. System checks if JIT provisioning enabled for tenant
4. System auto-creates user with attributes from assertion
5. System maps IdP groups to roles (if configured)
6. Resume to step 10 of main flow

**ALT-003C: Attribute Mapping**
1. System receives assertion with custom attributes
2. System applies tenant-specific attribute mapping rules
3. System updates user profile_attributes with mapped values
4. Resume to step 10 of main flow

### Error Cases
- **ERR-001**: SAML signature validation failed → Return 401 Unauthorized
- **ERR-002**: SAML assertion expired → Return 401 with "Session expired"
- **ERR-003**: IdP unreachable → Return 503 Service Unavailable
- **ERR-004**: User exists but JIT disabled → Return 403 Forbidden
- **ERR-005**: Attribute mapping failed → Log warning, use default attributes
- **ERR-006**: OIDC token exchange failed → Return 401 Unauthorized

### Postconditions
- User authenticated with session created
- User profile synchronized with IdP attributes (if attribute mapping enabled)
- Audit log entry created (action: user.sso_authenticate, protocol: saml/oidc)
- IdP session linked to system session (for single logout)

### Acceptance Criteria
- [ ] SAML 2.0 Web Browser SSO profile supported
- [ ] OIDC Authorization Code Flow supported
- [ ] Signature validation for SAML assertions and OIDC tokens
- [ ] JIT provisioning creates user on first SSO login
- [ ] Attribute mapping supports custom IdP attributes
- [ ] Multi-IdP support (different IdPs per tenant)
- [ ] SSO authentication completes in <3 seconds (P95)
- [ ] Single Logout (SLO) supported for SAML

### Business Rules
- BR-001: SAML assertions valid for max 5 minutes after issuance
- BR-002: JIT provisioned users inherit default roles for tenant
- BR-003: Attribute mapping updates user profile on each SSO login
- BR-004: IdP metadata refresh every 24 hours
- BR-005: Support for IdP-initiated and SP-initiated flows

---

## UC-004: Role Assignment

**Priority**: Critical | **Phase**: 1 | **Complexity**: Low

### Description
Platform Administrator assigns roles to users to grant permissions, supporting multiple roles per user and hierarchical role inheritance.

### Actors
- **Primary**: Platform Administrator
- **Secondary**: Audit System

### Preconditions
- Platform Admin is authenticated with `role:assign` permission
- User exists in tenant
- Role exists in tenant or global scope

### Main Success Scenario
1. Platform Admin initiates role assignment via API
2. System validates user and role exist in tenant
3. System checks for existing assignment (idempotent operation)
4. System creates user_role record with assignment metadata
5. System logs role assignment event to audit log
6. System invalidates user's authorization cache (Redis)
7. System returns updated user object with roles

### Alternative Flows

**ALT-004A: Bulk Role Assignment**
1. Platform Admin assigns role to 100 users via CSV
2. System validates all user_ids exist
3. System creates all assignments in batch transaction
4. System invalidates authorization cache for all affected users
5. System returns bulk operation summary

**ALT-004B: Role Inheritance**
1. System checks if assigned role has parent_role_id
2. System grants permissions from parent role transitively
3. System stores only direct assignment (not inherited roles)
4. Authorization service resolves inheritance at runtime

**ALT-004C: Time-Bound Role Assignment**
1. Platform Admin assigns role with expiration (valid_until timestamp)
2. System stores assignment with expiration metadata
3. System schedules background job to revoke assignment at expiration
4. System returns assignment with expiration info

### Error Cases
- **ERR-001**: User not found → Return 404 Not Found
- **ERR-002**: Role not found → Return 404 Not Found
- **ERR-003**: Platform Admin lacks permission → Return 403 Forbidden
- **ERR-004**: Cross-tenant assignment blocked → Return 403 Forbidden
- **ERR-005**: Role already assigned → Return 200 OK (idempotent)

### Postconditions
- User has role assignment stored in user_roles table
- Audit log entry created (action: role.assign)
- User's authorization cache invalidated
- User has effective permissions from assigned role

### Acceptance Criteria
- [ ] Role assignment is idempotent (duplicate assignments ignored)
- [ ] Supports multiple roles per user
- [ ] Role inheritance resolved at authorization time (not stored)
- [ ] Time-bound assignments auto-revoke at expiration
- [ ] Bulk assignment supports 1000+ users in single operation
- [ ] Response time <50ms for single assignment (P95)
- [ ] Audit log captures: actor, user_id, role_id, timestamp

### Business Rules
- BR-001: Users can have multiple roles (union of permissions)
- BR-002: Role inheritance is transitive (role → parent → grandparent)
- BR-003: Direct assignments take precedence over inherited permissions
- BR-004: Time-bound assignments auto-revoke without admin action
- BR-005: Cache invalidation triggers within 1 second of assignment

---

## UC-005: RBAC Permission Check

**Priority**: Critical | **Phase**: 1 | **Complexity**: Medium

### Description
System evaluates whether a user is authorized to perform an action on a resource using Role-Based Access Control (RBAC).

### Actors
- **Primary**: System (Authorization Service)
- **Secondary**: Application Service (caller)

### Preconditions
- User is authenticated (session exists)
- User has at least one role assigned
- Resource exists in system

### Main Success Scenario
1. Application service requests authorization check
2. System extracts user_id, tenant_id, resource_type, resource_id, action from request
3. System checks authorization cache (Redis) for cached decision
4. Cache miss → System loads user's roles from database
5. System resolves role permissions (including inherited permissions)
6. System evaluates if any role grants requested permission
7. System caches authorization decision (TTL 5 minutes)
8. System logs authorization check to audit log
9. System returns decision (allowed: true/false)

### Alternative Flows

**ALT-005A: Cache Hit**
1. System finds cached authorization decision in Redis
2. System returns cached decision immediately (skip steps 4-7)
3. Resume to step 8 of main flow

**ALT-005B: Role Inheritance Resolution**
1. System loads user's direct roles
2. System recursively loads parent roles (max depth 5)
3. System aggregates all permissions from role hierarchy
4. Resume to step 6 of main flow

**ALT-005C: Deny by Default**
1. No role grants requested permission
2. System returns decision (allowed: false)
3. System logs denial to audit log
4. Resume to step 9 of main flow

### Error Cases
- **ERR-001**: User not found → Return denied (fail closed)
- **ERR-002**: Tenant context missing → Return 400 Bad Request
- **ERR-003**: Cache unavailable (Redis down) → Fallback to database lookup
- **ERR-004**: Database unavailable → Return 503 Service Unavailable
- **ERR-005**: Role cycle detected → Return error (invalid role hierarchy)

### Postconditions
- Authorization decision logged to audit log
- Decision cached in Redis (if cache available)
- Application receives allow/deny decision

### Acceptance Criteria
- [ ] Authorization latency <50ms P99 (with cache)
- [ ] Authorization latency <200ms P99 (cache miss)
- [ ] Cache hit ratio >90% under normal load
- [ ] Supports role inheritance (max depth 5)
- [ ] Deny by default (no permission = denied)
- [ ] Audit log records all authorization checks
- [ ] Graceful degradation if cache unavailable

### Business Rules
- BR-001: Deny by default (explicit permission required)
- BR-002: Any role granting permission = allowed (OR logic)
- BR-003: Role inheritance max depth 5 (prevent circular references)
- BR-004: Cache TTL 5 minutes (balance performance vs freshness)
- BR-005: Authorization requires tenant context (no cross-tenant access)

---

## UC-006: Scope Definition (ABAC)

**Priority**: High | **Phase**: 2 | **Complexity**: Medium

### Description
Platform Administrator defines attribute-based access control (ABAC) scopes with rules based on user attributes, resource attributes, and contextual conditions.

### Actors
- **Primary**: Platform Administrator
- **Secondary**: Audit System

### Preconditions
- Platform Admin is authenticated with `scope:create` permission
- Scope rules reference valid attributes (user.department, resource.sensitivity, etc.)

### Main Success Scenario
1. Platform Admin initiates scope creation via API
2. System validates scope rule syntax (JSON-based policy language)
3. System validates referenced attributes exist in attribute catalog
4. System stores scope definition with metadata
5. System logs scope creation event to audit log
6. System returns scope object with scope_id

### Alternative Flows

**ALT-006A: Scope with Complex Rules**
1. Platform Admin defines scope with conditions (e.g., user.department=Engineering AND resource.project_id IN user.projects)
2. System validates attribute types match (string, array, etc.)
3. System validates operators are valid for attribute types
4. Resume to step 4 of main flow

**ALT-006B: Scope with Time Constraints**
1. Platform Admin adds temporal conditions (e.g., business_hours=true)
2. System validates temporal attribute exists
3. System stores scope with temporal metadata
4. Resume to step 4 of main flow

### Error Cases
- **ERR-001**: Invalid scope rule syntax → Return 400 Bad Request with parser error
- **ERR-002**: Referenced attribute not found → Return 400 with missing attribute
- **ERR-003**: Type mismatch (e.g., comparing string to number) → Return 400
- **ERR-004**: Platform Admin lacks permission → Return 403 Forbidden

### Postconditions
- Scope definition stored in database
- Audit log entry created (action: scope.create)
- Scope is ready for use in permission assignments

### Acceptance Criteria
- [ ] Scope rules support comparison operators (=, !=, IN, NOT IN, <, >)
- [ ] Scope rules support logical operators (AND, OR, NOT)
- [ ] Scope rules reference user attributes (user.department, user.role)
- [ ] Scope rules reference resource attributes (resource.sensitivity, resource.owner)
- [ ] Scope rules support contextual attributes (request.ip, time.hour)
- [ ] Scope rules validated at creation time (fail fast)
- [ ] Scope creation response time <100ms (P95)

### Business Rules
- BR-001: Scope rules are immutable (create new version for changes)
- BR-002: Scope attributes must exist in attribute catalog
- BR-003: Scope evaluation is deny by default (rule must match)
- BR-004: Scopes support versioning (scope_id + version)

---

## UC-007: ABAC Permission Check

**Priority**: High | **Phase**: 2 | **Complexity**: High

### Description
System evaluates whether a user is authorized to perform an action on a resource using Attribute-Based Access Control (ABAC), combining RBAC with dynamic attribute evaluation.

### Actors
- **Primary**: System (Authorization Service)
- **Secondary**: Application Service (caller)

### Preconditions
- User is authenticated
- User has roles with ABAC scope assignments
- User and resource attributes are available

### Main Success Scenario
1. Application service requests authorization check with context
2. System extracts user_id, tenant_id, resource_type, resource_id, action, user attributes, resource attributes
3. System checks authorization cache (cache key includes attribute values)
4. Cache miss → System loads user's roles and associated scopes
5. System evaluates RBAC permissions (UC-005)
6. If RBAC allows, system evaluates ABAC scope rules
7. System substitutes attribute values in scope rules
8. System evaluates scope rule conditions (e.g., user.department = resource.owner_department)
9. System caches authorization decision (TTL 1 minute)
10. System logs authorization check with attributes to audit log
11. System returns decision (allowed: true/false)

### Alternative Flows

**ALT-007A: RBAC Deny (Skip ABAC)**
1. RBAC evaluation denies access
2. System returns denied immediately (skip scope evaluation)
3. Resume to step 10 of main flow

**ALT-007B: Multi-Scope Evaluation**
1. Role has multiple scopes assigned
2. System evaluates each scope rule
3. If ANY scope rule matches, grant access (OR logic)
4. Resume to step 9 of main flow

**ALT-007C: Contextual Attribute Evaluation**
1. Scope rule references contextual attribute (e.g., request.ip)
2. System fetches attribute from request context
3. System evaluates condition (e.g., request.ip IN allowed_ip_ranges)
4. Resume to step 8 of main flow

### Error Cases
- **ERR-001**: Attribute missing → Return denied (fail closed)
- **ERR-002**: Attribute type mismatch → Return denied
- **ERR-003**: Scope rule evaluation error → Return denied
- **ERR-004**: Cache unavailable → Fallback to database + rule evaluation
- **ERR-005**: Rule evaluation timeout (>500ms) → Return denied

### Postconditions
- Authorization decision logged with attribute values
- Decision cached with attribute-specific key
- Application receives allow/deny decision

### Acceptance Criteria
- [ ] ABAC authorization latency <100ms P99 (with cache)
- [ ] ABAC authorization latency <500ms P99 (cache miss)
- [ ] Supports attribute types: string, number, array, boolean
- [ ] Supports operators: =, !=, IN, NOT IN, <, >, <=, >=
- [ ] Supports logical operators: AND, OR, NOT
- [ ] Cache key includes attribute values (attribute changes invalidate cache)
- [ ] Audit log records attribute values used in decision

### Business Rules
- BR-001: ABAC requires RBAC to allow first (RBAC + ABAC, not ABAC alone)
- BR-002: Missing attributes = denied (fail closed)
- BR-003: Multiple scopes = OR logic (any scope match = allowed)
- BR-004: Cache TTL 1 minute (shorter than RBAC due to dynamic attributes)
- BR-005: Rule evaluation timeout 500ms (prevent slow queries)

---

## UC-008: Tenant Isolation Enforcement

**Priority**: Critical | **Phase**: 1 | **Complexity**: Medium

### Description
System enforces multi-tenant data isolation at all layers to prevent cross-tenant data access, using database-level row-level security and application-level tenant context validation.

### Actors
- **Primary**: System (Middleware, Database)
- **Secondary**: All application services

### Preconditions
- User is authenticated with tenant_id in session
- Database has Row-Level Security (RLS) policies enabled
- All queries include tenant_id filter

### Main Success Scenario
1. User makes authenticated request
2. Middleware extracts tenant_id from JWT
3. Middleware injects tenant_id into request context
4. Application service retrieves tenant_id from context
5. Application service includes tenant_id in all database queries
6. Database RLS policy validates tenant_id matches session tenant
7. Database returns only rows matching tenant_id
8. Application service returns filtered data to user

### Alternative Flows

**ALT-008A: Cross-Tenant Access Attempt (Blocked)**
1. Malicious user modifies request to include different tenant_id
2. Middleware detects tenant_id mismatch (session vs request)
3. Middleware returns 403 Forbidden
4. Audit log records cross-tenant access attempt
5. Security alert triggered

**ALT-008B: MSP Cross-Tenant Access (Allowed)**
1. MSP operator authenticated with msp_operator role
2. Middleware allows tenant_id override for MSP role
3. Application service includes target tenant_id in query
4. Database RLS policy allows access for msp_operator role
5. Resume to step 7 of main flow
6. Audit log records MSP cross-tenant access

### Error Cases
- **ERR-001**: Tenant_id missing from session → Return 401 Unauthorized
- **ERR-002**: Tenant_id missing from query → Database RLS blocks query
- **ERR-003**: RLS policy violation → Database returns error
- **ERR-004**: Tenant not found/inactive → Return 404 Not Found

### Postconditions
- User receives only data from their tenant
- Cross-tenant access attempts are blocked and logged
- Database enforces isolation regardless of application bugs

### Acceptance Criteria
- [ ] All database tables have tenant_id column (except global tables)
- [ ] RLS policies enforce tenant_id = current_setting('app.tenant_id')
- [ ] Middleware validates tenant_id in all requests
- [ ] Application services cannot bypass RLS (immutable policies)
- [ ] MSP operators can access multiple tenants with audit trail
- [ ] Cross-tenant access attempts trigger security alerts
- [ ] Zero cross-tenant data leaks in penetration testing

### Business Rules
- BR-001: All user data tables include tenant_id (non-nullable)
- BR-002: RLS policies are ALTER POLICY restricted (immutable)
- BR-003: MSP operator role can override tenant_id (audit logged)
- BR-004: Tenant_id is UUID (prevents guessing)
- BR-005: Tenant context set per database session (not per query)

---

## UC-009: Session Management

**Priority**: High | **Phase**: 2 | **Complexity**: Low

### Description
System manages user sessions with JWT tokens, supporting session refresh, revocation, multi-device sessions, and session listing.

### Actors
- **Primary**: End User
- **Secondary**: System (Session Service)

### Preconditions
- User is authenticated (access token exists)
- Session is stored in Redis

### Main Success Scenario
1. User initiates session refresh via API
2. System validates refresh token (not expired, not revoked)
3. System generates new access token (1 hour TTL)
4. System rotates refresh token (7 days TTL)
5. System updates session in Redis with new tokens
6. System logs session refresh event to audit log
7. System returns new access token and refresh token

### Alternative Flows

**ALT-009A: Session Revocation**
1. User initiates logout via API
2. System validates access token
3. System deletes session from Redis
4. System adds refresh token to revocation list (TTL = token expiry)
5. System logs session revocation event
6. System returns 200 OK

**ALT-009B: Session Listing**
1. User requests active sessions via API
2. System queries Redis for user's sessions
3. System returns session list (device, IP, last active, created_at)

**ALT-009C: Remote Session Revocation**
1. User selects session to revoke (different device)
2. System validates user owns session
3. System deletes session from Redis
4. Resume to step 5 of ALT-009A

### Error Cases
- **ERR-001**: Refresh token expired → Return 401 Unauthorized
- **ERR-002**: Refresh token revoked → Return 401 Unauthorized
- **ERR-003**: Session not found → Return 401 Unauthorized
- **ERR-004**: Redis unavailable → Return 503 Service Unavailable

### Postconditions
- Active session exists with new tokens (if refresh) or session deleted (if revoked)
- Audit log entry created (action: session.refresh or session.revoke)

### Acceptance Criteria
- [ ] Access token TTL 1 hour (short-lived)
- [ ] Refresh token TTL 7 days (long-lived)
- [ ] Refresh token rotation on each use (prevents replay)
- [ ] Supports max 5 concurrent sessions per user
- [ ] Session includes device fingerprint and IP address
- [ ] User can list and revoke sessions remotely
- [ ] Session refresh completes in <100ms (P95)

### Business Rules
- BR-001: Refresh token is single-use (rotates on each refresh)
- BR-002: Revoked tokens stored in blacklist until expiry
- BR-003: Max 5 concurrent sessions (oldest auto-revoked)
- BR-004: Session inactivity timeout 30 days (absolute expiry)

---

## UC-010: Bulk User Operations

**Priority**: High | **Phase**: 2 | **Complexity**: Medium

### Description
Platform Administrator performs bulk operations on users (create, update, deactivate) via CSV upload or API, with dry-run validation and progress tracking.

### Actors
- **Primary**: Platform Administrator
- **Secondary**: Background Job Service

### Preconditions
- Platform Admin is authenticated with `user:bulk-operations` permission
- CSV file follows required format (headers: email, display_name, role_ids, etc.)

### Main Success Scenario
1. Platform Admin uploads CSV file via API
2. System validates CSV format (headers, row count <10k)
3. System performs dry-run validation (all rows)
4. System returns validation report (total, valid, invalid, errors)
5. Platform Admin approves operation
6. System enqueues bulk operation job
7. System processes users in batches (100 per batch)
8. System logs each operation to audit log
9. System generates completion report
10. System notifies Platform Admin via email

### Alternative Flows

**ALT-010A: Dry-Run Only**
1. Platform Admin sets dry_run=true
2. System validates all rows without persisting
3. System returns validation report
4. Operation ends (no data changed)

**ALT-010B: Partial Failure**
1. System encounters validation error in batch
2. System rolls back batch transaction
3. System continues with next batch
4. System includes failed rows in completion report

**ALT-010C: Bulk Update**
1. CSV includes user_id column (update mode)
2. System validates users exist
3. System updates only changed fields
4. Resume to step 7 of main flow

**ALT-010D: Bulk Deactivate**
1. CSV includes user_ids to deactivate
2. System validates users exist and active
3. System sets status=suspended for all users
4. System revokes all active sessions
5. Resume to step 8 of main flow

### Error Cases
- **ERR-001**: CSV format invalid → Return 400 Bad Request with format errors
- **ERR-002**: Row count >10k → Return 400 with limit exceeded
- **ERR-003**: Validation failures → Return validation report with errors
- **ERR-004**: Job processing failure → Retry batch 3 times, then mark failed

### Postconditions
- Bulk operation job completed (or failed)
- Audit log entries created for each operation
- Completion report generated with success/failure counts
- Platform Admin notified of completion

### Acceptance Criteria
- [ ] Supports bulk create, update, deactivate operations
- [ ] Dry-run mode validates without persisting
- [ ] Processes 1000 users in <30 seconds
- [ ] Batch size 100 (transaction per batch)
- [ ] Partial failures do not rollback entire operation
- [ ] Completion report includes success/failure rows
- [ ] Progress tracking via job status API

### Business Rules
- BR-001: Max 10k users per bulk operation
- BR-002: Batch size 100 (balance performance and atomicity)
- BR-003: Failed batches retry 3 times with exponential backoff
- BR-004: Dry-run required before actual operation (safety check)

---

## UC-011: SCIM Provisioning

**Priority**: High | **Phase**: 3 | **Complexity**: High

### Description
External Identity Provider provisions users and groups to the system using SCIM 2.0 protocol, supporting real-time user lifecycle management.

### Actors
- **Primary**: External IdP (Okta, Azure AD, OneLogin)
- **Secondary**: SCIM Service, Audit System

### Preconditions
- Tenant has configured SCIM integration with bearer token
- IdP has SCIM endpoint URL and credentials
- IdP has attribute mapping configured

### Main Success Scenario (User Provisioning)
1. IdP sends SCIM POST /Users request with user data
2. System validates SCIM bearer token
3. System validates SCIM payload against schema
4. System maps SCIM attributes to user model
5. System creates user in database
6. System assigns default roles (if configured)
7. System logs SCIM operation to audit log
8. System returns SCIM User resource with id

### Alternative Flows

**ALT-011A: User Update**
1. IdP sends SCIM PATCH /Users/{id} request
2. System validates user exists
3. System applies patch operations (add, replace, remove)
4. System updates user in database
5. Resume to step 7 of main flow

**ALT-011B: User Deactivation**
1. IdP sends SCIM PATCH /Users/{id} with active=false
2. System sets user status=suspended
3. System revokes all active sessions
4. Resume to step 7 of main flow

**ALT-011C: Group Provisioning**
1. IdP sends SCIM POST /Groups request
2. System creates group (maps to role)
3. System assigns users to group (via members array)
4. Resume to step 7 of main flow

**ALT-011D: Bulk Operations**
1. IdP sends SCIM POST /Bulk request with multiple operations
2. System processes operations in transaction
3. System returns bulk response with operation results

### Error Cases
- **ERR-001**: Invalid bearer token → Return 401 Unauthorized
- **ERR-002**: Invalid SCIM schema → Return 400 Bad Request with schema errors
- **ERR-003**: User already exists → Return 409 Conflict
- **ERR-004**: Attribute mapping failed → Return 400 with mapping error
- **ERR-005**: IdP rate limit exceeded → Return 429 Too Many Requests

### Postconditions
- User/group provisioned in system
- Audit log entry created (action: scim.provision)
- IdP has SCIM resource ID for future updates

### Acceptance Criteria
- [ ] SCIM 2.0 protocol compliance (RFC 7643, 7644)
- [ ] Supports User and Group resource types
- [ ] Supports PATCH operations (add, replace, remove)
- [ ] Supports bulk operations (POST /Bulk)
- [ ] Attribute mapping configurable per tenant
- [ ] Bearer token authentication with rotation
- [ ] SCIM operations complete in <500ms (P95)
- [ ] Supports filtering and pagination (GET /Users?filter=)

### Business Rules
- BR-001: SCIM userName maps to user.email
- BR-002: SCIM groups map to roles
- BR-003: SCIM active=false → user.status=suspended
- BR-004: SCIM operations are idempotent (retry safe)
- BR-005: Bearer tokens rotate every 90 days

---

## UC-012: LDAP Sync

**Priority**: High | **Phase**: 3 | **Complexity**: High

### Description
System synchronizes users and groups from LDAP/Active Directory to the IAM system, supporting full sync and delta sync modes.

### Actors
- **Primary**: LDAP Sync Service (scheduled job)
- **Secondary**: LDAP/AD Server, Audit System

### Preconditions
- Tenant has configured LDAP integration (server URL, bind DN, base DN)
- LDAP server is reachable
- Bind credentials are valid

### Main Success Scenario (Full Sync)
1. Sync job triggers on schedule (daily at 2 AM)
2. System connects to LDAP server with bind credentials
3. System queries LDAP for all users in base DN
4. System queries LDAP for all groups in base DN
5. System maps LDAP attributes to user model (uid → email, cn → display_name)
6. System creates/updates users in database (upsert)
7. System maps LDAP groups to roles and assigns to users
8. System deactivates users not found in LDAP (if enabled)
9. System logs sync summary to audit log
10. System stores sync cursor (timestamp for delta sync)

### Alternative Flows

**ALT-012A: Delta Sync**
1. Sync job uses delta sync mode
2. System queries LDAP with modifyTimestamp >= last_sync_cursor
3. System processes only changed users/groups
4. Resume to step 6 of main flow

**ALT-012B: Group Membership Sync**
1. System queries LDAP group memberOf attributes
2. System maps LDAP groups to roles (configured mapping)
3. System updates user_roles assignments
4. System revokes roles if user removed from LDAP group

**ALT-012C: Nested Groups**
1. LDAP group contains other groups (nested)
2. System recursively resolves group membership (max depth 5)
3. System assigns roles from all resolved groups

### Error Cases
- **ERR-001**: LDAP server unreachable → Retry 3 times, log failure
- **ERR-002**: Bind credentials invalid → Log error, notify admin
- **ERR-003**: Attribute mapping failed → Log warning, use default values
- **ERR-004**: Sync timeout (>30 minutes) → Cancel sync, log partial results
- **ERR-005**: LDAP user missing required attribute → Skip user, log warning

### Postconditions
- Users synchronized with LDAP directory
- Groups mapped to roles and assigned
- Sync summary logged (users added, updated, deactivated)
- Sync cursor updated for delta sync

### Acceptance Criteria
- [ ] Full sync completes 10k users in <5 minutes
- [ ] Delta sync queries only changed entries (modifyTimestamp filter)
- [ ] Supports LDAP and Active Directory
- [ ] Attribute mapping configurable per tenant
- [ ] Group membership sync with nested groups (max depth 5)
- [ ] Deactivates users not found in LDAP (configurable)
- [ ] Sync failures retry 3 times with exponential backoff
- [ ] Sync summary includes: added, updated, deactivated, errors

### Business Rules
- BR-001: Full sync runs daily, delta sync runs hourly
- BR-002: LDAP uid maps to user.email (primary identifier)
- BR-003: LDAP groups map to roles (configured mapping table)
- BR-004: Users not in LDAP deactivated only if explicit config enabled
- BR-005: Nested group resolution max depth 5 (prevent infinite loops)

---

## UC-013: Audit Log Query

**Priority**: High | **Phase**: 3 | **Complexity**: Low

### Description
Platform Administrator queries audit logs to investigate security events, compliance reporting, and access history using filters and time ranges.

### Actors
- **Primary**: Platform Administrator, Compliance Officer
- **Secondary**: Audit Repository

### Preconditions
- Platform Admin is authenticated with `audit:read` permission
- Audit logs exist in database (append-only table)

### Main Success Scenario
1. Platform Admin initiates audit log query via API
2. System validates query parameters (time range, filters)
3. System applies tenant isolation (only tenant's logs)
4. System queries audit log repository with filters
5. System paginates results (default 100, max 1000 per page)
6. System returns audit log entries with metadata
7. System logs audit query event (who queried what)

### Alternative Flows

**ALT-013A: Filtered Query**
1. Platform Admin filters by actor_user_id, action, resource_type
2. System applies filters to query (AND logic)
3. Resume to step 5 of main flow

**ALT-013B: Time Range Query**
1. Platform Admin specifies start_time and end_time
2. System validates time range (max 90 days)
3. System queries logs within time range
4. Resume to step 5 of main flow

**ALT-013C: Resource History Query**
1. Platform Admin queries history of specific resource (resource_id)
2. System retrieves all log entries for resource (ordered by timestamp)
3. Resume to step 5 of main flow

**ALT-013D: Compliance Report**
1. Platform Admin requests compliance report (e.g., "who accessed sensitive data")
2. System runs predefined query template
3. System formats results as CSV/PDF
4. System returns report file

### Error Cases
- **ERR-001**: Time range >90 days → Return 400 Bad Request
- **ERR-002**: Invalid filter field → Return 400 with valid fields
- **ERR-003**: Pagination limit >1000 → Return 400 with max limit
- **ERR-004**: Platform Admin lacks permission → Return 403 Forbidden

### Postconditions
- Audit log entries returned to Platform Admin
- Audit query event logged (meta-audit)

### Acceptance Criteria
- [ ] Query supports filters: actor, action, resource_type, resource_id, time range
- [ ] Pagination supports cursor-based (not offset) for performance
- [ ] Query response time <5 seconds for 90-day range
- [ ] Export formats: JSON, CSV, PDF
- [ ] Compliance report templates (GDPR, SOC 2, CCPA)
- [ ] Audit logs are immutable (no UPDATE/DELETE)
- [ ] Log integrity verified with HMAC signatures

### Business Rules
- BR-001: Audit logs are append-only (no modifications)
- BR-002: Audit queries limited to 90-day time range (performance)
- BR-003: All audit queries are logged (audit the auditors)
- BR-004: Audit logs include resource snapshots (before/after state)
- BR-005: Log retention 7 years (compliance requirement)

---

## UC-014: Access Certification Campaign

**Priority**: Medium | **Phase**: 4 | **Complexity**: Medium

### Description
Platform Administrator initiates access certification campaigns to review and certify user permissions, ensuring least-privilege access and compliance.

### Actors
- **Primary**: Platform Administrator
- **Secondary**: Delegated Admin (reviewer), End User

### Preconditions
- Platform Admin is authenticated with `certification:manage` permission
- Users and roles exist in system

### Main Success Scenario
1. Platform Admin initiates certification campaign via API
2. System defines campaign scope (all users, specific roles, time period)
3. System generates review assignments (delegated admins review their teams)
4. System sends review tasks to delegated admins
5. Delegated admin reviews user access (approve, revoke, modify)
6. System applies approved changes (revoke roles, update scopes)
7. System logs certification decisions to audit log
8. System generates certification report (compliance proof)
9. System archives campaign results

### Alternative Flows

**ALT-014A: User Self-Certification**
1. User receives self-certification task
2. User reviews their own access and confirms need
3. Manager approves or denies user's certification
4. Resume to step 6 of main flow

**ALT-014B: Automated Revocation**
1. Review deadline expires without response
2. System auto-revokes access (if configured)
3. System notifies user and admin
4. Resume to step 7 of main flow

**ALT-014C: Risk-Based Targeting**
1. System identifies high-risk access (admin roles, sensitive data)
2. System prioritizes high-risk users in campaign
3. Resume to step 3 of main flow

### Error Cases
- **ERR-001**: Campaign scope invalid → Return 400 Bad Request
- **ERR-002**: Reviewer lacks permission → Return 403 Forbidden
- **ERR-003**: Certification deadline expired → Auto-revoke or escalate
- **ERR-004**: Review decision conflicts → Escalate to Platform Admin

### Postconditions
- Access certification campaign completed
- Approved access retained, unapproved access revoked
- Certification report generated for compliance
- Audit log captures all certification decisions

### Acceptance Criteria
- [ ] Campaign supports scope: all users, specific roles, time period
- [ ] Delegated admins review users in their teams
- [ ] Supports approve, revoke, modify decisions
- [ ] Auto-revokes access after deadline (configurable)
- [ ] Certification report includes: user, role, decision, reviewer, timestamp
- [ ] Campaign completion in <15 minutes for 1000 users
- [ ] Email notifications for review tasks

### Business Rules
- BR-001: Certification campaigns run quarterly (compliance requirement)
- BR-002: Auto-revocation enabled for high-risk roles
- BR-003: Managers can only certify their direct reports
- BR-004: Certification decisions are immutable (audit trail)
- BR-005: Unreviewed access auto-revokes after 30 days

---

## UC-015: AI Permission Recommendations

**Priority**: Medium | **Phase**: 4 | **Complexity**: High

### Description
System uses AI/ML to analyze access patterns and recommend optimal permission assignments, identifying over-privileged users and suggesting least-privilege roles.

### Actors
- **Primary**: Delegated Admin
- **Secondary**: AI Recommendation Engine, Audit System

### Preconditions
- System has collected 30+ days of access pattern data
- AI model is trained on tenant's access patterns
- Delegated Admin is authenticated with `ai-recommendations:view` permission

### Main Success Scenario
1. Delegated Admin requests AI recommendations via API
2. System loads user's access history (last 90 days)
3. System analyzes used vs granted permissions
4. AI model identifies unused permissions (over-provisioning)
5. AI model recommends optimal role assignments
6. System calculates confidence score for each recommendation
7. System presents recommendations to Delegated Admin (sorted by confidence)
8. Delegated Admin reviews and applies recommendations
9. System logs recommendation acceptance/rejection to audit log

### Alternative Flows

**ALT-015A: Anomaly Detection**
1. AI model detects unusual access pattern (e.g., user accessing new resources)
2. System generates security alert
3. System recommends investigation or temporary access revocation
4. Resume to step 7 of main flow

**ALT-015B: Role Mining**
1. AI model clusters users with similar access patterns
2. System recommends new role definition (common permissions)
3. Delegated Admin creates new role from recommendation
4. System assigns new role to clustered users

**ALT-015C: Explainable Recommendations**
1. Delegated Admin requests explanation for recommendation
2. System shows: unused permissions, access frequency, similar users
3. System highlights risk factors (high-privilege, sensitive data)
4. Resume to step 8 of main flow

### Error Cases
- **ERR-001**: Insufficient data for recommendations → Return empty list
- **ERR-002**: AI model unavailable → Return 503 Service Unavailable
- **ERR-003**: Confidence score <50% → Filter out recommendation
- **ERR-004**: Delegated Admin lacks permission → Return 403 Forbidden

### Postconditions
- AI recommendations generated for users
- Delegated Admin reviews and applies recommendations
- Audit log captures recommendation acceptance/rejection
- User permissions optimized (least-privilege)

### Acceptance Criteria
- [ ] Recommendations based on 90-day access history
- [ ] Identifies unused permissions (granted but never used)
- [ ] Recommends least-privilege roles (minimal permissions)
- [ ] Confidence score >70% for recommendations
- [ ] Explainable recommendations (show reasoning)
- [ ] Anomaly detection for unusual access patterns
- [ ] Recommendation generation in <10 seconds (P95)
- [ ] Supports role mining (discover new role patterns)

### Business Rules
- BR-001: Recommendations require 30-day minimum data
- BR-002: Confidence score <70% filtered out (too uncertain)
- BR-003: Anomalies trigger security alerts (not auto-revoke)
- BR-004: AI model retrains weekly on new access patterns
- BR-005: Recommendations are advisory (not auto-applied)

---

## Use Case Summary

| ID | Use Case | Actor | Priority | Phase | Complexity |
|----|----------|-------|----------|-------|------------|
| UC-001 | User Registration & Onboarding | Platform Admin | Critical | 1 | Medium |
| UC-002 | Passwordless Authentication | End User | Critical | 1 | Medium |
| UC-003 | SSO Authentication (SAML/OIDC) | End User | Critical | 1 | High |
| UC-004 | Role Assignment | Platform Admin | Critical | 1 | Low |
| UC-005 | RBAC Permission Check | System | Critical | 1 | Medium |
| UC-006 | Scope Definition (ABAC) | Platform Admin | High | 2 | Medium |
| UC-007 | ABAC Permission Check | System | High | 2 | High |
| UC-008 | Tenant Isolation Enforcement | System | Critical | 1 | Medium |
| UC-009 | Session Management | End User | High | 2 | Low |
| UC-010 | Bulk User Operations | Platform Admin | High | 2 | Medium |
| UC-011 | SCIM Provisioning | External IdP | High | 3 | High |
| UC-012 | LDAP Sync | LDAP Sync Service | High | 3 | High |
| UC-013 | Audit Log Query | Platform Admin | High | 3 | Low |
| UC-014 | Access Certification Campaign | Platform Admin | Medium | 4 | Medium |
| UC-015 | AI Permission Recommendations | Delegated Admin | Medium | 4 | High |

**Total Use Cases**: 15
**Critical Priority**: 6
**High Priority**: 7
**Medium Priority**: 2
**High Complexity**: 5
**Medium Complexity**: 8
**Low Complexity**: 2

---

*Generated from plan.md use case extraction*
*Use case-driven planning approach applied*
