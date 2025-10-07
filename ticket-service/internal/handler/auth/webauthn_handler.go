package auth

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/google/uuid"
	"github.com/oneops/ticket-service/internal/service/auth"
)

// WebAuthnHandler handles WebAuthn/FIDO2 authentication endpoints
type WebAuthnHandler struct {
	provider *auth.WebAuthnProvider
}

// NewWebAuthnHandler creates a new WebAuthn handler
func NewWebAuthnHandler(provider *auth.WebAuthnProvider) *WebAuthnHandler {
	return &WebAuthnHandler{
		provider: provider,
	}
}

// RegisterBegin initiates WebAuthn registration (credential creation)
// POST /v1/auth/webauthn/register/begin
func (h *WebAuthnHandler) RegisterBegin(c *gin.Context) {
	var req WebAuthnRegisterBeginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
			"type":  "validation_error",
		})
		return
	}

	// TODO: Get tenantID and userID from authenticated session
	tenantID := uuid.MustParse("00000000-0000-0000-0000-000000000001") // Placeholder
	userID := uuid.New()                                               // Placeholder - should come from session

	// Begin registration
	options, sessionID, err := h.provider.BeginRegistration(
		c.Request.Context(),
		tenantID,
		userID,
		req.Username,
		req.DisplayName,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to begin registration",
			"type":  "webauthn_error",
		})
		return
	}

	c.JSON(http.StatusOK, WebAuthnRegisterBeginResponse{
		SessionID: sessionID,
		Options:   options,
		Message:   "WebAuthn registration initiated. Please complete on your device.",
	})
}

// RegisterFinish completes WebAuthn registration (credential verification)
// POST /v1/auth/webauthn/register/finish
func (h *WebAuthnHandler) RegisterFinish(c *gin.Context) {
	// Read raw body for WebAuthn parsing
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to read request body",
			"type":  "invalid_request",
		})
		return
	}

	// Parse session_id and device_name from JSON
	var reqData struct {
		SessionID  string          `json:"session_id"`
		DeviceName string          `json:"device_name"`
		Response   json.RawMessage `json:"response"`
	}
	if err := json.Unmarshal(body, &reqData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid JSON",
			"type":  "validation_error",
		})
		return
	}

	if reqData.SessionID == "" || reqData.DeviceName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "session_id and device_name are required",
			"type":  "validation_error",
		})
		return
	}

	// Parse WebAuthn credential creation response
	parsedResponse, err := protocol.ParseCredentialCreationResponseBody(io.NopCloser(
		json.NewDecoder(nil).Buffered(),
	))
	if err != nil {
		// Try alternative parsing with full body
		c.Request.Body = io.NopCloser(json.NewDecoder(nil).Buffered())
		parsedResponse, err = protocol.ParseCredentialCreationResponse(c.Request)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid WebAuthn response",
				"type":  "webauthn_parse_error",
			})
			return
		}
	}

	// TODO: Get tenantID and userID from authenticated session
	tenantID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	userID := uuid.New() // Should match the one from RegisterBegin

	// Finish registration
	credential, err := h.provider.FinishRegistration(
		c.Request.Context(),
		tenantID,
		userID,
		reqData.SessionID,
		parsedResponse,
		reqData.DeviceName,
	)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == auth.ErrWebAuthnSessionNotFound {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{
			"error": err.Error(),
			"type":  "webauthn_error",
		})
		return
	}

	c.JSON(http.StatusCreated, WebAuthnRegisterFinishResponse{
		CredentialID: credential.CredentialID,
		DeviceName:   credential.DeviceName,
		Verified:     credential.IsVerified,
		Message:      "WebAuthn credential registered successfully",
	})
}

// LoginBegin initiates WebAuthn login (credential assertion)
// POST /v1/auth/webauthn/login/begin
func (h *WebAuthnHandler) LoginBegin(c *gin.Context) {
	// TODO: Get tenantID and userID from session/context
	tenantID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	userID := uuid.New() // Should come from session

	// Begin login
	options, sessionID, err := h.provider.BeginLogin(
		c.Request.Context(),
		tenantID,
		userID,
	)
	if err != nil {
		statusCode := http.StatusInternalServerError
		if err == auth.ErrWebAuthnNotFound {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{
			"error": err.Error(),
			"type":  "webauthn_error",
		})
		return
	}

	c.JSON(http.StatusOK, WebAuthnLoginBeginResponse{
		SessionID: sessionID,
		Options:   options,
		Message:   "WebAuthn login initiated. Please authenticate with your device.",
	})
}

