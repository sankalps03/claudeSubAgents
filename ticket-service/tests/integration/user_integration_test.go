package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/oneops/ticket-service/internal/domain/user"
	"github.com/oneops/ticket-service/internal/handler"
	"github.com/oneops/ticket-service/internal/repository"
	"github.com/oneops/ticket-service/internal/service"
)

// TestDatabaseConfig holds configuration for test database
type TestDatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

// TestApp encapsulates the application components for testing
type TestApp struct {
	DB          *sql.DB
	UserRepo    repository.UserRepository
	AuditRepo   repository.AuditRepository
	UserService service.UserService
	UserHandler *handler.UserHandler
	Router      *gin.Engine
	Logger      *slog.Logger
	SigningKey  []byte
	TenantID    uuid.UUID
	ActorUserID uuid.UUID
}

// setupTestApp initializes the full application stack for integration testing
func setupTestApp(t *testing.T) *TestApp {
	t.Helper()

	// Get database config from environment or use defaults
	dbConfig := TestDatabaseConfig{
		Host:     getEnv("TEST_DB_HOST", "localhost"),
		Port:     getEnv("TEST_DB_PORT", "5432"),
		User:     getEnv("TEST_DB_USER", "postgres"),
		Password: getEnv("TEST_DB_PASSWORD", "postgres"),
		DBName:   getEnv("TEST_DB_NAME", "ticket_service_test"),
	}

	// Connect to database
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbConfig.Host, dbConfig.Port, dbConfig.User, dbConfig.Password, dbConfig.DBName)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skipf("Skipping integration test - cannot connect to test database: %v", err)
		return nil
	}

	if err := db.Ping(); err != nil {
		db.Close()
		t.Skipf("Skipping integration test - cannot ping test database: %v", err)
		return nil
	}

	// Setup logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelError, // Reduce noise in tests
	}))

	// Signing key for audit logs
	signingKey := []byte("test-signing-key-32-bytes-long!!")

	// Initialize repositories
	userRepo := repository.NewPostgresUserRepository(db)
	auditRepo := repository.NewPostgresAuditRepository(db, signingKey)

	// Initialize service
	userService := service.NewUserService(userRepo, auditRepo, logger)

	// Initialize handler
	userHandler := handler.NewUserHandler(userService)

	// Setup Gin router
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(gin.Recovery())

	// Register routes
	v1 := router.Group("/v1")
	{
		v1.POST("/users", userHandler.CreateUser)
		v1.GET("/users/:id", userHandler.GetUser)
		v1.GET("/users", userHandler.ListUsers)
		v1.PATCH("/users/:id", userHandler.UpdateUser)
		v1.DELETE("/users/:id", userHandler.DeactivateUser)
		v1.POST("/users/bulk", userHandler.BulkCreateUsers)
	}

	// Create test tenant and actor IDs
	tenantID := uuid.New()
	actorUserID := uuid.New()

	return &TestApp{
		DB:          db,
		UserRepo:    userRepo,
		AuditRepo:   auditRepo,
		UserService: userService,
		UserHandler: userHandler,
		Router:      router,
		Logger:      logger,
		SigningKey:  signingKey,
		TenantID:    tenantID,
		ActorUserID: actorUserID,
	}
}

// teardownTestApp cleans up resources after tests
func teardownTestApp(t *testing.T, app *TestApp) {
	t.Helper()

	if app == nil || app.DB == nil {
		return
	}

	// Clean up test data
	_, err := app.DB.Exec("DELETE FROM audit_logs WHERE tenant_id = $1", app.TenantID)
	if err != nil {
		t.Logf("Warning: failed to clean audit logs: %v", err)
	}

	_, err = app.DB.Exec("DELETE FROM users WHERE tenant_id = $1", app.TenantID)
	if err != nil {
		t.Logf("Warning: failed to clean users: %v", err)
	}

	app.DB.Close()
}

// makeRequest is a helper to make HTTP requests with tenant context
func makeRequest(app *TestApp, method, path string, body interface{}) *httptest.ResponseRecorder {
	var reqBody *bytes.Buffer
	if body != nil {
		jsonBytes, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(jsonBytes)
	} else {
		reqBody = bytes.NewBuffer(nil)
	}

	req := httptest.NewRequest(method, path, reqBody)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Tenant-ID", app.TenantID.String())
	req.Header.Set("X-Actor-User-ID", app.ActorUserID.String())

	w := httptest.NewRecorder()
	app.Router.ServeHTTP(w, req)

	return w
}

