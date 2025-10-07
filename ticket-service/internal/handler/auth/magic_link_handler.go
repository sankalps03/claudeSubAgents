package auth

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/oneops/ticket-service/internal/repository"
	"github.com/oneops/ticket-service/internal/service/auth"
	"github.com/oneops/ticket-service/pkg/email"
)

// MagicLinkHandler handles magic link authentication endpoints
type MagicLinkHandler struct {
	magicLinkProvider *auth.MagicLinkProvider
	emailService      *email.EmailService
	appBaseURL        string
}

// NewMagicLinkHandler creates a new magic link handler
func NewMagicLinkHandler(
	magicLinkProvider *auth.MagicLinkProvider,
	emailService *email.EmailService,
	appBaseURL string,
) *MagicLinkHandler {
	return &MagicLinkHandler{
		magicLinkProvider: magicLinkProvider,
		emailService:      emailService,
		appBaseURL:        appBaseURL,
	}
}

// Initiate handles POST /auth/magic-link/initiate
// @Summary Initiate magic link authentication
// @Description Generate and send a magic link to the user's email
// @Tags auth
// @Accept json
// @Produce json
// @Param X-Tenant-ID header string true "Tenant ID"
// @Param request body MagicLinkInitiateRequest true "Initiate request"
// @Success 201 {object} MagicLinkInitiateResponse
// @Failure 400 {object} ErrorResponse
// @Failure 429 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/magic-link/initiate [post]
func (h *MagicLinkHandler) Initiate(c *gin.Context) {
	// Extract tenant ID from header
	tenantIDStr := c.GetHeader("X-Tenant-ID")
	if tenantIDStr == "" {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", "Missing X-Tenant-ID header", "/v1/auth/magic-link/initiate")
		return
	}

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", "Invalid X-Tenant-ID format", "/v1/auth/magic-link/initiate")
		return
	}

	// Parse request body
	var req MagicLinkInitiateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", fmt.Sprintf("Invalid request: %v", err), "/v1/auth/magic-link/initiate")
		return
	}

	// Validate email format
	if !email.ValidateEmail(req.Email) {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", "Invalid email format", "/v1/auth/magic-link/initiate")
		return
	}

	// TODO: Look up user by email in database
	// For now, generate a mock user ID (this will be replaced with actual user lookup)
	userID := uuid.New() // PLACEHOLDER - Replace with actual user lookup

	// Get client IP and user agent
	ipAddress := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")

	// Generate magic link token
	token, linkID, expiresAt, err := h.magicLinkProvider.GenerateToken(
		c.Request.Context(),
		tenantID,
		userID,
		req.Email,
		ipAddress,
		userAgent,
	)
	if err != nil {
		h.errorResponse(c, http.StatusInternalServerError, "internal-server-error", "Failed to generate magic link", "/v1/auth/magic-link/initiate")
		return
	}

	// Build magic link URL
	magicLinkURL := fmt.Sprintf("%s?token=%s&tenant_id=%s", req.RedirectURI, token, tenantID.String())

	// Send email with magic link
	emailData := email.MagicLinkEmailData{
		RecipientEmail: req.Email,
		RecipientName:  req.Email, // TODO: Get actual user name from database
		MagicLinkURL:   magicLinkURL,
		ExpiresAt:      expiresAt,
		DeviceName:     req.DeviceName,
		IPAddress:      ipAddress,
	}

	err = h.emailService.SendMagicLinkEmail(c.Request.Context(), emailData)
	if err != nil {
		// Log error but don't expose SMTP details to client
		h.errorResponse(c, http.StatusInternalServerError, "internal-server-error", "Failed to send email", "/v1/auth/magic-link/initiate")
		return
	}

	// Return success response
	response := MagicLinkInitiateResponse{
		LinkID:    linkID,
		EmailSent: true,
		ExpiresAt: expiresAt,
		Message:   fmt.Sprintf("Magic link sent to %s", req.Email),
	}

	c.JSON(http.StatusCreated, response)
}

