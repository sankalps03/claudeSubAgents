package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"github.com/oneops/ticket-service/internal/domain/auth"
	"github.com/oneops/ticket-service/internal/repository"
	"github.com/oneops/ticket-service/pkg/crypto"
)

var (
	// ErrWebAuthnNotFound is returned when WebAuthn credential not found
	ErrWebAuthnNotFound = errors.New("WebAuthn credential not found")
	// ErrWebAuthnAlreadyRegistered is returned when user already has WebAuthn registered
	ErrWebAuthnAlreadyRegistered = errors.New("WebAuthn already registered")
	// ErrInvalidWebAuthnAssertion is returned when WebAuthn assertion is invalid
	ErrInvalidWebAuthnAssertion = errors.New("invalid WebAuthn assertion")
	// ErrWebAuthnSessionNotFound is returned when WebAuthn session not found
	ErrWebAuthnSessionNotFound = errors.New("WebAuthn session not found")
)

// WebAuthnUser implements webauthn.User interface for our domain user
type WebAuthnUser struct {
	ID          []byte
	Name        string
	DisplayName string
	Credentials []webauthn.Credential
}

func (u *WebAuthnUser) WebAuthnID() []byte {
	return u.ID
}

func (u *WebAuthnUser) WebAuthnName() string {
	return u.Name
}

func (u *WebAuthnUser) WebAuthnDisplayName() string {
	return u.DisplayName
}

func (u *WebAuthnUser) WebAuthnIcon() string {
	return ""
}

func (u *WebAuthnUser) WebAuthnCredentials() []webauthn.Credential {
	return u.Credentials
}

// WebAuthnProvider handles WebAuthn/FIDO2 registration and authentication
type WebAuthnProvider struct {
	repo          repository.WebAuthnRepository
	cryptoService *crypto.CryptoService
	webAuthn      *webauthn.WebAuthn
	sessions      map[string]*webauthn.SessionData // In-memory session storage (TODO: move to Redis)
}

// NewWebAuthnProvider creates a new WebAuthn provider
func NewWebAuthnProvider(
	repo repository.WebAuthnRepository,
	cryptoService *crypto.CryptoService,
	rpDisplayName string,
	rpID string,
	rpOrigins []string,
) (*WebAuthnProvider, error) {
	wconfig := &webauthn.Config{
		RPDisplayName:         rpDisplayName, // e.g., "OneOps User Access"
		RPID:                  rpID,          // e.g., "oneops.io"
		RPOrigins:             rpOrigins,     // e.g., ["https://oneops.io"]
		AttestationPreference: protocol.PreferNoAttestation,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			RequireResidentKey: protocol.ResidentKeyNotRequired(),
			ResidentKey:        protocol.ResidentKeyRequirementDiscouraged,
			UserVerification:   protocol.VerificationPreferred,
		},
		Timeouts: webauthn.TimeoutsConfig{
			Login: webauthn.TimeoutConfig{
				Enforce:    true,
				Timeout:    60000, // 60 seconds
				TimeoutUVD: 60000,
			},
			Registration: webauthn.TimeoutConfig{
				Enforce:    true,
				Timeout:    60000,
				TimeoutUVD: 60000,
			},
		},
	}

	web, err := webauthn.New(wconfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create WebAuthn instance: %w", err)
	}

	return &WebAuthnProvider{
		repo:          repo,
		cryptoService: cryptoService,
		webAuthn:      web,
		sessions:      make(map[string]*webauthn.SessionData),
	}, nil
}

// BeginRegistration starts the WebAuthn registration flow
// Returns: credential creation options, session ID, error
func (p *WebAuthnProvider) BeginRegistration(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	username string,
	displayName string,
) (*protocol.CredentialCreation, string, error) {
	// Check if user already has WebAuthn credentials
	existing, err := p.repo.FindByUserID(ctx, userID, tenantID)
	if err == nil && len(existing) > 0 {
		// User can have multiple credentials, so we allow registration
		// This is by design - users can register multiple security keys
	}

	// Create WebAuthn user
	user := &WebAuthnUser{
		ID:          userID[:],
		Name:        username,
		DisplayName: displayName,
		Credentials: []webauthn.Credential{}, // No existing credentials for new registration
	}

	// Begin registration
	options, session, err := p.webAuthn.BeginRegistration(user)
	if err != nil {
		return nil, "", fmt.Errorf("failed to begin registration: %w", err)
	}

	// Store session (TODO: move to Redis with TTL)
	sessionID := uuid.New().String()
	p.sessions[sessionID] = session

	return options, sessionID, nil
}

