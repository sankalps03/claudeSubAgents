package auth

import (
	"time"

	"github.com/google/uuid"
)

// SessionStatus represents the status of a user session
type SessionStatus string

const (
	SessionStatusActive  SessionStatus = "active"
	SessionStatusExpired SessionStatus = "expired"
	SessionStatusRevoked SessionStatus = "revoked"
)

// Session represents an active user session
type Session struct {
	SessionID         uuid.UUID     `db:"session_id" json:"session_id"`
	UserID            uuid.UUID     `db:"user_id" json:"user_id"`
	TenantID          uuid.UUID     `db:"tenant_id" json:"tenant_id"`
	AccessTokenJTI    string        `db:"access_token_jti" json:"access_token_jti"` // JWT ID for O(1) revocation
	RefreshTokenHash  string        `db:"refresh_token_hash" json:"-"`              // SHA-256 hashed, never expose
	DeviceFingerprint string        `db:"device_fingerprint" json:"device_fingerprint"`
	IPAddress         string        `db:"ip_address" json:"ip_address"`
	UserAgent         string        `db:"user_agent" json:"user_agent"`
	Geolocation       *string       `db:"geolocation" json:"geolocation,omitempty"`
	Status            SessionStatus `db:"status" json:"status"`
	CreatedAt         time.Time     `db:"created_at" json:"created_at"`
	LastRefreshedAt   *time.Time    `db:"last_refreshed_at" json:"last_refreshed_at,omitempty"`
	ExpiresAt         time.Time     `db:"expires_at" json:"expires_at"`
}

// IsValid checks if the session is active and not expired
func (s *Session) IsValid() bool {
	if s.Status != SessionStatusActive {
		return false
	}

	if s.ExpiresAt.Before(time.Now()) {
		return false
	}

	return true
}

// Refresh extends the session expiry (sliding window)
func (s *Session) Refresh(newRefreshTokenHash string, expiryDuration time.Duration) {
	now := time.Now()
	s.RefreshTokenHash = newRefreshTokenHash
	s.LastRefreshedAt = &now
	s.ExpiresAt = now.Add(expiryDuration)
}

// Revoke marks the session as revoked
func (s *Session) Revoke() {
	s.Status = SessionStatusRevoked
}

// IsExpired checks if the session has expired
func (s *Session) IsExpired() bool {
	return s.ExpiresAt.Before(time.Now())
}

// VerifyDeviceFingerprint checks if the device fingerprint matches
func (s *Session) VerifyDeviceFingerprint(fingerprint string) bool {
	return s.DeviceFingerprint == fingerprint
}
