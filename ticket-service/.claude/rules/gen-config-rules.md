# Go Coding Rules for /gen-config Command

**Purpose**: Rules for generating Go configuration files and loaders following Go conventions and best practices.

**Base Rules**: This file extends [go-coding-rules.md](./go-coding-rules.md). All base rules apply.

---

## Command-Specific Rules

### Section 1: Configuration Structure Rules

#### RULE-CONFIG-001: Use struct tags for environment variables

**Enforcement**: Configuration structs use env tags for environment variable mapping

**CORRECT**:
```go
// File: internal/config/config.go
package config

import (
    "fmt"
    "time"
)

type Config struct {
    // Service configuration
    ServiceName string `env:"SERVICE_NAME" envDefault:"ticket-service"`
    Environment string `env:"ENVIRONMENT" envDefault:"development"`
    Port        string `env:"PORT" envDefault:"8080"`

    // Database configuration
    Database DatabaseConfig

    // NATS configuration
    NATS NATSConfig

    // Logging configuration
    Log LogConfig

    // Feature flags
    Features FeatureFlags
}

type DatabaseConfig struct {
    URL             string        `env:"DATABASE_URL,required"`
    MaxOpenConns    int           `env:"DATABASE_MAX_OPEN_CONNS" envDefault:"25"`
    MaxIdleConns    int           `env:"DATABASE_MAX_IDLE_CONNS" envDefault:"5"`
    ConnMaxLifetime time.Duration `env:"DATABASE_CONN_MAX_LIFETIME" envDefault:"5m"`
    MigrationsPath  string        `env:"DATABASE_MIGRATIONS_PATH" envDefault:"./migrations"`
}

type NATSConfig struct {
    URL             string   `env:"NATS_URL,required"`
    ClusterID       string   `env:"NATS_CLUSTER_ID" envDefault:"ticket-cluster"`
    MaxReconnects   int      `env:"NATS_MAX_RECONNECTS" envDefault:"10"`
    ReconnectWait   time.Duration `env:"NATS_RECONNECT_WAIT" envDefault:"5s"`
}

type LogConfig struct {
    Level  string `env:"LOG_LEVEL" envDefault:"info"`
    Format string `env:"LOG_FORMAT" envDefault:"json"`
}

type FeatureFlags struct {
    EnableMetrics     bool `env:"FEATURE_METRICS" envDefault:"true"`
    EnableTracing     bool `env:"FEATURE_TRACING" envDefault:"false"`
    EnableProfiling   bool `env:"FEATURE_PROFILING" envDefault:"false"`
}
```

**WRONG**:
```go
// ✗ WRONG: No env tags, hardcoded values
type Config struct {
    ServiceName string  // ✗ No way to override
    Port        string  // ✗ No default
}

// ✗ WRONG: Global variables instead of struct
var (
    ServiceName = "ticket-service"  // ✗ Global state
    Port        = "8080"            // ✗ Not configurable
)
```

**Why**: Struct tags enable automatic environment variable binding, validation, defaults.

---

#### RULE-CONFIG-002: Validate configuration on load

**Enforcement**: Load() function validates required fields and constraints

