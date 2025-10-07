# Data Model: OneOps IAM Module

**Date**: 2025-10-07
**Feature**: OneOps User & Access Management
**Purpose**: Define core entities, relationships, and data constraints

---

## Overview

The IAM data model implements a hybrid RBAC + ABAC system with multi-tenant isolation. All entities include `tenant_id` for logical data segregation.

**Core Principles**:
- Every entity belongs to a tenant (except system-level entities)
- Immutable audit trail for all state changes
- Soft deletes for critical entities (users, roles, policies)
- JSON

B columns for extensible attributes

---

## 1. Identity Entities

### User

**Purpose**: Represents an individual or service account with access to the platform

**Attributes**:
- `user_id` (UUID, PK): Unique identifier
- `tenant_id` (UUID, FK → Tenant, NOT NULL): Tenant ownership
- `email` (String, UNIQUE per tenant): Primary identifier
- `display_name` (String, NOT NULL): Full name
- `status` (Enum: active, inactive, suspended): Account state
- `user_type` (Enum: human, service_account): User classification
- `auth_method` (Enum: sso, passwordless, ldap): Primary authentication method
- `profile_attributes` (JSONB): Extensible profile data
  - `department` (String)
  - `job_title` (String)
  - `location` (String)
  - `manager_id` (UUID)
  - `employee_id` (String)
  - `phone` (String)
  - `custom_attributes` (Object)
- `external_id` (String, NULLABLE): ID from external IdP (SCIM, LDAP)
- `external_source` (Enum: scim, ldap, manual, NULLABLE): Provisioning source
- `last_login_at` (Timestamp with TZ, NULLABLE)
- `created_at` (Timestamp with TZ, NOT NULL)
- `created_by` (UUID, FK → User, NULLABLE)
- `updated_at` (Timestamp with TZ, NOT NULL)
- `deactivated_at` (Timestamp with TZ, NULLABLE)
- `deactivated_by` (UUID, FK → User, NULLABLE)

**Indexes**:
- `(tenant_id, email)` UNIQUE
- `(tenant_id, user_id)`
- `(tenant_id, status)`
- `(tenant_id, external_id)` WHERE external_id IS NOT NULL

**Constraints**:
- Email must be valid format
- At least one auth method configured
- Service accounts cannot have passwordless auth

**Relationships**:
- Belongs to one Tenant
- Assigned to many Groups (via UserGroupMembership)
- Assigned to many Roles (via UserRoleAssignment)
- Assigned to many AccessProfiles (via UserAccessProfile)
- Has many Sessions
- Has many AuditLogEntries (as actor)

**State Transitions**:
```
active → suspended (temporary block)
suspended → active (unblock)
active/suspended → inactive (deactivation)
inactive → active (reactivation, rare)
```

**Validation Rules**:
- Email format: RFC 5322 compliant
- Display name: 1-200 characters
- External ID: unique per (tenant_id, external_source)

---

### Group

**Purpose**: Collection of users for simplified permission assignment

**Attributes**:
- `group_id` (UUID, PK)
- `tenant_id` (UUID, FK → Tenant, NOT NULL)
- `name` (String, UNIQUE per tenant)
- `description` (String, NULLABLE)
- `group_type` (Enum: static, dynamic): Static or rule-based membership
- `membership_rules` (JSONB, NULLABLE): Rules for dynamic groups
  - `conditions` (Array of condition objects)
  - `logical_operator` (Enum: AND, OR)
- `parent_group_id` (UUID, FK → Group, NULLABLE): For nested groups
- `external_id` (String, NULLABLE): ID from LDAP/SCIM
- `created_at` (Timestamp with TZ)
- `updated_at` (Timestamp with TZ)

**Indexes**:
- `(tenant_id, name)` UNIQUE
- `(tenant_id, group_type)`
- `(parent_group_id)` WHERE parent_group_id IS NOT NULL

**Relationships**:
- Belongs to one Tenant
- Contains many Users (via UserGroupMembership)
- Can be parent to child Groups (hierarchy)
- Assigned to many Roles (via GroupRoleAssignment)

