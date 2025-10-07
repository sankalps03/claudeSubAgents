package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/oneops/ticket-service/internal/domain/user"
	"github.com/oneops/ticket-service/internal/repository"
)

// MockUserService is a mock implementation of UserService for testing.
type MockUserService struct {
	CreateUserFunc      func(ctx context.Context, input user.CreateUserInput) (*user.User, error)
	UpdateUserFunc      func(ctx context.Context, userID uuid.UUID, input user.UpdateUserInput) (*user.User, error)
	DeactivateUserFunc  func(ctx context.Context, userID, tenantID uuid.UUID) error
	BulkCreateUsersFunc func(ctx context.Context, users []user.CreateUserInput, dryRun bool) (*user.BulkResult, error)
	GetUserByIDFunc     func(ctx context.Context, userID, tenantID uuid.UUID) (*user.User, error)
	GetUserByEmailFunc  func(ctx context.Context, email string, tenantID uuid.UUID) (*user.User, error)
	ListUsersFunc       func(ctx context.Context, tenantID uuid.UUID, filters repository.Filters) ([]*user.User, int64, error)
}

func (m *MockUserService) CreateUser(ctx context.Context, input user.CreateUserInput) (*user.User, error) {
	if m.CreateUserFunc != nil {
		return m.CreateUserFunc(ctx, input)
	}
	return nil, nil
}

func (m *MockUserService) UpdateUser(ctx context.Context, userID uuid.UUID, input user.UpdateUserInput) (*user.User, error) {
	if m.UpdateUserFunc != nil {
		return m.UpdateUserFunc(ctx, userID, input)
	}
	return nil, nil
}

func (m *MockUserService) DeactivateUser(ctx context.Context, userID, tenantID uuid.UUID) error {
	if m.DeactivateUserFunc != nil {
		return m.DeactivateUserFunc(ctx, userID, tenantID)
	}
	return nil
}

func (m *MockUserService) BulkCreateUsers(ctx context.Context, users []user.CreateUserInput, dryRun bool) (*user.BulkResult, error) {
	if m.BulkCreateUsersFunc != nil {
		return m.BulkCreateUsersFunc(ctx, users, dryRun)
	}
	return nil, nil
}

func (m *MockUserService) ValidateUserInput(input user.CreateUserInput) error {
	return nil
}

func (m *MockUserService) GetUserByID(ctx context.Context, userID, tenantID uuid.UUID) (*user.User, error) {
	if m.GetUserByIDFunc != nil {
		return m.GetUserByIDFunc(ctx, userID, tenantID)
	}
	return nil, repository.ErrNotFound
}

func (m *MockUserService) GetUserByEmail(ctx context.Context, email string, tenantID uuid.UUID) (*user.User, error) {
	if m.GetUserByEmailFunc != nil {
		return m.GetUserByEmailFunc(ctx, email, tenantID)
	}
	return nil, repository.ErrNotFound
}

func (m *MockUserService) ListUsers(ctx context.Context, tenantID uuid.UUID, filters repository.Filters) ([]*user.User, int64, error) {
	if m.ListUsersFunc != nil {
		return m.ListUsersFunc(ctx, tenantID, filters)
	}
	return nil, 0, nil
}

// setupTestRouter creates a test gin router with the handler.
func setupTestRouter(handler *UserHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	v1 := router.Group("/v1")
	{
		v1.POST("/users", handler.CreateUser)
		v1.GET("/users/:id", handler.GetUser)
		v1.GET("/users", handler.ListUsers)
		v1.PATCH("/users/:id", handler.UpdateUser)
		v1.DELETE("/users/:id", handler.DeactivateUser)
		v1.POST("/users/bulk", handler.BulkCreateUsers)
	}

	return router
}

// TestCreateUser_Success tests successful user creation.
func TestCreateUser_Success(t *testing.T) {
	tenantID := uuid.New()
	actorID := uuid.New()

	mockService := &MockUserService{
		CreateUserFunc: func(ctx context.Context, input user.CreateUserInput) (*user.User, error) {
			return &user.User{
				UserID:      uuid.New(),
				TenantID:    tenantID,
				Email:       input.Email,
				DisplayName: input.DisplayName,
				Status:      user.UserStatusInactive,
				UserType:    user.UserTypeHuman,
			}, nil
		},
	}

	handler := NewUserHandler(mockService)
	router := setupTestRouter(handler)

	reqBody := CreateUserRequest{
		Email:       "test@example.com",
		DisplayName: "Test User",
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/v1/users", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Tenant-ID", tenantID.String())
	req.Header.Set("X-User-ID", actorID.String())

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", w.Code)
	}

	var response UserResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response.Email != "test@example.com" {
		t.Errorf("expected email 'test@example.com', got '%s'", response.Email)
	}
}

