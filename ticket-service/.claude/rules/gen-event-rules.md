# Go Coding Rules for /gen-event Command

**Purpose**: Rules for generating Go event publishers and subscribers (NATS JetStream) following Go conventions and best practices.

**Base Rules**: This file extends [go-coding-rules.md](./go-coding-rules.md). All base rules apply.

---

## Command-Specific Rules

### Section 1: Event Schema Rules

#### RULE-EVENT-001: Events MUST be structs with version field

**Enforcement**: All events include Version, EventID, Timestamp, and payload

**CORRECT**:
```go
// File: internal/domain/events/ticket_created.go
package events

import (
    "time"
    "github.com/google/uuid"
)

// TicketCreatedEvent represents a ticket creation event
type TicketCreatedEvent struct {
    // Metadata (required for all events)
    EventID   string    `json:"event_id"`
    Version   string    `json:"version"`
    Timestamp time.Time `json:"timestamp"`

    // Payload
    TicketID    string `json:"ticket_id"`
    TenantID    string `json:"tenant_id"`
    Title       string `json:"title"`
    Description string `json:"description"`
    Status      string `json:"status"`
    Priority    string `json:"priority"`
    CreatedBy   string `json:"created_by"`
}

// NewTicketCreatedEvent creates a new event with metadata
func NewTicketCreatedEvent(ticketID, tenantID, title, description, status, priority, createdBy string) *TicketCreatedEvent {
    return &TicketCreatedEvent{
        EventID:     uuid.New().String(),
        Version:     "1.0",
        Timestamp:   time.Now().UTC(),
        TicketID:    ticketID,
        TenantID:    tenantID,
        Title:       title,
        Description: description,
        Status:      status,
        Priority:    priority,
        CreatedBy:   createdBy,
    }
}
```

**WRONG**:
```go
// WRONG: Missing metadata fields
type TicketCreatedEvent struct {
    TicketID string `json:"ticket_id"`  // ✗ No EventID
    Title    string `json:"title"`      // ✗ No Version
}                                        // ✗ No Timestamp
```

**Why**: EventID enables deduplication, Version enables schema evolution, Timestamp enables ordering.

---

#### RULE-EVENT-002: Use semantic event names (past tense)

**Enforcement**: Event names describe what happened, in past tense

**CORRECT**:
```go
// Events represent facts that happened
type TicketCreated struct { /* ... */ }      // ✓ Past tense
type TicketAssigned struct { /* ... */ }     // ✓ Past tense
type TicketClosed struct { /* ... */ }       // ✓ Past tense
type CommentAdded struct { /* ... */ }       // ✓ Past tense
type PriorityChanged struct { /* ... */ }    // ✓ Past tense
```

**WRONG**:
```go
type CreateTicket struct { /* ... */ }       // ✗ Imperative (command)
type TicketCreate struct { /* ... */ }       // ✗ Not past tense
type NewTicket struct { /* ... */ }          // ✗ Vague
type TicketEvent struct { /* ... */ }        // ✗ Generic
```

**Why**: Events are immutable facts. Past tense clearly indicates something already happened.

---

#### RULE-EVENT-003: Include causation and correlation IDs

**Enforcement**: Events include CorrelationID and CausationID for tracing

**CORRECT**:
```go
type TicketCreatedEvent struct {
    // Identity
    EventID   string    `json:"event_id"`
    Version   string    `json:"version"`
    Timestamp time.Time `json:"timestamp"`

    // Tracing
    CorrelationID string `json:"correlation_id"` // Original request ID
    CausationID   string `json:"causation_id"`   // Direct parent event ID

    // Payload
    TicketID  string `json:"ticket_id"`
    TenantID  string `json:"tenant_id"`
    // ...
}

// NewTicketCreatedEvent with tracing
func NewTicketCreatedEvent(ctx context.Context, ticketID, tenantID string) *TicketCreatedEvent {
    correlationID := getCorrelationID(ctx) // From original request
    causationID := getEventID(ctx)         // From triggering event

    return &TicketCreatedEvent{
        EventID:       uuid.New().String(),
        Version:       "1.0",
        Timestamp:     time.Now().UTC(),
        CorrelationID: correlationID,
        CausationID:   causationID,
        TicketID:      ticketID,
        TenantID:      tenantID,
    }
}
```

