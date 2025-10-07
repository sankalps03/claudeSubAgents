package user

import (
	"fmt"

	"github.com/google/uuid"
)

// CreateUserInput represents the input data transfer object for creating a new user.
//
// This DTO is used by the API layer to accept user creation requests and pass them
// to the service layer. All fields are validated using struct tags compatible with
// go-playground/validator.
//
// Validation Rules:
//   - TenantID: Required, must be valid UUID
//   - Email: Required, must be valid email format, max 255 characters
//   - DisplayName: Required, min 2 characters, max 255 characters
//   - UserType: Optional, must be "human" or "service_account"
//   - AuthMethod: Optional authentication method
//   - ProfileAttributes: Optional flexible JSON attributes
//   - RoleIDs: Optional array of role UUIDs for initial role assignment
type CreateUserInput struct {
	TenantID          uuid.UUID              `json:"tenant_id" validate:"required,uuid"`
	Email             string                 `json:"email" validate:"required,email,max=255"`
	DisplayName       string                 `json:"display_name" validate:"required,min=2,max=255"`
	UserType          UserType               `json:"user_type" validate:"omitempty,oneof=human service_account"`
	AuthMethod        AuthMethod             `json:"auth_method" validate:"omitempty"`
	ProfileAttributes map[string]interface{} `json:"profile_attributes"`
	RoleIDs           []uuid.UUID            `json:"role_ids" validate:"omitempty,dive,uuid"`
}

// Validate performs business logic validation on CreateUserInput.
//
// This method provides additional validation beyond struct tags, including:
//   - UserType and AuthMethod compatibility checks
//   - Service account specific validations
//   - Profile attributes structure validation
//
// Returns an error if validation fails.
func (c *CreateUserInput) Validate() error {
	// Validate tenant ID is not nil
	if c.TenantID == uuid.Nil {
		return &ValidationError{
			Field:   "tenant_id",
			Message: "tenant_id cannot be nil",
		}
	}

	// Validate email is not empty (additional check beyond struct tag)
	if c.Email == "" {
		return &ValidationError{
			Field:   "email",
			Message: "email is required",
		}
	}

	// Validate display name length
	if len(c.DisplayName) < 2 || len(c.DisplayName) > 255 {
		return &ValidationError{
			Field:   "display_name",
			Message: "display_name must be between 2 and 255 characters",
		}
	}

	// Validate UserType if provided
	if c.UserType != "" && !c.UserType.IsValid() {
		return &ValidationError{
			Field:   "user_type",
			Message: fmt.Sprintf("invalid user_type: must be 'human' or 'service_account', got '%s'", c.UserType),
		}
	}

	// Validate AuthMethod if provided
	if c.AuthMethod != "" && !c.AuthMethod.IsValid() {
		return &ValidationError{
			Field:   "auth_method",
			Message: fmt.Sprintf("invalid auth_method: got '%s'", c.AuthMethod),
		}
	}

	// Business rule: Service accounts should use API key authentication
	if c.UserType == UserTypeServiceAccount && c.AuthMethod != "" && c.AuthMethod != AuthMethodAPIKey {
		return &ValidationError{
			Field:   "auth_method",
			Message: "service accounts should use 'api_key' authentication method",
		}
	}

	// Validate role IDs are not nil
	for i, roleID := range c.RoleIDs {
		if roleID == uuid.Nil {
			return &ValidationError{
				Field:   fmt.Sprintf("role_ids[%d]", i),
				Message: "role_id cannot be nil",
			}
		}
	}

	return nil
}

// UpdateUserInput represents the input DTO for partial user updates.
//
// This DTO supports partial updates using pointer fields. Only non-nil fields
// will be updated in the database. This follows the PATCH HTTP method semantics.
//
// Validation Rules:
//   - DisplayName: Optional, if provided must be min 2, max 255 characters
//   - ProfileAttributes: Optional, completely replaces existing attributes
//
// Note: Critical fields like Email, TenantID, and UserType cannot be updated
// and are intentionally excluded from this DTO.
type UpdateUserInput struct {
	DisplayName       *string                `json:"display_name,omitempty" validate:"omitempty,min=2,max=255"`
	ProfileAttributes map[string]interface{} `json:"profile_attributes,omitempty"`
}

// Validate performs business logic validation on UpdateUserInput.
//
// Returns an error if validation fails.
func (u *UpdateUserInput) Validate() error {
	// Validate display name if provided
	if u.DisplayName != nil {
		if len(*u.DisplayName) < 2 || len(*u.DisplayName) > 255 {
			return &ValidationError{
				Field:   "display_name",
				Message: "display_name must be between 2 and 255 characters",
			}
		}
	}

	return nil
}

