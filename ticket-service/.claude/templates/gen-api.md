# API Endpoint: {{endpoint}}

## Endpoint Overview
**Endpoint**: {{endpoint}}
**Handler**: {{handler}}
**Authentication**: {{auth}}
**Validation**: {{validation}}
**Cache**: {{cache}}
**Rate Limiting**: {{rate-limit}}

## Implementation

### Route Registration
```{{language}}
{{#if language == "go"}}
// Register routes
func RegisterRoutes(r *gin.Engine, handler *{{handler}}Handler) {
    {{#if middleware}}
    // Apply middleware
    {{#each middleware}}
    r.Use(middleware.{{name}}())
    {{/each}}
    {{/if}}

    // {{endpoint}} endpoint
    {{http-method-lower}}(r, "{{path}}", {{#if auth}}middleware.Auth{{auth|capitalize}}(),{{/if}} handler.{{handler}})
}

func {{http-method-lower}}(r *gin.Engine, path string, handlers ...gin.HandlerFunc) {
    r.{{http-method|upper}}(path, handlers...)
}
{{/if}}
```

### Handler Implementation
```{{language}}
{{#if language == "go"}}
// {{handler}} handles {{http-method}} {{path}}
// @Summary {{summary}}
// @Description {{description}}
// @Tags {{tags}}
// @Accept json
// @Produce json
{{#if auth != "none"}}
// @Security {{auth}}
{{/if}}
{{#each path-params}}
// @Param {{name}} path {{type}} true "{{description}}"
{{/each}}
{{#if http-method == "POST" || http-method == "PUT" || http-method == "PATCH"}}
// @Param request body {{handler}}Request true "{{request-description}}"
{{/if}}
{{#each query-params}}
// @Param {{name}} query {{type}} {{required}} "{{description}}"
{{/each}}
// @Success 200 {object} {{handler}}Response
// @Failure 400 {object} ErrorResponse "Bad Request"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 404 {object} ErrorResponse "Not Found"
// @Failure 500 {object} ErrorResponse "Internal Server Error"
// @Router {{path}} [{{http-method|lower}}]
func (h *{{handler}}Handler) {{handler}}(c *gin.Context) {
    {{#if middleware.logging}}
    // Request logging handled by middleware
    {{/if}}

    {{#if path-params}}
    // Extract path parameters
    {{#each path-params}}
    {{name}} := c.Param("{{name}}")
    {{#if type != "string"}}
    {{name}}Parsed, err := parse{{type|capitalize}}({{name}})
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid {{name}}"})
        return
    }
    {{/if}}
    {{/each}}
    {{/if}}

    {{#if http-method == "POST" || http-method == "PUT" || http-method == "PATCH"}}
    // Parse request body
    var req {{handler}}Request
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request format", "details": err.Error()})
        return
    }
    {{/if}}

    {{#if query-params}}
    // Extract query parameters
    {{#each query-params}}
    {{name}} := c.Query("{{name}}")
    {{/each}}
    {{/if}}

    {{#if auth != "none"}}
    // Get authenticated user from context
    userID, exists := c.Get("userID")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
        return
    }
    {{/if}}

    {{#if validation == "strict"}}
    // Validate request
    if err := h.validator.Struct(req); err != nil {
        c.JSON(http.StatusUnprocessableEntity, gin.H{
            "error": "validation failed",
            "details": formatValidationErrors(err),
        })
        return
    }

    // Custom validation
    if err := h.validate{{handler}}Request(req); err != nil {
        c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
        return
    }
    {{/if}}

    {{#if cache != "none"}}
    // Check cache
    cacheKey := fmt.Sprintf("{{cache-key-pattern}}", {{cache-key-params}})
    if cached, err := h.cache.Get(c.Request.Context(), cacheKey); err == nil {
        var response {{handler}}Response
        if err := json.Unmarshal(cached, &response); err == nil {
            c.Header("X-Cache", "HIT")
            c.JSON(http.StatusOK, response)
            return
        }
    }
    {{/if}}

    // Call service layer
    result, err := h.service.{{handler}}(c.Request.Context(), {{service-params}})
    if err != nil {
        h.handleError(c, err)
        return
    }

    {{#if cache != "none"}}
    // Update cache
    if data, err := json.Marshal(result); err == nil {
        h.cache.Set(c.Request.Context(), cacheKey, data, {{cache-ttl}})
    }
    {{/if}}

    // Return response
    c.JSON(http.StatusOK, result)
}

// handleError maps domain errors to HTTP errors
func (h *{{handler}}Handler) handleError(c *gin.Context, err error) {
    switch {
    case errors.Is(err, domain.ErrNotFound):
        c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
    case errors.Is(err, domain.ErrUnauthorized):
        c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
    case errors.Is(err, domain.ErrValidation):
        c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
    case errors.Is(err, domain.ErrConflict):
        c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
    default:
        h.logger.Error("internal server error", "error", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
    }
}
{{/if}}
```

