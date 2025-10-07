# Handler Implementation: {{handler-name}}

## Handler Overview
**Name**: {{handler-name}}
**Protocol**: {{protocol}}
**Method**: {{method}}
**Authentication**: {{auth}}

## Implementation Structure

### Handler Function
```{{language}}
{{#if protocol == "http"}}
func {{handler-name}}(c *gin.Context) {
    // 1. Request validation
    var req {{handler-name}}Request
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": "Invalid request format"})
        return
    }

    // 2. Authentication check (if auth=true)
    {{#if auth}}
    userID, err := auth.GetUserFromContext(c)
    if err != nil {
        c.JSON(401, gin.H{"error": "Unauthorized"})
        return
    }
    {{/if}}

    // 3. Input validation (if validation=true)
    {{#if validation}}
    if err := validateRequest(req); err != nil {
        c.JSON(422, gin.H{"error": err.Error()})
        return
    }
    {{/if}}

    // 4. Business logic execution
    result, err := service.{{handler-name}}(c.Request.Context(), req)
    if err != nil {
        handleError(c, err)
        return
    }

    // 5. Response formatting
    c.JSON(200, result)
}
{{/if}}

{{#if protocol == "nats"}}
func {{handler-name}}(msg *nats.Msg) {
    // 1. Message deserialization
    var req {{handler-name}}Request
    if err := json.Unmarshal(msg.Data, &req); err != nil {
        log.Error("Failed to unmarshal message", "error", err)
        return
    }

    // 2. Input validation (if validation=true)
    {{#if validation}}
    if err := validateRequest(req); err != nil {
        log.Error("Invalid request", "error", err)
        return
    }
    {{/if}}

    // 3. Business logic execution
    result, err := service.{{handler-name}}(context.Background(), req)
    if err != nil {
        {{#if retry}}
        // Retry logic implementation
        if shouldRetry(err) {
            scheduleRetry(msg)
            return
        }
        {{/if}}
        log.Error("Handler execution failed", "error", err)
        return
    }

    // 4. Response publishing (if needed)
    if msg.Reply != "" {
        response, _ := json.Marshal(result)
        msg.Respond(response)
    }
}
{{/if}}

{{#if protocol == "grpc"}}
func (s *{{service-name}}Server) {{handler-name}}(ctx context.Context, req *{{handler-name}}Request) (*{{handler-name}}Response, error) {
    // 1. Authentication check (if auth=true)
    {{#if auth}}
    if err := auth.ValidateContext(ctx); err != nil {
        return nil, status.Errorf(codes.Unauthenticated, "invalid credentials")
    }
    {{/if}}

    // 2. Input validation (if validation=true)
    {{#if validation}}
    if err := validateRequest(req); err != nil {
        return nil, status.Errorf(codes.InvalidArgument, err.Error())
    }
    {{/if}}

    // 3. Business logic execution
    result, err := s.service.{{handler-name}}(ctx, req)
    if err != nil {
        return nil, handleGRPCError(err)
    }

    return result, nil
}
{{/if}}
```

### Request/Response DTOs
```{{language}}
type {{handler-name}}Request struct {
    {{#each request-fields}}
    {{name}} {{type}} `json:"{{json-name}}" validate:"{{validation}}"`
    {{/each}}
}

type {{handler-name}}Response struct {
    {{#each response-fields}}
    {{name}} {{type}} `json:"{{json-name}}"`
    {{/each}}
}
```

### Validation Rules (if validation=true)
```{{language}}
func validateRequest(req {{handler-name}}Request) error {
    validator := validator.New()

    if err := validator.Struct(req); err != nil {
        return fmt.Errorf("validation failed: %w", err)
    }

    // Custom business validation
    {{#each custom-validations}}
    if {{condition}} {
        return errors.New("{{error-message}}")
    }
    {{/each}}

    return nil
}
```

### Error Handling
```{{language}}
{{#if protocol == "http"}}
func handleError(c *gin.Context, err error) {
    switch {
    case errors.Is(err, domain.ErrNotFound):
        c.JSON(404, gin.H{"error": "Resource not found"})
    case errors.Is(err, domain.ErrUnauthorized):
        c.JSON(401, gin.H{"error": "Unauthorized"})
    case errors.Is(err, domain.ErrValidation):
        c.JSON(422, gin.H{"error": err.Error()})
    default:
        log.Error("Internal server error", "error", err)
        c.JSON(500, gin.H{"error": "Internal server error"})
    }
}
{{/if}}

{{#if protocol == "grpc"}}
func handleGRPCError(err error) error {
    switch {
    case errors.Is(err, domain.ErrNotFound):
        return status.Errorf(codes.NotFound, err.Error())
    case errors.Is(err, domain.ErrUnauthorized):
        return status.Errorf(codes.Unauthenticated, err.Error())
    case errors.Is(err, domain.ErrValidation):
        return status.Errorf(codes.InvalidArgument, err.Error())
    default:
        log.Error("Internal error", "error", err)
        return status.Errorf(codes.Internal, "internal server error")
    }
}
{{/if}}
```

