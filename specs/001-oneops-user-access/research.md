# Research & Technical Decisions: OneOps IAM Module

**Date**: 2025-10-07
**Feature**: OneOps User & Access Management
**Purpose**: Document technical decisions and resolve specification ambiguities

---

## 1. Authentication Architecture

### Decision: Multi-Method Passwordless with SSO Priority

**Rationale**:
- Passwordless reduces attack surface (no password databases to breach)
- SSO integration is primary for enterprise customers (80% of target users)
- WebAuthn/FIDO2 provides strongest security for high-privilege accounts
- Magic links provide fallback for SSO outages

**Recommended Priority Order**:
1. **SSO (SAML 2.0 / OIDC)** - Primary for enterprise users
2. **WebAuthn/FIDO2** - For platform admins and high-privilege accounts
3. **TOTP (Time-based OTP)** - For users without hardware keys
4. **Magic Links** - Fallback method, emergency access

**Alternatives Considered**:
- Password + MFA: Rejected due to password management overhead and breach risk
- SMS OTP: Rejected due to SIM swapping vulnerabilities
- Email OTP codes: Rejected in favor of magic links (better UX, same security)

**Implementation Considerations**:
- Session timeout: **Default 8 hours**, configurable per tenant (15min - 24h range)
- Concurrent session limit: **Default 5 sessions per user**, configurable (1-10 range)
- Session storage: Distributed cache (Redis) with JWT tokens for stateless validation
- SSO attribute mapping: Configurable per IdP with standard SAML/OIDC claims

### Decision: SSO Integration via SAML 2.0 and OIDC

**Rationale**:
- SAML 2.0: Enterprise standard, required for legacy IdPs (ADFS, Shibboleth)
- OIDC: Modern standard, better mobile support, JSON-based (easier integration)
- Support both to maximize compatibility

**SAML Implementation**:
- SP-initiated flow for direct access
- IdP-initiated flow for SSO portals
- JIT (Just-In-Time) provisioning with attribute trust
- Metadata exchange for setup simplification

**OIDC Implementation**:
- Authorization Code flow with PKCE for security
- Refresh tokens for long-lived sessions
- ID token validation with issuer verification
- JIT provisioning with claims mapping

**Implementation Considerations**:
- Certificate rotation: Support multiple active SAML signing certificates
- Clock skew tolerance: 5 minutes for SAML assertion validation
- Attribute mapping UI: Visual mapper for IdP claims to OneOps user attributes

---

## 2. Authorization Engine

### Decision: Hybrid RBAC + ABAC with Policy Decision Point (PDP)

**Rationale**:
- RBAC alone is insufficient for dynamic, attribute-based rules (e.g., "access tickets assigned to my team")
- Pure ABAC is complex for admins to manage
- Hybrid approach: RBAC for role assignment, ABAC for scoping within roles
- Centralized PDP ensures consistent policy enforcement

**Architecture**:
```
Request → API Gateway → PDP (isAuthorized) → Resource Service
                          ↓
                    Policy Engine
                    (RBAC + ABAC evaluation)
                          ↓
                    Attribute Providers
                    (User attrs, Resource attrs, Env attrs)
```

**Policy Evaluation Algorithm**:
1. Check if user has required role (RBAC check)
2. If role granted, evaluate scope rules (ABAC check)
3. Combine with logical AND: `hasRole(user, requiredRole) AND matchesScope(resource, scopeRules)`
4. Apply "explicit deny overrides allow" and "deny by default"

**Caching Strategy for <50ms P99**:
- **L1 Cache (Local)**: In-memory cache of user's effective permissions (5min TTL, LRU eviction)
- **L2 Cache (Distributed)**: Redis cache of policy evaluation results (15min TTL)
- **Cache Invalidation**: On permission change, invalidate user's cache entries
- **Preloading**: Eagerly load permissions on login, store in session

**Alternatives Considered**:
- External Policy Engine (Open Policy Agent): Deferred to future for extensibility
- Pre-computed permissions: Rejected due to dynamic ABAC requirements
- No caching: Rejected due to performance requirements

