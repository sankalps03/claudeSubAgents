# Constitution: OneOps User & Access Management

This constitution defines the **core principles and governing rules** of the OneOps User & Access Management (IAM) module.  
It is the foundational law that ensures security, compliance, consistency, and trust across the OneOps platform.

---

## 1. Foundational Principles

1. **Least Privilege by Default**
    - All access is denied unless explicitly granted by a governed policy.
    - Temporary, just-in-time access is preferred over standing privileges.

2. **Policy-Driven Architecture**
    - Access is controlled through unified Role-Based (RBAC) and Attribute-Based (ABAC) policies.
    - Policies must be human-readable, auditable, and enforceable in real-time.

3. **Fail-Safe Security**
    - System must always fail closed (deny access) in cases of misconfiguration or errors.
    - Explicit deny overrides grant in all conflicts.

4. **Zero Trust Alignment**
    - No implicit trust; all users and services must be authenticated and authorized.
    - Internal service-to-service communication follows the same rules as user access.

5. **Separation of Concerns**
    - User identities, permissions, workflows, and AI recommendations must be modular and independently governed.

6. **AI with Accountability**
    - AI may recommend access but cannot grant it automatically.
    - All AI suggestions must be explainable, human-approved, and logged.

---

## 2. Core Rules of Access

1. **Evaluation Formula**
    - Access is granted only if:  
      `(User is assigned Policy) AND (Policy Role permits Action) AND (Resource attributes match Policy Scope)`.

2. **Precedence of Assignment**
    - Direct user assignment > Group assignment.
    - Deny > Grant.

3. **Auditability**
    - Every privileged action (grant, revoke, modify) must include a justification string.
    - All audit logs are immutable, cryptographically signed, and retained ≥ 1 year.

4. **Temporary Access Governance**
    - Access grants must support TTL (time-to-live).
    - Expired access must be revoked automatically.

5. **User Lifecycle Enforcement**
    - On deactivation:
        - Sessions terminated immediately.
        - Tokens/API keys revoked.
        - Records reassigned per policy.
        - PII anonymized if required.

---

## 3. Governance & Compliance Rules

1. **SLA for Visibility**
    - "Who has access to what" reports must be retrievable in <5 minutes.

2. **Certification**
    - Access Certification campaigns must be supported and measurable (e.g., 80% faster vs manual methods).

3. **Compliance Alignment**
    - Controls must support SOC 2, ISO 27001, GDPR, HIPAA, and CCPA obligations.

4. **Data Segregation**
    - Tenant data must always be isolated by tenant_id.
    - Option for physical separation must exist for high-security customers.

---

## 4. Operational Principles

1. **Performance Standards**
    - Authorization check latency: <50ms P99.
    - Admin UI load time: <3s P95 at scale.
    - SCIM events processed within 30s.

2. **Scalability**
    - Support: 250k users, 1M groups, 50k policies, 10M resources per tenant.
    - Services must scale horizontally.

3. **Resilience & Availability**
    - IAM uptime ≥ 99.99%.
    - Disaster Recovery: RTO <4h, RPO <1h.

4. **Extensibility**
    - All modules must consume IAM as a service; no local permission logic.
    - Policy evaluation engine must be swappable (future OPA compatibility).

---

## 5. User Experience Principles

1. **Progressive Disclosure**
    - Abstract complexity by default, expose detail only when needed.

2. **Safety by Design**
    - High-impact actions require explicit confirmation with clear impact warnings.

3. **Clarity & Consistency**
    - Terms (Role, Scope, Policy, Access Profile) must be consistent across UI, API, and documentation.

4. **Tenant Awareness**
    - MSP and multi-tenant contexts must always be clearly visible in the UI.

---

## 6. AI Governance Principles

1. **Explainability (XAI)**
    - Every AI suggestion must include a human-readable justification.

2. **Human-in-the-Loop (HITL)**
    - No AI-driven change is final without explicit admin approval.

3. **Feedback Loops**
    - Admin accept/reject actions are fed back into model training.

4. **Privacy & Bias Mitigation**
    - AI models must use anonymized data.
    - Training must be tenant-isolated.
    - Models must undergo periodic bias audits.

---

## 7. Risk Management Rules

1. **Performance Risks**
    - Must be mitigated via caching, indexing, and load testing at 2× target scale.

2. **Complexity Risks**
    - Minimized by UX abstractions (Access Profiles) and simulation tools (Scope Simulator, Access Inspector).

3. **AI Trust Risks**
    - Minimized by conservative rollout, confidence scoring, and strict explainability.

---

## 8. Immutable Principles

- Deny by default.
- Fail closed, never fail open.
- All access changes are auditable and justifiable.
- Users and services must always operate under least privilege.
- IAM service is the **single source of truth** for all authorization decisions across OneOps.

---
