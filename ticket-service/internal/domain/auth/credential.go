package auth

import (
	"time"

	"github.com/google/uuid"
)

// CredentialType represents the type of authentication credential
type CredentialType string

const (
	CredentialTypeTOTP      CredentialType = "totp"
	CredentialTypeWebAuthn  CredentialType = "webauthn"
	CredentialTypeMagicLink CredentialType = "magic_link"
)

// CredentialStatus represents the status of a credential
type CredentialStatus string

const (
	CredentialStatusActive  CredentialStatus = "active"
	CredentialStatusRevoked CredentialStatus = "revoked"
	CredentialStatusExpired CredentialStatus = "expired"
)

// Credential represents a user's authentication credential (TOTP, WebAuthn, etc.)
type Credential struct {
	CredentialID   uuid.UUID              `db:"credential_id" json:"credential_id"`
	UserID         uuid.UUID              `db:"user_id" json:"user_id"`
	TenantID       uuid.UUID              `db:"tenant_id" json:"tenant_id"`
	CredentialType CredentialType         `db:"credential_type" json:"credential_type"`
	CredentialData map[string]interface{} `db:"credential_data" json:"credential_data"` // Encrypted JSONB
	DeviceName     string                 `db:"device_name" json:"device_name"`
	Status         CredentialStatus       `db:"status" json:"status"`
	CreatedAt      time.Time              `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time              `db:"updated_at" json:"updated_at"`
	LastUsedAt     *time.Time             `db:"last_used_at" json:"last_used_at,omitempty"`
	ExpiresAt      *time.Time             `db:"expires_at" json:"expires_at,omitempty"`
}

// IsValid checks if the credential is active and not expired
func (c *Credential) IsValid() bool {
	if c.Status != CredentialStatusActive {
		return false
	}

	if c.ExpiresAt != nil && c.ExpiresAt.Before(time.Now()) {
		return false
	}

	return true
}

// MarkUsed updates the last used timestamp
func (c *Credential) MarkUsed() {
	now := time.Now()
	c.LastUsedAt = &now
	c.UpdatedAt = now
}

// Revoke marks the credential as revoked
func (c *Credential) Revoke() {
	c.Status = CredentialStatusRevoked
	c.UpdatedAt = time.Now()
}
