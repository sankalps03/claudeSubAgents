package auth

import (
	"time"

	"github.com/google/uuid"
)

// TOTPSetupRequest is the request body for TOTP setup
type TOTPSetupRequest struct {
	AccountName string `json:"account_name" binding:"required,email"` // Usually user's email
}

// TOTPSetupResponse is the response for TOTP setup
type TOTPSetupResponse struct {
	TOTPID      uuid.UUID `json:"totp_id"`
	QRCode      string    `json:"qr_code"`      // Base64-encoded PNG image
	Secret      string    `json:"secret"`       // Plain text secret for manual entry
	BackupCodes []string  `json:"backup_codes"` // One-time backup codes
	Message     string    `json:"message"`
}

// TOTPVerifyRequest is the request body for TOTP verification
type TOTPVerifyRequest struct {
	Code string `json:"code" binding:"required,len=6"` // 6-digit TOTP code
}

// TOTPVerifyResponse is the response for TOTP verification
type TOTPVerifyResponse struct {
	Verified             bool   `json:"verified"`
	Message              string `json:"message"`
	BackupCodesRemaining int    `json:"backup_codes_remaining,omitempty"`
}

// TOTPStatusResponse is the response for TOTP status check
type TOTPStatusResponse struct {
	Enabled          bool       `json:"enabled"`
	Verified         bool       `json:"verified"`
	LastUsedAt       *time.Time `json:"last_used_at,omitempty"`
	BackupCodesCount int        `json:"backup_codes_count"`
	CreatedAt        time.Time  `json:"created_at"`
}
