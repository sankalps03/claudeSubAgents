# Go Coding Rules for /gen-api Command

**Purpose**: Rules for generating Go API endpoints (HTTP/gRPC) following Go conventions and best practices.

**Base Rules**: This file extends [go-coding-rules.md](./go-coding-rules.md). All base rules apply.

---

## Command-Specific Rules

### Section 1: HTTP Handler Rules

#### RULE-API-001: Handler MUST accept context.Context as first parameter

**Enforcement**: All handlers must have ctx context.Context as first parameter

**CORRECT**:
```go
// HTTP handler method
func (h *TicketHandler) CreateTicket(ctx context.Context, req *CreateTicketRequest) (*CreateTicketResponse, error) {
    // Use ctx for downstream calls
    ticket, err := h.service.Create(ctx, req.Title, req.Description)
    if err != nil {
        return nil, fmt.Errorf("creating ticket: %w", err)
    }
    return &CreateTicketResponse{Ticket: ticket}, nil
}

// Gin handler wrapper
func (h *TicketHandler) CreateTicketGin(c *gin.Context) {
    var req CreateTicketRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    resp, err := h.CreateTicket(c.Request.Context(), &req)
    if err != nil {
        h.handleError(c, err)
        return
    }

    c.JSON(http.StatusCreated, resp)
}
```

**WRONG**:
```go
// WRONG: No context parameter
func (h *TicketHandler) CreateTicket(req *CreateTicketRequest) (*CreateTicketResponse, error) {
    // ✗ Cannot propagate cancellation or deadlines
    ticket, err := h.service.Create(req.Title, req.Description)
    return &CreateTicketResponse{Ticket: ticket}, err
}
```

**Why**: Context propagates cancellation, deadlines, and request-scoped values through call chain.

---

#### RULE-API-002: Use standard HTTP status codes

**Enforcement**: Map errors to appropriate HTTP status codes

**Status Code Mapping**:
```go
// File: internal/adapters/primary/http/errors.go
package http

import (
    "errors"
    "net/http"

    "yourproject/internal/domain"
)

// ErrorResponse represents an error response
type ErrorResponse struct {
    Error   string            `json:"error"`
    Code    string            `json:"code,omitempty"`
    Details map[string]string `json:"details,omitempty"`
}

// StatusCodeFromError maps domain errors to HTTP status codes
func StatusCodeFromError(err error) int {
    switch {
    case errors.Is(err, domain.ErrNotFound):
        return http.StatusNotFound  // 404
    case errors.Is(err, domain.ErrAlreadyExists):
        return http.StatusConflict  // 409
    case errors.Is(err, domain.ErrInvalidInput):
        return http.StatusBadRequest  // 400
    case errors.Is(err, domain.ErrUnauthorized):
        return http.StatusUnauthorized  // 401
    case errors.Is(err, domain.ErrForbidden):
        return http.StatusForbidden  // 403
    case errors.Is(err, domain.ErrValidation):
        return http.StatusUnprocessableEntity  // 422
    default:
        return http.StatusInternalServerError  // 500
    }
}
```

**CORRECT Usage**:
```go
func (h *TicketHandler) GetTicket(c *gin.Context) {
    id := c.Param("id")

    ticket, err := h.service.GetByID(c.Request.Context(), id)
    if err != nil {
        statusCode := StatusCodeFromError(err)
        c.JSON(statusCode, ErrorResponse{Error: err.Error()})
        return
    }

    c.JSON(http.StatusOK, ticket)
}
```

**WRONG**:
```go
func (h *TicketHandler) GetTicket(c *gin.Context) {
    id := c.Param("id")

    ticket, err := h.service.GetByID(c.Request.Context(), id)
    if err != nil {
        // WRONG: Always returns 500 for all errors
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, ticket)
}
```

**Why**: Proper HTTP status codes enable clients to handle errors appropriately.

---

#### RULE-API-003: Request/response structs MUST have JSON tags

**Enforcement**: All exported fields in request/response structs have json tags

**CORRECT**:
```go
type CreateTicketRequest struct {
    Title       string   `json:"title" binding:"required,min=1,max=200"`
    Description string   `json:"description" binding:"required,min=1"`
    Priority    string   `json:"priority" binding:"required,oneof=low medium high critical"`
    AssigneeID  string   `json:"assignee_id,omitempty"`
    Tags        []string `json:"tags,omitempty"`
}

type TicketResponse struct {
    ID          string    `json:"id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
    Status      string    `json:"status"`
    Priority    string    `json:"priority"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}
```

