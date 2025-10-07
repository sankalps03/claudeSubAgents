-- Migration: 001_create_users_table
-- Description: Create users, user_roles, and audit_logs tables with RLS for multi-tenant IAM
-- Author: Generated from UC-001 design artifacts
-- Date: 2025-10-07

-- ============================================================================
-- 1. TENANTS TABLE (prerequisite)
-- ============================================================================

CREATE TABLE IF NOT EXISTS tenants (
    tenant_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_name VARCHAR(255) NOT NULL UNIQUE,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tenants_status ON tenants(status);

-- ============================================================================
-- 2. USERS TABLE
-- ============================================================================

CREATE TABLE users (
    user_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    email VARCHAR(255) NOT NULL,
    display_name VARCHAR(255) NOT NULL CHECK (length(display_name) >= 2),
    status VARCHAR(20) NOT NULL DEFAULT 'inactive' CHECK (status IN ('inactive', 'active', 'suspended')),
    user_type VARCHAR(20) NOT NULL DEFAULT 'human' CHECK (user_type IN ('human', 'service_account')),
    auth_method VARCHAR(20) CHECK (auth_method IN ('password', 'sso', 'api_key', 'mfa')),
    profile_attributes JSONB DEFAULT '{}',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deactivated_at TIMESTAMP,
    CONSTRAINT unique_email_per_tenant UNIQUE(tenant_id, email)
);

-- Users table indexes
CREATE INDEX idx_users_tenant_id ON users(tenant_id);
CREATE INDEX idx_users_email ON users(tenant_id, LOWER(email)); -- case-insensitive email lookup
CREATE INDEX idx_users_status ON users(tenant_id, status);
CREATE INDEX idx_users_created_at ON users(tenant_id, created_at DESC); -- for pagination

-- Row-Level Security (RLS) for multi-tenant isolation
ALTER TABLE users ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON users
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

-- MSP operator override (cross-tenant access with audit trail)
CREATE POLICY msp_operator_override ON users
    USING (
        tenant_id = current_setting('app.tenant_id')::uuid
        OR current_setting('app.user_role', true) = 'msp_operator'
    );

-- ============================================================================
-- 3. HELPER FUNCTIONS
-- ============================================================================

-- Function to auto-update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger for users table
CREATE TRIGGER update_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

-- ============================================================================
-- 4. AUDIT LOGS TABLE (Immutable, Append-Only)
-- ============================================================================

CREATE TABLE audit_logs (
    log_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    timestamp TIMESTAMP NOT NULL DEFAULT NOW(),
    actor_user_id UUID REFERENCES users(user_id) ON DELETE SET NULL,
    action VARCHAR(100) NOT NULL,
    resource_type VARCHAR(50) NOT NULL,
    resource_id UUID,
    resource_snapshot JSONB,
    signature VARCHAR(512) NOT NULL,
    metadata JSONB DEFAULT '{}'
);

-- Audit logs indexes for compliance queries
CREATE INDEX idx_audit_logs_tenant_id ON audit_logs(tenant_id);
CREATE INDEX idx_audit_logs_timestamp ON audit_logs(tenant_id, timestamp DESC); -- time range queries
CREATE INDEX idx_audit_logs_actor ON audit_logs(tenant_id, actor_user_id); -- "who did what"
CREATE INDEX idx_audit_logs_action ON audit_logs(tenant_id, action); -- filter by action type
CREATE INDEX idx_audit_logs_resource ON audit_logs(tenant_id, resource_type, resource_id); -- resource history

-- RLS for audit logs
ALTER TABLE audit_logs ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation_audit ON audit_logs
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

-- Immutability enforcement: Prevent UPDATE/DELETE on audit logs
CREATE OR REPLACE FUNCTION prevent_audit_log_modifications()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Audit logs are immutable (no UPDATE or DELETE allowed)';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER prevent_audit_log_update
BEFORE UPDATE ON audit_logs
FOR EACH ROW EXECUTE FUNCTION prevent_audit_log_modifications();

CREATE TRIGGER prevent_audit_log_delete
BEFORE DELETE ON audit_logs
FOR EACH ROW EXECUTE FUNCTION prevent_audit_log_modifications();

-- ============================================================================
-- 5. ROLES AND USER_ROLES TABLES (for RBAC - Phase 1)
-- ============================================================================

CREATE TABLE roles (
    role_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    role_name VARCHAR(100) NOT NULL,
    parent_role_id UUID REFERENCES roles(role_id) ON DELETE SET NULL, -- role inheritance
    permissions JSONB NOT NULL DEFAULT '[]', -- array of permission strings
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT unique_role_per_tenant UNIQUE(tenant_id, role_name)
);

CREATE INDEX idx_roles_tenant_id ON roles(tenant_id);
CREATE INDEX idx_roles_parent ON roles(parent_role_id);

-- RLS for roles
ALTER TABLE roles ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation_roles ON roles
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

-- User-Role join table (many-to-many)
CREATE TABLE user_roles (
    user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(role_id) ON DELETE CASCADE,
    assigned_at TIMESTAMP NOT NULL DEFAULT NOW(),
    assigned_by_user_id UUID REFERENCES users(user_id) ON DELETE SET NULL,
    valid_until TIMESTAMP, -- for time-bound role assignments
    PRIMARY KEY (user_id, role_id)
);

CREATE INDEX idx_user_roles_user_id ON user_roles(user_id);
CREATE INDEX idx_user_roles_role_id ON user_roles(role_id);
CREATE INDEX idx_user_roles_valid_until ON user_roles(valid_until) WHERE valid_until IS NOT NULL;

-- RLS for user_roles (inherits tenant_id from users table via JOIN)
ALTER TABLE user_roles ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation_user_roles ON user_roles
    USING (
        user_id IN (SELECT user_id FROM users WHERE tenant_id = current_setting('app.tenant_id')::uuid)
    );

-- ============================================================================
-- 6. SEED DATA (Optional - for development/testing)
-- ============================================================================

-- Create default system tenant (optional)
-- INSERT INTO tenants (tenant_id, tenant_name, status)
-- VALUES ('00000000-0000-0000-0000-000000000000', 'system', 'active')
-- ON CONFLICT (tenant_id) DO NOTHING;

-- ============================================================================
-- Migration Complete
-- ============================================================================
-- Tables created: tenants, users, audit_logs, roles, user_roles
-- RLS policies: tenant_isolation, msp_operator_override
-- Triggers: updated_at auto-update, audit log immutability
-- Performance: Indexes for email lookup, pagination, audit queries
-- ============================================================================
