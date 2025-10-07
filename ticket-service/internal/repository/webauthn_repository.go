package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/google/uuid"
	"github.com/oneops/ticket-service/internal/domain/auth"
)

var (
	// ErrWebAuthnNotFound is returned when a WebAuthn credential is not found
	ErrWebAuthnNotFound = errors.New("WebAuthn credential not found")
	// ErrWebAuthnDuplicateCredential is returned when credential ID already exists
	ErrWebAuthnDuplicateCredential = errors.New("WebAuthn credential already exists")
)

// WebAuthnRepository defines the interface for WebAuthn credential persistence
type WebAuthnRepository interface {
	Create(ctx context.Context, cred *auth.WebAuthnCredential) error
	FindByCredentialID(ctx context.Context, credentialID []byte, tenantID uuid.UUID) (*auth.WebAuthnCredential, error)
	FindByUserID(ctx context.Context, userID uuid.UUID, tenantID uuid.UUID) ([]*auth.WebAuthnCredential, error)
	Update(ctx context.Context, cred *auth.WebAuthnCredential) error
	Delete(ctx context.Context, credentialID uuid.UUID, tenantID uuid.UUID) error
	MarkUsed(ctx context.Context, credentialID uuid.UUID, signCount uint32) error
}

// PostgresWebAuthnRepository implements WebAuthnRepository using PostgreSQL
type PostgresWebAuthnRepository struct {
	db *sql.DB
}

// NewPostgresWebAuthnRepository creates a new PostgreSQL WebAuthn repository
func NewPostgresWebAuthnRepository(db *sql.DB) *PostgresWebAuthnRepository {
	return &PostgresWebAuthnRepository{db: db}
}

// Create inserts a new WebAuthn credential into the database
func (r *PostgresWebAuthnRepository) Create(ctx context.Context, cred *auth.WebAuthnCredential) error {
	// Serialize transport to JSON
	transportJSON, err := json.Marshal(cred.Transport)
	if err != nil {
		return err
	}

	// Prepare metadata as JSONB
	metadata := map[string]interface{}{
		"device_name": cred.DeviceName,
		"attachment":  string(cred.Attachment),
		"transport":   cred.Transport,
		"aaguid":      cred.AAGuid,
	}
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return err
	}

	query := `
		INSERT INTO credentials (
			credential_id, user_id, tenant_id, credential_type,
			credential_data, public_key, sign_count, clone_warning,
			metadata, is_verified, created_at, updated_at
		) VALUES ($1, $2, $3, 'webauthn', $4, $5, $6, $7, $8, $9, $10, $11)
	`

	_, err = r.db.ExecContext(
		ctx,
		query,
		cred.CredentialID,
		cred.UserID,
		cred.TenantID,
		cred.CredentialData, // Encrypted credential data
		transportJSON,       // Use public_key field for transport
		cred.SignCount,
		cred.CloneWarning,
		metadataJSON,
		cred.IsVerified,
		cred.CreatedAt,
		cred.UpdatedAt,
	)

	return err
}

// FindByCredentialID retrieves a WebAuthn credential by its credential ID
func (r *PostgresWebAuthnRepository) FindByCredentialID(ctx context.Context, credentialID []byte, tenantID uuid.UUID) (*auth.WebAuthnCredential, error) {
	query := `
		SELECT
			credential_id, user_id, tenant_id, credential_data,
			public_key, sign_count, clone_warning, metadata,
			is_verified, last_used_at, created_at, updated_at
		FROM credentials
		WHERE credential_data = $1 AND tenant_id = $2 AND credential_type = 'webauthn'
	`

	var cred auth.WebAuthnCredential
	var transportJSON []byte
	var metadataJSON []byte
	var lastUsedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, credentialID, tenantID).Scan(
		&cred.CredentialID,
		&cred.UserID,
		&cred.TenantID,
		&cred.CredentialData,
		&transportJSON,
		&cred.SignCount,
		&cred.CloneWarning,
		&metadataJSON,
		&cred.IsVerified,
		&lastUsedAt,
		&cred.CreatedAt,
		&cred.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrWebAuthnNotFound
		}
		return nil, err
	}

	if lastUsedAt.Valid {
		cred.LastUsedAt = &lastUsedAt.Time
	}

	// Deserialize transport
	if len(transportJSON) > 0 {
		if err := json.Unmarshal(transportJSON, &cred.Transport); err != nil {
			return nil, err
		}
	}

	// Deserialize metadata
	if len(metadataJSON) > 0 {
		var metadata map[string]interface{}
		if err := json.Unmarshal(metadataJSON, &metadata); err != nil {
			return nil, err
		}

		if deviceName, ok := metadata["device_name"].(string); ok {
			cred.DeviceName = deviceName
		}
		if attachment, ok := metadata["attachment"].(string); ok {
			cred.Attachment = protocol.AuthenticatorAttachment(attachment)
		}
		if aaguid, ok := metadata["aaguid"].([]byte); ok {
			cred.AAGuid = aaguid
		}
	}

	return &cred, nil
}