**WRONG**:
```go
// WRONG: No JSON tags
type CreateTicketRequest struct {
    Title       string    // ✗ No json tag
    Description string    // ✗ No json tag
    Priority    string    // ✗ No json tag
}

// WRONG: Inconsistent naming
type TicketResponse struct {
    ID        string `json:"ID"`          // ✗ Should be lowercase "id"
    Title     string `json:"ticket_title"` // ✗ Inconsistent with field name
    CreatedAt time.Time                    // ✗ Missing json tag
}
```

**Why**: JSON tags control serialization. Snake_case is standard for JSON APIs.

---

#### RULE-API-004: Validate input before processing

**Enforcement**: Use validation library (e.g., validator) for struct validation

**CORRECT**:
```go
import "github.com/go-playground/validator/v10"

var validate = validator.New()

type CreateTicketRequest struct {
    Title       string   `json:"title" validate:"required,min=1,max=200"`
    Description string   `json:"description" validate:"required,min=1,max=5000"`
    Priority    string   `json:"priority" validate:"required,oneof=low medium high critical"`
    AssigneeID  string   `json:"assignee_id" validate:"omitempty,uuid4"`
    Tags        []string `json:"tags" validate:"omitempty,dive,min=1,max=50"`
}

func (h *TicketHandler) CreateTicket(c *gin.Context) {
    var req CreateTicketRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{
            Error: "Invalid JSON",
            Details: map[string]string{"parse_error": err.Error()},
        })
        return
    }

    // Validate struct
    if err := validate.Struct(req); err != nil {
        validationErrors := make(map[string]string)
        for _, err := range err.(validator.ValidationErrors) {
            field := err.Field()
            validationErrors[field] = fmt.Sprintf("Validation failed on '%s' tag", err.Tag())
        }
        c.JSON(http.StatusUnprocessableEntity, ErrorResponse{
            Error:   "Validation failed",
            Details: validationErrors,
        })
        return
    }

    // Process request
    resp, err := h.service.CreateTicket(c.Request.Context(), &req)
    if err != nil {
        h.handleError(c, err)
        return
    }

    c.JSON(http.StatusCreated, resp)
}
```

**WRONG**:
```go
func (h *TicketHandler) CreateTicket(c *gin.Context) {
    var req CreateTicketRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // WRONG: No validation, passes invalid data to service
    resp, err := h.service.CreateTicket(c.Request.Context(), &req)
    // ...
}
```

**Why**: Input validation prevents invalid data from reaching business logic. Fail fast at API boundary.

---

#### RULE-API-005: Use structured logging with request context

**Enforcement**: Log with structured fields, include request ID

**CORRECT**:
```go
import (
    "log/slog"
    "github.com/google/uuid"
)

// Middleware to add request ID
func RequestIDMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        requestID := c.GetHeader("X-Request-ID")
        if requestID == "" {
            requestID = uuid.New().String()
        }
        c.Set("request_id", requestID)
        c.Header("X-Request-ID", requestID)
        c.Next()
    }
}

func (h *TicketHandler) CreateTicket(c *gin.Context) {
    requestID, _ := c.Get("request_id")

    slog.InfoContext(c.Request.Context(), "Creating ticket",
        "request_id", requestID,
        "path", c.Request.URL.Path,
        "method", c.Request.Method,
    )

    var req CreateTicketRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        slog.ErrorContext(c.Request.Context(), "Invalid request",
            "request_id", requestID,
            "error", err,
        )
        c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
        return
    }

    resp, err := h.service.CreateTicket(c.Request.Context(), &req)
    if err != nil {
        slog.ErrorContext(c.Request.Context(), "Failed to create ticket",
            "request_id", requestID,
            "error", err,
        )
        h.handleError(c, err)
        return
    }

    slog.InfoContext(c.Request.Context(), "Ticket created successfully",
        "request_id", requestID,
        "ticket_id", resp.Ticket.ID,
    )

    c.JSON(http.StatusCreated, resp)
}
```

**WRONG**:
```go
import "log"

func (h *TicketHandler) CreateTicket(c *gin.Context) {
    log.Println("Creating ticket")  // ✗ No context, unstructured

    var req CreateTicketRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        log.Println("Error:", err)  // ✗ No request ID, hard to trace
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    // ...
}
```

