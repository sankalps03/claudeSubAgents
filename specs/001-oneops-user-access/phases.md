# Implementation Phases: OneOps User & Access Management

**Feature**: 001-oneops-user-access
**Date**: 2025-10-07
**Total Phases**: 4
**Total Duration**: 9 weeks (4-person team)

---

## Phase Overview

| Phase | Focus Area | Use Cases | Duration | Deliverable |
|-------|-----------|-----------|----------|-------------|
| **Phase 1** | Core Identity & Access | 6 UCs | 3 weeks | User management, authentication, RBAC, tenant isolation |
| **Phase 2** | Advanced Authorization | 4 UCs | 2 weeks | ABAC, session management, bulk operations |
| **Phase 3** | External Integrations | 3 UCs | 2 weeks | SCIM, LDAP sync, audit querying |
| **Phase 4** | AI Governance | 2 UCs | 2 weeks | Access certification, AI recommendations |

---

## Phase 1: Core Identity & Access

**Duration**: 3 weeks (Weeks 1-3)
**Team Size**: 4 developers
**Status**: Planned

### Goal
Establish foundational IAM capabilities with user management, authentication, and basic authorization.

### Use Cases in This Phase

#### UC-001: User Registration & Onboarding
- **Priority**: Critical
- **Complexity**: Medium
- **Dependencies**: None (foundational)
- **Deliverable**: User CRUD operations with multi-tenant isolation

#### UC-002: Passwordless Authentication
- **Priority**: Critical
- **Complexity**: Medium
- **Dependencies**: UC-001 (requires users to exist)
- **Deliverable**: Magic link, TOTP, WebAuthn authentication

#### UC-003: SSO Authentication (SAML/OIDC)
- **Priority**: Critical
- **Complexity**: High
- **Dependencies**: UC-001 (requires users to exist)
- **Deliverable**: SAML/OIDC integration with JIT provisioning

#### UC-004: Role Assignment
- **Priority**: Critical
- **Complexity**: Low
- **Dependencies**: UC-001 (requires users to exist)
- **Deliverable**: Role management and assignment

#### UC-005: RBAC Permission Check
- **Priority**: Critical
- **Complexity**: Medium
- **Dependencies**: UC-004 (requires roles)
- **Deliverable**: Authorization service with <50ms P99 latency

#### UC-008: Tenant Isolation Enforcement
- **Priority**: Critical
- **Complexity**: Medium
- **Dependencies**: UC-001 (cross-cutting concern)
- **Deliverable**: RLS policies and tenant context middleware

### Phase Deliverables

#### 1. User Management System
- **Components**:
  - UserRepository (PostgreSQL with RLS)
  - UserService (application logic)
  - User domain model
  - POST/GET/PATCH/DELETE /v1/users endpoints
- **Tests**:
  - Contract tests for all user API endpoints
  - Integration test for registration flow
  - Unit tests for validation logic
- **Acceptance Criteria**:
  - Users can be created with minimum fields (email, display_name, tenant_id)
  - Email uniqueness enforced per tenant
  - User profiles support extensible attributes (JSONB)
  - Response time <100ms P95

#### 2. Passwordless Authentication System
- **Components**:
  - MagicLinkProvider (15-minute TTL tokens)
  - TOTPProvider (30-second time windows)
  - WebAuthnProvider (FIDO2 support)
  - SessionService (JWT tokens)
  - POST /v1/auth/magic-link, /v1/auth/totp, /v1/auth/webauthn endpoints
- **Tests**:
  - Contract tests for auth endpoints
  - Integration test for magic link flow
  - Integration test for TOTP flow
  - Integration test for WebAuthn flow
- **Acceptance Criteria**:
  - Magic link authentication completes in <2 seconds P95
  - TOTP validation allows ±1 time window
  - WebAuthn supports FIDO2/U2F keys
  - Failed attempts rate-limited (5 per 15 minutes)

#### 3. SSO Authentication System
- **Components**:
  - SAMLProvider (SAML 2.0 Web Browser SSO)
  - OIDCProvider (Authorization Code Flow)
  - JITProvisioningService (auto-create users)
  - GET /v1/auth/saml/login, /v1/auth/oidc/login endpoints
- **Tests**:
  - Integration test for SAML flow with mock IdP
  - Integration test for OIDC flow with mock IdP
  - Integration test for JIT provisioning
