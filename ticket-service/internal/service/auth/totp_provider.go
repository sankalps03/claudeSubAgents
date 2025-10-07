package auth

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"image/png"
	"time"

	"github.com/google/uuid"
	"github.com/oneops/ticket-service/internal/domain/auth"
	"github.com/oneops/ticket-service/internal/repository"
	"github.com/oneops/ticket-service/pkg/crypto"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

var (
	// ErrInvalidTOTPCode is returned when the TOTP code is invalid
	ErrInvalidTOTPCode = errors.New("invalid TOTP code")
	// ErrTOTPNotVerified is returned when TOTP is not yet verified
	ErrTOTPNotVerified = errors.New("TOTP not verified")
	// ErrTOTPAlreadyEnabled is returned when user already has TOTP
	ErrTOTPAlreadyEnabled = errors.New("TOTP already enabled")
	// ErrInvalidBackupCode is returned when backup code is invalid
	ErrInvalidBackupCode = errors.New("invalid backup code")
)

// TOTPProvider handles TOTP generation and validation
type TOTPProvider struct {
	repo          repository.TOTPRepository
	cryptoService *crypto.CryptoService
	issuer        string
	backupCodes   int
}

// NewTOTPProvider creates a new TOTP provider
func NewTOTPProvider(
	repo repository.TOTPRepository,
	cryptoService *crypto.CryptoService,
	issuer string,
) *TOTPProvider {
	return &TOTPProvider{
		repo:          repo,
		cryptoService: cryptoService,
		issuer:        issuer,
		backupCodes:   8, // Generate 8 backup codes by default
	}
}

// GenerateSecret generates a new TOTP secret for a user
// Returns: TOTP entity, QR code (base64 PNG), backup codes, error
func (p *TOTPProvider) GenerateSecret(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	accountName string,
) (*auth.TOTP, string, []string, error) {
	// Check if user already has TOTP enabled
	existing, err := p.repo.FindByUserID(ctx, userID, tenantID)
	if err == nil && existing != nil && existing.IsVerified {
		return nil, "", nil, ErrTOTPAlreadyEnabled
	}

	// Generate TOTP secret key (RFC 6238)
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      p.issuer,
		AccountName: accountName,
		Period:      30, // 30-second time step
		SecretSize:  32, // 32-byte secret (256 bits)
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1, // Google Authenticator compatible
	})
	if err != nil {
		return nil, "", nil, fmt.Errorf("failed to generate TOTP secret: %w", err)
	}

	// Generate backup codes
	backupCodes, err := p.generateBackupCodes(p.backupCodes)
	if err != nil {
		return nil, "", nil, fmt.Errorf("failed to generate backup codes: %w", err)
	}

	// Encrypt secret key for storage
	encryptedSecret, err := p.cryptoService.Encrypt([]byte(key.Secret()))
	if err != nil {
		return nil, "", nil, fmt.Errorf("failed to encrypt TOTP secret: %w", err)
	}

	// Encrypt backup codes for storage
	encryptedBackupCodes := make([]string, len(backupCodes))
	for i, code := range backupCodes {
		encrypted, err := p.cryptoService.Encrypt([]byte(code))
		if err != nil {
			return nil, "", nil, fmt.Errorf("failed to encrypt backup code: %w", err)
		}
		encryptedBackupCodes[i] = encrypted
	}

	// Create TOTP entity
	now := time.Now()
	totpEntity := &auth.TOTP{
		TOTPID:      uuid.New(),
		UserID:      userID,
		TenantID:    tenantID,
		SecretKey:   encryptedSecret,
		BackupCodes: encryptedBackupCodes,
		IsVerified:  false, // Not verified until user enters valid code
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// Store in database
	if existing != nil {
		// Update existing (unverified) TOTP
		totpEntity.TOTPID = existing.TOTPID
		err = p.repo.Update(ctx, totpEntity)
	} else {
		// Create new TOTP
		err = p.repo.Create(ctx, totpEntity)
	}

	if err != nil {
		return nil, "", nil, fmt.Errorf("failed to store TOTP: %w", err)
	}

	// Generate QR code image
	qrCode, err := p.generateQRCode(key)
	if err != nil {
		return nil, "", nil, fmt.Errorf("failed to generate QR code: %w", err)
	}

	return totpEntity, qrCode, backupCodes, nil
}