**Why**: Structured logging with request ID enables distributed tracing and debugging.

---

### Section 2: Routing Rules

#### RULE-API-006: Group related routes

**Enforcement**: Use route groups for versioning and resource grouping

**CORRECT**:
```go
func SetupRoutes(r *gin.Engine, handlers *Handlers) {
    // API versioning
    v1 := r.Group("/api/v1")
    {
        // Public routes
        public := v1.Group("/public")
        {
            public.GET("/health", handlers.Health.Check)
            public.GET("/ready", handlers.Health.Ready)
        }

        // Authenticated routes
        auth := v1.Group("")
        auth.Use(AuthMiddleware())
        {
            // Ticket resources
            tickets := auth.Group("/tickets")
            {
                tickets.POST("", handlers.Ticket.Create)
                tickets.GET("", handlers.Ticket.List)
                tickets.GET("/:id", handlers.Ticket.GetByID)
                tickets.PUT("/:id", handlers.Ticket.Update)
                tickets.DELETE("/:id", handlers.Ticket.Delete)

                // Nested resources
                tickets.POST("/:id/comments", handlers.Comment.Create)
                tickets.GET("/:id/comments", handlers.Comment.List)
            }

            // User resources
            users := auth.Group("/users")
            {
                users.GET("/me", handlers.User.GetCurrent)
                users.PUT("/me", handlers.User.UpdateCurrent)
            }
        }
    }
}
```

**WRONG**:
```go
func SetupRoutes(r *gin.Engine, handlers *Handlers) {
    // WRONG: Flat structure, no grouping
    r.GET("/health", handlers.Health.Check)
    r.POST("/tickets", handlers.Ticket.Create)
    r.GET("/tickets", handlers.Ticket.List)
    r.GET("/tickets/:id", handlers.Ticket.GetByID)
    r.GET("/users/me", handlers.User.GetCurrent)
    // ✗ No versioning, no auth middleware grouping
}
```

**Why**: Route groups organize endpoints logically, enable middleware application, support versioning.

---

#### RULE-API-007: Use RESTful conventions for HTTP APIs

**Enforcement**: Follow REST principles for resource naming and HTTP methods

**RESTful Mapping**:
```go
// Resource: tickets

// CREATE - POST /tickets
func (h *TicketHandler) Create(c *gin.Context) {
    // Returns 201 Created with Location header
    c.Header("Location", fmt.Sprintf("/api/v1/tickets/%s", ticket.ID))
    c.JSON(http.StatusCreated, ticket)
}

// READ (list) - GET /tickets
func (h *TicketHandler) List(c *gin.Context) {
    // Returns 200 OK with array
    c.JSON(http.StatusOK, tickets)
}

// READ (single) - GET /tickets/:id
func (h *TicketHandler) GetByID(c *gin.Context) {
    // Returns 200 OK or 404 Not Found
    c.JSON(http.StatusOK, ticket)
}

// UPDATE (full) - PUT /tickets/:id
func (h *TicketHandler) Update(c *gin.Context) {
    // Returns 200 OK or 204 No Content
    c.JSON(http.StatusOK, ticket)
}

// UPDATE (partial) - PATCH /tickets/:id
func (h *TicketHandler) Patch(c *gin.Context) {
    // Returns 200 OK
    c.JSON(http.StatusOK, ticket)
}

// DELETE - DELETE /tickets/:id
func (h *TicketHandler) Delete(c *gin.Context) {
    // Returns 204 No Content or 200 OK
    c.Status(http.StatusNoContent)
}
```

**WRONG**:
```go
// WRONG: Non-RESTful endpoint design
r.POST("/createTicket", handler.CreateTicket)      // ✗ Use POST /tickets
r.GET("/getTicket/:id", handler.GetTicket)         // ✗ Use GET /tickets/:id
r.POST("/updateTicket/:id", handler.UpdateTicket)  // ✗ Use PUT /tickets/:id
r.GET("/deleteTicket/:id", handler.DeleteTicket)   // ✗ Use DELETE /tickets/:id
```

**Why**: RESTful conventions make APIs predictable and consistent with industry standards.

---

### Section 3: Middleware Rules

#### RULE-API-008: Middleware MUST call c.Next()

