package repository

import (
	"errors"
	"fmt"
)

// Sentinel errors for repository operations.
//
// These errors are used to communicate specific failure scenarios from the
// repository layer to the service layer, which then maps them to appropriate
// HTTP status codes.
var (
	// ErrNotFound indicates that the requested resource was not found.
	// This can occur when:
	//   - User doesn't exist
	//   - User belongs to a different tenant (RLS policy blocks access)
	//   - User was soft-deleted (status='suspended')
	//
	// HTTP Status: 404 Not Found
	ErrNotFound = errors.New("resource not found")

	// ErrEmailExists indicates that a user with the specified email already exists.
	// Returned when attempting to create a user with a duplicate email within the same tenant.
	// The unique constraint is (tenant_id, email).
	//
	// HTTP Status: 409 Conflict
	ErrEmailExists = errors.New("email already exists in this tenant")

	// ErrValidation indicates that the input data failed validation.
	// This can occur when:
	//   - Required fields are missing
	//   - Field values violate constraints (length, format, etc.)
	//   - Business rules are violated
	//
	// HTTP Status: 400 Bad Request
	ErrValidation = errors.New("validation error")

	// ErrTenantNotFound indicates that the specified tenant doesn't exist.
	// This can occur when attempting to create a user for a non-existent tenant.
	//
	// HTTP Status: 404 Not Found
	ErrTenantNotFound = errors.New("tenant not found")

	// ErrConcurrentModification indicates that the resource was modified by another request.
	// This can occur when using optimistic locking or version-based concurrency control.
	//
	// HTTP Status: 409 Conflict
	ErrConcurrentModification = errors.New("resource was modified concurrently")
)

// ValidationError represents a validation error for a specific field.
type ValidationError struct {
	Field   string      // Field name that failed validation
	Message string      // Human-readable error message
	Value   interface{} // The invalid value (optional, for debugging)
}

// Error implements the error interface.
func (e *ValidationError) Error() string {
	if e.Value != nil {
		return fmt.Sprintf("validation error on field '%s': %s (value: %v)", e.Field, e.Message, e.Value)
	}
	return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}

// NewValidationError creates a new ValidationError.
func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: message,
	}
}

// NewValidationErrorWithValue creates a new ValidationError with the invalid value.
func NewValidationErrorWithValue(field, message string, value interface{}) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: message,
		Value:   value,
	}
}

// IsNotFound checks if an error is ErrNotFound.
func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound)
}

// IsEmailExists checks if an error is ErrEmailExists.
func IsEmailExists(err error) bool {
	return errors.Is(err, ErrEmailExists)
}

// IsValidation checks if an error is a validation error.
func IsValidation(err error) bool {
	var validationErr *ValidationError
	return errors.Is(err, ErrValidation) || errors.As(err, &validationErr)
}

// IsTenantNotFound checks if an error is ErrTenantNotFound.
func IsTenantNotFound(err error) bool {
	return errors.Is(err, ErrTenantNotFound)
}

// IsConcurrentModification checks if an error is ErrConcurrentModification.
func IsConcurrentModification(err error) bool {
	return errors.Is(err, ErrConcurrentModification)
}