// HasUpdates returns true if at least one field is set for update.
func (u *UpdateUserInput) HasUpdates() bool {
	return u.DisplayName != nil || u.ProfileAttributes != nil
}

// BulkOperation represents the type of bulk operation to perform.
type BulkOperation string

const (
	// BulkOperationCreate creates new users in bulk.
	BulkOperationCreate BulkOperation = "create"

	// BulkOperationUpdate updates existing users in bulk.
	BulkOperationUpdate BulkOperation = "update"

	// BulkOperationDeactivate deactivates users in bulk (soft delete).
	BulkOperationDeactivate BulkOperation = "deactivate"
)

// String returns the string representation of BulkOperation.
func (b BulkOperation) String() string {
	return string(b)
}

// IsValid checks if the BulkOperation is a recognized operation type.
func (b BulkOperation) IsValid() bool {
	switch b {
	case BulkOperationCreate, BulkOperationUpdate, BulkOperationDeactivate:
		return true
	default:
		return false
	}
}

// BulkUserInput represents the input DTO for bulk user operations.
//
// Supports batch operations with dry-run capability for validation-only mode.
// Maximum batch size is 10,000 users to prevent memory exhaustion and ensure
// reasonable processing times.
//
// Validation Rules:
//   - Operation: Required, must be "create", "update", or "deactivate"
//   - DryRun: Optional boolean flag for validation-only mode
//   - Users: Required, min 1 user, max 10,000 users, each user validated individually
//
// Dry-Run Mode:
// When DryRun is true, the system validates all users without persisting changes.
// This is useful for:
//   - Pre-validating CSV imports
//   - Testing bulk operations
//   - Identifying errors before committing changes
type BulkUserInput struct {
	Operation BulkOperation     `json:"operation" validate:"required,oneof=create update deactivate"`
	DryRun    bool              `json:"dry_run"`
	Users     []CreateUserInput `json:"users" validate:"required,min=1,max=10000,dive"`
}

// Validate performs business logic validation on BulkUserInput.
//
// Validates:
//   - Operation is a valid bulk operation type
//   - Users array is within size limits (1-10,000)
//   - Each user in the array passes individual validation
//
// Returns an error if validation fails.
func (b *BulkUserInput) Validate() error {
	// Validate operation
	if !b.Operation.IsValid() {
		return &ValidationError{
			Field:   "operation",
			Message: fmt.Sprintf("invalid operation: must be 'create', 'update', or 'deactivate', got '%s'", b.Operation),
		}
	}

	// Validate users array size
	if len(b.Users) == 0 {
		return &ValidationError{
			Field:   "users",
			Message: "users array cannot be empty, at least 1 user required",
		}
	}

	if len(b.Users) > 10000 {
		return &ValidationError{
			Field:   "users",
			Message: fmt.Sprintf("users array exceeds maximum size of 10,000, got %d users", len(b.Users)),
		}
	}

	// Validate each user individually
	for i, user := range b.Users {
		if err := user.Validate(); err != nil {
			return &ValidationError{
				Field:   fmt.Sprintf("users[%d]", i),
				Message: err.Error(),
			}
		}
	}

	return nil
}

// UserCount returns the number of users in the bulk operation.
func (b *BulkUserInput) UserCount() int {
	return len(b.Users)
}

// IsDryRun returns true if this is a dry-run (validation-only) operation.
func (b *BulkUserInput) IsDryRun() bool {
	return b.DryRun
}

// BulkResult represents the result of a bulk user operation.
//
// Provides detailed success/failure statistics and individual error tracking
// for partial failure scenarios.
type BulkResult struct {
	TotalProcessed int                  `json:"total_processed"`
	SuccessCount   int                  `json:"success_count"`
	FailureCount   int                  `json:"failure_count"`
	Errors         []BulkOperationError `json:"errors,omitempty"`
	CreatedUserIDs []uuid.UUID          `json:"created_user_ids,omitempty"`
	DryRun         bool                 `json:"dry_run"`
}

// BulkOperationError represents an error for a specific user in a bulk operation.
type BulkOperationError struct {
	Index int    `json:"index"`
	Email string `json:"email,omitempty"`
	Error string `json:"error"`
}

// ValidationError represents a validation error for a specific field.
type ValidationError struct {
	Field   string
	Message string
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

// GetField returns the field name that failed validation.
func (e *ValidationError) GetField() string {
	return e.Field
}

// GetMessage returns the validation error message.
func (e *ValidationError) GetMessage() string {
	return e.Message
}
