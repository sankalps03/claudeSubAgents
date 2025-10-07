package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/oneops/ticket-service/internal/domain/audit"
	"github.com/oneops/ticket-service/internal/domain/user"
	"github.com/oneops/ticket-service/internal/repository"
)

// UserService defines the contract for user business logic operations.
//
// This service layer orchestrates user-related operations by coordinating
// between repositories, validation logic, and external services (email, roles, audit).
//
// TASK-UC001-040: Define UserService interface
type UserService interface {
	// CreateUser creates a new user with validation, role assignment, and audit logging.
	//
	// The method performs the following steps:
	//   1. Extracts tenant_id from context
	//   2. Validates input (email format, display name, etc.)
	//   3. Checks email uniqueness
	//   4. Creates user entity
	//   5. Persists to database
	//   6. Assigns roles (if provided)
	//   7. Creates audit log entry
	//   8. Triggers welcome email (async)
	//
	// Parameters:
	//   - ctx: Context with tenant_id and actor_user_id values
	//   - input: User creation input DTO
	//
	// Returns:
	//   - *user.User: Created user entity
	//   - error: Validation, uniqueness, or database error
	CreateUser(ctx context.Context, input user.CreateUserInput) (*user.User, error)

	// UpdateUser updates an existing user with partial update support.
	//
	// Parameters:
	//   - ctx: Context with tenant_id
	//   - userID: UUID of user to update
	//   - input: Partial update input DTO
	//
	// Returns:
	//   - *user.User: Updated user entity
	//   - error: Not found, validation, or database error
	UpdateUser(ctx context.Context, userID uuid.UUID, input user.UpdateUserInput) (*user.User, error)

	// DeactivateUser soft-deletes a user and revokes active sessions.
	//
	// Parameters:
	//   - ctx: Context with tenant_id
	//   - userID: UUID of user to deactivate
	//   - tenantID: Tenant UUID for isolation
	//
	// Returns:
	//   - error: Not found or database error
	DeactivateUser(ctx context.Context, userID, tenantID uuid.UUID) error

	// BulkCreateUsers creates multiple users in a batch operation.
	//
	// Supports dry-run mode for validation-only.
	//
	// Parameters:
	//   - ctx: Context with tenant_id
	//   - users: Slice of user creation inputs
	//   - dryRun: If true, validate only without persisting
	//
	// Returns:
	//   - *user.BulkResult: Success/failure counts and error details
	//   - error: Critical error (e.g., database connection failure)
	BulkCreateUsers(ctx context.Context, users []user.CreateUserInput, dryRun bool) (*user.BulkResult, error)

	// ValidateUserInput validates user creation input.
	//
	// Validates:
	//   - Email format and length
	//   - Display name length
	//   - Tenant ID not nil
	//
	// Parameters:
	//   - input: User creation input
	//
	// Returns:
	//   - error: Validation error with details
	ValidateUserInput(input user.CreateUserInput) error

	// GetUserByID retrieves a user by ID.
	GetUserByID(ctx context.Context, userID, tenantID uuid.UUID) (*user.User, error)

	// GetUserByEmail retrieves a user by email.
	GetUserByEmail(ctx context.Context, email string, tenantID uuid.UUID) (*user.User, error)

	// ListUsers lists users with pagination and filtering.
	ListUsers(ctx context.Context, tenantID uuid.UUID, filters repository.Filters) ([]*user.User, int64, error)
}

// DefaultUserService is the default implementation of UserService.
type DefaultUserService struct {
	userRepo  repository.UserRepository
	auditRepo repository.AuditRepository
	logger    *slog.Logger
	// Note: roleService and emailService are optional dependencies
	// They can be added when those services are implemented
}

// NewUserService creates a new UserService instance.
//
// Parameters:
//   - userRepo: User repository for data access
//   - auditRepo: Audit repository for audit logging
//   - logger: Structured logger
//
// Returns:
//   - UserService: Service instance
func NewUserService(
	userRepo repository.UserRepository,
	auditRepo repository.AuditRepository,
	logger *slog.Logger,
) UserService {
	return &DefaultUserService{
		userRepo:  userRepo,
		auditRepo: auditRepo,
		logger:    logger,
	}
}

// Sentinel errors for service layer
var (
	// ErrMissingTenantContext is returned when tenant_id is missing from context.
	ErrMissingTenantContext = errors.New("tenant_id missing from context")

	// ErrMissingActorContext is returned when actor_user_id is missing from context.
	ErrMissingActorContext = errors.New("actor_user_id missing from context")

	// ErrInvalidInput is returned for validation failures.
	ErrInvalidInput = errors.New("invalid input")
)

