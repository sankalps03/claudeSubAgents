package contract

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// ============================================================================
// TASK-UC001-014: Contract test - POST /v1/users/bulk request schema
// ============================================================================

func TestBulkUserContract_RequestSchema(t *testing.T) {
	spec := loadOpenAPISpec(t, "../../../specs/001-oneops-user-access/UC-001/api-contracts.yaml")

	t.Run("valid bulk create request", func(t *testing.T) {
		validReq := BulkUserRequest{
			Operation: "create",
			DryRun:    false,
			Users: []CreateUserRequest{
				{
					TenantID:    uuid.New(),
					Email:       "user1@example.com",
					DisplayName: "User 1",
				},
				{
					TenantID:    uuid.New(),
					Email:       "user2@example.com",
					DisplayName: "User 2",
				},
			},
		}

		assert.True(t, validateAgainstSchema(t, spec, "BulkUserRequest", validReq),
			"Valid bulk create request should pass schema validation")
	})

	t.Run("valid bulk create with dry_run", func(t *testing.T) {
		validReq := BulkUserRequest{
			Operation: "create",
			DryRun:    true,
			Users: []CreateUserRequest{
				{
					TenantID:    uuid.New(),
					Email:       "user1@example.com",
					DisplayName: "User 1",
				},
			},
		}

		assert.True(t, validateAgainstSchema(t, spec, "BulkUserRequest", validReq),
			"Bulk create with dry_run=true should pass schema validation")
	})

	t.Run("invalid - missing operation", func(t *testing.T) {
		invalidReq := BulkUserRequest{
			// Operation missing
			Users: []CreateUserRequest{
				{
					TenantID:    uuid.New(),
					Email:       "user1@example.com",
					DisplayName: "User 1",
				},
			},
		}

		assert.False(t, validateAgainstSchema(t, spec, "BulkUserRequest", invalidReq),
			"Request missing required 'operation' field should fail validation")
	})

	t.Run("invalid - invalid operation value", func(t *testing.T) {
		invalidReq := BulkUserRequest{
			Operation: "delete", // Not in enum (create, update, deactivate)
			Users: []CreateUserRequest{
				{
					TenantID:    uuid.New(),
					Email:       "user1@example.com",
					DisplayName: "User 1",
				},
			},
		}

		assert.False(t, validateAgainstSchema(t, spec, "BulkUserRequest", invalidReq),
			"Invalid operation value should fail validation")
	})

	t.Run("invalid - empty users array", func(t *testing.T) {
		invalidReq := BulkUserRequest{
			Operation: "create",
			Users:     []CreateUserRequest{},
		}

		assert.False(t, validateAgainstSchema(t, spec, "BulkUserRequest", invalidReq),
			"Empty users array should fail validation (minItems: 1)")
	})

	t.Run("invalid - exceeds max users (10,000)", func(t *testing.T) {
		// Create 10,001 users
		users := make([]CreateUserRequest, 10001)
		for i := range users {
			users[i] = CreateUserRequest{
				TenantID:    uuid.New(),
				Email:       "user@example.com",
				DisplayName: "User",
			}
		}

		invalidReq := BulkUserRequest{
			Operation: "create",
			Users:     users,
		}

		assert.False(t, validateAgainstSchema(t, spec, "BulkUserRequest", invalidReq),
			"Users array exceeding 10,000 items should fail validation")
	})

	t.Run("invalid - user validation fails", func(t *testing.T) {
		invalidReq := BulkUserRequest{
			Operation: "create",
			Users: []CreateUserRequest{
				{
					TenantID:    uuid.New(),
					Email:       "valid@example.com",
					DisplayName: "Valid User",
				},
				{
					TenantID: uuid.New(),
					Email:    "invalid@example.com",
					// DisplayName missing - should fail individual user validation
				},
			},
		}

		assert.False(t, validateAgainstSchema(t, spec, "BulkUserRequest", invalidReq),
			"Bulk request with invalid user should fail validation")
	})
}

// ============================================================================
// TASK-UC001-015: Contract test - POST /v1/users/bulk 200 response
// ============================================================================

