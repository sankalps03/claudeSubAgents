package auth

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	domainAuth "github.com/oneops/ticket-service/internal/domain/auth"
	"github.com/oneops/ticket-service/internal/repository"
	"github.com/oneops/ticket-service/pkg/crypto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockMagicLinkRepository is a mock implementation for testing
type MockMagicLinkRepository struct {
	CreateFunc      func(ctx context.Context, link *domainAuth.MagicLink) error
	FindByTokenFunc func(ctx context.Context, tokenHash string, tenantID uuid.UUID) (*domainAuth.MagicLink, error)
	MarkUsedFunc    func(ctx context.Context, linkID uuid.UUID) error
}

func (m *MockMagicLinkRepository) Create(ctx context.Context, link *domainAuth.MagicLink) error {
	if m.CreateFunc != nil {
		return m.CreateFunc(ctx, link)
	}
	return nil
}

func (m *MockMagicLinkRepository) FindByToken(ctx context.Context, tokenHash string, tenantID uuid.UUID) (*domainAuth.MagicLink, error) {
	if m.FindByTokenFunc != nil {
		return m.FindByTokenFunc(ctx, tokenHash, tenantID)
	}
	return nil, nil
}

func (m *MockMagicLinkRepository) FindByID(ctx context.Context, linkID uuid.UUID, tenantID uuid.UUID) (*domainAuth.MagicLink, error) {
	return nil, repository.ErrMagicLinkNotFound
}

func (m *MockMagicLinkRepository) MarkUsed(ctx context.Context, linkID uuid.UUID) error {
	if m.MarkUsedFunc != nil {
		return m.MarkUsedFunc(ctx, linkID)
	}
	return nil
}

func (m *MockMagicLinkRepository) DeleteExpired(ctx context.Context) (int64, error) {
	return 0, nil
}

// createTestCryptoService creates a CryptoService for testing
func createTestCryptoService(t *testing.T) *crypto.CryptoService {
	// Use a test master key (32 bytes)
	masterKey := []byte("test-master-key-32-bytes-long!!!")
	cryptoService, err := crypto.NewCryptoService(masterKey)
	require.NoError(t, err)
	return cryptoService
}

// UC002-016: Unit Test Stubs for MagicLinkProvider.GenerateToken
// NOTE: These tests will FAIL until the actual implementation is complete (TDD - RED phase)

func TestMagicLinkProvider_GenerateToken_Success(t *testing.T) {
	mockRepo := &MockMagicLinkRepository{
		CreateFunc: func(ctx context.Context, link *domainAuth.MagicLink) error {
			return nil
		},
	}

	cryptoService := createTestCryptoService(t)
	provider := NewMagicLinkProvider(mockRepo, cryptoService, 15*time.Minute)

	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	token, linkID, expiresAt, err := provider.GenerateToken(ctx, tenantID, userID, "user@example.com", "127.0.0.1", "Chrome")

	require.NoError(t, err)
	assert.NotEmpty(t, token, "Token should be returned")
	assert.NotEqual(t, uuid.Nil, linkID, "Link ID should be set")
	assert.WithinDuration(t, time.Now().Add(15*time.Minute), expiresAt, 1*time.Minute)
}

func TestMagicLinkProvider_GenerateToken_InvalidUserID(t *testing.T) {
	mockRepo := &MockMagicLinkRepository{}
	cryptoService := createTestCryptoService(t)

	provider := NewMagicLinkProvider(mockRepo, cryptoService, 15*time.Minute)

	ctx := context.Background()
	tenantID := uuid.New()

	_, _, _, err := provider.GenerateToken(ctx, tenantID, uuid.Nil, "user@example.com", "127.0.0.1", "Chrome")

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidUserID, err)
}

func TestMagicLinkProvider_GenerateToken_DatabaseError(t *testing.T) {
	mockRepo := &MockMagicLinkRepository{
		CreateFunc: func(ctx context.Context, link *domainAuth.MagicLink) error {
			return assert.AnError
		},
	}

	cryptoService := createTestCryptoService(t)
	provider := NewMagicLinkProvider(mockRepo, cryptoService, 15*time.Minute)

	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	_, _, _, err := provider.GenerateToken(ctx, tenantID, userID, "user@example.com", "127.0.0.1", "Chrome")

	assert.Error(t, err)
}

func TestMagicLinkProvider_GenerateToken_TokenLength(t *testing.T) {
	mockRepo := &MockMagicLinkRepository{
		CreateFunc: func(ctx context.Context, link *domainAuth.MagicLink) error {
			return nil
		},
	}

	cryptoService := createTestCryptoService(t)
	provider := NewMagicLinkProvider(mockRepo, cryptoService, 15*time.Minute)

	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	token, _, _, err := provider.GenerateToken(ctx, tenantID, userID, "user@example.com", "127.0.0.1", "Chrome")

	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(token), 32, "Token should be at least 32 characters")
}

// UC002-017: Unit Test Stubs for MagicLinkProvider.ValidateToken
// NOTE: These tests will FAIL until the actual implementation is complete (TDD - RED phase)

