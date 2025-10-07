# Go Coding Rules for /gen-handler Command

**Purpose**: Rules for generating Go message/event handlers following Go conventions and best practices.

**Base Rules**: This file extends [go-coding-rules.md](./go-coding-rules.md). All base rules apply.

---

## Command-Specific Rules

### Section 1: Handler Signature Rules

#### RULE-HANDLER-001: NATS handlers MUST accept *nats.Msg parameter

**Enforcement**: NATS message handlers have func(msg *nats.Msg) or method signature

**CORRECT**:
```go
// File: internal/adapters/primary/messaging/handlers.go
package messaging

import (
    "context"
    "encoding/json"
    "log/slog"

    "github.com/nats-io/nats.go"
    "yourproject/internal/application"
    "yourproject/internal/domain/events"
)

type TicketHandler struct {
    service *application.TicketService
}

func NewTicketHandler(service *application.TicketService) *TicketHandler {
    return &TicketHandler{
        service: service,
    }
}

// NATS message handler - correct signature
func (h *TicketHandler) HandleTicketCreated(msg *nats.Msg) {
    ctx := context.Background()

    // Unmarshal event
    var event events.TicketCreatedEvent
    if err := json.Unmarshal(msg.Data, &event); err != nil {
        slog.ErrorContext(ctx, "Failed to unmarshal event",
            "error", err,
            "subject", msg.Subject,
        )
        msg.Nak()
        return
    }

    // Process event
    if err := h.service.ProcessTicketCreated(ctx, &event); err != nil {
        slog.ErrorContext(ctx, "Failed to process event",
            "error", err,
            "event_id", event.EventID,
        )
        msg.Nak()
        return
    }

    // Acknowledge
    if err := msg.Ack(); err != nil {
        slog.ErrorContext(ctx, "Failed to acknowledge message",
            "error", err,
            "event_id", event.EventID,
        )
    }
}
```

**WRONG**:
```go
// ✗ WRONG: Wrong parameter type
func (h *TicketHandler) HandleTicketCreated(data []byte) {
    // Cannot access msg.Ack(), msg.Nak(), msg.Subject, etc.
}

// ✗ WRONG: No parameter
func (h *TicketHandler) HandleTicketCreated() {
    // No access to message
}
```

**Why**: *nats.Msg provides access to message data, acknowledgment, subject, headers, metadata.

---

#### RULE-HANDLER-002: Extract context from message or create new

**Enforcement**: Handlers create context for downstream calls

**CORRECT**:
```go
func (h *TicketHandler) HandleTicketCreated(msg *nats.Msg) {
    // Extract request ID from message headers
    requestID := msg.Header.Get("X-Request-ID")
    if requestID == "" {
        requestID = uuid.New().String()
    }

    // Create context with request ID
    ctx := context.WithValue(context.Background(), "request_id", requestID)

    // Add timeout
    ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()

    // Process with context
    if err := h.processEvent(ctx, msg); err != nil {
        slog.ErrorContext(ctx, "Handler failed",
            "error", err,
            "subject", msg.Subject,
            "request_id", requestID,
        )
        h.handleError(ctx, msg, err)
        return
    }

    msg.Ack()
}
```

**WRONG**:
```go
func (h *TicketHandler) HandleTicketCreated(msg *nats.Msg) {
    // ✗ WRONG: Using context.Background() directly without timeout
    h.service.ProcessEvent(context.Background(), msg.Data)

    // ✗ WRONG: No context at all
    h.service.ProcessEvent(msg.Data)
}
```

**Why**: Context enables cancellation, deadlines, request tracing, and propagates values.

---

### Section 2: Error Handling Rules

#### RULE-HANDLER-003: Nak() on processing errors, Ack() on success

**Enforcement**: Proper message acknowledgment based on processing result

