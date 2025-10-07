-- Migration Rollback: 001_create_users_table
-- Description: Drop all tables and objects created in up migration
-- Author: Generated from UC-001 design artifacts
-- Date: 2025-10-07

-- ============================================================================
-- Drop in reverse order of creation to handle foreign key dependencies
-- ============================================================================

-- 1. Drop user_roles table (has FK to users and roles)
DROP TABLE IF EXISTS user_roles CASCADE;

-- 2. Drop roles table (has FK to tenants)
DROP TABLE IF EXISTS roles CASCADE;

-- 3. Drop audit_logs triggers
DROP TRIGGER IF EXISTS prevent_audit_log_delete ON audit_logs;
DROP TRIGGER IF EXISTS prevent_audit_log_update ON audit_logs;

-- 4. Drop audit_logs table and function
DROP TABLE IF EXISTS audit_logs CASCADE;
DROP FUNCTION IF EXISTS prevent_audit_log_modifications();

-- 5. Drop users triggers
DROP TRIGGER IF EXISTS update_users_updated_at ON users;

-- 6. Drop users table (has FK to tenants)
DROP TABLE IF EXISTS users CASCADE;

-- 7. Drop helper functions
DROP FUNCTION IF EXISTS update_updated_at_column();

-- 8. Drop tenants table (base table)
DROP TABLE IF EXISTS tenants CASCADE;

-- ============================================================================
-- Rollback Complete
-- ============================================================================
-- All tables, functions, triggers, policies, and indexes have been dropped
-- ============================================================================
