# OneOps IAM - Quickstart Guide

## Purpose

This quickstart guide provides step-by-step scenarios to validate the OneOps User & Access Management module implementation. Each scenario exercises core functionality and can be used for:
- Manual integration testing
- Automated E2E testing
- Demo/training purposes
- Implementation validation

## Prerequisites

- IAM service running and accessible
- Test tenant created (`tenant_id: test-tenant-001`)
- Platform Admin credentials (or API key)
- API client (curl, Postman, or automated test suite)

---

## Scenario 1: Platform Admin Onboards New User

**Goal**: Validate user lifecycle management (FR-1.x)

**User Story**: As a Platform Administrator, I need to create a new user account with appropriate access so that they can start using the system.

### Steps

#### 1.1 Create User

```bash
POST /v1/users
Authorization: Bearer {admin_token}
Content-Type: application/json

{
  "tenant_id": "test-tenant-001",
  "email": "jane.doe@example.com",
  "display_name": "Jane Doe",
  "auth_method": "passwordless",
  "user_type": "human",
  "profile_attributes": {
    "department": "Engineering",
    "job_title": "Senior Engineer",
    "location": "us-east"
  }
}
```

**Expected**:
- Status: `201 Created`
- Response includes `user_id`
- Audit log created with action `user.create`

#### 1.2 Assign Role to User

```bash
POST /v1/roles/{incident_responder_role_id}/users
Authorization: Bearer {admin_token}
Content-Type: application/json

{
  "user_ids": ["{jane_user_id}"]
}
```

**Expected**:
- Status: `200 OK`
- Response: `{"successful": 1, "failed": 0}`
- Audit log created with action `role.assign`

#### 1.3 Verify User Can Authenticate

```bash
POST /v1/auth/passwordless/magic-link
Content-Type: application/json

{
  "email": "jane.doe@example.com",
  "tenant_id": "test-tenant-001"
}
```

**Expected**:
- Status: `202 Accepted`
- Magic link sent to email
- Link contains valid token

#### 1.4 Complete Authentication Flow

```bash
POST /v1/auth/passwordless/magic-link/verify
Content-Type: application/json

{
  "token": "{token_from_email}"
}
```

**Expected**:
- Status: `200 OK`
- Response includes `access_token`, `refresh_token`, `user` object
- Session created with 8-hour expiry

#### 1.5 Verify Effective Permissions

```bash
GET /v1/permissions/effective?user_id={jane_user_id}&tenant_id=test-tenant-001
Authorization: Bearer {jane_token}
```

**Expected**:
- Status: `200 OK`
- Response includes role `incident_responder` with associated permissions

---

## Scenario 2: Hybrid RBAC + ABAC Authorization Check

**Goal**: Validate authorization engine (FR-3.x, FR-4.x)

**User Story**: As the system, I need to enforce access control combining role-based and attribute-based rules so that users only access resources within their scope.

### Steps

#### 2.1 Create Scope for Department-Based Access

```bash
POST /v1/scopes
Authorization: Bearer {admin_token}
Content-Type: application/json

{
  "tenant_id": "test-tenant-001",
  "name": "My Department Incidents",
  "scope_type": "standard",
  "rules": {
    "operator": "AND",
    "conditions": [
      {
        "attribute_type": "resource",
        "attribute_name": "department",
        "operator": "equals",
        "value": "{{user.department}}"
      },
      {
        "attribute_type": "resource",
        "attribute_name": "status",
        "operator": "not_equals",
        "value": "closed"
      }
    ]
  }
}
```

**Expected**:
- Status: `201 Created`
- Response includes `scope_id`

#### 2.2 Test Scope with Simulator

```bash
POST /v1/scopes/{scope_id}/simulate
Authorization: Bearer {admin_token}
Content-Type: application/json

{
  "user_attributes": {
    "department": "Engineering"
  },
  "resource_samples": [
    {
      "department": "Engineering",
      "status": "open"
    },
    {
      "department": "Sales",
      "status": "open"
    },
    {
      "department": "Engineering",
      "status": "closed"
    }
  ]
}
```