**Enforcement**: All middleware must call c.Next() to continue chain

**CORRECT**:
```go
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token == "" {
            c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{
                Error: "Missing authorization token",
            })
            return  // Abort, don't call Next()
        }

        userID, err := validateToken(token)
        if err != nil {
            c.AbortWithStatusJSON(http.StatusUnauthorized, ErrorResponse{
                Error: "Invalid token",
            })
            return  // Abort, don't call Next()
        }

        // Set user context
        c.Set("user_id", userID)

        // Continue to next middleware/handler
        c.Next()

        // Code here runs after handler (cleanup, logging)
    }
}
```

**WRONG**:
```go
func AuthMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing token"})
            // ✗ WRONG: Didn't call c.Abort(), handler will still run
        }

        userID, _ := validateToken(token)
        c.Set("user_id", userID)

        // ✗ WRONG: Missing c.Next(), subsequent middleware won't run
    }
}
```

**Why**: Middleware chain requires explicit continuation or abortion.

---

#### RULE-API-009: Apply middleware in correct order

**Enforcement**: Middleware order: Recovery → CORS → RequestID → Logging → Auth → RateLimit → Handler

**CORRECT**:
```go
func SetupMiddleware(r *gin.Engine) {
    // 1. Recovery - catch panics first
    r.Use(gin.Recovery())

    // 2. CORS - handle preflight requests early
    r.Use(CORSMiddleware())

    // 3. Request ID - generate ID for tracking
    r.Use(RequestIDMiddleware())

    // 4. Logging - log all requests
    r.Use(LoggingMiddleware())

    // 5. Metrics - collect metrics
    r.Use(MetricsMiddleware())

    // Auth and rate limiting applied per route group
}

func SetupRoutes(r *gin.Engine) {
    api := r.Group("/api/v1")

    // Public routes - no auth
    public := api.Group("/public")
    public.GET("/health", healthHandler)

    // Protected routes - auth required
    protected := api.Group("")
    protected.Use(AuthMiddleware())      // 6. Auth after logging
    protected.Use(RateLimitMiddleware()) // 7. Rate limit authenticated users
    protected.POST("/tickets", createTicket)
}
```

**WRONG**:
```go
func SetupMiddleware(r *gin.Engine) {
    // WRONG ORDER:
    r.Use(AuthMiddleware())      // ✗ Auth before recovery (panics won't be caught)
    r.Use(LoggingMiddleware())   // ✗ Logging after auth (won't log auth failures)
    r.Use(RequestIDMiddleware()) // ✗ Request ID after logging (logs missing ID)
    r.Use(gin.Recovery())        // ✗ Recovery last (won't catch middleware panics)
}
```

**Why**: Middleware order determines execution flow. Recovery first, auth after logging.

---

### Section 4: Error Handling Rules

#### RULE-API-010: Centralize error handling

**Enforcement**: Use error handler middleware or helper function

**CORRECT**:
```go
// File: internal/adapters/primary/http/errors.go
package http

import (
    "errors"
    "log/slog"
    "net/http"

    "github.com/gin-gonic/gin"
    "yourproject/internal/domain"
)

type ErrorResponse struct {
    Error      string            `json:"error"`
    Code       string            `json:"code,omitempty"`
    Details    map[string]string `json:"details,omitempty"`
    RequestID  string            `json:"request_id,omitempty"`
    StatusCode int               `json:"-"`
}

// HandleError centralizes error handling
func HandleError(c *gin.Context, err error) {
    requestID, _ := c.Get("request_id")

    var response ErrorResponse
    response.RequestID = requestID.(string)

    switch {
    case errors.Is(err, domain.ErrNotFound):
        response.StatusCode = http.StatusNotFound
        response.Error = "Resource not found"
        response.Code = "NOT_FOUND"

    case errors.Is(err, domain.ErrAlreadyExists):
        response.StatusCode = http.StatusConflict
        response.Error = "Resource already exists"
        response.Code = "ALREADY_EXISTS"

    case errors.Is(err, domain.ErrInvalidInput):
        response.StatusCode = http.StatusBadRequest
        response.Error = err.Error()
        response.Code = "INVALID_INPUT"

    case errors.Is(err, domain.ErrValidation):
        response.StatusCode = http.StatusUnprocessableEntity
        response.Error = err.Error()
        response.Code = "VALIDATION_FAILED"

    default:
        // Don't expose internal errors to client
        slog.ErrorContext(c.Request.Context(), "Internal error",
            "request_id", requestID,
            "error", err,
        )
        response.StatusCode = http.StatusInternalServerError
        response.Error = "Internal server error"
        response.Code = "INTERNAL_ERROR"
    }

    c.JSON(response.StatusCode, response)
}

// Usage in handler
func (h *TicketHandler) GetByID(c *gin.Context) {
    id := c.Param("id")

    ticket, err := h.service.GetByID(c.Request.Context(), id)
    if err != nil {
        HandleError(c, err)  // Centralized error handling
        return
    }

    c.JSON(http.StatusOK, ticket)
}
```