**CORRECT**:
```go
func (h *TicketHandler) HandleTicketCreated(msg *nats.Msg) {
    ctx := createContext()

    var event events.TicketCreatedEvent
    if err := json.Unmarshal(msg.Data, &event); err != nil {
        slog.ErrorContext(ctx, "Unmarshal failed", "error", err)
        msg.Nak()  // ✓ Nak on unmarshal error (malformed message)
        return
    }

    // Idempotency check
    if h.isProcessed(event.EventID) {
        slog.InfoContext(ctx, "Event already processed", "event_id", event.EventID)
        msg.Ack()  // ✓ Ack duplicate (already handled)
        return
    }

    // Process event
    if err := h.service.ProcessTicketCreated(ctx, &event); err != nil {
        // Check if retryable
        if isRetryable(err) {
            slog.WarnContext(ctx, "Processing failed, will retry", "error", err)
            msg.Nak()  // ✓ Nak for retry
        } else {
            slog.ErrorContext(ctx, "Processing failed permanently", "error", err)
            h.sendToDLQ(msg)
            msg.Ack()  // ✓ Ack to prevent infinite retries
        }
        return
    }

    // Mark as processed
    h.markProcessed(event.EventID)

    // Acknowledge success
    if err := msg.Ack(); err != nil {
        slog.ErrorContext(ctx, "Ack failed", "error", err)
    }
}

func isRetryable(err error) bool {
    // Transient errors are retryable
    return errors.Is(err, ErrNetworkTimeout) ||
        errors.Is(err, ErrDatabaseConnectionLost) ||
        errors.Is(err, ErrServiceUnavailable)
}
```

**WRONG**:
```go
func (h *TicketHandler) HandleTicketCreated(msg *nats.Msg) {
    var event events.TicketCreatedEvent
    json.Unmarshal(msg.Data, &event)

    h.service.ProcessTicketCreated(context.Background(), &event)

    // ✗ WRONG: Always Ack, even on error
    msg.Ack()
}

func (h *TicketHandler) HandleTicketCreated(msg *nats.Msg) {
    var event events.TicketCreatedEvent
    if err := json.Unmarshal(msg.Data, &event); err != nil {
        // ✗ WRONG: No acknowledgment at all
        return
    }

    h.service.ProcessTicketCreated(context.Background(), &event)
    // ✗ WRONG: Forgot to Ack
}
```

**Why**: Proper Ack/Nak ensures messages are redelivered on failure, not duplicated on success.

---

#### RULE-HANDLER-004: Implement exponential backoff for retries

**Enforcement**: Use message metadata to implement exponential backoff

**CORRECT**:
```go
func (h *TicketHandler) HandleTicketCreated(msg *nats.Msg) {
    ctx := createContext()

    // Get delivery count from metadata
    meta, err := msg.Metadata()
    if err != nil {
        slog.ErrorContext(ctx, "Failed to get metadata", "error", err)
        msg.Nak()
        return
    }

    deliveryCount := meta.NumDelivered

    // Check max delivery
    if deliveryCount >= h.maxRetries {
        slog.ErrorContext(ctx, "Max retries exceeded, sending to DLQ",
            "delivery_count", deliveryCount,
            "subject", msg.Subject,
        )
        h.sendToDLQ(msg)
        msg.Ack()  // Prevent further redelivery
        return
    }

    var event events.TicketCreatedEvent
    if err := json.Unmarshal(msg.Data, &event); err != nil {
        slog.ErrorContext(ctx, "Unmarshal failed", "error", err)
        msg.Nak()
        return
    }

    // Process event
    if err := h.service.ProcessTicketCreated(ctx, &event); err != nil {
        if !isRetryable(err) {
            // Permanent error, send to DLQ
            h.sendToDLQ(msg)
            msg.Ack()
            return
        }

        // Calculate exponential backoff
        backoffDelay := calculateBackoff(deliveryCount)

        slog.WarnContext(ctx, "Processing failed, scheduling retry",
            "error", err,
            "delivery_count", deliveryCount,
            "backoff_delay", backoffDelay,
        )

        // Nak with delay
        msg.NakWithDelay(backoffDelay)
        return
    }

    msg.Ack()
}

func calculateBackoff(attempt uint64) time.Duration {
    // Exponential backoff: 2^attempt seconds, capped at 60s
    delay := time.Duration(1<<attempt) * time.Second
    if delay > 60*time.Second {
        delay = 60 * time.Second
    }
    return delay
}
```