// FinishRegistration completes the WebAuthn registration flow
func (p *WebAuthnProvider) FinishRegistration(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	sessionID string,
	response *protocol.ParsedCredentialCreationData,
	deviceName string,
) (*auth.WebAuthnCredential, error) {
	// Retrieve session
	session, ok := p.sessions[sessionID]
	if !ok {
		return nil, ErrWebAuthnSessionNotFound
	}
	defer delete(p.sessions, sessionID) // Clean up session

	// Create user for verification
	user := &WebAuthnUser{
		ID:          userID[:],
		Name:        "",
		DisplayName: "",
		Credentials: []webauthn.Credential{},
	}

	// Verify attestation
	credential, err := p.webAuthn.CreateCredential(user, *session, response)
	if err != nil {
		return nil, fmt.Errorf("failed to create credential: %w", err)
	}

	// Marshal credential to JSON for encryption
	credentialJSON, err := json.Marshal(credential)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal credential: %w", err)
	}

	// Encrypt credential data
	encryptedData, err := p.cryptoService.Encrypt(credentialJSON)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt credential: %w", err)
	}

	// Determine attachment type based on transport
	// Default to CrossPlatform; platform authenticators typically use "internal" transport
	attachment := protocol.CrossPlatform
	for _, transport := range response.Response.Transports {
		if transport == protocol.Internal {
			attachment = protocol.Platform
			break
		}
	}

	// Create WebAuthn credential entity
	webauthnCred := &auth.WebAuthnCredential{
		CredentialID:   uuid.New(),
		UserID:         userID,
		TenantID:       tenantID,
		CredentialData: []byte(encryptedData),
		AAGuid:         credential.Authenticator.AAGUID,
		SignCount:      credential.Authenticator.SignCount,
		CloneWarning:   false,
		Attachment:     attachment,
		Transport:      response.Response.Transports,
		DeviceName:     deviceName,
		IsVerified:     true, // Verified upon successful registration
	}

	// Store in database
	if err := p.repo.Create(ctx, webauthnCred); err != nil {
		return nil, fmt.Errorf("failed to store WebAuthn credential: %w", err)
	}

	return webauthnCred, nil
}

// BeginLogin starts the WebAuthn login flow
// Returns: credential request options, session ID, error
func (p *WebAuthnProvider) BeginLogin(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
) (*protocol.CredentialAssertion, string, error) {
	// Fetch user's WebAuthn credentials
	credentials, err := p.repo.FindByUserID(ctx, userID, tenantID)
	if err != nil {
		return nil, "", fmt.Errorf("failed to fetch credentials: %w", err)
	}

	if len(credentials) == 0 {
		return nil, "", ErrWebAuthnNotFound
	}

	// Convert to webauthn.Credential format
	webauthnCreds := make([]webauthn.Credential, 0, len(credentials))
	for _, cred := range credentials {
		// Decrypt credential data
		credentialJSON, err := p.cryptoService.Decrypt(string(cred.CredentialData))
		if err != nil {
			continue // Skip invalid credentials
		}

		var webauthnCred webauthn.Credential
		if err := json.Unmarshal(credentialJSON, &webauthnCred); err != nil {
			continue
		}

		webauthnCreds = append(webauthnCreds, webauthnCred)
	}

	if len(webauthnCreds) == 0 {
		return nil, "", ErrWebAuthnNotFound
	}

	// Create user
	user := &WebAuthnUser{
		ID:          userID[:],
		Name:        "",
		DisplayName: "",
		Credentials: webauthnCreds,
	}

	// Begin login
	options, session, err := p.webAuthn.BeginLogin(user)
	if err != nil {
		return nil, "", fmt.Errorf("failed to begin login: %w", err)
	}

	// Store session
	sessionID := uuid.New().String()
	p.sessions[sessionID] = session

	return options, sessionID, nil
}

// FinishLogin completes the WebAuthn login flow
func (p *WebAuthnProvider) FinishLogin(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	sessionID string,
	response *protocol.ParsedCredentialAssertionData,
) (*auth.WebAuthnCredential, error) {
	// Retrieve session
	session, ok := p.sessions[sessionID]
	if !ok {
		return nil, ErrWebAuthnSessionNotFound
	}
	defer delete(p.sessions, sessionID)

	// Fetch user's credentials
	credentials, err := p.repo.FindByUserID(ctx, userID, tenantID)
	if err != nil {
		return nil, err
	}

	// Convert to webauthn.Credential format
	webauthnCreds := make([]webauthn.Credential, 0, len(credentials))
	credentialMap := make(map[string]*auth.WebAuthnCredential)

	for _, cred := range credentials {
		credentialJSON, err := p.cryptoService.Decrypt(string(cred.CredentialData))
		if err != nil {
			continue
		}

		var webauthnCred webauthn.Credential
		if err := json.Unmarshal(credentialJSON, &webauthnCred); err != nil {
			continue
		}

		webauthnCreds = append(webauthnCreds, webauthnCred)
		credentialMap[string(webauthnCred.ID)] = cred
	}

	// Create user
	user := &WebAuthnUser{
		ID:          userID[:],
		Name:        "",
		DisplayName: "",
		Credentials: webauthnCreds,
	}

	// Verify assertion
	credential, err := p.webAuthn.ValidateLogin(user, *session, response)
	if err != nil {
		return nil, ErrInvalidWebAuthnAssertion
	}

	// Find matching credential
	matchedCred, ok := credentialMap[string(credential.ID)]
	if !ok {
		return nil, ErrWebAuthnNotFound
	}

	// Update sign count and check for cloning
	matchedCred.MarkUsed(credential.Authenticator.SignCount)

	// Update in database
	if err := p.repo.Update(ctx, matchedCred); err != nil {
		return nil, fmt.Errorf("failed to update credential: %w", err)
	}

	return matchedCred, nil
}

// DeleteCredential removes a WebAuthn credential
func (p *WebAuthnProvider) DeleteCredential(
	ctx context.Context,
	tenantID uuid.UUID,
	credentialID uuid.UUID,
) error {
	return p.repo.Delete(ctx, credentialID, tenantID)
}

// ListCredentials retrieves all WebAuthn credentials for a user
func (p *WebAuthnProvider) ListCredentials(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
) ([]*auth.WebAuthnCredential, error) {
	return p.repo.FindByUserID(ctx, userID, tenantID)
}