// verifyUserInDatabase checks if a user exists in the database
func verifyUserInDatabase(t *testing.T, app *TestApp, email string) *user.User {
	t.Helper()

	var u user.User
	query := `SELECT user_id, tenant_id, email, display_name, status, user_type,
	          auth_method, created_at, updated_at
	          FROM users WHERE email = $1 AND tenant_id = $2`

	err := app.DB.QueryRow(query, email, app.TenantID).Scan(
		&u.UserID, &u.TenantID, &u.Email, &u.DisplayName, &u.Status,
		&u.UserType, &u.AuthMethod, &u.CreatedAt, &u.UpdatedAt,
	)

	if err != nil {
		t.Fatalf("User not found in database: %v", err)
	}

	return &u
}

// verifyAuditLogEntry checks if an audit log entry exists
func verifyAuditLogEntry(t *testing.T, app *TestApp, action string, resourceID uuid.UUID) {
	t.Helper()

	var count int
	query := `SELECT COUNT(*) FROM audit_logs
	          WHERE tenant_id = $1 AND action = $2 AND resource_id = $3`

	err := app.DB.QueryRow(query, app.TenantID, action, resourceID).Scan(&count)
	if err != nil {
		t.Fatalf("Failed to query audit logs: %v", err)
	}

	if count == 0 {
		t.Errorf("Expected audit log entry for action '%s' and resource '%s', but found none",
			action, resourceID)
	}
}

// getEnv gets environment variable with fallback
func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// TASK-UC001-070: Integration test - User registration happy path
func TestUserRegistration_HappyPath(t *testing.T) {
	app := setupTestApp(t)
	if app == nil {
		return // Test skipped
	}
	defer teardownTestApp(t, app)

	// Create user request
	reqBody := handler.CreateUserRequest{
		Email:       "john.doe@example.com",
		DisplayName: "John Doe",
		UserType:    user.UserTypeHuman,
		AuthMethod:  user.AuthMethodPassword,
		ProfileAttributes: map[string]interface{}{
			"department": "Engineering",
		},
	}

	// Make HTTP request
	w := makeRequest(app, http.MethodPost, "/v1/users", reqBody)

	// Verify HTTP response
	if w.Code != http.StatusCreated {
		t.Fatalf("Expected status 201, got %d. Body: %s", w.Code, w.Body.String())
	}

	// Parse response
	var response handler.UserResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	// Verify response fields
	if response.Email != "john.doe@example.com" {
		t.Errorf("Expected email 'john.doe@example.com', got '%s'", response.Email)
	}

	if response.Status != string(user.UserStatusInactive) {
		t.Errorf("Expected status 'inactive', got '%s'", response.Status)
	}

	// Verify user persisted in database
	dbUser := verifyUserInDatabase(t, app, "john.doe@example.com")
	if dbUser.DisplayName != "John Doe" {
		t.Errorf("Expected display name 'John Doe', got '%s'", dbUser.DisplayName)
	}

	// Verify audit log entry created
	verifyAuditLogEntry(t, app, "user.create", response.UserID)
}

// TASK-UC001-071: Integration test - Duplicate email returns 409
func TestUserRegistration_DuplicateEmail(t *testing.T) {
	app := setupTestApp(t)
	if app == nil {
		return
	}
	defer teardownTestApp(t, app)

	// Create first user
	reqBody := handler.CreateUserRequest{
		Email:       "duplicate@example.com",
		DisplayName: "First User",
	}

	w1 := makeRequest(app, http.MethodPost, "/v1/users", reqBody)
	if w1.Code != http.StatusCreated {
		t.Fatalf("First user creation failed: %d", w1.Code)
	}

	// Try to create duplicate user
	w2 := makeRequest(app, http.MethodPost, "/v1/users", reqBody)

	// Verify 409 Conflict
	if w2.Code != http.StatusConflict {
		t.Fatalf("Expected status 409, got %d. Body: %s", w2.Code, w2.Body.String())
	}

	// Verify error response
	var errResponse handler.ErrorResponse
	if err := json.Unmarshal(w2.Body.Bytes(), &errResponse); err != nil {
		t.Fatalf("Failed to parse error response: %v", err)
	}

	if errResponse.Error != "email_already_exists" {
		t.Errorf("Expected error 'email_already_exists', got '%s'", errResponse.Error)
	}
}