**Dynamic Group Rules Example**:
```json
{
  "logical_operator": "AND",
  "conditions": [
    {"attribute": "department", "operator": "equals", "value": "Engineering"},
    {"attribute": "job_title", "operator": "contains", "value": "Developer"}
  ]
}
```

---

### UserGroupMembership

**Purpose**: Many-to-many relationship between Users and Groups

**Attributes**:
- `membership_id` (UUID, PK)
- `tenant_id` (UUID, NOT NULL)
- `user_id` (UUID, FK → User, NOT NULL)
- `group_id` (UUID, FK → Group, NOT NULL)
- `membership_type` (Enum: direct, inherited): Direct assignment or inherited from parent group
- `assigned_at` (Timestamp with TZ)
- `assigned_by` (UUID, FK → User, NULLABLE)

**Indexes**:
- `(tenant_id, user_id, group_id)` UNIQUE
- `(group_id, membership_type)`

**Constraints**:
- User and Group must belong to same tenant

---

## 2. Access Control Entities

### Role

**Purpose**: Named collection of permissions defining what actions can be performed

**Attributes**:
- `role_id` (UUID, PK)
- `tenant_id` (UUID, FK → Tenant, NULLABLE): NULL for system roles
- `name` (String, UNIQUE per tenant)
- `description` (String, NULLABLE)
- `role_type` (Enum: system, custom): System-defined or custom
- `parent_role_id` (UUID, FK → Role, NULLABLE): For role inheritance
- `permissions` (JSONB, NOT NULL): Permission definitions
  - Array of permission objects:
    ```json
    {
      "module": "incident_management",
      "entity": "incident",
      "actions": ["create", "read", "update"],
      "attributes": ["*"] // or specific fields
    }
    ```
- `created_at` (Timestamp with TZ)
- `updated_at` (Timestamp with TZ)

**Indexes**:
- `(tenant_id, name)` UNIQUE
- `(tenant_id, role_type)`
- `(parent_role_id)` WHERE parent_role_id IS NOT NULL

**Relationships**:
- Belongs to one Tenant (or NULL for system roles)
- Inherited from parent Role (optional)
- Assigned to many Users (via UserRoleAssignment)
- Assigned to many Groups (via GroupRoleAssignment)
- Part of many PermissionSets

**System Roles** (tenant_id = NULL):
1. **Super Admin**: Full platform access, all modules
2. **Tenant Admin**: Full tenant access, cannot manage system settings
3. **User Admin**: Manage users, groups, basic roles
4. **Read-Only User**: Read access to all modules
5. **Auditor**: Read access to audit logs and compliance reports

**Validation Rules**:
- System roles cannot be modified or deleted
- Custom roles cannot inherit from roles in different tenants
- At least one permission must be defined

---

### Scope

**Purpose**: Rule-based filter defining which resources permissions apply to

**Attributes**:
- `scope_id` (UUID, PK)
- `tenant_id` (UUID, FK → Tenant, NOT NULL)
- `name` (String, UNIQUE per tenant)
- `description` (String, NULLABLE)
- `scope_rules` (JSONB, NOT NULL): Rule definition
  - Logical expression with AND/OR/NOT operators
  - Attribute conditions (user, resource, environment)
  - Example structure:
    ```json
    {
      "logical_operator": "AND",
      "conditions": [
        {"type": "user_attribute", "attribute": "department", "operator": "equals", "value": "Sales"},
        {"type": "resource_attribute", "attribute": "region", "operator": "in", "value": ["APAC", "EU"]}
      ]
    }
    ```
- `ttl_seconds` (Integer, NULLABLE): Auto-expire after seconds (for temporary scopes)
- `created_at` (Timestamp with TZ)
- `expires_at` (Timestamp with TZ, NULLABLE): Calculated from ttl_seconds

**Indexes**:
- `(tenant_id, name)` UNIQUE
- `(tenant_id, expires_at)` WHERE expires_at IS NOT NULL

