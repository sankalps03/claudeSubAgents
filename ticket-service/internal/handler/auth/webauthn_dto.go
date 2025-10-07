package auth

import (
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/google/uuid"
)

// WebAuthnRegisterBeginRequest is the request body for WebAuthn registration initiation
type WebAuthnRegisterBeginRequest struct {
	Username    string `json:"username" binding:"required,email"`
	DisplayName string `json:"display_name" binding:"required"`
}

// WebAuthnRegisterBeginResponse is the response for WebAuthn registration initiation
type WebAuthnRegisterBeginResponse struct {
	SessionID string                       `json:"session_id"`
	Options   *protocol.CredentialCreation `json:"options"`
	Message   string                       `json:"message"`
}

// WebAuthnRegisterFinishRequest is the request body for WebAuthn registration completion
type WebAuthnRegisterFinishRequest struct {
	SessionID  string `json:"session_id" binding:"required"`
	DeviceName string `json:"device_name" binding:"required"` // e.g., "YubiKey 5", "TouchID"
	// Credential is parsed from the raw request body by the WebAuthn library
}

// WebAuthnRegisterFinishResponse is the response for WebAuthn registration completion
type WebAuthnRegisterFinishResponse struct {
	CredentialID uuid.UUID `json:"credential_id"`
	DeviceName   string    `json:"device_name"`
	Verified     bool      `json:"verified"`
	Message      string    `json:"message"`
}

// WebAuthnLoginBeginRequest is the request body for WebAuthn login initiation
type WebAuthnLoginBeginRequest struct {
	// No fields needed - userID comes from context/session
}

// WebAuthnLoginBeginResponse is the response for WebAuthn login initiation
type WebAuthnLoginBeginResponse struct {
	SessionID string                        `json:"session_id"`
	Options   *protocol.CredentialAssertion `json:"options"`
	Message   string                        `json:"message"`
}

// WebAuthnLoginFinishRequest is the request body for WebAuthn login completion
type WebAuthnLoginFinishRequest struct {
	SessionID string `json:"session_id" binding:"required"`
	// Assertion is parsed from the raw request body by the WebAuthn library
}

// WebAuthnLoginFinishResponse is the response for WebAuthn login completion
type WebAuthnLoginFinishResponse struct {
	Authenticated bool      `json:"authenticated"`
	CredentialID  uuid.UUID `json:"credential_id"`
	DeviceName    string    `json:"device_name"`
	Message       string    `json:"message"`
}

// WebAuthnCredentialResponse is the response for a single WebAuthn credential
type WebAuthnCredentialResponse struct {
	CredentialID uuid.UUID                         `json:"credential_id"`
	DeviceName   string                            `json:"device_name"`
	Attachment   protocol.AuthenticatorAttachment  `json:"attachment"` // platform, cross-platform
	Transport    []protocol.AuthenticatorTransport `json:"transport"`  // usb, nfc, ble, internal
	IsVerified   bool                              `json:"is_verified"`
	LastUsedAt   *time.Time                        `json:"last_used_at,omitempty"`
	CreatedAt    time.Time                         `json:"created_at"`
	CloneWarning bool                              `json:"clone_warning,omitempty"`
}

// WebAuthnListCredentialsResponse is the response for listing WebAuthn credentials
type WebAuthnListCredentialsResponse struct {
	Credentials []WebAuthnCredentialResponse `json:"credentials"`
	Total       int                          `json:"total"`
}

// WebAuthnDeleteRequest is the request body for deleting a WebAuthn credential
type WebAuthnDeleteRequest struct {
	CredentialID uuid.UUID `json:"credential_id" binding:"required"`
}

// WebAuthnDeleteResponse is the response for deleting a WebAuthn credential
type WebAuthnDeleteResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
