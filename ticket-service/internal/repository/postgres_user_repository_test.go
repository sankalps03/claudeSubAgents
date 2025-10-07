package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/oneops/ticket-service/internal/domain/user"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// TASK-UC001-021: Email normalization tests
// ============================================================================

// TestUserRepository_Create_EmailNormalization_MixedCase verifies that emails
// with mixed case are normalized to lowercase before insertion.
func TestUserRepository_Create_EmailNormalization_MixedCase(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	tenantID := uuid.New()
	testUser := &user.User{
		TenantID:    tenantID,
		Email:       "Test.User@Example.COM", // Mixed case
		DisplayName: "Test User",
		Status:      user.UserStatusInactive,
		UserType:    user.UserTypeHuman,
	}

	// Expect INSERT query with lowercase email
	mock.ExpectExec(`INSERT INTO users`).
		WithArgs(
			sqlmock.AnyArg(), // user_id (generated)
			tenantID,
			"test.user@example.com", // Email should be lowercased
			"Test User",
			user.UserStatusInactive,
			user.UserTypeHuman,
			sqlmock.AnyArg(), // auth_method
			sqlmock.AnyArg(), // profile_attributes
			sqlmock.AnyArg(), // created_at
			sqlmock.AnyArg(), // updated_at
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create(context.Background(), testUser)

	assert.NoError(t, err)
	assert.Equal(t, "test.user@example.com", testUser.Email,
		"Email should be normalized to lowercase")

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err, "All SQL expectations should be met")
}

