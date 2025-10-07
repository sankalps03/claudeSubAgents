package auth

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/oneops/ticket-service/internal/domain/auth"
	"github.com/oneops/ticket-service/internal/repository"
	"github.com/oneops/ticket-service/pkg/crypto"
)

var (
	// ErrInvalidUserID is returned when the user ID is invalid
	ErrInvalidUserID = errors.New("invalid user ID")
	// ErrInvalidToken is returned when the token is invalid
	ErrInvalidToken = errors.New("invalid token")
	// ErrTokenExpired is returned when the token has expired
	ErrTokenExpired = errors.New("token expired")
	// ErrTokenAlreadyUsed is returned when the token has already been used
	ErrTokenAlreadyUsed = errors.New("token already used")
)

// MagicLinkProvider handles magic link generation and validation
type MagicLinkProvider struct {
	repo          repository.MagicLinkRepository
	cryptoService *crypto.CryptoService
	ttl           time.Duration
}

// NewMagicLinkProvider creates a new magic link provider
func NewMagicLinkProvider(
	repo repository.MagicLinkRepository,
	cryptoService *crypto.CryptoService,
	ttl time.Duration,
) *MagicLinkProvider {
	return &MagicLinkProvider{
		repo:          repo,
		cryptoService: cryptoService,
		ttl:           ttl,
	}
}

// GenerateToken generates a new magic link token for a user
// Returns: plaintext token (base64url), link ID, expiry time, error
func (p *MagicLinkProvider) GenerateToken(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	email string,
	ipAddress string,
	userAgent string,
) (string, uuid.UUID, time.Time, error) {
	// Validate user ID
	if userID == uuid.Nil {
		return "", uuid.Nil, time.Time{}, ErrInvalidUserID
	}

	// Generate 32-byte cryptographically secure random token
	token, err := p.cryptoService.GenerateRandomToken(32)
	if err != nil {
		return "", uuid.Nil, time.Time{}, err
	}

	// Hash token with SHA-256 for storage
	tokenHash := p.cryptoService.HashSHA256([]byte(token))

	// Calculate expiry time
	now := time.Now()
	expiresAt := now.Add(p.ttl)

	// Create magic link entity
	linkID := uuid.New()
	magicLink := &auth.MagicLink{
		LinkID:    linkID,
		UserID:    userID,
		TenantID:  tenantID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		UsedAt:    nil,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		CreatedAt: now,
	}

	// Store hashed token in database
	err = p.repo.Create(ctx, magicLink)
	if err != nil {
		return "", uuid.Nil, time.Time{}, err
	}

	// Return plaintext token (only once, never stored)
	return token, linkID, expiresAt, nil
}

// ValidateToken validates a magic link token and returns the magic link entity
func (p *MagicLinkProvider) ValidateToken(
	ctx context.Context,
	tenantID uuid.UUID,
	token string,
) (*auth.MagicLink, error) {
	// Hash plaintext token to find in database
	tokenHash := p.cryptoService.HashSHA256([]byte(token))

	// Find magic link by token hash and tenant ID
	magicLink, err := p.repo.FindByToken(ctx, tokenHash, tenantID)
	if err != nil {
		if errors.Is(err, repository.ErrMagicLinkNotFound) {
			return nil, ErrInvalidToken
		}
		return nil, err
	}

	// Validate: not expired
	if magicLink.IsExpired() {
		return nil, ErrTokenExpired
	}

	// Validate: not already used
	if magicLink.UsedAt != nil {
		return nil, ErrTokenAlreadyUsed
	}

	// Mark link as used (single-use enforcement)
	err = p.repo.MarkUsed(ctx, magicLink.LinkID)
	if err != nil {
		if errors.Is(err, repository.ErrMagicLinkAlreadyUsed) {
			return nil, ErrTokenAlreadyUsed
		}
		return nil, err
	}

	// Update local entity to reflect used status
	now := time.Now()
	magicLink.UsedAt = &now

	return magicLink, nil
}

// GetLinkStatus retrieves the status of a magic link by its ID
func (p *MagicLinkProvider) GetLinkStatus(
	ctx context.Context,
	linkID uuid.UUID,
	tenantID uuid.UUID,
) (*auth.MagicLink, error) {
	magicLink, err := p.repo.FindByID(ctx, linkID, tenantID)
	if err != nil {
		if errors.Is(err, repository.ErrMagicLinkNotFound) {
			return nil, ErrInvalidToken
		}
		return nil, err
	}

	return magicLink, nil
}