**Expected**:
- Status: `200 OK`
- Results: `[matched: true, matched: false, matched: false]`

#### 2.3 Authorize User to Update Matching Resource

```bash
POST /v1/authorize
Authorization: Bearer {jane_token}
Content-Type: application/json

{
  "user_id": "{jane_user_id}",
  "tenant_id": "test-tenant-001",
  "resource_type": "incident",
  "resource_id": "inc-12345",
  "action": "update",
  "resource_attributes": {
    "owner": "user123",
    "status": "open",
    "department": "Engineering"
  }
}
```

**Expected**:
- Status: `200 OK`
- Response: `{"allowed": true, "decision_time_ms": <12.5}`
- P99 latency < 50ms

#### 2.4 Authorize User to Update Non-Matching Resource (Different Department)

```bash
POST /v1/authorize
Authorization: Bearer {jane_token}
Content-Type: application/json

{
  "user_id": "{jane_user_id}",
  "tenant_id": "test-tenant-001",
  "resource_type": "incident",
  "resource_id": "inc-67890",
  "action": "update",
  "resource_attributes": {
    "owner": "user456",
    "status": "open",
    "department": "Sales"
  }
}
```

**Expected**:
- Status: `200 OK`
- Response: `{"allowed": false, "denied_by": "scope:my_department_incidents"}`
- Audit log created with action `access.denied`

---

## Scenario 3: SSO Integration with JIT Provisioning

**Goal**: Validate SSO authentication and Just-In-Time user provisioning (FR-6.x)

**User Story**: As a user from an enterprise with SSO, I need to authenticate via my organization's IdP and have my account auto-created on first login.

### Steps

#### 3.1 Configure SAML SSO

```bash
POST /v1/integrations/sso
Authorization: Bearer {admin_token}
Content-Type: application/json

{
  "tenant_id": "test-tenant-001",
  "protocol": "saml",
  "name": "Okta SSO",
  "jit_provisioning": true,
  "saml_config": {
    "entity_id": "https://okta.example.com/sso/saml",
    "sso_url": "https://okta.example.com/app/oneops/sso/saml",
    "x509_certificate": "{certificate_content}",
    "sign_authn_request": true
  },
  "attribute_mapping": {
    "email": "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/emailaddress",
    "display_name": "http://schemas.xmlsoap.org/ws/2005/05/identity/claims/name",
    "department": "department"
  }
}
```

**Expected**:
- Status: `201 Created`
- Response includes `config_id`

#### 3.2 Initiate SAML Login

```bash
POST /v1/auth/sso/saml/login
Content-Type: application/json

{
  "tenant_id": "test-tenant-001"
}
```

**Expected**:
- Status: `200 OK`
- Response includes `sso_url` and `saml_request`

#### 3.3 Complete SAML Callback (JIT Provisioning)

```bash
POST /v1/auth/sso/saml/callback
Content-Type: application/json

{
  "saml_response": "{base64_encoded_saml_response}"
}
```

**Expected**:
- Status: `200 OK`
- Response includes `access_token` and `user` object
- New user auto-created if first login
- Attributes mapped from SAML assertion
- Audit log created with actions `user.create` and `authentication.success`

#### 3.4 Verify JIT User Creation

```bash
GET /v1/users?tenant_id=test-tenant-001&email=sso.user@example.com
Authorization: Bearer {admin_token}
```

**Expected**:
- Status: `200 OK`
- User exists with `auth_method: "sso"` and `external_id` populated

---

## Scenario 4: Bulk Operations with Dry-Run

**Goal**: Validate bulk user operations (FR-1.4)

**User Story**: As a Platform Administrator, I need to onboard 100 contractors with a dry-run validation to ensure correctness before execution.

### Steps

#### 4.1 Bulk Create with Dry-Run