**Implementation Considerations**:
- Attribute provider plugins for extensibility
- Policy versioning for auditing "why was access granted"
- Offline policy evaluation for disconnected scenarios (mobile)

---

## 3. Multi-Tenancy

### Decision: Logical Isolation with Optional Physical Segregation

**Rationale**:
- Logical isolation (tenant_id in all queries) is sufficient for 90% of customers
- Physical isolation (separate DB instances) for regulated industries (finance, healthcare)
- Data residency: Region-based deployment with tenant-to-region mapping

**Logical Isolation Implementation**:
- **Database**: Every table has `tenant_id` column with index
- **Row-Level Security (RLS)**: PostgreSQL RLS policies enforce tenant_id filtering
- **Application Layer**: Tenant context middleware injects tenant_id into all queries
- **Validation**: Audit all queries to ensure tenant_id present (fail-closed)

**Physical Isolation**:
- **When Required**: Regulatory compliance (GDPR, CCPA), contractual requirements
- **Implementation**: Separate PostgreSQL database per tenant, connection pooling
- **Migration Path**: Logical → Physical seamless migration without user impact

**Tenant Context Propagation**:
- **HTTP Headers**: `X-Tenant-ID` header in all API requests
- **Session Storage**: Tenant ID embedded in JWT, validated on every request
- **Microservices**: Tenant ID propagated via headers in service-to-service calls
- **Audit Logs**: Every log entry includes tenant_id for forensics

**Cross-Tenant Access Prevention**:
- **Application Firewalls**: Reject requests with mismatched tenant_id
- **Database Constraints**: Foreign keys include tenant_id to prevent joins across tenants
- **Testing**: Automated tests verify tenant isolation (attempt cross-tenant access, expect 403)

**Data Residency Regions** (supported at launch):
1. **US (us-east-1)**: North America customers
2. **EU (eu-west-1)**: European customers (GDPR compliance)
3. **APAC (ap-south-1)**: Asia-Pacific customers

**Implementation Considerations**:
- Tenant migration: Support tenant data export/import for region changes
- MSP hierarchy: MSP as "super-tenant" with delegated access to client tenants
- Tenant provisioning: Automated tenant creation with config templates

---

## 4. External Integrations

### Decision: Event-Driven Integration with SCIM Push + LDAP Pull

**Rationale**:
- SCIM 2.0: Real-time provisioning for modern HR systems (Workday, BambooHR)
- LDAP/AD: Batch sync for traditional enterprise directories
- Webhooks: Outbound notifications for external systems

**SCIM 2.0 Implementation** (Push Model):
- **Supported Operations**: Create User, Update User, Deactivate User, Group Membership
- **Event Processing**: <30 seconds end-to-end (receive event → user provisioned)
- **Idempotency**: Event ID deduplication to handle retries
- **Failure Handling**: Dead letter queue for failed events, retry with exponential backoff
- **Security**: OAuth 2.0 Bearer token authentication, IP whitelisting

**LDAP/AD Sync Implementation** (Pull Model):
- **Sync Modes**:
  - Full sync: Initial import, disaster recovery (runs nightly)
  - Delta sync: Incremental changes only (runs every 15 minutes)
- **Performance**: Delta sync for 100k users in <15 minutes
- **Attribute Mapping**: Configurable mapping from LDAP attributes to OneOps user fields
- **Group Sync**: LDAP group membership → OneOps groups
- **Security**: LDAPS (LDAP over TLS), certificate validation, encrypted credential storage

**LDAP Sync Strategy**:
- **Change Detection**: uSNChanged (AD) or modifyTimestamp (OpenLDAP) for delta detection
- **Conflict Resolution**: LDAP as source of truth, manual edits flagged for review
- **Deactivation**: Users deleted from LDAP are deactivated (not deleted) in OneOps

**Webhook Implementation** (Outbound):
- **Events**: User created/deactivated, Permission granted/revoked, High-risk activity, Access certification complete
- **Payload**: JSON schema with event metadata, resource details, timestamp
- **Security**: HMAC-SHA256 signature in `X-Hub-Signature-256` header
- **Reliability**: Retry up to 3 times with exponential backoff (1s, 2s, 4s delays)
- **Failure Handling**: After 3 failures, event sent to admin notification queue

