package audit

import (
	"time"

	"github.com/google/uuid"
)

// AuditLogEntry represents an immutable audit trail record.
//
// This entity follows append-only semantics - once created, audit logs cannot be
// modified or deleted. This ensures compliance with SOC 2, GDPR, and other regulatory
// requirements for maintaining tamper-proof audit trails.
//
// HMAC Signature:
// Each audit log entry includes an HMAC-SHA256 signature to ensure integrity.
// The signature is computed over critical fields (action, resource_type, resource_id, timestamp)
// using a secret key. This prevents tampering with audit records.
//
// TASK-UC001-007: AuditLogEntry entity definition
type AuditLogEntry struct {
	// LogID is the unique identifier for this audit log entry (UUID v4).
	LogID uuid.UUID `db:"log_id" json:"log_id"`

	// TenantID identifies which tenant this audit log belongs to.
	// Used for multi-tenant isolation.
	TenantID uuid.UUID `db:"tenant_id" json:"tenant_id"`

	// Timestamp is when the audited action occurred.
	// Stored in UTC for consistency across time zones.
	Timestamp time.Time `db:"timestamp" json:"timestamp"`

	// ActorUserID identifies who performed the action.
	// Nullable for system-initiated actions.
	ActorUserID *uuid.UUID `db:"actor_user_id" json:"actor_user_id,omitempty"`

	// Action describes what happened (e.g., "user.create", "user.update", "user.delete").
	Action string `db:"action" json:"action"`

	// ResourceType identifies the type of resource affected (e.g., "user", "role", "permission").
	ResourceType string `db:"resource_type" json:"resource_type"`

	// ResourceID is the unique identifier of the affected resource.
	// Nullable for bulk operations or actions without a specific resource.
	ResourceID *uuid.UUID `db:"resource_id" json:"resource_id,omitempty"`

	// ResourceSnapshot captures the state of the resource at the time of the action.
	// Stored as JSONB for flexible schema. This allows auditors to see what changed.
	ResourceSnapshot map[string]interface{} `db:"resource_snapshot" json:"resource_snapshot,omitempty"`

	// Signature is the HMAC-SHA256 signature for tamper detection.
	// Computed over: action + resource_type + resource_id + timestamp
	Signature string `db:"signature" json:"signature"`

	// Metadata stores additional context about the action (e.g., IP address, user agent).
	// Stored as JSONB for flexible schema.
	Metadata map[string]interface{} `db:"metadata" json:"metadata,omitempty"`
}

// AuditFilters defines query parameters for filtering audit logs.
//
// TASK-UC001-008: Filters for audit log queries
type AuditFilters struct {
	// TenantID is required for all audit queries (enforces tenant isolation).
	TenantID uuid.UUID

	// ActorUserID filters logs by who performed the action.
	ActorUserID *uuid.UUID

	// Action filters by action type (e.g., "user.create").
	Action *string

	// ResourceType filters by resource type (e.g., "user").
	ResourceType *string

	// ResourceID filters by specific resource.
	ResourceID *uuid.UUID

	// StartTime filters logs created after this timestamp.
	StartTime *time.Time

	// EndTime filters logs created before this timestamp.
	EndTime *time.Time

	// Limit specifies maximum number of results (default: 100, max: 1000).
	Limit int

	// Offset specifies number of results to skip (for pagination).
	Offset int

	// SortOrder specifies sort direction (default: desc).
	SortOrder string
}

// NewAuditFilters creates an AuditFilters instance with default values.
func NewAuditFilters(tenantID uuid.UUID) AuditFilters {
	return AuditFilters{
		TenantID:  tenantID,
		Limit:     100,
		Offset:    0,
		SortOrder: "desc",
	}
}

// WithActorUserID sets the actor user ID filter.
func (f AuditFilters) WithActorUserID(actorUserID uuid.UUID) AuditFilters {
	f.ActorUserID = &actorUserID
	return f
}

// WithAction sets the action filter.
func (f AuditFilters) WithAction(action string) AuditFilters {
	f.Action = &action
	return f
}

// WithResourceType sets the resource type filter.
func (f AuditFilters) WithResourceType(resourceType string) AuditFilters {
	f.ResourceType = &resourceType
	return f
}

// WithResourceID sets the resource ID filter.
func (f AuditFilters) WithResourceID(resourceID uuid.UUID) AuditFilters {
	f.ResourceID = &resourceID
	return f
}

// WithTimeRange sets the time range filter.
func (f AuditFilters) WithTimeRange(startTime, endTime time.Time) AuditFilters {
	f.StartTime = &startTime
	f.EndTime = &endTime
	return f
}

// WithPagination sets limit and offset for pagination.
func (f AuditFilters) WithPagination(limit, offset int) AuditFilters {
	f.Limit = limit
	f.Offset = offset
	return f
}
