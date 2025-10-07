package user

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCreateUserInput_Validate tests the Validate method for CreateUserInput.
func TestCreateUserInput_Validate(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateUserInput
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid input with all fields",
			input: CreateUserInput{
				TenantID:          uuid.New(),
				Email:             "test@example.com",
				DisplayName:       "Test User",
				UserType:          UserTypeHuman,
				AuthMethod:        AuthMethodPassword,
				ProfileAttributes: map[string]interface{}{"key": "value"},
				RoleIDs:           []uuid.UUID{uuid.New()},
			},
			wantErr: false,
		},
		{
			name: "valid input with minimal fields",
			input: CreateUserInput{
				TenantID:    uuid.New(),
				Email:       "test@example.com",
				DisplayName: "Test User",
			},
			wantErr: false,
		},
		{
			name: "invalid - nil tenant_id",
			input: CreateUserInput{
				TenantID:    uuid.Nil,
				Email:       "test@example.com",
				DisplayName: "Test User",
			},
			wantErr: true,
			errMsg:  "tenant_id cannot be nil",
		},
		{
			name: "invalid - empty email",
			input: CreateUserInput{
				TenantID:    uuid.New(),
				Email:       "",
				DisplayName: "Test User",
			},
			wantErr: true,
			errMsg:  "email is required",
		},
		{
			name: "invalid - display_name too short",
			input: CreateUserInput{
				TenantID:    uuid.New(),
				Email:       "test@example.com",
				DisplayName: "A",
			},
			wantErr: true,
			errMsg:  "display_name must be between 2 and 255 characters",
		},
		{
			name: "invalid - display_name too long",
			input: CreateUserInput{
				TenantID:    uuid.New(),
				Email:       "test@example.com",
				DisplayName: strings.Repeat("A", 256),
			},
			wantErr: true,
			errMsg:  "display_name must be between 2 and 255 characters",
		},
		{
			name: "invalid - invalid user_type",
			input: CreateUserInput{
				TenantID:    uuid.New(),
				Email:       "test@example.com",
				DisplayName: "Test User",
				UserType:    UserType("invalid"),
			},
			wantErr: true,
			errMsg:  "invalid user_type: must be 'human' or 'service_account'",
		},
		{
			name: "invalid - invalid auth_method",
			input: CreateUserInput{
				TenantID:    uuid.New(),
				Email:       "test@example.com",
				DisplayName: "Test User",
				AuthMethod:  AuthMethod("invalid"),
			},
			wantErr: true,
			errMsg:  "invalid auth_method",
		},
		{
			name: "invalid - service account with non-api_key auth",
			input: CreateUserInput{
				TenantID:    uuid.New(),
				Email:       "service@example.com",
				DisplayName: "Service Account",
				UserType:    UserTypeServiceAccount,
				AuthMethod:  AuthMethodPassword,
			},
			wantErr: true,
			errMsg:  "service accounts should use 'api_key' authentication method",
		},
		{
			name: "valid - service account with api_key auth",
			input: CreateUserInput{
				TenantID:    uuid.New(),
				Email:       "service@example.com",
				DisplayName: "Service Account",
				UserType:    UserTypeServiceAccount,
				AuthMethod:  AuthMethodAPIKey,
			},
			wantErr: false,
		},
		{
			name: "invalid - nil role_id in array",
			input: CreateUserInput{
				TenantID:    uuid.New(),
				Email:       "test@example.com",
				DisplayName: "Test User",
				RoleIDs:     []uuid.UUID{uuid.New(), uuid.Nil, uuid.New()},
			},
			wantErr: true,
			errMsg:  "role_id cannot be nil",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

// TestUpdateUserInput_Validate tests the Validate method for UpdateUserInput.
func TestUpdateUserInput_Validate(t *testing.T) {
	tests := []struct {
		name    string
		input   UpdateUserInput
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid - update display_name",
			input: UpdateUserInput{
				DisplayName: stringPtr("New Name"),
			},
			wantErr: false,
		},
		{
			name: "valid - update profile_attributes",
			input: UpdateUserInput{
				ProfileAttributes: map[string]interface{}{"key": "value"},
			},
			wantErr: false,
		},
		{
			name: "valid - update both fields",
			input: UpdateUserInput{
				DisplayName:       stringPtr("New Name"),
				ProfileAttributes: map[string]interface{}{"key": "value"},
			},
			wantErr: false,
		},
		{
			name:    "valid - no updates (empty input)",
			input:   UpdateUserInput{},
			wantErr: false,
		},
		{
			name: "invalid - display_name too short",
			input: UpdateUserInput{
				DisplayName: stringPtr("A"),
			},
			wantErr: true,
			errMsg:  "display_name must be between 2 and 255 characters",
		},
		{
			name: "invalid - display_name too long",
			input: UpdateUserInput{
				DisplayName: stringPtr(strings.Repeat("A", 256)),
			},
			wantErr: true,
			errMsg:  "display_name must be between 2 and 255 characters",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

// TestUpdateUserInput_HasUpdates tests the HasUpdates method.
func TestUpdateUserInput_HasUpdates(t *testing.T) {
	tests := []struct {
		name  string
		input UpdateUserInput
		want  bool
	}{
		{
			name: "has update - display_name",
			input: UpdateUserInput{
				DisplayName: stringPtr("New Name"),
			},
			want: true,
		},
		{
			name: "has update - profile_attributes",
			input: UpdateUserInput{
				ProfileAttributes: map[string]interface{}{"key": "value"},
			},
			want: true,
		},
		{
			name: "has update - both fields",
			input: UpdateUserInput{
				DisplayName:       stringPtr("New Name"),
				ProfileAttributes: map[string]interface{}{"key": "value"},
			},
			want: true,
		},
		{
			name:  "no updates - empty input",
			input: UpdateUserInput{},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.input.HasUpdates()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestBulkOperation_String tests the string representation of BulkOperation.
func TestBulkOperation_String(t *testing.T) {
	tests := []struct {
		name      string
		operation BulkOperation
		want      string
	}{
		{
			name:      "create operation",
			operation: BulkOperationCreate,
			want:      "create",
		},
		{
			name:      "update operation",
			operation: BulkOperationUpdate,
			want:      "update",
		},
		{
			name:      "deactivate operation",
			operation: BulkOperationDeactivate,
			want:      "deactivate",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.operation.String()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestBulkOperation_IsValid tests validation of BulkOperation values.
func TestBulkOperation_IsValid(t *testing.T) {
	tests := []struct {
		name      string
		operation BulkOperation
		want      bool
	}{
		{
			name:      "valid - create",
			operation: BulkOperationCreate,
			want:      true,
		},
		{
			name:      "valid - update",
			operation: BulkOperationUpdate,
			want:      true,
		},
		{
			name:      "valid - deactivate",
			operation: BulkOperationDeactivate,
			want:      true,
		},
		{
			name:      "invalid operation",
			operation: BulkOperation("delete"),
			want:      false,
		},
		{
			name:      "empty operation",
			operation: BulkOperation(""),
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.operation.IsValid()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestBulkUserInput_Validate tests the Validate method for BulkUserInput.
func TestBulkUserInput_Validate(t *testing.T) {
	tests := []struct {
		name    string
		input   BulkUserInput
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid bulk create",
			input: BulkUserInput{
				Operation: BulkOperationCreate,
				DryRun:    false,
				Users: []CreateUserInput{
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
			},
			wantErr: false,
		},
		{
			name: "valid bulk create with dry_run",
			input: BulkUserInput{
				Operation: BulkOperationCreate,
				DryRun:    true,
				Users: []CreateUserInput{
					{
						TenantID:    uuid.New(),
						Email:       "user1@example.com",
						DisplayName: "User 1",
					},
				},
			},
			wantErr: false,
		},
		{
			name: "invalid - invalid operation",
			input: BulkUserInput{
				Operation: BulkOperation("invalid"),
				Users: []CreateUserInput{
					{
						TenantID:    uuid.New(),
						Email:       "user1@example.com",
						DisplayName: "User 1",
					},
				},
			},
			wantErr: true,
			errMsg:  "invalid operation",
		},
		{
			name: "invalid - empty users array",
			input: BulkUserInput{
				Operation: BulkOperationCreate,
				Users:     []CreateUserInput{},
			},
			wantErr: true,
			errMsg:  "users array cannot be empty",
		},
		{
			name: "invalid - exceeds max users",
			input: BulkUserInput{
				Operation: BulkOperationCreate,
				Users:     make([]CreateUserInput, 10001),
			},
			wantErr: true,
			errMsg:  "users array exceeds maximum size of 10,000",
		},
		{
			name: "invalid - user validation fails",
			input: BulkUserInput{
				Operation: BulkOperationCreate,
				Users: []CreateUserInput{
					{
						TenantID:    uuid.New(),
						Email:       "valid@example.com",
						DisplayName: "Valid User",
					},
					{
						TenantID:    uuid.Nil, // Invalid
						Email:       "invalid@example.com",
						DisplayName: "Invalid User",
					},
				},
			},
			wantErr: true,
			errMsg:  "users[1]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()

			if tt.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

// TestBulkUserInput_UserCount tests the UserCount method.
func TestBulkUserInput_UserCount(t *testing.T) {
	tests := []struct {
		name  string
		input BulkUserInput
		want  int
	}{
		{
			name: "zero users",
			input: BulkUserInput{
				Users: []CreateUserInput{},
			},
			want: 0,
		},
		{
			name: "one user",
			input: BulkUserInput{
				Users: []CreateUserInput{
					{
						TenantID:    uuid.New(),
						Email:       "user@example.com",
						DisplayName: "User",
					},
				},
			},
			want: 1,
		},
		{
			name: "multiple users",
			input: BulkUserInput{
				Users: []CreateUserInput{
					{TenantID: uuid.New(), Email: "user1@example.com", DisplayName: "User 1"},
					{TenantID: uuid.New(), Email: "user2@example.com", DisplayName: "User 2"},
					{TenantID: uuid.New(), Email: "user3@example.com", DisplayName: "User 3"},
				},
			},
			want: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.input.UserCount()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestBulkUserInput_IsDryRun tests the IsDryRun method.
func TestBulkUserInput_IsDryRun(t *testing.T) {
	tests := []struct {
		name   string
		dryRun bool
		want   bool
	}{
		{
			name:   "dry_run true",
			dryRun: true,
			want:   true,
		},
		{
			name:   "dry_run false",
			dryRun: false,
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := BulkUserInput{
				DryRun: tt.dryRun,
			}
			got := input.IsDryRun()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestValidationError_Error tests the Error method of ValidationError.
func TestValidationError_Error(t *testing.T) {
	err := &ValidationError{
		Field:   "email",
		Message: "email is required",
	}

	want := "validation error on field 'email': email is required"
	got := err.Error()

	assert.Equal(t, want, got)
}

// TestValidationError_GetField tests the GetField method.
func TestValidationError_GetField(t *testing.T) {
	err := &ValidationError{
		Field:   "email",
		Message: "email is required",
	}

	assert.Equal(t, "email", err.GetField())
}

// TestValidationError_GetMessage tests the GetMessage method.
func TestValidationError_GetMessage(t *testing.T) {
	err := &ValidationError{
		Field:   "email",
		Message: "email is required",
	}

	assert.Equal(t, "email is required", err.GetMessage())
}

// TestBulkResult_Structure tests the BulkResult struct fields.
func TestBulkResult_Structure(t *testing.T) {
	result := BulkResult{
		TotalProcessed: 100,
		SuccessCount:   95,
		FailureCount:   5,
		Errors: []BulkOperationError{
			{Index: 10, Email: "user10@example.com", Error: "duplicate email"},
			{Index: 25, Email: "user25@example.com", Error: "invalid format"},
		},
		CreatedUserIDs: []uuid.UUID{uuid.New(), uuid.New()},
		DryRun:         false,
	}

	assert.Equal(t, 100, result.TotalProcessed)
	assert.Equal(t, 95, result.SuccessCount)
	assert.Equal(t, 5, result.FailureCount)
	assert.Len(t, result.Errors, 2)
	assert.Len(t, result.CreatedUserIDs, 2)
	assert.False(t, result.DryRun)
}

// TestBulkOperationError_Structure tests the BulkOperationError struct.
func TestBulkOperationError_Structure(t *testing.T) {
	err := BulkOperationError{
		Index: 5,
		Email: "user@example.com",
		Error: "validation failed",
	}

	assert.Equal(t, 5, err.Index)
	assert.Equal(t, "user@example.com", err.Email)
	assert.Equal(t, "validation failed", err.Error)
}

// TestCreateUserInput_StructTags tests that struct tags are properly defined.
func TestCreateUserInput_StructTags(t *testing.T) {
	input := CreateUserInput{
		TenantID:          uuid.New(),
		Email:             "test@example.com",
		DisplayName:       "Test User",
		UserType:          UserTypeHuman,
		AuthMethod:        AuthMethodPassword,
		ProfileAttributes: map[string]interface{}{"key": "value"},
		RoleIDs:           []uuid.UUID{uuid.New()},
	}

	// Verify all fields are set
	assert.NotEmpty(t, input.TenantID)
	assert.NotEmpty(t, input.Email)
	assert.NotEmpty(t, input.DisplayName)
	assert.NotEmpty(t, input.UserType)
	assert.NotEmpty(t, input.AuthMethod)
	assert.NotNil(t, input.ProfileAttributes)
	assert.NotNil(t, input.RoleIDs)
}

// TestUpdateUserInput_PartialUpdate tests partial update semantics.
func TestUpdateUserInput_PartialUpdate(t *testing.T) {
	// Test updating only display_name
	input1 := UpdateUserInput{
		DisplayName: stringPtr("New Name"),
	}
	assert.NotNil(t, input1.DisplayName)
	assert.Nil(t, input1.ProfileAttributes)
	assert.True(t, input1.HasUpdates())

	// Test updating only profile_attributes
	input2 := UpdateUserInput{
		ProfileAttributes: map[string]interface{}{"key": "value"},
	}
	assert.Nil(t, input2.DisplayName)
	assert.NotNil(t, input2.ProfileAttributes)
	assert.True(t, input2.HasUpdates())

	// Test no updates
	input3 := UpdateUserInput{}
	assert.Nil(t, input3.DisplayName)
	assert.Nil(t, input3.ProfileAttributes)
	assert.False(t, input3.HasUpdates())
}

// stringPtr is a helper function to create string pointers.
func stringPtr(s string) *string {
	return &s
}
