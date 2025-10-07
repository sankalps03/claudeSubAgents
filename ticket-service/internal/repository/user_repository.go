// Package repository defines data access interfaces and implementations for the user domain.
//
// This package follows the repository pattern, providing an abstraction layer between
// the domain layer and the database. All repository methods enforce multi-tenant isolation
// via PostgreSQL Row-Level Security (RLS).
package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/oneops/ticket-service/internal/domain/user"
)

// UserRepository defines the contract for user data access operations.
//
// All methods enforce multi-tenant isolation via PostgreSQL RLS policies.
// Performance targets are specified for each method based on UC-001 requirements.
//
// Error Handling:
//   - ErrNotFound: Returned when a user doesn't exist or belongs to a different tenant
//   - ErrEmailExists: Returned when attempting to create a user with a duplicate email (HTTP 409)
//   - ErrValidation: Returned for validation failures
//   - Wrapped errors: Database errors are wrapped with context for debugging
//
// Implementation Notes:
//   - All context.Context parameters support cancellation and timeouts
//   - Email comparisons are case-insensitive (normalized to lowercase)
//   - Timestamps (created_at, updated_at) are managed automatically by database triggers
//   - Soft deletes are used (status='suspended', deactivated_at set) for audit compliance
type UserRepository interface {
	// Create inserts a new user into the database.
	//
	// The method performs the following operations:
	//   1. Normalizes email to lowercase
	//   2. Generates UUID v4 for user_id if not provided
	//   3. Sets created_at and updated_at timestamps
	//   4. Inserts into users table with RLS tenant isolation
	//   5. Returns ErrEmailExists if email already exists in tenant
	//
	// Performance: <50ms P95 (includes unique email check via index)
	//
	// Parameters:
	//   - ctx: Context for cancellation, timeout, and request-scoped values
	//   - user: User entity to create (user_id auto-generated if nil)
	//
	// Returns:
	//   - error: nil on success, ErrEmailExists (409), or database error
	//
	// Example:
	//   user := &user.User{
	//       TenantID:    tenantID,
	//       Email:       "jane@example.com",
	//       DisplayName: "Jane Doe",
	//       Status:      user.UserStatusInactive,
	//   }
	//   err := repo.Create(ctx, user)
	Create(ctx context.Context, user *user.User) error

	// FindByID retrieves a user by their user_id within the specified tenant.
	//
	// Uses primary key index for optimal performance (<5ms P95).
	// RLS policies ensure tenant isolation - users from other tenants are not returned.
	//
	// Performance: <5ms P95 (primary key lookup)
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - userID: UUID of the user to retrieve
	//   - tenantID: Tenant UUID for isolation enforcement
	//
	// Returns:
	//   - *user.User: User entity if found
	//   - error: ErrNotFound if user doesn't exist or belongs to different tenant
	FindByID(ctx context.Context, userID, tenantID uuid.UUID) (*user.User, error)

	// FindByEmail retrieves a user by their email address within the specified tenant.
	//
	// Email comparison is case-insensitive using the idx_users_email composite index
	// which includes LOWER(email) for efficient lookups.
	//
	// Performance: <10ms P95 (uses idx_users_email composite index)
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - email: Email address (case-insensitive)
	//   - tenantID: Tenant UUID for isolation enforcement
	//
	// Returns:
	//   - *user.User: User entity if found
	//   - error: ErrNotFound if user doesn't exist
	//
	// Example:
	//   user, err := repo.FindByEmail(ctx, "jane@example.com", tenantID)
	FindByEmail(ctx context.Context, email string, tenantID uuid.UUID) (*user.User, error)

	// FindByTenantID retrieves all users for a tenant with optional filtering and pagination.
	//
	// Supports filtering by:
	//   - Status (inactive, active, suspended)
	//   - UserType (human, service_account)
	//
	// Supports pagination via Filters.Limit and Filters.Offset.
	// Supports sorting by any field (default: created_at DESC).
	//
	// Performance: Varies based on result set size and filters
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - tenantID: Tenant UUID for isolation
	//   - filters: Query filters (limit, offset, status, user_type, sort)
	//
	// Returns:
	//   - []*user.User: Slice of users (empty slice if no users found)
	//   - error: Database error if query fails
	//
	// Example:
	//   filters := Filters{
	//       Status: stringPtr("active"),
	//       Limit:  20,
	//       Offset: 0,
	//   }
	//   users, err := repo.FindByTenantID(ctx, tenantID, filters)
	FindByTenantID(ctx context.Context, tenantID uuid.UUID, filters Filters) ([]*user.User, error)

	// Update modifies an existing user with partial update support.
	//
	// The method:
	//   1. Validates user exists and belongs to tenant
	//   2. Updates only provided fields
	//   3. Automatically updates updated_at timestamp (via database trigger)
	//   4. Validates email uniqueness if email is being changed
	//
	// Performance: <30ms P95 (includes updated_at trigger)
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - user: User entity with updated fields (user_id and tenant_id required)
	//
	// Returns:
	//   - error: ErrNotFound if user doesn't exist, ErrEmailExists if email conflict
	//
	// Example:
	//   user.DisplayName = "Jane Smith"
	//   err := repo.Update(ctx, user)
	Update(ctx context.Context, user *user.User) error

	// Deactivate soft-deletes a user by setting status='suspended' and deactivated_at=NOW().
	//
	// This is a soft delete operation - the user record is preserved for audit compliance.
	// Physical deletion is not supported to maintain audit trail integrity.
	//
	// Performance: <30ms P95
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - userID: UUID of user to deactivate
	//   - tenantID: Tenant UUID for isolation enforcement
	//
	// Returns:
	//   - error: ErrNotFound if user doesn't exist or already deactivated
	//
	// Example:
	//   err := repo.Deactivate(ctx, userID, tenantID)
	Deactivate(ctx context.Context, userID, tenantID uuid.UUID) error

	// BulkCreate inserts multiple users in a single database transaction.
	//
	// All users are inserted atomically - if any user fails validation or insertion,
	// the entire transaction is rolled back. For partial failure tolerance, use
	// individual Create calls with error handling.
	//
	// Batch size recommendations:
	//   - 100-500 users per call for optimal performance
	//   - >500 users: split into multiple batches
	//   - Max 10,000 users (enforced by BulkUserInput validation)
	//
	// Performance: <3 seconds P95 for 100 users (batched transaction)
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - users: Slice of user entities to create
	//
	// Returns:
	//   - *user.BulkResult: Results with success/failure counts and error details
	//   - error: Transaction error if entire operation fails
	//
	// Example:
	//   users := []*user.User{{...}, {...}, {...}}
	//   result, err := repo.BulkCreate(ctx, users)
	//   fmt.Printf("Success: %d, Failed: %d\n", result.SuccessCount, result.FailureCount)
	BulkCreate(ctx context.Context, users []*user.User) (*user.BulkResult, error)

	// Exists performs a fast existence check for a user by email.
	//
	// This is more efficient than FindByEmail when you only need to check existence,
	// as it uses an optimized EXISTS query without fetching the full user record.
	//
	// Performance: <5ms P95 (uses idx_users_email with EXISTS query)
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - email: Email address to check (case-insensitive)
	//   - tenantID: Tenant UUID for isolation enforcement
	//
	// Returns:
	//   - bool: true if user exists, false otherwise
	//   - error: Database error if query fails
	//
	// Example:
	//   exists, err := repo.Exists(ctx, "jane@example.com", tenantID)
	//   if exists {
	//       return ErrEmailExists
	//   }
	Exists(ctx context.Context, email string, tenantID uuid.UUID) (bool, error)

	// Count returns the total number of users for a tenant with optional filters.
	//
	// Used primarily for pagination metadata (total pages calculation).
	// Supports filtering by status and user_type (same as FindByTenantID).
	//
	// Performance: <100ms P95 (COUNT query with potential filters)
	//
	// Parameters:
	//   - ctx: Context for cancellation and timeout
	//   - tenantID: Tenant UUID for isolation
	//   - filters: Query filters (status, user_type)
	//
	// Returns:
	//   - int64: Total count of users matching filters
	//   - error: Database error if query fails
	//
	// Example:
	//   totalUsers, err := repo.Count(ctx, tenantID, Filters{})
	//   totalPages := (totalUsers + pageSize - 1) / pageSize
	Count(ctx context.Context, tenantID uuid.UUID, filters Filters) (int64, error)
}