**Relationships**:
- Belongs to one Tenant
- Part of many PermissionSets

**Scope Operators**:
- Equality: `equals`, `not_equals`
- Membership: `in`, `not_in`
- Comparison: `greater_than`, `less_than`, `greater_or_equal`, `less_or_equal`
- Pattern: `contains`, `starts_with`, `ends_with`, `matches_regex`

---

### PermissionSet

**Purpose**: Combination of a Role and a Scope (what + where)

**Attributes**:
- `permission_set_id` (UUID, PK)
- `tenant_id` (UUID, FK → Tenant, NOT NULL)
- `name` (String, UNIQUE per tenant)
- `description` (String, NULLABLE)
- `role_id` (UUID, FK → Role, NOT NULL)
- `scope_id` (UUID, FK → Scope, NULLABLE): NULL means "all resources"
- `created_at` (Timestamp with TZ)
- `updated_at` (Timestamp with TZ)

**Indexes**:
- `(tenant_id, name)` UNIQUE
- `(tenant_id, role_id, scope_id)` UNIQUE

**Relationships**:
- Belongs to one Tenant
- Combines one Role with one Scope
- Part of many AccessProfiles
- Directly assigned to Users (via UserPermissionSetAssignment)

**Constraints**:
- Role and Scope must belong to same tenant
- If Scope is NULL, role applies to all resources

---

### AccessProfile

**Purpose**: Collection of PermissionSets representing a job function

**Attributes**:
- `access_profile_id` (UUID, PK)
- `tenant_id` (UUID, FK → Tenant, NOT NULL)
- `name` (String, UNIQUE per tenant)
- `description` (String, NULLABLE)
- `business_purpose` (String): Why this profile exists (e.g., "For L1 Support Analysts")
- `is_template` (Boolean): If true, reusable at MSP level
- `created_at` (Timestamp with TZ)
- `updated_at` (Timestamp with TZ)

**Indexes**:
- `(tenant_id, name)` UNIQUE
- `(is_template)`

**Relationships**:
- Belongs to one Tenant
- Contains many PermissionSets (via AccessProfilePermissionSets)
- Assigned to many Users (via UserAccessProfile)

---

### AccessProfilePermissionSets

**Purpose**: Many-to-many relationship between AccessProfiles and PermissionSets

**Attributes**:
- `mapping_id` (UUID, PK)
- `access_profile_id` (UUID, FK → AccessProfile, NOT NULL)
- `permission_set_id` (UUID, FK → PermissionSet, NOT NULL)
- `added_at` (Timestamp with TZ)

**Indexes**:
- `(access_profile_id, permission_set_id)` UNIQUE

---

### UserRoleAssignment

**Purpose**: Direct role assignment to users

**Attributes**:
- `assignment_id` (UUID, PK)
- `tenant_id` (UUID, NOT NULL)
- `user_id` (UUID, FK → User, NOT NULL)
- `role_id` (UUID, FK → Role, NOT NULL)
- `assigned_at` (Timestamp with TZ)
- `assigned_by` (UUID, FK → User, NULLABLE)
- `expires_at` (Timestamp with TZ, NULLABLE): For temporary assignments
- `justification` (String, NULLABLE): Business reason for assignment

**Indexes**:
- `(tenant_id, user_id, role_id)` UNIQUE
- `(expires_at)` WHERE expires_at IS NOT NULL

**Constraints**:
- User and Role must belong to same tenant

---

### UserAccessProfile

**Purpose**: Access profile assignment to users

**Attributes**:
- `assignment_id` (UUID, PK)
- `tenant_id` (UUID, NOT NULL)
- `user_id` (UUID, FK → User, NOT NULL)
- `access_profile_id` (UUID, FK → AccessProfile, NOT NULL)
- `assigned_at` (Timestamp with TZ)
- `assigned_by` (UUID, FK → User, NULLABLE)

**Indexes**:
- `(tenant_id, user_id, access_profile_id)` UNIQUE