**WRONG**:
```go
func (h *TicketHandler) GetByID(c *gin.Context) {
    id := c.Param("id")

    ticket, err := h.service.GetByID(c.Request.Context(), id)
    if err != nil {
        // WRONG: Duplicated error handling in each handler
        if err == domain.ErrNotFound {
            c.JSON(http.StatusNotFound, gin.H{"error": "Not found"})
        } else if err == domain.ErrInvalidInput {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        } else {
            // ✗ Exposing internal error to client
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        }
        return
    }

    c.JSON(http.StatusOK, ticket)
}
```

**Why**: Centralized error handling ensures consistency, prevents internal error exposure.

---

#### RULE-API-011: Never expose internal errors in responses

**Enforcement**: Log internal errors, return generic message to client

**CORRECT**:
```go
func (h *TicketHandler) Create(c *gin.Context) {
    var req CreateTicketRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{
            Error: "Invalid request format",  // ✓ Generic message
            Code:  "INVALID_REQUEST",
        })
        return
    }

    ticket, err := h.service.Create(c.Request.Context(), &req)
    if err != nil {
        // Log internal details
        slog.ErrorContext(c.Request.Context(), "Failed to create ticket",
            "error", err,
            "stack", fmt.Sprintf("%+v", err),  // Full error stack in logs
        )

        // Return generic message to client
        c.JSON(http.StatusInternalServerError, ErrorResponse{
            Error: "Failed to create ticket",  // ✓ No internal details
            Code:  "CREATE_FAILED",
        })
        return
    }

    c.JSON(http.StatusCreated, ticket)
}
```

**WRONG**:
```go
func (h *TicketHandler) Create(c *gin.Context) {
    ticket, err := h.service.Create(c.Request.Context(), &req)
    if err != nil {
        // ✗ WRONG: Exposing internal error details
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": err.Error(),  // May expose "database connection failed", SQL queries, etc.
        })
        return
    }
}
```

**Why**: Internal errors may expose system architecture, database details, or credentials.

---

### Section 5: Response Rules

#### RULE-API-012: Include metadata in list responses

**Enforcement**: List endpoints return pagination metadata

**CORRECT**:
```go
type ListTicketsResponse struct {
    Data       []*TicketResponse `json:"data"`
    Pagination PaginationMeta    `json:"pagination"`
}

type PaginationMeta struct {
    Page       int `json:"page"`
    PageSize   int `json:"page_size"`
    TotalPages int `json:"total_pages"`
    TotalCount int `json:"total_count"`
    HasNext    bool `json:"has_next"`
    HasPrev    bool `json:"has_prev"`
}

func (h *TicketHandler) List(c *gin.Context) {
    page := getIntParam(c, "page", 1)
    pageSize := getIntParam(c, "page_size", 20)

    tickets, totalCount, err := h.service.List(c.Request.Context(), page, pageSize)
    if err != nil {
        HandleError(c, err)
        return
    }

    totalPages := (totalCount + pageSize - 1) / pageSize

    response := ListTicketsResponse{
        Data: tickets,
        Pagination: PaginationMeta{
            Page:       page,
            PageSize:   pageSize,
            TotalPages: totalPages,
            TotalCount: totalCount,
            HasNext:    page < totalPages,
            HasPrev:    page > 1,
        },
    }

    c.JSON(http.StatusOK, response)
}
```

**WRONG**:
```go
func (h *TicketHandler) List(c *gin.Context) {
    tickets, _, err := h.service.List(c.Request.Context(), 1, 20)
    if err != nil {
        HandleError(c, err)
        return
    }

    // ✗ WRONG: Just returning array, no pagination info
    c.JSON(http.StatusOK, tickets)
}
```

