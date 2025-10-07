package service

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/oneops/ticket-service/internal/domain/audit"
	"github.com/oneops/ticket-service/internal/domain/user"
	"github.com/oneops/ticket-service/internal/repository"
)

// MockUserRepository is a mock implementation of UserRepository for testing.
type MockUserRepository struct {
	CreateFunc         func(ctx context.Context, u *user.User) error
	FindByIDFunc       func(ctx context.Context, userID, tenantID uuid.UUID) (*user.User, error)
	FindByEmailFunc    func(ctx context.Context, email string, tenantID uuid.UUID) (*user.User, error)
	FindByTenantIDFunc func(ctx context.Context, tenantID uuid.UUID, filters repository.Filters) ([]*user.User, error)
	UpdateFunc         func(ctx context.Context, u *user.User) error
	DeactivateFunc     func(ctx context.Context, userID, tenantID uuid.UUID) error
	BulkCreateFunc     func(ctx context.Context, users []*user.User) (*user.BulkResult, error)
	ExistsFunc         func(ctx context.Context, email string, tenantID uuid.UUID) (bool, error)
	CountFunc          func(ctx context.Context, tenantID uuid.UUID, filters repository.Filters) (int64, error)
}

func (m *MockUserRepository) Create(ctx context.Context, u *user.User) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, u)
	}
	return nil
}

func (m *MockUserRepository) FindByID(ctx context.Context, userID, tenantID uuid.UUID) (*user.User, error) {
	if m.FindByIDFunc != nil {
		return m.FindByIDFunc(ctx, userID, tenantID)
	}
	return nil, repository.ErrNotFound
}

func (m *MockUserRepository) FindByEmail(ctx context.Context, email string, tenantID uuid.UUID) (*user.User, error) {
	if m.FindByEmailFunc != nil {
		return m.FindByEmailFunc(ctx, email, tenantID)
	}
	return nil, repository.ErrNotFound
}

func (m *MockUserRepository) FindByTenantID(ctx context.Context, tenantID uuid.UUID, filters repository.Filters) ([]*user.User, error) {
	if m.FindByTenantIDFunc != nil {
		return m.FindByTenantIDFunc(ctx, tenantID, filters)
	}
	return nil, nil
}

func (m *MockUserRepository) Update(ctx context.Context, u *user.User) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, u)
	}
	return nil
}

func (m *MockUserRepository) Deactivate(ctx context.Context, userID, tenantID uuid.UUID) error {
	if m.DeactivateFunc != nil {
		return m.DeactivateFunc(ctx, userID, tenantID)
	}
	return nil
}

func (m *MockUserRepository) BulkCreate(ctx context.Context, users []*user.User) (*user.BulkResult, error) {
	if m.BulkCreateFunc != nil {
		return m.BulkCreateFunc(ctx, users)
	}
	return &user.BulkResult{
		TotalProcessed: len(users),
		SuccessCount:   len(users),
		CreatedUserIDs: make([]uuid.UUID, len(users)),
	}, nil
}

func (m *MockUserRepository) Exists(ctx context.Context, email string, tenantID uuid.UUID) (bool, error) {
	if m.ExistsFunc != nil {
		return m.ExistsFunc(ctx, email, tenantID)
	}
	return false, nil
}

func (m *MockUserRepository) Count(ctx context.Context, tenantID uuid.UUID, filters repository.Filters) (int64, error) {
	if m.CountFunc != nil {
		return m.CountFunc(ctx, tenantID, filters)
	}
	return 0, nil
}

// MockAuditRepository is a mock implementation of AuditRepository for testing.
type MockAuditRepository struct {
	CreateFunc func(ctx context.Context, entry *audit.AuditLogEntry) error
}

func (m *MockAuditRepository) Create(ctx context.Context, entry *audit.AuditLogEntry) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, entry)
	}
	return nil
}

func (m *MockAuditRepository) FindByFilters(ctx context.Context, filters audit.AuditFilters) ([]*audit.AuditLogEntry, error) {
	return nil, nil
}