// ValidateCode validates a TOTP code or backup code
func (p *TOTPProvider) ValidateCode(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	code string,
) (*auth.TOTP, error) {
	// Fetch TOTP credential
	totpEntity, err := p.repo.FindByUserID(ctx, userID, tenantID)
	if err != nil {
		if errors.Is(err, repository.ErrTOTPNotFound) {
			return nil, ErrInvalidTOTPCode
		}
		return nil, err
	}

	// Decrypt secret key
	secretBytes, err := p.cryptoService.Decrypt(totpEntity.SecretKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt TOTP secret: %w", err)
	}
	secret := string(secretBytes)

	// Try validating as TOTP code first
	valid := totp.Validate(code, secret)
	if valid {
		// Mark as used
		if err := p.repo.MarkUsed(ctx, totpEntity.TOTPID); err != nil {
			return nil, err
		}

		// Mark as verified if not already
		if !totpEntity.IsVerified {
			totpEntity.Verify()
			if err := p.repo.Update(ctx, totpEntity); err != nil {
				return nil, err
			}
		}

		totpEntity.MarkUsed()
		return totpEntity, nil
	}

	// Try validating as backup code
	for i, encryptedBackupCode := range totpEntity.BackupCodes {
		backupCodeBytes, err := p.cryptoService.Decrypt(encryptedBackupCode)
		if err != nil {
			continue // Skip invalid backup codes
		}

		if string(backupCodeBytes) == code {
			// Remove used backup code
			totpEntity.BackupCodes = append(totpEntity.BackupCodes[:i], totpEntity.BackupCodes[i+1:]...)

			// Update in database
			totpEntity.MarkUsed()
			if err := p.repo.Update(ctx, totpEntity); err != nil {
				return nil, err
			}

			return totpEntity, nil
		}
	}

	return nil, ErrInvalidTOTPCode
}

// DisableTOTP disables TOTP for a user
func (p *TOTPProvider) DisableTOTP(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
) error {
	// Fetch TOTP credential
	totpEntity, err := p.repo.FindByUserID(ctx, userID, tenantID)
	if err != nil {
		return err
	}

	// Delete TOTP credential
	return p.repo.Delete(ctx, totpEntity.TOTPID, tenantID)
}

// generateBackupCodes generates cryptographically secure backup codes
func (p *TOTPProvider) generateBackupCodes(count int) ([]string, error) {
	codes := make([]string, count)

	for i := 0; i < count; i++ {
		// Generate 8 random bytes (64 bits of entropy)
		bytes := make([]byte, 8)
		if _, err := rand.Read(bytes); err != nil {
			return nil, err
		}

		// Encode as base64 and format as XXXX-XXXX
		encoded := base64.RawStdEncoding.EncodeToString(bytes)
		// Take first 8 characters and format
		if len(encoded) >= 8 {
			codes[i] = fmt.Sprintf("%s-%s", encoded[:4], encoded[4:8])
		}
	}

	return codes, nil
}

// generateQRCode generates a QR code image for the TOTP secret
// Returns base64-encoded PNG image
func (p *TOTPProvider) generateQRCode(key *otp.Key) (string, error) {
	// Generate QR code image (200x200 pixels)
	img, err := key.Image(200, 200)
	if err != nil {
		return "", err
	}

	// Encode as PNG
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return "", err
	}

	// Base64 encode for easy transmission
	encoded := base64.StdEncoding.EncodeToString(buf.Bytes())

	return encoded, nil
}
