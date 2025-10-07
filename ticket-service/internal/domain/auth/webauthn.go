package auth

import (
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/google/uuid"
)

// WebAuthnCredential represents a FIDO2/WebAuthn credential (passkey, security key, etc.)
type WebAuthnCredential struct {
	CredentialID   uuid.UUID                         `json:"credential_id"`
	UserID         uuid.UUID                         `json:"user_id"`
	TenantID       uuid.UUID                         `json:"tenant_id"`
	CredentialData []byte                            `json:"-"` // Encrypted credential public key
	AAGuid         []byte                            `json:"aaguid"`
	SignCount      uint32                            `json:"sign_count"`
	CloneWarning   bool                              `json:"clone_warning"`
	Attachment     protocol.AuthenticatorAttachment  `json:"attachment"`  // platform, cross-platform
	Transport      []protocol.AuthenticatorTransport `json:"transport"`   // usb, nfc, ble, internal
	DeviceName     string                            `json:"device_name"` // User-friendly name (e.g., "YubiKey 5", "TouchID")
	IsVerified     bool                              `json:"is_verified"`
	LastUsedAt     *time.Time                        `json:"last_used_at,omitempty"`
	CreatedAt      time.Time                         `json:"created_at"`
	UpdatedAt      time.Time                         `json:"updated_at"`
}

// IsValid checks if the WebAuthn credential is valid and verified
func (w *WebAuthnCredential) IsValid() bool {
	return w.IsVerified && len(w.CredentialData) > 0 && !w.CloneWarning
}

// MarkUsed updates the last used timestamp and sign count
func (w *WebAuthnCredential) MarkUsed(newSignCount uint32) {
	now := time.Now()
	w.LastUsedAt = &now
	w.UpdatedAt = now

	// Detect credential cloning (sign count should always increase)
	if newSignCount > 0 && newSignCount <= w.SignCount {
		w.CloneWarning = true
	}

	w.SignCount = newSignCount
}

// Verify marks the WebAuthn credential as verified
func (w *WebAuthnCredential) Verify() {
	w.IsVerified = true
	w.UpdatedAt = time.Now()
}

// IsPlatformAuthenticator checks if this is a platform authenticator (TouchID, Windows Hello)
func (w *WebAuthnCredential) IsPlatformAuthenticator() bool {
	return w.Attachment == protocol.Platform
}

// IsCrossPlatformAuthenticator checks if this is a cross-platform authenticator (YubiKey, USB key)
func (w *WebAuthnCredential) IsCrossPlatformAuthenticator() bool {
	return w.Attachment == protocol.CrossPlatform
}