**CORRECT**:
```go
// File: internal/config/config.go
package config

import (
    "fmt"
    "os"
    "strconv"
    "time"

    "github.com/caarlos0/env/v10"
)

// Load loads and validates configuration from environment variables
func Load() (*Config, error) {
    cfg := &Config{}

    // Parse environment variables
    if err := env.Parse(cfg); err != nil {
        return nil, fmt.Errorf("parsing config: %w", err)
    }

    // Validate configuration
    if err := cfg.Validate(); err != nil {
        return nil, fmt.Errorf("validating config: %w", err)
    }

    return cfg, nil
}

// Validate checks configuration constraints
func (c *Config) Validate() error {
    // Validate service name
    if c.ServiceName == "" {
        return fmt.Errorf("SERVICE_NAME is required")
    }

    // Validate environment
    validEnvs := map[string]bool{
        "development": true,
        "staging":     true,
        "production":  true,
    }
    if !validEnvs[c.Environment] {
        return fmt.Errorf("ENVIRONMENT must be one of: development, staging, production")
    }

    // Validate port
    port, err := strconv.Atoi(c.Port)
    if err != nil {
        return fmt.Errorf("PORT must be a number: %w", err)
    }
    if port < 1 || port > 65535 {
        return fmt.Errorf("PORT must be between 1 and 65535, got %d", port)
    }

    // Validate database URL
    if c.Database.URL == "" {
        return fmt.Errorf("DATABASE_URL is required")
    }

    // Validate database connection pool
    if c.Database.MaxOpenConns < c.Database.MaxIdleConns {
        return fmt.Errorf("DATABASE_MAX_OPEN_CONNS (%d) must be >= DATABASE_MAX_IDLE_CONNS (%d)",
            c.Database.MaxOpenConns, c.Database.MaxIdleConns)
    }

    // Validate NATS URL
    if c.NATS.URL == "" {
        return fmt.Errorf("NATS_URL is required")
    }

    // Validate log level
    validLogLevels := map[string]bool{
        "debug": true,
        "info":  true,
        "warn":  true,
        "error": true,
    }
    if !validLogLevels[c.Log.Level] {
        return fmt.Errorf("LOG_LEVEL must be one of: debug, info, warn, error")
    }

    return nil
}
```

**WRONG**:
```go
// ✗ WRONG: No validation
func Load() (*Config, error) {
    cfg := &Config{}
    env.Parse(cfg)
    return cfg, nil  // ✗ Missing required fields uncaught
}

// ✗ WRONG: Validation in application code
func main() {
    cfg, _ := config.Load()
    if cfg.Database.URL == "" {  // ✗ Should be in config.Validate()
        panic("DATABASE_URL required")
    }
}
```

**Why**: Early validation catches configuration errors at startup, prevents runtime failures.

---

### Section 2: Environment Variable Rules

#### RULE-CONFIG-003: Use descriptive environment variable names

**Enforcement**: Environment variables prefixed with service/domain, uppercase with underscores

**CORRECT**:
```go
type Config struct {
    // ✓ Prefixed, descriptive, uppercase with underscores
    ServiceName string `env:"TICKET_SERVICE_NAME"`
    Port        string `env:"TICKET_SERVICE_PORT"`

    Database DatabaseConfig
}

type DatabaseConfig struct {
    // ✓ Grouped by domain (DATABASE_*)
    URL          string `env:"DATABASE_URL"`
    MaxOpenConns int    `env:"DATABASE_MAX_OPEN_CONNS"`
    MaxIdleConns int    `env:"DATABASE_MAX_IDLE_CONNS"`
}

type NATSConfig struct {
    // ✓ Grouped by domain (NATS_*)
    URL       string `env:"NATS_URL"`
    ClusterID string `env:"NATS_CLUSTER_ID"`
}
```

**WRONG**:
```go
type Config struct {
    // ✗ WRONG: No prefix, inconsistent naming
    Name string `env:"name"`                    // ✗ Lowercase
    Port string `env:"port"`                    // ✗ Lowercase
    Db   string `env:"db_url"`                  // ✗ Abbreviated, inconsistent
    N    string `env:"NATS-URL"`                // ✗ Hyphen instead of underscore
    Max  int    `env:"MAX_CONNECTIONS"`         // ✗ Unclear what this is max of
}
```

**Why**: Descriptive names prevent conflicts, enable grouping, improve readability.

---

#### RULE-CONFIG-004: Provide sensible defaults

**Enforcement**: Use envDefault for non-required fields

