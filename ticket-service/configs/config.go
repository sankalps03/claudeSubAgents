package configs

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration
type Config struct {
	Server        ServerConfig
	Database      DatabaseConfig
	Redis         RedisConfig
	Auth          AuthConfig
	Email         EmailConfig
	Observability ObservabilityConfig
}

// ServerConfig holds HTTP server configuration
type ServerConfig struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
	Environment     string // development, staging, production
}

// DatabaseConfig holds PostgreSQL configuration
type DatabaseConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	DBName          string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	// PgBouncer pooling
	UsePgBouncer  bool
	PgBouncerHost string
	PgBouncerPort string
}

// RedisConfig holds Redis cluster configuration
type RedisConfig struct {
	Addrs        []string
	Password     string
	DB           int
	PoolSize     int
	MinIdleConns int
	MaxRetries   int
	DialTimeout  time.Duration
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	// TLS configuration
	EnableTLS   bool
	TLSCertFile string
	TLSKeyFile  string
	TLSCAFile   string
}

// AuthConfig holds authentication configuration
type AuthConfig struct {
	// JWT configuration
	JWTSigningKey   []byte
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration

	// Encryption
	EncryptionKey []byte // 32 bytes for AES-256

	// Magic Link
	MagicLinkTTL     time.Duration
	MagicLinkBaseURL string

	// TOTP
	TOTPIssuer     string
	TOTPCodeDigits int
	TOTPPeriod     int // seconds

	// WebAuthn
	WebAuthnRPName string
	WebAuthnRPID   string
	WebAuthnOrigin string

	// Rate Limiting
	RateLimitMagicLink int // requests per 15 minutes
	RateLimitTOTP      int // failures per 15 minutes
	RateLimitWebAuthn  int // attempts per 15 minutes
	RateLimitGlobal    int // requests per minute per IP
}

// EmailConfig holds email service configuration
type EmailConfig struct {
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	FromEmail    string
	FromName     string
	UseTLS       bool
}