---

## 3. Multi-Tenancy Entities

### Tenant

**Purpose**: Isolated customer instance in multi-tenant architecture

**Attributes**:
- `tenant_id` (UUID, PK)
- `name` (String, UNIQUE)
- `domain` (String, UNIQUE): URL-safe identifier (e.g., "acme-corp")
- `subscription_tier` (Enum: free, professional, enterprise): Feature access level
- `data_residency_region` (Enum: us-east-1, eu-west-1, ap-south-1): Data location
- `config` (JSONB): Tenant-specific configuration
  - `session_timeout_minutes` (Integer, default: 480)
  - `max_concurrent_sessions` (Integer, default: 5)
  - `password_policy` (Object, NULLABLE)
  - `mfa_required` (Boolean, default: false)
  - `audit_retention_years` (Integer, default: 1)
- `status` (Enum: active, suspended, terminated)
- `created_at` (Timestamp with TZ)
- `suspended_at` (Timestamp with TZ, NULLABLE)
- `terminated_at` (Timestamp with TZ, NULLABLE)

**Indexes**:
- `(domain)` UNIQUE
- `(status)`
- `(data_residency_region)`

**Relationships**:
- Has many Users
- Has many Groups
- Has many Roles (custom roles only)
- Has many Scopes
- Has many PermissionSets
- Has many AccessProfiles
- Has many AuditLogEntries

**Validation Rules**:
- Domain: lowercase, alphanumeric + hyphens, 3-63 characters
- Config values must be within allowed ranges

---

## 4. Authentication Entities

### Session

**Purpose**: Active user session tracking

**Attributes**:
- `session_id` (UUID, PK)
- `tenant_id` (UUID, NOT NULL)
- `user_id` (UUID, FK → User, NOT NULL)
- `auth_method` (Enum: sso, passwordless, api_key): How user authenticated
- `session_token_hash` (String, NOT NULL): SHA-256 hash of JWT
- `ip_address` (String, NOT NULL)
- `user_agent` (String)
- `geolocation` (JSONB): City, country, lat/lon (from IP)
- `created_at` (Timestamp with TZ)
- `expires_at` (Timestamp with TZ)
- `last_activity_at` (Timestamp with TZ)
- `terminated_at` (Timestamp with TZ, NULLABLE)
- `termination_reason` (Enum: logout, timeout, admin_revoke, user_deactivated, NULLABLE)

**Indexes**:
- `(session_token_hash)` UNIQUE
- `(tenant_id, user_id, created_at DESC)`
- `(expires_at)` WHERE terminated_at IS NULL

**Relationships**:
- Belongs to one Tenant
- Belongs to one User
- Has many AuditLogEntries

**Cleanup**:
- Expired sessions pruned daily (expires_at < NOW() AND terminated_at IS NULL)

---

### APIKey

**Purpose**: API key for service account authentication

**Attributes**:
- `api_key_id` (UUID, PK)
- `tenant_id` (UUID, NOT NULL)
- `user_id` (UUID, FK → User, NOT NULL): Service account
- `key_name` (String): User-friendly name (e.g., "CI/CD Pipeline Key")
- `key_hash` (String, NOT NULL): SHA-256 hash of actual key
- `key_prefix` (String): First 8 chars for identification (e.g., "opsk_1234...")
- `scopes` (JSONB): Limited API scopes for this key
- `created_at` (Timestamp with TZ)
- `expires_at` (Timestamp with TZ, NULLABLE)
- `last_used_at` (Timestamp with TZ, NULLABLE)
- `revoked_at` (Timestamp with TZ, NULLABLE)
- `revoked_by` (UUID, FK → User, NULLABLE)

**Indexes**:
- `(key_hash)` UNIQUE
- `(tenant_id, user_id)`
- `(expires_at)` WHERE revoked_at IS NULL

**Constraints**:
- User must be a service_account type
- Key expires_at must be <= 1 year from created_at

---

## 5. External Integration Entities

### SSOConfiguration

