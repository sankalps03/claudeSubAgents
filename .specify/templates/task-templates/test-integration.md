# {{task-id}}: {{test-name}}

```yaml
task:
  id: "{{task-id}}"
  use_case: "{{use-case-id}}"
  phase: {{phase}}
  type: "test-integration"
  name: "{{test-name}}"
  priority: "{{priority}}"

metadata:
  test_name: "{{test-name}}"
  test_scope: "{{test-scope}}"  # component, service, end-to-end
  target_component: "{{target-component}}"
  file_path: "{{file-path}}"
  package: "{{package-name}}"
  parallel: {{can-parallelize}}
  estimated_minutes: {{estimated-minutes}}

specification:
  integration_test:
    scope: "{{test-scope}}"
    description: "{{description}}"
    purpose: "{{purpose}}"
    components_under_test:
      {{#each components}}
      - component: "{{name}}"
        type: "{{type}}"
        role: "{{role}}"
      {{/each}}

  test_scenarios:
    {{#each scenarios}}
    - name: "{{name}}"
      description: "{{description}}"
      type: "{{type}}"  # happy-path, error-handling, edge-case, performance
      priority: "{{priority}}"
      preconditions:
        {{#each preconditions}}
        - "{{condition}}"
        {{/each}}
      expected_behavior: "{{expected-behavior}}"
    {{/each}}

  infrastructure_requirements:
    dependencies:
      {{#if database}}
      database:
        type: "{{database-type}}"  # postgres, mysql, mongodb
        version: "{{database-version}}"
        test_mode: "{{db-test-mode}}"  # container, in-memory, mock
        schema: "{{schema-path}}"
        fixtures: "{{fixtures-path}}"
      {{/if}}

      {{#if message-queue}}
      message_queue:
        type: "{{mq-type}}"  # nats, kafka, rabbitmq
        version: "{{mq-version}}"
        test_mode: "{{mq-test-mode}}"  # embedded, container, mock
        configuration:
          {{#each mq-config}}
          {{key}}: "{{value}}"
          {{/each}}
      {{/if}}

      {{#if cache}}
      cache:
        type: "{{cache-type}}"  # redis, memcached, in-memory
        version: "{{cache-version}}"
        test_mode: "{{cache-test-mode}}"
      {{/if}}

      {{#if external-apis}}
      external_services:
        {{#each external-services}}
        - name: "{{name}}"
          type: "{{type}}"  # http-api, grpc, soap
          mock_strategy: "{{mock-strategy}}"  # wiremock, httptest, manual
          {{#if wiremock}}
          wiremock_mappings: "{{wiremock-path}}"
          {{/if}}
        {{/each}}
      {{/if}}

    isolation:
      strategy: "{{isolation-strategy}}"  # container, process, shared
      cleanup: "{{cleanup-strategy}}"  # after-each, after-suite, manual

  test_data:
    generation_strategy: "{{data-strategy}}"  # fixtures, factories, random
    {{#if fixtures}}
    fixtures:
      {{#each fixtures}}
      - name: "{{name}}"
        path: "{{path}}"
        format: "{{format}}"  # json, yaml, sql
        description: "{{description}}"
      {{/each}}
    {{/if}}

    {{#if factories}}
    factories:
      {{#each factories}}
      - name: "{{name}}"
        entity: "{{entity}}"
        builder: "{{builder-function}}"
      {{/each}}
    {{/if}}

    cleanup_policy: "{{cleanup-policy}}"  # truncate, delete, rollback

implementation:
  gen_agent: "/gen-integration-test"
  gen_agent_params:
    scope: "{{test-scope}}"
    target: "{{target-component}}"
    {{#if database}}
    database: "{{database-type}}"
    {{/if}}
    {{#if message-queue}}
    message_queue: "{{mq-type}}"
    {{/if}}
    isolation: "{{isolation-strategy}}"

  test_structure:
    framework: "testing"
    {{#if testify}}
    suite_framework: "github.com/stretchr/testify/suite"
    {{/if}}
    {{#if testcontainers}}
    containers: "github.com/testcontainers/testcontainers-go"
    {{/if}}

  test_suite:
    {{#if testify}}
    suite_definition: |
      type {{suite-name}} struct {
          suite.Suite
          {{#each suite-fields}}
          {{name}} {{type}}
          {{/each}}
      }
    {{/if}}

    setup: |
      func (s *{{suite-name}}) SetupSuite() {
          {{#if testcontainers}}
          // Start test containers
          {{#if database}}
          s.startDatabaseContainer()
          {{/if}}
          {{#if message-queue}}
          s.startMessageQueueContainer()
          {{/if}}
          {{#if cache}}
          s.startCacheContainer()
          {{/if}}
          {{/if}}

          {{#if external-apis}}
          // Start mock servers
          {{#each external-services}}
          s.start{{name}}MockServer()
          {{/each}}
          {{/if}}

          // Initialize application components
          {{initialization-code}}

          // Wait for services to be ready
          s.waitForServicesReady()
      }

    teardown: |
      func (s *{{suite-name}}) TearDownSuite() {
          {{#if database}}
          s.stopDatabaseContainer()
          {{/if}}
          {{#if message-queue}}
          s.stopMessageQueueContainer()
          {{/if}}
          {{#if cache}}
          s.stopCacheContainer()
          {{/if}}
          {{#if external-apis}}
          {{#each external-services}}
          s.stop{{name}}MockServer()
          {{/each}}
          {{/if}}
      }

    {{#if test-isolation}}
    setup_test: |
      func (s *{{suite-name}}) SetupTest() {
          // Clean up test data before each test
          {{#if database}}
          s.truncateTables()
          {{/if}}
          {{#if message-queue}}
          s.purgeQueues()
          {{/if}}
          {{#if cache}}
          s.flushCache()
          {{/if}}

          // Load test fixtures
          {{#each fixtures}}
          s.loadFixture("{{path}}")
          {{/each}}
      }

    teardown_test: |
      func (s *{{suite-name}}) TearDownTest() {
          // Cleanup after each test if needed
          {{cleanup-code}}
      }
    {{/if}}

  {{#if database}}
  database_setup:
    container_start: |
      func (s *{{suite-name}}) startDatabaseContainer() {
          ctx := context.Background()

          req := testcontainers.ContainerRequest{
              Image:        "{{database-type}}:{{database-version}}",
              ExposedPorts: []string{"{{database-port}}/tcp"},
              Env: map[string]string{
                  {{#each db-env-vars}}
                  "{{key}}": "{{value}}",
                  {{/each}}
              },
              WaitingFor: wait.ForLog("{{ready-log-message}}").WithStartupTimeout({{startup-timeout}}),
          }

          container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
              ContainerRequest: req,
              Started:          true,
          })
          s.Require().NoError(err)

          host, err := container.Host(ctx)
          s.Require().NoError(err)

          port, err := container.MappedPort(ctx, "{{database-port}}")
          s.Require().NoError(err)

          s.dbContainer = container
          s.dbConnectionString = fmt.Sprintf("{{connection-string-template}}", host, port.Port())

          // Run migrations
          s.runMigrations()
      }

    migrations: |
      func (s *{{suite-name}}) runMigrations() {
          {{migration-code}}
      }

    cleanup: |
      func (s *{{suite-name}}) truncateTables() {
          tables := []string{
              {{#each tables}}
              "{{name}}",
              {{/each}}
          }

          for _, table := range tables {
              _, err := s.db.Exec(fmt.Sprintf("TRUNCATE TABLE %s CASCADE", table))
              s.Require().NoError(err)
          }
      }
  {{/if}}

  {{#if message-queue}}
  message_queue_setup:
    container_start: |
      func (s *{{suite-name}}) startMessageQueueContainer() {
          ctx := context.Background()

          {{#if nats}}
          req := testcontainers.ContainerRequest{
              Image:        "nats:{{mq-version}}-alpine",
              ExposedPorts: []string{"4222/tcp", "8222/tcp"},
              Cmd:          []string{"-js", "-m", "8222"},
              WaitingFor:   wait.ForHTTP("/healthz").WithPort("8222"),
          }
          {{/if}}

          container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
              ContainerRequest: req,
              Started:          true,
          })
          s.Require().NoError(err)

          host, err := container.Host(ctx)
          s.Require().NoError(err)

          port, err := container.MappedPort(ctx, "4222")
          s.Require().NoError(err)

          s.natsContainer = container
          s.natsURL = fmt.Sprintf("nats://%s:%s", host, port.Port())

          // Initialize JetStream
          s.setupJetStream()
      }

    jetstream_setup: |
      func (s *{{suite-name}}) setupJetStream() {
          nc, err := nats.Connect(s.natsURL)
          s.Require().NoError(err)

          js, err := nc.JetStream()
          s.Require().NoError(err)

          // Create streams
          {{#each streams}}
          _, err = js.AddStream(&nats.StreamConfig{
              Name:     "{{name}}",
              Subjects: []string{ {{subjects}} },
              Storage:  nats.{{storage}},
          })
          s.Require().NoError(err)
          {{/each}}

          s.nc = nc
          s.js = js
      }

    cleanup: |
      func (s *{{suite-name}}) purgeQueues() {
          {{#each streams}}
          err := s.js.PurgeStream("{{name}}")
          s.Require().NoError(err)
          {{/each}}
      }
  {{/if}}

  {{#if external-apis}}
  mock_server_setup:
    {{#each external-services}}
    {{name}}_mock: |
      func (s *{{../suite-name}}) start{{name}}MockServer() {
          s.{{name}}Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
              // Route to appropriate handler based on path
              switch {
              {{#each endpoints}}
              case r.Method == "{{method}}" && r.URL.Path == "{{path}}":
                  s.handle{{handler}}(w, r)
              {{/each}}
              default:
                  w.WriteHeader(http.StatusNotFound)
              }
          }))
      }

      {{#each endpoints}}
      func (s *{{../../suite-name}}) handle{{handler}}(w http.ResponseWriter, r *http.Request) {
          {{handler-code}}
      }
      {{/each}}

      func (s *{{../suite-name}}) stop{{name}}MockServer() {
          if s.{{name}}Server != nil {
              s.{{name}}Server.Close()
          }
      }
    {{/each}}
  {{/if}}

  test_scenarios:
    {{#each scenarios}}
    {{name-snake}}: |
      func (s *{{../suite-name}}) Test{{name}}() {
          // Arrange
          {{#each arrange-steps}}
          {{step-code}}
          {{/each}}

          // Act
          {{#each act-steps}}
          {{step-code}}
          {{/each}}

          // Assert
          {{#each assert-steps}}
          {{assertion-code}}
          {{/each}}
      }
    {{/each}}

  helper_functions:
    {{#each helpers}}
    - name: "{{name}}"
      description: "{{description}}"
      code: |
        func (s *{{../suite-name}}) {{name}}({{parameters}}) {{return-type}} {
            {{code}}
        }
    {{/each}}

  assertions:
    custom_assertions:
      {{#each custom-assertions}}
      - name: "{{name}}"
        description: "{{description}}"
        code: |
          func (s *{{../suite-name}}) {{name}}({{parameters}}) {
              {{assertion-code}}
          }
      {{/each}}

  data_builders:
    {{#each factories}}
    - name: "{{builder-function}}"
      entity: "{{entity}}"
      code: |
        func (s *{{../suite-name}}) {{builder-function}}(opts ...func(*{{entity}})) *{{entity}} {
            obj := &{{entity}}{
                {{#each default-fields}}
                {{name}}: {{value}},
                {{/each}}
            }

            for _, opt := range opts {
                opt(obj)
            }

            return obj
        }
    {{/each}}

testing:
  test_execution:
    command: "go test -v {{file-path}}"
    {{#if parallel}}
    parallel: true
    parallel_count: {{parallel-count}}
    {{/if}}
    timeout: "{{test-timeout}}"
    {{#if tags}}
    build_tags: [{{tags}}]
    {{/if}}

  coverage:
    enabled: {{coverage-enabled}}
    {{#if coverage-enabled}}
    target: {{coverage-target}}
    report_format: "{{coverage-format}}"  # html, lcov, cobertura
    {{/if}}

  flakiness:
    retry_failed_tests: {{retry-on-failure}}
    {{#if retry-on-failure}}
    max_retries: {{max-retries}}
    {{/if}}
    timeout_per_test: "{{test-timeout}}"

dependencies:
  imports:
    - "testing"
    - "context"
    - "time"
    - "github.com/stretchr/testify/suite"
    - "github.com/stretchr/testify/assert"
    - "github.com/stretchr/testify/require"
    {{#if testcontainers}}
    - "github.com/testcontainers/testcontainers-go"
    - "github.com/testcontainers/testcontainers-go/wait"
    {{/if}}
    {{#if database}}
    - "database/sql"
    {{#if postgres}}
    - "github.com/lib/pq"
    {{/if}}
    {{/if}}
    {{#if message-queue}}
    {{#if nats}}
    - "github.com/nats-io/nats.go"
    {{/if}}
    {{/if}}
    {{#if http-client}}
    - "net/http"
    - "net/http/httptest"
    {{/if}}
    {{#each custom-imports}}
    - "{{import}}"
    {{/each}}

  components:
    {{#each component-deps}}
    - id: "{{id}}"
      type: "{{type}}"
      reason: "{{reason}}"
    {{/each}}

  test_fixtures:
    location: "{{fixtures-path}}"
    files:
      {{#each fixtures}}
      - "{{path}}"
      {{/each}}

acceptance_criteria:
  - criterion: "All integration test scenarios pass"
    verification: "go test -v {{file-path}}"

  - criterion: "Test environment setup succeeds"
    verification: "Container/service startup tests pass"

  - criterion: "Test data isolation maintained"
    verification: "Tests can run in any order"

  {{#if database}}
  - criterion: "Database state cleaned between tests"
    verification: "No test data pollution"
  {{/if}}

  {{#if message-queue}}
  - criterion: "Message queue properly configured"
    verification: "Messages publish and consume correctly"
  {{/if}}

  {{#if external-apis}}
  - criterion: "External service mocks respond correctly"
    verification: "Mock server tests pass"
  {{/if}}

  - criterion: "Happy path scenarios pass"
    verification: "All happy path tests pass"

  - criterion: "Error scenarios handled correctly"
    verification: "All error handling tests pass"

  - criterion: "Edge cases covered"
    verification: "Edge case tests pass"

  {{#if coverage-enabled}}
  - criterion: "Test coverage >= {{coverage-target}}%"
    verification: "go test -cover shows >= {{coverage-target}}%"
  {{/if}}

  - criterion: "Tests complete within timeout"
    verification: "No test timeouts occur"

  - criterion: "No test flakiness"
    verification: "Tests pass consistently across multiple runs"

performance_requirements:
  execution_time:
    max_suite_duration: "{{max-suite-duration}}"
    max_test_duration: "{{max-test-duration}}"
    setup_timeout: "{{setup-timeout}}"
    teardown_timeout: "{{teardown-timeout}}"

  resource_usage:
    max_memory: "{{max-memory}}"
    max_cpu: "{{max-cpu}}"

  {{#if performance-assertions}}
  performance_assertions:
    {{#each perf-assertions}}
    - metric: "{{metric}}"
      threshold: "{{threshold}}"
      description: "{{description}}"
    {{/each}}
  {{/if}}

debugging:
  logging:
    level: "{{log-level}}"
    output: "{{log-output}}"  # stdout, file, both

  failure_artifacts:
    {{#if save-artifacts}}
    enabled: true
    location: "{{artifacts-path}}"
    types:
      - "logs"
      - "screenshots"
      - "database-dumps"
      - "network-traces"
    {{/if}}

  environment_inspection:
    {{#each inspection-commands}}
    - name: "{{name}}"
      command: "{{command}}"
      when: "{{when}}"  # on-failure, always, manual
    {{/each}}

constitution_compliance:
  {{#each constitution-checks}}
  - rule: "{{rule}}"
    compliant: {{compliant}}
    {{#if not compliant}}
    justification: "{{justification}}"
    {{/if}}
  {{/each}}

documentation:
  test_plan:
    path: "docs/testing/integration/{{test-name}}.md"
    content: |
      # {{test-name}} Integration Test

      ## Scope
      {{test-scope}}

      ## Description
      {{description}}

      ## Components Under Test
      {{#each components}}
      - {{name}}: {{role}}
      {{/each}}

      ## Test Scenarios
      {{#each scenarios}}
      ### {{name}}
      {{description}}

      **Type:** {{type}}
      **Expected:** {{expected-behavior}}
      {{/each}}

      ## Infrastructure
      {{#if database}}
      - Database: {{database-type}} {{database-version}}
      {{/if}}
      {{#if message-queue}}
      - Message Queue: {{mq-type}} {{mq-version}}
      {{/if}}

      ## Execution
      ```bash
      go test -v {{file-path}}
      ```

ci_cd:
  pipeline_integration:
    stage: "{{pipeline-stage}}"
    dependencies: [{{pipeline-deps}}]
    artifacts:
      - "{{artifacts-path}}/*"

  environment_variables:
    {{#each env-vars}}
    - name: "{{name}}"
      value: "{{value}}"
      description: "{{description}}"
    {{/each}}

tracking:
  status: "pending"
  assigned_to: null
  started_at: null
  completed_at: null
  tests_passing: false
  test_count: {{scenario-count}}
  flaky_tests: 0
  average_duration: null
  last_run: null
```
