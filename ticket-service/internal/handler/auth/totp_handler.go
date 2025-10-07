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
)

// TOTPHandler handles TOTP authentication endpoints
type TOTPHandler struct {
	totpProvider *auth.TOTPProvider
}

// NewTOTPHandler creates a new TOTP handler
func NewTOTPHandler(totpProvider *auth.TOTPProvider) *TOTPHandler {
	return &TOTPHandler{
		totpProvider: totpProvider,
	}
}

// Setup handles POST /auth/totp/setup
// @Summary Setup TOTP 2FA
// @Description Generate TOTP secret and QR code for Google Authenticator
// @Tags auth
// @Accept json
// @Produce json
// @Param X-Tenant-ID header string true "Tenant ID"
// @Param request body TOTPSetupRequest true "Setup request"
// @Success 201 {object} TOTPSetupResponse
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse "TOTP already enabled"
// @Failure 500 {object} ErrorResponse
// @Router /auth/totp/setup [post]
func (h *TOTPHandler) Setup(c *gin.Context) {
	// Extract tenant ID from header
	tenantIDStr := c.GetHeader("X-Tenant-ID")
	if tenantIDStr == "" {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", "Missing X-Tenant-ID header", "/v1/auth/totp/setup")
		return
	}

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", "Invalid X-Tenant-ID format", "/v1/auth/totp/setup")
		return
	}

	// Parse request body
	var req TOTPSetupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", fmt.Sprintf("Invalid request: %v", err), "/v1/auth/totp/setup")
		return
	}

	// TODO: Get actual user ID from authentication context
	// For now, use a placeholder (this will be replaced with actual auth middleware)
	userID := uuid.New() // PLACEHOLDER

	// Generate TOTP secret, QR code, and backup codes
	totpEntity, qrCode, backupCodes, err := h.totpProvider.GenerateSecret(
		c.Request.Context(),
		tenantID,
		userID,
		req.AccountName,
	)

	if err != nil {
		if errors.Is(err, auth.ErrTOTPAlreadyEnabled) {
			h.errorResponse(c, http.StatusConflict, "totp-already-enabled", "TOTP already enabled for this user", "/v1/auth/totp/setup")
			return
		}
		h.errorResponse(c, http.StatusInternalServerError, "internal-server-error", "Failed to setup TOTP", "/v1/auth/totp/setup")
		return
	}

	// Decrypt secret for display (only shown once during setup)
	// Note: In production, you might want to omit this and only show QR code
	response := TOTPSetupResponse{
		TOTPID:      totpEntity.TOTPID,
		QRCode:      qrCode,
		Secret:      "", // Omitted for security - use QR code
		BackupCodes: backupCodes,
		Message:     "Scan the QR code with Google Authenticator and verify with a 6-digit code",
	}

	c.JSON(http.StatusCreated, response)
}

// Verify handles POST /auth/totp/verify
// @Summary Verify TOTP code
// @Description Verify a 6-digit TOTP code or backup code
// @Tags auth
// @Accept json
// @Produce json
// @Param X-Tenant-ID header string true "Tenant ID"
// @Param request body TOTPVerifyRequest true "Verify request"
// @Success 200 {object} TOTPVerifyResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/totp/verify [post]
func (h *TOTPHandler) Verify(c *gin.Context) {
	// Extract tenant ID from header
	tenantIDStr := c.GetHeader("X-Tenant-ID")
	if tenantIDStr == "" {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", "Missing X-Tenant-ID header", "/v1/auth/totp/verify")
		return
	}

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", "Invalid X-Tenant-ID format", "/v1/auth/totp/verify")
		return
	}

	// Parse request body
	var req TOTPVerifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", fmt.Sprintf("Invalid request: %v", err), "/v1/auth/totp/verify")
		return
	}

	// TODO: Get actual user ID from authentication context
	userID := uuid.New() // PLACEHOLDER

	// Validate TOTP code
	totpEntity, err := h.totpProvider.ValidateCode(
		c.Request.Context(),
		tenantID,
		userID,
		req.Code,
	)

	if err != nil {
		if errors.Is(err, auth.ErrInvalidTOTPCode) {
			h.errorResponse(c, http.StatusUnauthorized, "invalid-totp-code", "Invalid TOTP code", "/v1/auth/totp/verify")
			return
		}
		h.errorResponse(c, http.StatusInternalServerError, "internal-server-error", "Failed to verify TOTP code", "/v1/auth/totp/verify")
		return
	}

	response := TOTPVerifyResponse{
		Verified:             true,
		Message:              "TOTP code verified successfully",
		BackupCodesRemaining: len(totpEntity.BackupCodes),
	}

	c.JSON(http.StatusOK, response)
}

// Disable handles DELETE /auth/totp/disable
// @Summary Disable TOTP 2FA
// @Description Disable TOTP two-factor authentication for the user
// @Tags auth
// @Produce json
// @Param X-Tenant-ID header string true "Tenant ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /auth/totp/disable [delete]
func (h *TOTPHandler) Disable(c *gin.Context) {
	// Extract tenant ID from header
	tenantIDStr := c.GetHeader("X-Tenant-ID")
	if tenantIDStr == "" {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", "Missing X-Tenant-ID header", "/v1/auth/totp/disable")
		return
	}

	tenantID, err := uuid.Parse(tenantIDStr)
	if err != nil {
		h.errorResponse(c, http.StatusBadRequest, "validation-error", "Invalid X-Tenant-ID format", "/v1/auth/totp/disable")
		return
	}

	// TODO: Get actual user ID from authentication context
	userID := uuid.New() // PLACEHOLDER

	// Disable TOTP
	err = h.totpProvider.DisableTOTP(c.Request.Context(), tenantID, userID)
	if err != nil {
		if errors.Is(err, repository.ErrTOTPNotFound) {
			h.errorResponse(c, http.StatusNotFound, "totp-not-found", "TOTP not enabled for this user", "/v1/auth/totp/disable")
			return
		}
		h.errorResponse(c, http.StatusInternalServerError, "internal-server-error", "Failed to disable TOTP", "/v1/auth/totp/disable")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "TOTP disabled successfully",
	})
}

// errorResponse sends a standardized RFC 7807 error response
func (h *TOTPHandler) errorResponse(c *gin.Context, status int, errorType, detail, instance string) {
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
func (h *TOTPHandler) getErrorTitle(status int) string {
	switch status {
	case http.StatusBadRequest:
		return "Bad Request"
	case http.StatusUnauthorized:
		return "Unauthorized"
	case http.StatusNotFound:
		return "Not Found"
	case http.StatusConflict:
		return "Conflict"
	case http.StatusInternalServerError:
		return "Internal Server Error"
	default:
		return "Error"
	}
}
