package repository

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// ============================================================================
// TASK-UC001-020: Unit tests for UserRepository interface
// ============================================================================

// TestFilters_NewFilters tests that NewFilters creates a Filters instance with correct defaults.
func TestFilters_NewFilters(t *testing.T) {
	filters := NewFilters()

	assert.Equal(t, 100, filters.Limit, "Default limit should be 100")
	assert.Equal(t, 0, filters.Offset, "Default offset should be 0")
	assert.Equal(t, "created_at", filters.SortBy, "Default sort field should be created_at")
	assert.Equal(t, "desc", filters.SortOrder, "Default sort order should be desc")
	assert.Nil(t, filters.Status, "Default status should be nil")
	assert.Nil(t, filters.UserType, "Default user type should be nil")
}

// TestFilters_WithStatus tests the WithStatus builder method.
func TestFilters_WithStatus(t *testing.T) {
	tests := []struct {
		name           string
		status         string
		expectedStatus string
	}{
		{
			name:           "set status to active",
			status:         "active",
			expectedStatus: "active",
		},
		{
			name:           "set status to inactive",
			status:         "inactive",
			expectedStatus: "inactive",
		},
		{
			name:           "set status to suspended",
			status:         "suspended",
			expectedStatus: "suspended",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filters := NewFilters().WithStatus(tt.status)

			assert.NotNil(t, filters.Status, "Status should not be nil")
			assert.Equal(t, tt.expectedStatus, *filters.Status, "Status should match expected value")
		})
	}
}

// TestFilters_WithUserType tests the WithUserType builder method.
func TestFilters_WithUserType(t *testing.T) {
	tests := []struct {
		name             string
		userType         string
		expectedUserType string
	}{
		{
			name:             "set user type to human",
			userType:         "human",
			expectedUserType: "human",
		},
		{
			name:             "set user type to service_account",
			userType:         "service_account",
			expectedUserType: "service_account",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filters := NewFilters().WithUserType(tt.userType)

			assert.NotNil(t, filters.UserType, "UserType should not be nil")
			assert.Equal(t, tt.expectedUserType, *filters.UserType, "UserType should match expected value")
		})
	}
}

// TestFilters_WithPagination tests the WithPagination builder method.
func TestFilters_WithPagination(t *testing.T) {
	tests := []struct {
		name           string
		limit          int
		offset         int
		expectedLimit  int
		expectedOffset int
	}{
		{
			name:           "set pagination with limit 50, offset 0",
			limit:          50,
			offset:         0,
			expectedLimit:  50,
			expectedOffset: 0,
		},
		{
			name:           "set pagination with limit 100, offset 100",
			limit:          100,
			offset:         100,
			expectedLimit:  100,
			expectedOffset: 100,
		},
		{
			name:           "set pagination with limit 1000, offset 5000",
			limit:          1000,
			offset:         5000,
			expectedLimit:  1000,
			expectedOffset: 5000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filters := NewFilters().WithPagination(tt.limit, tt.offset)

			assert.Equal(t, tt.expectedLimit, filters.Limit, "Limit should match expected value")
			assert.Equal(t, tt.expectedOffset, filters.Offset, "Offset should match expected value")
		})
	}
}

// TestFilters_WithSort tests the WithSort builder method.
func TestFilters_WithSort(t *testing.T) {
	tests := []struct {
		name              string
		sortBy            string
		sortOrder         string
		expectedSortBy    string
		expectedSortOrder string
	}{
		{
			name:              "sort by created_at ascending",
			sortBy:            "created_at",
			sortOrder:         "asc",
			expectedSortBy:    "created_at",
			expectedSortOrder: "asc",
		},
		{
			name:              "sort by email descending",
			sortBy:            "email",
			sortOrder:         "desc",
			expectedSortBy:    "email",
			expectedSortOrder: "desc",
		},
		{
			name:              "sort by display_name ascending",
			sortBy:            "display_name",
			sortOrder:         "asc",
			expectedSortBy:    "display_name",
			expectedSortOrder: "asc",
		},
		{
			name:              "sort by updated_at descending",
			sortBy:            "updated_at",
			sortOrder:         "desc",
			expectedSortBy:    "updated_at",
			expectedSortOrder: "desc",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filters := NewFilters().WithSort(tt.sortBy, tt.sortOrder)

			assert.Equal(t, tt.expectedSortBy, filters.SortBy, "SortBy should match expected value")
			assert.Equal(t, tt.expectedSortOrder, filters.SortOrder, "SortOrder should match expected value")
		})
	}
}

// TestFilters_BuilderChaining tests that builder methods can be chained.
func TestFilters_BuilderChaining(t *testing.T) {
	status := "active"
	userType := "human"

	filters := NewFilters().
		WithStatus(status).
		WithUserType(userType).
		WithPagination(50, 100).
		WithSort("email", "asc")

	assert.NotNil(t, filters.Status, "Status should not be nil")
	assert.Equal(t, "active", *filters.Status, "Status should be active")

	assert.NotNil(t, filters.UserType, "UserType should not be nil")
	assert.Equal(t, "human", *filters.UserType, "UserType should be human")

	assert.Equal(t, 50, filters.Limit, "Limit should be 50")
	assert.Equal(t, 100, filters.Offset, "Offset should be 100")
	assert.Equal(t, "email", filters.SortBy, "SortBy should be email")
	assert.Equal(t, "asc", filters.SortOrder, "SortOrder should be asc")
}