// LoginFinish completes WebAuthn login (assertion verification)
// POST /v1/auth/webauthn/login/finish
func (h *WebAuthnHandler) LoginFinish(c *gin.Context) {
	// Read raw body for WebAuthn parsing
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to read request body",
			"type":  "invalid_request",
		})
		return
	}

	// Parse session_id from JSON
	var reqData struct {
		SessionID string          `json:"session_id"`
		Response  json.RawMessage `json:"response"`
	}
	if err := json.Unmarshal(body, &reqData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid JSON",
			"type":  "validation_error",
		})
		return
	}

	if reqData.SessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "session_id is required",
			"type":  "validation_error",
		})
		return
	}

	// Parse WebAuthn credential assertion response
	parsedResponse, err := protocol.ParseCredentialRequestResponseBody(io.NopCloser(
		json.NewDecoder(nil).Buffered(),
	))
	if err != nil {
		// Try alternative parsing
		c.Request.Body = io.NopCloser(json.NewDecoder(nil).Buffered())
		parsedResponse, err = protocol.ParseCredentialRequestResponse(c.Request)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid WebAuthn response",
				"type":  "webauthn_parse_error",
			})
			return
		}
	}

	// TODO: Get tenantID and userID from session
	tenantID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	userID := uuid.New()

	// Finish login
	credential, err := h.provider.FinishLogin(
		c.Request.Context(),
		tenantID,
		userID,
		reqData.SessionID,
		parsedResponse,
	)
	if err != nil {
		statusCode := http.StatusUnauthorized
		if err == auth.ErrWebAuthnSessionNotFound {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{
			"error": err.Error(),
			"type":  "authentication_error",
		})
		return
	}

	// TODO: Create JWT session token here

	c.JSON(http.StatusOK, WebAuthnLoginFinishResponse{
		Authenticated: true,
		CredentialID:  credential.CredentialID,
		DeviceName:    credential.DeviceName,
		Message:       "Authentication successful",
	})
}

// ListCredentials retrieves all WebAuthn credentials for the authenticated user
// GET /v1/auth/webauthn/credentials
func (h *WebAuthnHandler) ListCredentials(c *gin.Context) {
	// TODO: Get tenantID and userID from authenticated session
	tenantID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	userID := uuid.New()

	credentials, err := h.provider.ListCredentials(
		c.Request.Context(),
		tenantID,
		userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to list credentials",
			"type":  "webauthn_error",
		})
		return
	}

	// Convert to response DTOs
	credentialResponses := make([]WebAuthnCredentialResponse, len(credentials))
	for i, cred := range credentials {
		credentialResponses[i] = WebAuthnCredentialResponse{
			CredentialID: cred.CredentialID,
			DeviceName:   cred.DeviceName,
			Attachment:   cred.Attachment,
			Transport:    cred.Transport,
			IsVerified:   cred.IsVerified,
			LastUsedAt:   cred.LastUsedAt,
			CreatedAt:    cred.CreatedAt,
			CloneWarning: cred.CloneWarning,
		}
	}

	c.JSON(http.StatusOK, WebAuthnListCredentialsResponse{
		Credentials: credentialResponses,
		Total:       len(credentialResponses),
	})
}

// DeleteCredential removes a WebAuthn credential
// DELETE /v1/auth/webauthn/credentials/:credential_id
func (h *WebAuthnHandler) DeleteCredential(c *gin.Context) {
	credentialIDStr := c.Param("credential_id")
	credentialID, err := uuid.Parse(credentialIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid credential ID",
			"type":  "validation_error",
		})
		return
	}

	// TODO: Get tenantID from authenticated session
	tenantID := uuid.MustParse("00000000-0000-0000-0000-000000000001")

	if err := h.provider.DeleteCredential(c.Request.Context(), tenantID, credentialID); err != nil {
		statusCode := http.StatusInternalServerError
		if err == auth.ErrWebAuthnNotFound {
			statusCode = http.StatusNotFound
		}
		c.JSON(statusCode, gin.H{
			"error": err.Error(),
			"type":  "webauthn_error",
		})
		return
	}

	c.JSON(http.StatusOK, WebAuthnDeleteResponse{
		Success: true,
		Message: "WebAuthn credential deleted successfully",
	})
}