func (m *MockAuditRepository) Count(ctx context.Context, filters audit.AuditFilters) (int64, error) {
	return 0, nil
}

// Helper function to create a context with tenant and actor IDs.
func createTestContext(tenantID, actorID uuid.UUID) context.Context {
	ctx := context.Background()
	ctx = context.WithValue(ctx, "tenant_id", tenantID)
	ctx = context.WithValue(ctx, "actor_user_id", actorID)
	return ctx
}

// Test CreateUser - Happy Path
func TestUserService_CreateUser_Success(t *testing.T) {
	tenantID := uuid.New()
	actorID := uuid.New()
	ctx := createTestContext(tenantID, actorID)

	mockUserRepo := &MockUserRepository{
		ExistsFunc: func(ctx context.Context, email string, tenantID uuid.UUID) (bool, error) {
			return false, nil // Email doesn't exist
		},
		CreateFunc: func(ctx context.Context, u *user.User) error {
			return nil // Success
		},
	}

	mockAuditRepo := &MockAuditRepository{}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	service := NewUserService(mockUserRepo, mockAuditRepo, logger)

	input := user.CreateUserInput{
		TenantID:    tenantID,
		Email:       "test@example.com",
		DisplayName: "Test User",
		UserType:    user.UserTypeHuman,
	}

	createdUser, err := service.CreateUser(ctx, input)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if createdUser == nil {
		t.Fatal("expected user to be created, got nil")
	}

	if createdUser.Email != "test@example.com" {
		t.Errorf("expected email 'test@example.com', got '%s'", createdUser.Email)
	}

	if createdUser.Status != user.UserStatusInactive {
		t.Errorf("expected status 'inactive', got '%s'", createdUser.Status)
	}
}