**Alternatives Considered**:
- SAML provisioning: Rejected in favor of SCIM (better standard support)
- REST polling for SCIM: Rejected in favor of push (real-time requirement)
- LDAP push notifications: Rejected (not supported by most LDAP servers)

**Implementation Considerations**:
- SCIM API versioning for backward compatibility
- LDAP connection pooling for performance
- Webhook delivery monitoring and retry dashboard

---

## 5. Audit & Compliance

### Decision: Append-Only Audit Logs with Cryptographic Signing

**Rationale**:
- Immutability required for compliance (SOC2, ISO 27001, GDPR)
- Cryptographic signatures prevent tampering
- Structured logs enable automated compliance reporting

**Audit Log Architecture**:
- **Storage**: Dedicated audit log database (PostgreSQL with append-only tables)
- **Immutability**: No UPDATE or DELETE operations allowed (enforced by DB triggers)
- **Signing**: Each log entry signed with HMAC using service private key
- **Verification**: Signature verification on read to detect tampering

**Log Entry Schema**:
```json
{
  "log_id": "uuid",
  "timestamp": "ISO-8601 with timezone",
  "tenant_id": "string",
  "actor": {
    "user_id": "string",
    "ip_address": "string",
    "user_agent": "string",
    "session_id": "string"
  },
  "action": "string (e.g., user.create, permission.grant)",
  "resource": {
    "type": "string (e.g., user, role, policy)",
    "id": "string",
    "snapshot": "object (before/after state)"
  },
  "result": "success | failure",
  "error": "string (if failed)",
  "justification": "string (why action taken)",
  "signature": "HMAC-SHA256"
}
```

**Retention Policies**:
- **Default**: 1 year retention for all audit logs
- **Configurable**: 1-7 years per tenant based on compliance requirements
- **Archival**: After retention period, logs moved to cold storage (S3 Glacier)
- **Deletion**: GDPR "right to erasure" handled by pseudonymization (replace PII with hashes)

**Compliance Reporting**:
- **SOC 2**: Access control changes, privileged user activity, failed login attempts
- **ISO 27001**: Security event logs, access reviews, incident response logs
- **GDPR**: Data access logs, consent logs, data deletion logs
- **CCPA**: Data sale logs (N/A for IAM), data access requests

**Report Generation**:
- **Format**: PDF (human-readable), JSON (machine-readable), CSV (Excel import)
- **Performance**: "Who has access to what" report for 10k users in <5 minutes
- **Scheduling**: Automated monthly/quarterly reports delivered via email

**Alternatives Considered**:
- Blockchain for immutability: Rejected due to complexity and performance overhead
- Write-once storage (WORM): Considered for future enhancement
- External SIEM integration: Supported via syslog/webhook, not primary storage

**Implementation Considerations**:
- Audit log partitioning by month for query performance
- Audit log search with ElasticSearch for fast querying
- Separate audit database credentials (read-only for most services)

---

## 6. AI Governance

### Decision: Explainable AI with Human-in-the-Loop for High-Impact Decisions

**Rationale**:
- AI recommendations must be transparent to build trust
- High-impact decisions (revoke admin, deactivate user) require human approval
- Model versioning enables auditability of AI decisions
- Feedback loops improve accuracy over time

**AI Recommendation Engine**:
- **Use Cases**:
  1. Permission recommendations (suggest access profile for new user)
  2. Anomaly detection (unusual login location, privilege escalation)
  3. Access certification (pre-flag likely revocations)
  4. Dormant account detection (flag accounts inactive >90 days)

**Explainability (XAI) Implementation**:
- **Technique**: SHAP (SHapley Additive exPlanations) for model interpretability
- **Output**: "Why this recommendation?" with top contributing factors
  - Example: "Recommended 'Developer' profile because user is in Engineering dept (weight: 0.45), reports to Dev Manager (weight: 0.30), similar to 8 other developers (weight: 0.25)"
- **Confidence Score**: 0-100% confidence displayed with every recommendation
- **Alternative Suggestions**: Show top 3 recommendations with reasoning

