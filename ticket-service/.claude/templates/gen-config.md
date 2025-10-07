# Configuration Files: {{env}}

## Configuration Overview
**Environment**: {{env}}
**Format**: {{format}}
**Secrets Management**: {{secrets}}
**Validation**: {{validation}}

## Configuration Files

{{#if format == "yaml"}}
### config.{{env}}.yaml
```yaml
# Server Configuration
server:
  host: {{server-host}}
  port: {{server-port}}
  read_timeout: {{read-timeout}}
  write_timeout: {{write-timeout}}
  idle_timeout: {{idle-timeout}}
  graceful_shutdown_timeout: {{shutdown-timeout}}

# Database Configuration
database:
  {{#if database == "postgresql"}}
  driver: postgres
  host: {{db-host}}
  port: {{db-port}}
  database: {{db-name}}
  user: {{db-user}}
  {{#if secrets == "env-vars"}}
  password: ${DB_PASSWORD}
  {{else}}
  password: {{db-password}}
  {{/if}}
  ssl_mode: {{ssl-mode}}
  max_open_connections: {{max-connections}}
  max_idle_connections: {{max-idle-connections}}
  connection_max_lifetime: {{connection-lifetime}}
  connection_max_idle_time: {{idle-time}}
  {{/if}}

# Cache Configuration
cache:
  enabled: {{cache-enabled}}
  {{#if cache-type == "redis"}}
  type: redis
  host: {{redis-host}}
  port: {{redis-port}}
  {{#if secrets == "env-vars"}}
  password: ${REDIS_PASSWORD}
  {{/if}}
  db: {{redis-db}}
  pool_size: {{redis-pool-size}}
  min_idle_connections: {{redis-min-idle}}
  default_ttl: {{redis-ttl}}
  {{/if}}

# Messaging Configuration
messaging:
  enabled: {{messaging-enabled}}
  {{#if broker == "nats"}}
  broker: nats
  url: {{nats-url}}
  cluster_id: {{cluster-id}}
  client_id: {{client-id}}
  max_reconnects: {{max-reconnects}}
  reconnect_wait: {{reconnect-wait}}
  {{/if}}
  {{#if broker == "kafka"}}
  broker: kafka
  brokers:
    {{#each kafka-brokers}}
    - {{host}}:{{port}}
    {{/each}}
  consumer_group: {{consumer-group}}
  version: {{kafka-version}}
  {{/if}}

# Logging Configuration
logging:
  level: {{log-level}}
  format: {{log-format}}
  output: {{log-output}}
  {{#if env == "production"}}
  add_source: true
  {{/if}}
  {{#if log-file}}
  file:
    path: {{log-file-path}}
    max_size: {{log-max-size}}
    max_backups: {{log-max-backups}}
    max_age: {{log-max-age}}
    compress: {{log-compress}}
  {{/if}}

# Metrics Configuration
metrics:
  enabled: {{metrics-enabled}}
  port: {{metrics-port}}
  path: {{metrics-path}}
  namespace: {{metrics-namespace}}
  subsystem: {{metrics-subsystem}}

# Tracing Configuration
tracing:
  enabled: {{tracing-enabled}}
  provider: {{tracing-provider}}
  {{#if tracing-provider == "jaeger"}}
  endpoint: {{jaeger-endpoint}}
  {{/if}}
  {{#if tracing-provider == "otlp"}}
  endpoint: {{otlp-endpoint}}
  insecure: {{otlp-insecure}}
  {{/if}}
  service_name: {{service-name}}
  sample_rate: {{sample-rate}}

# Security Configuration
security:
  {{#if auth}}
  auth:
    {{#if auth-type == "jwt"}}
    jwt:
      {{#if secrets == "vault"}}
      secret_key: {{vault-path}}/jwt-secret
      {{else}}
      secret_key: ${JWT_SECRET_KEY}
      {{/if}}
      issuer: {{jwt-issuer}}
      audience: {{jwt-audience}}
      expiration: {{jwt-expiration}}
    {{/if}}
    {{#if auth-type == "oauth2"}}
    oauth2:
      provider: {{oauth-provider}}
      client_id: {{oauth-client-id}}
      {{#if secrets == "env-vars"}}
      client_secret: ${OAUTH_CLIENT_SECRET}
      {{/if}}
      redirect_url: {{oauth-redirect}}
      scopes:
        {{#each oauth-scopes}}
        - {{scope}}
        {{/each}}
    {{/if}}
  {{/if}}

  cors:
    allowed_origins:
      {{#each cors-origins}}
      - {{origin}}
      {{/each}}
    allowed_methods:
      - GET
      - POST
      - PUT
      - DELETE
      - OPTIONS
    allowed_headers:
      - Origin
      - Content-Type
      - Authorization
      - X-Request-ID
    expose_headers:
      - Content-Length
      - X-Request-ID
    allow_credentials: {{cors-credentials}}
    max_age: {{cors-max-age}}

# Rate Limiting
rate_limiting:
  enabled: {{rate-limit-enabled}}
  requests_per_second: {{rate-limit-rps}}
  burst: {{rate-limit-burst}}
  {{#if rate-limit-storage == "redis"}}
  storage: redis
  {{/if}}

# Feature Flags
features:
  {{#each feature-flags}}
  {{name}}: {{enabled}}
  {{/each}}

# External Services
external_services:
  {{#each external-services}}
  {{name}}:
    url: {{url}}
    timeout: {{timeout}}
    retry_attempts: {{retry-attempts}}
    circuit_breaker:
      enabled: {{cb-enabled}}
      threshold: {{cb-threshold}}
      timeout: {{cb-timeout}}
  {{/each}}

# Application Specific
application:
  {{#each app-config}}
  {{key}}: {{value}}
  {{/each}}
```
{{/if}}

{{#if format == "json"}}
### config.{{env}}.json
```json
{
  "server": {
    "host": "{{server-host}}",
    "port": {{server-port}},
    "readTimeout": "{{read-timeout}}",
    "writeTimeout": "{{write-timeout}}"
  },
  "database": {
    "host": "{{db-host}}",
    "port": {{db-port}},
    "database": "{{db-name}}",
    "user": "{{db-user}}",
    "maxConnections": {{max-connections}}
  },
  "logging": {
    "level": "{{log-level}}",
    "format": "{{log-format}}"
  }
}
```
{{/if}}

{{#if format == "toml"}}
### config.{{env}}.toml
```toml
[server]
host = "{{server-host}}"
port = {{server-port}}
read_timeout = "{{read-timeout}}"
write_timeout = "{{write-timeout}}"

[database]
host = "{{db-host}}"
port = {{db-port}}
database = "{{db-name}}"
user = "{{db-user}}"
max_connections = {{max-connections}}

[logging]
level = "{{log-level}}"
format = "{{log-format}}"
```
{{/if}}

## Environment Variables

### .env.{{env}}
```bash
# Server
SERVER_HOST={{server-host}}
SERVER_PORT={{server-port}}

# Database
DB_HOST={{db-host}}
DB_PORT={{db-port}}
DB_NAME={{db-name}}
DB_USER={{db-user}}
DB_PASSWORD={{#if env == "production"}}CHANGE_ME{{else}}dev_password{{/if}}
DB_SSL_MODE={{ssl-mode}}

# Cache
REDIS_HOST={{redis-host}}
REDIS_PORT={{redis-port}}
REDIS_PASSWORD={{#if env == "production"}}CHANGE_ME{{/if}}

# Messaging
{{broker|upper}}_URL={{broker-url}}

# Security
JWT_SECRET_KEY={{#if env == "production"}}CHANGE_ME{{else}}dev_secret_key{{/if}}
{{#if oauth}}
OAUTH_CLIENT_SECRET={{#if env == "production"}}CHANGE_ME{{/if}}
{{/if}}

# Tracing
JAEGER_ENDPOINT={{jaeger-endpoint}}
OTLP_ENDPOINT={{otlp-endpoint}}

# External Services
{{#each external-services}}
{{name|upper}}_URL={{url}}
{{name|upper}}_API_KEY={{#if ../env == "production"}}CHANGE_ME{{/if}}
{{/each}}

# Feature Flags
{{#each feature-flags}}
FEATURE_{{name|upper}}={{enabled}}
{{/each}}
```

## Configuration Validation

### Go Validation Struct
```go
// Config represents the application configuration
type Config struct {
    Server      ServerConfig      `yaml:"server" validate:"required"`
    Database    DatabaseConfig    `yaml:"database" validate:"required"`
    Cache       CacheConfig       `yaml:"cache"`
    Messaging   MessagingConfig   `yaml:"messaging"`
    Logging     LoggingConfig     `yaml:"logging" validate:"required"`
    Metrics     MetricsConfig     `yaml:"metrics"`
    Tracing     TracingConfig     `yaml:"tracing"`
    Security    SecurityConfig    `yaml:"security"`
    RateLimit   RateLimitConfig   `yaml:"rate_limiting"`
    Features    FeatureFlags      `yaml:"features"`
    External    ExternalServices  `yaml:"external_services"`
    Application AppConfig         `yaml:"application"`
}

type ServerConfig struct {
    Host                    string        `yaml:"host" validate:"required"`
    Port                    int           `yaml:"port" validate:"required,min=1,max=65535"`
    ReadTimeout             time.Duration `yaml:"read_timeout" validate:"required"`
    WriteTimeout            time.Duration `yaml:"write_timeout" validate:"required"`
    IdleTimeout             time.Duration `yaml:"idle_timeout"`
    GracefulShutdownTimeout time.Duration `yaml:"graceful_shutdown_timeout"`
}

type DatabaseConfig struct {
    Driver                string        `yaml:"driver" validate:"required,oneof=postgres mysql sqlite"`
    Host                  string        `yaml:"host" validate:"required"`
    Port                  int           `yaml:"port" validate:"required,min=1,max=65535"`
    Database              string        `yaml:"database" validate:"required"`
    User                  string        `yaml:"user" validate:"required"`
    Password              string        `yaml:"password" validate:"required"`
    SSLMode               string        `yaml:"ssl_mode" validate:"oneof=disable require verify-ca verify-full"`
    MaxOpenConnections    int           `yaml:"max_open_connections" validate:"min=1"`
    MaxIdleConnections    int           `yaml:"max_idle_connections" validate:"min=0"`
    ConnectionMaxLifetime time.Duration `yaml:"connection_max_lifetime"`
    ConnectionMaxIdleTime time.Duration `yaml:"connection_max_idle_time"`
}

// LoadConfig loads configuration from file and environment
func LoadConfig(configPath string) (*Config, error) {
    // Read config file
    data, err := os.ReadFile(configPath)
    if err != nil {
        return nil, fmt.Errorf("read config file: %w", err)
    }

    // Parse config
    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, fmt.Errorf("parse config: %w", err)
    }

    // Override with environment variables
    if err := overrideWithEnv(&cfg); err != nil {
        return nil, fmt.Errorf("override with env: %w", err)
    }

    // Validate config
    validate := validator.New()
    if err := validate.Struct(cfg); err != nil {
        return nil, fmt.Errorf("validate config: %w", err)
    }

    return &cfg, nil
}

func overrideWithEnv(cfg *Config) error {
    if host := os.Getenv("SERVER_HOST"); host != "" {
        cfg.Server.Host = host
    }
    if port := os.Getenv("SERVER_PORT"); port != "" {
        p, err := strconv.Atoi(port)
        if err != nil {
            return fmt.Errorf("invalid SERVER_PORT: %w", err)
        }
        cfg.Server.Port = p
    }
    if password := os.Getenv("DB_PASSWORD"); password != "" {
        cfg.Database.Password = password
    }
    // ... more overrides

    return nil
}
```

{{#if secrets == "vault"}}
## Vault Integration

### Vault Configuration
```yaml
vault:
  address: {{vault-address}}
  token: ${VAULT_TOKEN}
  path: {{vault-path}}
  role: {{vault-role}}
```

### Vault Client
```go
// VaultClient manages secrets from Vault
type VaultClient struct {
    client *api.Client
    path   string
}

func NewVaultClient(address, token, path string) (*VaultClient, error) {
    config := api.DefaultConfig()
    config.Address = address

    client, err := api.NewClient(config)
    if err != nil {
        return nil, err
    }

    client.SetToken(token)

    return &VaultClient{
        client: client,
        path:   path,
    }, nil
}

func (v *VaultClient) GetSecret(key string) (string, error) {
    secret, err := v.client.Logical().Read(v.path + "/" + key)
    if err != nil {
        return "", err
    }

    if secret == nil || secret.Data == nil {
        return "", fmt.Errorf("secret not found: %s", key)
    }

    value, ok := secret.Data["value"].(string)
    if !ok {
        return "", fmt.Errorf("invalid secret format")
    }

    return value, nil
}
```
{{/if}}

{{#if secrets == "k8s-secrets"}}
## Kubernetes Secrets

### Secret Manifest
```yaml
apiVersion: v1
kind: Secret
metadata:
  name: {{service-name}}-secrets
  namespace: {{namespace}}
type: Opaque
stringData:
  db-password: {{db-password}}
  redis-password: {{redis-password}}
  jwt-secret: {{jwt-secret}}
  {{#each external-services}}
  {{name}}-api-key: {{api-key}}
  {{/each}}
```

### Deployment Volume Mount
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{service-name}}
spec:
  template:
    spec:
      containers:
      - name: {{service-name}}
        env:
        - name: DB_PASSWORD
          valueFrom:
            secretKeyRef:
              name: {{service-name}}-secrets
              key: db-password
        - name: JWT_SECRET_KEY
          valueFrom:
            secretKeyRef:
              name: {{service-name}}-secrets
              key: jwt-secret
```
{{/if}}

## Configuration Documentation

### Configuration Reference
```markdown
# {{service-name}} Configuration Reference

## Server Configuration

### server.host
- **Type**: string
- **Default**: "0.0.0.0"
- **Description**: Server bind address
- **Environment Variable**: SERVER_HOST

### server.port
- **Type**: integer
- **Default**: {{server-port}}
- **Description**: Server listen port
- **Environment Variable**: SERVER_PORT
- **Validation**: 1-65535

## Database Configuration

### database.host
- **Type**: string
- **Required**: Yes
- **Description**: Database host address
- **Environment Variable**: DB_HOST

### database.max_open_connections
- **Type**: integer
- **Default**: {{max-connections}}
- **Description**: Maximum number of open database connections
- **Validation**: >= 1

{{#each all-config-fields}}
## {{section}}.{{name}}
- **Type**: {{type}}
- **Default**: {{default}}
- **Required**: {{required}}
- **Description**: {{description}}
- **Environment Variable**: {{env-var}}
{{#if validation}}
- **Validation**: {{validation}}
{{/if}}
{{/each}}
```

## Health Checks

### Configuration Health Check
```go
// HealthCheck validates configuration health
func (cfg *Config) HealthCheck() error {
    var errs []error

    // Check database connection
    if err := cfg.Database.Ping(); err != nil {
        errs = append(errs, fmt.Errorf("database: %w", err))
    }

    // Check cache connection
    if cfg.Cache.Enabled {
        if err := cfg.Cache.Ping(); err != nil {
            errs = append(errs, fmt.Errorf("cache: %w", err))
        }
    }

    // Check external services
    for name, service := range cfg.External {
        if err := service.HealthCheck(); err != nil {
            errs = append(errs, fmt.Errorf("%s: %w", name, err))
        }
    }

    if len(errs) > 0 {
        return fmt.Errorf("configuration health check failed: %v", errs)
    }

    return nil
}
```