```bash
POST /v1/users/bulk
Authorization: Bearer {admin_token}
Content-Type: application/json

{
  "operation": "create",
  "dry_run": true,
  "users": [
    {
      "tenant_id": "test-tenant-001",
      "email": "contractor1@example.com",
      "display_name": "Contractor One",
      "auth_method": "passwordless"
    },
    {
      "tenant_id": "test-tenant-001",
      "email": "contractor2@example.com",
      "display_name": "Contractor Two",
      "auth_method": "passwordless"
    }
    // ... 98 more
  ]
}
```

**Expected**:
- Status: `200 OK`
- Response: `{"total": 100, "successful": 100, "failed": 0, "dry_run": true}`
- No users actually created
- Validation errors reported if any (e.g., duplicate email)

#### 4.2 Execute Actual Bulk Create

```bash
POST /v1/users/bulk
Authorization: Bearer {admin_token}
Content-Type: application/json

{
  "operation": "create",
  "dry_run": false,
  "users": [ /* same payload */ ]
}
```

**Expected**:
- Status: `200 OK`
- Response: `{"total": 100, "successful": 100, "failed": 0, "dry_run": false}`
- All 100 users created
- Audit logs created for each user

---

## Scenario 5: Audit & Compliance Reporting

**Goal**: Validate audit trail and compliance queries (FR-8.x)

**User Story**: As a Platform Administrator, I need to answer "Who has access to what?" for compliance audits.

### Steps

#### 5.1 Query Audit Logs for Specific User

```bash
GET /v1/audit/logs?tenant_id=test-tenant-001&actor_user_id={jane_user_id}&start_time=2025-10-01T00:00:00Z
Authorization: Bearer {admin_token}
```

**Expected**:
- Status: `200 OK`
- Response includes chronological list of actions performed by Jane
- Each entry has `signature` for tamper detection

#### 5.2 Verify Audit Log Integrity

```bash
POST /v1/audit/logs/{log_id}/verify
Authorization: Bearer {admin_token}
```

**Expected**:
- Status: `200 OK`
- Response: `{"verified": true, "signature_algorithm": "HMAC-SHA256"}`

#### 5.3 Get User Access History

```bash
GET /v1/audit/events/user-access?user_id={jane_user_id}&tenant_id=test-tenant-001
Authorization: Bearer {admin_token}
```

**Expected**:
- Status: `200 OK`
- Timeline of all role assignments, permission changes for Jane

#### 5.4 Answer "Who Has Access?" Question

```bash
POST /v1/compliance/who-has-access
Authorization: Bearer {admin_token}
Content-Type: application/json

{
  "tenant_id": "test-tenant-001",
  "resource_type": "financial_report",
  "resource_id": "report-q4-2025",
  "action": "read",
  "resource_attributes": {
    "department": "Finance",
    "confidentiality": "high"
  }
}
```

**Expected**:
- Status: `200 OK`
- List of all users with access to financial report
- Each user shows `access_path` (how they got access)
- Report generated in < 5 minutes (per success criteria)

#### 5.5 Generate Access Summary Report

```bash
POST /v1/compliance/reports
Authorization: Bearer {admin_token}
Content-Type: application/json

{
  "tenant_id": "test-tenant-001",
  "report_type": "access_summary",
  "parameters": {
    "start_date": "2025-01-01",
    "end_date": "2025-12-31"
  }
}
```

**Expected**:
- Status: `202 Accepted`
- Response includes `report_id`
- Async report generation initiated

#### 5.6 Download Report

```bash
GET /v1/compliance/reports/{report_id}?format=pdf
Authorization: Bearer {admin_token}
```

**Expected**:
- Status: `200 OK` (after completion)
- PDF download with access summary

---

## Scenario 6: Multi-Tenancy Isolation

**Goal**: Validate tenant isolation (FR-5.x)

**User Story**: As an MSP operator managing multiple tenants, I need to ensure users in Tenant A cannot access any resources in Tenant B.

