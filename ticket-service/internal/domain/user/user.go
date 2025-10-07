// Package user defines the core domain entities and value objects for user management.
//
// This package implements the User entity with all required fields, validation tags,
// and domain-specific types according to UC-001 specification.
package user

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user entity in the system with full lifecycle management.
//
// The User entity supports multi-tenant isolation, multiple authentication methods,
// and flexible profile attributes. Users transition through lifecycle states:
// inactive -> active -> suspended (deactivated).
//
// Fields:
//   - UserID: Unique identifier (UUID v4)
//   - TenantID: Multi-tenant isolation key (required)
//   - Email: Unique within tenant, normalized to lowercase (required)
//   - DisplayName: Human-readable name (required, 2-255 chars)
//   - Status: Current lifecycle state (inactive/active/suspended)
//   - UserType: Distinguishes human users from service accounts
//   - AuthMethod: Authentication mechanism (optional)
//   - ProfileAttributes: Flexible JSON attributes for custom data
//   - CreatedAt: Timestamp of user creation
//   - UpdatedAt: Timestamp of last modification
//   - DeactivatedAt: Timestamp when user was suspended (optional)
type User struct {
	UserID            uuid.UUID              `db:"user_id" json:"user_id"`
	TenantID          uuid.UUID              `db:"tenant_id" json:"tenant_id" validate:"required"`
	Email             string                 `db:"email" json:"email" validate:"required,email,max=255"`
	DisplayName       string                 `db:"display_name" json:"display_name" validate:"required,min=2,max=255"`
	Status            UserStatus             `db:"status" json:"status"`
	UserType          UserType               `db:"user_type" json:"user_type"`
	AuthMethod        *AuthMethod            `db:"auth_method" json:"auth_method,omitempty"`
	ProfileAttributes map[string]interface{} `db:"profile_attributes" json:"profile_attributes,omitempty"`
	CreatedAt         time.Time              `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time              `db:"updated_at" json:"updated_at"`
	DeactivatedAt     *time.Time             `db:"deactivated_at" json:"deactivated_at,omitempty"`
}

// UserStatus represents the lifecycle state of a user.
//
// Lifecycle transitions:
//   - inactive: Initial state after creation, awaiting activation
//   - active: Fully activated, can access the system
//   - suspended: Deactivated/soft-deleted, access revoked
type UserStatus string

const (
	// UserStatusInactive indicates a newly created user awaiting activation.
	// Users in this state cannot access the system until activated.
	UserStatusInactive UserStatus = "inactive"

	// UserStatusActive indicates a fully activated user with system access.
	// This is the normal operational state for active users.
	UserStatusActive UserStatus = "active"

	// UserStatusSuspended indicates a deactivated user with revoked access.
	// This is a soft-delete state; the user record is preserved for audit purposes.
	UserStatusSuspended UserStatus = "suspended"
)

// String returns the string representation of the UserStatus.
func (s UserStatus) String() string {
	return string(s)
}

// IsValid checks if the UserStatus is a valid lifecycle state.
func (s UserStatus) IsValid() bool {
	switch s {
	case UserStatusInactive, UserStatusActive, UserStatusSuspended:
		return true
	default:
		return false
	}
}

// UserType distinguishes between human users and service accounts.
//
// Different user types may have different authentication requirements,
// permissions, and audit trail visibility.
type UserType string

const (
	// UserTypeHuman represents a human user account.
	// Human users typically authenticate via password, SSO, or MFA.
	UserTypeHuman UserType = "human"

	// UserTypeServiceAccount represents a programmatic service account.
	// Service accounts typically use API keys or certificates for authentication.
	UserTypeServiceAccount UserType = "service_account"
)

// String returns the string representation of the UserType.
func (t UserType) String() string {
	return string(t)
}

// IsValid checks if the UserType is a recognized type.
func (t UserType) IsValid() bool {
	switch t {
	case UserTypeHuman, UserTypeServiceAccount:
		return true
	default:
		return false
	}
}

// AuthMethod represents the authentication mechanism used by a user.
//
// Supports multiple authentication methods including password-based,
// SSO, and API key authentication for service accounts.
type AuthMethod string

const (
	// AuthMethodPassword indicates password-based authentication.
	AuthMethodPassword AuthMethod = "password"

	// AuthMethodSSO indicates Single Sign-On authentication (SAML, OIDC).
	AuthMethodSSO AuthMethod = "sso"

	// AuthMethodAPIKey indicates API key authentication (for service accounts).
	AuthMethodAPIKey AuthMethod = "api_key"

	// AuthMethodMFA indicates Multi-Factor Authentication is required.
	AuthMethodMFA AuthMethod = "mfa"
)

// String returns the string representation of the AuthMethod.
func (a AuthMethod) String() string {
	return string(a)
}

// IsValid checks if the AuthMethod is a supported authentication mechanism.
func (a AuthMethod) IsValid() bool {
	switch a {
	case AuthMethodPassword, AuthMethodSSO, AuthMethodAPIKey, AuthMethodMFA:
		return true
	default:
		return false
	}
}

// IsActive returns true if the user is in the active state.
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// IsSuspended returns true if the user is in the suspended state.
func (u *User) IsSuspended() bool {
	return u.Status == UserStatusSuspended
}

// IsInactive returns true if the user is in the inactive state.
func (u *User) IsInactive() bool {
	return u.Status == UserStatusInactive
}

// IsServiceAccount returns true if the user is a service account.
func (u *User) IsServiceAccount() bool {
	return u.UserType == UserTypeServiceAccount
}

// IsHuman returns true if the user is a human user.
func (u *User) IsHuman() bool {
	return u.UserType == UserTypeHuman
}