**CORRECT**:
```go
type Config struct {
    // Required fields - no default
    DatabaseURL string `env:"DATABASE_URL,required"`
    NATSURL     string `env:"NATS_URL,required"`

    // Optional fields with defaults
    Port              string        `env:"PORT" envDefault:"8080"`
    LogLevel          string        `env:"LOG_LEVEL" envDefault:"info"`
    ShutdownTimeout   time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"30s"`
    MaxRequestSize    int64         `env:"MAX_REQUEST_SIZE" envDefault:"1048576"` // 1MB
    EnableMetrics     bool          `env:"ENABLE_METRICS" envDefault:"true"`
    MetricsPort       string        `env:"METRICS_PORT" envDefault:"9090"`

    // Database defaults
    DatabaseMaxOpenConns    int           `env:"DATABASE_MAX_OPEN_CONNS" envDefault:"25"`
    DatabaseMaxIdleConns    int           `env:"DATABASE_MAX_IDLE_CONNS" envDefault:"5"`
    DatabaseConnMaxLifetime time.Duration `env:"DATABASE_CONN_MAX_LIFETIME" envDefault:"5m"`

    // NATS defaults
    NATSMaxReconnects int           `env:"NATS_MAX_RECONNECTS" envDefault:"10"`
    NATSReconnectWait time.Duration `env:"NATS_RECONNECT_WAIT" envDefault:"5s"`
}
```

**WRONG**:
```go
type Config struct {
    // ✗ WRONG: Required fields should use ,required tag
    DatabaseURL string `env:"DATABASE_URL"`  // ✗ No default, not marked required

    // ✗ WRONG: No defaults for optional fields
    Port     string `env:"PORT"`      // ✗ Should have default
    LogLevel string `env:"LOG_LEVEL"` // ✗ Should have default
}
```

**Why**: Sensible defaults enable running with minimal configuration, improve developer experience.

---

### Section 3: Secret Management Rules

#### RULE-CONFIG-005: Never log sensitive configuration

**Enforcement**: Mask secrets in logs and String() methods

**CORRECT**:
```go
type Config struct {
    DatabaseURL      string `env:"DATABASE_URL,required"`
    APIKey           string `env:"API_KEY,required"`
    JWTSecret        string `env:"JWT_SECRET,required"`
    EncryptionKey    string `env:"ENCRYPTION_KEY,required"`
}

// String masks sensitive fields
func (c *Config) String() string {
    return fmt.Sprintf(`Config{
    DatabaseURL: %s,
    APIKey: %s,
    JWTSecret: %s,
    EncryptionKey: %s,
}`, maskURL(c.DatabaseURL), mask(c.APIKey), mask(c.JWTSecret), mask(c.EncryptionKey))
}

// mask masks sensitive strings
func mask(s string) string {
    if s == "" {
        return "<empty>"
    }
    if len(s) <= 4 {
        return "****"
    }
    return s[:2] + "****" + s[len(s)-2:]
}

// maskURL masks password in database URL
func maskURL(urlStr string) string {
    u, err := url.Parse(urlStr)
    if err != nil {
        return "<invalid-url>"
    }

    if u.User != nil {
        if _, hasPassword := u.User.Password(); hasPassword {
            u.User = url.UserPassword(u.User.Username(), "****")
        }
    }

    return u.String()
}

// LogSafe returns safe-to-log configuration
func (c *Config) LogSafe() map[string]interface{} {
    return map[string]interface{}{
        "service_name": c.ServiceName,
        "environment":  c.Environment,
        "port":         c.Port,
        "database_url": maskURL(c.DatabaseURL),
        "log_level":    c.Log.Level,
        "api_key":      mask(c.APIKey),
    }
}

// Usage
func main() {
    cfg, err := config.Load()
    if err != nil {
        log.Fatal(err)
    }

    // ✓ Safe logging
    slog.Info("Configuration loaded", "config", cfg.LogSafe())

    // ✗ NEVER do this:
    // slog.Info("Configuration loaded", "config", cfg)  // ✗ Exposes secrets
}
```

**WRONG**:
```go
type Config struct {
    DatabaseURL string `env:"DATABASE_URL,required"`
    APIKey      string `env:"API_KEY,required"`
}

// ✗ WRONG: Exposes secrets in logs
func (c *Config) String() string {
    return fmt.Sprintf("DatabaseURL: %s, APIKey: %s", c.DatabaseURL, c.APIKey)
}

// ✗ WRONG: Logging entire config
func main() {
    cfg, _ := config.Load()
    log.Printf("Config: %+v", cfg)  // ✗ Exposes all secrets
}
```

**Why**: Secrets in logs can be exposed in log aggregation systems, CI/CD, error tracking.

---

### Section 4: Configuration File Rules

#### RULE-CONFIG-006: Support both environment variables and config files

**Enforcement**: Load from file if present, override with environment variables

**CORRECT**:
```go
// File: internal/config/config.go
package config