// CreateUser implements UserService.CreateUser.
//
// TASK-UC001-041: Extract tenant from context
// TASK-UC001-042: Validate user input
// TASK-UC001-043: Check email uniqueness
// TASK-UC001-044: Create User entity from input
// TASK-UC001-045: Persist user via repository
// TASK-UC001-046: Assign default roles
// TASK-UC001-047: Create audit log entry
// TASK-UC001-048: Trigger welcome email
// TASK-UC001-049: Return created user
func (s *DefaultUserService) CreateUser(ctx context.Context, input user.CreateUserInput) (*user.User, error) {
	// TASK-UC001-041: Extract tenant_id from request context (set by middleware)
	tenantID, ok := ctx.Value("tenant_id").(uuid.UUID)
	if !ok || tenantID == uuid.Nil {
		return nil, ErrMissingTenantContext // 400 Bad Request
	}

	// Override input tenant ID with context tenant ID (security)
	input.TenantID = tenantID

	// TASK-UC001-042: Call validation function and return errors
	if err := s.ValidateUserInput(input); err != nil {
		return nil, err // 400 Bad Request with validation details
	}

	// TASK-UC001-043: Query repository to verify email doesn't exist
	exists, err := s.userRepo.Exists(ctx, input.Email, input.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to check email uniqueness: %w", err)
	}
	if exists {
		return nil, repository.ErrEmailExists // 409 Conflict
	}

	// TASK-UC001-044: Map input DTO to domain entity
	// Set default values
	userType := input.UserType
	if userType == "" {
		userType = user.UserTypeHuman
	}

	newUser := &user.User{
		UserID:            uuid.New(),
		TenantID:          input.TenantID,
		Email:             strings.ToLower(input.Email),
		DisplayName:       input.DisplayName,
		Status:            user.UserStatusInactive,
		UserType:          userType,
		ProfileAttributes: input.ProfileAttributes,
		CreatedAt:         time.Now().UTC(),
		UpdatedAt:         time.Now().UTC(),
	}

	// Set auth method if provided
	if input.AuthMethod != "" {
		newUser.AuthMethod = &input.AuthMethod
	}

	// TASK-UC001-045: Call userRepo.Create and handle errors
	if err := s.userRepo.Create(ctx, newUser); err != nil {
		if errors.Is(err, repository.ErrEmailExists) {
			return nil, err // 409 Conflict
		}
		return nil, fmt.Errorf("failed to create user: %w", err) // 500
	}

	// TASK-UC001-046: Assign roles if provided in input
	// Note: This requires RoleService which will be implemented later
	// For now, we'll log a warning if roles are provided
	if len(input.RoleIDs) > 0 {
		s.logger.Warn("role assignment not yet implemented",
			"user_id", newUser.UserID,
			"role_count", len(input.RoleIDs),
		)
		// TODO: Implement role assignment when RoleService is available
		// for _, roleID := range input.RoleIDs {
		//     if err := s.roleService.AssignRoleToUser(ctx, newUser.UserID, roleID, newUser.TenantID); err != nil {
		//         s.logger.Error("failed to assign role", "user_id", newUser.UserID, "role_id", roleID, "error", err)
		//     }
		// }
	}

	// TASK-UC001-047: Log user creation to audit trail
	// Extract actor from context (optional - may be nil for public registration)
	var actorUserID *uuid.UUID
	if actorID, ok := ctx.Value("actor_user_id").(uuid.UUID); ok && actorID != uuid.Nil {
		actorUserID = &actorID
	}

	auditEntry := &audit.AuditLogEntry{
		TenantID:     newUser.TenantID,
		Timestamp:    time.Now().UTC(),
		ActorUserID:  actorUserID,
		Action:       "user.create",
		ResourceType: "user",
		ResourceID:   &newUser.UserID,
		ResourceSnapshot: map[string]interface{}{
			"email":        newUser.Email,
			"display_name": newUser.DisplayName,
			"status":       string(newUser.Status),
			"user_type":    string(newUser.UserType),
		},
	}

	if err := s.auditRepo.Create(ctx, auditEntry); err != nil {
		s.logger.Error("failed to create audit log", "error", err)
		// Don't fail request if audit fails
	}

	// TASK-UC001-048: Send welcome email (fire-and-forget)
	// Note: This requires EmailService which will be implemented later
	// For now, we'll log the action
	s.logger.Info("welcome email would be sent (not yet implemented)",
		"user_id", newUser.UserID,
		"email", newUser.Email,
	)
	// TODO: Implement email service when available
	// go func() {
	//     if err := s.emailService.SendWelcome(newUser.Email, newUser.DisplayName); err != nil {
	//         s.logger.Error("failed to send welcome email", "user_id", newUser.UserID, "error", err)
	//     }
	// }()

	// TASK-UC001-049: Return successfully created user
	return newUser, nil
}