**Why**: CorrelationID tracks entire workflow, CausationID tracks direct cause-effect relationships.

---

### Section 2: NATS Subject Rules

#### RULE-EVENT-004: Use hierarchical subject naming

**Enforcement**: Subject pattern: `domain.tenant.resource.action`

**CORRECT**:
```go
const (
    // Subject pattern: domain.tenant.resource.action
    SubjectTicketCreated  = "tickets.{tenantID}.ticket.created"
    SubjectTicketAssigned = "tickets.{tenantID}.ticket.assigned"
    SubjectTicketClosed   = "tickets.{tenantID}.ticket.closed"
    SubjectCommentAdded   = "tickets.{tenantID}.comment.added"
)

// BuildSubject constructs subject with tenant ID
func BuildSubject(pattern, tenantID string) string {
    return strings.ReplaceAll(pattern, "{tenantID}", tenantID)
}

// Usage
subject := BuildSubject(SubjectTicketCreated, "tenant-123")
// Result: "tickets.tenant-123.ticket.created"
```

**WRONG**:
```go
const (
    SubjectTicket = "ticket"                    // ✗ Too generic
    SubjectCreate = "create.ticket"             // ✗ Wrong order
    SubjectTicketCreatedEvent = "ticket_created" // ✗ No hierarchy, uses underscore
)
```

**Why**: Hierarchical subjects enable wildcard subscriptions and tenant isolation.

---

#### RULE-EVENT-005: Support wildcard subscriptions

**Enforcement**: Design subjects to support wildcards (* and >)

**Examples**:
```go
// Subscribe to all ticket events for a tenant
subject := "tickets.tenant-123.ticket.*"
// Matches:
// - tickets.tenant-123.ticket.created
// - tickets.tenant-123.ticket.assigned
// - tickets.tenant-123.ticket.closed

// Subscribe to all events for a tenant
subject := "tickets.tenant-123.>"
// Matches:
// - tickets.tenant-123.ticket.created
// - tickets.tenant-123.comment.added
// - tickets.tenant-123.attachment.uploaded

// Subscribe to ticket created events across all tenants (admin)
subject := "tickets.*.ticket.created"
// Matches:
// - tickets.tenant-123.ticket.created
// - tickets.tenant-456.ticket.created

// Consumer setup
func (s *Subscriber) SubscribeToAllTicketEvents(tenantID string) error {
    subject := fmt.Sprintf("tickets.%s.ticket.*", tenantID)

    _, err := s.js.Subscribe(subject, s.handleTicketEvent, nats.Durable("ticket-consumer"))
    return err
}
```

**Why**: Wildcards enable flexible subscriptions without defining every possible subject.

---

### Section 3: Publisher Rules

#### RULE-EVENT-006: Publishers MUST handle idempotency

**Enforcement**: Use Nats-Msg-Id header to prevent duplicate publishes

**CORRECT**:
```go
// File: internal/adapters/secondary/messaging/publisher.go
package messaging

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/nats-io/nats.go"
    "yourproject/internal/domain/events"
)

type EventPublisher struct {
    js nats.JetStreamContext
}

func NewEventPublisher(nc *nats.Conn) (*EventPublisher, error) {
    js, err := nc.JetStream()
    if err != nil {
        return nil, fmt.Errorf("creating JetStream context: %w", err)
    }
    return &EventPublisher{js: js}, nil
}

// PublishTicketCreated publishes with idempotency
func (p *EventPublisher) PublishTicketCreated(ctx context.Context, event *events.TicketCreatedEvent) error {
    subject := buildSubject(SubjectTicketCreated, event.TenantID)

    data, err := json.Marshal(event)
    if err != nil {
        return fmt.Errorf("marshaling event: %w", err)
    }

    // Idempotency: Use EventID as Nats-Msg-Id
    _, err = p.js.Publish(subject, data,
        nats.MsgId(event.EventID),        // Idempotency key
        nats.Context(ctx),                 // Propagate cancellation
        nats.RetryAttempts(3),             // Retry on failure
        nats.RetryWait(100*time.Millisecond),
    )
    if err != nil {
        return fmt.Errorf("publishing to %s: %w", subject, err)
    }

    return nil
}
```