func TestMagicLinkProvider_ValidateToken_Success(t *testing.T) {
	mockRepo := &MockMagicLinkRepository{
		FindByTokenFunc: func(ctx context.Context, tokenHash string, tenantID uuid.UUID) (*domainAuth.MagicLink, error) {
			return &domainAuth.MagicLink{
				LinkID:    uuid.New(),
				UserID:    uuid.New(),
				TenantID:  tenantID,
				TokenHash: tokenHash,
				ExpiresAt: time.Now().Add(10 * time.Minute), // Not expired
				UsedAt:    nil,                              // Not used
				CreatedAt: time.Now().Add(-5 * time.Minute),
			}, nil
		},
		MarkUsedFunc: func(ctx context.Context, linkID uuid.UUID) error {
			return nil
		},
	}

	cryptoService := createTestCryptoService(t)
	provider := NewMagicLinkProvider(mockRepo, cryptoService, 15*time.Minute)

	ctx := context.Background()
	tenantID := uuid.New()

	link, err := provider.ValidateToken(ctx, tenantID, "test-token-plaintext")

	require.NoError(t, err)
	assert.NotNil(t, link)
	assert.NotEqual(t, uuid.Nil, link.LinkID)
	assert.NotEqual(t, uuid.Nil, link.UserID)
	assert.NotNil(t, link.UsedAt, "Link should be marked as used")
}

func TestMagicLinkProvider_ValidateToken_InvalidToken(t *testing.T) {
	mockRepo := &MockMagicLinkRepository{
		FindByTokenFunc: func(ctx context.Context, tokenHash string, tenantID uuid.UUID) (*domainAuth.MagicLink, error) {
			return nil, repository.ErrMagicLinkNotFound
		},
	}

	cryptoService := createTestCryptoService(t)
	provider := NewMagicLinkProvider(mockRepo, cryptoService, 15*time.Minute)

	ctx := context.Background()
	tenantID := uuid.New()

	_, err := provider.ValidateToken(ctx, tenantID, "invalid-token")

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidToken, err)
}

func TestMagicLinkProvider_ValidateToken_ExpiredToken(t *testing.T) {
	mockRepo := &MockMagicLinkRepository{
		FindByTokenFunc: func(ctx context.Context, tokenHash string, tenantID uuid.UUID) (*domainAuth.MagicLink, error) {
			return &domainAuth.MagicLink{
				LinkID:    uuid.New(),
				UserID:    uuid.New(),
				TenantID:  tenantID,
				TokenHash: tokenHash,
				ExpiresAt: time.Now().Add(-5 * time.Minute), // Expired 5 minutes ago
				UsedAt:    nil,
				CreatedAt: time.Now().Add(-5 * time.Minute),
			}, nil
		},
	}

	cryptoService := createTestCryptoService(t)
	provider := NewMagicLinkProvider(mockRepo, cryptoService, 15*time.Minute)

	ctx := context.Background()
	tenantID := uuid.New()

	_, err := provider.ValidateToken(ctx, tenantID, "expired-token")

	assert.Error(t, err)
	assert.Equal(t, ErrTokenExpired, err)
}

func TestMagicLinkProvider_ValidateToken_AlreadyUsed(t *testing.T) {
	usedTime := time.Now().Add(-2 * time.Minute)

	mockRepo := &MockMagicLinkRepository{
		FindByTokenFunc: func(ctx context.Context, tokenHash string, tenantID uuid.UUID) (*domainAuth.MagicLink, error) {
			return &domainAuth.MagicLink{
				LinkID:    uuid.New(),
				UserID:    uuid.New(),
				TenantID:  tenantID,
				TokenHash: tokenHash,
				ExpiresAt: time.Now().Add(10 * time.Minute),
				UsedAt:    &usedTime, // Already used
				CreatedAt: time.Now().Add(-5 * time.Minute),
			}, nil
		},
	}

	cryptoService := createTestCryptoService(t)
	provider := NewMagicLinkProvider(mockRepo, cryptoService, 15*time.Minute)

	ctx := context.Background()
	tenantID := uuid.New()

	_, err := provider.ValidateToken(ctx, tenantID, "used-token")

	assert.Error(t, err)
	assert.Equal(t, ErrTokenAlreadyUsed, err)
}

func TestMagicLinkProvider_ValidateToken_WrongTenant(t *testing.T) {
	mockRepo := &MockMagicLinkRepository{
		FindByTokenFunc: func(ctx context.Context, tokenHash string, tenantID uuid.UUID) (*domainAuth.MagicLink, error) {
			// Return not found for wrong tenant (simulating tenant isolation)
			return nil, repository.ErrMagicLinkNotFound
		},
	}

	cryptoService := createTestCryptoService(t)
	provider := NewMagicLinkProvider(mockRepo, cryptoService, 15*time.Minute)

	ctx := context.Background()
	wrongTenantID := uuid.New()

	_, err := provider.ValidateToken(ctx, wrongTenantID, "token-from-different-tenant")

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidToken, err)
}