func TestBulkUserContract_200Response(t *testing.T) {
	spec := loadOpenAPISpec(t, "../../../specs/001-oneops-user-access/UC-001/api-contracts.yaml")

	t.Run("valid bulk response with successes", func(t *testing.T) {
		response := BulkUserResponse{
			TotalProcessed: 100,
			SuccessCount:   95,
			FailureCount:   5,
			DryRun:         false,
			Errors: []BulkOperationError{
				{Index: 10, Email: "user10@example.com", Error: "email_already_exists"},
				{Index: 25, Email: "user25@example.com", Error: "validation_error"},
			},
			CreatedUserIDs: []uuid.UUID{uuid.New(), uuid.New()},
		}

		assert.True(t, validateAgainstSchema(t, spec, "BulkUserResponse", response),
			"Valid bulk response should pass schema validation")

		assert.Equal(t, response.TotalProcessed, response.SuccessCount+response.FailureCount,
			"Total processed should equal success + failure counts")
	})

	t.Run("valid dry-run response", func(t *testing.T) {
		response := BulkUserResponse{
			TotalProcessed: 50,
			SuccessCount:   48,
			FailureCount:   2,
			DryRun:         true,
			Errors: []BulkOperationError{
				{Index: 5, Email: "user5@example.com", Error: "email_too_long"},
			},
		}

		assert.True(t, validateAgainstSchema(t, spec, "BulkUserResponse", response),
			"Dry-run response should pass schema validation")

		assert.True(t, response.DryRun, "Dry-run flag should be true")
	})

	t.Run("valid response with all successes", func(t *testing.T) {
		response := BulkUserResponse{
			TotalProcessed: 100,
			SuccessCount:   100,
			FailureCount:   0,
			DryRun:         false,
			CreatedUserIDs: make([]uuid.UUID, 100),
		}

		for i := range response.CreatedUserIDs {
			response.CreatedUserIDs[i] = uuid.New()
		}

		assert.True(t, validateAgainstSchema(t, spec, "BulkUserResponse", response),
			"Response with all successes should pass schema validation")

		assert.Equal(t, 0, response.FailureCount, "Failure count should be 0")
		assert.Len(t, response.CreatedUserIDs, 100, "Should have 100 created user IDs")
	})

	t.Run("invalid - missing required fields", func(t *testing.T) {
		response := BulkUserResponse{
			// TotalProcessed missing
			SuccessCount: 95,
			FailureCount: 5,
			DryRun:       false,
		}

		assert.False(t, validateAgainstSchema(t, spec, "BulkUserResponse", response),
			"Response missing required total_processed should fail validation")
	})

	t.Run("invalid - negative counts", func(t *testing.T) {
		response := BulkUserResponse{
			TotalProcessed: 100,
			SuccessCount:   -5, // Negative not allowed
			FailureCount:   5,
			DryRun:         false,
		}

		assert.False(t, validateAgainstSchema(t, spec, "BulkUserResponse", response),
			"Response with negative count should fail validation")
	})
}

// ============================================================================
// TASK-UC001-016: Contract test - GET /v1/users response schema
// ============================================================================

func TestListUsersContract_ResponseSchema(t *testing.T) {
	spec := loadOpenAPISpec(t, "../../../specs/001-oneops-user-access/UC-001/api-contracts.yaml")

	t.Run("valid paginated list response", func(t *testing.T) {
		response := UserListResponse{
			Users: []UserResponse{
				{
					UserID:      uuid.New(),
					TenantID:    uuid.New(),
					Email:       "user1@example.com",
					DisplayName: "User 1",
					Status:      "active",
					UserType:    "human",
					CreatedAt:   testTime(),
					UpdatedAt:   testTime(),
				},
				{
					UserID:      uuid.New(),
					TenantID:    uuid.New(),
					Email:       "user2@example.com",
					DisplayName: "User 2",
					Status:      "inactive",
					UserType:    "service_account",
					CreatedAt:   testTime(),
					UpdatedAt:   testTime(),
				},
			},
			Pagination: PaginationResponse{
				Page:       1,
				PageSize:   20,
				TotalCount: 100,
				TotalPages: 5,
			},
		}

		assert.True(t, validateAgainstSchema(t, spec, "UserListResponse", response),
			"Valid list response should pass schema validation")
	})

	t.Run("valid empty list response", func(t *testing.T) {
		response := UserListResponse{
			Users: []UserResponse{},
			Pagination: PaginationResponse{
				Page:       1,
				PageSize:   20,
				TotalCount: 0,
				TotalPages: 0,
			},
		}

		assert.True(t, validateAgainstSchema(t, spec, "UserListResponse", response),
			"Empty list response should pass schema validation")
	})

	t.Run("invalid - missing pagination", func(t *testing.T) {
		response := UserListResponse{
			Users: []UserResponse{},
			// Pagination missing
		}

		assert.False(t, validateAgainstSchema(t, spec, "UserListResponse", response),
			"Response missing pagination should fail validation")
	})
}

// ============================================================================
// TASK-UC001-017: Contract test - GET /v1/users/{user_id} response
// ============================================================================

func TestGetUserContract_ResponseSchema(t *testing.T) {
	spec := loadOpenAPISpec(t, "../../../specs/001-oneops-user-access/UC-001/api-contracts.yaml")

	t.Run("valid get user response", func(t *testing.T) {
		response := UserResponse{
			UserID:      uuid.New(),
			TenantID:    uuid.New(),
			Email:       "user@example.com",
			DisplayName: "Test User",
			Status:      "active",
			UserType:    "human",
			AuthMethod:  "password",
			CreatedAt:   testTime(),
			UpdatedAt:   testTime(),
		}

		assert.True(t, validateAgainstSchema(t, spec, "UserResponse", response),
			"Valid get user response should pass schema validation")
	})

	t.Run("valid 404 error response", func(t *testing.T) {
		errorResponse := ErrorResponse{
			Error:      "user_not_found",
			Message:    "User with ID 123e4567-e89b-12d3-a456-426614174000 not found",
			StatusCode: 404,
		}

		assert.True(t, validateAgainstSchema(t, spec, "ErrorResponse", errorResponse),
			"404 error response should pass schema validation")
	})
}