**Purpose**: SSO provider configuration per tenant

**Attributes**:
- `sso_config_id` (UUID, PK)
- `tenant_id` (UUID, FK → Tenant, NOT NULL)
- `provider_name` (String): User-friendly name (e.g., "Okta Production")
- `protocol` (Enum: saml, oidc)
- `saml_config` (JSONB, NULLABLE): SAML-specific settings
  - `entity_id` (String)
  - `sso_url` (String)
  - `x509_certificate` (String)
  - `name_id_format` (String)
- `oidc_config` (JSONB, NULLABLE): OIDC-specific settings
  - `issuer` (String)
  - `client_id` (String)
  - `client_secret_encrypted` (String)
  - `authorization_endpoint` (String)
  - `token_endpoint` (String)
  - `userinfo_endpoint` (String)
- `attribute_mapping` (JSONB): IdP claims → OneOps user attributes
- `jit_provisioning_enabled` (Boolean, default: true)
- `status` (Enum: active, inactive)
- `created_at` (Timestamp with TZ)
- `updated_at` (Timestamp with TZ)

**Indexes**:
- `(tenant_id, provider_name)` UNIQUE
- `(tenant_id, status)`

**Relationships**:
- Belongs to one Tenant

---

### LDAPConfiguration

**Purpose**: LDAP/AD sync configuration per tenant

**Attributes**:
- `ldap_config_id` (UUID, PK)
- `tenant_id` (UUID, FK → Tenant, NOT NULL)
- `server_url` (String): LDAPS URL (e.g., "ldaps://ad.example.com:636")
- `bind_dn` (String): Service account DN
- `bind_password_encrypted` (String): Encrypted password
- `base_dn` (String): Search base (e.g., "ou=users,dc=example,dc=com")
- `user_filter` (String): LDAP filter for users (e.g., "(&(objectClass=user)(!(userAccountControl:1.2.840.113556.1.4.803:=2)))")
- `group_filter` (String): LDAP filter for groups
- `attribute_mapping` (JSONB): LDAP attributes → OneOps user attributes
- `sync_schedule` (String): Cron expression (e.g., "*/15 * * * *" for every 15 min)
- `last_full_sync_at` (Timestamp with TZ, NULLABLE)
- `last_delta_sync_at` (Timestamp with TZ, NULLABLE)
- `status` (Enum: active, inactive, error)
- `created_at` (Timestamp with TZ)

**Indexes**:
- `(tenant_id)` UNIQUE (one LDAP config per tenant)

**Relationships**:
- Belongs to one Tenant
- Has many LDAPSyncLogs

---

### SCIMConfiguration

**Purpose**: SCIM provisioning configuration per tenant

**Attributes**:
- `scim_config_id` (UUID, PK)
- `tenant_id` (UUID, FK → Tenant, NOT NULL)
- `endpoint_url` (String): SCIM endpoint provided by OneOps
- `bearer_token_hash` (String): SHA-256 hash of SCIM bearer token
- `allowed_ip_ranges` (JSONB): Array of CIDR blocks for IP whitelisting
- `status` (Enum: active, inactive)
- `created_at` (Timestamp with TZ)
- `last_event_at` (Timestamp with TZ, NULLABLE)

**Indexes**:
- `(tenant_id)` UNIQUE

**Relationships**:
- Belongs to one Tenant

---

### WebhookConfiguration

**Purpose**: Outbound webhook configuration for events

**Attributes**:
- `webhook_id` (UUID, PK)
- `tenant_id` (UUID, FK → Tenant, NOT NULL)
- `name` (String)
- `target_url` (String): HTTPS endpoint to POST events
- `secret_key_encrypted` (String): For HMAC signature
- `event_types` (JSONB): Array of event types to send (e.g., ["user.created", "permission.granted"])
- `retry_policy` (JSONB):
  - `max_retries` (Integer, default: 3)
  - `backoff_seconds` (Array, default: [1, 2, 4])
