package email

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"
)

var (
	// ErrInvalidEmail is returned when the email address is invalid
	ErrInvalidEmail = errors.New("invalid email address")
	// ErrMissingMagicLink is returned when the magic link URL is missing
	ErrMissingMagicLink = errors.New("missing magic link URL")
	// ErrContextCancelled is returned when the context is cancelled
	ErrContextCancelled = errors.New("context cancelled")
	// ErrSMTPFailed is returned when all SMTP retry attempts fail
	ErrSMTPFailed = errors.New("SMTP failed after retries")
)

// emailRegex is a simple regex for email validation
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

// EmailService handles sending emails with retry logic
type EmailService struct {
	smtpClient   SMTPClient
	from         string
	fromName     string
	maxRetries   int
	retryBackoff time.Duration
}

// EmailServiceConfig contains email service configuration
type EmailServiceConfig struct {
	SMTPClient   SMTPClient
	From         string
	FromName     string
	MaxRetries   int           // Maximum retry attempts (default: 3)
	RetryBackoff time.Duration // Initial backoff duration (default: 1s, exponential)
}

// NewEmailService creates a new email service
func NewEmailService(config EmailServiceConfig) *EmailService {
	maxRetries := config.MaxRetries
	if maxRetries == 0 {
		maxRetries = 3
	}

	retryBackoff := config.RetryBackoff
	if retryBackoff == 0 {
		retryBackoff = 1 * time.Second
	}

	return &EmailService{
		smtpClient:   config.SMTPClient,
		from:         config.From,
		fromName:     config.FromName,
		maxRetries:   maxRetries,
		retryBackoff: retryBackoff,
	}
}

// SendMagicLinkEmail sends a magic link email with retry logic
func (s *EmailService) SendMagicLinkEmail(ctx context.Context, data MagicLinkEmailData) error {
	// Validate email address
	if !emailRegex.MatchString(data.RecipientEmail) {
		return ErrInvalidEmail
	}

	// Validate magic link URL
	if data.MagicLinkURL == "" {
		return ErrMissingMagicLink
	}

	// Set default recipient name if empty
	if data.RecipientName == "" {
		data.RecipientName = data.RecipientEmail
	}

	// Render HTML email template
	htmlBody, err := RenderMagicLinkEmail(data)
	if err != nil {
		return fmt.Errorf("failed to render email template: %w", err)
	}

	// Email subject
	subject := "Sign in to OneOps"

	// Send email with retry logic
	return s.sendEmailWithRetry(ctx, data.RecipientEmail, subject, htmlBody)
}

// sendEmailWithRetry sends an email with exponential backoff retry logic
func (s *EmailService) sendEmailWithRetry(ctx context.Context, to, subject, htmlBody string) error {
	var lastErr error

	for attempt := 1; attempt <= s.maxRetries; attempt++ {
		// Check if context is cancelled
		select {
		case <-ctx.Done():
			return ErrContextCancelled
		default:
		}

		// Attempt to send email
		err := s.smtpClient.SendEmail(to, subject, htmlBody)
		if err == nil {
			// Success!
			return nil
		}

		// Store error
		lastErr = err

		// Don't retry if this was the last attempt
		if attempt == s.maxRetries {
			break
		}

		// Calculate exponential backoff: 1s, 3s, 9s, 27s, ...
		backoff := s.retryBackoff * time.Duration(1<<uint(attempt-1))

		// Wait before retry (with context cancellation support)
		select {
		case <-ctx.Done():
			return ErrContextCancelled
		case <-time.After(backoff):
			// Continue to next attempt
		}
	}

	// All retries failed
	return fmt.Errorf("%w: %v", ErrSMTPFailed, lastErr)
}

// ValidateEmail validates an email address format
func ValidateEmail(email string) bool {
	return emailRegex.MatchString(email)
}
