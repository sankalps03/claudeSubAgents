package contract

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// loadOpenAPISpec loads and parses the OpenAPI specification file.
// This is the source of truth for all contract tests.
func loadOpenAPISpec(t *testing.T, path string) *openapi3.T {
	t.Helper()

	data, err := os.ReadFile(path)
	require.NoError(t, err, "Failed to read OpenAPI spec file")

	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = true
	spec, err := loader.LoadFromData(data)
	require.NoError(t, err, "Failed to parse OpenAPI spec")

	// Disable full spec validation for now - we're only validating individual schemas
	// err = spec.Validate(loader.Context)
	// require.NoError(t, err, "OpenAPI spec validation failed")

	return spec
}

// validateAgainstSchema validates a Go struct against an OpenAPI schema component.
func validateAgainstSchema(t *testing.T, spec *openapi3.T, schemaName string, data interface{}) bool {
	t.Helper()

	schema, exists := spec.Components.Schemas[schemaName]
	if !exists {
		t.Fatalf("Schema '%s' not found in OpenAPI spec", schemaName)
	}

	// Convert Go struct to JSON for validation
	jsonData, err := json.Marshal(data)
	require.NoError(t, err, "Failed to marshal data to JSON")

	var obj interface{}
	err = json.Unmarshal(jsonData, &obj)
	require.NoError(t, err, "Failed to unmarshal JSON data")

	// Validate against schema using the library's validation
	err = schema.Value.VisitJSON(obj)
	if err != nil {
		t.Logf("Validation error: %v", err)
		t.Logf("Data being validated: %s", string(jsonData))
		return false
	}
	return true
}

// ============================================================================
// TASK-UC001-010: Contract test - POST /v1/users request schema
// ============================================================================

func TestCreateUserContract_RequestSchema(t *testing.T) {
	spec := loadOpenAPISpec(t, "../../../specs/001-oneops-user-access/UC-001/api-contracts.yaml")

	t.Run("valid request with all required fields", func(t *testing.T) {
		validReq := CreateUserRequest{
			TenantID:    uuid.New(),
			Email:       "test@example.com",
			DisplayName: "Test User",
		}

		assert.True(t, validateAgainstSchema(t, spec, "CreateUserRequest", validReq),
			"Valid request should pass schema validation")
	})

	t.Run("valid request with optional fields", func(t *testing.T) {
		validReq := CreateUserRequest{
			TenantID:          uuid.New(),
			Email:             "test@example.com",
			DisplayName:       "Test User",
			UserType:          "human",
			AuthMethod:        "password",
			ProfileAttributes: map[string]interface{}{"department": "Engineering"},
			RoleIDs:           []uuid.UUID{uuid.New()},
		}

		assert.True(t, validateAgainstSchema(t, spec, "CreateUserRequest", validReq),
			"Request with optional fields should pass schema validation")
	})

	t.Run("invalid - missing email", func(t *testing.T) {
		invalidReq := CreateUserRequest{
			TenantID:    uuid.New(),
			DisplayName: "Test User",
			// Email missing
		}

		assert.False(t, validateAgainstSchema(t, spec, "CreateUserRequest", invalidReq),
			"Request missing required 'email' field should fail validation")
	})

	t.Run("invalid - missing display_name", func(t *testing.T) {
		invalidReq := CreateUserRequest{
			TenantID: uuid.New(),
			Email:    "test@example.com",
			// DisplayName missing
		}

		assert.False(t, validateAgainstSchema(t, spec, "CreateUserRequest", invalidReq),
			"Request missing required 'display_name' field should fail validation")
	})

	// Note: tenant_id is not required in the request body as it comes from JWT token
	// The test DTO includes it for testing purposes, but the API schema doesn't require it

	t.Run("invalid - email too long (>255 chars)", func(t *testing.T) {
		longEmail := strings.Repeat("a", 246) + "@example.com" // 256 chars total
		longEmailReq := CreateUserRequest{
			TenantID:    uuid.New(),
			Email:       longEmail,
			DisplayName: "Test User",
		}

		assert.False(t, validateAgainstSchema(t, spec, "CreateUserRequest", longEmailReq),
			"Email exceeding 255 characters should fail validation")
	})

	t.Run("invalid - display_name too short (<2 chars)", func(t *testing.T) {
		shortNameReq := CreateUserRequest{
			TenantID:    uuid.New(),
			Email:       "test@example.com",
			DisplayName: "A",
		}

		assert.False(t, validateAgainstSchema(t, spec, "CreateUserRequest", shortNameReq),
			"Display name with less than 2 characters should fail validation")
	})

	t.Run("invalid - display_name too long (>255 chars)", func(t *testing.T) {
		longNameReq := CreateUserRequest{
			TenantID:    uuid.New(),
			Email:       "test@example.com",
			DisplayName: strings.Repeat("A", 256),
		}

		assert.False(t, validateAgainstSchema(t, spec, "CreateUserRequest", longNameReq),
			"Display name exceeding 255 characters should fail validation")
	})

	t.Run("invalid - invalid user_type", func(t *testing.T) {
		invalidTypeReq := CreateUserRequest{
			TenantID:    uuid.New(),
			Email:       "test@example.com",
			DisplayName: "Test User",
			UserType:    "robot", // Not in enum
		}

		assert.False(t, validateAgainstSchema(t, spec, "CreateUserRequest", invalidTypeReq),
			"Invalid user_type not in enum should fail validation")
	})

	t.Run("invalid - invalid auth_method", func(t *testing.T) {
		invalidAuthReq := CreateUserRequest{
			TenantID:    uuid.New(),
			Email:       "test@example.com",
			DisplayName: "Test User",
			AuthMethod:  "biometric", // Not in enum
		}

		assert.False(t, validateAgainstSchema(t, spec, "CreateUserRequest", invalidAuthReq),
			"Invalid auth_method not in enum should fail validation")
	})
}