- **Acceptance Criteria**:
  - SAML signature validation working
  - OIDC token validation working
  - JIT provisioning creates users on first login
  - Attribute mapping configurable per tenant
  - SSO completes in <3 seconds P95

#### 4. Role Management System
- **Components**:
  - RoleRepository (PostgreSQL)
  - RoleService (application logic)
  - Role domain model with inheritance
  - POST/GET/PATCH/DELETE /v1/roles endpoints
  - POST /v1/users/{id}/roles (role assignment)
- **Tests**:
  - Contract tests for role endpoints
  - Integration test for role assignment
  - Unit test for role inheritance resolution
- **Acceptance Criteria**:
  - Roles can be created with permissions array
  - Roles support inheritance (parent_role_id)
  - Multiple roles per user supported
  - Time-bound assignments with auto-revocation

#### 5. Authorization System (RBAC)
- **Components**:
  - AuthorizationService (PDP - Policy Decision Point)
  - PermissionEvaluator (RBAC logic)
  - Redis cache layer
  - POST /v1/authz/check endpoint
- **Tests**:
  - Integration test for permission check E2E
  - Performance test for <50ms P99 latency
  - Unit test for role inheritance resolution
  - Integration test for cache hit/miss scenarios
- **Acceptance Criteria**:
  - Authorization latency <50ms P99 with cache
  - Authorization latency <200ms P99 cache miss
  - Cache hit ratio >90% under load
  - Deny by default (explicit permission required)
  - Supports role inheritance (max depth 5)

#### 6. Tenant Isolation System
- **Components**:
  - TenantContextMiddleware (extracts tenant_id from JWT)
  - PostgreSQL RLS policies (all user tables)
  - Database session tenant context
- **Tests**:
  - Integration test for cross-tenant access blocking
  - Penetration test for tenant isolation
  - Unit test for middleware tenant validation
- **Acceptance Criteria**:
  - All tables have tenant_id column (non-nullable)
  - RLS policies enforce tenant_id matching
  - Middleware validates tenant_id in all requests
  - MSP operators can override with audit trail
  - Zero cross-tenant data leaks in testing

### Testing Milestone for Phase 1

**Definition of Done**:
- [x] All contract tests passing (API schemas validated)
- [x] All integration tests passing (E2E flows working)
- [x] All unit tests passing with >80% coverage
- [x] Performance tests passing (<50ms P99 for authorization, <100ms P95 for user ops)
- [x] Manual quickstart scenarios executable
- [x] Code reviewed and merged to main branch
- [x] Deployed to staging environment
- [x] Security review completed (tenant isolation verified)

**Integration Test Scenario**:
```gherkin
Feature: Core IAM Functionality

  Scenario: End-to-end user registration and authorization
    Given a platform admin is authenticated with user management permissions
    When the admin creates a new user "jane.doe@example.com" in tenant "acme-corp"
    And assigns the "incident-responder" role to the user
    And the user authenticates via magic link
    Then the user's session is established
    And the authorization check for "read:incident" returns allowed
    And the authorization check for "delete:incident" returns denied
    And cross-tenant access to tenant "other-corp" is blocked
```

### Parallel Execution Strategy

**Track A: User Management + Authentication** (2 developers)
- Week 1: UC-001 (User Registration)
- Week 2: UC-002 (Passwordless Auth) + UC-003 (SSO Auth) in parallel
- Week 3: Integration testing and bug fixes

**Track B: Authorization + Tenant Isolation** (2 developers)
- Week 1: UC-004 (Role Assignment) + UC-008 (Tenant Isolation) setup
- Week 2: UC-005 (RBAC Permission Check) + UC-008 (RLS policies)
- Week 3: Performance testing and optimization

**Synchronization Points**:
- End of Week 1: Track B needs User model from Track A
- End of Week 2: Both tracks integrate for E2E testing
- End of Week 3: Phase 1 acceptance testing

### Risks and Mitigations

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| RBAC performance <50ms P99 | High | Medium | Early performance testing, Redis optimization, query tuning |
| SSO IdP compatibility issues | Medium | High | Test with Okta, Azure AD, OneLogin; strict SAML/OIDC spec adherence |
| Tenant isolation breach | Critical | Low | Comprehensive penetration testing, RLS policy review, code audit |
| WebAuthn browser compatibility | Medium | Medium | Fallback to TOTP, progressive enhancement |

---

## Phase 2: Advanced Authorization & Session Management

**Duration**: 2 weeks (Weeks 4-5)
**Team Size**: 4 developers
**Status**: Planned

