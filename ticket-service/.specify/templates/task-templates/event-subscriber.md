# {{task-id}}: {{subscriber-name}}

```yaml
task:
  id: "{{task-id}}"
  use_case: "{{use-case-id}}"
  phase: {{phase}}
  type: "event-subscriber"
  name: "{{subscriber-name}}"
  priority: "{{priority}}"

metadata:
  event_type: "{{event-type}}"
  subject: "{{nats-subject}}"
  consumer_name: "{{consumer-name}}"
  handler_name: "{{handler-name}}"
  file_path: "{{file-path}}"
  package: "{{package-name}}"
  parallel: {{can-parallelize}}
  estimated_minutes: {{estimated-minutes}}

specification:
  subscription:
    event_type: "{{event-type}}"
    subject: "{{nats-subject}}"
    consumer_name: "{{consumer-name}}"
    description: "{{description}}"
    purpose: "{{purpose}}"

  consumer_config:
    durable_name: "{{durable-name}}"
    delivery_policy: "{{delivery-policy}}"  # all, last, new, by_start_sequence, by_start_time
    ack_policy: "{{ack-policy}}"  # explicit, none, all
    ack_wait: "{{ack-wait-duration}}"
    max_deliver: {{max-deliver}}
    filter_subject: "{{filter-subject}}"

    {{#if pull-consumer}}
    pull_consumer:
      enabled: true
      batch_size: {{batch-size}}
      max_waiting: {{max-waiting}}
    {{else}}
    push_consumer:
      enabled: true
      deliver_subject: "{{deliver-subject}}"
      {{#if rate-limit}}
      rate_limit_bps: {{rate-limit-bps}}
      {{/if}}
    {{/if}}

    {{#if ordered}}
    ordered: true
    {{/if}}

    {{#if replay-policy}}
    replay_policy: "{{replay-policy}}"  # instant, original
    {{/if}}

  event_schema:
    name: "{{event-struct}}"
    version: "{{event-version}}"
    fields:
      {{#each event-fields}}
      {{name}}:
        type: "{{type}}"
        required: {{required}}
        description: "{{description}}"
      {{/each}}

  processing_rules:
    idempotency:
      required: {{idempotent}}
      {{#if idempotent}}
      strategy: "{{idempotency-strategy}}"  # event-id, custom-key, database-lock
      key_fields: [{{idempotency-key-fields}}]
      {{/if}}

    error_handling:
      strategy: "{{error-strategy}}"  # retry, dlq, ignore, circuit-breaker
      {{#if retry}}
      retry:
        max_attempts: {{max-retry-attempts}}
        backoff_strategy: "{{backoff-strategy}}"
        backoff_multiplier: {{backoff-multiplier}}
      {{/if}}
      {{#if dlq}}
      dead_letter_queue:
        enabled: true
        subject: "{{dlq-subject}}"
        max_deliveries: {{dlq-max-deliveries}}
      {{/if}}

    timeout:
      processing_timeout: "{{processing-timeout}}"
      graceful_shutdown: "{{shutdown-timeout}}"

    {{#if ordering-required}}
    ordering:
      required: true
      partition_key: "{{partition-key}}"
      concurrent_processing: false
    {{else}}
    concurrency:
      max_concurrent: {{max-concurrent}}
      worker_pool_size: {{worker-pool-size}}
    {{/if}}

  business_logic:
    description: "{{handler-description}}"
    steps:
      {{#each business-steps}}
      - step: "{{step}}"
        description: "{{description}}"
        {{#if service-call}}
        service_method: "{{service-method}}"
        {{/if}}
      {{/each}}

    side_effects:
      {{#each side-effects}}
      - type: "{{type}}"  # database-write, api-call, publish-event, update-cache
        description: "{{description}}"
        {{#if transactional}}
        transactional: true
        {{/if}}
      {{/each}}

implementation:
  gen_agent: "/gen-event-subscriber"
  gen_agent_params:
    event_type: "{{event-type}}"
    subject: "{{nats-subject}}"
    consumer_name: "{{consumer-name}}"
    ack_policy: "{{ack-policy}}"
    {{#if pull-consumer}}
    pull: true
    batch_size: {{batch-size}}
    {{/if}}
    {{#if idempotent}}
    idempotent: true
    {{/if}}

  subscriber_structure:
    interface: |
      type {{handler-interface}} interface {
          Handle(ctx context.Context, event *{{event-struct}}) error
      }

    implementation: |
      type {{handler-impl}} struct {
          service   {{service-interface}}
          logger    *slog.Logger
          validator *validator.Validate
          {{#if idempotent}}
          idempotency idempotency.Store
          {{/if}}
          {{#if metrics}}
          metrics   metrics.Consumer
          {{/if}}
          {{#if tracing}}
          tracer    trace.Tracer
          {{/if}}
          {{#if circuit-breaker}}
          breaker   *gobreaker.CircuitBreaker
          {{/if}}
      }

  subscription_setup:
    method: "Subscribe"
    code: |
      func (s *{{subscriber-impl}}) Subscribe(ctx context.Context, js nats.JetStreamContext) error {
          {{#if pull-consumer}}
          // Create pull-based consumer
          sub, err := js.PullSubscribe(
              "{{nats-subject}}",
              "{{consumer-name}}",
              nats.Durable("{{durable-name}}"),
              nats.ManualAck(),
              nats.AckWait({{ack-wait-duration}}),
              nats.MaxDeliver({{max-deliver}}),
              {{#if ordered}}
              nats.OrderedConsumer(),
              {{/if}}
          )
          {{else}}
          // Create push-based consumer
          sub, err := js.Subscribe(
              "{{nats-subject}}",
              s.handleMessage,
              nats.Durable("{{durable-name}}"),
              nats.ManualAck(),
              nats.AckWait({{ack-wait-duration}}),
              nats.MaxDeliver({{max-deliver}}),
              {{#if ordered}}
              nats.OrderedConsumer(),
              {{/if}}
              {{#if rate-limit}}
              nats.RateLimit({{rate-limit-bps}}),
              {{/if}}
          )
          {{/if}}

          if err != nil {
              return fmt.Errorf("failed to create subscription: %w", err)
          }

          s.logger.Info("Subscription created",
              "subject", "{{nats-subject}}",
              "consumer", "{{consumer-name}}")

          {{#if pull-consumer}}
          // Start pull workers
          for i := 0; i < {{worker-pool-size}}; i++ {
              go s.pullWorker(ctx, sub)
          }
          {{/if}}

          return nil
      }

  {{#if pull-consumer}}
  pull_worker:
    code: |
      func (s *{{subscriber-impl}}) pullWorker(ctx context.Context, sub *nats.Subscription) {
          for {
              select {
              case <-ctx.Done():
                  return
              default:
                  msgs, err := sub.Fetch({{batch-size}}, nats.MaxWait(time.Second))
                  if err != nil {
                      if err == nats.ErrTimeout {
                          continue
                      }
                      s.logger.Error("Failed to fetch messages", "error", err)
                      time.Sleep(time.Second)
                      continue
                  }

                  for _, msg := range msgs {
                      s.handleMessage(msg)
                  }
              }
          }
      }
  {{/if}}

  message_handler:
    method: "handleMessage"
    implementation_steps:
      1:
        step: "Extract trace context"
        code: |
          {{#if tracing}}
          ctx := otel.GetTextMapPropagator().Extract(
              context.Background(),
              propagation.HeaderCarrier(msg.Header),
          )
          ctx, span := s.tracer.Start(ctx, "handle.{{event-type}}")
          defer span.End()
          {{else}}
          ctx := context.Background()
          {{/if}}

      2:
        step: "Parse and validate event"
        code: |
          var event {{event-struct}}
          if err := json.Unmarshal(msg.Data, &event); err != nil {
              s.logger.Error("Failed to unmarshal event",
                  "subject", msg.Subject,
                  "error", err)
              {{#if metrics}}
              s.metrics.RecordProcessingError("{{event-type}}", "unmarshal_error")
              {{/if}}
              msg.Nak()
              return
          }

          if err := s.validator.Struct(&event); err != nil {
              s.logger.Error("Event validation failed",
                  "event_id", event.EventID,
                  "error", err)
              {{#if metrics}}
              s.metrics.RecordProcessingError("{{event-type}}", "validation_error")
              {{/if}}
              msg.Nak()
              return
          }

      3:
        step: "Check idempotency"
        code: |
          {{#if idempotent}}
          idempotencyKey := {{idempotency-key-expression}}
          processed, err := s.idempotency.IsProcessed(ctx, idempotencyKey)
          if err != nil {
              s.logger.Error("Idempotency check failed",
                  "event_id", event.EventID,
                  "error", err)
              msg.Nak()
              return
          }

          if processed {
              s.logger.Info("Event already processed, skipping",
                  "event_id", event.EventID,
                  "idempotency_key", idempotencyKey)
              msg.Ack()
              return
          }
          {{/if}}

      4:
        step: "Add request context"
        code: |
          ctx = context.WithValue(ctx, "event_id", event.EventID)
          {{#if correlation-id}}
          if event.CorrelationID != "" {
              ctx = context.WithValue(ctx, "correlation_id", event.CorrelationID)
          }
          {{/if}}
          {{#if tenant-isolated}}
          if event.TenantID != "" {
              ctx = context.WithValue(ctx, "tenant_id", event.TenantID)
          }
          {{/if}}

          ctx, cancel := context.WithTimeout(ctx, {{processing-timeout}})
          defer cancel()

      5:
        step: "Execute business logic"
        code: |
          {{#if circuit-breaker}}
          _, err := s.breaker.Execute(func() (interface{}, error) {
              return nil, s.processEvent(ctx, &event)
          })
          {{else}}
          err := s.processEvent(ctx, &event)
          {{/if}}

          if err != nil {
              s.logger.Error("Event processing failed",
                  "event_id", event.EventID,
                  "event_type", "{{event-type}}",
                  "error", err)
              {{#if metrics}}
              s.metrics.RecordProcessingError("{{event-type}}", "processing_error")
              {{/if}}

              {{#if retry}}
              // Check if we should retry
              if msg.Metadata != nil && int(msg.Metadata.NumDelivered) < {{max-deliver}} {
                  s.logger.Info("Nacking for retry",
                      "event_id", event.EventID,
                      "attempt", msg.Metadata.NumDelivered)
                  msg.NakWithDelay(s.calculateBackoff(int(msg.Metadata.NumDelivered)))
                  return
              }
              {{/if}}

              {{#if dlq}}
              // Send to DLQ after max retries
              s.logger.Warn("Max retries exceeded, sending to DLQ",
                  "event_id", event.EventID)
              if dlqErr := s.sendToDLQ(ctx, &event, err); dlqErr != nil {
                  s.logger.Error("Failed to send to DLQ", "error", dlqErr)
              }
              {{/if}}

              msg.Nak()
              return
          }

      6:
        step: "Mark as processed and acknowledge"
        code: |
          {{#if idempotent}}
          if err := s.idempotency.MarkProcessed(ctx, idempotencyKey); err != nil {
              s.logger.Error("Failed to mark as processed",
                  "event_id", event.EventID,
                  "error", err)
              msg.Nak()
              return
          }
          {{/if}}

          if err := msg.Ack(); err != nil {
              s.logger.Error("Failed to acknowledge message",
                  "event_id", event.EventID,
                  "error", err)
              return
          }

          s.logger.Info("Event processed successfully",
              "event_id", event.EventID,
              "event_type", "{{event-type}}")

          {{#if metrics}}
          s.metrics.RecordProcessingSuccess("{{event-type}}",
              time.Since(event.Timestamp))
          {{/if}}

  business_logic_handler:
    method: "processEvent"
    code: |
      func (s *{{handler-impl}}) processEvent(ctx context.Context, event *{{event-struct}}) error {
          {{#each business-steps}}
          // {{description}}
          {{#if service-call}}
          if err := s.service.{{service-method}}(ctx, {{service-args}}); err != nil {
              return fmt.Errorf("{{error-message}}: %w", err)
          }
          {{else}}
          {{custom-code}}
          {{/if}}

          {{/each}}

          return nil
      }

  {{#if retry}}
  backoff_calculator:
    code: |
      func (s *{{handler-impl}}) calculateBackoff(attempt int) time.Duration {
          {{#if backoff-strategy equals "exponential"}}
          backoff := time.Duration(math.Pow({{backoff-multiplier}}, float64(attempt))) * time.Second
          {{else if backoff-strategy equals "linear"}}
          backoff := time.Duration(attempt * {{backoff-multiplier}}) * time.Second
          {{else}}
          backoff := {{backoff-multiplier}} * time.Second
          {{/if}}

          // Cap at max backoff
          maxBackoff := {{max-backoff-duration}}
          if backoff > maxBackoff {
              backoff = maxBackoff
          }

          return backoff
      }
  {{/if}}

  {{#if dlq}}
  dlq_handler:
    code: |
      func (s *{{handler-impl}}) sendToDLQ(ctx context.Context, event *{{event-struct}}, processingErr error) error {
          dlqEvent := struct {
              OriginalEvent *{{event-struct}} `json:"original_event"`
              Error         string             `json:"error"`
              FailedAt      time.Time          `json:"failed_at"`
          }{
              OriginalEvent: event,
              Error:         processingErr.Error(),
              FailedAt:      time.Now().UTC(),
          }

          data, err := json.Marshal(dlqEvent)
          if err != nil {
              return fmt.Errorf("failed to marshal DLQ event: %w", err)
          }

          msg := &nats.Msg{
              Subject: "{{dlq-subject}}",
              Data:    data,
          }

          _, err = s.js.PublishMsg(msg)
          return err
      }
  {{/if}}

  structs_to_create:
    handler:
      name: "{{handler-impl}}"
      constructor: |
        func New{{handler-impl}}(
            service {{service-interface}},
            logger *slog.Logger,
            {{#if idempotent}}
            idempotency idempotency.Store,
            {{/if}}
            {{#if metrics}}
            metrics metrics.Consumer,
            {{/if}}
            {{#if tracing}}
            tracer trace.Tracer,
            {{/if}}
        ) *{{handler-impl}} {
            return &{{handler-impl}}{
                service:   service,
                logger:    logger,
                validator: validator.New(),
                {{#if idempotent}}
                idempotency: idempotency,
                {{/if}}
                {{#if metrics}}
                metrics:   metrics,
                {{/if}}
                {{#if tracing}}
                tracer:    tracer,
                {{/if}}
                {{#if circuit-breaker}}
                breaker:   gobreaker.NewCircuitBreaker(gobreaker.Settings{
                    Name:        "{{handler-name}}",
                    MaxRequests: {{cb-max-requests}},
                    Interval:    {{cb-interval}},
                    Timeout:     {{cb-timeout}},
                }),
                {{/if}}
            }
        }

testing:
  contract_tests:
    - name: "Test{{handler-impl}}_EventSchema"
      description: "Validate handler accepts correct event schema"
      type: "contract"
      file: "tests/contract/{{handler-name-snake}}_test.go"
      initial_state: "FAILING"

    - name: "Test{{handler-impl}}_OutputBehavior"
      description: "Validate handler behavior contract"
      type: "contract"
      file: "tests/contract/{{handler-name-snake}}_test.go"
      initial_state: "FAILING"

  integration_tests:
    - name: "TestSubscriber_{{handler-name}}_Success"
      description: "Test successful event processing"
      setup:
        - "Start NATS JetStream test server"
        - "Create test stream and consumer"
        - "Mock service dependencies"
        - "Initialize subscriber"
      test_steps:
        - "Publish test event"
        - "Wait for processing"
        - "Assert event acknowledged"
        - "Verify service method called"
        - "Check side effects occurred"
      teardown:
        - "Clean up NATS resources"
      file: "tests/integration/{{handler-name-snake}}_test.go"

    - name: "TestSubscriber_{{handler-name}}_InvalidEvent"
      description: "Test handling of invalid events"
      test_steps:
        - "Publish malformed event"
        - "Assert event nacked"
        - "Verify error logged"
      file: "tests/integration/{{handler-name-snake}}_test.go"

    {{#if idempotent}}
    - name: "TestSubscriber_{{handler-name}}_Idempotency"
      description: "Test idempotent processing"
      test_steps:
        - "Publish same event twice"
        - "Assert processed only once"
        - "Verify second attempt skipped"
      file: "tests/integration/{{handler-name-snake}}_test.go"
    {{/if}}

    {{#if retry}}
    - name: "TestSubscriber_{{handler-name}}_RetryLogic"
      description: "Test retry mechanism"
      test_steps:
        - "Mock service to fail first {{max-retry-attempts-minus-1}} attempts"
        - "Publish event"
        - "Assert retry attempts made"
        - "Verify eventual success"
      file: "tests/integration/{{handler-name-snake}}_test.go"
    {{/if}}

    {{#if dlq}}
    - name: "TestSubscriber_{{handler-name}}_DeadLetterQueue"
      description: "Test DLQ handling after max retries"
      test_steps:
        - "Mock service to always fail"
        - "Publish event"
        - "Assert max delivery attempts"
        - "Verify event in DLQ"
      file: "tests/integration/{{handler-name-snake}}_test.go"
    {{/if}}

  unit_tests:
    - name: "Test{{handler-impl}}_ProcessEvent"
      description: "Test business logic processing"
      file: "internal/handlers/{{handler-name-snake}}_test.go"

    - name: "Test{{handler-impl}}_ErrorHandling"
      description: "Test error scenarios"
      file: "internal/handlers/{{handler-name-snake}}_test.go"

dependencies:
  imports:
    - "github.com/nats-io/nats.go"
    - "{{module-path}}/internal/events"
    - "{{module-path}}/internal/service"
    - "encoding/json"
    - "context"
    - "time"
    {{#if validation}}
    - "github.com/go-playground/validator/v10"
    {{/if}}
    {{#if circuit-breaker}}
    - "github.com/sony/gobreaker"
    {{/if}}
    {{#if tracing}}
    - "go.opentelemetry.io/otel"
    - "go.opentelemetry.io/otel/trace"
    {{/if}}

  components:
    - id: "{{nats-component-id}}"
      type: "infrastructure"
      reason: "NATS JetStream for event consumption"

    - id: "{{service-component-id}}"
      type: "service"
      reason: "Business logic execution"

    {{#if idempotent}}
    - id: "{{idempotency-component-id}}"
      type: "infrastructure"
      reason: "Idempotency tracking"
    {{/if}}

  consumer_config:
    stream: "{{stream-name}}"
    consumer: "{{consumer-name}}"
    durable_name: "{{durable-name}}"
    ack_policy: "{{ack-policy}}"
    max_deliver: {{max-deliver}}

acceptance_criteria:
  - criterion: "Subscriber processes events from {{nats-subject}}"
    verification: "Integration test passes"

  - criterion: "Event schema validated correctly"
    verification: "Contract test passes"

  - criterion: "Business logic executes for valid events"
    verification: "Integration test passes"

  - criterion: "Invalid events rejected and nacked"
    verification: "Integration test passes"

  {{#if idempotent}}
  - criterion: "Duplicate events not reprocessed"
    verification: "Idempotency test passes"
  {{/if}}

  {{#if retry}}
  - criterion: "Transient failures retried with backoff"
    verification: "Retry test passes"
  {{/if}}

  {{#if dlq}}
  - criterion: "Failed events sent to DLQ after max retries"
    verification: "DLQ test passes"
  {{/if}}

  - criterion: "Messages acknowledged only after successful processing"
    verification: "Integration test with failure scenarios"

performance_requirements:
  latency:
    p50: "{{p50-target}}"
    p95: "{{p95-target}}"
    p99: "{{p99-target}}"
  throughput: "{{throughput-target}} events/s"
  concurrency: "{{max-concurrent}} concurrent handlers"

constitution_compliance:
  {{#each constitution-checks}}
  - rule: "{{rule}}"
    compliant: {{compliant}}
    {{#if not compliant}}
    justification: "{{justification}}"
    {{/if}}
  {{/each}}

tracking:
  status: "pending"
  assigned_to: null
  started_at: null
  completed_at: null
  contract_test_passing: false
  integration_test_passing: false
  code_reviewed: false
  deployed: false
  consumer_configured: false
```
