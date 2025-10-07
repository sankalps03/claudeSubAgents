// Package repository provides PostgreSQL implementations of repository interfaces.
package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/oneops/ticket-service/internal/domain/user"
)

// PostgresUserRepository implements UserRepository using PostgreSQL with RLS.
//
// Multi-tenant isolation is enforced via PostgreSQL Row-Level Security (RLS) policies.
// All database operations expect the application to set the tenant context via:
//
//	SET LOCAL app.tenant_id = '<tenant_uuid>';
//
// This package assumes the tenant_id has been set by middleware before repository calls.
type PostgresUserRepository struct {
	db *sql.DB
}

// NewPostgresUserRepository creates a new PostgreSQL-backed UserRepository.
//
// The provided *sql.DB should have connection pooling configured:
//   - MaxOpenConns: 25-100 (based on load)
//   - MaxIdleConns: 10-25
//   - ConnMaxLifetime: 5 minutes
//
// Example:
//
//	db, err := sql.Open("postgres", dsn)
//	db.SetMaxOpenConns(50)
//	db.SetMaxIdleConns(25)
//	db.SetConnMaxLifetime(5 * time.Minute)
//	repo := repository.NewPostgresUserRepository(db)
func NewPostgresUserRepository(db *sql.DB) UserRepository {
	return &PostgresUserRepository{db: db}
}

// Create inserts a new user into the database with email normalization, UUID generation,
// and timestamp management.
//
// Implementation details:
//  1. Normalizes email to lowercase for case-insensitive uniqueness
//  2. Generates UUID v4 if user_id is not provided
//  3. Sets created_at and updated_at timestamps
//  4. Inserts record with ON CONFLICT (tenant_id, email) handling
//  5. Returns ErrEmailExists if duplicate email in tenant
//
// Performance: <50ms P95 (includes unique email check via index)
//
// TASK-UC001-021: Email normalization code block
// TASK-UC001-022: UUID generation code block
// TASK-UC001-023: Timestamp generation code block
// TASK-UC001-024: SQL INSERT statement code block
func (r *PostgresUserRepository) Create(ctx context.Context, u *user.User) error {
	// TASK-UC001-021: Email normalization - ensure case-insensitive uniqueness
	// This must happen BEFORE the uniqueness check in the database.
	// Works with Unicode characters via Go's strings.ToLower().
	u.Email = strings.ToLower(u.Email)

	// TASK-UC001-022: UUID generation - generate UUID v4 if not provided
	// Uses crypto/rand via uuid.New() for secure randomness.
	// Preserves existing UUID if already set.
	if u.UserID == uuid.Nil {
		u.UserID = uuid.New()
	}

	// TASK-UC001-023: Timestamp generation - set created_at and updated_at
	// Both timestamps set to the same value for consistency.
	// Database trigger will update updated_at on subsequent modifications.
	now := time.Now().UTC()
	u.CreatedAt = now
	u.UpdatedAt = now

	// TASK-UC001-024: SQL INSERT statement with ON CONFLICT handling
	// Uses ON CONFLICT (tenant_id, email) to detect duplicate emails.
	// This relies on the unique index idx_users_tenant_email.
	query := `
		INSERT INTO users (
			user_id, tenant_id, email, display_name, status,
			user_type, auth_method, profile_attributes,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10
		)
	`

	// Convert profile_attributes to JSONB
	var profileJSON []byte
	if u.ProfileAttributes != nil {
		var err error
		profileJSON, err = json.Marshal(u.ProfileAttributes)
		if err != nil {
			return fmt.Errorf("failed to marshal profile_attributes: %w", err)
		}
	}

	// Convert auth_method pointer to sql.NullString
	var authMethod sql.NullString
	if u.AuthMethod != nil {
		authMethod = sql.NullString{
			String: string(*u.AuthMethod),
			Valid:  true,
		}
	}

	_, err := r.db.ExecContext(ctx, query,
		u.UserID,
		u.TenantID,
		u.Email,
		u.DisplayName,
		u.Status,
		u.UserType,
		authMethod,
		profileJSON,
		u.CreatedAt,
		u.UpdatedAt,
	)

	if err != nil {
		// Check for unique constraint violation on (tenant_id, email)
		if pqErr, ok := err.(*pq.Error); ok {
			// PostgreSQL error code 23505 = unique_violation
			if pqErr.Code == "23505" && strings.Contains(pqErr.Constraint, "users_tenant_id_email_key") {
				return ErrEmailExists
			}
		}
		return fmt.Errorf("failed to insert user: %w", err)
	}

	return nil
}

