# Event Definition: {{event-name}}

## Event Overview
**Event Name**: {{event-name}}
**Schema Format**: {{schema}}
**Version**: {{version}}
**Broker**: {{broker}}
**Retry**: {{retry}}
**Ordering**: {{ordering}}

## Event Schema

### Schema Definition
```{{schema-format}}
{{#if schema == "json"}}
{
  "$schema": "http://json-schema.org/draft-07/schema#",
  "title": "{{event-name}}",
  "type": "object",
  "required": [
    {{#each required-fields}}
    "{{name}}"{{#unless @last}},{{/unless}}
    {{/each}}
  ],
  "properties": {
    "eventID": {
      "type": "string",
      "format": "uuid",
      "description": "Unique event identifier"
    },
    "eventType": {
      "type": "string",
      "const": "{{event-type}}",
      "description": "Event type identifier"
    },
    "version": {
      "type": "string",
      "const": "{{version}}",
      "description": "Event schema version"
    },
    "timestamp": {
      "type": "string",
      "format": "date-time",
      "description": "Event timestamp"
    },
    "source": {
      "type": "string",
      "description": "Event source service"
    },
    "data": {
      "type": "object",
      "properties": {
        {{#each data-fields}}
        "{{name}}": {
          "type": "{{type}}",
          "description": "{{description}}"
        }{{#unless @last}},{{/unless}}
        {{/each}}
      }
    },
    "metadata": {
      "type": "object",
      "properties": {
        "correlationID": {"type": "string"},
        "causationID": {"type": "string"},
        "traceID": {"type": "string"}
      }
    }
  }
}
{{/if}}

{{#if schema == "avro"}}
{
  "type": "record",
  "name": "{{event-name}}",
  "namespace": "{{namespace}}",
  "fields": [
    {"name": "eventID", "type": "string"},
    {"name": "eventType", "type": "string", "default": "{{event-type}}"},
    {"name": "version", "type": "string", "default": "{{version}}"},
    {"name": "timestamp", "type": "long", "logicalType": "timestamp-millis"},
    {"name": "source", "type": "string"},
    {
      "name": "data",
      "type": {
        "type": "record",
        "name": "{{event-name}}Data",
        "fields": [
          {{#each data-fields}}
          {"name": "{{name}}", "type": "{{avro-type}}"}{{#unless @last}},{{/unless}}
          {{/each}}
        ]
      }
    },
    {
      "name": "metadata",
      "type": {
        "type": "record",
        "name": "EventMetadata",
        "fields": [
          {"name": "correlationID", "type": ["null", "string"], "default": null},
          {"name": "causationID", "type": ["null", "string"], "default": null},
          {"name": "traceID", "type": ["null", "string"], "default": null}
        ]
      }
    }
  ]
}
{{/if}}

{{#if schema == "protobuf"}}
syntax = "proto3";

package {{package}}.events.{{version}};

import "google/protobuf/timestamp.proto";

message {{event-name}} {
  string event_id = 1;
  string event_type = 2;
  string version = 3;
  google.protobuf.Timestamp timestamp = 4;
  string source = 5;
  {{event-name}}Data data = 6;
  EventMetadata metadata = 7;
}

message {{event-name}}Data {
  {{#each data-fields}}
  {{proto-type}} {{name}} = {{@index}};
  {{/each}}
}

message EventMetadata {
  string correlation_id = 1;
  string causation_id = 2;
  string trace_id = 3;
}
{{/if}}
```

### Go Struct Definition
```go
// {{event-name}} represents {{description}}
type {{event-name}} struct {
    EventID    string                `json:"eventID"`
    EventType  string                `json:"eventType"`
    Version    string                `json:"version"`
    Timestamp  time.Time             `json:"timestamp"`
    Source     string                `json:"source"`
    Data       {{event-name}}Data    `json:"data"`
    Metadata   EventMetadata         `json:"metadata"`
}

// {{event-name}}Data contains the event payload
type {{event-name}}Data struct {
    {{#each data-fields}}
    {{name}} {{go-type}} `json:"{{json-name}}"`
    {{/each}}
}

// EventMetadata contains event metadata
type EventMetadata struct {
    CorrelationID string `json:"correlationID,omitempty"`
    CausationID   string `json:"causationID,omitempty"`
    TraceID       string `json:"traceID,omitempty"`
}
```

## Publisher Implementation