// TestUserRepository_Create_EmailNormalization_AllCaps verifies that emails
// in all caps are normalized to lowercase.
func TestUserRepository_Create_EmailNormalization_AllCaps(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	tenantID := uuid.New()
	testUser := &user.User{
		TenantID:    tenantID,
		Email:       "JANE.DOE@EXAMPLE.COM", // All caps
		DisplayName: "Jane Doe",
		Status:      user.UserStatusInactive,
		UserType:    user.UserTypeHuman,
	}

	// Expect INSERT query with lowercase email
	mock.ExpectExec(`INSERT INTO users`).
		WithArgs(
			sqlmock.AnyArg(),
			tenantID,
			"jane.doe@example.com", // Email should be lowercased
			"Jane Doe",
			user.UserStatusInactive,
			user.UserTypeHuman,
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create(context.Background(), testUser)

	assert.NoError(t, err)
	assert.Equal(t, "jane.doe@example.com", testUser.Email,
		"Email should be normalized to lowercase")

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_Create_EmailNormalization_Unicode verifies that Unicode
// characters in emails are handled correctly by strings.ToLower().
func TestUserRepository_Create_EmailNormalization_Unicode(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	tenantID := uuid.New()
	testUser := &user.User{
		TenantID:    tenantID,
		Email:       "JÜRGEN@MÜNCHEN.DE", // Unicode characters
		DisplayName: "Jürgen",
		Status:      user.UserStatusInactive,
		UserType:    user.UserTypeHuman,
	}

	// Expect INSERT query with lowercase Unicode email
	mock.ExpectExec(`INSERT INTO users`).
		WithArgs(
			sqlmock.AnyArg(),
			tenantID,
			"jürgen@münchen.de", // Unicode lowercased
			"Jürgen",
			user.UserStatusInactive,
			user.UserTypeHuman,
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create(context.Background(), testUser)

	assert.NoError(t, err)
	assert.Equal(t, "jürgen@münchen.de", testUser.Email,
		"Email with Unicode should be normalized to lowercase")

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// ============================================================================
// TASK-UC001-022: UUID generation tests
// ============================================================================

// TestUserRepository_Create_UUIDGeneration_NilUUID verifies that a UUID is
// generated when user_id is nil.
func TestUserRepository_Create_UUIDGeneration_NilUUID(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	tenantID := uuid.New()
	testUser := &user.User{
		UserID:      uuid.Nil, // No UUID provided
		TenantID:    tenantID,
		Email:       "test@example.com",
		DisplayName: "Test User",
		Status:      user.UserStatusInactive,
		UserType:    user.UserTypeHuman,
	}

	mock.ExpectExec(`INSERT INTO users`).
		WithArgs(
			sqlmock.AnyArg(), // UUID should be generated
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create(context.Background(), testUser)

	assert.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, testUser.UserID,
		"UserID should be generated if nil")
	// Validate it's a valid UUID v4 (version bits should be 0100)
	version := testUser.UserID.Version()
	assert.Equal(t, uuid.Version(4), version,
		"Generated UUID should be version 4")

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_Create_UUIDGeneration_PreserveExisting verifies that
// an existing UUID is preserved if already set.
func TestUserRepository_Create_UUIDGeneration_PreserveExisting(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	existingID := uuid.New()
	tenantID := uuid.New()
	testUser := &user.User{
		UserID:      existingID, // Existing UUID
		TenantID:    tenantID,
		Email:       "test@example.com",
		DisplayName: "Test User",
		Status:      user.UserStatusInactive,
		UserType:    user.UserTypeHuman,
	}

	mock.ExpectExec(`INSERT INTO users`).
		WithArgs(
			existingID, // Should preserve existing UUID
			tenantID,
			"test@example.com",
			"Test User",
			user.UserStatusInactive,
			user.UserTypeHuman,
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create(context.Background(), testUser)

	assert.NoError(t, err)
	assert.Equal(t, existingID, testUser.UserID,
		"Existing UUID should be preserved")

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// ============================================================================
// TASK-UC001-023: Timestamp generation tests
// ============================================================================

// TestUserRepository_Create_TimestampGeneration verifies that created_at and
// updated_at are set to the current time in UTC.
func TestUserRepository_Create_TimestampGeneration(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	tenantID := uuid.New()
	testUser := &user.User{
		TenantID:    tenantID,
		Email:       "test@example.com",
		DisplayName: "Test User",
		Status:      user.UserStatusInactive,
		UserType:    user.UserTypeHuman,
	}

	beforeCreate := time.Now().UTC()

	mock.ExpectExec(`INSERT INTO users`).
		WithArgs(
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create(context.Background(), testUser)
	afterCreate := time.Now().UTC()

	assert.NoError(t, err)

	// Verify created_at is set
	assert.False(t, testUser.CreatedAt.IsZero(),
		"CreatedAt should be set")
	assert.True(t, testUser.CreatedAt.After(beforeCreate.Add(-1*time.Second)),
		"CreatedAt should be after test start")
	assert.True(t, testUser.CreatedAt.Before(afterCreate.Add(1*time.Second)),
		"CreatedAt should be before test end")

	// Verify updated_at is set
	assert.False(t, testUser.UpdatedAt.IsZero(),
		"UpdatedAt should be set")
	assert.Equal(t, testUser.CreatedAt, testUser.UpdatedAt,
		"CreatedAt and UpdatedAt should be equal for new users")

	// Verify timestamps are in UTC
	assert.Equal(t, time.UTC, testUser.CreatedAt.Location(),
		"CreatedAt should be in UTC")
	assert.Equal(t, time.UTC, testUser.UpdatedAt.Location(),
		"UpdatedAt should be in UTC")

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// ============================================================================
// TASK-UC001-024: SQL INSERT and error handling tests
// ============================================================================

// TestUserRepository_Create_Success verifies the full Create flow with all fields.
func TestUserRepository_Create_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	tenantID := uuid.New()
	authMethod := user.AuthMethodPassword
	testUser := &user.User{
		TenantID:    tenantID,
		Email:       "test@example.com",
		DisplayName: "Test User",
		Status:      user.UserStatusInactive,
		UserType:    user.UserTypeHuman,
		AuthMethod:  &authMethod,
		ProfileAttributes: map[string]interface{}{
			"department": "Engineering",
			"title":      "Senior Engineer",
		},
	}

	mock.ExpectExec(`INSERT INTO users`).
		WithArgs(
			sqlmock.AnyArg(), // user_id
			tenantID,
			"test@example.com",
			"Test User",
			user.UserStatusInactive,
			user.UserTypeHuman,
			sqlmock.AnyArg(), // auth_method (sql.NullString)
			sqlmock.AnyArg(), // profile_attributes (JSONB)
			sqlmock.AnyArg(), // created_at
			sqlmock.AnyArg(), // updated_at
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create(context.Background(), testUser)

	assert.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, testUser.UserID, "UserID should be generated")
	assert.False(t, testUser.CreatedAt.IsZero(), "CreatedAt should be set")
	assert.False(t, testUser.UpdatedAt.IsZero(), "UpdatedAt should be set")

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_Create_DuplicateEmail verifies that ErrEmailExists is
// returned when attempting to create a user with a duplicate email in the same tenant.
func TestUserRepository_Create_DuplicateEmail(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	tenantID := uuid.New()
	testUser := &user.User{
		TenantID:    tenantID,
		Email:       "existing@example.com",
		DisplayName: "Test User",
		Status:      user.UserStatusInactive,
		UserType:    user.UserTypeHuman,
	}

	// Simulate PostgreSQL unique constraint violation
	pqErr := &pq.Error{
		Code:       "23505", // unique_violation
		Constraint: "users_tenant_id_email_key",
	}

	mock.ExpectExec(`INSERT INTO users`).
		WithArgs(
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
		).
		WillReturnError(pqErr)

	err = repo.Create(context.Background(), testUser)

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrEmailExists,
		"Should return ErrEmailExists for duplicate email")

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_Create_ServiceAccount verifies service account creation
// with api_key auth method.
func TestUserRepository_Create_ServiceAccount(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	tenantID := uuid.New()
	authMethod := user.AuthMethodAPIKey
	testUser := &user.User{
		TenantID:    tenantID,
		Email:       "service@example.com",
		DisplayName: "API Service Account",
		Status:      user.UserStatusInactive,
		UserType:    user.UserTypeServiceAccount,
		AuthMethod:  &authMethod,
	}

	mock.ExpectExec(`INSERT INTO users`).
		WithArgs(
			sqlmock.AnyArg(),
			tenantID,
			"service@example.com",
			"API Service Account",
			user.UserStatusInactive,
			user.UserTypeServiceAccount,
			sqlmock.AnyArg(), // auth_method should be api_key
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create(context.Background(), testUser)

	assert.NoError(t, err)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_Create_DatabaseError verifies handling of general database errors.
func TestUserRepository_Create_DatabaseError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	tenantID := uuid.New()
	testUser := &user.User{
		TenantID:    tenantID,
		Email:       "test@example.com",
		DisplayName: "Test User",
		Status:      user.UserStatusInactive,
		UserType:    user.UserTypeHuman,
	}

	// Simulate a generic database error
	mock.ExpectExec(`INSERT INTO users`).
		WillReturnError(sql.ErrConnDone)

	err = repo.Create(context.Background(), testUser)

	assert.Error(t, err)
	assert.NotErrorIs(t, err, ErrEmailExists,
		"Should not return ErrEmailExists for generic database error")

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_Create_NilAuthMethod verifies handling of nil auth_method.
func TestUserRepository_Create_NilAuthMethod(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	tenantID := uuid.New()
	testUser := &user.User{
		TenantID:    tenantID,
		Email:       "test@example.com",
		DisplayName: "Test User",
		Status:      user.UserStatusInactive,
		UserType:    user.UserTypeHuman,
		AuthMethod:  nil, // No auth method
	}

	mock.ExpectExec(`INSERT INTO users`).
		WithArgs(
			sqlmock.AnyArg(),
			tenantID,
			"test@example.com",
			"Test User",
			user.UserStatusInactive,
			user.UserTypeHuman,
			sql.NullString{Valid: false}, // auth_method should be NULL
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create(context.Background(), testUser)

	assert.NoError(t, err)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_Create_NilProfileAttributes verifies handling of nil profile_attributes.
func TestUserRepository_Create_NilProfileAttributes(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	tenantID := uuid.New()
	testUser := &user.User{
		TenantID:          tenantID,
		Email:             "test@example.com",
		DisplayName:       "Test User",
		Status:            user.UserStatusInactive,
		UserType:          user.UserTypeHuman,
		ProfileAttributes: nil, // No profile attributes
	}

	mock.ExpectExec(`INSERT INTO users`).
		WithArgs(
			sqlmock.AnyArg(),
			tenantID,
			"test@example.com",
			"Test User",
			user.UserStatusInactive,
			user.UserTypeHuman,
			sqlmock.AnyArg(),
			sqlmock.AnyArg(), // profile_attributes - will be nil byte slice when ProfileAttributes is nil
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = repo.Create(context.Background(), testUser)

	assert.NoError(t, err)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// ============================================================================
// TASK-UC001-028: FindByID tests
// ============================================================================

// TestUserRepository_FindByID_Success verifies successful user retrieval by ID.
func TestUserRepository_FindByID_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	userID := uuid.New()
	tenantID := uuid.New()
	authMethod := "password"
	profileJSON := []byte(`{"department":"Engineering"}`)
	createdAt := time.Now().UTC()
	updatedAt := time.Now().UTC()

	rows := sqlmock.NewRows([]string{
		"user_id", "tenant_id", "email", "display_name", "status", "user_type",
		"auth_method", "profile_attributes", "created_at", "updated_at", "deactivated_at",
	}).AddRow(
		userID, tenantID, "test@example.com", "Test User", "active", "human",
		authMethod, profileJSON, createdAt, updatedAt, nil,
	)

	mock.ExpectQuery(`SELECT`).
		WithArgs(userID, tenantID).
		WillReturnRows(rows)

	result, err := repo.FindByID(context.Background(), userID, tenantID)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, userID, result.UserID)
	assert.Equal(t, tenantID, result.TenantID)
	assert.Equal(t, "test@example.com", result.Email)
	assert.Equal(t, "Test User", result.DisplayName)
	assert.Equal(t, user.UserStatusActive, result.Status)
	assert.Equal(t, user.UserTypeHuman, result.UserType)
	assert.NotNil(t, result.AuthMethod)
	assert.Equal(t, user.AuthMethodPassword, *result.AuthMethod)
	assert.NotNil(t, result.ProfileAttributes)
	assert.Equal(t, "Engineering", result.ProfileAttributes["department"])
	assert.Nil(t, result.DeactivatedAt)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_FindByID_NotFound verifies ErrNotFound when user doesn't exist.
func TestUserRepository_FindByID_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	userID := uuid.New()
	tenantID := uuid.New()

	mock.ExpectQuery(`SELECT`).
		WithArgs(userID, tenantID).
		WillReturnError(sql.ErrNoRows)

	result, err := repo.FindByID(context.Background(), userID, tenantID)

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrNotFound)
	assert.Nil(t, result)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_FindByID_WithDeactivatedAt verifies handling of deactivated users.
func TestUserRepository_FindByID_WithDeactivatedAt(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	userID := uuid.New()
	tenantID := uuid.New()
	createdAt := time.Now().UTC()
	updatedAt := time.Now().UTC()
	deactivatedAt := time.Now().UTC()

	rows := sqlmock.NewRows([]string{
		"user_id", "tenant_id", "email", "display_name", "status", "user_type",
		"auth_method", "profile_attributes", "created_at", "updated_at", "deactivated_at",
	}).AddRow(
		userID, tenantID, "deactivated@example.com", "Deactivated User",
		"suspended", "human", nil, nil, createdAt, updatedAt, deactivatedAt,
	)

	mock.ExpectQuery(`SELECT`).
		WithArgs(userID, tenantID).
		WillReturnRows(rows)

	result, err := repo.FindByID(context.Background(), userID, tenantID)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, user.UserStatusSuspended, result.Status)
	assert.NotNil(t, result.DeactivatedAt)
	assert.Equal(t, deactivatedAt.Unix(), result.DeactivatedAt.Unix())

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_FindByID_NilAuthMethod verifies handling of NULL auth_method.
func TestUserRepository_FindByID_NilAuthMethod(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	userID := uuid.New()
	tenantID := uuid.New()
	createdAt := time.Now().UTC()
	updatedAt := time.Now().UTC()

	rows := sqlmock.NewRows([]string{
		"user_id", "tenant_id", "email", "display_name", "status", "user_type",
		"auth_method", "profile_attributes", "created_at", "updated_at", "deactivated_at",
	}).AddRow(
		userID, tenantID, "test@example.com", "Test User",
		"inactive", "human", nil, nil, createdAt, updatedAt, nil,
	)

	mock.ExpectQuery(`SELECT`).
		WithArgs(userID, tenantID).
		WillReturnRows(rows)

	result, err := repo.FindByID(context.Background(), userID, tenantID)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Nil(t, result.AuthMethod, "AuthMethod should be nil when database value is NULL")
	assert.Nil(t, result.ProfileAttributes)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_FindByID_ServiceAccount verifies service account retrieval.
func TestUserRepository_FindByID_ServiceAccount(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	userID := uuid.New()
	tenantID := uuid.New()
	createdAt := time.Now().UTC()
	updatedAt := time.Now().UTC()

	rows := sqlmock.NewRows([]string{
		"user_id", "tenant_id", "email", "display_name", "status", "user_type",
		"auth_method", "profile_attributes", "created_at", "updated_at", "deactivated_at",
	}).AddRow(
		userID, tenantID, "service@example.com", "API Service",
		"active", "service_account", "api_key", nil, createdAt, updatedAt, nil,
	)

	mock.ExpectQuery(`SELECT`).
		WithArgs(userID, tenantID).
		WillReturnRows(rows)

	result, err := repo.FindByID(context.Background(), userID, tenantID)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, user.UserTypeServiceAccount, result.UserType)
	assert.NotNil(t, result.AuthMethod)
	assert.Equal(t, user.AuthMethodAPIKey, *result.AuthMethod)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_FindByID_DatabaseError verifies handling of database errors.
func TestUserRepository_FindByID_DatabaseError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	userID := uuid.New()
	tenantID := uuid.New()

	mock.ExpectQuery(`SELECT`).
		WithArgs(userID, tenantID).
		WillReturnError(sql.ErrConnDone)

	result, err := repo.FindByID(context.Background(), userID, tenantID)

	assert.Error(t, err)
	assert.NotErrorIs(t, err, ErrNotFound, "Should not return ErrNotFound for database error")
	assert.Nil(t, result)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// ============================================================================
// TASK-UC001-027: FindByEmail tests
// ============================================================================

// TestUserRepository_FindByEmail_Success verifies successful user retrieval by email.
func TestUserRepository_FindByEmail_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	userID := uuid.New()
	tenantID := uuid.New()
	email := "test@example.com"
	createdAt := time.Now().UTC()
	updatedAt := time.Now().UTC()

	rows := sqlmock.NewRows([]string{
		"user_id", "tenant_id", "email", "display_name", "status", "user_type",
		"auth_method", "profile_attributes", "created_at", "updated_at", "deactivated_at",
	}).AddRow(
		userID, tenantID, email, "Test User", "active", "human",
		"password", nil, createdAt, updatedAt, nil,
	)

	mock.ExpectQuery(`SELECT`).
		WithArgs(email, tenantID).
		WillReturnRows(rows)

	result, err := repo.FindByEmail(context.Background(), email, tenantID)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, userID, result.UserID)
	assert.Equal(t, email, result.Email)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_FindByEmail_CaseInsensitive verifies case-insensitive email search.
func TestUserRepository_FindByEmail_CaseInsensitive(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	userID := uuid.New()
	tenantID := uuid.New()
	storedEmail := "test@example.com"
	searchEmail := "Test@Example.COM" // Mixed case search
	createdAt := time.Now().UTC()
	updatedAt := time.Now().UTC()

	rows := sqlmock.NewRows([]string{
		"user_id", "tenant_id", "email", "display_name", "status", "user_type",
		"auth_method", "profile_attributes", "created_at", "updated_at", "deactivated_at",
	}).AddRow(
		userID, tenantID, storedEmail, "Test User", "active", "human",
		nil, nil, createdAt, updatedAt, nil,
	)

	// Expect lowercase email in query
	mock.ExpectQuery(`SELECT`).
		WithArgs("test@example.com", tenantID).
		WillReturnRows(rows)

	result, err := repo.FindByEmail(context.Background(), searchEmail, tenantID)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, storedEmail, result.Email, "Should find user regardless of email case")

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_FindByEmail_NotFound verifies ErrNotFound when email doesn't exist.
func TestUserRepository_FindByEmail_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	email := "nonexistent@example.com"
	tenantID := uuid.New()

	mock.ExpectQuery(`SELECT`).
		WithArgs(email, tenantID).
		WillReturnError(sql.ErrNoRows)

	result, err := repo.FindByEmail(context.Background(), email, tenantID)

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrNotFound)
	assert.Nil(t, result)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_FindByEmail_WithProfileAttributes verifies profile_attributes deserialization.
func TestUserRepository_FindByEmail_WithProfileAttributes(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	userID := uuid.New()
	tenantID := uuid.New()
	email := "test@example.com"
	profileJSON := []byte(`{"department":"Engineering","title":"Senior Engineer"}`)
	createdAt := time.Now().UTC()
	updatedAt := time.Now().UTC()

	rows := sqlmock.NewRows([]string{
		"user_id", "tenant_id", "email", "display_name", "status", "user_type",
		"auth_method", "profile_attributes", "created_at", "updated_at", "deactivated_at",
	}).AddRow(
		userID, tenantID, email, "Test User", "active", "human",
		"sso", profileJSON, createdAt, updatedAt, nil,
	)

	mock.ExpectQuery(`SELECT`).
		WithArgs(email, tenantID).
		WillReturnRows(rows)

	result, err := repo.FindByEmail(context.Background(), email, tenantID)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotNil(t, result.ProfileAttributes)
	assert.Equal(t, "Engineering", result.ProfileAttributes["department"])
	assert.Equal(t, "Senior Engineer", result.ProfileAttributes["title"])

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_FindByEmail_ServiceAccount verifies service account retrieval.
func TestUserRepository_FindByEmail_ServiceAccount(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	userID := uuid.New()
	tenantID := uuid.New()
	email := "api-service@example.com"
	createdAt := time.Now().UTC()
	updatedAt := time.Now().UTC()

	rows := sqlmock.NewRows([]string{
		"user_id", "tenant_id", "email", "display_name", "status", "user_type",
		"auth_method", "profile_attributes", "created_at", "updated_at", "deactivated_at",
	}).AddRow(
		userID, tenantID, email, "API Service Account", "active", "service_account",
		"api_key", nil, createdAt, updatedAt, nil,
	)

	mock.ExpectQuery(`SELECT`).
		WithArgs(email, tenantID).
		WillReturnRows(rows)

	result, err := repo.FindByEmail(context.Background(), email, tenantID)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, user.UserTypeServiceAccount, result.UserType)
	assert.NotNil(t, result.AuthMethod)
	assert.Equal(t, user.AuthMethodAPIKey, *result.AuthMethod)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_FindByEmail_TenantIsolation verifies tenant isolation.
func TestUserRepository_FindByEmail_TenantIsolation(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	email := "shared@example.com"
	tenant2 := uuid.New()

	// Searching for email in tenant2 should not return user from tenant1
	mock.ExpectQuery(`SELECT`).
		WithArgs(email, tenant2).
		WillReturnError(sql.ErrNoRows)

	result, err := repo.FindByEmail(context.Background(), email, tenant2)

	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrNotFound, "Should not find user from different tenant")
	assert.Nil(t, result)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}

// TestUserRepository_FindByEmail_DatabaseError verifies handling of database errors.
func TestUserRepository_FindByEmail_DatabaseError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	repo := NewPostgresUserRepository(db)

	email := "test@example.com"
	tenantID := uuid.New()

	mock.ExpectQuery(`SELECT`).
		WithArgs(email, tenantID).
		WillReturnError(sql.ErrConnDone)

	result, err := repo.FindByEmail(context.Background(), email, tenantID)

	assert.Error(t, err)
	assert.NotErrorIs(t, err, ErrNotFound, "Should not return ErrNotFound for database error")
	assert.Nil(t, result)

	err = mock.ExpectationsWereMet()
	assert.NoError(t, err)
}