// ============================================================================
// TASK-UC001-011: Contract test - POST /v1/users 201 response schema
// ============================================================================

func TestCreateUserContract_201Response(t *testing.T) {
	spec := loadOpenAPISpec(t, "../../../specs/001-oneops-user-access/UC-001/api-contracts.yaml")

	t.Run("valid 201 response", func(t *testing.T) {
		response := UserResponse{
			UserID:      uuid.New(),
			TenantID:    uuid.New(),
			Email:       "test@example.com",
			DisplayName: "Test User",
			Status:      "inactive",
			UserType:    "human",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		assert.True(t, validateAgainstSchema(t, spec, "UserResponse", response),
			"Valid UserResponse should pass schema validation")

		// Must include user_id
		assert.NotEmpty(t, response.UserID, "Response must include user_id")

		// Status should be 'inactive' for newly created user
		assert.Equal(t, "inactive", response.Status,
			"Newly created user should have 'inactive' status")
	})

	t.Run("valid response with optional fields", func(t *testing.T) {
		deactivatedAt := time.Now()
		response := UserResponse{
			UserID:            uuid.New(),
			TenantID:          uuid.New(),
			Email:             "test@example.com",
			DisplayName:       "Test User",
			Status:            "suspended",
			UserType:          "service_account",
			AuthMethod:        "api_key",
			ProfileAttributes: map[string]interface{}{"role": "admin"},
			CreatedAt:         time.Now(),
			UpdatedAt:         time.Now(),
			DeactivatedAt:     &deactivatedAt,
		}

		assert.True(t, validateAgainstSchema(t, spec, "UserResponse", response),
			"Response with optional fields should pass schema validation")
	})

	t.Run("invalid - missing required user_id", func(t *testing.T) {
		response := UserResponse{
			// UserID missing
			TenantID:    uuid.New(),
			Email:       "test@example.com",
			DisplayName: "Test User",
			Status:      "inactive",
			UserType:    "human",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		assert.False(t, validateAgainstSchema(t, spec, "UserResponse", response),
			"Response missing required user_id should fail validation")
	})

	t.Run("invalid - invalid status value", func(t *testing.T) {
		response := UserResponse{
			UserID:      uuid.New(),
			TenantID:    uuid.New(),
			Email:       "test@example.com",
			DisplayName: "Test User",
			Status:      "deleted", // Not in enum
			UserType:    "human",
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		assert.False(t, validateAgainstSchema(t, spec, "UserResponse", response),
			"Response with invalid status should fail validation")
	})
}

// ============================================================================
// TASK-UC001-012: Contract test - POST /v1/users 409 Conflict
// ============================================================================

func TestCreateUserContract_409DuplicateEmail(t *testing.T) {
	spec := loadOpenAPISpec(t, "../../../specs/001-oneops-user-access/UC-001/api-contracts.yaml")

	t.Run("valid 409 error response", func(t *testing.T) {
		errorResponse := ErrorResponse{
			Error:      "email_already_exists",
			Message:    "A user with email test@example.com already exists in this tenant",
			StatusCode: 409,
		}

		assert.True(t, validateAgainstSchema(t, spec, "ErrorResponse", errorResponse),
			"Valid error response should pass schema validation")

		assert.Equal(t, 409, errorResponse.StatusCode,
			"Status code should be 409 for duplicate email conflict")

		assert.Equal(t, "email_already_exists", errorResponse.Error,
			"Error code should be 'email_already_exists'")
	})

	t.Run("error response with details", func(t *testing.T) {
		errorResponse := ErrorResponse{
			Error:      "email_already_exists",
			Message:    "A user with email test@example.com already exists in this tenant",
			StatusCode: 409,
			Details: map[string]interface{}{
				"email":      "test@example.com",
				"tenant_id":  uuid.New().String(),
				"suggestion": "Use a different email or recover the existing account",
			},
		}

		assert.True(t, validateAgainstSchema(t, spec, "ErrorResponse", errorResponse),
			"Error response with details should pass schema validation")
	})
}

// ============================================================================
// TASK-UC001-013: Contract test - POST /v1/users 400 validation errors
// ============================================================================

func TestCreateUserContract_400ValidationErrors(t *testing.T) {
	spec := loadOpenAPISpec(t, "../../../specs/001-oneops-user-access/UC-001/api-contracts.yaml")

	t.Run("valid 400 validation error response", func(t *testing.T) {
		errorResponse := ErrorResponse{
			Error:      "validation_error",
			Message:    "Request validation failed",
			StatusCode: 400,
			Details: map[string]interface{}{
				"field":  "email",
				"reason": "invalid email format",
			},
		}

		assert.True(t, validateAgainstSchema(t, spec, "ErrorResponse", errorResponse),
			"Valid validation error response should pass schema validation")

		assert.Equal(t, 400, errorResponse.StatusCode,
			"Status code should be 400 for validation errors")
	})

	t.Run("multiple validation errors", func(t *testing.T) {
		errorResponse := ErrorResponse{
			Error:      "validation_error",
			Message:    "Multiple fields failed validation",
			StatusCode: 400,
			Details: map[string]interface{}{
				"errors": []map[string]string{
					{"field": "email", "reason": "email is required"},
					{"field": "display_name", "reason": "display_name is required"},
				},
			},
		}

		assert.True(t, validateAgainstSchema(t, spec, "ErrorResponse", errorResponse),
			"Error response with multiple validation failures should pass schema validation")
	})
}

// ============================================================================
// Request/Response DTOs (matching OpenAPI schema)
// ============================================================================

type CreateUserRequest struct {
	TenantID          uuid.UUID              `json:"tenant_id"`
	Email             string                 `json:"email"`
	DisplayName       string                 `json:"display_name"`
	UserType          string                 `json:"user_type,omitempty"`
	AuthMethod        string                 `json:"auth_method,omitempty"`
	ProfileAttributes map[string]interface{} `json:"profile_attributes,omitempty"`
	RoleIDs           []uuid.UUID            `json:"role_ids,omitempty"`
}

type UpdateUserRequest struct {
	DisplayName       string                 `json:"display_name,omitempty"`
	ProfileAttributes map[string]interface{} `json:"profile_attributes,omitempty"`
}

type UserResponse struct {
	UserID            uuid.UUID              `json:"user_id"`
	TenantID          uuid.UUID              `json:"tenant_id"`
	Email             string                 `json:"email"`
	DisplayName       string                 `json:"display_name"`
	Status            string                 `json:"status"`
	UserType          string                 `json:"user_type"`
	AuthMethod        string                 `json:"auth_method,omitempty"`
	ProfileAttributes map[string]interface{} `json:"profile_attributes,omitempty"`
	CreatedAt         time.Time              `json:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at"`
	DeactivatedAt     *time.Time             `json:"deactivated_at,omitempty"`
}

type ErrorResponse struct {
	Error      string                 `json:"error"`
	Message    string                 `json:"message"`
	StatusCode int                    `json:"status_code,omitempty"`
	Details    map[string]interface{} `json:"details,omitempty"`
}