### Event Publisher
```go
// {{event-name}}Publisher publishes {{event-name}} events
type {{event-name}}Publisher struct {
    {{#if broker == "nats"}}
    nc      *nats.Conn
    subject string
    {{/if}}
    {{#if broker == "kafka"}}
    producer sarama.SyncProducer
    topic    string
    {{/if}}
    logger  *slog.Logger
}

// New{{event-name}}Publisher creates a new event publisher
func New{{event-name}}Publisher({{constructor-params}}) *{{event-name}}Publisher {
    return &{{event-name}}Publisher{
        {{#if broker == "nats"}}
        nc:      nc,
        subject: "{{subject}}",
        {{/if}}
        {{#if broker == "kafka"}}
        producer: producer,
        topic:    "{{topic}}",
        {{/if}}
        logger:  logger,
    }
}

// Publish publishes a {{event-name}} event
func (p *{{event-name}}Publisher) Publish(ctx context.Context, data {{event-name}}Data) error {
    // Create event
    event := {{event-name}}{
        EventID:   uuid.New().String(),
        EventType: "{{event-type}}",
        Version:   "{{version}}",
        Timestamp: time.Now(),
        Source:    "{{source-service}}",
        Data:      data,
        Metadata: EventMetadata{
            CorrelationID: getCorrelationID(ctx),
            TraceID:       getTraceID(ctx),
        },
    }

    // Validate event
    if err := p.validateEvent(event); err != nil {
        return fmt.Errorf("event validation failed: %w", err)
    }

    // Serialize event
    payload, err := json.Marshal(event)
    if err != nil {
        return fmt.Errorf("marshal event: %w", err)
    }

    {{#if broker == "nats"}}
    // Publish to NATS
    if err := p.nc.Publish(p.subject, payload); err != nil {
        p.logger.Error("failed to publish event", "error", err)
        return fmt.Errorf("publish to NATS: %w", err)
    }
    {{/if}}

    {{#if broker == "kafka"}}
    // Publish to Kafka
    msg := &sarama.ProducerMessage{
        Topic: p.topic,
        Key:   sarama.StringEncoder(event.EventID),
        Value: sarama.ByteEncoder(payload),
        Headers: []sarama.RecordHeader{
            {Key: []byte("eventType"), Value: []byte(event.EventType)},
            {Key: []byte("version"), Value: []byte(event.Version)},
        },
    }

    partition, offset, err := p.producer.SendMessage(msg)
    if err != nil {
        p.logger.Error("failed to publish event", "error", err)
        return fmt.Errorf("publish to Kafka: %w", err)
    }

    p.logger.Debug("event published", "partition", partition, "offset", offset)
    {{/if}}

    p.logger.Info("event published",
        "eventID", event.EventID,
        "eventType", event.EventType,
    )

    return nil
}

func (p *{{event-name}}Publisher) validateEvent(event {{event-name}}) error {
    {{#each validations}}
    if {{condition}} {
        return errors.New("{{error-message}}")
    }
    {{/each}}
    return nil
}
```

## Subscriber Implementation

### Event Subscriber
```go
// {{event-name}}Subscriber subscribes to {{event-name}} events
type {{event-name}}Subscriber struct {
    {{#if broker == "nats"}}
    nc           *nats.Conn
    subscription *nats.Subscription
    subject      string
    {{/if}}
    {{#if broker == "kafka"}}
    consumer sarama.ConsumerGroup
    topic    string
    {{/if}}
    handler {{event-name}}Handler
    logger  *slog.Logger
}

// {{event-name}}Handler handles {{event-name}} events
type {{event-name}}Handler interface {
    Handle(ctx context.Context, event {{event-name}}) error
}

// New{{event-name}}Subscriber creates a new event subscriber
func New{{event-name}}Subscriber({{constructor-params}}, handler {{event-name}}Handler) *{{event-name}}Subscriber {
    return &{{event-name}}Subscriber{
        {{#if broker == "nats"}}
        nc:      nc,
        subject: "{{subject}}",
        {{/if}}
        {{#if broker == "kafka"}}
        consumer: consumer,
        topic:    "{{topic}}",
        {{/if}}
        handler: handler,
        logger:  logger,
    }
}

// Subscribe starts listening for events
func (s *{{event-name}}Subscriber) Subscribe(ctx context.Context) error {
    {{#if broker == "nats"}}
    var err error
    s.subscription, err = s.nc.Subscribe(s.subject, func(msg *nats.Msg) {
        s.handleMessage(ctx, msg.Data)
    })
    if err != nil {
        return fmt.Errorf("subscribe to NATS: %w", err)
    }

    s.logger.Info("subscribed to events", "subject", s.subject)
    {{/if}}

    {{#if broker == "kafka"}}
    handler := &consumerGroupHandler{
        subscriber: s,
        ctx:        ctx,
    }

    go func() {
        for {
            if err := s.consumer.Consume(ctx, []string{s.topic}, handler); err != nil {
                s.logger.Error("consumer error", "error", err)
            }

            if ctx.Err() != nil {
                return
            }
        }
    }()

    s.logger.Info("subscribed to events", "topic", s.topic)
    {{/if}}

    return nil
}

func (s *{{event-name}}Subscriber) handleMessage(ctx context.Context, data []byte) {
    // Deserialize event
    var event {{event-name}}
    if err := json.Unmarshal(data, &event); err != nil {
        s.logger.Error("failed to unmarshal event", "error", err)
        return
    }

    // Validate event version
    if event.Version != "{{version}}" {
        s.logger.Warn("unsupported event version",
            "expected", "{{version}}",
            "actual", event.Version,
        )
        return
    }

    s.logger.Info("processing event",
        "eventID", event.EventID,
        "eventType", event.EventType,
    )

    // Handle event with retry
    {{#if retry}}
    err := s.handleWithRetry(ctx, event)
    {{else}}
    err := s.handler.Handle(ctx, event)
    {{/if}}

    if err != nil {
        s.logger.Error("failed to handle event",
            "eventID", event.EventID,
            "error", err,
        )
        {{#if persistence}}
        s.storeFailedEvent(event, err)
        {{/if}}
        return
    }

    s.logger.Info("event processed successfully", "eventID", event.EventID)
}

{{#if retry}}
func (s *{{event-name}}Subscriber) handleWithRetry(ctx context.Context, event {{event-name}}) error {
    maxRetries := 3
    backoff := time.Second

    for attempt := 0; attempt < maxRetries; attempt++ {
        err := s.handler.Handle(ctx, event)
        if err == nil {
            return nil
        }

        if !isRetryable(err) {
            return err
        }

        s.logger.Warn("retrying event",
            "eventID", event.EventID,
            "attempt", attempt+1,
            "error", err,
        )

        time.Sleep(backoff)
        backoff *= 2
    }

    return fmt.Errorf("max retries exceeded")
}

func isRetryable(err error) bool {
    // Define retryable errors
    return errors.Is(err, ErrTemporary) || errors.Is(err, ErrServiceUnavailable)
}
{{/if}}

// Close stops the subscriber
func (s *{{event-name}}Subscriber) Close() error {
    {{#if broker == "nats"}}
    if s.subscription != nil {
        return s.subscription.Unsubscribe()
    }
    {{/if}}
    {{#if broker == "kafka"}}
    return s.consumer.Close()
    {{/if}}
    return nil
}
```

