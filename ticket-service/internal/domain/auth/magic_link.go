package auth

import (
	"time"

	"github.com/google/uuid"
)

// MagicLink represents an email-based authentication token
type MagicLink struct {
	LinkID    uuid.UUID  `db:"link_id" json:"link_id"`
	UserID    uuid.UUID  `db:"user_id" json:"user_id"`
	TenantID  uuid.UUID  `db:"tenant_id" json:"tenant_id"`
	TokenHash string     `db:"token_hash" json:"-"` // SHA-256 hashed, never expose plaintext
	ExpiresAt time.Time  `db:"expires_at" json:"expires_at"`
	UsedAt    *time.Time `db:"used_at" json:"used_at,omitempty"`
	IPAddress string     `db:"ip_address" json:"ip_address"`
	UserAgent string     `db:"user_agent" json:"user_agent"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
}

// IsValid checks if the magic link is valid (not used, not expired)
func (m *MagicLink) IsValid() bool {
	// Already used
	if m.UsedAt != nil {
		return false
	}

	// Expired
	if m.ExpiresAt.Before(time.Now()) {
		return false
	}

	return true
}

// MarkUsed marks the magic link as used (single-use enforcement)
func (m *MagicLink) MarkUsed() {
	now := time.Now()
	m.UsedAt = &now
}

// IsExpired checks if the magic link has expired
func (m *MagicLink) IsExpired() bool {
	return m.ExpiresAt.Before(time.Now())
}

// IsUsed checks if the magic link has already been used
func (m *MagicLink) IsUsed() bool {
	return m.UsedAt != nil
}
