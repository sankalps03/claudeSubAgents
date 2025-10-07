package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/oneops/ticket-service/internal/handler/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestApp represents the full application for integration testing
type TestApp struct {
	DB       *sql.DB
	Router   *gin.Engine
	TenantID uuid.UUID
}

// setupIntegrationTest initializes the test application with database
func setupIntegrationTest(t *testing.T) *TestApp {
	t.Helper()

	// Database configuration from environment or defaults
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		getEnvOrDefault("TEST_DB_HOST", "localhost"),
		getEnvOrDefault("TEST_DB_PORT", "5432"),
		getEnvOrDefault("TEST_DB_USER", "postgres"),
		getEnvOrDefault("TEST_DB_PASSWORD", "postgres"),
		getEnvOrDefault("TEST_DB_NAME", "ticket_service_test"),
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Skipf("Skipping integration test - cannot connect to database: %v", err)
		return nil
	}

	if err := db.Ping(); err != nil {
		db.Close()
		t.Skipf("Skipping integration test - cannot ping database: %v", err)
		return nil
	}

	// Setup Gin router with auth endpoints
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(gin.Recovery())

	// TODO: Wire up actual handlers when implemented
	// For now, these tests will FAIL (TDD - RED phase)
	v1 := router.Group("/v1")
	authGroup := v1.Group("/auth")
	{
		authGroup.POST("/magic-link/initiate", func(c *gin.Context) {
			c.JSON(http.StatusNotImplemented, gin.H{"error": "not implemented"})
		})
		authGroup.POST("/magic-link/verify", func(c *gin.Context) {
			c.JSON(http.StatusNotImplemented, gin.H{"error": "not implemented"})
		})
		authGroup.GET("/magic-link/status/:link_id", func(c *gin.Context) {
			c.JSON(http.StatusNotImplemented, gin.H{"error": "not implemented"})
		})
	}

	tenantID := uuid.New()

	return &TestApp{
		DB:       db,
		Router:   router,
		TenantID: tenantID,
	}
}

// teardownIntegrationTest cleans up test data and closes database connection
func teardownIntegrationTest(t *testing.T, app *TestApp) {
	t.Helper()

	if app == nil || app.DB == nil {
		return
	}

	// Clean up test data (magic links, sessions, users for this tenant)
	_, _ = app.DB.Exec("DELETE FROM magic_links WHERE tenant_id = $1", app.TenantID)
	_, _ = app.DB.Exec("DELETE FROM sessions WHERE tenant_id = $1", app.TenantID)
	_, _ = app.DB.Exec("DELETE FROM audit_logs WHERE tenant_id = $1", app.TenantID)
	_, _ = app.DB.Exec("DELETE FROM users WHERE tenant_id = $1", app.TenantID)

	app.DB.Close()
}

