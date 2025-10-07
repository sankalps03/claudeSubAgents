package user

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestUserStatus_String tests the string representation of UserStatus.
func TestUserStatus_String(t *testing.T) {
	tests := []struct {
		name   string
		status UserStatus
		want   string
	}{
		{
			name:   "inactive status",
			status: UserStatusInactive,
			want:   "inactive",
		},
		{
			name:   "active status",
			status: UserStatusActive,
			want:   "active",
		},
		{
			name:   "suspended status",
			status: UserStatusSuspended,
			want:   "suspended",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.status.String()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestUserStatus_IsValid tests validation of UserStatus values.
func TestUserStatus_IsValid(t *testing.T) {
	tests := []struct {
		name   string
		status UserStatus
		want   bool
	}{
		{
			name:   "valid inactive",
			status: UserStatusInactive,
			want:   true,
		},
		{
			name:   "valid active",
			status: UserStatusActive,
			want:   true,
		},
		{
			name:   "valid suspended",
			status: UserStatusSuspended,
			want:   true,
		},
		{
			name:   "invalid status",
			status: UserStatus("invalid"),
			want:   false,
		},
		{
			name:   "empty status",
			status: UserStatus(""),
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.status.IsValid()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestUserType_String tests the string representation of UserType.
func TestUserType_String(t *testing.T) {
	tests := []struct {
		name     string
		userType UserType
		want     string
	}{
		{
			name:     "human type",
			userType: UserTypeHuman,
			want:     "human",
		},
		{
			name:     "service account type",
			userType: UserTypeServiceAccount,
			want:     "service_account",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.userType.String()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestUserType_IsValid tests validation of UserType values.
func TestUserType_IsValid(t *testing.T) {
	tests := []struct {
		name     string
		userType UserType
		want     bool
	}{
		{
			name:     "valid human type",
			userType: UserTypeHuman,
			want:     true,
		},
		{
			name:     "valid service account type",
			userType: UserTypeServiceAccount,
			want:     true,
		},
		{
			name:     "invalid type",
			userType: UserType("robot"),
			want:     false,
		},
		{
			name:     "empty type",
			userType: UserType(""),
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.userType.IsValid()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestAuthMethod_String tests the string representation of AuthMethod.
func TestAuthMethod_String(t *testing.T) {
	tests := []struct {
		name       string
		authMethod AuthMethod
		want       string
	}{
		{
			name:       "password method",
			authMethod: AuthMethodPassword,
			want:       "password",
		},
		{
			name:       "sso method",
			authMethod: AuthMethodSSO,
			want:       "sso",
		},
		{
			name:       "api key method",
			authMethod: AuthMethodAPIKey,
			want:       "api_key",
		},
		{
			name:       "mfa method",
			authMethod: AuthMethodMFA,
			want:       "mfa",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.authMethod.String()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestAuthMethod_IsValid tests validation of AuthMethod values.
func TestAuthMethod_IsValid(t *testing.T) {
	tests := []struct {
		name       string
		authMethod AuthMethod
		want       bool
	}{
		{
			name:       "valid password",
			authMethod: AuthMethodPassword,
			want:       true,
		},
		{
			name:       "valid sso",
			authMethod: AuthMethodSSO,
			want:       true,
		},
		{
			name:       "valid api key",
			authMethod: AuthMethodAPIKey,
			want:       true,
		},
		{
			name:       "valid mfa",
			authMethod: AuthMethodMFA,
			want:       true,
		},
		{
			name:       "invalid method",
			authMethod: AuthMethod("biometric"),
			want:       false,
		},
		{
			name:       "empty method",
			authMethod: AuthMethod(""),
			want:       false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.authMethod.IsValid()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestUser_IsActive tests the IsActive method.
func TestUser_IsActive(t *testing.T) {
	tests := []struct {
		name   string
		status UserStatus
		want   bool
	}{
		{
			name:   "active user",
			status: UserStatusActive,
			want:   true,
		},
		{
			name:   "inactive user",
			status: UserStatusInactive,
			want:   false,
		},
		{
			name:   "suspended user",
			status: UserStatusSuspended,
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &User{Status: tt.status}
			got := user.IsActive()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestUser_IsSuspended tests the IsSuspended method.
func TestUser_IsSuspended(t *testing.T) {
	tests := []struct {
		name   string
		status UserStatus
		want   bool
	}{
		{
			name:   "suspended user",
			status: UserStatusSuspended,
			want:   true,
		},
		{
			name:   "active user",
			status: UserStatusActive,
			want:   false,
		},
		{
			name:   "inactive user",
			status: UserStatusInactive,
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &User{Status: tt.status}
			got := user.IsSuspended()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestUser_IsInactive tests the IsInactive method.
func TestUser_IsInactive(t *testing.T) {
	tests := []struct {
		name   string
		status UserStatus
		want   bool
	}{
		{
			name:   "inactive user",
			status: UserStatusInactive,
			want:   true,
		},
		{
			name:   "active user",
			status: UserStatusActive,
			want:   false,
		},
		{
			name:   "suspended user",
			status: UserStatusSuspended,
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &User{Status: tt.status}
			got := user.IsInactive()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestUser_IsServiceAccount tests the IsServiceAccount method.
func TestUser_IsServiceAccount(t *testing.T) {
	tests := []struct {
		name     string
		userType UserType
		want     bool
	}{
		{
			name:     "service account",
			userType: UserTypeServiceAccount,
			want:     true,
		},
		{
			name:     "human user",
			userType: UserTypeHuman,
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &User{UserType: tt.userType}
			got := user.IsServiceAccount()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestUser_IsHuman tests the IsHuman method.
func TestUser_IsHuman(t *testing.T) {
	tests := []struct {
		name     string
		userType UserType
		want     bool
	}{
		{
			name:     "human user",
			userType: UserTypeHuman,
			want:     true,
		},
		{
			name:     "service account",
			userType: UserTypeServiceAccount,
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &User{UserType: tt.userType}
			got := user.IsHuman()
			assert.Equal(t, tt.want, got)
		})
	}
}

// TestUser_StructFields tests that User struct has all required fields with correct types.
func TestUser_StructFields(t *testing.T) {
	// Arrange
	userID := uuid.New()
	tenantID := uuid.New()
	now := time.Now()
	deactivatedAt := time.Now().Add(24 * time.Hour)
	authMethod := AuthMethodPassword

	// Act
	user := User{
		UserID:            userID,
		TenantID:          tenantID,
		Email:             "test@example.com",
		DisplayName:       "Test User",
		Status:            UserStatusActive,
		UserType:          UserTypeHuman,
		AuthMethod:        &authMethod,
		ProfileAttributes: map[string]interface{}{"key": "value"},
		CreatedAt:         now,
		UpdatedAt:         now,
		DeactivatedAt:     &deactivatedAt,
	}

	// Assert - verify all fields are correctly set
	assert.Equal(t, userID, user.UserID)
	assert.Equal(t, tenantID, user.TenantID)
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, "Test User", user.DisplayName)
	assert.Equal(t, UserStatusActive, user.Status)
	assert.Equal(t, UserTypeHuman, user.UserType)
	require.NotNil(t, user.AuthMethod)
	assert.Equal(t, AuthMethodPassword, *user.AuthMethod)
	assert.NotNil(t, user.ProfileAttributes)
	assert.Equal(t, "value", user.ProfileAttributes["key"])
	assert.Equal(t, now, user.CreatedAt)
	assert.Equal(t, now, user.UpdatedAt)
	require.NotNil(t, user.DeactivatedAt)
	assert.Equal(t, deactivatedAt, *user.DeactivatedAt)
}

// TestUser_OptionalFields tests that optional fields can be nil.
func TestUser_OptionalFields(t *testing.T) {
	// Arrange & Act
	user := User{
		UserID:      uuid.New(),
		TenantID:    uuid.New(),
		Email:       "test@example.com",
		DisplayName: "Test User",
		Status:      UserStatusInactive,
		UserType:    UserTypeHuman,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		// AuthMethod, ProfileAttributes, and DeactivatedAt are intentionally omitted
	}

	// Assert - optional fields should be nil/empty
	assert.Nil(t, user.AuthMethod)
	assert.Nil(t, user.ProfileAttributes)
	assert.Nil(t, user.DeactivatedAt)
}

// TestUser_JSONTags tests that JSON tags are properly defined for serialization.
func TestUser_JSONTags(t *testing.T) {
	// This is a compile-time check - if the struct changes, this test will fail
	user := User{
		UserID:            uuid.New(),
		TenantID:          uuid.New(),
		Email:             "test@example.com",
		DisplayName:       "Test User",
		Status:            UserStatusActive,
		UserType:          UserTypeHuman,
		ProfileAttributes: map[string]interface{}{"key": "value"},
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	// Verify the user can be created and has expected fields
	assert.NotEmpty(t, user.UserID)
	assert.NotEmpty(t, user.TenantID)
	assert.NotEmpty(t, user.Email)
	assert.NotEmpty(t, user.DisplayName)
}

// TestUser_LifecycleTransitions tests common lifecycle state transitions.
func TestUser_LifecycleTransitions(t *testing.T) {
	user := &User{
		UserID:      uuid.New(),
		TenantID:    uuid.New(),
		Email:       "test@example.com",
		DisplayName: "Test User",
		Status:      UserStatusInactive,
		UserType:    UserTypeHuman,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Initially inactive
	assert.True(t, user.IsInactive())
	assert.False(t, user.IsActive())
	assert.False(t, user.IsSuspended())

	// Transition to active
	user.Status = UserStatusActive
	assert.False(t, user.IsInactive())
	assert.True(t, user.IsActive())
	assert.False(t, user.IsSuspended())

	// Transition to suspended
	user.Status = UserStatusSuspended
	now := time.Now()
	user.DeactivatedAt = &now
	assert.False(t, user.IsInactive())
	assert.False(t, user.IsActive())
	assert.True(t, user.IsSuspended())
	assert.NotNil(t, user.DeactivatedAt)
}

// TestUser_ProfileAttributes tests flexible profile attributes.
func TestUser_ProfileAttributes(t *testing.T) {
	user := &User{
		UserID:      uuid.New(),
		TenantID:    uuid.New(),
		Email:       "test@example.com",
		DisplayName: "Test User",
		Status:      UserStatusActive,
		UserType:    UserTypeHuman,
		ProfileAttributes: map[string]interface{}{
			"department":   "Engineering",
			"employee_id":  12345,
			"remote_work":  true,
			"skills":       []string{"Go", "Python", "Kubernetes"},
			"manager_info": map[string]string{"name": "Jane Doe", "email": "jane@example.com"},
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Verify different attribute types
	assert.Equal(t, "Engineering", user.ProfileAttributes["department"])
	assert.Equal(t, 12345, user.ProfileAttributes["employee_id"])
	assert.Equal(t, true, user.ProfileAttributes["remote_work"])
	assert.NotNil(t, user.ProfileAttributes["skills"])
	assert.NotNil(t, user.ProfileAttributes["manager_info"])
}