// Filters defines query parameters for filtering and paginating user lists.
//
// All fields are optional. If not specified, defaults are used:
//   - Limit: 100 (max 1000 to prevent memory exhaustion)
//   - Offset: 0
//   - SortBy: "created_at"
//   - SortOrder: "desc"
type Filters struct {
	// Status filters users by lifecycle state (inactive, active, suspended).
	// If nil, all statuses are included.
	Status *string

	// UserType filters users by type (human, service_account).
	// If nil, all types are included.
	UserType *string

	// Limit specifies maximum number of results to return.
	// Default: 100, Max: 1000 (enforced by implementation)
	Limit int

	// Offset specifies number of results to skip (for pagination).
	// Default: 0
	Offset int

	// SortBy specifies the field to sort by.
	// Valid values: created_at, updated_at, email, display_name
	// Default: created_at
	SortBy string

	// SortOrder specifies sort direction (asc or desc).
	// Default: desc
	SortOrder string
}

// NewFilters creates a Filters instance with default values.
func NewFilters() Filters {
	return Filters{
		Limit:     100,
		Offset:    0,
		SortBy:    "created_at",
		SortOrder: "desc",
	}
}

// WithStatus sets the status filter.
func (f Filters) WithStatus(status string) Filters {
	f.Status = &status
	return f
}

// WithUserType sets the user type filter.
func (f Filters) WithUserType(userType string) Filters {
	f.UserType = &userType
	return f
}

// WithPagination sets limit and offset for pagination.
func (f Filters) WithPagination(limit, offset int) Filters {
	f.Limit = limit
	f.Offset = offset
	return f
}

// WithSort sets the sort field and order.
func (f Filters) WithSort(sortBy, sortOrder string) Filters {
	f.SortBy = sortBy
	f.SortOrder = sortOrder
	return f
}
