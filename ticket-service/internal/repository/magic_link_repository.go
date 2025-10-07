package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/oneops/ticket-service/internal/domain/auth"
)

var (
	// ErrMagicLinkNotFound is returned when a magic link is not found
	ErrMagicLinkNotFound = errors.New("magic link not found")
	// ErrMagicLinkAlreadyUsed is returned when a magic link has already been used
	ErrMagicLinkAlreadyUsed = errors.New("magic link already used")
	// ErrMagicLinkExpired is returned when a magic link has expired
	ErrMagicLinkExpired = errors.New("magic link expired")
)

// MagicLinkRepository defines the interface for magic link persistence
type MagicLinkRepository interface {
	Create(ctx context.Context, link *auth.MagicLink) error
	FindByToken(ctx context.Context, tokenHash string, tenantID uuid.UUID) (*auth.MagicLink, error)
	FindByID(ctx context.Context, linkID uuid.UUID, tenantID uuid.UUID) (*auth.MagicLink, error)
	MarkUsed(ctx context.Context, linkID uuid.UUID) error
	DeleteExpired(ctx context.Context) (int64, error)
}

// PostgresMagicLinkRepository implements MagicLinkRepository using PostgreSQL
type PostgresMagicLinkRepository struct {
	db *sql.DB
}

// NewPostgresMagicLinkRepository creates a new PostgreSQL magic link repository
func NewPostgresMagicLinkRepository(db *sql.DB) *PostgresMagicLinkRepository {
	return &PostgresMagicLinkRepository{db: db}
}

// Create inserts a new magic link into the database
func (r *PostgresMagicLinkRepository) Create(ctx context.Context, link *auth.MagicLink) error {
	query := `
		INSERT INTO magic_links (
			link_id, user_id, tenant_id, token_hash,
			expires_at, ip_address, user_agent, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		link.LinkID,
		link.UserID,
		link.TenantID,
		link.TokenHash,
		link.ExpiresAt,
		link.IPAddress,
		link.UserAgent,
		link.CreatedAt,
	)

	if err != nil {
		return err
	}

	return nil
}

// FindByToken retrieves a magic link by its token hash and tenant ID
func (r *PostgresMagicLinkRepository) FindByToken(ctx context.Context, tokenHash string, tenantID uuid.UUID) (*auth.MagicLink, error) {
	query := `
		SELECT
			link_id, user_id, tenant_id, token_hash,
			expires_at, used_at, ip_address, user_agent, created_at
		FROM magic_links
		WHERE token_hash = $1 AND tenant_id = $2
	`

	var link auth.MagicLink
	var usedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, tokenHash, tenantID).Scan(
		&link.LinkID,
		&link.UserID,
		&link.TenantID,
		&link.TokenHash,
		&link.ExpiresAt,
		&usedAt,
		&link.IPAddress,
		&link.UserAgent,
		&link.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrMagicLinkNotFound
		}
		return nil, err
	}

	if usedAt.Valid {
		link.UsedAt = &usedAt.Time
	}

	return &link, nil
}

// FindByID retrieves a magic link by its ID and tenant ID
func (r *PostgresMagicLinkRepository) FindByID(ctx context.Context, linkID uuid.UUID, tenantID uuid.UUID) (*auth.MagicLink, error) {
	query := `
		SELECT
			link_id, user_id, tenant_id, token_hash,
			expires_at, used_at, ip_address, user_agent, created_at
		FROM magic_links
		WHERE link_id = $1 AND tenant_id = $2
	`

	var link auth.MagicLink
	var usedAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, linkID, tenantID).Scan(
		&link.LinkID,
		&link.UserID,
		&link.TenantID,
		&link.TokenHash,
		&link.ExpiresAt,
		&usedAt,
		&link.IPAddress,
		&link.UserAgent,
		&link.CreatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrMagicLinkNotFound
		}
		return nil, err
	}

	if usedAt.Valid {
		link.UsedAt = &usedAt.Time
	}

	return &link, nil
}

// MarkUsed marks a magic link as used
func (r *PostgresMagicLinkRepository) MarkUsed(ctx context.Context, linkID uuid.UUID) error {
	query := `
		UPDATE magic_links
		SET used_at = $1
		WHERE link_id = $2 AND used_at IS NULL
	`

	result, err := r.db.ExecContext(ctx, query, time.Now(), linkID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrMagicLinkAlreadyUsed
	}

	return nil
}

// DeleteExpired deletes all expired magic links
func (r *PostgresMagicLinkRepository) DeleteExpired(ctx context.Context) (int64, error) {
	query := `
		DELETE FROM magic_links
		WHERE expires_at < $1
	`

	result, err := r.db.ExecContext(ctx, query, time.Now())
	if err != nil {
		return 0, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rowsAffected, nil
}