// ObservabilityConfig holds monitoring and tracing configuration
type ObservabilityConfig struct {
	// Prometheus
	MetricsEnabled bool
	MetricsPort    string

	// OpenTelemetry
	TracingEnabled     bool
	TracingEndpoint    string
	TracingServiceName string
	TracingSampleRate  float64

	// Logging
	LogLevel  string // debug, info, warn, error
	LogFormat string // json, text
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	config := &Config{
		Server: ServerConfig{
			Port:            getEnv("SERVER_PORT", "8080"),
			ReadTimeout:     getDurationEnv("SERVER_READ_TIMEOUT", 10*time.Second),
			WriteTimeout:    getDurationEnv("SERVER_WRITE_TIMEOUT", 10*time.Second),
			ShutdownTimeout: getDurationEnv("SERVER_SHUTDOWN_TIMEOUT", 30*time.Second),
			Environment:     getEnv("ENVIRONMENT", "development"),
		},
		Database: DatabaseConfig{
			Host:            getEnv("DB_HOST", "localhost"),
			Port:            getEnv("DB_PORT", "5432"),
			User:            getEnv("DB_USER", "postgres"),
			Password:        getEnv("DB_PASSWORD", "postgres"),
			DBName:          getEnv("DB_NAME", "ticket_service"),
			SSLMode:         getEnv("DB_SSL_MODE", "disable"),
			MaxOpenConns:    getIntEnv("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getIntEnv("DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime: getDurationEnv("DB_CONN_MAX_LIFETIME", 1*time.Hour),
			ConnMaxIdleTime: getDurationEnv("DB_CONN_MAX_IDLE_TIME", 10*time.Minute),
			UsePgBouncer:    getBoolEnv("DB_USE_PGBOUNCER", false),
			PgBouncerHost:   getEnv("PGBOUNCER_HOST", ""),
			PgBouncerPort:   getEnv("PGBOUNCER_PORT", "6432"),
		},
		Redis: RedisConfig{
			Addrs:        getSliceEnv("REDIS_ADDRS", []string{"localhost:6379"}),
			Password:     getEnv("REDIS_PASSWORD", ""),
			DB:           getIntEnv("REDIS_DB", 0),
			PoolSize:     getIntEnv("REDIS_POOL_SIZE", 100),
			MinIdleConns: getIntEnv("REDIS_MIN_IDLE_CONNS", 10),
			MaxRetries:   getIntEnv("REDIS_MAX_RETRIES", 3),
			DialTimeout:  getDurationEnv("REDIS_DIAL_TIMEOUT", 5*time.Second),
			ReadTimeout:  getDurationEnv("REDIS_READ_TIMEOUT", 3*time.Second),
			WriteTimeout: getDurationEnv("REDIS_WRITE_TIMEOUT", 3*time.Second),
			EnableTLS:    getBoolEnv("REDIS_ENABLE_TLS", false),
			TLSCertFile:  getEnv("REDIS_TLS_CERT_FILE", ""),
			TLSKeyFile:   getEnv("REDIS_TLS_KEY_FILE", ""),
			TLSCAFile:    getEnv("REDIS_TLS_CA_FILE", ""),
		},
		Auth: AuthConfig{
			JWTSigningKey:      []byte(getEnv("JWT_SIGNING_KEY", "change-me-in-production")),
			AccessTokenTTL:     getDurationEnv("ACCESS_TOKEN_TTL", 1*time.Hour),
			RefreshTokenTTL:    getDurationEnv("REFRESH_TOKEN_TTL", 7*24*time.Hour),
			EncryptionKey:      []byte(getEnv("ENCRYPTION_KEY", "change-me-to-32-byte-key!!!!!")), // Must be 32 bytes
			MagicLinkTTL:       getDurationEnv("MAGIC_LINK_TTL", 15*time.Minute),
			MagicLinkBaseURL:   getEnv("MAGIC_LINK_BASE_URL", "https://app.oneops.io/auth/callback"),
			TOTPIssuer:         getEnv("TOTP_ISSUER", "OneOps"),
			TOTPCodeDigits:     getIntEnv("TOTP_CODE_DIGITS", 6),
			TOTPPeriod:         getIntEnv("TOTP_PERIOD", 30),
			WebAuthnRPName:     getEnv("WEBAUTHN_RP_NAME", "OneOps"),
			WebAuthnRPID:       getEnv("WEBAUTHN_RP_ID", "oneops.io"),
			WebAuthnOrigin:     getEnv("WEBAUTHN_ORIGIN", "https://app.oneops.io"),
			RateLimitMagicLink: getIntEnv("RATE_LIMIT_MAGIC_LINK", 5),
			RateLimitTOTP:      getIntEnv("RATE_LIMIT_TOTP", 3),
			RateLimitWebAuthn:  getIntEnv("RATE_LIMIT_WEBAUTHN", 10),
			RateLimitGlobal:    getIntEnv("RATE_LIMIT_GLOBAL", 100),
		},
		Email: EmailConfig{
			SMTPHost:     getEnv("SMTP_HOST", "localhost"),
			SMTPPort:     getIntEnv("SMTP_PORT", 587),
			SMTPUser:     getEnv("SMTP_USER", ""),
			SMTPPassword: getEnv("SMTP_PASSWORD", ""),
			FromEmail:    getEnv("SMTP_FROM_EMAIL", "noreply@oneops.io"),
			FromName:     getEnv("SMTP_FROM_NAME", "OneOps"),
			UseTLS:       getBoolEnv("SMTP_USE_TLS", true),
		},
		Observability: ObservabilityConfig{
			MetricsEnabled:     getBoolEnv("METRICS_ENABLED", true),
			MetricsPort:        getEnv("METRICS_PORT", "9090"),
			TracingEnabled:     getBoolEnv("TRACING_ENABLED", false),
			TracingEndpoint:    getEnv("TRACING_ENDPOINT", ""),
			TracingServiceName: getEnv("TRACING_SERVICE_NAME", "ticket-service"),
			TracingSampleRate:  getFloatEnv("TRACING_SAMPLE_RATE", 0.1),
			LogLevel:           getEnv("LOG_LEVEL", "info"),
			LogFormat:          getEnv("LOG_FORMAT", "json"),
		},
	}

	return config, nil
}

// Helper functions to get environment variables with defaults

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getIntEnv(key string, fallback int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return fallback
}

func getFloatEnv(key string, fallback float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
			return floatVal
		}
	}
	return fallback
}

func getBoolEnv(key string, fallback bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return fallback
}

func getDurationEnv(key string, fallback time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return fallback
}

func getSliceEnv(key string, fallback []string) []string {
	if value := os.Getenv(key); value != "" {
		// Simple comma-separated parsing
		// For production, consider using a proper CSV parser
		return []string{value}
	}
	return fallback
}

// ConnectionString returns the PostgreSQL connection string
func (d *DatabaseConfig) ConnectionString() string {
	host := d.Host
	port := d.Port

	if d.UsePgBouncer && d.PgBouncerHost != "" {
		host = d.PgBouncerHost
		port = d.PgBouncerPort
	}

	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, d.User, d.Password, d.DBName, d.SSLMode)
}