- `status` (Enum: active, inactive, failed)
- `created_at` (Timestamp with TZ)
- `last_success_at` (Timestamp with TZ, NULLABLE)
- `last_failure_at` (Timestamp with TZ, NULLABLE)

**Indexes**:
- `(tenant_id, name)` UNIQUE
- `(status)`

**Relationships**:
- Belongs to one Tenant
- Has many WebhookDeliveryLogs

---

## 6. Audit & Compliance Entities

### AuditLogEntry

**Purpose**: Immutable record of security-relevant actions

**Attributes**:
- `log_id` (UUID, PK)
- `tenant_id` (UUID, FK → Tenant, NOT NULL)
- `timestamp` (Timestamp with TZ, NOT NULL)
- `actor_user_id` (UUID, FK → User, NULLABLE): Who performed the action
- `actor_ip_address` (String, NOT NULL)
- `actor_user_agent` (String)
- `session_id` (UUID, FK → Session, NULLABLE)
- `action` (String, NOT NULL): Dotted notation (e.g., "user.create", "permission.grant")
- `resource_type` (String, NOT NULL): Entity type affected (e.g., "user", "role", "policy")
- `resource_id` (UUID, NULLABLE): Specific entity affected
- `resource_snapshot` (JSONB): State before/after
  - `before` (Object, NULLABLE)
  - `after` (Object, NULLABLE)
- `result` (Enum: success, failure)
- `error_message` (String, NULLABLE): If failed
- `justification` (String, NULLABLE): Business reason/ticket reference
- `signature` (String, NOT NULL): HMAC-SHA256 of log entry for tamper detection

**Indexes**:
- `(tenant_id, timestamp DESC)`: Primary query pattern
- `(tenant_id, actor_user_id, timestamp DESC)`
- `(tenant_id, resource_type, resource_id, timestamp DESC)`
- `(tenant_id, action, timestamp DESC)`

**Partitioning**:
- Partition by month for query performance (e.g., `audit_logs_2025_01`, `audit_logs_2025_02`)

**Relationships**:
- Belongs to one Tenant
- References User (actor)
- References Session (if applicable)

**Immutability**:
- INSERT-only table (no UPDATE or DELETE operations)
- Database triggers prevent modifications
- Signature verification on read detects tampering

**Retention**:
- Configurable per tenant (1-7 years)
- After retention period, move to cold storage (S3 Glacier)

---

### AccessCertificationCampaign

**Purpose**: Periodic access review campaign

**Attributes**:
- `campaign_id` (UUID, PK)
- `tenant_id` (UUID, FK → Tenant, NOT NULL)
- `name` (String)
- `description` (String, NULLABLE)
- `scope_filter` (JSONB): Which users/permissions to review
  - `user_filter` (Object, e.g., {"status": "active"})
  - `permission_filter` (Object, e.g., {"role_type": "privileged"})
- `reviewer_assignments` (JSONB): Who reviews what
  - Array of `{reviewer_user_id, assigned_users: [...]}`
- `start_date` (Timestamp with TZ)
- `due_date` (Timestamp with TZ)
- `status` (Enum: draft, in_progress, completed, cancelled)
- `completion_percentage` (Integer): 0-100
- `created_at` (Timestamp with TZ)
- `completed_at` (Timestamp with TZ, NULLABLE)

**Indexes**:
- `(tenant_id, status, due_date)`

**Relationships**:
- Belongs to one Tenant
- Has many AccessReviewDecisions

---

### AccessReviewDecision

**Purpose**: Individual review decision within a campaign

**Attributes**:
- `decision_id` (UUID, PK)
- `campaign_id` (UUID, FK → AccessCertificationCampaign, NOT NULL)
- `user_id` (UUID, FK → User, NOT NULL): User being reviewed
- `permission_set_id` (UUID, FK → PermissionSet, NULLABLE): Specific permission reviewed
- `reviewer_user_id` (UUID, FK → User, NOT NULL): Who reviewed
- `decision` (Enum: approve, revoke, flag_for_review)
- `justification` (String, NULLABLE)
- `decided_at` (Timestamp with TZ)