// TestCreateUser_EmailExists tests duplicate email error.
func TestCreateUser_EmailExists(t *testing.T) {
	tenantID := uuid.New()

	mockService := &MockUserService{
		CreateUserFunc: func(ctx context.Context, input user.CreateUserInput) (*user.User, error) {
			return nil, repository.ErrEmailExists
		},
	}

	handler := NewUserHandler(mockService)
	router := setupTestRouter(handler)

	reqBody := CreateUserRequest{
		Email:       "existing@example.com",
		DisplayName: "Test User",
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/v1/users", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Tenant-ID", tenantID.String())

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Errorf("expected status 409, got %d", w.Code)
	}

	var response ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response.Error != "email_already_exists" {
		t.Errorf("expected error 'email_already_exists', got '%s'", response.Error)
	}
}

// TestCreateUser_InvalidRequest tests invalid JSON request.
func TestCreateUser_InvalidRequest(t *testing.T) {
	mockService := &MockUserService{}
	handler := NewUserHandler(mockService)
	router := setupTestRouter(handler)

	req := httptest.NewRequest(http.MethodPost, "/v1/users", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

// TestGetUser_Success tests successful user retrieval.
func TestGetUser_Success(t *testing.T) {
	tenantID := uuid.New()
	userID := uuid.New()

	mockService := &MockUserService{
		GetUserByIDFunc: func(ctx context.Context, uid, tid uuid.UUID) (*user.User, error) {
			return &user.User{
				UserID:      userID,
				TenantID:    tenantID,
				Email:       "test@example.com",
				DisplayName: "Test User",
				Status:      user.UserStatusActive,
				UserType:    user.UserTypeHuman,
			}, nil
		},
	}

	handler := NewUserHandler(mockService)
	router := setupTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/v1/users/"+userID.String(), nil)
	req.Header.Set("X-Tenant-ID", tenantID.String())

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var response UserResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response.UserID != userID {
		t.Errorf("expected user_id %s, got %s", userID, response.UserID)
	}
}

// TestGetUser_NotFound tests user not found error.
func TestGetUser_NotFound(t *testing.T) {
	tenantID := uuid.New()
	userID := uuid.New()

	mockService := &MockUserService{
		GetUserByIDFunc: func(ctx context.Context, uid, tid uuid.UUID) (*user.User, error) {
			return nil, repository.ErrNotFound
		},
	}

	handler := NewUserHandler(mockService)
	router := setupTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/v1/users/"+userID.String(), nil)
	req.Header.Set("X-Tenant-ID", tenantID.String())

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

// TestBulkCreateUsers_Success tests successful bulk user creation.
func TestBulkCreateUsers_Success(t *testing.T) {
	tenantID := uuid.New()

	mockService := &MockUserService{
		BulkCreateUsersFunc: func(ctx context.Context, users []user.CreateUserInput, dryRun bool) (*user.BulkResult, error) {
			return &user.BulkResult{
				TotalProcessed: 2,
				SuccessCount:   2,
				FailureCount:   0,
				CreatedUserIDs: []uuid.UUID{uuid.New(), uuid.New()},
				DryRun:         false,
			}, nil
		},
	}

	handler := NewUserHandler(mockService)
	router := setupTestRouter(handler)

	reqBody := BulkUserRequest{
		Operation: "create",
		DryRun:    false,
		Users: []CreateUserRequest{
			{Email: "user1@example.com", DisplayName: "User 1"},
			{Email: "user2@example.com", DisplayName: "User 2"},
		},
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/v1/users/bulk", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Tenant-ID", tenantID.String())

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var response BulkUserResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response.SuccessCount != 2 {
		t.Errorf("expected 2 successful creations, got %d", response.SuccessCount)
	}
}

// TestBulkCreateUsers_DryRun tests dry-run mode.
func TestBulkCreateUsers_DryRun(t *testing.T) {
	tenantID := uuid.New()

	mockService := &MockUserService{
		BulkCreateUsersFunc: func(ctx context.Context, users []user.CreateUserInput, dryRun bool) (*user.BulkResult, error) {
			if !dryRun {
				t.Error("expected dry-run mode to be true")
			}
			return &user.BulkResult{
				TotalProcessed: 2,
				SuccessCount:   2,
				FailureCount:   0,
				DryRun:         true,
			}, nil
		},
	}

	handler := NewUserHandler(mockService)
	router := setupTestRouter(handler)

	reqBody := BulkUserRequest{
		Operation: "create",
		DryRun:    true,
		Users: []CreateUserRequest{
			{Email: "user1@example.com", DisplayName: "User 1"},
			{Email: "user2@example.com", DisplayName: "User 2"},
		},
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/v1/users/bulk", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Tenant-ID", tenantID.String())

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var response BulkUserResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if !response.DryRun {
		t.Error("expected dry_run to be true in response")
	}
}

// TestUpdateUser_Success tests successful user update.
func TestUpdateUser_Success(t *testing.T) {
	tenantID := uuid.New()
	userID := uuid.New()

	mockService := &MockUserService{
		UpdateUserFunc: func(ctx context.Context, uid uuid.UUID, input user.UpdateUserInput) (*user.User, error) {
			return &user.User{
				UserID:      uid,
				TenantID:    tenantID,
				Email:       "test@example.com",
				DisplayName: *input.DisplayName,
				Status:      user.UserStatusActive,
				UserType:    user.UserTypeHuman,
			}, nil
		},
	}

	handler := NewUserHandler(mockService)
	router := setupTestRouter(handler)

	newName := "Updated Name"
	reqBody := UpdateUserRequest{
		DisplayName: &newName,
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPatch, "/v1/users/"+userID.String(), bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Tenant-ID", tenantID.String())

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var response UserResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response.DisplayName != "Updated Name" {
		t.Errorf("expected display name 'Updated Name', got '%s'", response.DisplayName)
	}
}

// TestDeactivateUser_Success tests successful user deactivation.
func TestDeactivateUser_Success(t *testing.T) {
	tenantID := uuid.New()
	userID := uuid.New()

	mockService := &MockUserService{
		DeactivateUserFunc: func(ctx context.Context, uid, tid uuid.UUID) error {
			return nil
		},
	}

	handler := NewUserHandler(mockService)
	router := setupTestRouter(handler)

	req := httptest.NewRequest(http.MethodDelete, "/v1/users/"+userID.String(), nil)
	req.Header.Set("X-Tenant-ID", tenantID.String())

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("expected status 204, got %d", w.Code)
	}
}

// TestDeactivateUser_NotFound tests user not found error during deactivation.
func TestDeactivateUser_NotFound(t *testing.T) {
	tenantID := uuid.New()
	userID := uuid.New()

	mockService := &MockUserService{
		DeactivateUserFunc: func(ctx context.Context, uid, tid uuid.UUID) error {
			return repository.ErrNotFound
		},
	}

	handler := NewUserHandler(mockService)
	router := setupTestRouter(handler)

	req := httptest.NewRequest(http.MethodDelete, "/v1/users/"+userID.String(), nil)
	req.Header.Set("X-Tenant-ID", tenantID.String())

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

// TestMapUserToResponse tests the mapping helper function.
func TestMapUserToResponse(t *testing.T) {
	userID := uuid.New()
	tenantID := uuid.New()
	authMethod := user.AuthMethodPassword

	u := &user.User{
		UserID:      userID,
		TenantID:    tenantID,
		Email:       "test@example.com",
		DisplayName: "Test User",
		Status:      user.UserStatusActive,
		UserType:    user.UserTypeHuman,
		AuthMethod:  &authMethod,
	}

	response := mapUserToResponse(u)

	if response.UserID != userID {
		t.Errorf("expected user_id %s, got %s", userID, response.UserID)
	}

	if response.Email != "test@example.com" {
		t.Errorf("expected email 'test@example.com', got '%s'", response.Email)
	}

	if response.AuthMethod == nil {
		t.Error("expected auth_method to be set, got nil")
	} else if *response.AuthMethod != "password" {
		t.Errorf("expected auth_method 'password', got '%s'", *response.AuthMethod)
	}
}

// TestValidationError tests validation error handling from service layer.
func TestCreateUser_ValidationError(t *testing.T) {
	tenantID := uuid.New()

	mockService := &MockUserService{
		CreateUserFunc: func(ctx context.Context, input user.CreateUserInput) (*user.User, error) {
			// Return a validation error from service layer
			return nil, &user.ValidationError{
				Field:   "display_name",
				Message: "display_name is too short",
			}
		},
	}

	handler := NewUserHandler(mockService)
	router := setupTestRouter(handler)

	// Use valid request format but service will return validation error
	reqBody := CreateUserRequest{
		Email:       "test@example.com",
		DisplayName: "AB", // This will pass gin validation but service will reject it
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/v1/users", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Tenant-ID", tenantID.String())

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}

	var response ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if response.Error != "validation_error" {
		t.Errorf("expected error 'validation_error', got '%s'", response.Error)
	}
}
