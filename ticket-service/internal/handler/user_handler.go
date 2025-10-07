package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/oneops/ticket-service/internal/domain/user"
	"github.com/oneops/ticket-service/internal/repository"
	"github.com/oneops/ticket-service/internal/service"
)

// CreateUserRequest represents the HTTP request body for creating a user.
type CreateUserRequest struct {
	Email             string                 `json:"email" binding:"required,email,max=255"`
	DisplayName       string                 `json:"display_name" binding:"required,min=2,max=255"`
	UserType          user.UserType          `json:"user_type,omitempty"`
	AuthMethod        user.AuthMethod        `json:"auth_method,omitempty"`
	ProfileAttributes map[string]interface{} `json:"profile_attributes,omitempty"`
	RoleIDs           []uuid.UUID            `json:"role_ids,omitempty"`
}

// UpdateUserRequest represents the HTTP request body for updating a user.
type UpdateUserRequest struct {
	DisplayName       *string                `json:"display_name,omitempty" binding:"omitempty,min=2,max=255"`
	ProfileAttributes map[string]interface{} `json:"profile_attributes,omitempty"`
}

// BulkUserRequest represents the HTTP request body for bulk user operations.
type BulkUserRequest struct {
	Operation string              `json:"operation" binding:"required,oneof=create update deactivate"`
	DryRun    bool                `json:"dry_run"`
	Users     []CreateUserRequest `json:"users" binding:"required,min=1,max=10000,dive"`
}

// UserResponse represents the HTTP response for a user.
type UserResponse struct {
	UserID            uuid.UUID              `json:"user_id"`
	TenantID          uuid.UUID              `json:"tenant_id"`
	Email             string                 `json:"email"`
	DisplayName       string                 `json:"display_name"`
	Status            string                 `json:"status"`
	UserType          string                 `json:"user_type"`
	AuthMethod        *string                `json:"auth_method,omitempty"`
	ProfileAttributes map[string]interface{} `json:"profile_attributes,omitempty"`
	CreatedAt         time.Time              `json:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at"`
	DeactivatedAt     *time.Time             `json:"deactivated_at,omitempty"`
}

// UserListResponse represents a paginated list of users.
type UserListResponse struct {
	Users      []UserResponse `json:"users"`
	TotalCount int64          `json:"total_count"`
	Limit      int            `json:"limit"`
	Offset     int            `json:"offset"`
}

// BulkUserResponse represents the response for bulk user operations.
type BulkUserResponse struct {
	TotalProcessed int                       `json:"total_processed"`
	SuccessCount   int                       `json:"success_count"`
	FailureCount   int                       `json:"failure_count"`
	Errors         []user.BulkOperationError `json:"errors,omitempty"`
	CreatedUserIDs []uuid.UUID               `json:"created_user_ids,omitempty"`
	DryRun         bool                      `json:"dry_run"`
}

// ErrorResponse represents an HTTP error response.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

// JWTClaims represents JWT token claims.
// Note: This is a placeholder. In production, this should match your auth middleware.
type JWTClaims struct {
	UserID   uuid.UUID `json:"user_id"`
	TenantID uuid.UUID `json:"tenant_id"`
	Email    string    `json:"email"`
	Roles    []string  `json:"roles,omitempty"`
}

// UserHandler handles HTTP requests for user operations.
type UserHandler struct {
	userService service.UserService
	// Note: authzService would be added when authorization is implemented
}