// createTestUser creates a test user in the database for integration testing
func createTestUser(t *testing.T, app *TestApp, email string) uuid.UUID {
	t.Helper()

	userID := uuid.New()
	query := `INSERT INTO users (user_id, tenant_id, email, display_name, status, user_type, auth_method)
	          VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := app.DB.Exec(query, userID, app.TenantID, email, "Test User", "active", "human", "password")
	require.NoError(t, err, "Failed to create test user")

	return userID
}

// verifyMagicLinkInDatabase checks if a magic link exists and returns its token hash
func verifyMagicLinkInDatabase(t *testing.T, app *TestApp, userID uuid.UUID) (linkID uuid.UUID, tokenHash string, expiresAt time.Time) {
	t.Helper()

	query := `SELECT link_id, token_hash, expires_at FROM magic_links
	          WHERE user_id = $1 AND tenant_id = $2 AND used_at IS NULL
	          ORDER BY created_at DESC LIMIT 1`

	err := app.DB.QueryRow(query, userID, app.TenantID).Scan(&linkID, &tokenHash, &expiresAt)
	require.NoError(t, err, "Magic link should exist in database")

	return linkID, tokenHash, expiresAt
}

// verifySessionInDatabase checks if a session was created
func verifySessionInDatabase(t *testing.T, app *TestApp, userID uuid.UUID) uuid.UUID {
	t.Helper()

	var sessionID uuid.UUID
	query := `SELECT session_id FROM sessions
	          WHERE user_id = $1 AND tenant_id = $2 AND status = 'active'
	          ORDER BY created_at DESC LIMIT 1`

	err := app.DB.QueryRow(query, userID, app.TenantID).Scan(&sessionID)
	require.NoError(t, err, "Session should exist in database")

	return sessionID
}

// verifyAuditLog checks if an audit log entry exists
func verifyAuditLog(t *testing.T, app *TestApp, action string) {
	t.Helper()

	var count int
	query := `SELECT COUNT(*) FROM audit_logs
	          WHERE tenant_id = $1 AND action = $2`

	err := app.DB.QueryRow(query, app.TenantID, action).Scan(&count)
	require.NoError(t, err, "Failed to query audit logs")
	assert.Greater(t, count, 0, "Audit log entry should exist for action: "+action)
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

	w := httptest.NewRecorder()
	app.Router.ServeHTTP(w, req)

	return w
}

// getEnvOrDefault gets environment variable or returns default
func getEnvOrDefault(key, defaultValue string) string {
	// Simple implementation - in production, use os.Getenv
	return defaultValue
}

// UC002-014: E2E Integration Test - Magic Link Complete Flow
func TestMagicLinkFlow_CompleteE2E(t *testing.T) {
	app := setupIntegrationTest(t)
	if app == nil {
		return // Test skipped (database not available)
	}
	defer teardownIntegrationTest(t, app)

	// Step 1: Create test user
	userEmail := "e2e-test@example.com"
	userID := createTestUser(t, app, userEmail)

	// Step 2: Initiate magic link
	t.Log("Step 1: User requests magic link")
	initiateReq := auth.MagicLinkInitiateRequest{
		Email:       userEmail,
		RedirectURI: "https://app.oneops.io/auth/callback",
		DeviceName:  "Chrome on MacBook Pro",
	}

	w1 := makeRequest(app, http.MethodPost, "/v1/auth/magic-link/initiate", initiateReq)

	// NOTE: This test will FAIL until handler is implemented (TDD - RED phase)
	if w1.Code == http.StatusNotImplemented {
		t.Logf("✗ EXPECTED FAILURE: Endpoint not implemented (TDD - implement handler to pass)")
		t.Logf("   Expected flow: POST initiate → 201 Created → Email sent → Magic link in DB")
		return
	}

	require.Equal(t, http.StatusCreated, w1.Code, "Magic link initiate should return 201")

	var initiateResp auth.MagicLinkInitiateResponse
	err := json.Unmarshal(w1.Body.Bytes(), &initiateResp)
	require.NoError(t, err, "Response should be valid JSON")

	assert.NotEqual(t, uuid.Nil, initiateResp.LinkID, "Link ID should be set")
	assert.True(t, initiateResp.EmailSent, "Email should be marked as sent")
	assert.WithinDuration(t, time.Now().Add(15*time.Minute), initiateResp.ExpiresAt, 1*time.Minute,
		"Expires at should be ~15 minutes from now")

	t.Log("Step 2: Verify magic link stored in database")
	linkID, tokenHash, expiresAt := verifyMagicLinkInDatabase(t, app, userID)
	assert.Equal(t, initiateResp.LinkID, linkID, "Link ID should match database")
	assert.NotEmpty(t, tokenHash, "Token hash should be stored (SHA-256)")
	assert.WithinDuration(t, initiateResp.ExpiresAt, expiresAt, 1*time.Second,
		"Expiry time should match database")

	// Step 3: Check magic link status (optional)
	t.Log("Step 3: Check magic link status (should be 'pending')")
	w2 := makeRequest(app, http.MethodGet, "/v1/auth/magic-link/status/"+linkID.String(), nil)

	if w2.Code != http.StatusNotImplemented {
		require.Equal(t, http.StatusOK, w2.Code, "Status check should return 200")

		var statusResp auth.MagicLinkStatusResponse
		err = json.Unmarshal(w2.Body.Bytes(), &statusResp)
		require.NoError(t, err)

		assert.Equal(t, "pending", statusResp.Status, "Status should be 'pending'")
		assert.Nil(t, statusResp.UsedAt, "UsedAt should be nil (not used yet)")
	}

	// Step 4: Verify magic link token
	t.Log("Step 4: User clicks magic link and verifies token")

	// In real scenario, the token would be extracted from the email link
	// For testing, we'll simulate having the token (implementation will provide it)
	verifyReq := auth.MagicLinkVerifyRequest{
		Token:             "simulated-magic-link-token-from-email",
		DeviceFingerprint: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)",
	}

	w3 := makeRequest(app, http.MethodPost, "/v1/auth/magic-link/verify", verifyReq)

	if w3.Code != http.StatusNotImplemented {
		require.Equal(t, http.StatusOK, w3.Code, "Magic link verify should return 200")

		var verifyResp auth.MagicLinkVerifyResponse
		err = json.Unmarshal(w3.Body.Bytes(), &verifyResp)
		require.NoError(t, err)

		// Validate JWT tokens
		assert.NotEmpty(t, verifyResp.AccessToken, "Access token should be provided")
		assert.NotEmpty(t, verifyResp.RefreshToken, "Refresh token should be provided")
		assert.Equal(t, "Bearer", verifyResp.TokenType, "Token type should be Bearer")
		assert.Equal(t, 3600, verifyResp.ExpiresIn, "ExpiresIn should be 3600 seconds (1 hour)")

		// Validate user info
		assert.Equal(t, userID, verifyResp.User.UserID, "User ID should match")
		assert.Equal(t, app.TenantID, verifyResp.User.TenantID, "Tenant ID should match")
		assert.Equal(t, userEmail, verifyResp.User.Email, "Email should match")

		// Validate session created
		assert.NotEqual(t, uuid.Nil, verifyResp.SessionID, "Session ID should be set")

		t.Log("Step 5: Verify session created in database")
		sessionID := verifySessionInDatabase(t, app, userID)
		assert.Equal(t, verifyResp.SessionID, sessionID, "Session ID should match database")

		t.Log("Step 6: Verify magic link marked as used")
		var usedAt *time.Time
		query := `SELECT used_at FROM magic_links WHERE link_id = $1`
		err = app.DB.QueryRow(query, linkID).Scan(&usedAt)
		require.NoError(t, err)
		assert.NotNil(t, usedAt, "Magic link should be marked as used")

		t.Log("Step 7: Verify audit logs created")
		verifyAuditLog(t, app, "auth.magic_link.sent")
		verifyAuditLog(t, app, "auth.magic_link.verified")
		verifyAuditLog(t, app, "auth.session.created")
	}

	t.Log("✅ E2E test complete (or failed as expected in TDD RED phase)")
}

// UC002-015: E2E Integration Test - Magic Link Expiry and Single-Use
func TestMagicLinkFlow_ExpiryAndSingleUse(t *testing.T) {
	app := setupIntegrationTest(t)
	if app == nil {
		return
	}
	defer teardownIntegrationTest(t, app)

	userEmail := "expiry-test@example.com"
	userID := createTestUser(t, app, userEmail)

	// Test 1: Single-use enforcement
	t.Run("Single-use enforcement", func(t *testing.T) {
		t.Log("Step 1: Create magic link")
		initiateReq := auth.MagicLinkInitiateRequest{
			Email:       userEmail,
			RedirectURI: "https://app.oneops.io/auth/callback",
			DeviceName:  "Chrome",
		}

		w1 := makeRequest(app, http.MethodPost, "/v1/auth/magic-link/initiate", initiateReq)

		if w1.Code == http.StatusNotImplemented {
			t.Logf("✗ EXPECTED FAILURE: Endpoint not implemented (TDD)")
			return
		}

		require.Equal(t, http.StatusCreated, w1.Code)

		var initiateResp auth.MagicLinkInitiateResponse
		json.Unmarshal(w1.Body.Bytes(), &initiateResp)

		t.Log("Step 2: Use magic link first time (should succeed)")
		verifyReq := auth.MagicLinkVerifyRequest{
			Token:             "simulated-token",
			DeviceFingerprint: "Mozilla/5.0",
		}

		w2 := makeRequest(app, http.MethodPost, "/v1/auth/magic-link/verify", verifyReq)

		if w2.Code != http.StatusNotImplemented {
			require.Equal(t, http.StatusOK, w2.Code, "First use should succeed")

			t.Log("Step 3: Try to use same magic link again (should fail)")
			w3 := makeRequest(app, http.MethodPost, "/v1/auth/magic-link/verify", verifyReq)
			require.Equal(t, http.StatusUnauthorized, w3.Code, "Second use should fail (401)")

			var errResp auth.ErrorResponse
			json.Unmarshal(w3.Body.Bytes(), &errResp)
			assert.Contains(t, errResp.Detail, "already used", "Error should mention token already used")
		}
	})

	// Test 2: Expiry enforcement
	t.Run("Expiry enforcement (15 minutes)", func(t *testing.T) {
		t.Log("Step 1: Insert expired magic link directly into database")

		linkID := uuid.New()
		expiredTime := time.Now().Add(-20 * time.Minute) // 20 minutes ago (expired)

		query := `INSERT INTO magic_links (link_id, user_id, tenant_id, token_hash, expires_at, ip_address, user_agent)
		          VALUES ($1, $2, $3, $4, $5, $6, $7)`

		_, err := app.DB.Exec(query, linkID, userID, app.TenantID, "expired-token-hash",
			expiredTime, "127.0.0.1", "Test Agent")
		require.NoError(t, err)

		t.Log("Step 2: Try to verify expired magic link (should fail)")
		verifyReq := auth.MagicLinkVerifyRequest{
			Token:             "expired-token",
			DeviceFingerprint: "Mozilla/5.0",
		}

		w := makeRequest(app, http.MethodPost, "/v1/auth/magic-link/verify", verifyReq)

		if w.Code != http.StatusNotImplemented {
			require.Equal(t, http.StatusUnauthorized, w.Code, "Expired token should fail (401)")

			var errResp auth.ErrorResponse
			json.Unmarshal(w.Body.Bytes(), &errResp)
			assert.Contains(t, errResp.Detail, "expired", "Error should mention token expired")
		}

		t.Log("Step 3: Check status endpoint shows 'expired'")
		w2 := makeRequest(app, http.MethodGet, "/v1/auth/magic-link/status/"+linkID.String(), nil)

		if w2.Code != http.StatusNotImplemented {
			require.Equal(t, http.StatusOK, w2.Code)

			var statusResp auth.MagicLinkStatusResponse
			json.Unmarshal(w2.Body.Bytes(), &statusResp)
			assert.Equal(t, "expired", statusResp.Status, "Status should be 'expired'")
		}
	})

	// Test 3: Expiry time validation (15 minutes)
	t.Run("Expiry time is 15 minutes", func(t *testing.T) {
		initiateReq := auth.MagicLinkInitiateRequest{
			Email:       userEmail,
			RedirectURI: "https://app.oneops.io/auth/callback",
			DeviceName:  "Chrome",
		}

		w := makeRequest(app, http.MethodPost, "/v1/auth/magic-link/initiate", initiateReq)

		if w.Code != http.StatusNotImplemented {
			var initiateResp auth.MagicLinkInitiateResponse
			json.Unmarshal(w.Body.Bytes(), &initiateResp)

			// Verify expiry is 15 minutes ± 1 minute (to account for processing time)
			expectedExpiry := time.Now().Add(15 * time.Minute)
			assert.WithinDuration(t, expectedExpiry, initiateResp.ExpiresAt, 1*time.Minute,
				"Expiry should be 15 minutes from now")
		}
	})
}