### Goal
Add ABAC capabilities, scope management, session controls, and bulk operations.

### Use Cases in This Phase

#### UC-006: Scope Definition (ABAC)
- **Priority**: High
- **Complexity**: Medium
- **Dependencies**: UC-004 (requires roles)
- **Deliverable**: ABAC scope rules with attribute-based conditions

#### UC-007: ABAC Permission Check
- **Priority**: High
- **Complexity**: High
- **Dependencies**: UC-005 (extends RBAC), UC-006 (requires scopes)
- **Deliverable**: ABAC evaluation engine with <100ms P99 latency

#### UC-009: Session Management
- **Priority**: High
- **Complexity**: Low
- **Dependencies**: UC-002, UC-003 (requires authentication)
- **Deliverable**: Session refresh, revocation, multi-device support

#### UC-010: Bulk User Operations
- **Priority**: High
- **Complexity**: Medium
- **Dependencies**: UC-001 (requires user CRUD)
- **Deliverable**: CSV-based bulk create/update/deactivate

### Phase Deliverables

#### 1. ABAC Scope System
- **Components**:
  - ScopeRepository (PostgreSQL)
  - ScopeService (validation, parsing)
  - Scope domain model (JSON-based policy language)
  - POST/GET /v1/scopes endpoints
- **Tests**:
  - Contract tests for scope endpoints
  - Unit test for scope rule parsing
  - Unit test for attribute type validation
- **Acceptance Criteria**:
  - Scope rules support operators: =, !=, IN, NOT IN, <, >
  - Scope rules support logical operators: AND, OR, NOT
  - Scope rules reference user/resource/contextual attributes
  - Scope creation validates attribute existence
  - Response time <100ms P95

#### 2. ABAC Evaluation Engine
- **Components**:
  - Refactor AuthorizationService (RBAC + ABAC)
  - AttributeResolver (fetch user/resource attributes)
  - ScopeEvaluator (evaluate scope rules)
  - Redis cache with attribute-aware keys
- **Tests**:
  - Integration test for ABAC permission check
  - Performance test for <100ms P99 latency
  - Unit test for complex scope rules (nested AND/OR)
  - Integration test for contextual attributes (IP, time)
- **Acceptance Criteria**:
  - ABAC latency <100ms P99 with cache
  - ABAC latency <500ms P99 cache miss
  - Supports attribute types: string, number, array, boolean
  - Cache key includes attribute values
  - Deny by default (missing attributes = denied)

#### 3. Session Management System
- **Components**:
  - SessionRepository (Redis)
  - SessionService (refresh, revocation)
  - GET /v1/sessions (list), DELETE /v1/sessions/{id} (revoke)
  - POST /v1/auth/refresh endpoint
- **Tests**:
  - Integration test for session refresh
  - Integration test for session revocation
  - Integration test for multi-device sessions
  - Unit test for refresh token rotation
- **Acceptance Criteria**:
  - Access token TTL 1 hour
  - Refresh token TTL 7 days
  - Refresh token rotation on each use
  - Max 5 concurrent sessions per user
  - Session refresh completes in <100ms P95

#### 4. Bulk Operations System
- **Components**:
  - BulkUserService (CSV processing, validation)
  - BulkOperationJob (background job)
  - POST /v1/users/bulk (create/update/deactivate)
  - GET /v1/jobs/{id} (progress tracking)
- **Tests**:
  - Integration test for bulk create with dry-run
  - Integration test for partial failure handling
  - Performance test for 1000 users in <30 seconds
  - Unit test for CSV validation
- **Acceptance Criteria**:
  - Supports bulk create, update, deactivate
  - Dry-run mode validates without persisting
  - Processes 1000 users in <30 seconds
  - Batch size 100 (transaction per batch)
  - Completion report with success/failure counts

### Testing Milestone for Phase 2

**Definition of Done**:
- [x] All contract tests passing
- [x] All integration tests passing
- [x] Performance tests passing (<100ms P99 for ABAC)
- [x] Unit tests >80% coverage
- [x] Code reviewed and merged
- [x] Deployed to staging
- [x] ABAC performance validated under load