**WRONG**:
```go
func (p *EventPublisher) PublishTicketCreated(event *events.TicketCreatedEvent) error {
    subject := buildSubject(SubjectTicketCreated, event.TenantID)
    data, _ := json.Marshal(event)

    // ✗ WRONG: No idempotency, no context, no retry
    _, err := p.js.Publish(subject, data)
    return err
}
```

**Why**: MsgId prevents duplicate events if publish is retried due to network failure.

---

#### RULE-EVENT-007: Use JetStream for persistence

**Enforcement**: Configure streams with retention policy

**CORRECT**:
```go
// File: internal/adapters/secondary/messaging/stream_config.go
package messaging

import (
    "fmt"
    "time"

    "github.com/nats-io/nats.go"
)

// SetupStreams configures JetStream streams
func SetupStreams(js nats.JetStreamContext) error {
    // Ticket events stream
    _, err := js.AddStream(&nats.StreamConfig{
        Name:        "TICKETS",
        Description: "All ticket-related events",
        Subjects:    []string{"tickets.*.ticket.*", "tickets.*.comment.*"},
        Retention:   nats.LimitsPolicy,  // Delete based on limits
        MaxAge:      30 * 24 * time.Hour, // Retain for 30 days
        MaxBytes:    1024 * 1024 * 1024,  // 1GB max
        Replicas:    3,                   // Cluster replication
        Discard:     nats.DiscardOld,     // Discard oldest when full
        Storage:     nats.FileStorage,    // Persist to disk
    })
    if err != nil {
        // Stream might already exist
        if err == nats.ErrStreamNameAlreadyInUse {
            return nil
        }
        return fmt.Errorf("creating TICKETS stream: %w", err)
    }

    return nil
}
```

**WRONG**:
```go
// ✗ WRONG: Using core NATS without JetStream (no persistence)
nc.Publish(subject, data)

// ✗ WRONG: No stream configuration (events lost on restart)
```

**Why**: JetStream provides persistence, replay, and at-least-once delivery guarantees.

---

#### RULE-EVENT-008: Implement circuit breaker for publishers

**Enforcement**: Use circuit breaker to prevent cascading failures

**CORRECT**:
```go
import "github.com/sony/gobreaker"

type EventPublisher struct {
    js nats.JetStreamContext
    cb *gobreaker.CircuitBreaker
}

func NewEventPublisher(nc *nats.Conn) (*EventPublisher, error) {
    js, err := nc.JetStream()
    if err != nil {
        return nil, err
    }

    // Circuit breaker settings
    settings := gobreaker.Settings{
        Name:        "EventPublisher",
        MaxRequests: 3,                    // Half-open requests
        Interval:    10 * time.Second,     // Clear counts interval
        Timeout:     30 * time.Second,     // Half-open timeout
        ReadyToTrip: func(counts gobreaker.Counts) bool {
            failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
            return counts.Requests >= 3 && failureRatio >= 0.6
        },
    }

    return &EventPublisher{
        js: js,
        cb: gobreaker.NewCircuitBreaker(settings),
    }, nil
}

func (p *EventPublisher) PublishTicketCreated(ctx context.Context, event *events.TicketCreatedEvent) error {
    // Execute through circuit breaker
    _, err := p.cb.Execute(func() (interface{}, error) {
        subject := buildSubject(SubjectTicketCreated, event.TenantID)
        data, err := json.Marshal(event)
        if err != nil {
            return nil, fmt.Errorf("marshaling event: %w", err)
        }

        _, err = p.js.Publish(subject, data,
            nats.MsgId(event.EventID),
            nats.Context(ctx),
        )
        return nil, err
    })

    if err != nil {
        return fmt.Errorf("publishing ticket created event: %w", err)
    }
    return nil
}
```

