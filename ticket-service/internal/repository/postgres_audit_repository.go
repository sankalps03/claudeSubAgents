package repository

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/oneops/ticket-service/internal/domain/audit"
)

// PostgresAuditRepository implements AuditRepository using PostgreSQL.
//
// This implementation enforces append-only semantics for audit logs - once created,
// audit logs cannot be modified or deleted. Multi-tenant isolation is enforced via RLS.
type PostgresAuditRepository struct {
	db         *sql.DB
	signingKey []byte
}

// NewPostgresAuditRepository creates a new PostgreSQL-backed AuditRepository.
//
// Parameters:
//   - db: Database connection with connection pooling configured
//   - signingKey: Secret key for HMAC-SHA256 signature generation (recommended: 32+ bytes)
//
// Example:
//
//	signingKey := []byte(os.Getenv("AUDIT_SIGNING_KEY"))
//	repo := repository.NewPostgresAuditRepository(db, signingKey)
func NewPostgresAuditRepository(db *sql.DB, signingKey []byte) AuditRepository {
	return &PostgresAuditRepository{
		db:         db,
		signingKey: signingKey,
	}
}

// Create inserts a new audit log entry with HMAC signature generation.
//
// TASK-UC001-036: HMAC signature generation
// TASK-UC001-037: INSERT audit log
func (r *PostgresAuditRepository) Create(ctx context.Context, entry *audit.AuditLogEntry) error {
	// Generate UUID if not provided
	if entry.LogID == uuid.Nil {
		entry.LogID = uuid.New()
	}

	// Set timestamp if not provided
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now().UTC()
	}

	// TASK-UC001-036: Generate HMAC-SHA256 signature for tamper detection
	// The signature is computed over critical fields to ensure integrity.
	// Format: action:resource_type:resource_id:timestamp
	mac := hmac.New(sha256.New, r.signingKey)

	// Build signature data
	resourceIDStr := ""
	if entry.ResourceID != nil {
		resourceIDStr = entry.ResourceID.String()
	}

	signatureData := fmt.Sprintf("%s:%s:%s:%v",
		entry.Action,
		entry.ResourceType,
		resourceIDStr,
		entry.Timestamp.Unix(),
	)

	mac.Write([]byte(signatureData))
	entry.Signature = hex.EncodeToString(mac.Sum(nil))

	// TASK-UC001-037: INSERT audit log entry
	// Convert JSONB fields
	var resourceSnapshotJSON []byte
	if entry.ResourceSnapshot != nil {
		var err error
		resourceSnapshotJSON, err = json.Marshal(entry.ResourceSnapshot)
		if err != nil {
			return fmt.Errorf("failed to marshal resource_snapshot: %w", err)
		}
	}

	var metadataJSON []byte
	if entry.Metadata != nil {
		var err error
		metadataJSON, err = json.Marshal(entry.Metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}
	}

	// Convert actor_user_id to sql.NullString
	var actorUserID sql.NullString
	if entry.ActorUserID != nil {
		actorUserID = sql.NullString{
			String: entry.ActorUserID.String(),
			Valid:  true,
		}
	}

	// Convert resource_id to sql.NullString
	var resourceID sql.NullString
	if entry.ResourceID != nil {
		resourceID = sql.NullString{
			String: entry.ResourceID.String(),
			Valid:  true,
		}
	}

	// Insert query (append-only, no ON CONFLICT)
	query := `
		INSERT INTO audit_logs (
			log_id, tenant_id, timestamp, actor_user_id,
			action, resource_type, resource_id, resource_snapshot,
			signature, metadata
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10
		)
	`

	_, err := r.db.ExecContext(ctx, query,
		entry.LogID,
		entry.TenantID,
		entry.Timestamp,
		actorUserID,
		entry.Action,
		entry.ResourceType,
		resourceID,
		resourceSnapshotJSON,
		entry.Signature,
		metadataJSON,
	)

	if err != nil {
		return fmt.Errorf("failed to insert audit log: %w", err)
	}

	return nil
}