### Request/Response Schemas
```{{language}}
{{#if language == "go"}}
// {{handler}}Request represents the request payload for {{endpoint}}
type {{handler}}Request struct {
    {{#each request-fields}}
    {{name}} {{type}} `json:"{{json-name}}" binding:"{{binding-rules}}" example:"{{example}}"`
    {{/each}}
}

// {{handler}}Response represents the response payload for {{endpoint}}
type {{handler}}Response struct {
    {{#each response-fields}}
    {{name}} {{type}} `json:"{{json-name}}" example:"{{example}}"`
    {{/each}}
}

// ErrorResponse represents an error response
type ErrorResponse struct {
    Error   string      `json:"error"`
    Details interface{} `json:"details,omitempty"`
}
{{/if}}
```

### Validation Logic (if validation=strict)
```{{language}}
{{#if language == "go"}}
func (h *{{handler}}Handler) validate{{handler}}Request(req {{handler}}Request) error {
    {{#each custom-validations}}
    // {{description}}
    if {{condition}} {
        return errors.New("{{error-message}}")
    }
    {{/each}}

    return nil
}

func formatValidationErrors(err error) []string {
    var errors []string
    for _, err := range err.(validator.ValidationErrors) {
        errors = append(errors, fmt.Sprintf("%s: %s", err.Field(), err.Tag()))
    }
    return errors
}
{{/if}}
```

### Middleware Configuration

