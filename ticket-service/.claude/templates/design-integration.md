# Integration Design: {{service-name}}

## Integration Overview
**Service**: {{service-name}}
**Integration Type**: {{type}}
**External Service**: {{external-service}}
**Protocol**: {{protocol}}
**Authentication**: {{auth}}
**Data Format**: {{format}}

## Integration Architecture

### Integration Patterns

{{#if type == "rest-api"}}
#### REST API Integration
**Base URL**: {{base-url}}
**API Version**: {{version}}
**Timeout**: {{timeout}}
**Retry Strategy**: {{retry-strategy}}

```go
type {{service-name}}Client struct {
    baseURL    string
    httpClient *http.Client
    auth       AuthProvider
    logger     Logger
    metrics    MetricsCollector
}

type {{service-name}}ClientConfig struct {
    BaseURL        string
    Timeout        time.Duration
    MaxRetries     int
    RetryDelay     time.Duration
    CircuitBreaker CircuitBreakerConfig
}

func New{{service-name}}Client(config {{service-name}}ClientConfig, auth AuthProvider) *{{service-name}}Client {
    return &{{service-name}}Client{
        baseURL: config.BaseURL,
        httpClient: &http.Client{
            Timeout: config.Timeout,
            Transport: &http.Transport{
                MaxIdleConns:        100,
                MaxIdleConnsPerHost: 10,
                IdleConnTimeout:     90 * time.Second,
            },
        },
        auth:    auth,
        logger:  logger,
        metrics: metrics,
    }
}

// API Methods
{{#each endpoints}}
func (c *{{../service-name}}Client) {{method-name}}(ctx context.Context, {{params}}) ({{returns}}, error) {
    // Build request
    req, err := c.buildRequest(ctx, "{{http-method}}", "{{path}}", {{request-body}})
    if err != nil {
        return {{zero-values}}, fmt.Errorf("build request: %w", err)
    }

    // Add authentication
    if err := c.auth.Authenticate(req); err != nil {
        return {{zero-values}}, fmt.Errorf("authentication failed: %w", err)
    }

    // Execute with retry
    resp, err := c.executeWithRetry(ctx, req)
    if err != nil {
        return {{zero-values}}, err
    }
    defer resp.Body.Close()

    // Parse response
    var result {{response-type}}
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return {{zero-values}}, fmt.Errorf("decode response: %w", err)
    }

    return result, nil
}
{{/each}}

func (c *{{service-name}}Client) buildRequest(ctx context.Context, method, path string, body interface{}) (*http.Request, error) {
    url := c.baseURL + path

    var reqBody io.Reader
    if body != nil {
        data, err := json.Marshal(body)
        if err != nil {
            return nil, fmt.Errorf("marshal request body: %w", err)
        }
        reqBody = bytes.NewBuffer(data)
    }

    req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
    if err != nil {
        return nil, err
    }

    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Accept", "application/json")
    req.Header.Set("User-Agent", "{{service-name}}/{{version}}")

    return req, nil
}

func (c *{{service-name}}Client) executeWithRetry(ctx context.Context, req *http.Request) (*http.Response, error) {
    var resp *http.Response
    var err error

    backoff := c.config.RetryDelay

    for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
        resp, err = c.httpClient.Do(req)

        if err == nil && resp.StatusCode < 500 {
            return resp, nil
        }

        if attempt < c.config.MaxRetries {
            select {
            case <-time.After(backoff):
                backoff *= 2 // Exponential backoff
            case <-ctx.Done():
                return nil, ctx.Err()
            }
        }
    }

    return resp, err
}
```
{{/if}}

{{#if type == "grpc"}}
#### gRPC Integration
**Service Definition**: {{proto-file}}
**Connection**: {{connection-type}}
**Load Balancing**: {{load-balancing}}

```go
type {{service-name}}GRPCClient struct {
    conn   *grpc.ClientConn
    client {{proto-package}}.{{service-name}}Client
    logger Logger
}

type {{service-name}}GRPCConfig struct {
    Address         string
    Timeout         time.Duration
    MaxRetries      int
    KeepAlive       time.Duration
    TLS             *tls.Config
    LoadBalancing   string
}

func New{{service-name}}GRPCClient(config {{service-name}}GRPCConfig) (*{{service-name}}GRPCClient, error) {
    opts := []grpc.DialOption{
        grpc.WithDefaultServiceConfig(`{"loadBalancingPolicy":"` + config.LoadBalancing + `"}`),
        grpc.WithKeepaliveParams(keepalive.ClientParameters{
            Time:                config.KeepAlive,
            Timeout:             10 * time.Second,
            PermitWithoutStream: true,
        }),
        grpc.WithUnaryInterceptor(grpc_retry.UnaryClientInterceptor(
            grpc_retry.WithMax(uint(config.MaxRetries)),
            grpc_retry.WithBackoff(grpc_retry.BackoffExponential(100*time.Millisecond)),
        )),
        grpc.WithChainUnaryInterceptor(
            grpc_opentracing.UnaryClientInterceptor(),
            grpc_prometheus.UnaryClientInterceptor,
        ),
    }

    if config.TLS != nil {
        opts = append(opts, grpc.WithTransportCredentials(credentials.NewTLS(config.TLS)))
    } else {
        opts = append(opts, grpc.WithInsecure())
    }

    conn, err := grpc.Dial(config.Address, opts...)
    if err != nil {
        return nil, fmt.Errorf("grpc dial: %w", err)
    }

    return &{{service-name}}GRPCClient{
        conn:   conn,
        client: {{proto-package}}.New{{service-name}}Client(conn),
        logger: logger,
    }, nil
}

{{#each grpc-methods}}
func (c *{{../service-name}}GRPCClient) {{method-name}}(ctx context.Context, req *{{proto-package}}.{{request-type}}) (*{{proto-package}}.{{response-type}}, error) {
    ctx, cancel := context.WithTimeout(ctx, c.config.Timeout)
    defer cancel()

    resp, err := c.client.{{method-name}}(ctx, req)
    if err != nil {
        c.logger.Error("grpc call failed",
            "method", "{{method-name}}",
            "error", err,
        )
        return nil, fmt.Errorf("{{method-name}}: %w", err)
    }

    return resp, nil
}
{{/each}}

func (c *{{service-name}}GRPCClient) Close() error {
    return c.conn.Close()
}
```
{{/if}}

{{#if type == "graphql"}}
#### GraphQL Integration
```go
type {{service-name}}GraphQLClient struct {
    endpoint   string
    httpClient *http.Client
    auth       AuthProvider
}

type GraphQLRequest struct {
    Query     string                 `json:"query"`
    Variables map[string]interface{} `json:"variables,omitempty"`
}

type GraphQLResponse struct {
    Data   json.RawMessage        `json:"data"`
    Errors []GraphQLError         `json:"errors,omitempty"`
}

type GraphQLError struct {
    Message   string                 `json:"message"`
    Locations []GraphQLLocation      `json:"locations,omitempty"`
    Path      []string               `json:"path,omitempty"`
}

func (c *{{service-name}}GraphQLClient) Query(ctx context.Context, query string, variables map[string]interface{}, result interface{}) error {
    req := GraphQLRequest{
        Query:     query,
        Variables: variables,
    }

    body, err := json.Marshal(req)
    if err != nil {
        return fmt.Errorf("marshal request: %w", err)
    }

    httpReq, err := http.NewRequestWithContext(ctx, "POST", c.endpoint, bytes.NewBuffer(body))
    if err != nil {
        return fmt.Errorf("create request: %w", err)
    }

    httpReq.Header.Set("Content-Type", "application/json")

    if err := c.auth.Authenticate(httpReq); err != nil {
        return fmt.Errorf("authentication: %w", err)
    }

    resp, err := c.httpClient.Do(httpReq)
    if err != nil {
        return fmt.Errorf("execute request: %w", err)
    }
    defer resp.Body.Close()

    var gqlResp GraphQLResponse
    if err := json.NewDecoder(resp.Body).Decode(&gqlResp); err != nil {
        return fmt.Errorf("decode response: %w", err)
    }

    if len(gqlResp.Errors) > 0 {
        return fmt.Errorf("graphql errors: %v", gqlResp.Errors)
    }

    if err := json.Unmarshal(gqlResp.Data, result); err != nil {
        return fmt.Errorf("unmarshal data: %w", err)
    }

    return nil
}

{{#each graphql-queries}}
func (c *{{../service-name}}GraphQLClient) {{method-name}}(ctx context.Context, {{params}}) ({{returns}}, error) {
    query := `{{graphql-query}}`

    variables := map[string]interface{}{
        {{#each variables}}
        "{{name}}": {{value}},
        {{/each}}
    }

    var result {{result-type}}
    if err := c.Query(ctx, query, variables, &result); err != nil {
        return {{zero-values}}, err
    }

    return result, nil
}
{{/each}}
```
{{/if}}

{{#if type == "webhook"}}
#### Webhook Integration
```go
type WebhookHandler struct {
    secret     string
    handlers   map[string]WebhookEventHandler
    logger     Logger
}

type WebhookEventHandler func(ctx context.Context, event WebhookEvent) error

type WebhookEvent struct {
    ID        string                 `json:"id"`
    Type      string                 `json:"type"`
    Timestamp time.Time              `json:"timestamp"`
    Data      map[string]interface{} `json:"data"`
}

func (h *WebhookHandler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
    // Verify signature
    signature := r.Header.Get("X-Webhook-Signature")
    if !h.verifySignature(r, signature) {
        http.Error(w, "Invalid signature", http.StatusUnauthorized)
        return
    }

    // Parse event
    var event WebhookEvent
    if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
        http.Error(w, "Invalid payload", http.StatusBadRequest)
        return
    }

    // Route to handler
    handler, exists := h.handlers[event.Type]
    if !exists {
        h.logger.Warn("no handler for event type", "type", event.Type)
        w.WriteHeader(http.StatusOK) // Acknowledge anyway
        return
    }

    // Process asynchronously
    go func() {
        ctx := context.Background()
        if err := handler(ctx, event); err != nil {
            h.logger.Error("webhook handler failed",
                "event_id", event.ID,
                "event_type", event.Type,
                "error", err,
            )
        }
    }()

    w.WriteHeader(http.StatusOK)
}

func (h *WebhookHandler) verifySignature(r *http.Request, signature string) bool {
    body, _ := io.ReadAll(r.Body)
    r.Body = io.NopCloser(bytes.NewBuffer(body))

    mac := hmac.New(sha256.New, []byte(h.secret))
    mac.Write(body)
    expectedSignature := hex.EncodeToString(mac.Sum(nil))

    return hmac.Equal([]byte(signature), []byte(expectedSignature))
}
```
{{/if}}

## Authentication & Authorization

{{#if auth == "oauth2"}}
### OAuth2 Authentication
```go
type OAuth2Provider struct {
    config       *oauth2.Config
    token        *oauth2.Token
    tokenMutex   sync.RWMutex
}

func NewOAuth2Provider(clientID, clientSecret, tokenURL string, scopes []string) *OAuth2Provider {
    return &OAuth2Provider{
        config: &oauth2.Config{
            ClientID:     clientID,
            ClientSecret: clientSecret,
            Endpoint: oauth2.Endpoint{
                TokenURL: tokenURL,
            },
            Scopes: scopes,
        },
    }
}

func (p *OAuth2Provider) Authenticate(req *http.Request) error {
    token, err := p.getToken()
    if err != nil {
        return err
    }

    req.Header.Set("Authorization", "Bearer "+token.AccessToken)
    return nil
}

func (p *OAuth2Provider) getToken() (*oauth2.Token, error) {
    p.tokenMutex.RLock()
    if p.token != nil && p.token.Valid() {
        token := p.token
        p.tokenMutex.RUnlock()
        return token, nil
    }
    p.tokenMutex.RUnlock()

    p.tokenMutex.Lock()
    defer p.tokenMutex.Unlock()

    // Double-check after acquiring write lock
    if p.token != nil && p.token.Valid() {
        return p.token, nil
    }

    // Get new token
    token, err := p.config.Token(context.Background())
    if err != nil {
        return nil, fmt.Errorf("get oauth2 token: %w", err)
    }

    p.token = token
    return token, nil
}
```
{{/if}}

{{#if auth == "api-key"}}
### API Key Authentication
```go
type APIKeyProvider struct {
    apiKey     string
    headerName string
}

func NewAPIKeyProvider(apiKey, headerName string) *APIKeyProvider {
    return &APIKeyProvider{
        apiKey:     apiKey,
        headerName: headerName,
    }
}

func (p *APIKeyProvider) Authenticate(req *http.Request) error {
    req.Header.Set(p.headerName, p.apiKey)
    return nil
}
```
{{/if}}

{{#if auth == "jwt"}}
### JWT Authentication
```go
type JWTProvider struct {
    privateKey *rsa.PrivateKey
    issuer     string
    audience   string
    expiryTime time.Duration
}

func (p *JWTProvider) Authenticate(req *http.Request) error {
    token, err := p.generateToken()
    if err != nil {
        return err
    }

    req.Header.Set("Authorization", "Bearer "+token)
    return nil
}

func (p *JWTProvider) generateToken() (string, error) {
    now := time.Now()
    claims := jwt.RegisteredClaims{
        Issuer:    p.issuer,
        Audience:  jwt.ClaimStrings{p.audience},
        ExpiresAt: jwt.NewNumericDate(now.Add(p.expiryTime)),
        IssuedAt:  jwt.NewNumericDate(now),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
    return token.SignedString(p.privateKey)
}
```
{{/if}}

## Resilience Patterns

### Circuit Breaker
```go
type CircuitBreaker struct {
    maxFailures  int
    timeout      time.Duration
    resetTimeout time.Duration

    state        CircuitState
    failures     int
    lastFailTime time.Time
    mu           sync.RWMutex
}

type CircuitState int

const (
    CircuitClosed CircuitState = iota
    CircuitOpen
    CircuitHalfOpen
)

func (cb *CircuitBreaker) Execute(fn func() error) error {
    cb.mu.RLock()
    state := cb.state
    cb.mu.RUnlock()

    if state == CircuitOpen {
        if time.Since(cb.lastFailTime) > cb.resetTimeout {
            cb.mu.Lock()
            cb.state = CircuitHalfOpen
            cb.mu.Unlock()
        } else {
            return ErrCircuitOpen
        }
    }

    err := fn()

    cb.mu.Lock()
    defer cb.mu.Unlock()

    if err != nil {
        cb.failures++
        cb.lastFailTime = time.Now()

        if cb.failures >= cb.maxFailures {
            cb.state = CircuitOpen
        }

        return err
    }

    // Success
    cb.failures = 0
    cb.state = CircuitClosed
    return nil
}
```

### Retry with Backoff
```go
type RetryConfig struct {
    MaxAttempts int
    InitialDelay time.Duration
    MaxDelay     time.Duration
    Multiplier   float64
}

func RetryWithBackoff(ctx context.Context, config RetryConfig, fn func() error) error {
    delay := config.InitialDelay

    for attempt := 0; attempt < config.MaxAttempts; attempt++ {
        err := fn()
        if err == nil {
            return nil
        }

        if attempt == config.MaxAttempts-1 {
            return fmt.Errorf("max retries exceeded: %w", err)
        }

        select {
        case <-time.After(delay):
            delay = time.Duration(float64(delay) * config.Multiplier)
            if delay > config.MaxDelay {
                delay = config.MaxDelay
            }
        case <-ctx.Done():
            return ctx.Err()
        }
    }

    return nil
}
```

### Rate Limiting
```go
type RateLimiter struct {
    limiter *rate.Limiter
}

func NewRateLimiter(requestsPerSecond int) *RateLimiter {
    return &RateLimiter{
        limiter: rate.NewLimiter(rate.Limit(requestsPerSecond), requestsPerSecond),
    }
}

func (rl *RateLimiter) Wait(ctx context.Context) error {
    return rl.limiter.Wait(ctx)
}

func (rl *RateLimiter) Allow() bool {
    return rl.limiter.Allow()
}
```

### Bulkhead Pattern
```go
type Bulkhead struct {
    semaphore chan struct{}
    timeout   time.Duration
}

func NewBulkhead(maxConcurrent int, timeout time.Duration) *Bulkhead {
    return &Bulkhead{
        semaphore: make(chan struct{}, maxConcurrent),
        timeout:   timeout,
    }
}

func (b *Bulkhead) Execute(ctx context.Context, fn func() error) error {
    select {
    case b.semaphore <- struct{}{}:
        defer func() { <-b.semaphore }()
        return fn()
    case <-time.After(b.timeout):
        return ErrBulkheadFull
    case <-ctx.Done():
        return ctx.Err()
    }
}
```

## Data Transformation

### Request/Response Mapping
```go
// External API model
type ExternalUser struct {
    UserID    string `json:"user_id"`
    Email     string `json:"email"`
    FirstName string `json:"first_name"`
    LastName  string `json:"last_name"`
}

// Internal domain model
type User struct {
    ID       string
    Email    string
    FullName string
}

// Mapper
type UserMapper struct{}

func (m *UserMapper) ToInternal(external *ExternalUser) *User {
    return &User{
        ID:       external.UserID,
        Email:    external.Email,
        FullName: external.FirstName + " " + external.LastName,
    }
}

func (m *UserMapper) ToExternal(internal *User) *ExternalUser {
    parts := strings.SplitN(internal.FullName, " ", 2)
    firstName := parts[0]
    lastName := ""
    if len(parts) > 1 {
        lastName = parts[1]
    }

    return &ExternalUser{
        UserID:    internal.ID,
        Email:     internal.Email,
        FirstName: firstName,
        LastName:  lastName,
    }
}
```

### Protocol Adapters
```go
type PaymentGatewayAdapter interface {
    CreatePayment(ctx context.Context, payment *Payment) (*PaymentResult, error)
    GetPaymentStatus(ctx context.Context, paymentID string) (*PaymentStatus, error)
}

// Stripe adapter
type StripeAdapter struct {
    client *stripe.Client
    mapper *StripeMapper
}

func (a *StripeAdapter) CreatePayment(ctx context.Context, payment *Payment) (*PaymentResult, error) {
    // Convert to Stripe format
    stripePayment := a.mapper.ToStripePayment(payment)

    // Call Stripe API
    result, err := a.client.Charges.New(stripePayment)
    if err != nil {
        return nil, err
    }

    // Convert back to domain model
    return a.mapper.ToPaymentResult(result), nil
}

// PayPal adapter
type PayPalAdapter struct {
    client *paypal.Client
    mapper *PayPalMapper
}

func (a *PayPalAdapter) CreatePayment(ctx context.Context, payment *Payment) (*PaymentResult, error) {
    // Convert to PayPal format
    paypalPayment := a.mapper.ToPayPalPayment(payment)

    // Call PayPal API
    result, err := a.client.CreatePayment(paypalPayment)
    if err != nil {
        return nil, err
    }

    // Convert back to domain model
    return a.mapper.ToPaymentResult(result), nil
}
```

## Error Handling

### Error Mapping
```go
type IntegrationError struct {
    Code       string
    Message    string
    StatusCode int
    Retryable  bool
    Cause      error
}

func (e *IntegrationError) Error() string {
    return fmt.Sprintf("%s: %s (status: %d)", e.Code, e.Message, e.StatusCode)
}

func MapHTTPError(statusCode int, body []byte) error {
    switch statusCode {
    case http.StatusBadRequest:
        return &IntegrationError{
            Code:       "INVALID_REQUEST",
            Message:    "Invalid request parameters",
            StatusCode: statusCode,
            Retryable:  false,
        }
    case http.StatusUnauthorized:
        return &IntegrationError{
            Code:       "AUTHENTICATION_FAILED",
            Message:    "Authentication failed",
            StatusCode: statusCode,
            Retryable:  false,
        }
    case http.StatusTooManyRequests:
        return &IntegrationError{
            Code:       "RATE_LIMIT_EXCEEDED",
            Message:    "Rate limit exceeded",
            StatusCode: statusCode,
            Retryable:  true,
        }
    case http.StatusServiceUnavailable:
        return &IntegrationError{
            Code:       "SERVICE_UNAVAILABLE",
            Message:    "External service unavailable",
            StatusCode: statusCode,
            Retryable:  true,
        }
    default:
        return &IntegrationError{
            Code:       "UNKNOWN_ERROR",
            Message:    string(body),
            StatusCode: statusCode,
            Retryable:  statusCode >= 500,
        }
    }
}
```

## Monitoring & Observability

### Metrics Collection
```go
type IntegrationMetrics struct {
    requestCount    *prometheus.CounterVec
    requestDuration *prometheus.HistogramVec
    errorCount      *prometheus.CounterVec
    activeRequests  *prometheus.GaugeVec
}

func (m *IntegrationMetrics) RecordRequest(service, method string, duration time.Duration, err error) {
    labels := prometheus.Labels{
        "service": service,
        "method":  method,
    }

    m.requestCount.With(labels).Inc()
    m.requestDuration.With(labels).Observe(duration.Seconds())

    if err != nil {
        errorLabels := prometheus.Labels{
            "service": service,
            "method":  method,
            "error":   getErrorType(err),
        }
        m.errorCount.With(errorLabels).Inc()
    }
}
```

### Request Tracing
```go
func (c *{{service-name}}Client) executeWithTracing(ctx context.Context, req *http.Request) (*http.Response, error) {
    // Start span
    ctx, span := otel.Tracer("integration").Start(ctx, "http-request")
    defer span.End()

    // Add span attributes
    span.SetAttributes(
        attribute.String("http.method", req.Method),
        attribute.String("http.url", req.URL.String()),
        attribute.String("service", "{{external-service}}"),
    )

    // Inject trace context
    otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))

    // Execute request
    resp, err := c.httpClient.Do(req)

    // Record response
    if resp != nil {
        span.SetAttributes(
            attribute.Int("http.status_code", resp.StatusCode),
        )
    }

    if err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, err.Error())
    }

    return resp, err
}
```

## Testing

### Mock Client
```go
type Mock{{service-name}}Client struct {
    mock.Mock
}

{{#each endpoints}}
func (m *Mock{{../service-name}}Client) {{method-name}}(ctx context.Context, {{params}}) ({{returns}}, error) {
    args := m.Called(ctx, {{param-names}})
    return args.Get(0).({{return-type}}), args.Error(1)
}
{{/each}}
```

### Integration Tests
```go
func TestIntegration_{{service-name}}(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test")
    }

    // Setup
    client := setupTestClient(t)

    t.Run("{{test-scenario}}", func(t *testing.T) {
        ctx := context.Background()

        // Execute
        result, err := client.{{method-name}}(ctx, {{test-params}})

        // Assert
        require.NoError(t, err)
        assert.NotNil(t, result)
        assert.Equal(t, {{expected}}, result.{{field}})
    })
}
```

## Documentation

### Integration Contract
- **Service**: {{external-service}}
- **SLA**: {{sla}}
- **Rate Limits**: {{rate-limits}}
- **Support**: {{support-contact}}
- **Documentation**: {{docs-url}}
- **Status Page**: {{status-url}}