// FindByFilters retrieves audit logs matching the specified filters.
//
// TASK-UC001-038: AuditRepository.FindByFilters implementation
func (r *PostgresAuditRepository) FindByFilters(ctx context.Context, filters audit.AuditFilters) ([]*audit.AuditLogEntry, error) {
	// Build base query
	query := `
		SELECT
			log_id, tenant_id, timestamp, actor_user_id,
			action, resource_type, resource_id, resource_snapshot,
			signature, metadata
		FROM audit_logs
		WHERE tenant_id = $1
	`

	args := []interface{}{filters.TenantID}
	paramCount := 1

	// Apply filters
	if filters.ActorUserID != nil {
		paramCount++
		query += fmt.Sprintf(" AND actor_user_id = $%d", paramCount)
		args = append(args, *filters.ActorUserID)
	}

	if filters.Action != nil {
		paramCount++
		query += fmt.Sprintf(" AND action = $%d", paramCount)
		args = append(args, *filters.Action)
	}

	if filters.ResourceType != nil {
		paramCount++
		query += fmt.Sprintf(" AND resource_type = $%d", paramCount)
		args = append(args, *filters.ResourceType)
	}

	if filters.ResourceID != nil {
		paramCount++
		query += fmt.Sprintf(" AND resource_id = $%d", paramCount)
		args = append(args, *filters.ResourceID)
	}

	if filters.StartTime != nil {
		paramCount++
		query += fmt.Sprintf(" AND timestamp >= $%d", paramCount)
		args = append(args, *filters.StartTime)
	}

	if filters.EndTime != nil {
		paramCount++
		query += fmt.Sprintf(" AND timestamp <= $%d", paramCount)
		args = append(args, *filters.EndTime)
	}

	// Apply sorting
	sortOrder := filters.SortOrder
	if sortOrder == "" {
		sortOrder = "desc"
	}
	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "desc"
	}

	query += fmt.Sprintf(" ORDER BY timestamp %s", sortOrder)

	// Apply pagination
	limit := filters.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}

	offset := filters.Offset
	if offset < 0 {
		offset = 0
	}

	paramCount++
	query += fmt.Sprintf(" LIMIT $%d", paramCount)
	args = append(args, limit)

	paramCount++
	query += fmt.Sprintf(" OFFSET $%d", paramCount)
	args = append(args, offset)

	// Execute query
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query audit logs: %w", err)
	}
	defer rows.Close()

	// Scan results
	entries := make([]*audit.AuditLogEntry, 0)
	for rows.Next() {
		var entry audit.AuditLogEntry
		var actorUserID sql.NullString
		var resourceID sql.NullString
		var resourceSnapshotJSON []byte
		var metadataJSON []byte

		err := rows.Scan(
			&entry.LogID,
			&entry.TenantID,
			&entry.Timestamp,
			&actorUserID,
			&entry.Action,
			&entry.ResourceType,
			&resourceID,
			&resourceSnapshotJSON,
			&entry.Signature,
			&metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan audit log row: %w", err)
		}

		// Convert sql.NullString to *uuid.UUID
		if actorUserID.Valid {
			actorID, err := uuid.Parse(actorUserID.String)
			if err == nil {
				entry.ActorUserID = &actorID
			}
		}

		if resourceID.Valid {
			resID, err := uuid.Parse(resourceID.String)
			if err == nil {
				entry.ResourceID = &resID
			}
		}

		// Convert JSONB to map[string]interface{}
		if len(resourceSnapshotJSON) > 0 {
			if err := json.Unmarshal(resourceSnapshotJSON, &entry.ResourceSnapshot); err != nil {
				return nil, fmt.Errorf("failed to unmarshal resource_snapshot: %w", err)
			}
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &entry.Metadata); err != nil {
				return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
			}
		}

		entries = append(entries, &entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating audit log rows: %w", err)
	}

	return entries, nil
}

// Count returns the total number of audit logs matching the filters.
func (r *PostgresAuditRepository) Count(ctx context.Context, filters audit.AuditFilters) (int64, error) {
	query := "SELECT COUNT(*) FROM audit_logs WHERE tenant_id = $1"
	args := []interface{}{filters.TenantID}
	paramCount := 1

	// Apply filters
	if filters.ActorUserID != nil {
		paramCount++
		query += fmt.Sprintf(" AND actor_user_id = $%d", paramCount)
		args = append(args, *filters.ActorUserID)
	}

	if filters.Action != nil {
		paramCount++
		query += fmt.Sprintf(" AND action = $%d", paramCount)
		args = append(args, *filters.Action)
	}

	if filters.ResourceType != nil {
		paramCount++
		query += fmt.Sprintf(" AND resource_type = $%d", paramCount)
		args = append(args, *filters.ResourceType)
	}

	if filters.ResourceID != nil {
		paramCount++
		query += fmt.Sprintf(" AND resource_id = $%d", paramCount)
		args = append(args, *filters.ResourceID)
	}

	if filters.StartTime != nil {
		paramCount++
		query += fmt.Sprintf(" AND timestamp >= $%d", paramCount)
		args = append(args, *filters.StartTime)
	}

	if filters.EndTime != nil {
		paramCount++
		query += fmt.Sprintf(" AND timestamp <= $%d", paramCount)
		args = append(args, *filters.EndTime)
	}

	var count int64
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count audit logs: %w", err)
	}

	return count, nil
}