**Why**: Circuit breaker prevents overwhelming failing NATS server, enables graceful degradation.

---

### Section 4: Subscriber Rules

#### RULE-EVENT-009: Subscribers MUST handle idempotency

**Enforcement**: Track processed event IDs to prevent duplicate processing

**CORRECT**:
```go
// File: internal/adapters/primary/messaging/subscriber.go
package messaging

import (
    "context"
    "encoding/json"
    "fmt"
    "log/slog"
    "sync"
    "time"

    "github.com/nats-io/nats.go"
    "yourproject/internal/domain/events"
)

type EventSubscriber struct {
    js              nats.JetStreamContext
    handler         EventHandler
    processedEvents *sync.Map  // In-memory deduplication cache
}

type EventHandler interface {
    HandleTicketCreated(ctx context.Context, event *events.TicketCreatedEvent) error
}

func NewEventSubscriber(nc *nats.Conn, handler EventHandler) (*EventSubscriber, error) {
    js, err := nc.JetStream()
    if err != nil {
        return nil, err
    }

    return &EventSubscriber{
        js:              js,
        handler:         handler,
        processedEvents: &sync.Map{},
    }, nil
}

// Subscribe creates durable consumer
func (s *EventSubscriber) Subscribe(ctx context.Context) error {
    subject := "tickets.*.ticket.created"

    // Durable consumer configuration
    _, err := s.js.Subscribe(subject, func(msg *nats.Msg) {
        s.handleMessage(ctx, msg)
    }, nats.Durable("ticket-created-consumer"),
        nats.ManualAck(),              // Manual acknowledgment
        nats.AckWait(30*time.Second),  // Ack timeout
        nats.MaxDeliver(3),            // Max redelivery attempts
        nats.DeliverAll(),             // Deliver all available messages
    )

    return err
}

func (s *EventSubscriber) handleMessage(ctx context.Context, msg *nats.Msg) {
    var event events.TicketCreatedEvent
    if err := json.Unmarshal(msg.Data, &event); err != nil {
        slog.ErrorContext(ctx, "Failed to unmarshal event",
            "error", err,
            "subject", msg.Subject,
        )
        msg.Nak()  // Negative acknowledgment
        return
    }

    // Idempotency check
    if _, processed := s.processedEvents.Load(event.EventID); processed {
        slog.WarnContext(ctx, "Duplicate event detected, skipping",
            "event_id", event.EventID,
        )
        msg.Ack()  // Acknowledge to prevent redelivery
        return
    }

    // Process event
    if err := s.handler.HandleTicketCreated(ctx, &event); err != nil {
        slog.ErrorContext(ctx, "Failed to handle event",
            "error", err,
            "event_id", event.EventID,
        )
        msg.Nak()  // Will be redelivered
        return
    }

    // Mark as processed
    s.processedEvents.Store(event.EventID, time.Now())

    // Acknowledge
    if err := msg.Ack(); err != nil {
        slog.ErrorContext(ctx, "Failed to acknowledge message",
            "error", err,
            "event_id", event.EventID,
        )
    }
}

// Cleanup old processed event IDs periodically
func (s *EventSubscriber) StartCleanup(ctx context.Context, interval time.Duration) {
    ticker := time.NewTicker(interval)
    defer ticker.Stop()

    for {
        select {
        case <-ticker.C:
            cutoff := time.Now().Add(-24 * time.Hour)
            s.processedEvents.Range(func(key, value interface{}) bool {
                if timestamp, ok := value.(time.Time); ok && timestamp.Before(cutoff) {
                    s.processedEvents.Delete(key)
                }
                return true
            })
        case <-ctx.Done():
            return
        }
    }
}
```

**WRONG**:
```go
func (s *EventSubscriber) Subscribe(subject string) error {
    // ✗ WRONG: No idempotency check, events processed multiple times
    _, err := s.js.Subscribe(subject, func(msg *nats.Msg) {
        var event events.TicketCreatedEvent
        json.Unmarshal(msg.Data, &event)

        s.handler.HandleTicketCreated(context.Background(), &event)
        msg.Ack()
    })
    return err
}
```