// TestValidationError_Error tests the Error method of ValidationError.
func TestValidationError_Error(t *testing.T) {
	tests := []struct {
		name          string
		validationErr *ValidationError
		expectedMsg   string
	}{
		{
			name: "validation error without value",
			validationErr: &ValidationError{
				Field:   "email",
				Message: "email is required",
			},
			expectedMsg: "validation error on field 'email': email is required",
		},
		{
			name: "validation error with value",
			validationErr: &ValidationError{
				Field:   "display_name",
				Message: "display_name must be at least 2 characters",
				Value:   "A",
			},
			expectedMsg: "validation error on field 'display_name': display_name must be at least 2 characters (value: A)",
		},
		{
			name: "validation error with numeric value",
			validationErr: &ValidationError{
				Field:   "age",
				Message: "age must be positive",
				Value:   -5,
			},
			expectedMsg: "validation error on field 'age': age must be positive (value: -5)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expectedMsg, tt.validationErr.Error(),
				"Error message should match expected format")
		})
	}
}

// TestNewValidationError tests the NewValidationError constructor.
func TestNewValidationError(t *testing.T) {
	err := NewValidationError("email", "email is required")

	assert.NotNil(t, err, "ValidationError should not be nil")
	assert.Equal(t, "email", err.Field, "Field should be email")
	assert.Equal(t, "email is required", err.Message, "Message should match")
	assert.Nil(t, err.Value, "Value should be nil")
}

// TestNewValidationErrorWithValue tests the NewValidationErrorWithValue constructor.
func TestNewValidationErrorWithValue(t *testing.T) {
	err := NewValidationErrorWithValue("display_name", "display_name too short", "A")

	assert.NotNil(t, err, "ValidationError should not be nil")
	assert.Equal(t, "display_name", err.Field, "Field should be display_name")
	assert.Equal(t, "display_name too short", err.Message, "Message should match")
	assert.Equal(t, "A", err.Value, "Value should be A")
}

// TestIsNotFound tests the IsNotFound helper function.
func TestIsNotFound(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "ErrNotFound returns true",
			err:      ErrNotFound,
			expected: true,
		},
		{
			name:     "other error returns false",
			err:      ErrEmailExists,
			expected: false,
		},
		{
			name:     "nil error returns false",
			err:      nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, IsNotFound(tt.err),
				"IsNotFound should return %v for %v", tt.expected, tt.err)
		})
	}
}

// TestIsEmailExists tests the IsEmailExists helper function.
func TestIsEmailExists(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "ErrEmailExists returns true",
			err:      ErrEmailExists,
			expected: true,
		},
		{
			name:     "other error returns false",
			err:      ErrNotFound,
			expected: false,
		},
		{
			name:     "nil error returns false",
			err:      nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, IsEmailExists(tt.err),
				"IsEmailExists should return %v for %v", tt.expected, tt.err)
		})
	}
}

// TestIsValidation tests the IsValidation helper function.
func TestIsValidation(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "ErrValidation returns true",
			err:      ErrValidation,
			expected: true,
		},
		{
			name:     "ValidationError returns true",
			err:      NewValidationError("email", "email is required"),
			expected: true,
		},
		{
			name:     "other error returns false",
			err:      ErrNotFound,
			expected: false,
		},
		{
			name:     "nil error returns false",
			err:      nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, IsValidation(tt.err),
				"IsValidation should return %v for %v", tt.expected, tt.err)
		})
	}
}

// TestIsTenantNotFound tests the IsTenantNotFound helper function.
func TestIsTenantNotFound(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "ErrTenantNotFound returns true",
			err:      ErrTenantNotFound,
			expected: true,
		},
		{
			name:     "other error returns false",
			err:      ErrNotFound,
			expected: false,
		},
		{
			name:     "nil error returns false",
			err:      nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, IsTenantNotFound(tt.err),
				"IsTenantNotFound should return %v for %v", tt.expected, tt.err)
		})
	}
}

// TestIsConcurrentModification tests the IsConcurrentModification helper function.
func TestIsConcurrentModification(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected bool
	}{
		{
			name:     "ErrConcurrentModification returns true",
			err:      ErrConcurrentModification,
			expected: true,
		},
		{
			name:     "other error returns false",
			err:      ErrNotFound,
			expected: false,
		},
		{
			name:     "nil error returns false",
			err:      nil,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, IsConcurrentModification(tt.err),
				"IsConcurrentModification should return %v for %v", tt.expected, tt.err)
		})
	}
}

// TestSentinelErrors_Identity tests that sentinel errors maintain identity.
func TestSentinelErrors_Identity(t *testing.T) {
	tests := []struct {
		name string
		err1 error
		err2 error
	}{
		{
			name: "ErrNotFound maintains identity",
			err1: ErrNotFound,
			err2: ErrNotFound,
		},
		{
			name: "ErrEmailExists maintains identity",
			err1: ErrEmailExists,
			err2: ErrEmailExists,
		},
		{
			name: "ErrValidation maintains identity",
			err1: ErrValidation,
			err2: ErrValidation,
		},
		{
			name: "ErrTenantNotFound maintains identity",
			err1: ErrTenantNotFound,
			err2: ErrTenantNotFound,
		},
		{
			name: "ErrConcurrentModification maintains identity",
			err1: ErrConcurrentModification,
			err2: ErrConcurrentModification,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.err1, tt.err2,
				"Sentinel errors should maintain identity")
		})
	}
}
