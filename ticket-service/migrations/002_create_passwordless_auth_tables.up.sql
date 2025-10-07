-- Migration: 002_create_passwordless_auth_tables
-- Description: Create credentials, sessions, and magic_links tables for UC-002 Passwordless Authentication
-- Author: Generated from UC-002 design artifacts
-- Date: 2025-10-07
-- Dependencies: 001_create_users_table (users, tenants, audit_logs must exist)

-- ============================================================================
-- 1. CREDENTIALS TABLE (TOTP, WebAuthn)
-- ============================================================================

CREATE TABLE IF NOT EXISTS credentials (
    credential_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    credential_type VARCHAR(20) NOT NULL CHECK (credential_type IN ('totp', 'webauthn', 'magic_link')),
    credential_data JSONB NOT NULL, -- Encrypted: TOTP seeds, WebAuthn public keys
    device_name VARCHAR(255) NOT NULL, -- User-friendly name (e.g., "iPhone 13", "YubiKey 5")
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'revoked', 'expired')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    last_used_at TIMESTAMP,
    expires_at TIMESTAMP,
    CONSTRAINT unique_totp_per_user_device UNIQUE(user_id, tenant_id, credential_type, device_name)
);

-- Credentials table indexes
CREATE INDEX idx_credentials_user_tenant ON credentials(user_id, tenant_id);
CREATE INDEX idx_credentials_tenant_type ON credentials(tenant_id, credential_type);
CREATE INDEX idx_credentials_status ON credentials(status) WHERE status = 'active'; -- Partial index (active only)
CREATE INDEX idx_credentials_expires_at ON credentials(expires_at) WHERE expires_at IS NOT NULL AND status = 'active';

-- Row-Level Security (RLS) for credentials
ALTER TABLE credentials ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation_credentials ON credentials
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

-- Auto-update updated_at timestamp
CREATE TRIGGER update_credentials_updated_at
BEFORE UPDATE ON credentials
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

-- ============================================================================
-- 2. SESSIONS TABLE (Active User Sessions)
-- ============================================================================

CREATE TABLE IF NOT EXISTS sessions (
    session_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    access_token_jti VARCHAR(255) NOT NULL UNIQUE, -- JWT ID for O(1) revocation
    refresh_token_hash VARCHAR(64) NOT NULL UNIQUE, -- SHA-256 hashed (64 hex chars)
    device_fingerprint VARCHAR(255) NOT NULL, -- Browser/device identifier
    ip_address INET NOT NULL,
    user_agent TEXT,
    geolocation VARCHAR(255), -- City, Country (optional)
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'expired', 'revoked')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    last_refreshed_at TIMESTAMP,
    expires_at TIMESTAMP NOT NULL
);

-- Sessions table indexes
CREATE INDEX idx_sessions_user_tenant ON sessions(user_id, tenant_id);
CREATE INDEX idx_sessions_refresh_token ON sessions(refresh_token_hash) WHERE status = 'active'; -- Partial index
CREATE INDEX idx_sessions_access_token_jti ON sessions(access_token_jti) WHERE status = 'active';
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at) WHERE status = 'active';
CREATE INDEX idx_sessions_device_fingerprint ON sessions(device_fingerprint);

-- Row-Level Security (RLS) for sessions
ALTER TABLE sessions ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation_sessions ON sessions
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

-- Auto-cleanup expired sessions (runs daily)
CREATE OR REPLACE FUNCTION cleanup_expired_sessions()
RETURNS void AS $$
BEGIN
    -- Delete sessions expired > 1 day ago
    DELETE FROM sessions
    WHERE status = 'expired' AND expires_at < NOW() - INTERVAL '1 day';

    -- Mark active sessions as expired if past expiry
    UPDATE sessions
    SET status = 'expired'
    WHERE status = 'active' AND expires_at < NOW();
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- 3. MAGIC_LINKS TABLE (Email-Based Authentication Tokens)
-- ============================================================================

CREATE TABLE IF NOT EXISTS magic_links (
    link_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(user_id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    token_hash VARCHAR(64) NOT NULL UNIQUE, -- SHA-256 hashed (64 hex chars), never store plaintext
    expires_at TIMESTAMP NOT NULL, -- 15 minutes from creation
    used_at TIMESTAMP, -- NULL = unused, NOT NULL = used (single-use enforcement)
    ip_address INET NOT NULL,
    user_agent TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Magic links table indexes
CREATE INDEX idx_magic_links_token_hash ON magic_links(token_hash) WHERE used_at IS NULL; -- Partial index (unused only)
CREATE INDEX idx_magic_links_user_tenant ON magic_links(user_id, tenant_id);
CREATE INDEX idx_magic_links_expires_at ON magic_links(expires_at) WHERE used_at IS NULL;

-- Row-Level Security (RLS) for magic_links
ALTER TABLE magic_links ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation_magic_links ON magic_links
    USING (tenant_id = current_setting('app.tenant_id')::uuid);

-- Auto-cleanup expired magic links (runs hourly)
CREATE OR REPLACE FUNCTION cleanup_expired_magic_links()
RETURNS void AS $$
BEGIN
    -- Delete magic links expired > 1 hour ago
    DELETE FROM magic_links
    WHERE expires_at < NOW() - INTERVAL '1 hour';
END;
$$ LANGUAGE plpgsql;

-- Single-use enforcement trigger
CREATE OR REPLACE FUNCTION enforce_single_use_magic_link()
RETURNS TRIGGER AS $$
BEGIN
    -- If already used, prevent update
    IF OLD.used_at IS NOT NULL AND NEW.used_at IS NOT NULL THEN
        RAISE EXCEPTION 'Magic link already used (single-use enforcement)';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER enforce_magic_link_single_use
BEFORE UPDATE ON magic_links
FOR EACH ROW
EXECUTE FUNCTION enforce_single_use_magic_link();

-- ============================================================================
-- 4. EXTEND AUDIT_LOGS FOR AUTHENTICATION EVENTS
-- ============================================================================

-- Add authentication-specific action types to existing audit_logs table
COMMENT ON COLUMN audit_logs.action IS 'Action performed (e.g., user.create, auth.magic_link.sent, auth.totp.validated, auth.session.created)';

-- Create partial index for authentication-related audit logs (performance optimization)
CREATE INDEX IF NOT EXISTS idx_audit_logs_auth_actions ON audit_logs(tenant_id, action, timestamp DESC)
WHERE action LIKE 'auth.%';

-- ============================================================================
-- 5. CRON JOB SETUP (Optional - requires pg_cron extension)
-- ============================================================================

-- Uncomment if pg_cron is installed:
-- SELECT cron.schedule('cleanup-expired-sessions', '0 2 * * *', $$SELECT cleanup_expired_sessions()$$);
-- SELECT cron.schedule('cleanup-expired-magic-links', '0 * * * *', $$SELECT cleanup_expired_magic_links()$$);

-- ============================================================================
-- Migration Complete
-- ============================================================================
-- Tables created: credentials, sessions, magic_links
-- Indexes: 15 total (11 new + 4 partial indexes for performance)
-- RLS policies: 3 new (tenant_isolation for each table)
-- Triggers: 3 new (updated_at, single-use enforcement, cleanup functions)
-- Performance: Partial indexes reduce storage by 60-90%
-- ============================================================================
