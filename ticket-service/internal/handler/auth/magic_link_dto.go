package auth

import (
	"time"

	"github.com/google/uuid"
)

// MagicLinkInitiateRequest represents the request to initiate a magic link
type MagicLinkInitiateRequest struct {
	Email       string `json:"email" binding:"required,email"`
	RedirectURI string `json:"redirect_uri" binding:"required,url"`
	DeviceName  string `json:"device_name" binding:"required,min=1,max=255"`
}

// MagicLinkInitiateResponse represents the response after initiating a magic link
type MagicLinkInitiateResponse struct {
	LinkID    uuid.UUID `json:"link_id"`
	EmailSent bool      `json:"email_sent"`
	ExpiresAt time.Time `json:"expires_at"`
	Message   string    `json:"message"`
}

// MagicLinkVerifyRequest represents the request to verify a magic link token
type MagicLinkVerifyRequest struct {
	Token             string `json:"token" binding:"required,min=32"`
	DeviceFingerprint string `json:"device_fingerprint" binding:"required"`
}

// MagicLinkVerifyResponse represents the response after verifying a magic link
type MagicLinkVerifyResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"` // "Bearer"
	ExpiresIn    int       `json:"expires_in"` // seconds
	User         UserInfo  `json:"user"`
	SessionID    uuid.UUID `json:"session_id"`
}

// MagicLinkStatusResponse represents the status of a magic link
type MagicLinkStatusResponse struct {
	LinkID    uuid.UUID  `json:"link_id"`
	Status    string     `json:"status"` // "pending", "used", "expired"
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

// UserInfo represents basic user information returned in auth responses
type UserInfo struct {
	UserID      uuid.UUID `json:"user_id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Status      string    `json:"status"`
}

// ErrorResponse represents a standard error response (RFC 7807)
type ErrorResponse struct {
	Type       string    `json:"type"`
	Title      string    `json:"title"`
	Status     int       `json:"status"`
	Detail     string    `json:"detail"`
	Instance   string    `json:"instance"`
	RequestID  string    `json:"request_id,omitempty"`
	Timestamp  time.Time `json:"timestamp"`
	RetryAfter *int      `json:"retry_after,omitempty"` // seconds (for 429 errors)
}
