package repository

import (
	"context"

	"github.com/oneops/ticket-service/internal/domain/audit"
)

// AuditRepository defines the contract for audit log data access operations.
//
// All audit operations are append-only - updates and deletes are not supported
// to maintain audit trail integrity and compliance with regulatory requirements.
//
// Multi-tenant isolation is enforced via PostgreSQL RLS policies.
//
// TASK-UC001-035: Define AuditRepository interface
type AuditRepository interface {
	// Create inserts a new audit log entry.
	//
	// The method:
	//   1. Generates a UUID v4 for log_id if not provided
	//   2. Computes HMAC-SHA256 signature for tamper detection
	//   3. Sets timestamp to current time if not provided
	//   4. Inserts into audit_logs table (append-only)
	//
	// Audit logs are immutable - they cannot be updated or deleted after creation.
	//
	// Performance: <20ms P95
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - entry: AuditLogEntry to insert (log_id auto-generated if nil)
	//
	// Returns:
	//   - error: nil on success, or database error
	//
	// Example:
	//   entry := &audit.AuditLogEntry{
	//       TenantID:     tenantID,
	//       ActorUserID:  &actorID,
	//       Action:       "user.create",
	//       ResourceType: "user",
	//       ResourceID:   &userID,
	//       ResourceSnapshot: map[string]interface{}{
	//           "email": "jane@example.com",
	//           "display_name": "Jane Doe",
	//       },
	//   }
	//   err := repo.Create(ctx, entry)
	Create(ctx context.Context, entry *audit.AuditLogEntry) error

	// FindByFilters retrieves audit logs matching the specified filters.
	//
	// Supports filtering by:
	//   - ActorUserID (who performed the action)
	//   - Action (type of action, e.g., "user.create")
	//   - ResourceType (type of resource, e.g., "user")
	//   - ResourceID (specific resource)
	//   - Time range (start_time, end_time)
	//
	// Results are sorted by timestamp (default: descending).
	// Supports pagination via filters.Limit and filters.Offset.
	//
	// Performance: Varies based on filters and result set size
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - filters: Query filters (tenant_id required, others optional)
	//
	// Returns:
	//   - []*audit.AuditLogEntry: Slice of audit logs (empty if no matches)
	//   - error: Database error if query fails
	//
	// Example:
	//   filters := audit.NewAuditFilters(tenantID).
	//       WithAction("user.create").
	//       WithPagination(50, 0)
	//   logs, err := repo.FindByFilters(ctx, filters)
	FindByFilters(ctx context.Context, filters audit.AuditFilters) ([]*audit.AuditLogEntry, error)

	// Count returns the total number of audit logs matching the filters.
	//
	// Used for pagination metadata.
	//
	// Performance: <200ms P95 (COUNT query with potential filters)
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - filters: Query filters (same as FindByFilters)
	//
	// Returns:
	//   - int64: Total count of audit logs matching filters
	//   - error: Database error if query fails
	//
	// Example:
	//   totalLogs, err := repo.Count(ctx, filters)
	//   totalPages := (totalLogs + pageSize - 1) / pageSize
	Count(ctx context.Context, filters audit.AuditFilters) (int64, error)
}