// Test CreateUser - Missing Tenant Context
func TestUserService_CreateUser_MissingTenantContext(t *testing.T) {
	ctx := context.Background() // No tenant ID

	mockUserRepo := &MockUserRepository{}
	mockAuditRepo := &MockAuditRepository{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	service := NewUserService(mockUserRepo, mockAuditRepo, logger)

	input := user.CreateUserInput{
		Email:       "test@example.com",
		DisplayName: "Test User",
	}

	_, err := service.CreateUser(ctx, input)

	if !errors.Is(err, ErrMissingTenantContext) {
		t.Errorf("expected ErrMissingTenantContext, got %v", err)
	}
}

// Test CreateUser - Email Already Exists
func TestUserService_CreateUser_EmailExists(t *testing.T) {
	tenantID := uuid.New()
	actorID := uuid.New()
	ctx := createTestContext(tenantID, actorID)

	mockUserRepo := &MockUserRepository{
		ExistsFunc: func(ctx context.Context, email string, tenantID uuid.UUID) (bool, error) {
			return true, nil // Email exists
		},
	}

	mockAuditRepo := &MockAuditRepository{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	service := NewUserService(mockUserRepo, mockAuditRepo, logger)

	input := user.CreateUserInput{
		TenantID:    tenantID,
		Email:       "existing@example.com",
		DisplayName: "Test User",
	}

	_, err := service.CreateUser(ctx, input)

	if !errors.Is(err, repository.ErrEmailExists) {
		t.Errorf("expected ErrEmailExists, got %v", err)
	}
}

// Test ValidateUserInput - Invalid Email
func TestUserService_ValidateUserInput_InvalidEmail(t *testing.T) {
	mockUserRepo := &MockUserRepository{}
	mockAuditRepo := &MockAuditRepository{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	service := NewUserService(mockUserRepo, mockAuditRepo, logger).(*DefaultUserService)

	input := user.CreateUserInput{
		TenantID:    uuid.New(),
		Email:       "invalid-email",
		DisplayName: "Test User",
	}

	err := service.ValidateUserInput(input)

	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	var validationErr *user.ValidationError
	if !errors.As(err, &validationErr) {
		t.Errorf("expected ValidationError, got %T", err)
	}

	if validationErr.Field != "email" {
		t.Errorf("expected field 'email', got '%s'", validationErr.Field)
	}
}

// Test ValidateUserInput - Display Name Too Short
func TestUserService_ValidateUserInput_DisplayNameTooShort(t *testing.T) {
	mockUserRepo := &MockUserRepository{}
	mockAuditRepo := &MockAuditRepository{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	service := NewUserService(mockUserRepo, mockAuditRepo, logger).(*DefaultUserService)

	input := user.CreateUserInput{
		TenantID:    uuid.New(),
		Email:       "test@example.com",
		DisplayName: "A", // Too short
	}

	err := service.ValidateUserInput(input)

	if err == nil {
		t.Fatal("expected validation error, got nil")
	}

	var validationErr *user.ValidationError
	if !errors.As(err, &validationErr) {
		t.Errorf("expected ValidationError, got %T", err)
	}

	if validationErr.Field != "display_name" {
		t.Errorf("expected field 'display_name', got '%s'", validationErr.Field)
	}
}

// Test BulkCreateUsers - Dry Run
func TestUserService_BulkCreateUsers_DryRun(t *testing.T) {
	tenantID := uuid.New()
	ctx := createTestContext(tenantID, uuid.New())

	mockUserRepo := &MockUserRepository{
		ExistsFunc: func(ctx context.Context, email string, tenantID uuid.UUID) (bool, error) {
			return false, nil
		},
	}

	mockAuditRepo := &MockAuditRepository{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	service := NewUserService(mockUserRepo, mockAuditRepo, logger)

	users := []user.CreateUserInput{
		{
			TenantID:    tenantID,
			Email:       "user1@example.com",
			DisplayName: "User One",
		},
		{
			TenantID:    tenantID,
			Email:       "user2@example.com",
			DisplayName: "User Two",
		},
	}

	result, err := service.BulkCreateUsers(ctx, users, true) // Dry run

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !result.DryRun {
		t.Error("expected DryRun to be true")
	}

	if result.SuccessCount != 2 {
		t.Errorf("expected 2 successful validations, got %d", result.SuccessCount)
	}

	if len(result.CreatedUserIDs) != 0 {
		t.Error("expected no users to be created in dry run mode")
	}
}

// Test UpdateUser - Success
func TestUserService_UpdateUser_Success(t *testing.T) {
	tenantID := uuid.New()
	userID := uuid.New()
	ctx := createTestContext(tenantID, uuid.New())

	existingUser := &user.User{
		UserID:      userID,
		TenantID:    tenantID,
		Email:       "test@example.com",
		DisplayName: "Old Name",
		Status:      user.UserStatusActive,
	}

	mockUserRepo := &MockUserRepository{
		FindByIDFunc: func(ctx context.Context, uid, tid uuid.UUID) (*user.User, error) {
			return existingUser, nil
		},
		UpdateFunc: func(ctx context.Context, u *user.User) error {
			return nil
		},
	}

	mockAuditRepo := &MockAuditRepository{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	service := NewUserService(mockUserRepo, mockAuditRepo, logger)

	newName := "New Name"
	input := user.UpdateUserInput{
		DisplayName: &newName,
	}

	updatedUser, err := service.UpdateUser(ctx, userID, input)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if updatedUser.DisplayName != "New Name" {
		t.Errorf("expected display name 'New Name', got '%s'", updatedUser.DisplayName)
	}
}

// Test DeactivateUser - Success
func TestUserService_DeactivateUser_Success(t *testing.T) {
	tenantID := uuid.New()
	userID := uuid.New()
	ctx := createTestContext(tenantID, uuid.New())

	mockUserRepo := &MockUserRepository{
		DeactivateFunc: func(ctx context.Context, uid, tid uuid.UUID) error {
			return nil
		},
	}

	mockAuditRepo := &MockAuditRepository{}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	service := NewUserService(mockUserRepo, mockAuditRepo, logger)

	err := service.DeactivateUser(ctx, userID, tenantID)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}