import (
    "fmt"
    "os"

    "github.com/caarlos0/env/v10"
    "gopkg.in/yaml.v3"
)

// Load loads configuration from file and environment variables
func Load() (*Config, error) {
    cfg := &Config{}

    // 1. Load from config file if present
    configPath := os.Getenv("CONFIG_FILE")
    if configPath == "" {
        configPath = "./config.yaml"  // Default path
    }

    if _, err := os.Stat(configPath); err == nil {
        // Config file exists, load it
        if err := loadFromFile(cfg, configPath); err != nil {
            return nil, fmt.Errorf("loading config file: %w", err)
        }
    }

    // 2. Override with environment variables
    if err := env.Parse(cfg); err != nil {
        return nil, fmt.Errorf("parsing env vars: %w", err)
    }

    // 3. Validate
    if err := cfg.Validate(); err != nil {
        return nil, fmt.Errorf("validating config: %w", err)
    }

    return cfg, nil
}

func loadFromFile(cfg *Config, path string) error {
    data, err := os.ReadFile(path)
    if err != nil {
        return fmt.Errorf("reading file: %w", err)
    }

    if err := yaml.Unmarshal(data, cfg); err != nil {
        return fmt.Errorf("parsing YAML: %w", err)
    }

    return nil
}
```

**Config file** (config.yaml):
```yaml
service_name: ticket-service
environment: development
port: "8080"

database:
  url: postgres://localhost:5432/tickets
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: 5m

nats:
  url: nats://localhost:4222
  cluster_id: ticket-cluster

log:
  level: info
  format: json

features:
  enable_metrics: true
  enable_tracing: false
```

**Environment variable override**:
```bash
# Override port from config file
export PORT=9000

# Override database URL
export DATABASE_URL=postgres://prod-db:5432/tickets

# Start service (uses config.yaml + env overrides)
./ticket-service
```

**Why**: Config files for complex defaults, environment variables for deployment-specific overrides.

---

### Section 5: Testing Rules

#### RULE-CONFIG-007: Provide test configuration helpers

**Enforcement**: Test helpers for creating test configurations

**CORRECT**:
```go
// File: internal/config/testing.go
package config

import (
    "testing"
    "time"
)

// NewTestConfig creates a configuration for testing
func NewTestConfig(t *testing.T) *Config {
    t.Helper()

    return &Config{
        ServiceName: "ticket-service-test",
        Environment: "test",
        Port:        "0",  // Random port

        Database: DatabaseConfig{
            URL:             "postgres://localhost:5432/test",
            MaxOpenConns:    5,
            MaxIdleConns:    2,
            ConnMaxLifetime: 1 * time.Minute,
        },

        NATS: NATSConfig{
            URL:           "nats://localhost:4222",
            ClusterID:     "test-cluster",
            MaxReconnects: 3,
            ReconnectWait: 1 * time.Second,
        },

        Log: LogConfig{
            Level:  "debug",
            Format: "text",
        },

        Features: FeatureFlags{
            EnableMetrics:   false,
            EnableTracing:   false,
            EnableProfiling: false,
        },
    }
}

// WithDatabaseURL sets database URL for test config
func (c *Config) WithDatabaseURL(url string) *Config {
    c.Database.URL = url
    return c
}

// WithNATSURL sets NATS URL for test config
func (c *Config) WithNATSURL(url string) *Config {
    c.NATS.URL = url
    return c
}