// NewUserHandler creates a new UserHandler instance.
func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// CreateUser handles POST /v1/users requests.
//
// TASK-UC001-060: Request parsing
// TASK-UC001-061: Extract tenant from JWT
// TASK-UC001-062: Check permission
// TASK-UC001-063: Map request to service input
// TASK-UC001-064: Call service
// TASK-UC001-065: Error response mapping
// TASK-UC001-066: Success response mapping
func (h *UserHandler) CreateUser(c *gin.Context) {
	// TASK-UC001-060: Parse and bind JSON request body
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	// TASK-UC001-061: Extract tenant_id from JWT claims
	// Note: In production, this would be set by authentication middleware
	// For now, we'll use a placeholder approach
	var tenantID, actorUserID uuid.UUID

	// Try to get claims from context (set by auth middleware)
	if claims, exists := c.Get("claims"); exists {
		if jwtClaims, ok := claims.(*JWTClaims); ok {
			tenantID = jwtClaims.TenantID
			actorUserID = jwtClaims.UserID
		}
	}

	// If not set by middleware, try to get from headers (for testing)
	if tenantID == uuid.Nil {
		if tid := c.GetHeader("X-Tenant-ID"); tid != "" {
			if parsed, err := uuid.Parse(tid); err == nil {
				tenantID = parsed
			}
		}
	}

	if actorUserID == uuid.Nil {
		if uid := c.GetHeader("X-User-ID"); uid != "" {
			if parsed, err := uuid.Parse(uid); err == nil {
				actorUserID = parsed
			}
		}
	}

	// Create context with tenant and actor IDs
	ctx := context.WithValue(c.Request.Context(), "tenant_id", tenantID)
	ctx = context.WithValue(ctx, "actor_user_id", actorUserID)

	// TASK-UC001-062: Check permission
	// Note: This requires AuthzService which will be implemented later
	// For now, we'll log a placeholder
	// TODO: Implement authorization check when AuthzService is available
	// allowed, err := h.authzService.Authorize(ctx, AuthzRequest{
	//     UserID:   actorUserID,
	//     TenantID: tenantID,
	//     Action:   "user:create",
	// })
	// if err != nil || !allowed {
	//     c.JSON(403, ErrorResponse{Error: "forbidden", Message: "insufficient permissions"})
	//     return
	// }

	// TASK-UC001-063: Map HTTP request to service input DTO
	input := user.CreateUserInput{
		TenantID:          tenantID,
		Email:             req.Email,
		DisplayName:       req.DisplayName,
		UserType:          req.UserType,
		AuthMethod:        req.AuthMethod,
		ProfileAttributes: req.ProfileAttributes,
		RoleIDs:           req.RoleIDs,
	}

	// TASK-UC001-064: Call UserService.CreateUser
	createdUser, err := h.userService.CreateUser(ctx, input)

	// TASK-UC001-065: Map service errors to HTTP responses
	if err != nil {
		switch {
		case errors.Is(err, repository.ErrEmailExists):
			c.JSON(http.StatusConflict, ErrorResponse{
				Error:   "email_already_exists",
				Message: "A user with this email already exists in this tenant",
			})
		case errors.Is(err, service.ErrMissingTenantContext):
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "missing_tenant_context",
				Message: "Tenant ID is required but not found in request context",
			})
		case errors.Is(err, service.ErrInvalidInput):
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "validation_error",
				Message: err.Error(),
			})
		case errors.Is(err, repository.ErrTenantNotFound):
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "tenant_not_found",
				Message: "The specified tenant does not exist",
			})
		default:
			// Check if it's a ValidationError
			var validationErr *user.ValidationError
			if errors.As(err, &validationErr) {
				c.JSON(http.StatusBadRequest, ErrorResponse{
					Error:   "validation_error",
					Message: validationErr.Error(),
				})
				return
			}

			// Generic internal error
			c.JSON(http.StatusInternalServerError, ErrorResponse{
				Error:   "internal_error",
				Message: "An internal error occurred while creating the user",
			})
		}
		return
	}

	// TASK-UC001-066: Map User entity to HTTP response
	response := mapUserToResponse(createdUser)
	c.JSON(http.StatusCreated, response)
}

// GetUser handles GET /v1/users/:id requests.
func (h *UserHandler) GetUser(c *gin.Context) {
	// Parse user ID from path
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_user_id",
			Message: "User ID must be a valid UUID",
		})
		return
	}

	// Extract tenant ID from context
	tenantID, _ := extractTenantID(c)
	ctx := context.WithValue(c.Request.Context(), "tenant_id", tenantID)

	// Get user from service
	user, err := h.userService.GetUserByID(ctx, userID, tenantID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "user_not_found",
				Message: "User not found",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "internal_error",
			Message: "An error occurred while fetching the user",
		})
		return
	}

	response := mapUserToResponse(user)
	c.JSON(http.StatusOK, response)
}

