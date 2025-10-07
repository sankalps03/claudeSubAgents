package email

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// MockSMTPClient is a mock SMTP client for testing
type MockSMTPClient struct {
	SendEmailFunc func(to, subject, htmlBody string) error
	SendCount     int
}

func (m *MockSMTPClient) SendEmail(to, subject, htmlBody string) error {
	m.SendCount++
	if m.SendEmailFunc != nil {
		return m.SendEmailFunc(to, subject, htmlBody)
	}
	return nil
}

// UC002-018: Unit Test Stubs for EmailService.SendMagicLinkEmail
// NOTE: These tests will FAIL until the actual implementation is complete (TDD - RED phase)

func TestEmailService_SendMagicLinkEmail_Success(t *testing.T) {
	mockSMTP := &MockSMTPClient{
		SendEmailFunc: func(to, subject, htmlBody string) error {
			return nil
		},
	}

	service := NewEmailService(EmailServiceConfig{
		SMTPClient: mockSMTP,
		From:       "noreply@oneops.io",
		FromName:   "OneOps",
	})

	ctx := context.Background()

	emailData := MagicLinkEmailData{
		RecipientEmail: "user@example.com",
		RecipientName:  "John Doe",
		MagicLinkURL:   "https://app.oneops.io/auth/verify?token=abc123xyz",
		ExpiresAt:      time.Now().Add(15 * time.Minute),
		DeviceName:     "Chrome on MacBook Pro",
		IPAddress:      "127.0.0.1",
	}

	err := service.SendMagicLinkEmail(ctx, emailData)

	assert.NoError(t, err)
	assert.Equal(t, 1, mockSMTP.SendCount, "Email should be sent once")
}

func TestEmailService_SendMagicLinkEmail_HTMLTemplateRendering(t *testing.T) {
	var capturedHTMLBody string

	mockSMTP := &MockSMTPClient{
		SendEmailFunc: func(to, subject, htmlBody string) error {
			capturedHTMLBody = htmlBody
			return nil
		},
	}

	service := NewEmailService(EmailServiceConfig{
		SMTPClient: mockSMTP,
		From:       "noreply@oneops.io",
		FromName:   "OneOps",
	})

	ctx := context.Background()
	emailData := MagicLinkEmailData{
		RecipientEmail: "user@example.com",
		RecipientName:  "John Doe",
		MagicLinkURL:   "https://app.oneops.io/auth/verify?token=abc123",
		ExpiresAt:      time.Now().Add(15 * time.Minute),
		DeviceName:     "Chrome on MacBook Pro",
	}

	err := service.SendMagicLinkEmail(ctx, emailData)

	assert.NoError(t, err)
	assert.Contains(t, capturedHTMLBody, "https://app.oneops.io/auth/verify?token=")
	assert.Contains(t, capturedHTMLBody, "John Doe")
	assert.Contains(t, capturedHTMLBody, "Chrome on MacBook Pro")
	assert.Contains(t, capturedHTMLBody, "<!DOCTYPE html>")
	assert.Contains(t, capturedHTMLBody, "OneOps")
}

func TestEmailService_SendMagicLinkEmail_SubjectLine(t *testing.T) {
	var capturedSubject string

	mockSMTP := &MockSMTPClient{
		SendEmailFunc: func(to, subject, htmlBody string) error {
			capturedSubject = subject
			return nil
		},
	}

	service := NewEmailService(EmailServiceConfig{
		SMTPClient: mockSMTP,
		From:       "noreply@oneops.io",
		FromName:   "OneOps",
	})

	ctx := context.Background()
	emailData := MagicLinkEmailData{
		RecipientEmail: "user@example.com",
		MagicLinkURL:   "https://app.oneops.io/auth/verify?token=abc123",
		ExpiresAt:      time.Now().Add(15 * time.Minute),
		DeviceName:     "Chrome",
	}

	err := service.SendMagicLinkEmail(ctx, emailData)

	assert.NoError(t, err)
	assert.Equal(t, "Sign in to OneOps", capturedSubject)
}

func TestEmailService_SendMagicLinkEmail_FromAddress(t *testing.T) {
	t.Skip("STUB: EmailService not implemented yet (TDD - RED phase)")

	// TODO: Test "From" address is set correctly
	// Expected: "OneOps <noreply@oneops.io>"
}

func TestEmailService_SendMagicLinkEmail_SMTPError(t *testing.T) {
	t.Skip("STUB: Advanced test - implement later")
}

func TestEmailService_SendMagicLinkEmail_RetryLogic(t *testing.T) {
	t.Skip("STUB: Advanced test - implement later")
}

func TestEmailService_SendMagicLinkEmail_InvalidEmail(t *testing.T) {
	mockSMTP := &MockSMTPClient{}

	service := NewEmailService(EmailServiceConfig{
		SMTPClient: mockSMTP,
		From:       "noreply@oneops.io",
		FromName:   "OneOps",
	})

	ctx := context.Background()
	emailData := MagicLinkEmailData{
		RecipientEmail: "not-an-email",
		MagicLinkURL:   "https://app.oneops.io/auth/verify?token=abc123",
		ExpiresAt:      time.Now().Add(15 * time.Minute),
		DeviceName:     "Chrome",
	}

	err := service.SendMagicLinkEmail(ctx, emailData)

	assert.Error(t, err)
	assert.Equal(t, ErrInvalidEmail, err)
}

func TestEmailService_SendMagicLinkEmail_MissingMagicLink(t *testing.T) {
	t.Skip("STUB: Advanced test - implement later")
}

func TestEmailService_SendMagicLinkEmail_ContextCancellation(t *testing.T) {
	t.Skip("STUB: Advanced test - implement later")
}

func TestEmailService_SendMagicLinkEmail_RateLimiting(t *testing.T) {
	t.Skip("STUB: Advanced test - implement later")
}