**Integration Test Scenario**:
```gherkin
Feature: Advanced Authorization with ABAC

  Scenario: Attribute-based permission check
    Given a user "jane.doe@example.com" with attribute "department=Engineering"
    And a scope rule "user.department = resource.owner_department"
    And a resource "incident-123" with attribute "owner_department=Engineering"
    When the authorization check is performed for "read:incident"
    Then RBAC allows the action (user has incident-responder role)
    And ABAC scope rule matches (both departments = Engineering)
    And the authorization returns allowed
```

### Parallel Execution Strategy

**Track A: ABAC System** (2 developers)
- Week 4: UC-006 (Scope Definition) + UC-007 (ABAC Evaluation)
- Week 5: Performance testing and cache optimization

**Track B: Session & Bulk Operations** (2 developers)
- Week 4: UC-009 (Session Management)
- Week 5: UC-010 (Bulk User Operations)

### Risks and Mitigations

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| ABAC performance degradation | High | Medium | Attribute caching, query optimization, rule simplification |
| Complex scope rules slow evaluation | Medium | High | Rule complexity limits, timeout enforcement (500ms) |
| Bulk operation failures | Medium | Medium | Batch transactions, retry logic, partial failure handling |

---

## Phase 3: External Integrations

**Duration**: 2 weeks (Weeks 6-7)
**Team Size**: 4 developers
**Status**: Planned

### Goal
Enable SCIM provisioning, LDAP sync, and audit log querying for compliance.

### Use Cases in This Phase

#### UC-011: SCIM Provisioning
- **Priority**: High
- **Complexity**: High
- **Dependencies**: UC-001 (requires user CRUD)
- **Deliverable**: SCIM 2.0 endpoint for IdP provisioning

#### UC-012: LDAP Sync
- **Priority**: High
- **Complexity**: High
- **Dependencies**: UC-001, UC-004 (requires user and role CRUD)
- **Deliverable**: LDAP/AD sync with full and delta modes

#### UC-013: Audit Log Query
- **Priority**: High
- **Complexity**: Low
- **Dependencies**: All (requires audit logs)
- **Deliverable**: Audit log API with filtering and export

### Phase Deliverables

#### 1. SCIM Provisioning System
- **Components**:
  - SCIMHandler (SCIM 2.0 protocol)
  - SCIMUserMapper (SCIM ↔ User model)
  - SCIMGroupMapper (SCIM ↔ Role model)
  - POST/PATCH/DELETE /scim/v2/Users, /scim/v2/Groups endpoints
- **Tests**:
  - Contract tests for SCIM endpoints (RFC 7644)
  - Integration test for user provisioning
  - Integration test for group provisioning
  - Integration test for bulk operations
- **Acceptance Criteria**:
  - SCIM 2.0 protocol compliance
  - Supports User and Group resource types
  - Supports PATCH operations (add, replace, remove)
  - Supports bulk operations (POST /Bulk)
  - Attribute mapping configurable per tenant
  - Response time <500ms P95

#### 2. LDAP Sync System
- **Components**:
  - LDAPClient (go-ldap/ldap)
  - LDAPSyncService (full sync, delta sync)
  - LDAPAttributeMapper (LDAP ↔ User model)
  - LDAPSyncJob (scheduled job)
- **Tests**:
  - Integration test for full sync (mock LDAP)
  - Integration test for delta sync
  - Integration test for group membership sync
  - Performance test for 10k users in <5 minutes
- **Acceptance Criteria**:
  - Full sync completes 10k users in <5 minutes
  - Delta sync queries only changed entries
  - Supports LDAP and Active Directory
  - Group membership sync with nested groups (max depth 5)
  - Deactivates users not in LDAP (configurable)
  - Sync summary: added, updated, deactivated, errors

#### 3. Audit Log Query System
- **Components**:
  - AuditRepository (query methods)
  - AuditQueryService (filtering, pagination)
  - AuditExportService (CSV, PDF)
  - GET /v1/audit-logs endpoint
- **Tests**:
  - Integration test for filtered query
  - Integration test for time range query
  - Integration test for resource history
  - Performance test for 90-day query <5 seconds
- **Acceptance Criteria**:
  - Query filters: actor, action, resource_type, resource_id, time range
  - Cursor-based pagination (not offset)
  - Query response <5 seconds for 90-day range
  - Export formats: JSON, CSV, PDF
  - Compliance report templates (GDPR, SOC 2)

### Testing Milestone for Phase 3

**Definition of Done**:
- [x] All contract tests passing (SCIM RFC compliance)
- [x] All integration tests passing
- [x] Performance tests passing (LDAP sync <5 min, audit query <5 sec)
- [x] Unit tests >80% coverage
- [x] Code reviewed and merged
- [x] Deployed to staging
- [x] IdP compatibility verified (Okta, Azure AD)