// Verify handles POST /auth/magic-link/verify
// @Summary Verify magic link token
// @Description Verify a magic link token and create a session
// @Tags auth
// @Accept json
// @Produce json
// @Param X-Tenant-ID header string true "Tenant ID"
// @Param request body MagicLinkVerifyRequest true "Verify request"
// @Success 200 {object} MagicLinkVerifyResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/magic-link/verify [post]
func (h *MagicLinkHandler) Verify(c *gin.Context) {
	// Extract tenant ID from header
	tenantIDStr := c.GetHeader("X-Tenant-ID")
	if tenantIDStr == "" {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", "Missing X-Tenant-ID header", "/v1/auth/magic-link/verify")
		return
	}

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", "Invalid X-Tenant-ID format", "/v1/auth/magic-link/verify")
		return
	}

	// Parse request body
	var req MagicLinkVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", fmt.Sprintf("Invalid request: %v", err), "/v1/auth/magic-link/verify")
		return
	}

	// Validate token
	magicLink, err := h.magicLinkProvider.ValidateToken(c.Request.Context(), tenantID, req.Token)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidToken) {
			h.errorResponse(c, http.StatusUnauthorized, "invalid-token", "Invalid or expired magic link token", "/v1/auth/magic-link/verify")
			return
		}
		if errors.Is(err, auth.ErrTokenExpired) {
			h.errorResponse(c, http.StatusUnauthorized, "invalid-token", "Magic link has expired", "/v1/auth/magic-link/verify")
			return
		}
		if errors.Is(err, auth.ErrTokenAlreadyUsed) {
			h.errorResponse(c, http.StatusUnauthorized, "invalid-token", "Magic link has already been used", "/v1/auth/magic-link/verify")
			return
		}
		h.errorResponse(c, http.StatusInternalServerError, "internal-server-error", "Failed to validate token", "/v1/auth/magic-link/verify")
		return
	}

	// TODO: Create session and generate JWT tokens
	// For now, return mock tokens (this will be replaced with actual JWT generation)
	sessionID := uuid.New()
	accessToken := "eyJhbGciOiJSUzI1NiIsInR5cCI6IkpXVCJ9.mock-access-token"
	refreshToken := "rt_" + uuid.New().String()

	// TODO: Fetch user details from database
	userInfo := UserInfo{
		UserID:      magicLink.UserID,
		TenantID:    magicLink.TenantID,
		Email:       "user@example.com", // PLACEHOLDER
		DisplayName: "User Name",        // PLACEHOLDER
		Status:      "active",
	}

	response := MagicLinkVerifyResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    3600, // 1 hour
		User:         userInfo,
		SessionID:    sessionID,
	}

	c.JSON(http.StatusOK, response)
}

// GetStatus handles GET /auth/magic-link/status/:link_id
// @Summary Get magic link status
// @Description Get the status of a magic link (pending, used, expired)
// @Tags auth
// @Produce json
// @Param X-Tenant-ID header string true "Tenant ID"
// @Param link_id path string true "Link ID (UUID)"
// @Success 200 {object} MagicLinkStatusResponse
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/magic-link/status/{link_id} [get]
func (h *MagicLinkHandler) GetStatus(c *gin.Context) {
	// Extract tenant ID from header
	tenantIDStr := c.GetHeader("X-Tenant-ID")
	if tenantIDStr == "" {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", "Missing X-Tenant-ID header", "/v1/auth/magic-link/status")
		return
	}

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", "Invalid X-Tenant-ID format", "/v1/auth/magic-link/status")
		return
	}

	// Extract link ID from path
	linkIDStr := c.Param("link_id")
	linkID, err := uuid.Parse(linkIDStr)
	if err != nil {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", "Invalid link ID format", "/v1/auth/magic-link/status/"+linkIDStr)
		return
	}

	// Get magic link status
	magicLink, err := h.magicLinkProvider.GetLinkStatus(c.Request.Context(), linkID, tenantID)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidToken) || errors.Is(err, repository.ErrMagicLinkNotFound) {
			h.errorResponse(c, http.StatusNotFound, "not-found", "Magic link not found", "/v1/auth/magic-link/status/"+linkIDStr)
			return
		}
		h.errorResponse(c, http.StatusInternalServerError, "internal-server-error", "Failed to retrieve magic link status", "/v1/auth/magic-link/status/"+linkIDStr)
		return
	}

	// Determine status
	status := "pending"
	if magicLink.UsedAt != nil {
		status = "used"
	} else if magicLink.IsExpired() {
		status = "expired"
	}

	response := MagicLinkStatusResponse{
		LinkID:    magicLink.LinkID,
		Status:    status,
		ExpiresAt: magicLink.ExpiresAt,
		UsedAt:    magicLink.UsedAt,
		CreatedAt: magicLink.CreatedAt,
	}

	c.JSON(http.StatusOK, response)
}

// errorResponse sends a standardized RFC 7807 error response
func (h *MagicLinkHandler) errorResponse(c *gin.Context, status int, errorType, detail, instance string) {
	requestID := c.GetHeader("X-Request-ID")
	if requestID == "" {
		requestID = uuid.New().String()
	}

	response := ErrorResponse{
		Type:      fmt.Sprintf("https://api.oneops.io/errors/%s", errorType),
		Title:     h.getErrorTitle(status),
		Status:    status,
		Detail:    detail,
		Instance:  instance,
		RequestID: requestID,
		Timestamp: time.Now(),
	}

	c.JSON(status, response)
}

// getErrorTitle returns a human-readable title for HTTP status codes
func (h *MagicLinkHandler) getErrorTitle(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "Bad Request"
	case http.StatusUnauthorized:
		return "Unauthorized"
	case http.StatusNotFound:
		return "Not Found"
	case http.StatusTooManyRequests:
		return "Too Many Requests"
	case http.StatusInternalServerError:
		return "Internal Server Error"
	default:
		return "Error"
	}
}