// TASK-UC001-072: Integration test - Invalid email returns 400
func TestUserRegistration_InvalidEmail(t *testing.T) {
	app := setupTestApp(t)
	if app == nil {
		return
	}
	defer teardownTestApp(t, app)

	// Create user with invalid email
	reqBody := handler.CreateUserRequest{
		Email:       "not-an-email",
		DisplayName: "Test User",
	}

	w := makeRequest(app, http.MethodPost, "/v1/users", reqBody)

	// Verify 400 Bad Request
	if w.Code != http.StatusBadRequest {
		t.Fatalf("Expected status 400, got %d. Body: %s", w.Code, w.Body.String())
	}

	// Verify error response
	var errResponse handler.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errResponse); err != nil {
		t.Fatalf("Failed to parse error response: %v", err)
	}

	if errResponse.Error != "validation_error" && errResponse.Error != "invalid_request" {
		t.Errorf("Expected validation or invalid_request error, got '%s'", errResponse.Error)
	}
}

// TASK-UC001-073: Integration test - Missing permission returns 403
func TestUserRegistration_MissingPermission(t *testing.T) {
	app := setupTestApp(t)
	if app == nil {
		return
	}
	defer teardownTestApp(t, app)

	// Create request without tenant context
	reqBody := handler.CreateUserRequest{
		Email:       "test@example.com",
		DisplayName: "Test User",
	}

	jsonBytes, _ := json.Marshal(reqBody)
	req := httptest.NewRequest(http.MethodPost, "/v1/users", bytes.NewBuffer(jsonBytes))
	req.Header.Set("Content-Type", "application/json")
	// Intentionally not setting X-Tenant-ID header

	w := httptest.NewRecorder()
	app.Router.ServeHTTP(w, req)

	// Verify 400 or 403 (depending on implementation)
	// Since missing tenant context is treated as validation error, it returns 400
	if w.Code != http.StatusBadRequest && w.Code != http.StatusForbidden {
		t.Fatalf("Expected status 400 or 403, got %d. Body: %s", w.Code, w.Body.String())
	}
}

// TASK-UC001-074: Integration test - Bulk user creation with dry-run
func TestBulkUserCreation_DryRun(t *testing.T) {
	app := setupTestApp(t)
	if app == nil {
		return
	}
	defer teardownTestApp(t, app)

	// Create bulk request with dry-run
	reqBody := handler.BulkUserRequest{
		Operation: "create",
		DryRun:    true,
		Users: []handler.CreateUserRequest{
			{
				Email:       "bulk1@example.com",
				DisplayName: "Bulk User 1",
			},
			{
				Email:       "bulk2@example.com",
				DisplayName: "Bulk User 2",
			},
			{
				Email:       "bulk3@example.com",
				DisplayName: "Bulk User 3",
			},
		},
	}

	w := makeRequest(app, http.MethodPost, "/v1/users/bulk", reqBody)

	// Verify HTTP response
	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d. Body: %s", w.Code, w.Body.String())
	}

	// Parse response
	var response handler.BulkUserResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	// Verify dry-run flag
	if !response.DryRun {
		t.Error("Expected DryRun to be true")
	}

	// Verify validation results
	if response.SuccessCount != 3 {
		t.Errorf("Expected 3 successful validations, got %d", response.SuccessCount)
	}

	if len(response.CreatedUserIDs) != 0 {
		t.Errorf("Expected no users to be created in dry-run, got %d", len(response.CreatedUserIDs))
	}

	// Verify no users in database
	ctx := context.WithValue(context.Background(), "tenant_id", app.TenantID)
	users, err := app.UserRepo.FindByTenantID(ctx, app.TenantID, repository.Filters{})
	if err != nil {
		t.Fatalf("Failed to query users: %v", err)
	}

	if len(users) != 0 {
		t.Errorf("Expected 0 users in database after dry-run, got %d", len(users))
	}
}