// FindByUserID retrieves all WebAuthn credentials for a user
func (r *PostgresWebAuthnRepository) FindByUserID(ctx context.Context, userID uuid.UUID, tenantID uuid.UUID) ([]*auth.WebAuthnCredential, error) {
	query := `
		SELECT
			credential_id, user_id, tenant_id, credential_data,
			public_key, sign_count, clone_warning, metadata,
			is_verified, last_used_at, created_at, updated_at
		FROM credentials
		WHERE user_id = $1 AND tenant_id = $2 AND credential_type = 'webauthn'
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, userID, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var credentials []*auth.WebAuthnCredential

	for rows.Next() {
		var cred auth.WebAuthnCredential
		var transportJSON []byte
		var metadataJSON []byte
		var lastUsedAt sql.NullTime

		err := rows.Scan(
			&cred.CredentialID,
			&cred.UserID,
			&cred.TenantID,
			&cred.CredentialData,
			&transportJSON,
			&cred.SignCount,
			&cred.CloneWarning,
			&metadataJSON,
			&cred.IsVerified,
			&lastUsedAt,
			&cred.CreatedAt,
			&cred.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		if lastUsedAt.Valid {
			cred.LastUsedAt = &lastUsedAt.Time
		}

		// Deserialize transport
		if len(transportJSON) > 0 {
			if err := json.Unmarshal(transportJSON, &cred.Transport); err != nil {
				continue // Skip invalid credentials
			}
		}

		// Deserialize metadata
		if len(metadataJSON) > 0 {
			var metadata map[string]interface{}
			if err := json.Unmarshal(metadataJSON, &metadata); err == nil {
				if deviceName, ok := metadata["device_name"].(string); ok {
					cred.DeviceName = deviceName
				}
				if attachment, ok := metadata["attachment"].(string); ok {
					cred.Attachment = protocol.AuthenticatorAttachment(attachment)
				}
			}
		}

		credentials = append(credentials, &cred)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return credentials, nil
}

// Update updates an existing WebAuthn credential
func (r *PostgresWebAuthnRepository) Update(ctx context.Context, cred *auth.WebAuthnCredential) error {
	// Serialize transport
	transportJSON, err := json.Marshal(cred.Transport)
	if err != nil {
		return err
	}

	// Prepare metadata
	metadata := map[string]interface{}{
		"device_name": cred.DeviceName,
		"attachment":  string(cred.Attachment),
		"transport":   cred.Transport,
		"aaguid":      cred.AAGuid,
	}
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return err
	}

	query := `
		UPDATE credentials
		SET credential_data = $1, public_key = $2, sign_count = $3,
		    clone_warning = $4, metadata = $5, is_verified = $6,
		    last_used_at = $7, updated_at = $8
		WHERE credential_id = $9 AND tenant_id = $10 AND credential_type = 'webauthn'
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		cred.CredentialData,
		transportJSON,
		cred.SignCount,
		cred.CloneWarning,
		metadataJSON,
		cred.IsVerified,
		cred.LastUsedAt,
		cred.UpdatedAt,
		cred.CredentialID,
		cred.TenantID,
	)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrWebAuthnNotFound
	}

	return nil
}

// Delete removes a WebAuthn credential
func (r *PostgresWebAuthnRepository) Delete(ctx context.Context, credentialID uuid.UUID, tenantID uuid.UUID) error {
	query := `
		DELETE FROM credentials
		WHERE credential_id = $1 AND tenant_id = $2 AND credential_type = 'webauthn'
	`

	result, err := r.db.ExecContext(ctx, query, credentialID, tenantID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrWebAuthnNotFound
	}

	return nil
}

// MarkUsed updates the last used timestamp and sign count
func (r *PostgresWebAuthnRepository) MarkUsed(ctx context.Context, credentialID uuid.UUID, signCount uint32) error {
	query := `
		UPDATE credentials
		SET last_used_at = $1, sign_count = $2, updated_at = $3
		WHERE credential_id = $4 AND credential_type = 'webauthn'
	`

	_, err := r.db.ExecContext(ctx, query, time.Now(), signCount, time.Now(), credentialID)
	return err
}
