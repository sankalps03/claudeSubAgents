# {{task-id}}: {{publisher-name}}

```yaml
task:
  id: "{{task-id}}"
  use_case: "{{use-case-id}}"
  phase: {{phase}}
  type: "event-publisher"
  name: "{{publisher-name}}"
  priority: "{{priority}}"

metadata:
  event_type: "{{event-type}}"
  subject: "{{nats-subject}}"
  publisher_name: "{{publisher-name}}"
  file_path: "{{file-path}}"
  package: "{{package-name}}"
  parallel: {{can-parallelize}}
  estimated_minutes: {{estimated-minutes}}

specification:
  event:
    type: "{{event-type}}"
    subject: "{{nats-subject}}"
    description: "{{description}}"
    purpose: "{{purpose}}"

  event_schema:
    name: "{{event-struct}}"
    version: "{{event-version}}"
    fields:
      {{#each event-fields}}
      {{name}}:
        type: "{{type}}"
        required: {{required}}
        description: "{{description}}"
        example: {{example}}
        {{#if validation}}
        validation: "{{validation}}"
        {{/if}}
      {{/each}}

  metadata_fields:
    event_id:
      type: "string"
      format: "uuid"
      description: "Unique event identifier"
      auto_generated: true

    event_type:
      type: "string"
      description: "Event type identifier"
      value: "{{event-type}}"

    timestamp:
      type: "time.Time"
      description: "Event occurrence timestamp"
      auto_generated: true

    source_service:
      type: "string"
      description: "Service that published the event"
      value: "{{service-name}}"

    correlation_id:
      type: "string"
      description: "Request correlation ID"
      required: false

    {{#if tenant-isolated}}
    tenant_id:
      type: "string"
      description: "Tenant identifier for multi-tenancy"
      required: true
    {{/if}}

  publishing_rules:
    timing: "{{publishing-timing}}"  # synchronous, asynchronous, transactional
    guarantee: "{{delivery-guarantee}}"  # at-least-once, at-most-once, exactly-once
    retry_policy:
      enabled: {{retry-enabled}}
      max_attempts: {{max-retry-attempts}}
      backoff_strategy: "{{backoff-strategy}}"  # exponential, linear, constant

    {{#if ordering-required}}
    ordering:
      required: true
      partition_key: "{{partition-key}}"
    {{/if}}

  triggers:
    {{#each triggers}}
    - trigger_point: "{{trigger-point}}"
      condition: "{{condition}}"
      description: "{{description}}"
    {{/each}}

implementation:
  gen_agent: "/gen-event-publisher"
  gen_agent_params:
    event_type: "{{event-type}}"
    subject: "{{nats-subject}}"
    timing: "{{publishing-timing}}"
    guarantee: "{{delivery-guarantee}}"
    {{#if schema-validation}}
    validate_schema: true
    {{/if}}
    {{#if idempotent}}
    idempotent: true
    {{/if}}

  publisher_structure:
    interface: |
      type {{publisher-interface}} interface {
          Publish(ctx context.Context, event *{{event-struct}}) error
          {{#if batch-support}}
          PublishBatch(ctx context.Context, events []*{{event-struct}}) error
          {{/if}}
      }

    implementation: |
      type {{publisher-impl}} struct {
          js        nats.JetStreamContext
          logger    *slog.Logger
          validator *validator.Validate
          {{#if metrics}}
          metrics   metrics.Publisher
          {{/if}}
          {{#if tracing}}
          tracer    trace.Tracer
          {{/if}}
      }

  publishing_flow:
    steps:
      1:
        step: "Validate event data"
        code: |
          if err := p.validator.Struct(event); err != nil {
              p.logger.Error("Event validation failed",
                  "event_type", "{{event-type}}",
                  "error", err)
              return fmt.Errorf("invalid event: %w", err)
          }

      2:
        step: "Enrich event metadata"
        code: |
          event.EventID = uuid.New().String()
          event.EventType = "{{event-type}}"
          event.Timestamp = time.Now().UTC()
          event.SourceService = "{{service-name}}"

          {{#if correlation-id}}
          if correlationID := ctx.Value("correlation_id"); correlationID != nil {
              event.CorrelationID = correlationID.(string)
          }
          {{/if}}

          {{#if tenant-isolated}}
          if tenantID := ctx.Value("tenant_id"); tenantID != nil {
              event.TenantID = tenantID.(string)
          } else {
              return errors.New("tenant_id required for event publishing")
          }
          {{/if}}

      {{#if tracing}}
      3:
        step: "Start distributed tracing span"
        code: |
          ctx, span := p.tracer.Start(ctx, "publish.{{event-type}}")
          defer span.End()

          span.SetAttributes(
              attribute.String("event.type", "{{event-type}}"),
              attribute.String("event.id", event.EventID),
          )
      {{/if}}

      4:
        step: "Serialize event to JSON"
        code: |
          eventData, err := json.Marshal(event)
          if err != nil {
              p.logger.Error("Failed to marshal event",
                  "event_type", "{{event-type}}",
                  "error", err)
              return fmt.Errorf("event serialization failed: %w", err)
          }

      5:
        step: "Prepare NATS message"
        code: |
          msg := &nats.Msg{
              Subject: "{{nats-subject}}",
              Data:    eventData,
              Header:  nats.Header{},
          }

          msg.Header.Set("Nats-Msg-Id", event.EventID)
          msg.Header.Set("Content-Type", "application/json")
          msg.Header.Set("Event-Type", "{{event-type}}")
          msg.Header.Set("Event-Version", "{{event-version}}")

          {{#if correlation-id}}
          if event.CorrelationID != "" {
              msg.Header.Set("Correlation-Id", event.CorrelationID)
          }
          {{/if}}

          {{#if tracing}}
          // Inject trace context
          otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(msg.Header))
          {{/if}}

      6:
        step: "Publish to NATS JetStream"
        code: |
          {{#if retry-enabled}}
          var pubAck *nats.PubAck
          err = retry.Do(
              func() error {
                  var publishErr error
                  pubAck, publishErr = p.js.PublishMsg(msg)
                  return publishErr
              },
              retry.Attempts({{max-retry-attempts}}),
              retry.Delay(time.Millisecond * {{retry-delay}}),
              retry.DelayType(retry.{{backoff-strategy}}),
          )
          {{else}}
          pubAck, err := p.js.PublishMsg(msg)
          {{/if}}

          if err != nil {
              p.logger.Error("Failed to publish event",
                  "event_type", "{{event-type}}",
                  "subject", "{{nats-subject}}",
                  "error", err)
              {{#if metrics}}
              p.metrics.RecordPublishError("{{event-type}}")
              {{/if}}
              return fmt.Errorf("event publishing failed: %w", err)
          }

      7:
        step: "Log and track success"
        code: |
          p.logger.Info("Event published successfully",
              "event_type", "{{event-type}}",
              "event_id", event.EventID,
              "subject", "{{nats-subject}}",
              "stream", pubAck.Stream,
              "sequence", pubAck.Sequence)

          {{#if metrics}}
          p.metrics.RecordPublishSuccess("{{event-type}}", time.Since(event.Timestamp))
          {{/if}}

          return nil

  {{#if batch-support}}
  batch_publishing:
    method: "PublishBatch"
    implementation: |
      func (p *{{publisher-impl}}) PublishBatch(ctx context.Context, events []*{{event-struct}}) error {
          if len(events) == 0 {
              return nil
          }

          var errors []error
          for _, event := range events {
              if err := p.Publish(ctx, event); err != nil {
                  errors = append(errors, err)
              }
          }

          if len(errors) > 0 {
              return fmt.Errorf("batch publish had %d failures: %v", len(errors), errors)
          }

          return nil
      }
  {{/if}}

  structs_to_create:
    event:
      name: "{{event-struct}}"
      package: "{{events-package}}"
      fields:
        - name: "EventID"
          type: "string"
          json_tag: "event_id"

        - name: "EventType"
          type: "string"
          json_tag: "event_type"

        - name: "Timestamp"
          type: "time.Time"
          json_tag: "timestamp"

        - name: "SourceService"
          type: "string"
          json_tag: "source_service"

        {{#if correlation-id}}
        - name: "CorrelationID"
          type: "string"
          json_tag: "correlation_id,omitempty"
        {{/if}}

        {{#if tenant-isolated}}
        - name: "TenantID"
          type: "string"
          json_tag: "tenant_id"
          validate_tag: "required"
        {{/if}}

        {{#each event-fields}}
        - name: "{{name}}"
          type: "{{go-type}}"
          json_tag: "{{json-tag}}"
          {{#if validation}}
          validate_tag: "{{validate-tag}}"
          {{/if}}
        {{/each}}

    publisher:
      name: "{{publisher-impl}}"
      constructor: |
        func New{{publisher-impl}}(
            js nats.JetStreamContext,
            logger *slog.Logger,
            {{#if metrics}}
            metrics metrics.Publisher,
            {{/if}}
            {{#if tracing}}
            tracer trace.Tracer,
            {{/if}}
        ) *{{publisher-impl}} {
            return &{{publisher-impl}}{
                js:        js,
                logger:    logger,
                validator: validator.New(),
                {{#if metrics}}
                metrics:   metrics,
                {{/if}}
                {{#if tracing}}
                tracer:    tracer,
                {{/if}}
            }
        }

testing:
  contract_tests:
    - name: "Test{{event-struct}}_Schema"
      description: "Validate event schema structure"
      type: "contract"
      file: "tests/contract/{{event-type-snake}}_test.go"
      test_cases:
        - "All required fields present"
        - "Field types correct"
        - "JSON serialization matches schema"
      initial_state: "FAILING"

    - name: "Test{{event-struct}}_Validation"
      description: "Validate event validation rules"
      type: "contract"
      file: "tests/contract/{{event-type-snake}}_test.go"
      initial_state: "FAILING"

  integration_tests:
    - name: "TestPublisher_{{publisher-name}}_Success"
      description: "Test successful event publishing"
      setup:
        - "Start NATS JetStream test server"
        - "Create test stream and subject"
        - "Initialize publisher"
      test_steps:
        - "Create valid event"
        - "Publish event"
        - "Assert no error returned"
        - "Verify event in NATS stream"
        - "Validate event metadata"
      teardown:
        - "Clean up NATS resources"
      file: "tests/integration/{{publisher-name-snake}}_test.go"

    - name: "TestPublisher_{{publisher-name}}_ValidationError"
      description: "Test validation error handling"
      test_cases:
        {{#each validation-test-cases}}
        - invalid_field: "{{field}}"
          error_expected: "{{error}}"
        {{/each}}
      file: "tests/integration/{{publisher-name-snake}}_test.go"

    {{#if retry-enabled}}
    - name: "TestPublisher_{{publisher-name}}_RetryLogic"
      description: "Test retry mechanism on failures"
      test_steps:
        - "Mock NATS to fail first {{max-retry-attempts-minus-1}} attempts"
        - "Publish event"
        - "Assert retry attempts made"
        - "Assert eventual success"
      file: "tests/integration/{{publisher-name-snake}}_test.go"
    {{/if}}

    {{#if batch-support}}
    - name: "TestPublisher_{{publisher-name}}_BatchPublish"
      description: "Test batch publishing functionality"
      test_steps:
        - "Create batch of events"
        - "Publish batch"
        - "Verify all events in stream"
      file: "tests/integration/{{publisher-name-snake}}_test.go"
    {{/if}}

  unit_tests:
    - name: "Test{{publisher-impl}}_EventEnrichment"
      description: "Test event metadata enrichment"
      file: "internal/events/{{publisher-name-snake}}_test.go"

    - name: "Test{{publisher-impl}}_Serialization"
      description: "Test event serialization"
      file: "internal/events/{{publisher-name-snake}}_test.go"

dependencies:
  imports:
    - "github.com/nats-io/nats.go"
    - "{{module-path}}/internal/events"
    - "github.com/google/uuid"
    - "encoding/json"
    - "time"
    {{#if validation}}
    - "github.com/go-playground/validator/v10"
    {{/if}}
    {{#if retry-enabled}}
    - "github.com/avast/retry-go"
    {{/if}}
    {{#if tracing}}
    - "go.opentelemetry.io/otel"
    - "go.opentelemetry.io/otel/trace"
    - "go.opentelemetry.io/otel/attribute"
    {{/if}}

  components:
    - id: "{{nats-component-id}}"
      type: "infrastructure"
      reason: "NATS JetStream for event publishing"

    {{#if metrics}}
    - id: "{{metrics-component-id}}"
      type: "infrastructure"
      reason: "Metrics collection"
    {{/if}}

    {{#if tracing}}
    - id: "{{tracing-component-id}}"
      type: "infrastructure"
      reason: "Distributed tracing"
    {{/if}}

  jetstream_config:
    stream:
      name: "{{stream-name}}"
      subjects: ["{{nats-subject}}"]
      retention: "{{retention-policy}}"  # limits, interest, workqueue
      storage: "{{storage-type}}"  # file, memory
      max_age: "{{max-age}}"
      max_msgs: {{max-messages}}
      {{#if replicas}}
      replicas: {{replicas}}
      {{/if}}

acceptance_criteria:
  - criterion: "Event publishes successfully to {{nats-subject}}"
    verification: "Integration test passes"

  - criterion: "Event schema includes all required fields"
    verification: "Contract test passes"

  - criterion: "Event metadata auto-populated correctly"
    verification: "Unit test passes"

  - criterion: "Invalid events rejected with validation errors"
    verification: "Integration test passes"

  {{#if retry-enabled}}
  - criterion: "Retry logic handles transient failures"
    verification: "Integration test passes"
  {{/if}}

  {{#if idempotent}}
  - criterion: "Duplicate events deduplicated by message ID"
    verification: "Integration test with duplicate publishes"
  {{/if}}

  {{#if metrics}}
  - criterion: "Metrics recorded for publish success/failure"
    verification: "Metrics assertions in tests"
  {{/if}}

performance_requirements:
  latency:
    p50: "{{p50-target}}"
    p95: "{{p95-target}}"
    p99: "{{p99-target}}"
  throughput: "{{throughput-target}} events/s"
  {{#if batch-support}}
  batch_size: "{{max-batch-size}} events"
  {{/if}}

constitution_compliance:
  {{#each constitution-checks}}
  - rule: "{{rule}}"
    compliant: {{compliant}}
    {{#if not compliant}}
    justification: "{{justification}}"
    {{/if}}
  {{/each}}

documentation:
  event_catalog:
    path: "docs/events/{{event-type}}.md"
    content: |
      # {{event-type}}

      ## Description
      {{description}}

      ## Subject
      `{{nats-subject}}`

      ## Schema
      ```json
      {{event-schema-json}}
      ```

      ## Published When
      {{#each triggers}}
      - {{description}}
      {{/each}}

      ## Consumers
      - {{consumers-list}}

tracking:
  status: "pending"
  assigned_to: null
  started_at: null
  completed_at: null
  contract_test_passing: false
  integration_test_passing: false
  code_reviewed: false
  deployed: false
  stream_configured: false
```