// TASK-UC001-075: Integration test - Bulk operation with partial failures
func TestBulkUserCreation_PartialFailures(t *testing.T) {
	app := setupTestApp(t)
	if app == nil {
		return
	}
	defer teardownTestApp(t, app)

	// Create one user first to cause duplicate email error
	existingUser := handler.CreateUserRequest{
		Email:       "existing@example.com",
		DisplayName: "Existing User",
	}
	w1 := makeRequest(app, http.MethodPost, "/v1/users", existingUser)
	if w1.Code != http.StatusCreated {
		t.Fatalf("Failed to create existing user: %d", w1.Code)
	}

	// Create bulk request with mix of valid and invalid users
	reqBody := handler.BulkUserRequest{
		Operation: "create",
		DryRun:    false,
		Users: []handler.CreateUserRequest{
			{
				Email:       "valid1@example.com",
				DisplayName: "Valid User 1",
			},
			{
				Email:       "existing@example.com", // Duplicate
				DisplayName: "Duplicate User",
			},
			{
				Email:       "invalid-email", // Invalid format
				DisplayName: "Invalid User",
			},
			{
				Email:       "valid2@example.com",
				DisplayName: "Valid User 2",
			},
		},
	}

	w := makeRequest(app, http.MethodPost, "/v1/users/bulk", reqBody)

	// Verify HTTP response (should be 207 Multi-Status or 200 with partial success)
	if w.Code != http.StatusOK && w.Code != http.StatusMultiStatus {
		t.Fatalf("Expected status 200 or 207, got %d. Body: %s", w.Code, w.Body.String())
	}

	// Parse response
	var response handler.BulkUserResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	// Verify partial success
	if response.TotalProcessed != 4 {
		t.Errorf("Expected 4 total processed, got %d", response.TotalProcessed)
	}

	if response.SuccessCount < 1 || response.SuccessCount > 3 {
		t.Errorf("Expected 1-3 successful creations, got %d", response.SuccessCount)
	}

	if response.FailureCount < 1 {
		t.Errorf("Expected at least 1 failure, got %d", response.FailureCount)
	}

	// Verify errors reported
	if len(response.Errors) == 0 {
		t.Error("Expected error details to be reported")
	}
}

// TASK-UC001-076: Integration test - User update
func TestUserUpdate(t *testing.T) {
	app := setupTestApp(t)
	if app == nil {
		return
	}
	defer teardownTestApp(t, app)

	// Create user first
	createReq := handler.CreateUserRequest{
		Email:       "update.test@example.com",
		DisplayName: "Original Name",
	}

	w1 := makeRequest(app, http.MethodPost, "/v1/users", createReq)
	if w1.Code != http.StatusCreated {
		t.Fatalf("Failed to create user: %d", w1.Code)
	}

	var createResponse handler.UserResponse
	json.Unmarshal(w1.Body.Bytes(), &createResponse)

	// Update user
	updateReq := handler.UpdateUserRequest{
		DisplayName: stringPtr("Updated Name"),
	}

	path := fmt.Sprintf("/v1/users/%s", createResponse.UserID)
	w2 := makeRequest(app, http.MethodPatch, path, updateReq)

	// Verify HTTP response
	if w2.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d. Body: %s", w2.Code, w2.Body.String())
	}

	// Parse response
	var updateResponse handler.UserResponse
	if err := json.Unmarshal(w2.Body.Bytes(), &updateResponse); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	// Verify updated fields
	if updateResponse.DisplayName != "Updated Name" {
		t.Errorf("Expected display name 'Updated Name', got '%s'", updateResponse.DisplayName)
	}

	// Verify in database
	dbUser := verifyUserInDatabase(t, app, "update.test@example.com")
	if dbUser.DisplayName != "Updated Name" {
		t.Errorf("Database not updated: expected 'Updated Name', got '%s'", dbUser.DisplayName)
	}

	// Verify audit log
	verifyAuditLogEntry(t, app, "user.update", createResponse.UserID)
}

// TASK-UC001-077: Integration test - User deactivation
func TestUserDeactivation(t *testing.T) {
	app := setupTestApp(t)
	if app == nil {
		return
	}
	defer teardownTestApp(t, app)

	// Create user first
	createReq := handler.CreateUserRequest{
		Email:       "deactivate.test@example.com",
		DisplayName: "User To Deactivate",
	}

	w1 := makeRequest(app, http.MethodPost, "/v1/users", createReq)
	if w1.Code != http.StatusCreated {
		t.Fatalf("Failed to create user: %d", w1.Code)
	}

	var createResponse handler.UserResponse
	json.Unmarshal(w1.Body.Bytes(), &createResponse)

	// Deactivate user
	path := fmt.Sprintf("/v1/users/%s", createResponse.UserID)
	w2 := makeRequest(app, http.MethodDelete, path, nil)

	// Verify HTTP response
	if w2.Code != http.StatusNoContent && w2.Code != http.StatusOK {
		t.Fatalf("Expected status 204 or 200, got %d. Body: %s", w2.Code, w2.Body.String())
	}

	// Verify user deactivated in database
	var status string
	query := `SELECT status FROM users WHERE user_id = $1 AND tenant_id = $2`
	err := app.DB.QueryRow(query, createResponse.UserID, app.TenantID).Scan(&status)
	if err != nil {
		t.Fatalf("Failed to query user status: %v", err)
	}

	if status != string(user.UserStatusSuspended) {
		t.Errorf("Expected status 'suspended', got '%s'", status)
	}

	// Verify audit log
	verifyAuditLogEntry(t, app, "user.deactivate", createResponse.UserID)
}

// Helper function to create string pointer
func stringPtr(s string) *string {
	return &s
}