// Usage in tests
func TestTicketService(t *testing.T) {
    cfg := config.NewTestConfig(t).
        WithDatabaseURL("postgres://localhost:5432/testdb").
        WithNATSURL("nats://localhost:4222")

    service := NewTicketService(cfg)
    // ... test logic
}
```

**WRONG**:
```go
// ✗ WRONG: Creating config manually in each test
func TestTicketService(t *testing.T) {
    cfg := &Config{
        ServiceName: "test",
        Port:        "8080",
        Database: DatabaseConfig{
            URL: "postgres://localhost/test",
            // ... lots of fields
        },
        // ... repeated in every test
    }
}
```

**Why**: Test helpers reduce duplication, ensure consistent test configuration.

---

### Section 6: Documentation Rules

#### RULE-CONFIG-008: Document all configuration options

**Enforcement**: Each config field has godoc comment with example

**CORRECT**:
```go
type Config struct {
    // ServiceName is the name of the service instance.
    // Environment variable: SERVICE_NAME
    // Default: ticket-service
    // Example: ticket-service-prod
    ServiceName string `env:"SERVICE_NAME" envDefault:"ticket-service"`

    // Environment specifies the deployment environment.
    // Environment variable: ENVIRONMENT
    // Valid values: development, staging, production
    // Default: development
    Environment string `env:"ENVIRONMENT" envDefault:"development"`

    // Port is the HTTP server port.
    // Environment variable: PORT
    // Default: 8080
    // Example: 8080
    Port string `env:"PORT" envDefault:"8080"`

    // Database contains database connection configuration.
    Database DatabaseConfig

    // NATS contains NATS messaging configuration.
    NATS NATSConfig
}

type DatabaseConfig struct {
    // URL is the database connection string.
    // Environment variable: DATABASE_URL
    // Required: yes
    // Example: postgres://user:pass@localhost:5432/dbname?sslmode=disable
    URL string `env:"DATABASE_URL,required"`

    // MaxOpenConns is the maximum number of open connections to the database.
    // Environment variable: DATABASE_MAX_OPEN_CONNS
    // Default: 25
    // Range: 1-100
    MaxOpenConns int `env:"DATABASE_MAX_OPEN_CONNS" envDefault:"25"`

    // MaxIdleConns is the maximum number of idle connections.
    // Must be <= MaxOpenConns.
    // Environment variable: DATABASE_MAX_IDLE_CONNS
    // Default: 5
    // Range: 1-25
    MaxIdleConns int `env:"DATABASE_MAX_IDLE_CONNS" envDefault:"5"`

    // ConnMaxLifetime is the maximum lifetime of a connection.
    // Environment variable: DATABASE_CONN_MAX_LIFETIME
    // Default: 5m
    // Example: 10m, 1h
    ConnMaxLifetime time.Duration `env:"DATABASE_CONN_MAX_LIFETIME" envDefault:"5m"`
}
```

**Generate configuration documentation**:
```go
// File: cmd/config-doc/main.go
package main

import (
    "fmt"
    "reflect"

    "yourproject/internal/config"
)

func main() {
    cfg := &config.Config{}
    printConfigDocs(cfg, "")
}

func printConfigDocs(v interface{}, prefix string) {
    t := reflect.TypeOf(v)
    if t.Kind() == reflect.Ptr {
        t = t.Elem()
    }

    for i := 0; i < t.NumField(); i++ {
        field := t.Field(i)
        envTag := field.Tag.Get("env")
        defaultTag := field.Tag.Get("envDefault")

        if envTag != "" {
            fmt.Printf("## %s\n", envTag)
            fmt.Printf("Type: %s\n", field.Type)
            if defaultTag != "" {
                fmt.Printf("Default: %s\n", defaultTag)
            }
            fmt.Println()
        }
    }
}
```

**Why**: Documentation helps users understand configuration options, valid values, examples.

---

## Enforcement Checklist for /gen-config

Before returning generated configuration code, verify:

- [ ] **CONFIG-001**: Struct tags for environment variables
- [ ] **CONFIG-002**: Validation on load
- [ ] **CONFIG-003**: Descriptive environment variable names
- [ ] **CONFIG-004**: Sensible defaults provided
- [ ] **CONFIG-005**: Secrets masked in logs
- [ ] **CONFIG-006**: Support for both env vars and config files
- [ ] **CONFIG-007**: Test configuration helpers provided
- [ ] **CONFIG-008**: All configuration options documented

## Validation Commands

Run these commands before returning generated configuration code:

```bash
# Verify code compiles
go build ./internal/config/...

# Run tests
go test ./internal/config/...

# Verify formatting
gofmt -l ./internal/config/

# Run linter
golangci-lint run ./internal/config/...

# Test configuration loading
go run cmd/servicename/main.go --help
```

---

**Summary**: /gen-config MUST create idiomatic Go configuration with environment variable binding, validation, defaults, secret masking, file support, test helpers, and comprehensive documentation.