{{#if middleware.cors}}
```{{language}}
{{#if language == "go"}}
// CORS middleware
func CORSMiddleware() gin.HandlerFunc {
    return cors.New(cors.Config{
        AllowOrigins:     []string{"{{allow-origins}}"},
        AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
        AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Request-ID"},
        ExposeHeaders:    []string{"Content-Length", "X-Request-ID"},
        AllowCredentials: true,
        MaxAge:           12 * time.Hour,
    })
}
{{/if}}
```
{{/if}}

{{#if rate-limit}}
```{{language}}
{{#if language == "go"}}
// Rate limiting middleware
func RateLimitMiddleware() gin.HandlerFunc {
    limiter := rate.NewLimiter(rate.Limit({{rate-limit-rps}}), {{rate-limit-burst}})

    return func(c *gin.Context) {
        if !limiter.Allow() {
            c.JSON(http.StatusTooManyRequests, gin.H{
                "error": "rate limit exceeded",
                "retry_after": "1s",
            })
            c.Abort()
            return
        }
        c.Next()
    }
}
{{/if}}
```
{{/if}}

{{#if middleware.logging}}
```{{language}}
{{#if language == "go"}}
// Request logging middleware
func LoggingMiddleware(logger *slog.Logger) gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        path := c.Request.URL.Path
        requestID := c.GetHeader("X-Request-ID")
        if requestID == "" {
            requestID = uuid.New().String()
            c.Header("X-Request-ID", requestID)
        }

        // Set request ID in context
        c.Set("request_id", requestID)

        logger.Info("request started",
            "request_id", requestID,
            "method", c.Request.Method,
            "path", path,
            "client_ip", c.ClientIP(),
        )

        c.Next()

        duration := time.Since(start)
        statusCode := c.Writer.Status()

        logger.Info("request completed",
            "request_id", requestID,
            "method", c.Request.Method,
            "path", path,
            "status", statusCode,
            "duration_ms", duration.Milliseconds(),
        )
    }
}
{{/if}}
```
{{/if}}

{{#if middleware.metrics}}
```{{language}}
{{#if language == "go"}}
// Metrics middleware
var (
    httpRequestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total number of HTTP requests",
        },
        []string{"method", "endpoint", "status"},
    )

    httpRequestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "http_request_duration_seconds",
            Help: "HTTP request duration in seconds",
            Buckets: prometheus.DefBuckets,
        },
        []string{"method", "endpoint", "status"},
    )
)

func MetricsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        path := c.FullPath()

        c.Next()

        duration := time.Since(start)
        status := fmt.Sprintf("%d", c.Writer.Status())

        httpRequestsTotal.WithLabelValues(c.Request.Method, path, status).Inc()
        httpRequestDuration.WithLabelValues(c.Request.Method, path, status).Observe(duration.Seconds())
    }
}
{{/if}}
```
{{/if}}

{{#if auth != "none"}}
### Authentication Middleware
```{{language}}
{{#if language == "go"}}
{{#if auth == "jwt"}}
// JWT authentication middleware
func AuthJWT() gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
            c.Abort()
            return
        }

        tokenString := strings.TrimPrefix(authHeader, "Bearer ")
        if tokenString == authHeader {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization format"})
            c.Abort()
            return
        }

        claims, err := validateJWT(tokenString)
        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
            c.Abort()
            return
        }

        // Set user information in context
        c.Set("userID", claims.UserID)
        c.Set("roles", claims.Roles)

        c.Next()
    }
}
{{/if}}

{{#if auth == "api-key"}}
// API key authentication middleware
func AuthAPIKey(keyStore KeyStore) gin.HandlerFunc {
    return func(c *gin.Context) {
        apiKey := c.GetHeader("X-API-Key")
        if apiKey == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "missing API key"})
            c.Abort()
            return
        }

        user, err := keyStore.ValidateKey(c.Request.Context(), apiKey)
        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid API key"})
            c.Abort()
            return
        }

        c.Set("userID", user.ID)
        c.Next()
    }
}
{{/if}}
{{/if}}
```
{{/if}}

## OpenAPI Specification
```yaml
{{endpoint-path}}:
  {{http-method|lower}}:
    summary: {{summary}}
    description: {{description}}
    tags:
      - {{tags}}
    {{#if auth != "none"}}
    security:
      - {{auth}}: []
    {{/if}}
    parameters:
      {{#each path-params}}
      - name: {{name}}
        in: path
        required: true
        schema:
          type: {{type}}
        description: {{description}}
      {{/each}}
      {{#each query-params}}
      - name: {{name}}
        in: query
        required: {{required}}
        schema:
          type: {{type}}
        description: {{description}}
      {{/each}}
    {{#if http-method == "POST" || http-method == "PUT" || http-method == "PATCH"}}
    requestBody:
      required: true
      content:
        application/json:
          schema:
            $ref: '#/components/schemas/{{handler}}Request'
    {{/if}}
    responses:
      '200':
        description: Successful response
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/{{handler}}Response'
      '400':
        description: Bad request
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/ErrorResponse'
      '401':
        description: Unauthorized
      '404':
        description: Not found
      '500':
        description: Internal server error

components:
  schemas:
    {{handler}}Request:
      type: object
      required:
        {{#each required-fields}}
        - {{name}}
        {{/each}}
      properties:
        {{#each request-fields}}
        {{name}}:
          type: {{openapi-type}}
          {{#if description}}description: {{description}}{{/if}}
          {{#if example}}example: {{example}}{{/if}}
        {{/each}}

    {{handler}}Response:
      type: object
      properties:
        {{#each response-fields}}
        {{name}}:
          type: {{openapi-type}}
          {{#if description}}description: {{description}}{{/if}}
        {{/each}}
```

## Integration Tests
```{{language}}
{{#if language == "go"}}
func TestAPI_{{handler}}_Success(t *testing.T) {
    // Setup
    router := setupTestRouter()

    {{#if http-method == "POST" || http-method == "PUT" || http-method == "PATCH"}}
    // Prepare request
    reqBody := {{handler}}Request{
        {{#each request-fields}}
        {{name}}: {{test-value}},
        {{/each}}
    }
    body, _ := json.Marshal(reqBody)
    {{else}}
    body := []byte("")
    {{/if}}

    // Create request
    req := httptest.NewRequest("{{http-method}}", "{{path}}", bytes.NewBuffer(body))
    req.Header.Set("Content-Type", "application/json")
    {{#if auth != "none"}}
    req.Header.Set("Authorization", "Bearer "+testToken)
    {{/if}}

    // Execute request
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)

    // Assert
    assert.Equal(t, http.StatusOK, w.Code)

    var response {{handler}}Response
    err := json.Unmarshal(w.Body.Bytes(), &response)
    require.NoError(t, err)

    // Validate response
    {{#each response-assertions}}
    assert.{{assertion-type}}(t, {{expected}}, response.{{field}})
    {{/each}}
}

func TestAPI_{{handler}}_ValidationError(t *testing.T) {
    // Test validation errors
}

func TestAPI_{{handler}}_Unauthorized(t *testing.T) {
    // Test unauthorized access
}
{{/if}}
```

## Curl Examples
```bash
# {{summary}}
curl -X {{http-method}} \
  '{{base-url}}{{path}}' \
  {{#if auth != "none"}}
  -H 'Authorization: Bearer YOUR_TOKEN' \
  {{/if}}
  -H 'Content-Type: application/json' \
  {{#if http-method == "POST" || http-method == "PUT" || http-method == "PATCH"}}
  -d '{
    {{#each request-fields}}
    "{{json-name}}": {{example-value}}{{#unless @last}},{{/unless}}
    {{/each}}
  }'
  {{/if}}
```

## Performance Considerations
- {{#each performance-tips}}
- {{tip}}
{{/each}}
{{#if cache != "none"}}
- Caching enabled with TTL: {{cache-ttl}}
{{/if}}
{{#if rate-limit}}
- Rate limit: {{rate-limit-rps}} requests/second
{{/if}}
