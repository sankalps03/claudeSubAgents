# Event-Driven Architecture Design: {{service-name}}

## Event Architecture Overview
**Service**: {{service-name}}
**Messaging Pattern**: {{pattern}}
**Message Broker**: {{broker}}
**Event Format**: {{format}}
**Consistency Model**: {{consistency}}

## Event Catalog

### Event Definitions

{{#each events}}
#### {{name}} Event
**Type**: {{type}}
**Version**: {{version}}
**Category**: {{category}}
**Producer**: {{producer}}
**Consumers**: {{#each consumers}}{{.}}{{#unless @last}}, {{/unless}}{{/each}}

**Schema**:
```json
{
    "event_id": "{{event-id-format}}",
    "event_type": "{{name}}",
    "event_version": "{{version}}",
    "timestamp": "{{timestamp-format}}",
    "correlation_id": "{{correlation-id}}",
    "causation_id": "{{causation-id}}",
    "metadata": {
        "source": "{{service-name}}",
        "user_id": "{{user-id}}",
        "trace_id": "{{trace-id}}",
        "span_id": "{{span-id}}"
    },
    "payload": {
        {{#each payload-fields}}
        "{{name}}": {{example-value}},
        {{/each}}
    }
}
```

**Go Struct**:
```go
type {{name}} struct {
    EventID       string                 `json:"event_id"`
    EventType     string                 `json:"event_type"`
    EventVersion  string                 `json:"event_version"`
    Timestamp     time.Time              `json:"timestamp"`
    CorrelationID string                 `json:"correlation_id"`
    CausationID   string                 `json:"causation_id"`
    Metadata      EventMetadata          `json:"metadata"`
    Payload       {{name}}Payload        `json:"payload"`
}

type {{name}}Payload struct {
    {{#each payload-fields}}
    {{go-name}}  {{go-type}}  `json:"{{name}}" validate:"{{validation}}"`
    {{/each}}
}

type EventMetadata struct {
    Source    string            `json:"source"`
    UserID    string            `json:"user_id,omitempty"`
    TraceID   string            `json:"trace_id"`
    SpanID    string            `json:"span_id"`
    Tags      map[string]string `json:"tags,omitempty"`
}
```

**Business Semantics**:
- **Trigger**: {{trigger}}
- **Meaning**: {{meaning}}
- **Side Effects**: {{#each side-effects}}{{.}}{{#unless @last}}, {{/unless}}{{/each}}

**Retry Policy**:
- **Max Retries**: {{max-retries}}
- **Backoff**: {{backoff-strategy}}
- **Dead Letter**: {{dead-letter-topic}}

{{/each}}

## Event Patterns

### Domain Events
```go
// Base domain event interface
type DomainEvent interface {
    GetEventID() string
    GetEventType() string
    GetEventVersion() string
    GetTimestamp() time.Time
    GetCorrelationID() string
    GetAggregateID() string
}

// Base domain event struct
type BaseDomainEvent struct {
    EventID       string    `json:"event_id"`
    EventType     string    `json:"event_type"`
    EventVersion  string    `json:"event_version"`
    Timestamp     time.Time `json:"timestamp"`
    CorrelationID string    `json:"correlation_id"`
    AggregateID   string    `json:"aggregate_id"`
    AggregateType string    `json:"aggregate_type"`
}

func NewBaseDomainEvent(eventType, aggregateID, aggregateType, correlationID string) BaseDomainEvent {
    return BaseDomainEvent{
        EventID:       uuid.New().String(),
        EventType:     eventType,
        EventVersion:  "1.0",
        Timestamp:     time.Now().UTC(),
        CorrelationID: correlationID,
        AggregateID:   aggregateID,
        AggregateType: aggregateType,
    }
}

// Specific domain event
type {{event-name}} struct {
    BaseDomainEvent
    Payload {{event-name}}Payload `json:"payload"`
}

func New{{event-name}}(aggregateID, correlationID string, payload {{event-name}}Payload) *{{event-name}} {
    return &{{event-name}}{
        BaseDomainEvent: NewBaseDomainEvent("{{event-type}}", aggregateID, "{{aggregate-type}}", correlationID),
        Payload:         payload,
    }
}
```

### Integration Events
```go
// Integration event for external systems
type {{integration-event}} struct {
    EventID       string                      `json:"event_id"`
    EventType     string                      `json:"event_type"`
    EventVersion  string                      `json:"event_version"`
    Timestamp     time.Time                   `json:"timestamp"`
    Source        string                      `json:"source"`
    Payload       {{integration-event}}Payload `json:"payload"`
}

// Integration event payload with backward compatibility
type {{integration-event}}Payload struct {
    // Required fields (always present)
    {{#each required-fields}}
    {{go-name}}  {{go-type}}  `json:"{{name}}"`
    {{/each}}

    // Optional fields (for backward compatibility)
    {{#each optional-fields}}
    {{go-name}}  *{{go-type}} `json:"{{name}},omitempty"`
    {{/each}}
}
```

### Command Events
```go
// Command event for async operations
type {{command-event}} struct {
    CommandID     string                   `json:"command_id"`
    CommandType   string                   `json:"command_type"`
    Timestamp     time.Time                `json:"timestamp"`
    CorrelationID string                   `json:"correlation_id"`
    Timeout       time.Duration            `json:"timeout"`
    Payload       {{command-event}}Payload `json:"payload"`
}

func New{{command-event}}(correlationID string, payload {{command-event}}Payload) *{{command-event}} {
    return &{{command-event}}{
        CommandID:     uuid.New().String(),
        CommandType:   "{{command-type}}",
        Timestamp:     time.Now().UTC(),
        CorrelationID: correlationID,
        Timeout:       {{default-timeout}},
        Payload:       payload,
    }
}
```

## Event Producers

### Event Publisher Interface
```go
type EventPublisher interface {
    Publish(ctx context.Context, topic string, event interface{}) error
    PublishBatch(ctx context.Context, topic string, events []interface{}) error
    PublishWithKey(ctx context.Context, topic string, key string, event interface{}) error
}

type eventPublisher struct {
    broker    MessageBroker
    codec     EventCodec
    metrics   MetricsCollector
    logger    Logger
}

func NewEventPublisher(broker MessageBroker, codec EventCodec, metrics MetricsCollector, logger Logger) EventPublisher {
    return &eventPublisher{
        broker:  broker,
        codec:   codec,
        metrics: metrics,
        logger:  logger,
    }
}

func (p *eventPublisher) Publish(ctx context.Context, topic string, event interface{}) error {
    // Add tracing
    ctx, span := p.tracer.Start(ctx, "publish_event")
    defer span.End()

    // Encode event
    data, err := p.codec.Encode(event)
    if err != nil {
        p.metrics.IncrementCounter("event_encode_error", map[string]string{"topic": topic})
        return fmt.Errorf("encode event: %w", err)
    }

    // Publish to broker
    start := time.Now()
    err = p.broker.Publish(ctx, topic, data)
    duration := time.Since(start)

    // Record metrics
    if err != nil {
        p.metrics.IncrementCounter("event_publish_error", map[string]string{"topic": topic})
        return fmt.Errorf("publish event: %w", err)
    }

    p.metrics.IncrementCounter("event_published", map[string]string{"topic": topic})
    p.metrics.RecordHistogram("event_publish_duration", duration.Milliseconds(), map[string]string{"topic": topic})

    p.logger.Info("event published",
        "topic", topic,
        "event_type", getEventType(event),
        "duration_ms", duration.Milliseconds(),
    )

    return nil
}
```

### Outbox Pattern Implementation
```go
// Outbox table for transactional event publishing
type OutboxEvent struct {
    ID            int64     `db:"id"`
    AggregateID   string    `db:"aggregate_id"`
    AggregateType string    `db:"aggregate_type"`
    EventType     string    `db:"event_type"`
    EventData     []byte    `db:"event_data"`
    Topic         string    `db:"topic"`
    CreatedAt     time.Time `db:"created_at"`
    ProcessedAt   *time.Time `db:"processed_at"`
}

// Outbox repository
type OutboxRepository interface {
    Save(ctx context.Context, tx *sql.Tx, event *OutboxEvent) error
    GetPending(ctx context.Context, limit int) ([]*OutboxEvent, error)
    MarkProcessed(ctx context.Context, ids []int64) error
    DeleteProcessed(ctx context.Context, before time.Time) error
}

// Outbox processor
type OutboxProcessor struct {
    repo      OutboxRepository
    publisher EventPublisher
    interval  time.Duration
    batchSize int
}

func (p *OutboxProcessor) Start(ctx context.Context) error {
    ticker := time.NewTicker(p.interval)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        case <-ticker.C:
            if err := p.processEvents(ctx); err != nil {
                // Log error but continue processing
                log.Printf("failed to process outbox events: %v", err)
            }
        }
    }
}

func (p *OutboxProcessor) processEvents(ctx context.Context) error {
    events, err := p.repo.GetPending(ctx, p.batchSize)
    if err != nil {
        return err
    }

    if len(events) == 0 {
        return nil
    }

    processedIDs := make([]int64, 0, len(events))

    for _, event := range events {
        // Decode event
        var domainEvent interface{}
        if err := json.Unmarshal(event.EventData, &domainEvent); err != nil {
            log.Printf("failed to unmarshal event %d: %v", event.ID, err)
            continue
        }

        // Publish event
        if err := p.publisher.Publish(ctx, event.Topic, domainEvent); err != nil {
            log.Printf("failed to publish event %d: %v", event.ID, err)
            continue
        }

        processedIDs = append(processedIDs, event.ID)
    }

    // Mark events as processed
    if len(processedIDs) > 0 {
        return p.repo.MarkProcessed(ctx, processedIDs)
    }

    return nil
}

// Service method with outbox pattern
func (s *Service) CreateEntityWithEvents(ctx context.Context, entity *Entity) error {
    return s.db.WithTransaction(ctx, func(tx *sql.Tx) error {
        // 1. Persist entity
        if err := s.entityRepo.CreateWithTx(ctx, tx, entity); err != nil {
            return err
        }

        // 2. Create domain event
        event := NewEntityCreated(entity.ID, entity)

        // 3. Serialize event
        eventData, err := json.Marshal(event)
        if err != nil {
            return err
        }

        // 4. Save to outbox (same transaction)
        outboxEvent := &OutboxEvent{
            AggregateID:   entity.ID,
            AggregateType: "Entity",
            EventType:     "EntityCreated",
            EventData:     eventData,
            Topic:         "entity.events",
            CreatedAt:     time.Now(),
        }

        return s.outboxRepo.Save(ctx, tx, outboxEvent)
    })
}
```

## Event Consumers

### Event Handler Interface
```go
type EventHandler interface {
    Handle(ctx context.Context, event interface{}) error
    EventType() string
}

type EventConsumer interface {
    Subscribe(ctx context.Context, topic string, handler EventHandler) error
    SubscribeWithGroup(ctx context.Context, topic, group string, handler EventHandler) error
    Close() error
}

// Specific event handler
type {{event-name}}Handler struct {
    service {{service-name}}Service
    logger  Logger
}

func New{{event-name}}Handler(service {{service-name}}Service, logger Logger) EventHandler {
    return &{{event-name}}Handler{
        service: service,
        logger:  logger,
    }
}

func (h *{{event-name}}Handler) EventType() string {
    return "{{event-type}}"
}

func (h *{{event-name}}Handler) Handle(ctx context.Context, event interface{}) error {
    evt, ok := event.(*{{event-name}})
    if !ok {
        return fmt.Errorf("unexpected event type: %T", event)
    }

    h.logger.Info("handling event",
        "event_id", evt.EventID,
        "event_type", evt.EventType,
        "correlation_id", evt.CorrelationID,
    )

    // Process event
    if err := h.service.Process{{event-name}}(ctx, evt); err != nil {
        h.logger.Error("failed to process event",
            "event_id", evt.EventID,
            "error", err,
        )
        return err
    }

    return nil
}
```

### Event Router
```go
type EventRouter struct {
    handlers map[string]EventHandler
    mu       sync.RWMutex
}

func NewEventRouter() *EventRouter {
    return &EventRouter{
        handlers: make(map[string]EventHandler),
    }
}

func (r *EventRouter) Register(handler EventHandler) {
    r.mu.Lock()
    defer r.mu.Unlock()
    r.handlers[handler.EventType()] = handler
}

func (r *EventRouter) Route(ctx context.Context, eventType string, event interface{}) error {
    r.mu.RLock()
    handler, exists := r.handlers[eventType]
    r.mu.RUnlock()

    if !exists {
        return fmt.Errorf("no handler registered for event type: %s", eventType)
    }

    return handler.Handle(ctx, event)
}
```

### Idempotent Event Processing
```go
// Processed events tracking
type ProcessedEvent struct {
    EventID       string    `db:"event_id"`
    EventType     string    `db:"event_type"`
    ProcessedAt   time.Time `db:"processed_at"`
    CorrelationID string    `db:"correlation_id"`
}

type IdempotentEventHandler struct {
    handler   EventHandler
    processed ProcessedEventRepository
}

func (h *IdempotentEventHandler) Handle(ctx context.Context, event interface{}) error {
    eventID := getEventID(event)

    // Check if already processed
    exists, err := h.processed.Exists(ctx, eventID)
    if err != nil {
        return fmt.Errorf("check processed event: %w", err)
    }

    if exists {
        // Event already processed, skip
        return nil
    }

    // Process event
    if err := h.handler.Handle(ctx, event); err != nil {
        return err
    }

    // Mark as processed
    processed := &ProcessedEvent{
        EventID:       eventID,
        EventType:     getEventType(event),
        ProcessedAt:   time.Now(),
        CorrelationID: getCorrelationID(event),
    }

    return h.processed.Save(ctx, processed)
}
```

## Event Streaming

{{#if broker == "kafka"}}
### Kafka Configuration
```go
type KafkaConfig struct {
    Brokers         []string
    Topic           string
    ConsumerGroup   string
    SessionTimeout  time.Duration
    AutoCommit      bool
    InitialOffset   string
    Partitions      int
    ReplicationFactor int
}

type KafkaPublisher struct {
    producer sarama.SyncProducer
    config   *KafkaConfig
}

func NewKafkaPublisher(config *KafkaConfig) (*KafkaPublisher, error) {
    cfg := sarama.NewConfig()
    cfg.Producer.RequiredAcks = sarama.WaitForAll
    cfg.Producer.Retry.Max = 5
    cfg.Producer.Return.Successes = true
    cfg.Producer.Compression = sarama.CompressionSnappy

    producer, err := sarama.NewSyncProducer(config.Brokers, cfg)
    if err != nil {
        return nil, err
    }

    return &KafkaPublisher{
        producer: producer,
        config:   config,
    }, nil
}

func (p *KafkaPublisher) Publish(ctx context.Context, topic string, event interface{}) error {
    data, err := json.Marshal(event)
    if err != nil {
        return err
    }

    msg := &sarama.ProducerMessage{
        Topic: topic,
        Value: sarama.ByteEncoder(data),
        Headers: []sarama.RecordHeader{
            {Key: []byte("event_type"), Value: []byte(getEventType(event))},
            {Key: []byte("correlation_id"), Value: []byte(getCorrelationID(event))},
        },
    }

    partition, offset, err := p.producer.SendMessage(msg)
    if err != nil {
        return fmt.Errorf("kafka publish: %w", err)
    }

    log.Printf("Event published to partition %d at offset %d", partition, offset)
    return nil
}

type KafkaConsumer struct {
    consumer sarama.ConsumerGroup
    router   *EventRouter
    config   *KafkaConfig
}

func (c *KafkaConsumer) Subscribe(ctx context.Context) error {
    handler := &kafkaConsumerGroupHandler{
        router: c.router,
    }

    for {
        if err := c.consumer.Consume(ctx, []string{c.config.Topic}, handler); err != nil {
            return err
        }

        if ctx.Err() != nil {
            return ctx.Err()
        }
    }
}

type kafkaConsumerGroupHandler struct {
    router *EventRouter
}

func (h *kafkaConsumerGroupHandler) Setup(sarama.ConsumerGroupSession) error {
    return nil
}

func (h *kafkaConsumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error {
    return nil
}

func (h *kafkaConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
    for message := range claim.Messages() {
        var event interface{}
        if err := json.Unmarshal(message.Value, &event); err != nil {
            log.Printf("Failed to unmarshal event: %v", err)
            continue
        }

        eventType := getHeaderValue(message.Headers, "event_type")

        if err := h.router.Route(session.Context(), eventType, event); err != nil {
            log.Printf("Failed to route event: %v", err)
            // Don't mark as processed if handler fails
            continue
        }

        session.MarkMessage(message, "")
    }

    return nil
}
```
{{/if}}

{{#if broker == "nats"}}
### NATS Streaming Configuration
```go
type NATSConfig struct {
    URL           string
    ClusterID     string
    ClientID      string
    DurableName   string
    MaxInFlight   int
    AckWait       time.Duration
}

type NATSPublisher struct {
    conn   stan.Conn
    config *NATSConfig
}

func NewNATSPublisher(config *NATSConfig) (*NATSPublisher, error) {
    conn, err := stan.Connect(
        config.ClusterID,
        config.ClientID,
        stan.NatsURL(config.URL),
    )
    if err != nil {
        return nil, err
    }

    return &NATSPublisher{conn: conn, config: config}, nil
}

func (p *NATSPublisher) Publish(ctx context.Context, subject string, event interface{}) error {
    data, err := json.Marshal(event)
    if err != nil {
        return err
    }

    return p.conn.Publish(subject, data)
}

type NATSConsumer struct {
    conn   stan.Conn
    router *EventRouter
    config *NATSConfig
}

func (c *NATSConsumer) Subscribe(ctx context.Context, subject string) error {
    _, err := c.conn.Subscribe(
        subject,
        c.messageHandler,
        stan.DurableName(c.config.DurableName),
        stan.SetManualAckMode(),
        stan.MaxInflight(c.config.MaxInFlight),
        stan.AckWait(c.config.AckWait),
    )

    return err
}

func (c *NATSConsumer) messageHandler(msg *stan.Msg) {
    var event interface{}
    if err := json.Unmarshal(msg.Data, &event); err != nil {
        log.Printf("Failed to unmarshal event: %v", err)
        return
    }

    eventType := getEventType(event)

    if err := c.router.Route(context.Background(), eventType, event); err != nil {
        log.Printf("Failed to route event: %v", err)
        return
    }

    msg.Ack()
}
```
{{/if}}

## Event Sourcing

### Event Store
```go
type EventStore interface {
    AppendEvent(ctx context.Context, aggregateID string, event DomainEvent) error
    GetEvents(ctx context.Context, aggregateID string) ([]DomainEvent, error)
    GetEventsSince(ctx context.Context, aggregateID string, version int) ([]DomainEvent, error)
    GetAllEvents(ctx context.Context, fromVersion int64) ([]DomainEvent, error)
}

type eventStore struct {
    db *sql.DB
}

func (s *eventStore) AppendEvent(ctx context.Context, aggregateID string, event DomainEvent) error {
    query := `
        INSERT INTO event_store (
            aggregate_id, aggregate_type, event_type,
            event_version, event_data, created_at
        ) VALUES ($1, $2, $3, $4, $5, $6)
    `

    data, err := json.Marshal(event)
    if err != nil {
        return err
    }

    _, err = s.db.ExecContext(ctx, query,
        aggregateID,
        event.GetAggregateType(),
        event.GetEventType(),
        event.GetEventVersion(),
        data,
        event.GetTimestamp(),
    )

    return err
}

type Aggregate interface {
    GetID() string
    GetVersion() int
    Apply(event DomainEvent) error
}

func RehydrateAggregate(ctx context.Context, store EventStore, aggregate Aggregate) error {
    events, err := store.GetEvents(ctx, aggregate.GetID())
    if err != nil {
        return err
    }

    for _, event := range events {
        if err := aggregate.Apply(event); err != nil {
            return err
        }
    }

    return nil
}
```

## Event Versioning

### Schema Evolution
```go
type EventVersionHandler interface {
    UpgradeEvent(event interface{}) (interface{}, error)
    GetVersion() string
}

// V1 Event
type UserCreatedV1 struct {
    UserID string `json:"user_id"`
    Email  string `json:"email"`
}

// V2 Event (added name field)
type UserCreatedV2 struct {
    UserID string `json:"user_id"`
    Email  string `json:"email"`
    Name   string `json:"name"`
}

// Version handler
type UserCreatedVersionHandler struct{}

func (h *UserCreatedVersionHandler) UpgradeEvent(event interface{}) (interface{}, error) {
    v1, ok := event.(*UserCreatedV1)
    if !ok {
        return event, nil
    }

    // Upgrade from V1 to V2
    return &UserCreatedV2{
        UserID: v1.UserID,
        Email:  v1.Email,
        Name:   "", // Default value for new field
    }, nil
}
```

## Monitoring and Observability

### Event Metrics
```go
type EventMetrics struct {
    published     *prometheus.CounterVec
    consumed      *prometheus.CounterVec
    processingTime *prometheus.HistogramVec
    errors        *prometheus.CounterVec
}

func NewEventMetrics() *EventMetrics {
    return &EventMetrics{
        published: prometheus.NewCounterVec(
            prometheus.CounterOpts{
                Name: "events_published_total",
                Help: "Total number of events published",
            },
            []string{"event_type", "topic"},
        ),
        consumed: prometheus.NewCounterVec(
            prometheus.CounterOpts{
                Name: "events_consumed_total",
                Help: "Total number of events consumed",
            },
            []string{"event_type", "topic"},
        ),
        processingTime: prometheus.NewHistogramVec(
            prometheus.HistogramOpts{
                Name:    "event_processing_duration_seconds",
                Help:    "Event processing duration",
                Buckets: prometheus.DefBuckets,
            },
            []string{"event_type"},
        ),
        errors: prometheus.NewCounterVec(
            prometheus.CounterOpts{
                Name: "event_errors_total",
                Help: "Total number of event errors",
            },
            []string{"event_type", "error_type"},
        ),
    }
}
```

### Distributed Tracing
```go
func (p *eventPublisher) PublishWithTracing(ctx context.Context, topic string, event DomainEvent) error {
    // Start span
    ctx, span := otel.Tracer("event-publisher").Start(ctx, "publish-event")
    defer span.End()

    // Add event attributes
    span.SetAttributes(
        attribute.String("event.type", event.GetEventType()),
        attribute.String("event.id", event.GetEventID()),
        attribute.String("event.aggregate_id", event.GetAggregateID()),
    )

    // Inject trace context into event metadata
    carrier := propagation.MapCarrier{}
    otel.GetTextMapPropagator().Inject(ctx, carrier)

    // Add trace context to event
    // ... publish event

    return nil
}
```