### Middleware Configuration (if middleware specified)
```{{language}}
{{#if middleware.cors}}
// CORS middleware
func corsMiddleware() gin.HandlerFunc {
    return cors.New(cors.Config{
        AllowOrigins:     []string{"*"},
        AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
        ExposeHeaders:    []string{"Content-Length"},
        AllowCredentials: true,
        MaxAge:           12 * time.Hour,
    })
}
{{/if}}

{{#if middleware.rate-limit}}
// Rate limiting middleware
func rateLimitMiddleware() gin.HandlerFunc {
    limiter := rate.NewLimiter(rate.Limit({{rate-limit-rps}}), {{rate-limit-burst}})
    return gin_rate_limit.RateLimiter(limiter)
}
{{/if}}

{{#if middleware.logging}}
// Logging middleware
func loggingMiddleware() gin.HandlerFunc {
    return gin.LoggerWithConfig(gin.LoggerConfig{
        Formatter: func(param gin.LogFormatterParams) string {
            return fmt.Sprintf("%s - [%s] \"%s %s %s %d %s \"%s\" %s\"\n",
                param.ClientIP,
                param.TimeStamp.Format(time.RFC1123),
                param.Method,
                param.Path,
                param.Request.Proto,
                param.StatusCode,
                param.Latency,
                param.Request.UserAgent(),
                param.ErrorMessage,
            )
        },
    })
}
{{/if}}
```

### Retry Logic (if retry specified and protocol=nats)
```{{language}}
{{#if retry}}
func shouldRetry(err error) bool {
    // Define retryable errors
    retryableErrors := []error{
        domain.ErrTemporaryFailure,
        domain.ErrServiceUnavailable,
        domain.ErrTimeout,
    }

    for _, retryableErr := range retryableErrors {
        if errors.Is(err, retryableErr) {
            return true
        }
    }
    return false
}

func scheduleRetry(msg *nats.Msg) {
    retryCount := getRetryCount(msg)
    if retryCount >= maxRetries {
        sendToDeadLetter(msg)
        return
    }

    {{#if retry == "exponential"}}
    delay := time.Duration(math.Pow(2, float64(retryCount))) * time.Second
    {{else}}
    delay := time.Duration(retryCount) * time.Second
    {{/if}}

    time.AfterFunc(delay, func() {
        incrementRetryCount(msg)
        nc.Publish(msg.Subject, msg.Data)
    })
}
{{/if}}
```

## Testing Implementation

### Unit Tests
```{{language}}
func Test{{handler-name}}_Success(t *testing.T) {
    // Arrange
    mockService := &mocks.MockService{}
    handler := NewHandler(mockService)

    req := {{handler-name}}Request{
        // Test data
    }

    mockService.On("{{handler-name}}", mock.Anything, req).Return(expectedResult, nil)

    // Act & Assert
    {{#if protocol == "http"}}
    w := httptest.NewRecorder()
    c, _ := gin.CreateTestContext(w)

    reqBody, _ := json.Marshal(req)
    c.Request = httptest.NewRequest("{{method}}", "/{{endpoint}}", bytes.NewBuffer(reqBody))
    c.Request.Header.Set("Content-Type", "application/json")

    handler.{{handler-name}}(c)

    assert.Equal(t, 200, w.Code)
    {{/if}}

    mockService.AssertExpectations(t)
}

func Test{{handler-name}}_ValidationError(t *testing.T) {
    // Test validation failure scenarios
}

func Test{{handler-name}}_ServiceError(t *testing.T) {
    // Test service layer error handling
}
```

### Integration Tests
```{{language}}
func TestIntegration{{handler-name}}(t *testing.T) {
    // Setup test environment
    testDB := setupTestDatabase()
    defer cleanupTestDatabase(testDB)

    service := setupService(testDB)
    handler := NewHandler(service)

    // Test full integration flow
}
```

## Performance Considerations

### Metrics Collection
```{{language}}
var (
    requestCounter = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "{{handler-name}}_requests_total",
            Help: "Total number of requests",
        },
        []string{"status"},
    )

    requestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "{{handler-name}}_duration_seconds",
            Help: "Request duration",
        },
        []string{"status"},
    )
)
```

### Performance Optimizations
- Connection pooling for database operations
- Caching for frequently accessed data
- Async processing for non-critical operations
- Circuit breaker for external service calls

## Deployment Configuration

### Environment Variables
```bash
{{handler-name|upper}}_TIMEOUT=30s
{{handler-name|upper}}_RETRY_ATTEMPTS=3
{{handler-name|upper}}_RATE_LIMIT=100
```

### Health Checks
```{{language}}
func (h *Handler) HealthCheck() error {
    // Verify dependencies are healthy
    return h.service.HealthCheck()
}
```