// ============================================================================
// TASK-UC001-018: Contract test - PATCH /v1/users/{user_id} schemas
// ============================================================================

func TestUpdateUserContract_RequestResponseSchemas(t *testing.T) {
	spec := loadOpenAPISpec(t, "../../../specs/001-oneops-user-access/UC-001/api-contracts.yaml")

	t.Run("valid update request", func(t *testing.T) {
		updateReq := UpdateUserRequest{
			DisplayName:       "Updated Name",
			ProfileAttributes: map[string]interface{}{"department": "Sales"},
		}

		assert.True(t, validateAgainstSchema(t, spec, "UpdateUserRequest", updateReq),
			"Valid update request should pass schema validation")
	})

	t.Run("valid partial update request", func(t *testing.T) {
		updateReq := UpdateUserRequest{
			DisplayName: "Updated Name Only",
		}

		assert.True(t, validateAgainstSchema(t, spec, "UpdateUserRequest", updateReq),
			"Partial update request should pass schema validation")
	})

	t.Run("valid update response", func(t *testing.T) {
		response := UserResponse{
			UserID:      uuid.New(),
			TenantID:    uuid.New(),
			Email:       "user@example.com",
			DisplayName: "Updated Name",
			Status:      "active",
			UserType:    "human",
			CreatedAt:   testTime(),
			UpdatedAt:   testTime(),
		}

		assert.True(t, validateAgainstSchema(t, spec, "UserResponse", response),
			"Valid update response should pass schema validation")
	})

	t.Run("invalid - display_name too short", func(t *testing.T) {
		updateReq := UpdateUserRequest{
			DisplayName: "A", // Less than 2 chars
		}

		assert.False(t, validateAgainstSchema(t, spec, "UpdateUserRequest", updateReq),
			"Update request with display_name < 2 chars should fail validation")
	})

	t.Run("invalid - display_name too long", func(t *testing.T) {
		updateReq := UpdateUserRequest{
			DisplayName: strings.Repeat("A", 256), // More than 255 chars
		}

		assert.False(t, validateAgainstSchema(t, spec, "UpdateUserRequest", updateReq),
			"Update request with display_name > 255 chars should fail validation")
	})
}

// ============================================================================
// TASK-UC001-019: Contract test - DELETE /v1/users/{user_id} response
// ============================================================================

func TestDeactivateUserContract_ResponseSchema(t *testing.T) {
	spec := loadOpenAPISpec(t, "../../../specs/001-oneops-user-access/UC-001/api-contracts.yaml")

	t.Run("valid 204 no content response", func(t *testing.T) {
		// 204 responses have no body, so we just verify the endpoint exists
		pathItem := spec.Paths.Find("/users/{user_id}")
		assert.NotNil(t, pathItem, "DELETE /users/{user_id} endpoint should exist in spec")

		deleteOp := pathItem.Delete
		assert.NotNil(t, deleteOp, "DELETE operation should be defined")

		response204 := deleteOp.Responses.Value("204")
		assert.NotNil(t, response204, "204 response should be defined")
		assert.Equal(t, "User deactivated successfully", response204.Value.Description,
			"204 response description should match spec")
	})

	t.Run("valid 404 error response", func(t *testing.T) {
		errorResponse := ErrorResponse{
			Error:      "user_not_found",
			Message:    "User not found or already deactivated",
			StatusCode: 404,
		}

		assert.True(t, validateAgainstSchema(t, spec, "ErrorResponse", errorResponse),
			"404 error response should pass schema validation")
	})
}

// ============================================================================
// Additional DTOs for bulk and list operations
// ============================================================================

type BulkUserRequest struct {
	Operation string              `json:"operation"`
	DryRun    bool                `json:"dry_run"`
	Users     []CreateUserRequest `json:"users"`
}

type BulkUserResponse struct {
	TotalProcessed int                  `json:"total_processed"`
	SuccessCount   int                  `json:"success_count"`
	FailureCount   int                  `json:"failure_count"`
	Errors         []BulkOperationError `json:"errors,omitempty"`
	CreatedUserIDs []uuid.UUID          `json:"created_user_ids,omitempty"`
	DryRun         bool                 `json:"dry_run"`
}

type BulkOperationError struct {
	Index int    `json:"index"`
	Email string `json:"email,omitempty"`
	Error string `json:"error"`
}

type UserListResponse struct {
	Users      []UserResponse     `json:"users"`
	Pagination PaginationResponse `json:"pagination"`
}

type PaginationResponse struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalCount int `json:"total_count"`
	TotalPages int `json:"total_pages"`
}

// Helper function for consistent test times
func testTime() time.Time {
	return time.Date(2025, 10, 7, 12, 0, 0, 0, time.UTC)
}