### Steps

#### 6.1 Create User in Tenant A

```bash
POST /v1/users
Authorization: Bearer {admin_token}
Content-Type: application/json

{
  "tenant_id": "tenant-a",
  "email": "user.a@example.com",
  "display_name": "User A",
  "auth_method": "passwordless"
}
```

**Expected**:
- Status: `201 Created`
- User belongs to `tenant-a`

#### 6.2 Create User in Tenant B

```bash
POST /v1/users
Authorization: Bearer {admin_token}
Content-Type: application/json

{
  "tenant_id": "tenant-b",
  "email": "user.b@example.com",
  "display_name": "User B",
  "auth_method": "passwordless"
}
```

**Expected**:
- Status: `201 Created`
- User belongs to `tenant-b`

#### 6.3 User A Attempts Cross-Tenant Authorization

```bash
POST /v1/authorize
Authorization: Bearer {user_a_token}
Content-Type: application/json

{
  "user_id": "{user_a_id}",
  "tenant_id": "tenant-b",
  "resource_type": "incident",
  "resource_id": "inc-tenant-b-123",
  "action": "read"
}
```

**Expected**:
- Status: `200 OK`
- Response: `{"allowed": false, "denied_by": "tenant_isolation"}`
- Cross-tenant access blocked at all layers

#### 6.4 User A Attempts Cross-Tenant User Listing

```bash
GET /v1/users?tenant_id=tenant-b
Authorization: Bearer {user_a_token}
```

**Expected**:
- Status: `403 Forbidden`
- Error: `{"error_code": "TENANT_MISMATCH", "message": "Cannot access resources from different tenant"}`

---

## Scenario 7: Session Management

**Goal**: Validate session management (FR-6.6)

**User Story**: As a user, I need to manage my active sessions across devices and revoke suspicious sessions.

### Steps

#### 7.1 Authenticate from Multiple Devices

```bash
# Device 1: Desktop
POST /v1/auth/passwordless/magic-link/verify
Content-Type: application/json
{"token": "{token_1}"}

# Device 2: Mobile
POST /v1/auth/passwordless/magic-link/verify
Content-Type: application/json
{"token": "{token_2}"}

# Device 3: Tablet
POST /v1/auth/passwordless/magic-link/verify
Content-Type: application/json
{"token": "{token_3}"}
```

**Expected**:
- 3 separate sessions created
- Each session has unique `session_id`

#### 7.2 List Active Sessions

```bash
GET /v1/auth/sessions
Authorization: Bearer {user_token}
```

**Expected**:
- Status: `200 OK`
- Response includes 3 sessions with device info, IP, location

#### 7.3 Revoke Specific Session

```bash
DELETE /v1/auth/sessions/{suspicious_session_id}
Authorization: Bearer {user_token}
```

**Expected**:
- Status: `204 No Content`
- Session terminated
- Audit log created with action `session.revoke`

#### 7.4 Revoke All Sessions (Force Logout)

```bash
POST /v1/auth/sessions/revoke-all
Authorization: Bearer {user_token}
```

**Expected**:
- Status: `204 No Content`
- All sessions terminated (including current)
- User must re-authenticate

---

## Scenario 8: LDAP Sync with Dry-Run

**Goal**: Validate LDAP integration (FR-6.4)

**User Story**: As a Platform Administrator, I need to sync 10,000 users from Active Directory with a dry-run to preview changes.

### Steps

#### 8.1 Configure LDAP Integration

```bash
POST /v1/integrations/ldap
Authorization: Bearer {admin_token}
Content-Type: application/json

{
  "tenant_id": "test-tenant-001",
  "name": "Corporate AD",
  "ldap_url": "ldaps://ldap.example.com:636",
  "bind_dn": "CN=ServiceAccount,OU=ServiceAccounts,DC=example,DC=com",
  "bind_password": "{secure_password}",
  "base_dn": "OU=Users,DC=example,DC=com",
  "user_filter": "(&(objectClass=user)(!(userAccountControl:1.2.840.113556.1.4.803:=2)))",
  "sync_schedule": "0 2 * * *",
  "sync_groups": true,
  "attribute_mapping": {
    "email": "mail",
    "display_name": "displayName",
    "department": "department"
  }
}
```