**Human-in-the-Loop (HITL) Thresholds**:
- **Auto-approve** (<60% confidence): Require human review
- **Suggest-only** (60-85% confidence): Show recommendation, human decides
- **Auto-suggest with override** (>85% confidence): Auto-apply after 24h unless human rejects

**High-Impact Actions Requiring HITL** (always require human approval):
1. Revoke admin/privileged access
2. Deactivate user accounts
3. Grant access to financial/sensitive modules
4. Bulk permission changes affecting >10 users
5. Cross-tenant access requests (MSP scenario)

**Model Versioning & Auditability**:
- **Model Registry**: Track model version, training data, accuracy metrics
- **Audit Trail**: Log model version used for each recommendation
- **A/B Testing**: Test new models on 10% of tenants before full rollout
- **Rollback**: Ability to revert to previous model version if accuracy degrades

**Feedback Loop**:
- **Explicit Feedback**: Admin clicks "Accept" or "Reject" on recommendation
- **Implicit Feedback**: Track if recommended permission is later revoked (false positive)
- **Model Retraining**: Quarterly retraining with feedback data
- **Accuracy Tracking**: Monitor acceptance rate, false positive rate, false negative rate

**Criteria for "Low-Risk" Auto-Approval** (AI access certification):
- User has same permissions for >6 months (no recent changes)
- No security incidents associated with user
- User is active (login in last 30 days)
- Permissions match peer group (no outliers)
- Confidence score >90%

**Alternatives Considered**:
- Fully automated AI decisions: Rejected due to trust concerns
- No AI (manual only): Rejected due to efficiency goals
- External AI service (AWS SageMaker, Azure ML): Considered for future

**Implementation Considerations**:
- Model training on anonymized, aggregated data (not customer-specific PII)
- Model explainability library: SHAP or LIME
- HITL notification queue for pending approvals
- AI recommendation opt-out per tenant (for conservative customers)

---

## 7. Performance & Scale

### Decision: Distributed Caching + Event-Driven Architecture + Horizontal Scaling

**Rationale**:
- <50ms P99 authorization requires aggressive caching
- Event-driven architecture enables asynchronous processing
- Horizontal scaling handles 250k users per tenant

**Caching Strategy**:
- **L1 Cache (Application)**: In-memory cache per service instance (Caffeine, 5min TTL)
- **L2 Cache (Distributed)**: Redis cluster (15min TTL, LRU eviction)
- **Cache Warming**: Pre-load common queries on service startup
- **Cache Invalidation**: Pub/sub pattern (Redis channels) for real-time invalidation

**Database Indexing Strategy**:
- **Composite Indexes**:
  - `(tenant_id, user_id)` for user lookups
  - `(tenant_id, resource_id, action)` for permission checks
  - `(tenant_id, created_at)` for audit log queries
- **Partial Indexes**: `WHERE status = 'active'` for active users only
- **Covering Indexes**: Include frequently accessed columns to avoid table lookups

**Horizontal Scaling**:
- **Stateless Services**: All IAM services stateless (session in Redis, not in-memory)
- **Load Balancing**: Round-robin with health checks
- **Auto-Scaling**: CPU >70% → add instance, CPU <30% → remove instance
- **Connection Pooling**: PgBouncer for PostgreSQL connections (max 100 connections per instance)

**Event-Driven Architecture**:
- **Message Broker**: NATS JetStream for internal events
- **Event Types**:
  - `iam.user.created`, `iam.user.deactivated`
  - `iam.permission.granted`, `iam.permission.revoked`
  - `iam.policy.updated`
- **Event Consumers**: Audit logger, notification service, webhook dispatcher
- **At-Least-Once Delivery**: Idempotent event handlers to handle duplicates

**Performance Targets**:
- **Authorization**: <50ms P99 (cached), <200ms P99 (uncached)
- **Admin UI**: <3s P95 page load (10k users, 50k policies)
- **SCIM Events**: <30s end-to-end processing
- **LDAP Delta Sync**: <15min for 100k users
- **Audit Queries**: <5min for "who has access" report

