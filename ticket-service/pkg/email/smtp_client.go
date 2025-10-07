package email

import (
	"crypto/tls"
	"fmt"
	"net/smtp"
)

// SMTPClient defines the interface for sending emails via SMTP
type SMTPClient interface {
	SendEmail(to, subject, htmlBody string) error
}

// DefaultSMTPClient implements SMTPClient using Go's net/smtp package
type DefaultSMTPClient struct {
	host     string
	port     int
	username string
	password string
	from     string
	fromName string
	useTLS   bool
}

// SMTPConfig contains SMTP client configuration
type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	FromName string
	UseTLS   bool
}

// NewSMTPClient creates a new SMTP client
func NewSMTPClient(config SMTPConfig) *DefaultSMTPClient {
	return &DefaultSMTPClient{
		host:     config.Host,
		port:     config.Port,
		username: config.Username,
		password: config.Password,
		from:     config.From,
		fromName: config.FromName,
		useTLS:   config.UseTLS,
	}
}

// SendEmail sends an HTML email via SMTP
func (c *DefaultSMTPClient) SendEmail(to, subject, htmlBody string) error {
	// Build email headers and body
	from := c.from
	if c.fromName != "" {
		from = fmt.Sprintf("%s <%s>", c.fromName, c.from)
	}

	headers := make(map[string]string)
	headers["From"] = from
	headers["To"] = to
	headers["Subject"] = subject
	headers["MIME-Version"] = "1.0"
	headers["Content-Type"] = "text/html; charset=UTF-8"

	// Build message
	message := ""
	for key, value := range headers {
		message += fmt.Sprintf("%s: %s\r\n", key, value)
	}
	message += "\r\n" + htmlBody

	// SMTP server address
	addr := fmt.Sprintf("%s:%d", c.host, c.port)

	// Authentication
	auth := smtp.PlainAuth("", c.username, c.password, c.host)

	// Send email
	if c.useTLS {
		// Use TLS connection
		tlsConfig := &tls.Config{
			ServerName: c.host,
		}

		conn, err := tls.Dial("tcp", addr, tlsConfig)
		if err != nil {
			return fmt.Errorf("failed to connect to SMTP server: %w", err)
		}
		defer conn.Close()

		client, err := smtp.NewClient(conn, c.host)
		if err != nil {
			return fmt.Errorf("failed to create SMTP client: %w", err)
		}
		defer client.Quit()

		// Authenticate
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("SMTP authentication failed: %w", err)
		}

		// Set sender
		if err := client.Mail(c.from); err != nil {
			return fmt.Errorf("failed to set sender: %w", err)
		}

		// Set recipient
		if err := client.Rcpt(to); err != nil {
			return fmt.Errorf("failed to set recipient: %w", err)
		}

		// Send message
		w, err := client.Data()
		if err != nil {
			return fmt.Errorf("failed to send email data: %w", err)
		}

		_, err = w.Write([]byte(message))
		if err != nil {
			return fmt.Errorf("failed to write email body: %w", err)
		}

		err = w.Close()
		if err != nil {
			return fmt.Errorf("failed to close email writer: %w", err)
		}

		return nil
	}

	// Use plain SMTP (for development/testing)
	err := smtp.SendMail(addr, auth, c.from, []string{to}, []byte(message))
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}