**Expected**:
- Status: `201 Created`
- Response includes `config_id`

#### 8.2 Test LDAP Connection

```bash
POST /v1/integrations/ldap/{config_id}/test
Authorization: Bearer {admin_token}
```

**Expected**:
- Status: `200 OK`
- Response: `{"success": true, "users_found": 10234}`

#### 8.3 Trigger Full Sync with Dry-Run

```bash
POST /v1/integrations/ldap/{config_id}/sync
Authorization: Bearer {admin_token}
Content-Type: application/json

{
  "sync_mode": "full",
  "dry_run": true
}
```

**Expected**:
- Status: `202 Accepted`
- Response includes `sync_job_id`
- Dry-run preview shows: `{"new_users": 10234, "updated_users": 0, "to_deactivate": 0}`

#### 8.4 Execute Actual Full Sync

```bash
POST /v1/integrations/ldap/{config_id}/sync
Authorization: Bearer {admin_token}
Content-Type: application/json

{
  "sync_mode": "full",
  "dry_run": false
}
```

**Expected**:
- Sync completes in < 5 minutes (per success criteria: 10k users synced in <5min)
- All users created with `auth_method: "ldap"`
- Audit log entries created

---

## Performance Validation

### Authorization Latency (P99 < 50ms)

Run 10,000 authorization checks and measure P99 latency:

```bash
# Load test script
for i in {1..10000}; do
  curl -w "@curl-format.txt" -o /dev/null -s \
    -X POST https://api.oneops.example.com/v1/authorize \
    -H "Authorization: Bearer {token}" \
    -d '{ /* authorization request */ }'
done | awk '{sum+=$1; count++; times[count]=$1} END {asort(times); print "P99:", times[int(count*0.99)]}'
```

**Expected**: P99 < 50ms

### User Provisioning Time

Measure time to provision user with access profile:

**Expected**: < 15 minutes (per success criteria)

### Concurrent Session Handling

Simulate 250,000 concurrent users:

**Expected**: System remains stable and responsive

---

## Success Criteria Checklist

- [ ] Users can authenticate via magic link, TOTP, WebAuthn
- [ ] SSO with JIT provisioning works for SAML and OIDC
- [ ] Authorization checks enforce hybrid RBAC + ABAC correctly
- [ ] P99 authorization latency < 50ms
- [ ] Tenant isolation prevents all cross-tenant access
- [ ] Audit logs are immutable and cryptographically signed
- [ ] "Who has access?" query completes in < 5 minutes
- [ ] LDAP sync handles 10k users in < 5 minutes
- [ ] Bulk operations support dry-run validation
- [ ] User provisioning completes in < 15 minutes
- [ ] Session management supports multiple concurrent sessions
- [ ] API keys can be created, rotated, and revoked
- [ ] Compliance reports generate successfully (JSON, PDF)

---

## Troubleshooting

### Authorization Always Denies

**Check**:
1. User has required role assigned
2. Scope rules match resource attributes
3. Review audit log for `access.denied` with `denied_by` reason

### SSO Fails with Invalid SAML Response

**Check**:
1. SAML certificate is correct and not expired
2. Attribute mapping matches IdP's attribute names
3. Clock skew < 5 minutes

### LDAP Sync Fails

**Check**:
1. LDAP URL, bind DN, bind password are correct
2. Firewall allows LDAPS (port 636) traffic
3. User filter syntax is valid for your LDAP server

### P99 Latency Exceeds 50ms

**Check**:
1. Authorization cache is enabled (Redis)
2. Database queries are optimized (indexes on tenant_id, user_id)
3. Connection pooling is configured
4. Scope rules are not overly complex