**Why**: At-least-once delivery means duplicates possible. Handlers must be idempotent.

---

#### RULE-EVENT-010: Use worker pool for concurrent processing

**Enforcement**: Process events concurrently with worker pool

**CORRECT**:
```go
type EventSubscriber struct {
    js              nats.JetStreamContext
    handler         EventHandler
    workerCount     int
    processedEvents *sync.Map
}

func NewEventSubscriber(nc *nats.Conn, handler EventHandler, workerCount int) (*EventSubscriber, error) {
    js, err := nc.JetStream()
    if err != nil {
        return nil, err
    }

    return &EventSubscriber{
        js:              js,
        handler:         handler,
        workerCount:     workerCount,
        processedEvents: &sync.Map{},
    }, nil
}

// SubscribeWithWorkers uses pull consumer with worker pool
func (s *EventSubscriber) SubscribeWithWorkers(ctx context.Context) error {
    subject := "tickets.*.ticket.*"

    // Create pull consumer
    sub, err := s.js.PullSubscribe(subject, "ticket-workers",
        nats.ManualAck(),
        nats.AckWait(30*time.Second),
        nats.MaxDeliver(3),
    )
    if err != nil {
        return fmt.Errorf("creating pull subscription: %w", err)
    }

    // Start worker pool
    var wg sync.WaitGroup
    for i := 0; i < s.workerCount; i++ {
        wg.Add(1)
        go func(workerID int) {
            defer wg.Done()
            s.worker(ctx, sub, workerID)
        }(i)
    }

    // Wait for context cancellation
    <-ctx.Done()

    // Drain subscription
    if err := sub.Drain(); err != nil {
        slog.ErrorContext(ctx, "Failed to drain subscription", "error", err)
    }

    wg.Wait()
    return nil
}

func (s *EventSubscriber) worker(ctx context.Context, sub *nats.Subscription, workerID int) {
    for {
        select {
        case <-ctx.Done():
            return
        default:
            // Fetch batch of messages
            msgs, err := sub.Fetch(10, nats.MaxWait(5*time.Second))
            if err != nil {
                if err == nats.ErrTimeout {
                    continue  // No messages available
                }
                slog.ErrorContext(ctx, "Failed to fetch messages",
                    "worker_id", workerID,
                    "error", err,
                )
                time.Sleep(1 * time.Second)
                continue
            }

            // Process messages
            for _, msg := range msgs {
                s.handleMessage(ctx, msg)
            }
        }
    }
}
```

**Why**: Worker pool enables concurrent processing, improves throughput, prevents blocking.

---

#### RULE-EVENT-011: Implement exponential backoff for retries

**Enforcement**: Use exponential backoff when Nak() with delay

**CORRECT**:
```go
func (s *EventSubscriber) handleMessage(ctx context.Context, msg *nats.Msg) {
    var event events.TicketCreatedEvent
    if err := json.Unmarshal(msg.Data, &event); err != nil {
        slog.ErrorContext(ctx, "Failed to unmarshal event", "error", err)
        msg.Nak()
        return
    }

    // Get metadata to determine retry count
    meta, err := msg.Metadata()
    if err != nil {
        slog.ErrorContext(ctx, "Failed to get message metadata", "error", err)
        msg.Nak()
        return
    }

    deliveryCount := meta.NumDelivered

    // Process event
    if err := s.handler.HandleTicketCreated(ctx, &event); err != nil {
        slog.ErrorContext(ctx, "Failed to handle event",
            "error", err,
            "event_id", event.EventID,
            "delivery_count", deliveryCount,
        )

        // Exponential backoff delay
        backoffDelay := time.Duration(1<<uint(deliveryCount-1)) * time.Second
        if backoffDelay > 60*time.Second {
            backoffDelay = 60 * time.Second  // Cap at 60s
        }

        slog.InfoContext(ctx, "Scheduling retry with backoff",
            "event_id", event.EventID,
            "delay", backoffDelay,
            "delivery_count", deliveryCount,
        )

        // Nak with delay
        msg.NakWithDelay(backoffDelay)
        return
    }

    // Success
    s.processedEvents.Store(event.EventID, time.Now())
    msg.Ack()
}
```