**Why**: Exponential backoff prevents overwhelming downstream services during failures.

---

### Section 3: Idempotency Rules

#### RULE-HANDLER-005: Implement idempotency check using event ID

**Enforcement**: Track processed event IDs to prevent duplicate processing

**CORRECT**:
```go
type TicketHandler struct {
    service         *application.TicketService
    processedEvents sync.Map  // or use Redis for distributed systems
}

func (h *TicketHandler) HandleTicketCreated(msg *nats.Msg) {
    ctx := createContext()

    var event events.TicketCreatedEvent
    if err := json.Unmarshal(msg.Data, &event); err != nil {
        slog.ErrorContext(ctx, "Unmarshal failed", "error", err)
        msg.Nak()
        return
    }

    // Idempotency check
    if _, processed := h.processedEvents.Load(event.EventID); processed {
        slog.InfoContext(ctx, "Event already processed, skipping",
            "event_id", event.EventID,
        )
        msg.Ack()  // Acknowledge duplicate
        return
    }

    // Process event
    if err := h.service.ProcessTicketCreated(ctx, &event); err != nil {
        slog.ErrorContext(ctx, "Processing failed", "error", err)
        msg.Nak()
        return
    }

    // Mark as processed
    h.processedEvents.Store(event.EventID, time.Now())

    msg.Ack()
}

// Cleanup old processed event IDs periodically
func (h *TicketHandler) StartCleanup(ctx context.Context) {
    ticker := time.NewTicker(1 * time.Hour)
    defer ticker.Stop()

    for {
        select {
        case <-ticker.C:
            h.cleanupOldEvents()
        case <-ctx.Done():
            return
        }
    }
}

func (h *TicketHandler) cleanupOldEvents() {
    cutoff := time.Now().Add(-24 * time.Hour)

    h.processedEvents.Range(func(key, value interface{}) bool {
        if timestamp, ok := value.(time.Time); ok && timestamp.Before(cutoff) {
            h.processedEvents.Delete(key)
        }
        return true
    })
}
```

**Distributed Idempotency (Redis)**:
```go
type TicketHandler struct {
    service *application.TicketService
    redis   *redis.Client
}

func (h *TicketHandler) isProcessed(ctx context.Context, eventID string) (bool, error) {
    key := fmt.Sprintf("processed:event:%s", eventID)
    exists, err := h.redis.Exists(ctx, key).Result()
    return exists > 0, err
}

func (h *TicketHandler) markProcessed(ctx context.Context, eventID string) error {
    key := fmt.Sprintf("processed:event:%s", eventID)
    // Set with TTL (e.g., 24 hours)
    return h.redis.Set(ctx, key, time.Now().Unix(), 24*time.Hour).Err()
}

func (h *TicketHandler) HandleTicketCreated(msg *nats.Msg) {
    ctx := createContext()

    var event events.TicketCreatedEvent
    if err := json.Unmarshal(msg.Data, &event); err != nil {
        msg.Nak()
        return
    }

    // Distributed idempotency check
    processed, err := h.isProcessed(ctx, event.EventID)
    if err != nil {
        slog.ErrorContext(ctx, "Idempotency check failed", "error", err)
        msg.Nak()
        return
    }
    if processed {
        slog.InfoContext(ctx, "Event already processed", "event_id", event.EventID)
        msg.Ack()
        return
    }

    // Process event
    if err := h.service.ProcessTicketCreated(ctx, &event); err != nil {
        msg.Nak()
        return
    }

    // Mark as processed
    if err := h.markProcessed(ctx, event.EventID); err != nil {
        slog.ErrorContext(ctx, "Failed to mark as processed", "error", err)
        // Continue to Ack anyway (event processed successfully)
    }

    msg.Ack()
}
```

**Why**: At-least-once delivery means duplicates are possible. Idempotency prevents double processing.

---

### Section 4: Logging and Observability Rules