// ValidateUserInput implements UserService.ValidateUserInput.
//
// TASK-UC001-050: Email validation
// TASK-UC001-051: Display name validation
// TASK-UC001-052: Tenant ID validation
func (s *DefaultUserService) ValidateUserInput(input user.CreateUserInput) error {
	// TASK-UC001-050: Email validation
	if input.Email == "" {
		return &user.ValidationError{Field: "email", Message: "email is required"}
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(input.Email) {
		return &user.ValidationError{Field: "email", Message: "invalid email format"}
	}

	if len(input.Email) > 255 {
		return &user.ValidationError{Field: "email", Message: "email too long (max 255)"}
	}

	// TASK-UC001-051: Display name validation
	if input.DisplayName == "" {
		return &user.ValidationError{Field: "display_name", Message: "display_name is required"}
	}

	if len(input.DisplayName) < 2 {
		return &user.ValidationError{Field: "display_name", Message: "display_name too short (min 2)"}
	}

	if len(input.DisplayName) > 255 {
		return &user.ValidationError{Field: "display_name", Message: "display_name too long (max 255)"}
	}

	// TASK-UC001-052: Tenant ID validation
	if input.TenantID == uuid.Nil {
		return &user.ValidationError{Field: "tenant_id", Message: "tenant_id is required"}
	}

	// Validate user type if provided
	if input.UserType != "" && !input.UserType.IsValid() {
		return &user.ValidationError{
			Field:   "user_type",
			Message: fmt.Sprintf("invalid user_type: must be 'human' or 'service_account', got '%s'", input.UserType),
		}
	}

	// Validate auth method if provided
	if input.AuthMethod != "" && !input.AuthMethod.IsValid() {
		return &user.ValidationError{
			Field:   "auth_method",
			Message: fmt.Sprintf("invalid auth_method: got '%s'", input.AuthMethod),
		}
	}

	return nil
}

// BulkCreateUsers implements UserService.BulkCreateUsers.
//
// TASK-UC001-053: Dry-run check
// TASK-UC001-054: Validation loop
// TASK-UC001-055: Batch processing
// TASK-UC001-056: Result aggregation
func (s *DefaultUserService) BulkCreateUsers(ctx context.Context, users []user.CreateUserInput, dryRun bool) (*user.BulkResult, error) {
	// Extract tenant ID from context
	tenantID, ok := ctx.Value("tenant_id").(uuid.UUID)
	if !ok || tenantID == uuid.Nil {
		return nil, ErrMissingTenantContext
	}

	result := &user.BulkResult{
		TotalProcessed: len(users),
		SuccessCount:   0,
		FailureCount:   0,
		Errors:         make([]user.BulkOperationError, 0),
		CreatedUserIDs: make([]uuid.UUID, 0),
		DryRun:         dryRun,
	}

	// TASK-UC001-054: Validate all users before batch insert
	validUsers := make([]*user.User, 0, len(users))

	for i, input := range users {
		// Override tenant ID with context tenant ID
		input.TenantID = tenantID

		// Validate input
		if err := s.ValidateUserInput(input); err != nil {
			result.FailureCount++
			result.Errors = append(result.Errors, user.BulkOperationError{
				Index: i,
				Email: input.Email,
				Error: err.Error(),
			})
			continue
		}

		// Check email uniqueness
		exists, err := s.userRepo.Exists(ctx, input.Email, tenantID)
		if err != nil {
			result.FailureCount++
			result.Errors = append(result.Errors, user.BulkOperationError{
				Index: i,
				Email: input.Email,
				Error: fmt.Sprintf("failed to check email uniqueness: %v", err),
			})
			continue
		}

		if exists {
			result.FailureCount++
			result.Errors = append(result.Errors, user.BulkOperationError{
				Index: i,
				Email: input.Email,
				Error: "email already exists",
			})
			continue
		}

		// Create user entity
		userType := input.UserType
		if userType == "" {
			userType = user.UserTypeHuman
		}

		newUser := &user.User{
			UserID:            uuid.New(),
			TenantID:          tenantID,
			Email:             strings.ToLower(input.Email),
			DisplayName:       input.DisplayName,
			Status:            user.UserStatusInactive,
			UserType:          userType,
			ProfileAttributes: input.ProfileAttributes,
			CreatedAt:         time.Now().UTC(),
			UpdatedAt:         time.Now().UTC(),
		}

		if input.AuthMethod != "" {
			newUser.AuthMethod = &input.AuthMethod
		}

		validUsers = append(validUsers, newUser)
	}

	// TASK-UC001-053: Check dry_run flag and validate without persisting
	if dryRun {
		result.SuccessCount = len(validUsers)
		return result, nil
	}

	// TASK-UC001-055: Process users in batches via repository
	if len(validUsers) > 0 {
		bulkResult, err := s.userRepo.BulkCreate(ctx, validUsers)
		if err != nil {
			return nil, fmt.Errorf("failed to bulk create users: %w", err)
		}

		// TASK-UC001-056: Merge results
		result.SuccessCount = bulkResult.SuccessCount
		result.FailureCount += bulkResult.FailureCount
		result.Errors = append(result.Errors, bulkResult.Errors...)
		result.CreatedUserIDs = bulkResult.CreatedUserIDs
	}

	return result, nil
}

// UpdateUser implements UserService.UpdateUser.
//
// TASK-UC001-057: UpdateUser implementation
func (s *DefaultUserService) UpdateUser(ctx context.Context, userID uuid.UUID, input user.UpdateUserInput) (*user.User, error) {
	// Extract tenant ID from context
	tenantID, ok := ctx.Value("tenant_id").(uuid.UUID)
	if !ok || tenantID == uuid.Nil {
		return nil, ErrMissingTenantContext
	}

	// Validate input
	if err := input.Validate(); err != nil {
		return nil, err
	}

	// Check if there are any updates
	if !input.HasUpdates() {
		return nil, &user.ValidationError{
			Field:   "input",
			Message: "no fields to update",
		}
	}

	// Fetch existing user
	existingUser, err := s.userRepo.FindByID(ctx, userID, tenantID)
	if err != nil {
		return nil, err
	}

	// Apply updates
	if input.DisplayName != nil {
		existingUser.DisplayName = *input.DisplayName
	}

	if input.ProfileAttributes != nil {
		existingUser.ProfileAttributes = input.ProfileAttributes
	}

	// Update in repository
	if err := s.userRepo.Update(ctx, existingUser); err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	// Create audit log
	var actorUserID *uuid.UUID
	if actorID, ok := ctx.Value("actor_user_id").(uuid.UUID); ok && actorID != uuid.Nil {
		actorUserID = &actorID
	}

	auditEntry := &audit.AuditLogEntry{
		TenantID:     tenantID,
		Timestamp:    time.Now().UTC(),
		ActorUserID:  actorUserID,
		Action:       "user.update",
		ResourceType: "user",
		ResourceID:   &userID,
		ResourceSnapshot: map[string]interface{}{
			"display_name":       existingUser.DisplayName,
			"profile_attributes": existingUser.ProfileAttributes,
		},
	}

	if err := s.auditRepo.Create(ctx, auditEntry); err != nil {
		s.logger.Error("failed to create audit log", "error", err)
	}

	return existingUser, nil
}

// DeactivateUser implements UserService.DeactivateUser.
//
// TASK-UC001-058: DeactivateUser implementation
func (s *DefaultUserService) DeactivateUser(ctx context.Context, userID, tenantID uuid.UUID) error {
	// Deactivate user in repository
	if err := s.userRepo.Deactivate(ctx, userID, tenantID); err != nil {
		return err
	}

	// Create audit log
	var actorUserID *uuid.UUID
	if actorID, ok := ctx.Value("actor_user_id").(uuid.UUID); ok && actorID != uuid.Nil {
		actorUserID = &actorID
	}

	auditEntry := &audit.AuditLogEntry{
		TenantID:     tenantID,
		Timestamp:    time.Now().UTC(),
		ActorUserID:  actorUserID,
		Action:       "user.deactivate",
		ResourceType: "user",
		ResourceID:   &userID,
		ResourceSnapshot: map[string]interface{}{
			"status": "suspended",
		},
	}

	if err := s.auditRepo.Create(ctx, auditEntry); err != nil {
		s.logger.Error("failed to create audit log", "error", err)
	}

	// TODO: Revoke active sessions when SessionService is implemented
	s.logger.Info("session revocation would be performed (not yet implemented)",
		"user_id", userID,
	)

	return nil
}

// GetUserByID implements UserService.GetUserByID.
func (s *DefaultUserService) GetUserByID(ctx context.Context, userID, tenantID uuid.UUID) (*user.User, error) {
	return s.userRepo.FindByID(ctx, userID, tenantID)
}

// GetUserByEmail implements UserService.GetUserByEmail.
func (s *DefaultUserService) GetUserByEmail(ctx context.Context, email string, tenantID uuid.UUID) (*user.User, error) {
	return s.userRepo.FindByEmail(ctx, email, tenantID)
}

// ListUsers implements UserService.ListUsers.
func (s *DefaultUserService) ListUsers(ctx context.Context, tenantID uuid.UUID, filters repository.Filters) ([]*user.User, int64, error) {
	users, err := s.userRepo.FindByTenantID(ctx, tenantID, filters)
	if err != nil {
		return nil, 0, err
	}

	count, err := s.userRepo.Count(ctx, tenantID, filters)
	if err != nil {
		return nil, 0, err
	}

	return users, count, nil
}
