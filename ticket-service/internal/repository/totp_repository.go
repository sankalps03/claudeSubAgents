package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/oneops/ticket-service/internal/domain/auth"
)

var (
	// ErrTOTPNotFound is returned when a TOTP credential is not found
	ErrTOTPNotFound = errors.New("TOTP credential not found")
	// ErrTOTPAlreadyExists is returned when a user already has TOTP enabled
	ErrTOTPAlreadyExists = errors.New("TOTP already enabled for user")
)

// TOTPRepository defines the interface for TOTP credential persistence
type TOTPRepository interface {
	Create(ctx context.Context, totp *auth.TOTP) error
	FindByUserID(ctx context.Context, userID uuid.UUID, tenantID uuid.UUID) (*auth.TOTP, error)
	Update(ctx context.Context, totp *auth.TOTP) error
	Delete(ctx context.Context, totpID uuid.UUID, tenantID uuid.UUID) error
	MarkUsed(ctx context.Context, totpID uuid.UUID) error
}

// PostgresTOTPRepository implements TOTPRepository using PostgreSQL
type PostgresTOTPRepository struct {
	db *sql.DB
}

// NewPostgresTOTPRepository creates a new PostgreSQL TOTP repository
func NewPostgresTOTPRepository(db *sql.DB) *PostgresTOTPRepository {
	return &PostgresTOTPRepository{db: db}
}

// Create inserts a new TOTP credential into the database
func (r *PostgresTOTPRepository) Create(ctx context.Context, totp *auth.TOTP) error {
	// Check if user already has TOTP enabled
	existing, err := r.FindByUserID(ctx, totp.UserID, totp.TenantID)
	if err == nil && existing != nil {
		return ErrTOTPAlreadyExists
	}

	// Serialize backup codes to JSONB
	backupCodesJSON, err := json.Marshal(totp.BackupCodes)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO credentials (
			credential_id, user_id, tenant_id, credential_type,
			secret_key, backup_codes, is_verified, created_at, updated_at
		) VALUES ($1, $2, $3, 'totp', $4, $5, $6, $7, $8)
	`

	_, err = r.db.ExecContext(
		ctx,
		query,
		totp.TOTPID,
		totp.UserID,
		totp.TenantID,
		totp.SecretKey,
		backupCodesJSON,
		totp.IsVerified,
		totp.CreatedAt,
		totp.UpdatedAt,
	)

	return err
}

// FindByUserID retrieves a TOTP credential by user ID and tenant ID
func (r *PostgresTOTPRepository) FindByUserID(ctx context.Context, userID uuid.UUID, tenantID uuid.UUID) (*auth.TOTP, error) {
	query := `
		SELECT
			credential_id, user_id, tenant_id, secret_key,
			backup_codes, is_verified, last_used_at, created_at, updated_at
		FROM credentials
		WHERE user_id = $1 AND tenant_id = $2 AND credential_type = 'totp'
	`

	var totp auth.TOTP
	var backupCodesJSON []byte
	var lastUsedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, userID, tenantID).Scan(
		&totp.TOTPID,
		&totp.UserID,
		&totp.TenantID,
		&totp.SecretKey,
		&backupCodesJSON,
		&totp.IsVerified,
		&lastUsedAt,
		&totp.CreatedAt,
		&totp.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrTOTPNotFound
		}
		return nil, err
	}

	if lastUsedAt.Valid {
		totp.LastUsedAt = &lastUsedAt.Time
	}

	// Deserialize backup codes
	if len(backupCodesJSON) > 0 {
		if err := json.Unmarshal(backupCodesJSON, &totp.BackupCodes); err != nil {
			return nil, err
		}
	}

	return &totp, nil
}

// Update updates an existing TOTP credential
func (r *PostgresTOTPRepository) Update(ctx context.Context, totp *auth.TOTP) error {
	backupCodesJSON, err := json.Marshal(totp.BackupCodes)
	if err != nil {
		return err
	}

	query := `
		UPDATE credentials
		SET secret_key = $1, backup_codes = $2, is_verified = $3,
		    last_used_at = $4, updated_at = $5
		WHERE credential_id = $6 AND tenant_id = $7 AND credential_type = 'totp'
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		totp.SecretKey,
		backupCodesJSON,
		totp.IsVerified,
		totp.LastUsedAt,
		totp.UpdatedAt,
		totp.TOTPID,
		totp.TenantID,
	)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrTOTPNotFound
	}

	return nil
}

// Delete removes a TOTP credential
func (r *PostgresTOTPRepository) Delete(ctx context.Context, totpID uuid.UUID, tenantID uuid.UUID) error {
	query := `
		DELETE FROM credentials
		WHERE credential_id = $1 AND tenant_id = $2 AND credential_type = 'totp'
	`

	result, err := r.db.ExecContext(ctx, query, totpID, tenantID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrTOTPNotFound
	}

	return nil
}

// MarkUsed updates the last used timestamp
func (r *PostgresTOTPRepository) MarkUsed(ctx context.Context, totpID uuid.UUID) error {
	query := `
		UPDATE credentials
		SET last_used_at = $1, updated_at = $2
		WHERE credential_id = $3 AND credential_type = 'totp'
	`

	_, err := r.db.ExecContext(ctx, query, time.Now(), time.Now(), totpID)
	return err
}