**Why**: Clients need pagination metadata to navigate through results.

---

#### RULE-API-013: Use appropriate response for create operations

**Enforcement**: POST returns 201 Created with Location header

**CORRECT**:
```go
func (h *TicketHandler) Create(c *gin.Context) {
    var req CreateTicketRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
        return
    }

    ticket, err := h.service.Create(c.Request.Context(), &req)
    if err != nil {
        HandleError(c, err)
        return
    }

    // Set Location header pointing to created resource
    location := fmt.Sprintf("/api/v1/tickets/%s", ticket.ID)
    c.Header("Location", location)

    // Return 201 Created with created resource
    c.JSON(http.StatusCreated, TicketResponse{
        ID:          ticket.ID,
        Title:       ticket.Title,
        Description: ticket.Description,
        Status:      ticket.Status,
        CreatedAt:   ticket.CreatedAt,
    })
}
```

**WRONG**:
```go
func (h *TicketHandler) Create(c *gin.Context) {
    ticket, err := h.service.Create(c.Request.Context(), &req)
    if err != nil {
        HandleError(c, err)
        return
    }

    // ✗ WRONG: Returns 200 OK instead of 201 Created
    c.JSON(http.StatusOK, ticket)
    // ✗ Missing Location header
}
```

**Why**: 201 Created and Location header are REST conventions for resource creation.

---

### Section 6: Testing Rules

#### RULE-API-014: Write table-driven handler tests

**Enforcement**: Test handlers with multiple scenarios in table format

**CORRECT**:
```go
func TestTicketHandler_Create(t *testing.T) {
    tests := []struct {
        name           string
        requestBody    interface{}
        mockSetup      func(*mocks.TicketService)
        expectedStatus int
        expectedBody   string
    }{
        {
            name: "success - valid request",
            requestBody: CreateTicketRequest{
                Title:       "Test ticket",
                Description: "Test description",
                Priority:    "high",
            },
            mockSetup: func(m *mocks.TicketService) {
                m.On("Create", mock.Anything, mock.Anything).
                    Return(&domain.Ticket{
                        ID:          "ticket-123",
                        Title:       "Test ticket",
                        Description: "Test description",
                    }, nil)
            },
            expectedStatus: http.StatusCreated,
            expectedBody:   `"id":"ticket-123"`,
        },
        {
            name: "error - missing title",
            requestBody: CreateTicketRequest{
                Description: "Test description",
                Priority:    "high",
            },
            mockSetup:      func(m *mocks.TicketService) {},
            expectedStatus: http.StatusUnprocessableEntity,
            expectedBody:   `"error":"Validation failed"`,
        },
        {
            name: "error - service failure",
            requestBody: CreateTicketRequest{
                Title:       "Test ticket",
                Description: "Test description",
                Priority:    "high",
            },
            mockSetup: func(m *mocks.TicketService) {
                m.On("Create", mock.Anything, mock.Anything).
                    Return(nil, domain.ErrInvalidInput)
            },
            expectedStatus: http.StatusBadRequest,
            expectedBody:   `"error"`,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Setup
            mockService := new(mocks.TicketService)
            tt.mockSetup(mockService)

            handler := NewTicketHandler(mockService)

            // Create request
            body, _ := json.Marshal(tt.requestBody)
            req := httptest.NewRequest(http.MethodPost, "/tickets", bytes.NewBuffer(body))
            req.Header.Set("Content-Type", "application/json")
            w := httptest.NewRecorder()

            // Setup Gin
            gin.SetMode(gin.TestMode)
            router := gin.New()
            router.POST("/tickets", handler.Create)

            // Execute
            router.ServeHTTP(w, req)

            // Assert
            assert.Equal(t, tt.expectedStatus, w.Code)
            assert.Contains(t, w.Body.String(), tt.expectedBody)

            mockService.AssertExpectations(t)
        })
    }
}
```

**WRONG**:
```go
func TestTicketHandler_Create(t *testing.T) {
    // ✗ WRONG: Separate test for each scenario (verbose, duplicated setup)
    mockService := new(mocks.TicketService)
    handler := NewTicketHandler(mockService)

    // Test success case
    mockService.On("Create", mock.Anything, mock.Anything).Return(&domain.Ticket{}, nil)
    req := httptest.NewRequest(http.MethodPost, "/tickets", bytes.NewBuffer(validBody))
    w := httptest.NewRecorder()
    handler.Create(w, req)
    assert.Equal(t, 201, w.Code)
}

func TestTicketHandler_Create_ValidationError(t *testing.T) {
    // ✗ Duplicated setup
    mockService := new(mocks.TicketService)
    handler := NewTicketHandler(mockService)
    // ...
}
```