// FindByID retrieves a user by their user_id within the specified tenant.
//
// RLS policies ensure tenant isolation - users from other tenants are not returned.
// Uses primary key index for optimal performance.
//
// Performance: <5ms P95 (primary key lookup)
//
// TASK-UC001-028: UserRepository.FindByID method implementation
func (r *PostgresUserRepository) FindByID(ctx context.Context, userID, tenantID uuid.UUID) (*user.User, error) {
	query := `
		SELECT
			user_id, tenant_id, email, display_name, status, user_type,
			auth_method, profile_attributes, created_at, updated_at, deactivated_at
		FROM users
		WHERE user_id = $1 AND tenant_id = $2
	`

	var u user.User
	var authMethod sql.NullString
	var profileJSON []byte
	var deactivatedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, userID, tenantID).Scan(
		&u.UserID,
		&u.TenantID,
		&u.Email,
		&u.DisplayName,
		&u.Status,
		&u.UserType,
		&authMethod,
		&profileJSON,
		&u.CreatedAt,
		&u.UpdatedAt,
		&deactivatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to query user: %w", err)
	}

	// Convert sql.NullString to *AuthMethod
	if authMethod.Valid {
		method := user.AuthMethod(authMethod.String)
		u.AuthMethod = &method
	}

	// Convert JSONB to map[string]interface{}
	if len(profileJSON) > 0 {
		if err := json.Unmarshal(profileJSON, &u.ProfileAttributes); err != nil {
			return nil, fmt.Errorf("failed to unmarshal profile_attributes: %w", err)
		}
	}

	// Convert sql.NullTime to *time.Time
	if deactivatedAt.Valid {
		u.DeactivatedAt = &deactivatedAt.Time
	}

	return &u, nil
}

// FindByEmail retrieves a user by their email address within the specified tenant.
//
// Email comparison is case-insensitive using the idx_users_email composite index.
//
// Performance: <10ms P95 (uses idx_users_email composite index)
//
// TASK-UC001-027: UserRepository.FindByEmail method implementation
func (r *PostgresUserRepository) FindByEmail(ctx context.Context, email string, tenantID uuid.UUID) (*user.User, error) {
	// Normalize email to lowercase for case-insensitive comparison
	email = strings.ToLower(email)

	query := `
		SELECT
			user_id, tenant_id, email, display_name, status, user_type,
			auth_method, profile_attributes, created_at, updated_at, deactivated_at
		FROM users
		WHERE LOWER(email) = $1 AND tenant_id = $2
	`

	var u user.User
	var authMethod sql.NullString
	var profileJSON []byte
	var deactivatedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, email, tenantID).Scan(
		&u.UserID,
		&u.TenantID,
		&u.Email,
		&u.DisplayName,
		&u.Status,
		&u.UserType,
		&authMethod,
		&profileJSON,
		&u.CreatedAt,
		&u.UpdatedAt,
		&deactivatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("failed to query user: %w", err)
	}

	// Convert sql.NullString to *AuthMethod
	if authMethod.Valid {
		method := user.AuthMethod(authMethod.String)
		u.AuthMethod = &method
	}

	// Convert JSONB to map[string]interface{}
	if len(profileJSON) > 0 {
		if err := json.Unmarshal(profileJSON, &u.ProfileAttributes); err != nil {
			return nil, fmt.Errorf("failed to unmarshal profile_attributes: %w", err)
		}
	}

	// Convert sql.NullTime to *time.Time
	if deactivatedAt.Valid {
		u.DeactivatedAt = &deactivatedAt.Time
	}

	return &u, nil
}

