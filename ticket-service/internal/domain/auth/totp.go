package auth

import (
	"time"

	"github.com/google/uuid"
)

// TOTP represents a Time-based One-Time Password credential for 2FA
type TOTP struct {
	TOTPID      uuid.UUID  `json:"totp_id"`
	UserID      uuid.UUID  `json:"user_id"`
	TenantID    uuid.UUID  `json:"tenant_id"`
	SecretKey   string     `json:"-"` // Base32 encoded secret, encrypted in storage
	BackupCodes []string   `json:"-"` // Encrypted backup codes
	IsVerified  bool       `json:"is_verified"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// IsValid checks if the TOTP credential is valid and verified
func (t *TOTP) IsValid() bool {
	return t.IsVerified && t.SecretKey != ""
}

// MarkUsed updates the last used timestamp
func (t *TOTP) MarkUsed() {
	now := time.Now()
	t.LastUsedAt = &now
	t.UpdatedAt = now
}

// Verify marks the TOTP credential as verified
func (t *TOTP) Verify() {
	t.IsVerified = true
	t.UpdatedAt = time.Now()
}
