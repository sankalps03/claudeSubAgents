# {{task-id}}: {{test-name}}

```yaml
task:
  id: "{{task-id}}"
  use_case: "{{use-case-id}}"
  phase: {{phase}}
  type: "test-unit"
  name: "{{test-name}}"
  priority: "{{priority}}"

metadata:
  test_name: "{{test-name}}"
  target_function: "{{target-function}}"
  target_type: "{{target-type}}"  # function, method, handler
  file_path: "{{file-path}}"
  package: "{{package-name}}"
  parallel: {{can-parallelize}}
  estimated_minutes: {{estimated-minutes}}

specification:
  unit_under_test:
    name: "{{target-function}}"
    type: "{{target-type}}"
    {{#if method}}
    receiver: "{{receiver-type}}"
    {{/if}}
    description: "{{description}}"
    file: "{{source-file}}"

  test_strategy:
    approach: "{{test-approach}}"  # table-driven, behavior-driven, property-based
    isolation: "{{isolation-level}}"  # full, partial, none
    mock_strategy: "{{mock-strategy}}"  # interface-mocking, function-mocking, no-mocking

  test_coverage:
    paths:
      - happy_path: true
      - error_paths: {{error-path-count}}
      - edge_cases: {{edge-case-count}}
      - boundary_conditions: {{boundary-count}}

    code_coverage_target: {{coverage-target}}
    branch_coverage_target: {{branch-coverage-target}}

  test_scenarios:
    {{#each scenarios}}
    - name: "{{name}}"
      type: "{{type}}"  # success, error, edge-case, boundary
      description: "{{description}}"
      input: {{input}}
      expected_output: {{expected-output}}
      {{#if expected-error}}
      expected_error: "{{expected-error}}"
      {{/if}}
    {{/each}}

  dependencies_to_mock:
    {{#each mocks}}
    - name: "{{name}}"
      type: "{{type}}"  # interface, struct, function
      package: "{{package}}"
      methods:
        {{#each methods}}
        - name: "{{name}}"
          signature: "{{signature}}"
          mock_behavior: "{{behavior}}"
        {{/each}}
    {{/each}}

implementation:
  gen_agent: "/gen-unit-test"
  gen_agent_params:
    target: "{{target-function}}"
    approach: "{{test-approach}}"
    mock_framework: "{{mock-framework}}"  # testify/mock, gomock, manual
    coverage_target: {{coverage-target}}

  test_structure:
    framework: "testing"
    {{#if testify}}
    assertions: "github.com/stretchr/testify/assert"
    require: "github.com/stretchr/testify/require"
    {{#if use-mocks}}
    mocking: "github.com/stretchr/testify/mock"
    {{/if}}
    {{/if}}
    {{#if gomock}}
    mocking: "github.com/golang/mock/gomock"
    {{/if}}

  {{#if table-driven}}
  table_driven_test:
    structure: |
      func Test{{target-function}}(t *testing.T) {
          tests := []struct {
              name    string
              {{#each input-params}}
              {{name}} {{type}}
              {{/each}}
              {{#if setup}}
              setup   func(*{{mock-type}})
              {{/if}}
              {{#each expected-outputs}}
              want{{@index}} {{type}}
              {{/each}}
              {{#if error-expected}}
              wantErr bool
              errMsg  string
              {{/if}}
          }{
              {{#each test-cases}}
              {
                  name: "{{name}}",
                  {{#each inputs}}
                  {{param}}: {{value}},
                  {{/each}}
                  {{#if setup-code}}
                  setup: func(m *{{../mock-type}}) {
                      {{setup-code}}
                  },
                  {{/if}}
                  {{#each expected}}
                  want{{@index}}: {{value}},
                  {{/each}}
                  {{#if error}}
                  wantErr: true,
                  errMsg: "{{error-message}}",
                  {{/if}}
              },
              {{/each}}
          }

          for _, tt := range tests {
              t.Run(tt.name, func(t *testing.T) {
                  {{#if use-mocks}}
                  // Setup mocks
                  {{#each mocks}}
                  mock{{name}} := new(Mock{{name}})
                  {{/each}}
                  {{#if setup}}
                  if tt.setup != nil {
                      tt.setup(mock{{mock-type}})
                  }
                  {{/if}}
                  {{/if}}

                  {{#if method}}
                  // Create instance
                  instance := &{{receiver-type}}{
                      {{#each receiver-fields}}
                      {{name}}: {{#if mock}}mock{{value}}{{else}}{{value}}{{/if}},
                      {{/each}}
                  }
                  {{/if}}

                  // Execute
                  {{#if method}}
                  {{#if multi-return}}
                  {{#each expected-outputs}}got{{@index}}, {{/each}}err := instance.{{target-function}}({{test-params}})
                  {{else}}
                  got, err := instance.{{target-function}}({{test-params}})
                  {{/if}}
                  {{else}}
                  {{#if multi-return}}
                  {{#each expected-outputs}}got{{@index}}, {{/each}}err := {{target-function}}({{test-params}})
                  {{else}}
                  got, err := {{target-function}}({{test-params}})
                  {{/if}}
                  {{/if}}

                  // Assert
                  {{#if error-expected}}
                  if tt.wantErr {
                      require.Error(t, err)
                      if tt.errMsg != "" {
                          assert.Contains(t, err.Error(), tt.errMsg)
                      }
                      return
                  }
                  require.NoError(t, err)
                  {{/if}}

                  {{#each expected-outputs}}
                  {{#if deep-equal}}
                  assert.Equal(t, tt.want{{@index}}, got{{@index}}, "{{assertion-message}}")
                  {{else}}
                  assert.{{assertion-type}}(t, got{{@index}}, {{assertion-args}})
                  {{/if}}
                  {{/each}}

                  {{#if use-mocks}}
                  // Verify mocks
                  {{#each mocks}}
                  mock{{name}}.AssertExpectations(t)
                  {{/each}}
                  {{/if}}
              })
          }
      }
  {{/if}}

  {{#if use-mocks}}
  mock_definitions:
    {{#if testify-mock}}
    {{#each mocks}}
    {{name}}_mock: |
      type Mock{{name}} struct {
          mock.Mock
      }

      {{#each methods}}
      func (m *Mock{{../name}}) {{method-name}}({{parameters}}) ({{returns}}) {
          args := m.Called({{param-names}})
          {{#each return-statements}}
          {{statement}}
          {{/each}}
      }
      {{/each}}
    {{/each}}
    {{/if}}

    {{#if gomock}}
    generate_command: "mockgen -destination={{mock-file}} -package={{package}} {{source-package}} {{interfaces}}"
    {{/if}}
  {{/if}}

  test_cases:
    happy_path:
      {{#each happy-path-tests}}
      - name: "{{name}}"
        description: "{{description}}"
        test_code: |
          func Test{{../target-function}}_{{name-pascal}}(t *testing.T) {
              // Arrange
              {{#each arrange}}
              {{code}}
              {{/each}}

              // Act
              {{#each act}}
              {{code}}
              {{/each}}

              // Assert
              {{#each assertions}}
              {{assertion}}
              {{/each}}
          }
      {{/each}}

    error_cases:
      {{#each error-tests}}
      - name: "{{name}}"
        description: "{{description}}"
        error_type: "{{error-type}}"
        test_code: |
          func Test{{../target-function}}_Error_{{name-pascal}}(t *testing.T) {
              // Arrange
              {{#each arrange}}
              {{code}}
              {{/each}}

              // Act
              {{act-code}}

              // Assert
              require.Error(t, err)
              {{#each assertions}}
              {{assertion}}
              {{/each}}
          }
      {{/each}}

    edge_cases:
      {{#each edge-case-tests}}
      - name: "{{name}}"
        description: "{{description}}"
        test_code: |
          func Test{{../target-function}}_EdgeCase_{{name-pascal}}(t *testing.T) {
              {{test-implementation}}
          }
      {{/each}}

    boundary_conditions:
      {{#each boundary-tests}}
      - name: "{{name}}"
        description: "{{description}}"
        boundary: "{{boundary-value}}"
        test_code: |
          func Test{{../target-function}}_Boundary_{{name-pascal}}(t *testing.T) {
              {{test-implementation}}
          }
      {{/each}}

  helper_functions:
    {{#each helpers}}
    - name: "{{name}}"
      description: "{{description}}"
      code: |
        func {{name}}({{parameters}}) {{return-type}} {
            {{implementation}}
        }
    {{/each}}

  test_fixtures:
    {{#each fixtures}}
    - name: "{{name}}"
      type: "{{type}}"
      code: |
        func {{name}}(opts ...func(*{{entity}})) *{{entity}} {
            obj := &{{entity}}{
                {{#each default-values}}
                {{field}}: {{value}},
                {{/each}}
            }

            for _, opt := range opts {
                opt(obj)
            }

            return obj
        }
    {{/each}}

  assertions:
    standard_assertions:
      {{#each standard-assertions}}
      - type: "{{type}}"  # Equal, NotEqual, Nil, NotNil, True, False, Contains, etc.
        usage: "{{usage}}"
      {{/each}}

    custom_assertions:
      {{#each custom-assertions}}
      - name: "{{name}}"
        description: "{{description}}"
        code: |
          func assert{{name}}(t *testing.T, {{parameters}}) {
              t.Helper()
              {{assertion-logic}}
          }
      {{/each}}

  {{#if benchmarks}}
  benchmarks:
    enabled: true
    tests:
      {{#each benchmark-tests}}
      - name: "Benchmark{{../target-function}}_{{name}}"
        description: "{{description}}"
        code: |
          func Benchmark{{../target-function}}_{{name}}(b *testing.B) {
              // Setup
              {{setup-code}}

              b.ResetTimer()
              for i := 0; i < b.N; i++ {
                  {{benchmark-call}}
              }
          }
      {{/each}}

    performance_targets:
      {{#each perf-targets}}
      - metric: "{{metric}}"
        target: "{{target}}"
      {{/each}}
  {{/if}}

  {{#if property-based}}
  property_based_tests:
    framework: "gopter"
    tests:
      {{#each property-tests}}
      - name: "TestProperty_{{name}}"
        description: "{{description}}"
        property: "{{property}}"
        code: |
          func TestProperty_{{name}}(t *testing.T) {
              properties := gopter.NewProperties(nil)

              properties.Property("{{property}}", prop.ForAll(
                  func({{inputs}}) bool {
                      {{property-check}}
                  },
                  {{generators}},
              ))

              properties.TestingRun(t)
          }
      {{/each}}
  {{/if}}

testing:
  execution:
    command: "go test -v {{file-path}} -run ^{{test-name}}$"
    {{#if parallel}}
    parallel: true
    {{/if}}
    timeout: "{{test-timeout}}"

  coverage:
    command: "go test -v -cover -coverprofile=coverage.out {{file-path}}"
    target: {{coverage-target}}
    {{#if coverage-report}}
    report_command: "go tool cover -html=coverage.out -o coverage.html"
    {{/if}}

  race_detection:
    enabled: {{race-detection}}
    {{#if race-detection}}
    command: "go test -race -v {{file-path}}"
    {{/if}}

  mutation_testing:
    enabled: {{mutation-testing}}
    {{#if mutation-testing}}
    tool: "go-mutesting"
    threshold: {{mutation-score-target}}
    {{/if}}

dependencies:
  imports:
    - "testing"
    {{#if testify}}
    - "github.com/stretchr/testify/assert"
    - "github.com/stretchr/testify/require"
    {{#if use-mocks}}
    - "github.com/stretchr/testify/mock"
    {{/if}}
    {{/if}}
    {{#if gomock}}
    - "github.com/golang/mock/gomock"
    {{/if}}
    {{#if property-based}}
    - "github.com/leanovate/gopter"
    - "github.com/leanovate/gopter/gen"
    - "github.com/leanovate/gopter/prop"
    {{/if}}
    {{#each custom-imports}}
    - "{{import}}"
    {{/each}}

  source_dependencies:
    - package: "{{source-package}}"
      file: "{{source-file}}"
      function: "{{target-function}}"

acceptance_criteria:
  - criterion: "All test scenarios pass"
    verification: "go test -v {{file-path}}"

  - criterion: "Happy path tested"
    verification: "Happy path test passes"

  - criterion: "Error cases covered"
    verification: "All error scenario tests pass"

  - criterion: "Edge cases tested"
    verification: "Edge case tests pass"

  - criterion: "Boundary conditions tested"
    verification: "Boundary tests pass"

  - criterion: "Code coverage >= {{coverage-target}}%"
    verification: "go test -cover shows >= {{coverage-target}}%"

  {{#if branch-coverage-target}}
  - criterion: "Branch coverage >= {{branch-coverage-target}}%"
    verification: "Branch coverage analysis"
  {{/if}}

  {{#if use-mocks}}
  - criterion: "All mock expectations verified"
    verification: "Mock assertion tests pass"
  {{/if}}

  {{#if race-detection}}
  - criterion: "No race conditions detected"
    verification: "go test -race passes"
  {{/if}}

  {{#if benchmarks}}
  - criterion: "Benchmarks meet performance targets"
    verification: "Benchmark results within targets"
  {{/if}}

  {{#if mutation-testing}}
  - criterion: "Mutation score >= {{mutation-score-target}}%"
    verification: "Mutation testing passes threshold"
  {{/if}}

test_quality:
  principles:
    - "Tests are independent and isolated"
    - "Tests are deterministic"
    - "Tests are fast"
    - "Tests are readable"
    - "Tests follow AAA pattern (Arrange, Act, Assert)"

  anti_patterns_avoided:
    {{#each anti-patterns}}
    - "{{pattern}}"
    {{/each}}

  naming_convention:
    format: "Test{{FunctionName}}_{{Scenario}}_{{ExpectedBehavior}}"
    examples:
      {{#each naming-examples}}
      - "{{example}}"
      {{/each}}

documentation:
  test_documentation:
    inline_comments: true
    behavior_description: true
    example_usage: {{include-examples}}

  godoc:
    enabled: {{godoc-enabled}}
    examples:
      {{#each godoc-examples}}
      - name: "Example{{../target-function}}_{{name}}"
        code: |
          func Example{{../target-function}}_{{name}}() {
              {{example-code}}
              // Output: {{expected-output}}
          }
      {{/each}}

best_practices:
  test_data:
    - "Use meaningful test data"
    - "Avoid magic numbers"
    - "Use constants for test values"
    - "Test data should be self-documenting"

  assertions:
    - "Use specific assertions (Equal, Contains, etc.)"
    - "Include helpful assertion messages"
    - "Assert on exact values, not approximations"
    - "One logical assertion per test (when possible)"

  mocking:
    - "Mock external dependencies only"
    - "Verify mock interactions"
    - "Use strict mocks when order matters"
    - "Clear mock setup in test arrange phase"

  organization:
    - "Group related tests in subtests"
    - "Use table-driven tests for multiple scenarios"
    - "Keep test code DRY with helpers"
    - "Separate test files from production code"

performance_requirements:
  execution_time:
    max_single_test: "{{max-test-duration}}"
    max_suite_duration: "{{max-suite-duration}}"

  resource_usage:
    max_memory: "{{max-memory}}"
    no_goroutine_leaks: true

constitution_compliance:
  {{#each constitution-checks}}
  - rule: "{{rule}}"
    compliant: {{compliant}}
    {{#if not compliant}}
    justification: "{{justification}}"
    {{/if}}
  {{/each}}

debugging:
  verbose_output: {{verbose-output}}
  {{#if verbose-output}}
  logging:
    level: "{{log-level}}"
    output: "{{log-output}}"
  {{/if}}

  failure_messages:
    descriptive: true
    include_actual_expected: true
    include_context: true

ci_cd:
  pipeline_stage: "unit-test"
  run_on:
    - "push"
    - "pull-request"

  failure_handling:
    block_merge: true
    notify_on_failure: {{notify-on-failure}}

tracking:
  status: "pending"
  assigned_to: null
  started_at: null
  completed_at: null
  tests_passing: false
  test_count: {{test-case-count}}
  code_coverage: 0
  branch_coverage: 0
  last_run: null
```
