-- Migration Rollback: 002_create_passwordless_auth_tables
-- Description: Rollback passwordless authentication tables and indexes
-- Date: 2025-10-07

-- ============================================================================
-- 1. DROP TRIGGERS
-- ============================================================================

DROP TRIGGER IF EXISTS enforce_magic_link_single_use ON magic_links;
DROP TRIGGER IF EXISTS update_credentials_updated_at ON credentials;

-- ============================================================================
-- 2. DROP FUNCTIONS
-- ============================================================================

DROP FUNCTION IF EXISTS enforce_single_use_magic_link();
DROP FUNCTION IF EXISTS cleanup_expired_magic_links();
DROP FUNCTION IF EXISTS cleanup_expired_sessions();

-- ============================================================================
-- 3. DROP INDEXES (Authentication-specific)
-- ============================================================================

-- Audit logs partial index for auth actions
DROP INDEX IF EXISTS idx_audit_logs_auth_actions;

-- ============================================================================
-- 4. DROP TABLES (reverse order of creation due to foreign keys)
-- ============================================================================

DROP TABLE IF EXISTS magic_links CASCADE;
DROP TABLE IF EXISTS sessions CASCADE;
DROP TABLE IF EXISTS credentials CASCADE;

-- ============================================================================
-- 5. REMOVE CRON JOBS (if pg_cron is installed)
-- ============================================================================

-- Uncomment if pg_cron was used:
-- SELECT cron.unschedule('cleanup-expired-sessions');
-- SELECT cron.unschedule('cleanup-expired-magic-links');

-- ============================================================================
-- Rollback Complete
-- ============================================================================
-- All authentication tables, indexes, triggers, and functions removed
-- System reverted to pre-UC-002 state (only UC-001 tables remain)
-- ============================================================================