**Integration Test Scenario**:
```gherkin
Feature: SCIM User Provisioning

  Scenario: IdP provisions user via SCIM
    Given an IdP sends SCIM POST /Users request with user "john.smith@example.com"
    When the system receives the request
    Then the system validates SCIM bearer token
    And the system creates user in tenant
    And the system assigns default roles based on SCIM groups
    And the system returns SCIM User resource with id
```

### Parallel Execution Strategy

**Track A: SCIM System** (2 developers)
- Week 6: UC-011 (SCIM User provisioning)
- Week 7: SCIM Group provisioning + Bulk operations

**Track B: LDAP & Audit** (2 developers)
- Week 6: UC-012 (LDAP Sync)
- Week 7: UC-013 (Audit Log Query)

### Risks and Mitigations

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| SCIM IdP compatibility issues | Medium | High | Test with Okta, Azure AD, OneLogin; strict SCIM spec |
| LDAP sync failures (100k users) | Medium | Medium | Batch processing, delta sync, circuit breakers |
| Audit query performance degradation | Low | Low | Database indexing, query optimization, time range limits |

---

## Phase 4: AI Governance & Compliance

**Duration**: 2 weeks (Weeks 8-9)
**Team Size**: 4 developers
**Status**: Planned

### Goal
AI-assisted governance and compliance features for access certification and permission optimization.

### Use Cases in This Phase

#### UC-014: Access Certification Campaign
- **Priority**: Medium
- **Complexity**: Medium
- **Dependencies**: UC-004 (requires roles and assignments)
- **Deliverable**: Access certification workflow with reviewer assignments

#### UC-015: AI Permission Recommendations
- **Priority**: Medium
- **Complexity**: High
- **Dependencies**: UC-005, UC-013 (requires authorization data and audit logs)
- **Deliverable**: AI-driven permission recommendations with explainability

### Phase Deliverables

#### 1. Access Certification System
- **Components**:
  - CertificationCampaignService (campaign management)
  - CertificationReviewService (reviewer workflow)
  - CertificationReportService (compliance reports)
  - POST /v1/certifications (create campaign)
  - GET /v1/certifications/{id}/reviews (review tasks)
  - POST /v1/certifications/{id}/reviews/{reviewId} (approve/revoke)
- **Tests**:
  - Integration test for campaign creation
  - Integration test for review workflow
  - Integration test for auto-revocation on deadline
  - Performance test for 1000 users in <15 minutes
- **Acceptance Criteria**:
  - Campaign scope: all users, specific roles, time period
  - Delegated admins review users in their teams
  - Supports approve, revoke, modify decisions
  - Auto-revokes access after deadline (configurable)
  - Certification report: user, role, decision, reviewer, timestamp
  - Campaign completion <15 minutes for 1000 users

#### 2. AI Recommendation System
- **Components**:
  - AIRecommendationEngine (ML model)
  - AccessPatternAnalyzer (audit log analysis)
  - RecommendationService (generate recommendations)
  - ExplainabilityService (show reasoning)
  - GET /v1/ai/recommendations (get recommendations)
  - POST /v1/ai/recommendations/{id}/apply (accept recommendation)
- **Tests**:
  - Integration test for recommendation generation
  - Integration test for anomaly detection
  - Integration test for role mining
  - Unit test for confidence score calculation
- **Acceptance Criteria**:
  - Recommendations based on 90-day access history
  - Identifies unused permissions (granted but never used)
  - Recommends least-privilege roles
  - Confidence score >70% for recommendations
  - Explainable recommendations (show reasoning)
  - Anomaly detection for unusual access patterns
  - Recommendation generation in <10 seconds P95

### Testing Milestone for Phase 4

**Definition of Done**:
- [x] All contract tests passing
- [x] All integration tests passing
- [x] Performance tests passing
- [x] Unit tests >80% coverage
- [x] Code reviewed and merged
- [x] Deployed to staging
- [x] AI model accuracy validated (>80% precision)

**Integration Test Scenario**:
```gherkin
Feature: AI Permission Recommendations

  Scenario: AI recommends removing unused permissions
    Given a user "jane.doe@example.com" with "admin" role
    And the user has never used "delete:user" permission (90 days)
    When the AI generates recommendations
    Then the system recommends revoking "delete:user" permission
    And the recommendation has confidence score >80%
    And the explanation shows "Permission granted but never used in 90 days"
```