**Why**: Exponential backoff prevents overwhelming downstream services during failures.

---

### Section 5: Error Handling Rules

#### RULE-EVENT-012: Use dead letter queue for failed events

**Enforcement**: Configure DLQ stream for max delivery exceeded

**CORRECT**:
```go
// Setup main stream with DLQ
func SetupStreamsWithDLQ(js nats.JetStreamContext) error {
    // Dead Letter Queue stream
    _, err := js.AddStream(&nats.StreamConfig{
        Name:      "TICKETS_DLQ",
        Subjects:  []string{"tickets.dlq.>"},
        Retention: nats.LimitsPolicy,
        MaxAge:    90 * 24 * time.Hour,  // Retain DLQ for 90 days
        Storage:   nats.FileStorage,
    })
    if err != nil && err != nats.ErrStreamNameAlreadyInUse {
        return fmt.Errorf("creating DLQ stream: %w", err)
    }

    // Main stream
    _, err = js.AddStream(&nats.StreamConfig{
        Name:     "TICKETS",
        Subjects: []string{"tickets.*.ticket.*"},
        Storage:  nats.FileStorage,
    })
    if err != nil && err != nats.ErrStreamNameAlreadyInUse {
        return fmt.Errorf("creating TICKETS stream: %w", err)
    }

    // Consumer with DLQ policy
    _, err = js.AddConsumer("TICKETS", &nats.ConsumerConfig{
        Durable:       "ticket-consumer",
        AckPolicy:     nats.AckExplicitPolicy,
        AckWait:       30 * time.Second,
        MaxDeliver:    3,  // After 3 attempts, send to DLQ
        FilterSubject: "tickets.*.ticket.*",
        DeliverPolicy: nats.DeliverAllPolicy,
    })
    if err != nil && err != nats.ErrConsumerNameAlreadyInUse {
        return fmt.Errorf("creating consumer: %w", err)
    }

    return nil
}

// Handle max delivery exceeded
func (s *EventSubscriber) handleMessage(ctx context.Context, msg *nats.Msg) {
    meta, _ := msg.Metadata()

    if meta.NumDelivered >= 3 {
        // Send to DLQ
        dlqSubject := fmt.Sprintf("tickets.dlq.%s", msg.Subject)

        slog.ErrorContext(ctx, "Max delivery exceeded, sending to DLQ",
            "subject", msg.Subject,
            "dlq_subject", dlqSubject,
            "delivery_count", meta.NumDelivered,
        )

        if _, err := s.js.Publish(dlqSubject, msg.Data); err != nil {
            slog.ErrorContext(ctx, "Failed to publish to DLQ", "error", err)
        }

        msg.Ack()  // Acknowledge to prevent further redelivery
        return
    }

    // Normal processing...
}
```

**Why**: DLQ prevents poison messages from blocking queue, enables manual inspection/replay.

---

### Section 6: Testing Rules

#### RULE-EVENT-013: Test event serialization/deserialization

**Enforcement**: Verify events marshal/unmarshal correctly

**CORRECT**:
```go
func TestTicketCreatedEvent_Serialization(t *testing.T) {
    original := events.NewTicketCreatedEvent(
        "ticket-123",
        "tenant-456",
        "Test Title",
        "Test Description",
        "open",
        "high",
        "user-789",
    )

    // Serialize
    data, err := json.Marshal(original)
    require.NoError(t, err)
    require.NotEmpty(t, data)

    // Deserialize
    var deserialized events.TicketCreatedEvent
    err = json.Unmarshal(data, &deserialized)
    require.NoError(t, err)

    // Verify
    assert.Equal(t, original.EventID, deserialized.EventID)
    assert.Equal(t, original.Version, deserialized.Version)
    assert.Equal(t, original.TicketID, deserialized.TicketID)
    assert.Equal(t, original.TenantID, deserialized.TenantID)
    assert.Equal(t, original.Title, deserialized.Title)
    assert.WithinDuration(t, original.Timestamp, deserialized.Timestamp, time.Second)
}

func TestTicketCreatedEvent_JSONSchema(t *testing.T) {
    event := events.NewTicketCreatedEvent("ticket-123", "tenant-456", "Title", "Desc", "open", "high", "user-1")

    data, _ := json.Marshal(event)

    // Validate against JSON schema
    schemaLoader := gojsonschema.NewStringLoader(ticketCreatedSchema)
    documentLoader := gojsonschema.NewBytesLoader(data)

    result, err := gojsonschema.Validate(schemaLoader, documentLoader)
    require.NoError(t, err)

    if !result.Valid() {
        for _, err := range result.Errors() {
            t.Errorf("Schema validation error: %s", err)
        }
    }
}
```