#### RULE-HANDLER-006: Use structured logging with event context

**Enforcement**: Log with structured fields including event ID, correlation ID

**CORRECT**:
```go
func (h *TicketHandler) HandleTicketCreated(msg *nats.Msg) {
    requestID := msg.Header.Get("X-Request-ID")
    if requestID == "" {
        requestID = uuid.New().String()
    }

    ctx := context.WithValue(context.Background(), "request_id", requestID)

    var event events.TicketCreatedEvent
    if err := json.Unmarshal(msg.Data, &event); err != nil {
        slog.ErrorContext(ctx, "Failed to unmarshal event",
            "error", err,
            "subject", msg.Subject,
            "request_id", requestID,
            "data_length", len(msg.Data),
        )
        msg.Nak()
        return
    }

    slog.InfoContext(ctx, "Processing TicketCreated event",
        "event_id", event.EventID,
        "ticket_id", event.TicketID,
        "correlation_id", event.CorrelationID,
        "request_id", requestID,
    )

    if err := h.service.ProcessTicketCreated(ctx, &event); err != nil {
        slog.ErrorContext(ctx, "Failed to process event",
            "error", err,
            "event_id", event.EventID,
            "ticket_id", event.TicketID,
            "correlation_id", event.CorrelationID,
        )
        msg.Nak()
        return
    }

    slog.InfoContext(ctx, "Successfully processed TicketCreated event",
        "event_id", event.EventID,
        "ticket_id", event.TicketID,
    )

    msg.Ack()
}
```

**WRONG**:
```go
func (h *TicketHandler) HandleTicketCreated(msg *nats.Msg) {
    var event events.TicketCreatedEvent
    json.Unmarshal(msg.Data, &event)

    // ✗ WRONG: Unstructured logging, no context
    log.Println("Processing event")

    h.service.ProcessTicketCreated(context.Background(), &event)

    // ✗ WRONG: No correlation info
    log.Println("Done")

    msg.Ack()
}
```

**Why**: Structured logging enables tracing across services, debugging, monitoring.

---

### Section 5: Testing Rules

#### RULE-HANDLER-007: Test handlers with mocked dependencies

**Enforcement**: Unit test handlers with mocked service and NATS message

**CORRECT**:
```go
func TestTicketHandler_HandleTicketCreated(t *testing.T) {
    tests := []struct {
        name        string
        message     *nats.Msg
        setupMock   func(*mocks.TicketService)
        expectAck   bool
        expectNak   bool
    }{
        {
            name: "success - valid event",
            message: &nats.Msg{
                Subject: "tickets.tenant-123.ticket.created",
                Data: mustMarshal(events.TicketCreatedEvent{
                    EventID:  "event-123",
                    TicketID: "ticket-456",
                    TenantID: "tenant-123",
                }),
            },
            setupMock: func(m *mocks.TicketService) {
                m.On("ProcessTicketCreated", mock.Anything, mock.Anything).
                    Return(nil)
            },
            expectAck: true,
            expectNak: false,
        },
        {
            name: "error - invalid JSON",
            message: &nats.Msg{
                Subject: "tickets.tenant-123.ticket.created",
                Data:    []byte("invalid json"),
            },
            setupMock: func(m *mocks.TicketService) {},
            expectAck: false,
            expectNak: true,
        },
        {
            name: "error - service failure",
            message: &nats.Msg{
                Subject: "tickets.tenant-123.ticket.created",
                Data: mustMarshal(events.TicketCreatedEvent{
                    EventID:  "event-123",
                    TicketID: "ticket-456",
                }),
            },
            setupMock: func(m *mocks.TicketService) {
                m.On("ProcessTicketCreated", mock.Anything, mock.Anything).
                    Return(errors.New("service error"))
            },
            expectAck: false,
            expectNak: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            mockService := new(mocks.TicketService)
            tt.setupMock(mockService)

            handler := NewTicketHandler(mockService)

            // Track Ack/Nak calls
            var acked, naked bool
            tt.message.Sub = &nats.Subscription{}
            originalAck := tt.message.Ack
            originalNak := tt.message.Nak

            tt.message.Ack = func() error {
                acked = true
                return nil
            }
            tt.message.Nak = func() error {
                naked = true
                return nil
            }

            // Execute handler
            handler.HandleTicketCreated(tt.message)

            // Restore original
            tt.message.Ack = originalAck
            tt.message.Nak = originalNak

            // Assert
            assert.Equal(t, tt.expectAck, acked, "Ack expectation")
            assert.Equal(t, tt.expectNak, naked, "Nak expectation")

            mockService.AssertExpectations(t)
        })
    }
}

func mustMarshal(v interface{}) []byte {
    data, _ := json.Marshal(v)
    return data
}
```