**Indexes**:
- `(campaign_id, user_id, permission_set_id)` UNIQUE

---

## 7. AI Governance Entities

### AIRecommendation

**Purpose**: Track AI-generated permission recommendations

**Attributes**:
- `recommendation_id` (UUID, PK)
- `tenant_id` (UUID, FK → Tenant, NOT NULL)
- `target_user_id` (UUID, FK → User, NOT NULL): User for whom recommendation is made
- `recommendation_type` (Enum: permission_grant, permission_revoke, anomaly_detection, access_certification)
- `recommended_action` (JSONB): Specific recommendation
  - Example: `{"action": "grant", "access_profile_id": "uuid", "confidence": 0.87}`
- `explanation` (JSONB): XAI explanation
  - `factors` (Array of `{factor, weight}`)
  - `confidence_score` (Float 0-1)
  - `model_version` (String)
- `status` (Enum: pending, accepted, rejected, expired)
- `decision_maker_user_id` (UUID, FK → User, NULLABLE): Who accepted/rejected
- `decision_made_at` (Timestamp with TZ, NULLABLE)
- `decision_feedback` (String, NULLABLE): Why accepted/rejected
- `created_at` (Timestamp with TZ)
- `expires_at` (Timestamp with TZ): Auto-expire after 7 days

**Indexes**:
- `(tenant_id, status, created_at DESC)`
- `(target_user_id, status)`
- `(expires_at)` WHERE status = 'pending'

**Relationships**:
- Belongs to one Tenant
- References User (target)
- References User (decision maker)

**Cleanup**:
- Expired recommendations archived after 30 days

---

## Entity Relationship Diagram

```
Tenant
  ├── Users
  │     ├── Sessions
  │     ├── APIKeys
  │     ├── UserGroupMembership → Groups
  │     ├── UserRoleAssignment → Roles
  │     ├── UserAccessProfile → AccessProfiles
  │     └── AuditLogEntries (as actor)
  │
  ├── Groups
  │     ├── UserGroupMembership → Users
  │     └── GroupRoleAssignment → Roles
  │
  ├── Roles
  │     ├── UserRoleAssignment → Users
  │     ├── GroupRoleAssignment → Groups
  │     └── PermissionSets
  │
  ├── Scopes
  │     └── PermissionSets
  │
  ├── PermissionSets
  │     ├── Role (FK)
  │     ├── Scope (FK, nullable)
  │     ├── AccessProfilePermissionSets → AccessProfiles
  │     └── UserPermissionSetAssignment → Users
  │
  ├── AccessProfiles
  │     ├── AccessProfilePermissionSets → PermissionSets
  │     └── UserAccessProfile → Users
  │
  ├── SSOConfiguration
  ├── LDAPConfiguration
  ├── SCIMConfiguration
  ├── WebhookConfiguration
  │
  ├── AuditLogEntries
  ├── AccessCertificationCampaigns
  │     └── AccessReviewDecisions
  │
  └── AIRecommendations
```

---

## Data Constraints Summary

### Multi-Tenancy Enforcement
- All tenant-scoped tables include `tenant_id` column
- Row-Level Security (RLS) policies enforce tenant_id filtering
- All queries must include tenant_id in WHERE clause (validated by query parser)

### Soft Deletes
- Critical entities (User, Role, AccessProfile) use `deactivated_at` instead of DELETE
- Soft-deleted records excluded from active queries via `WHERE deactivated_at IS NULL`

### Audit Trail
- All state changes logged to AuditLogEntry
- Database triggers ensure audit log entry created on INSERT/UPDATE/DELETE

### Referential Integrity
- Foreign keys enforce relationships
- CASCADE DELETE configured where appropriate (e.g., deleting Group cascades to UserGroupMembership)
- NO CASCADE for User deactivation (explicit deactivation workflow required)

---

## Next Steps

With data model defined, proceed to **API Contracts** and **Integration Tests** in Phase 1.