**Why**: Ensures events can be serialized/deserialized without data loss or errors.

---

#### RULE-EVENT-014: Test publisher with embedded NATS

**Enforcement**: Use embedded NATS server for integration tests

**CORRECT**:
```go
// +build integration

func TestEventPublisher_PublishTicketCreated(t *testing.T) {
    // Start embedded NATS server
    opts := &server.Options{
        JetStream: true,
        Port:      -1,  // Random port
    }
    ns, err := server.NewServer(opts)
    require.NoError(t, err)

    go ns.Start()
    defer ns.Shutdown()

    if !ns.ReadyForConnections(5 * time.Second) {
        t.Fatal("NATS server not ready")
    }

    // Connect to NATS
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

    // Create publisher
    publisher, err := messaging.NewEventPublisher(nc)
    require.NoError(t, err)

    // Publish event
    event := events.NewTicketCreatedEvent("ticket-123", "test", "Title", "Desc", "open", "high", "user-1")
    err = publisher.PublishTicketCreated(context.Background(), event)
    require.NoError(t, err)

    // Verify event published
    sub, err := js.SubscribeSync("tickets.test.>")
    require.NoError(t, err)

    msg, err := sub.NextMsg(1 * time.Second)
    require.NoError(t, err)

    var received events.TicketCreatedEvent
    err = json.Unmarshal(msg.Data, &received)
    require.NoError(t, err)

    assert.Equal(t, event.EventID, received.EventID)
    assert.Equal(t, event.TicketID, received.TicketID)
}
```

**Why**: Integration tests with real NATS server verify publish/subscribe behavior.

---

## Enforcement Checklist for /gen-event

Before returning generated event code, verify:

- [ ] **EVENT-001**: Events have Version, EventID, Timestamp fields
- [ ] **EVENT-002**: Event names in past tense (e.g., TicketCreated)
- [ ] **EVENT-003**: Events include CorrelationID and CausationID
- [ ] **EVENT-004**: Hierarchical subject naming (domain.tenant.resource.action)
- [ ] **EVENT-005**: Subjects support wildcard subscriptions
- [ ] **EVENT-006**: Publishers use Nats-Msg-Id for idempotency
- [ ] **EVENT-007**: JetStream configured with retention policy
- [ ] **EVENT-008**: Circuit breaker implemented for publishers
- [ ] **EVENT-009**: Subscribers track processed event IDs
- [ ] **EVENT-010**: Worker pool for concurrent processing
- [ ] **EVENT-011**: Exponential backoff for retries
- [ ] **EVENT-012**: Dead letter queue configured
- [ ] **EVENT-013**: Serialization tests written
- [ ] **EVENT-014**: Integration tests with embedded NATS

## Validation Commands

Run these commands before returning generated event code:

```bash
# Verify code compiles
go build ./internal/domain/events/...
go build ./internal/adapters/secondary/messaging/...

# Run unit tests
go test ./internal/domain/events/...

# Run integration tests
go test -tags=integration ./internal/adapters/secondary/messaging/...

# Verify formatting
gofmt -l ./internal/domain/events/ ./internal/adapters/secondary/messaging/

# Run linter
golangci-lint run ./internal/domain/events/... ./internal/adapters/secondary/messaging/...
```

---

**Summary**: /gen-event MUST create idiomatic Go event publishers/subscribers with proper NATS JetStream configuration, idempotency, error handling, worker pools, and comprehensive tests.