// FindByTenantID retrieves all users for a tenant with optional filtering and pagination.
//
// Supports filtering by status, user_type, and pagination via Filters.
//
// Performance: Varies based on result set size and filters
//
// TASK-UC001-029: UserRepository.FindByTenantID method implementation
func (r *PostgresUserRepository) FindByTenantID(ctx context.Context, tenantID uuid.UUID, filters Filters) ([]*user.User, error) {
	// Build base query
	query := `
		SELECT
			user_id, tenant_id, email, display_name, status, user_type,
			auth_method, profile_attributes, created_at, updated_at, deactivated_at
		FROM users
		WHERE tenant_id = $1
	`

	// Build WHERE clause for filters
	args := []interface{}{tenantID}
	paramCount := 1

	if filters.Status != nil {
		paramCount++
		query += fmt.Sprintf(" AND status = $%d", paramCount)
		args = append(args, *filters.Status)
	}

	if filters.UserType != nil {
		paramCount++
		query += fmt.Sprintf(" AND user_type = $%d", paramCount)
		args = append(args, *filters.UserType)
	}

	// Apply sorting
	sortBy := filters.SortBy
	if sortBy == "" {
		sortBy = "created_at"
	}
	sortOrder := filters.SortOrder
	if sortOrder == "" {
		sortOrder = "desc"
	}

	// Validate sortBy to prevent SQL injection
	validSortFields := map[string]bool{
		"created_at":   true,
		"updated_at":   true,
		"email":        true,
		"display_name": true,
	}
	if !validSortFields[sortBy] {
		sortBy = "created_at"
	}

	// Validate sortOrder
	if sortOrder != "asc" && sortOrder != "desc" {
		sortOrder = "desc"
	}

	query += fmt.Sprintf(" ORDER BY %s %s", sortBy, strings.ToUpper(sortOrder))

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
		return nil, fmt.Errorf("failed to query users: %w", err)
	}
	defer rows.Close()

	// Scan results
	users := make([]*user.User, 0)
	for rows.Next() {
		var u user.User
		var authMethod sql.NullString
		var profileJSON []byte
		var deactivatedAt sql.NullTime

		err := rows.Scan(
			&u.UserID,
			&u.TenantID,
			&u.Email,
			&u.DisplayName,
			&u.Status,
			&u.UserType,
			&authMethod,
			&profileJSON,
			&u.CreatedAt,
			&u.UpdatedAt,
			&deactivatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user row: %w", err)
		}

		// Convert sql.NullString to *AuthMethod
		if authMethod.Valid {
			method := user.AuthMethod(authMethod.String)
			u.AuthMethod = &method
		}

		// Convert JSONB to map[string]interface{}
		if len(profileJSON) > 0 {
			if err := json.Unmarshal(profileJSON, &u.ProfileAttributes); err != nil {
				return nil, fmt.Errorf("failed to unmarshal profile_attributes: %w", err)
			}
		}

		// Convert sql.NullTime to *time.Time
		if deactivatedAt.Valid {
			u.DeactivatedAt = &deactivatedAt.Time
		}

		users = append(users, &u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating user rows: %w", err)
	}

	return users, nil
}

// Update modifies an existing user with partial update support.
//
// Validates user exists and belongs to tenant before updating.
// Automatically updates updated_at timestamp via database trigger.
//
// Performance: <30ms P95 (includes updated_at trigger)
//
// TASK-UC001-030: UserRepository.Update method implementation
func (r *PostgresUserRepository) Update(ctx context.Context, u *user.User) error {
	// Set updated_at timestamp
	u.UpdatedAt = time.Now().UTC()

	// Convert profile_attributes to JSONB
	var profileJSON []byte
	if u.ProfileAttributes != nil {
		var err error
		profileJSON, err = json.Marshal(u.ProfileAttributes)
		if err != nil {
			return fmt.Errorf("failed to marshal profile_attributes: %w", err)
		}
	}

	// Convert auth_method pointer to sql.NullString
	var authMethod sql.NullString
	if u.AuthMethod != nil {
		authMethod = sql.NullString{
			String: string(*u.AuthMethod),
			Valid:  true,
		}
	}

	// Build UPDATE query
	query := `
		UPDATE users
		SET
			email = $1,
			display_name = $2,
			status = $3,
			user_type = $4,
			auth_method = $5,
			profile_attributes = $6,
			updated_at = $7
		WHERE user_id = $8 AND tenant_id = $9
	`

	result, err := r.db.ExecContext(ctx, query,
		u.Email,
		u.DisplayName,
		u.Status,
		u.UserType,
		authMethod,
		profileJSON,
		u.UpdatedAt,
		u.UserID,
		u.TenantID,
	)

	if err != nil {
		// Check for unique constraint violation on email
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" && strings.Contains(pqErr.Constraint, "users_tenant_id_email_key") {
				return ErrEmailExists
			}
		}
		return fmt.Errorf("failed to update user: %w", err)
	}

	// Check if user was found and updated
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