**Why**: Table-driven tests reduce duplication, improve readability, ensure comprehensive coverage.

---

#### RULE-API-015: Test HTTP contract separately

**Enforcement**: Write contract tests validating request/response schemas

**CORRECT**:
```go
// File: tests/contract/ticket_api_test.go
// +build contract

package contract

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/xeipuuv/gojsonschema"
)

const createTicketRequestSchema = `{
    "type": "object",
    "required": ["title", "description", "priority"],
    "properties": {
        "title": {"type": "string", "minLength": 1, "maxLength": 200},
        "description": {"type": "string", "minLength": 1, "maxLength": 5000},
        "priority": {"type": "string", "enum": ["low", "medium", "high", "critical"]},
        "assignee_id": {"type": "string", "format": "uuid"}
    }
}`

const createTicketResponseSchema = `{
    "type": "object",
    "required": ["id", "title", "description", "status", "created_at"],
    "properties": {
        "id": {"type": "string"},
        "title": {"type": "string"},
        "description": {"type": "string"},
        "status": {"type": "string"},
        "created_at": {"type": "string", "format": "date-time"}
    }
}`

func TestCreateTicketContract(t *testing.T) {
    // Start test server
    server := setupTestServer()
    defer server.Close()

    // Valid request
    reqBody := `{
        "title": "Test ticket",
        "description": "Test description",
        "priority": "high"
    }`

    req, _ := http.NewRequest("POST", server.URL+"/api/v1/tickets", strings.NewReader(reqBody))
    req.Header.Set("Content-Type", "application/json")

    resp, err := http.DefaultClient.Do(req)
    require.NoError(t, err)
    defer resp.Body.Close()

    // Validate response status
    assert.Equal(t, http.StatusCreated, resp.StatusCode)

    // Validate response schema
    var responseBody map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&responseBody)

    schemaLoader := gojsonschema.NewStringLoader(createTicketResponseSchema)
    documentLoader := gojsonschema.NewGoLoader(responseBody)

    result, err := gojsonschema.Validate(schemaLoader, documentLoader)
    require.NoError(t, err)

    if !result.Valid() {
        t.Errorf("Response schema validation failed:")
        for _, err := range result.Errors() {
            t.Errorf("- %s", err)
        }
    }
}
```

**Why**: Contract tests ensure API adheres to defined schemas, catch breaking changes.

---

## Enforcement Checklist for /gen-api

Before returning generated API code, verify:

- [ ] **API-001**: Handlers accept context.Context as first parameter
- [ ] **API-002**: Standard HTTP status codes used
- [ ] **API-003**: Request/response structs have JSON tags (snake_case)
- [ ] **API-004**: Input validation before processing
- [ ] **API-005**: Structured logging with request ID
- [ ] **API-006**: Routes grouped logically
- [ ] **API-007**: RESTful conventions followed
- [ ] **API-008**: Middleware calls c.Next() or c.Abort()
- [ ] **API-009**: Middleware in correct order
- [ ] **API-010**: Centralized error handling
- [ ] **API-011**: Internal errors not exposed
- [ ] **API-012**: List responses include pagination metadata
- [ ] **API-013**: Create operations return 201 with Location header
- [ ] **API-014**: Table-driven handler tests written
- [ ] **API-015**: Contract tests for schemas written

## Validation Commands

Run these commands before returning generated API code:

```bash
# Verify code compiles
go build ./internal/adapters/primary/http/...

# Verify formatting
gofmt -l ./internal/adapters/primary/http/

# Run unit tests
go test ./internal/adapters/primary/http/...

# Run contract tests
go test -tags=contract ./tests/contract/...

# Verify no common issues
go vet ./internal/adapters/primary/http/...

# Run linter
golangci-lint run ./internal/adapters/primary/http/...
```

---

**Summary**: /gen-api MUST create idiomatic Go HTTP handlers with proper error handling, validation, logging, RESTful conventions, and comprehensive tests.