**Why**: Testing handlers ensures proper error handling, acknowledgment, idempotency.

---

#### RULE-HANDLER-008: Integration test handlers with embedded NATS

**Enforcement**: Integration tests use real NATS server

**CORRECT**:
```go
// +build integration

func TestTicketHandler_Integration(t *testing.T) {
    // Start embedded NATS server
    opts := &server.Options{
        JetStream: true,
        Port:      -1,
    }
    ns, err := server.NewServer(opts)
    require.NoError(t, err)

    go ns.Start()
    defer ns.Shutdown()

    if !ns.ReadyForConnections(5 * time.Second) {
        t.Fatal("NATS server not ready")
    }

    // Connect
    nc, err := nats.Connect(ns.ClientURL())
    require.NoError(t, err)
    defer nc.Close()

    js, err := nc.JetStream()
    require.NoError(t, err)

    // Setup stream
    _, err = js.AddStream(&nats.StreamConfig{
        Name:     "TICKETS_TEST",
        Subjects: []string{"tickets.test.>"},
    })
    require.NoError(t, err)

    // Create handler
    mockService := new(mocks.TicketService)
    mockService.On("ProcessTicketCreated", mock.Anything, mock.Anything).
        Return(nil)

    handler := NewTicketHandler(mockService)

    // Subscribe
    _, err = js.Subscribe("tickets.test.>", handler.HandleTicketCreated,
        nats.ManualAck(),
    )
    require.NoError(t, err)

    // Publish event
    event := events.NewTicketCreatedEvent("ticket-123", "tenant-456", "Title", "Desc", "open", "high", "user-1")
    data, _ := json.Marshal(event)

    _, err = js.Publish("tickets.test.ticket.created", data)
    require.NoError(t, err)

    // Wait for processing
    time.Sleep(100 * time.Millisecond)

    // Verify handler was called
    mockService.AssertCalled(t, "ProcessTicketCreated", mock.Anything, mock.Anything)
}
```

**Why**: Integration tests verify handler works with real message broker.

---

## Enforcement Checklist for /gen-handler

Before returning generated handler code, verify:

- [ ] **HANDLER-001**: Handler accepts *nats.Msg parameter
- [ ] **HANDLER-002**: Context created from message or new
- [ ] **HANDLER-003**: Proper Ack/Nak based on result
- [ ] **HANDLER-004**: Exponential backoff implemented
- [ ] **HANDLER-005**: Idempotency check using event ID
- [ ] **HANDLER-006**: Structured logging with event context
- [ ] **HANDLER-007**: Unit tests with mocked dependencies
- [ ] **HANDLER-008**: Integration tests with embedded NATS

## Validation Commands

Run these commands before returning generated handler code:

```bash
# Verify code compiles
go build ./internal/adapters/primary/messaging/...

# Run unit tests
go test ./internal/adapters/primary/messaging/...

# Run integration tests
go test -tags=integration ./tests/integration/...

# Verify formatting
gofmt -l ./internal/adapters/primary/messaging/

# Run linter
golangci-lint run ./internal/adapters/primary/messaging/...

# Check for race conditions
go test -race ./internal/adapters/primary/messaging/...
```

---

**Summary**: /gen-handler MUST create idiomatic Go message handlers with proper NATS message handling, error acknowledgment, idempotency, exponential backoff, structured logging, and comprehensive tests.