// ListUsers handles GET /v1/users requests.
func (h *UserHandler) ListUsers(c *gin.Context) {
	// Extract tenant ID from context
	tenantID, _ := extractTenantID(c)
	ctx := context.WithValue(c.Request.Context(), "tenant_id", tenantID)

	// Parse query parameters
	filters := parseFilters(c)

	// Get users from service
	users, totalCount, err := h.userService.ListUsers(ctx, tenantID, filters)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "internal_error",
			Message: "An error occurred while fetching users",
		})
		return
	}

	// Map to response
	userResponses := make([]UserResponse, len(users))
	for i, u := range users {
		userResponses[i] = mapUserToResponse(u)
	}

	response := UserListResponse{
		Users:      userResponses,
		TotalCount: totalCount,
		Limit:      filters.Limit,
		Offset:     filters.Offset,
	}

	c.JSON(http.StatusOK, response)
}

// UpdateUser handles PATCH /v1/users/:id requests.
func (h *UserHandler) UpdateUser(c *gin.Context) {
	// Parse user ID from path
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_user_id",
			Message: "User ID must be a valid UUID",
		})
		return
	}

	// Parse request body
	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	// Extract tenant and actor IDs
	tenantID, actorUserID := extractTenantID(c)
	ctx := context.WithValue(c.Request.Context(), "tenant_id", tenantID)
	ctx = context.WithValue(ctx, "actor_user_id", actorUserID)

	// Map to service input
	input := user.UpdateUserInput{
		DisplayName:       req.DisplayName,
		ProfileAttributes: req.ProfileAttributes,
	}

	// Call service
	updatedUser, err := h.userService.UpdateUser(ctx, userID, input)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "user_not_found",
				Message: "User not found",
			})
			return
		}

		var validationErr *user.ValidationError
		if errors.As(err, &validationErr) {
			c.JSON(http.StatusBadRequest, ErrorResponse{
				Error:   "validation_error",
				Message: validationErr.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "internal_error",
			Message: "An error occurred while updating the user",
		})
		return
	}

	response := mapUserToResponse(updatedUser)
	c.JSON(http.StatusOK, response)
}

// DeactivateUser handles DELETE /v1/users/:id requests.
func (h *UserHandler) DeactivateUser(c *gin.Context) {
	// Parse user ID from path
	userIDStr := c.Param("id")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_user_id",
			Message: "User ID must be a valid UUID",
		})
		return
	}

	// Extract tenant and actor IDs
	tenantID, actorUserID := extractTenantID(c)
	ctx := context.WithValue(c.Request.Context(), "tenant_id", tenantID)
	ctx = context.WithValue(ctx, "actor_user_id", actorUserID)

	// Call service
	err = h.userService.DeactivateUser(ctx, userID, tenantID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			c.JSON(http.StatusNotFound, ErrorResponse{
				Error:   "user_not_found",
				Message: "User not found or already deactivated",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "internal_error",
			Message: "An error occurred while deactivating the user",
		})
		return
	}

	c.Status(http.StatusNoContent)
}