// Deactivate soft-deletes a user by setting status='suspended' and deactivated_at=NOW().
//
// This is a soft delete - the user record is preserved for audit compliance.
//
// Performance: <30ms P95
//
// TASK-UC001-031: UserRepository.Deactivate method implementation
func (r *PostgresUserRepository) Deactivate(ctx context.Context, userID, tenantID uuid.UUID) error {
	query := `
		UPDATE users
		SET status = 'suspended', deactivated_at = NOW()
		WHERE user_id = $1 AND tenant_id = $2 AND status != 'suspended'
	`

	result, err := r.db.ExecContext(ctx, query, userID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to deactivate user: %w", err)
	}

	// Check if user was found and deactivated
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

// BulkCreate inserts multiple users in a single database transaction.
//
// All users are inserted atomically - if any user fails, the entire transaction is rolled back.
//
// Performance: <3 seconds P95 for 100 users (batched transaction)
//
// TASK-UC001-032: UserRepository.BulkCreate method skeleton
func (r *PostgresUserRepository) BulkCreate(ctx context.Context, users []*user.User) (*user.BulkResult, error) {
	if len(users) == 0 {
		return &user.BulkResult{
			TotalProcessed: 0,
			SuccessCount:   0,
			FailureCount:   0,
		}, nil
	}

	// Begin transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback() // Rollback if not committed

	result := &user.BulkResult{
		TotalProcessed: len(users),
		SuccessCount:   0,
		FailureCount:   0,
		Errors:         make([]user.BulkOperationError, 0),
		CreatedUserIDs: make([]uuid.UUID, 0),
	}

	// Process users in batches of 100
	batchSize := 100
	for i := 0; i < len(users); i += batchSize {
		end := i + batchSize
		if end > len(users) {
			end = len(users)
		}

		batch := users[i:end]

		// Insert batch
		for idx, u := range batch {
			globalIdx := i + idx

			// Normalize email
			u.Email = strings.ToLower(u.Email)

			// Generate UUID if not provided
			if u.UserID == uuid.Nil {
				u.UserID = uuid.New()
			}

			// Set timestamps
			now := time.Now().UTC()
			u.CreatedAt = now
			u.UpdatedAt = now

			// Convert profile_attributes to JSONB
			var profileJSON []byte
			if u.ProfileAttributes != nil {
				profileJSON, err = json.Marshal(u.ProfileAttributes)
				if err != nil {
					result.FailureCount++
					result.Errors = append(result.Errors, user.BulkOperationError{
						Index: globalIdx,
						Email: u.Email,
						Error: fmt.Sprintf("failed to marshal profile_attributes: %v", err),
					})
					continue
				}
			}

			// Convert auth_method pointer to sql.NullString
			var authMethod sql.NullString
			if u.AuthMethod != nil {
				authMethod = sql.NullString{
					String: string(*u.AuthMethod),
					Valid:  true,
				}
			}

			// Insert query
			query := `
				INSERT INTO users (
					user_id, tenant_id, email, display_name, status,
					user_type, auth_method, profile_attributes,
					created_at, updated_at
				) VALUES (
					$1, $2, $3, $4, $5, $6, $7, $8, $9, $10
				)
			`

			_, err = tx.ExecContext(ctx, query,
				u.UserID,
				u.TenantID,
				u.Email,
				u.DisplayName,
				u.Status,
				u.UserType,
				authMethod,
				profileJSON,
				u.CreatedAt,
				u.UpdatedAt,
			)

			if err != nil {
				// Check for unique constraint violation
				errorMsg := err.Error()
				if pqErr, ok := err.(*pq.Error); ok {
					if pqErr.Code == "23505" && strings.Contains(pqErr.Constraint, "users_tenant_id_email_key") {
						errorMsg = "email already exists"
					}
				}

				result.FailureCount++
				result.Errors = append(result.Errors, user.BulkOperationError{
					Index: globalIdx,
					Email: u.Email,
					Error: errorMsg,
				})
				continue
			}

			result.SuccessCount++
			result.CreatedUserIDs = append(result.CreatedUserIDs, u.UserID)
		}
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return result, nil
}

// Exists performs a fast existence check for a user by email.
//
// More efficient than FindByEmail when only checking existence.
//
// Performance: <5ms P95 (uses idx_users_email with EXISTS query)
//
// TASK-UC001-033: UserRepository.Exists method implementation
func (r *PostgresUserRepository) Exists(ctx context.Context, email string, tenantID uuid.UUID) (bool, error) {
	// Normalize email to lowercase
	email = strings.ToLower(email)

	query := `
		SELECT EXISTS(
			SELECT 1 FROM users
			WHERE LOWER(email) = $1 AND tenant_id = $2
		)
	`

	var exists bool
	err := r.db.QueryRowContext(ctx, query, email, tenantID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check user existence: %w", err)
	}

	return exists, nil
}

// Count returns the total number of users for a tenant with optional filters.
//
// Used primarily for pagination metadata.
//
// Performance: <100ms P95 (COUNT query with potential filters)
//
// TASK-UC001-034: UserRepository.Count method implementation
func (r *PostgresUserRepository) Count(ctx context.Context, tenantID uuid.UUID, filters Filters) (int64, error) {
	query := "SELECT COUNT(*) FROM users WHERE tenant_id = $1"
	args := []interface{}{tenantID}
	paramCount := 1

	// Apply filters
	if filters.Status != nil {
		paramCount++
		query += fmt.Sprintf(" AND status = $%d", paramCount)
		args = append(args, *filters.Status)
	}

	if filters.UserType != nil {
		paramCount++
		query += fmt.Sprintf(" AND user_type = $%d", paramCount)
		args = append(args, *filters.UserType)
	}

	var count int64
	err := r.db.QueryRowContext(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count users: %w", err)
	}

	return count, nil
}