### Parallel Execution Strategy

**Track A: Access Certification** (2 developers)
- Week 8: UC-014 (Certification campaign creation, review workflow)
- Week 9: Certification reporting, auto-revocation

**Track B: AI Recommendations** (2 developers)
- Week 8: UC-015 (AI model training, recommendation generation)
- Week 9: Explainability, anomaly detection

### Risks and Mitigations

| Risk | Impact | Probability | Mitigation |
|------|--------|-------------|------------|
| AI model low accuracy | Medium | Medium | 30-day minimum data requirement, confidence threshold 70% |
| Certification workflow complex | Low | Low | Iterative user testing, simplified UI |
| AI recommendations auto-applied by mistake | High | Low | Recommendations are advisory (manual approval required) |

---

## Phase Dependencies

```mermaid
graph TD
    P1[Phase 1: Core Identity & Access] --> P2[Phase 2: Advanced Authorization]
    P1 --> P3[Phase 3: External Integrations]
    P2 --> P4[Phase 4: AI Governance]
    P3 --> P4
```

**Critical Path**: Phase 1 → Phase 2 → Phase 4 (7 weeks)
**Parallel Path**: Phase 1 → Phase 3 (can start after Phase 1, parallel to Phase 2)

---

## Resource Allocation

### Team Composition (4 developers)

**Backend Developers**: 3
- Developer 1: Track A (User Management, ABAC, SCIM)
- Developer 2: Track A (Authentication, Sessions, LDAP)
- Developer 3: Track B (Authorization, Bulk Ops, Audit)

**AI/ML Developer**: 1
- Developer 4: AI Recommendation Engine, Access Pattern Analysis

### Weekly Time Allocation

**Development**: 60% (24 hours/week per developer)
**Testing**: 20% (8 hours/week per developer)
**Code Review**: 10% (4 hours/week per developer)
**Planning/Retro**: 10% (4 hours/week per developer)

---

## Success Metrics

### Phase 1 Success Metrics
- [ ] Authorization latency <50ms P99
- [ ] User creation latency <100ms P95
- [ ] Zero cross-tenant data leaks
- [ ] All authentication methods working (magic link, TOTP, WebAuthn, SSO)
- [ ] >90% cache hit ratio for authorization

### Phase 2 Success Metrics
- [ ] ABAC latency <100ms P99
- [ ] Bulk 1000 users in <30 seconds
- [ ] Session refresh <100ms P95
- [ ] Scope rule evaluation timeout <500ms

### Phase 3 Success Metrics
- [ ] SCIM provisioning <500ms P95
- [ ] LDAP sync 10k users in <5 minutes
- [ ] Audit query 90-day range in <5 seconds
- [ ] SCIM 2.0 compliance verified with 3 IdPs

### Phase 4 Success Metrics
- [ ] Certification campaign 1000 users in <15 minutes
- [ ] AI recommendation accuracy >80% precision
- [ ] AI recommendation generation <10 seconds P95
- [ ] Confidence score >70% for all recommendations

---

## Rollback Strategy

### Phase Rollback Plan

**Phase 1 Rollback**: Not applicable (foundational phase)

**Phase 2 Rollback**:
- Disable ABAC (fallback to RBAC only)
- Revert AuthorizationService to Phase 1 version
- Disable bulk operations endpoint
- Keep session management (low risk)

**Phase 3 Rollback**:
- Disable SCIM endpoint (IdP falls back to manual provisioning)
- Pause LDAP sync job (keep existing users)
- Disable audit query features (logs still collected)

**Phase 4 Rollback**:
- Disable AI recommendations endpoint
- Pause certification campaigns (manual access reviews)
- Keep audit data collection (needed for Phase 3)

### Feature Flags

Each phase has feature flags for gradual rollout:
- `ENABLE_ABAC` (Phase 2)
- `ENABLE_BULK_OPERATIONS` (Phase 2)
- `ENABLE_SCIM` (Phase 3)
- `ENABLE_LDAP_SYNC` (Phase 3)
- `ENABLE_AI_RECOMMENDATIONS` (Phase 4)
- `ENABLE_CERTIFICATIONS` (Phase 4)

---

*Generated from plan.md phase breakdown*
*Use case-driven planning approach applied*
*Total Duration: 9 weeks | Team Size: 4 developers*