**Alternatives Considered**:
- In-memory DB (Redis) for primary storage: Rejected due to persistence requirements
- NoSQL (MongoDB): Rejected in favor of PostgreSQL (ACID guarantees for IAM)
- GraphQL API: Deferred to future (REST sufficient for v1)

**Implementation Considerations**:
- Load testing with realistic tenant sizes (1k, 10k, 100k, 250k users)
- Performance monitoring with Prometheus + Grafana
- Circuit breakers for external dependencies (LDAP, SCIM endpoints)
- Rate limiting per tenant to prevent noisy neighbor

---

## 8. Additional Technical Decisions

### Database Choice: PostgreSQL

**Rationale**:
- ACID transactions required for permission changes (consistency critical)
- Row-level security (RLS) for multi-tenancy
- JSONB for flexible attribute storage
- Mature ecosystem, excellent tooling

**Schema Design**:
- **Normalization**: 3NF for core entities (users, roles, policies)
- **Denormalization**: Audit logs (optimized for write-once, read-many)
- **JSONB Columns**: Custom user attributes, scope rule definitions

### API Design: RESTful with OpenAPI 3.0

**Rationale**:
- REST is industry standard, well-understood
- OpenAPI spec enables auto-generated client SDKs
- HTTP status codes map naturally to IAM operations (403 Forbidden, 404 Not Found)

**API Versioning**:
- URL versioning: `/api/v1/users`, `/api/v2/users`
- Deprecation policy: Minimum 6 months notice before breaking changes

### Testing Strategy

**Test Pyramid**:
1. **Unit Tests**: 80% coverage for business logic
2. **Integration Tests**: API contracts, database interactions, external integrations
3. **Contract Tests**: OpenAPI schema validation for all endpoints
4. **E2E Tests**: Critical user journeys (login, create user, assign role)
5. **Performance Tests**: Load testing for authorization, admin UI, SCIM, LDAP sync

**Test-Driven Development (TDD)**:
- Write contract tests before implementation (fail initially)
- Write integration tests for each use case
- Implement features to make tests pass

---

## Clarifications Resolved

The research above resolves these [NEEDS CLARIFICATION] items from the spec:

| Clarification Item | Resolution |
|--------------------|------------|
| Default reassignment policy for deactivated user's records | Records reassigned to user's manager (from LDAP/SCIM attribute), fallback to designated queue for manual reassignment |
| Specific PII fields and retention duration | PII fields: email, phone, IP addresses. Retention: 1-7 years configurable. Pseudonymization (hash replacement) after retention period for GDPR compliance |
| Complete list of default system roles | Super Admin, Tenant Admin, User Admin, Read-Only User, Auditor (5 default roles) |
| Required environment attributes for ABAC | time_of_day, day_of_week, IP_range, geolocation (city/country), device_type |
| When physical tenant isolation is required | Regulated industries (finance, healthcare), contractual requirements, data residency mandates |
| Specific regions supported for data residency | US (us-east-1), EU (eu-west-1), APAC (ap-south-1) at launch |
| Priority order for passwordless methods | SSO > WebAuthn/FIDO2 > TOTP > Magic Links |
| Default session timeout and concurrent session limits | Session timeout: 8 hours (configurable 15min-24h). Concurrent sessions: 5 per user (configurable 1-10) |
| Complete list of high-impact actions requiring HITL | Revoke admin access, deactivate accounts, grant financial/sensitive access, bulk changes >10 users, cross-tenant access |
| Criteria for "low-risk" AI auto-approval | Same permissions >6 months, no incidents, active (login <30 days), matches peers, confidence >90% |
| Specific compliance report formats | PDF (human-readable), JSON (machine-readable), CSV (Excel import) |
| Account dormancy threshold | 90 days of inactivity (no login) triggers dormant account review |
| Timeline for OPA integration | Phase 2 (6-12 months post-launch), abstracted `isAuthorized()` API ready for future integration |
| Additional language support | English at launch, Spanish + French in roadmap (6 months post-launch) |

---

## Next Steps

With technical decisions documented, proceed to **Phase 1: Design & Contracts** to create:
1. Data model specification
2. API contracts (OpenAPI specs)
3. Integration test scenarios
4. Quickstart guide