// BulkCreateUsers handles POST /v1/users/bulk requests.
//
// TASK-UC001-067: Request parsing (multipart or JSON)
// TASK-UC001-068: Dry-run flag handling
// TASK-UC001-069: Call service and return results
func (h *UserHandler) BulkCreateUsers(c *gin.Context) {
	// TASK-UC001-067: Parse bulk request (JSON array)
	// Note: CSV parsing can be added later if needed
	var req BulkUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	// Extract tenant and actor IDs
	tenantID, actorUserID := extractTenantID(c)
	ctx := context.WithValue(c.Request.Context(), "tenant_id", tenantID)
	ctx = context.WithValue(ctx, "actor_user_id", actorUserID)

	// Map HTTP requests to service inputs
	userInputs := make([]user.CreateUserInput, len(req.Users))
	for i, userReq := range req.Users {
		userInputs[i] = user.CreateUserInput{
			TenantID:          tenantID,
			Email:             userReq.Email,
			DisplayName:       userReq.DisplayName,
			UserType:          userReq.UserType,
			AuthMethod:        userReq.AuthMethod,
			ProfileAttributes: userReq.ProfileAttributes,
			RoleIDs:           userReq.RoleIDs,
		}
	}

	// TASK-UC001-068: Check dry_run flag
	// TASK-UC001-069: Call service and return results
	result, err := h.userService.BulkCreateUsers(ctx, userInputs, req.DryRun)
	if err != nil {
		c.JSON(http.StatusInternalServerError, ErrorResponse{
			Error:   "internal_error",
			Message: "An error occurred during bulk user creation",
		})
		return
	}

	// Map to response
	response := BulkUserResponse{
		TotalProcessed: result.TotalProcessed,
		SuccessCount:   result.SuccessCount,
		FailureCount:   result.FailureCount,
		Errors:         result.Errors,
		CreatedUserIDs: result.CreatedUserIDs,
		DryRun:         result.DryRun,
	}

	c.JSON(http.StatusOK, response)
}

// Helper functions

// mapUserToResponse converts a User entity to UserResponse.
func mapUserToResponse(u *user.User) UserResponse {
	response := UserResponse{
		UserID:            u.UserID,
		TenantID:          u.TenantID,
		Email:             u.Email,
		DisplayName:       u.DisplayName,
		Status:            string(u.Status),
		UserType:          string(u.UserType),
		ProfileAttributes: u.ProfileAttributes,
		CreatedAt:         u.CreatedAt,
		UpdatedAt:         u.UpdatedAt,
		DeactivatedAt:     u.DeactivatedAt,
	}

	if u.AuthMethod != nil {
		method := string(*u.AuthMethod)
		response.AuthMethod = &method
	}

	return response
}

// extractTenantID extracts tenant ID from context or headers.
func extractTenantID(c *gin.Context) (tenantID, actorUserID uuid.UUID) {
	// Try to get from JWT claims first
	if claims, exists := c.Get("claims"); exists {
		if jwtClaims, ok := claims.(*JWTClaims); ok {
			tenantID = jwtClaims.TenantID
			actorUserID = jwtClaims.UserID
			return
		}
	}

	// Fallback to headers (for testing)
	if tid := c.GetHeader("X-Tenant-ID"); tid != "" {
		if parsed, err := uuid.Parse(tid); err == nil {
			tenantID = parsed
		}
	}

	if uid := c.GetHeader("X-User-ID"); uid != "" {
		if parsed, err := uuid.Parse(uid); err == nil {
			actorUserID = parsed
		}
	}

	return
}

// parseFilters parses query parameters into repository.Filters.
func parseFilters(c *gin.Context) repository.Filters {
	filters := repository.NewFilters()

	// Parse status filter
	if status := c.Query("status"); status != "" {
		filters.Status = &status
	}

	// Parse user_type filter
	if userType := c.Query("user_type"); userType != "" {
		filters.UserType = &userType
	}

	// Parse pagination
	if limit := c.Query("limit"); limit != "" {
		if parsed, err := parseInt(limit); err == nil && parsed > 0 {
			filters.Limit = parsed
		}
	}

	if offset := c.Query("offset"); offset != "" {
		if parsed, err := parseInt(offset); err == nil && parsed >= 0 {
			filters.Offset = parsed
		}
	}

	// Parse sorting
	if sortBy := c.Query("sort_by"); sortBy != "" {
		filters.SortBy = sortBy
	}

	if sortOrder := c.Query("sort_order"); sortOrder != "" {
		filters.SortOrder = sortOrder
	}

	return filters
}

// parseInt parses a string to int.
func parseInt(s string) (int, error) {
	var i int
	_, err := fmt.Sscanf(s, "%d", &i)
	return i, err
}