## Example Handler Implementation
```go
// Example{{event-name}}Handler is an example implementation
type Example{{event-name}}Handler struct {
    service *YourService
    logger  *slog.Logger
}

func (h *Example{{event-name}}Handler) Handle(ctx context.Context, event {{event-name}}) error {
    h.logger.Info("handling event", "eventID", event.EventID)

    // Process event data
    {{#each processing-steps}}
    // {{description}}
    if err := {{function-call}}; err != nil {
        return fmt.Errorf("{{error-message}}: %w", err)
    }
    {{/each}}

    return nil
}
```

## Event Versioning

### Migration from v1 to {{version}}
```go
// Migrate{{event-name}}V1ToV2 migrates event from v1 to v2
func Migrate{{event-name}}V1ToV2(v1Event {{event-name}}V1) {{event-name}} {
    return {{event-name}}{
        EventID:   v1Event.EventID,
        EventType: v1Event.EventType,
        Version:   "{{version}}",
        Timestamp: v1Event.Timestamp,
        Source:    v1Event.Source,
        Data: {{event-name}}Data{
            {{#each migration-mappings}}
            {{v2-field}}: {{v1-mapping}},
            {{/each}}
        },
        Metadata: v1Event.Metadata,
    }
}
```

## Testing

### Publisher Tests
```go
func Test{{event-name}}Publisher_Publish(t *testing.T) {
    // Setup
    {{test-setup}}

    publisher := New{{event-name}}Publisher({{test-constructor-params}})

    // Test data
    data := {{event-name}}Data{
        {{#each test-data}}
        {{name}}: {{value}},
        {{/each}}
    }

    // Publish event
    err := publisher.Publish(context.Background(), data)

    // Assert
    require.NoError(t, err)
}
```

### Subscriber Tests
```go
func Test{{event-name}}Subscriber_Handle(t *testing.T) {
    // Setup
    mockHandler := &Mock{{event-name}}Handler{}
    subscriber := New{{event-name}}Subscriber({{test-constructor-params}}, mockHandler)

    // Test event
    event := {{event-name}}{
        {{#each test-event-fields}}
        {{name}}: {{value}},
        {{/each}}
    }

    // Setup expectations
    mockHandler.On("Handle", mock.Anything, event).Return(nil)

    // Handle event
    data, _ := json.Marshal(event)
    subscriber.handleMessage(context.Background(), data)

    // Assert
    mockHandler.AssertExpectations(t)
}
```

## Documentation

### Event Documentation
```markdown
# {{event-name}}

## Description
{{detailed-description}}

## When is this event published?
{{publish-triggers}}

## Event Data
{{#each data-fields}}
- **{{name}}** ({{type}}): {{description}}
{{/each}}

## Example Event
\`\`\`json
{{example-event-json}}
\`\`\`

## Subscribers
{{#each subscribers}}
- {{service-name}}: {{purpose}}
{{/each}}

## Versioning
- Current version: {{version}}
- Previous versions: {{previous-versions}}
- Breaking changes: {{breaking-changes}}
```
