# {{task-id}}: {{function-name}}

```yaml
task:
  id: "{{task-id}}"
  use_case: "{{use-case-id}}"
  phase: {{phase}}
  type: "function"
  name: "{{function-name}}"
  priority: "{{priority}}"

metadata:
  function_name: "{{function-name}}"
  receiver_type: "{{receiver-type}}"
  file_path: "{{file-path}}"
  package: "{{package-name}}"
  scope: "{{scope}}"  # public, private, internal
  parallel: {{can-parallelize}}
  estimated_minutes: {{estimated-minutes}}

specification:
  function:
    name: "{{function-name}}"
    description: "{{description}}"
    purpose: "{{purpose}}"
    receiver:
      type: "{{receiver-type}}"
      pointer: {{is-pointer}}
      description: "{{receiver-description}}"

  signature:
    parameters:
      {{#each parameters}}
      - name: "{{name}}"
        type: "{{type}}"
        description: "{{description}}"
        {{#if optional}}
        optional: true
        default: {{default}}
        {{/if}}
        {{#if variadic}}
        variadic: true
        {{/if}}
      {{/each}}

    returns:
      {{#each return-values}}
      - type: "{{type}}"
        description: "{{description}}"
        {{#if named}}
        name: "{{name}}"
        {{/if}}
      {{/each}}

  behavior:
    description: "{{behavior-description}}"
    preconditions:
      {{#each preconditions}}
      - condition: "{{condition}}"
        validation: "{{validation}}"
      {{/each}}

    postconditions:
      {{#each postconditions}}
      - condition: "{{condition}}"
        guarantee: "{{guarantee}}"
      {{/each}}

    side_effects:
      {{#each side-effects}}
      - type: "{{type}}"  # state-mutation, io-operation, external-call, logging
        description: "{{description}}"
        {{#if idempotent}}
        idempotent: true
        {{/if}}
      {{/each}}

    complexity:
      time: "{{time-complexity}}"  # O(1), O(n), O(log n), etc.
      space: "{{space-complexity}}"

  error_handling:
    errors:
      {{#each errors}}
      - type: "{{error-type}}"
        condition: "{{condition}}"
        message: "{{message}}"
        recoverable: {{recoverable}}
      {{/each}}

    strategy: "{{error-strategy}}"  # return-error, panic, log-and-continue

implementation:
  gen_agent: "/gen-function"
  gen_agent_params:
    function_name: "{{function-name}}"
    receiver: "{{receiver-type}}"
    scope: "{{scope}}"
    {{#if pure-function}}
    pure: true
    {{/if}}
    {{#if concurrent-safe}}
    thread_safe: true
    {{/if}}

  function_structure:
    signature: |
      {{#if receiver-type}}
      func ({{receiver-var}} {{#if is-pointer}}*{{/if}}{{receiver-type}}) {{function-name}}(
          {{#each parameters}}
          {{name}} {{#if variadic}}...{{/if}}{{type}},
          {{/each}}
      ) ({{#each return-values}}{{#if named}}{{name}} {{/if}}{{type}}, {{/each}}) {
      {{else}}
      func {{function-name}}(
          {{#each parameters}}
          {{name}} {{#if variadic}}...{{/if}}{{type}},
          {{/each}}
      ) ({{#each return-values}}{{#if named}}{{name}} {{/if}}{{type}}, {{/each}}) {
      {{/if}}

  implementation_steps:
    {{#each implementation-steps}}
    {{@index}}:
      step: "{{step}}"
      description: "{{description}}"
      code: |
        {{code}}
      {{#if error-handling}}
      error_handling: |
        {{error-handling}}
      {{/if}}
    {{/each}}

  complete_implementation: |
    {{#if receiver-type}}
    func ({{receiver-var}} {{#if is-pointer}}*{{/if}}{{receiver-type}}) {{function-name}}(
    {{else}}
    func {{function-name}}(
    {{/if}}
        {{#each parameters}}
        {{name}} {{#if variadic}}...{{/if}}{{type}},
        {{/each}}
    ) ({{#each return-values}}{{#if named}}{{name}} {{/if}}{{type}}, {{/each}}) {
        {{#each implementation-steps}}
        // {{description}}
        {{code}}

        {{#if error-handling}}
        {{error-handling}}
        {{/if}}

        {{/each}}
    }

  {{#if concurrent-safe}}
  concurrency:
    thread_safe: true
    synchronization:
      {{#each sync-primitives}}
      - type: "{{type}}"  # mutex, rwmutex, atomic, channel
        purpose: "{{purpose}}"
        location: "{{location}}"
      {{/each}}
    lock_ordering:
      {{#each lock-order}}
      - "{{lock}}"
      {{/each}}
  {{/if}}

  {{#if pure-function}}
  purity:
    no_side_effects: true
    deterministic: true
    referential_transparency: true
  {{/if}}

  helper_functions:
    {{#each helpers}}
    - name: "{{name}}"
      description: "{{description}}"
      signature: "{{signature}}"
      implementation: |
        {{implementation}}
    {{/each}}

  type_definitions:
    {{#each type-defs}}
    - name: "{{name}}"
      kind: "{{kind}}"  # struct, interface, type-alias
      definition: |
        {{definition}}
    {{/each}}

  constants:
    {{#each constants}}
    - name: "{{name}}"
      type: "{{type}}"
      value: {{value}}
      description: "{{description}}"
    {{/each}}

testing:
  contract_tests:
    - name: "Test{{function-name}}_Signature"
      description: "Validate function signature matches contract"
      type: "contract"
      file: "{{package-path}}/{{function-name-snake}}_test.go"
      initial_state: "FAILING"

    - name: "Test{{function-name}}_Behavior"
      description: "Validate function behavior contract"
      type: "contract"
      file: "{{package-path}}/{{function-name-snake}}_test.go"
      test_cases:
        {{#each behavior-contracts}}
        - "{{contract}}"
        {{/each}}
      initial_state: "FAILING"

  unit_tests:
    - name: "Test{{function-name}}_Success"
      description: "Test successful execution path"
      setup:
        {{#each test-setup}}
        - "{{step}}"
        {{/each}}
      test_cases:
        {{#each success-test-cases}}
        - name: "{{name}}"
          input: {{input}}
          expected_output: {{expected-output}}
          description: "{{description}}"
        {{/each}}
      file: "{{package-path}}/{{function-name-snake}}_test.go"

    - name: "Test{{function-name}}_ErrorCases"
      description: "Test error handling"
      test_cases:
        {{#each error-test-cases}}
        - name: "{{name}}"
          input: {{input}}
          expected_error: "{{expected-error}}"
          description: "{{description}}"
        {{/each}}
      file: "{{package-path}}/{{function-name-snake}}_test.go"

    {{#each preconditions}}
    - name: "Test{{function-name}}_Precondition_{{@index}}"
      description: "Test precondition: {{condition}}"
      test_steps:
        - "Create input violating precondition"
        - "Call function"
        - "Assert expected error"
      file: "{{package-path}}/{{function-name-snake}}_test.go"
    {{/each}}

    {{#each postconditions}}
    - name: "Test{{function-name}}_Postcondition_{{@index}}"
      description: "Test postcondition: {{condition}}"
      test_steps:
        - "Call function with valid input"
        - "Assert postcondition holds"
      file: "{{package-path}}/{{function-name-snake}}_test.go"
    {{/each}}

    {{#if pure-function}}
    - name: "Test{{function-name}}_Determinism"
      description: "Test function is deterministic"
      test_steps:
        - "Call function multiple times with same input"
        - "Assert all outputs are identical"
      file: "{{package-path}}/{{function-name-snake}}_test.go"
    {{/if}}

    {{#if concurrent-safe}}
    - name: "Test{{function-name}}_Concurrency"
      description: "Test concurrent access safety"
      test_steps:
        - "Create goroutines calling function concurrently"
        - "Assert no race conditions"
        - "Assert correct results"
      file: "{{package-path}}/{{function-name-snake}}_test.go"
    {{/if}}

  edge_case_tests:
    {{#each edge-cases}}
    - name: "Test{{function-name}}_EdgeCase_{{@index}}"
      description: "{{description}}"
      input: {{input}}
      expected: {{expected}}
      file: "{{package-path}}/{{function-name-snake}}_test.go"
    {{/each}}

  {{#if benchmarks}}
  benchmarks:
    - name: "Benchmark{{function-name}}"
      description: "Benchmark function performance"
      setup: |
        {{benchmark-setup}}
      benchmark: |
        func Benchmark{{function-name}}(b *testing.B) {
            {{benchmark-code}}
            b.ResetTimer()
            for i := 0; i < b.N; i++ {
                {{receiver-var}}.{{function-name}}({{benchmark-args}})
            }
        }
      file: "{{package-path}}/{{function-name-snake}}_test.go"

    {{#each benchmark-cases}}
    - name: "Benchmark{{function-name}}_{{name}}"
      description: "{{description}}"
      file: "{{package-path}}/{{function-name-snake}}_test.go"
    {{/each}}
  {{/if}}

  test_helpers:
    {{#each test-helpers}}
    - name: "{{name}}"
      description: "{{description}}"
      code: |
        {{code}}
    {{/each}}

  table_driven_tests:
    enabled: {{use-table-driven}}
    {{#if use-table-driven}}
    structure: |
      func Test{{function-name}}(t *testing.T) {
          tests := []struct {
              name    string
              {{#each parameters}}
              {{name}} {{type}}
              {{/each}}
              {{#each return-values}}
              want{{@index}} {{type}}
              {{/each}}
              wantErr bool
          }{
              {{#each table-test-cases}}
              {
                  name: "{{name}}",
                  {{#each input-values}}
                  {{param}}: {{value}},
                  {{/each}}
                  {{#each expected-values}}
                  want{{@index}}: {{value}},
                  {{/each}}
                  wantErr: {{want-error}},
              },
              {{/each}}
          }

          for _, tt := range tests {
              t.Run(tt.name, func(t *testing.T) {
                  {{#if receiver-type}}
                  got{{#if multi-return}}, {{#each return-values}}{{#unless @first}}got{{@index}}, {{/unless}}{{/each}}{{/if}}err := {{receiver-var}}.{{function-name}}({{#each parameters}}tt.{{name}}, {{/each}})
                  {{else}}
                  got{{#if multi-return}}, {{#each return-values}}{{#unless @first}}got{{@index}}, {{/unless}}{{/each}}{{/if}}err := {{function-name}}({{#each parameters}}tt.{{name}}, {{/each}})
                  {{/if}}

                  if (err != nil) != tt.wantErr {
                      t.Errorf("{{function-name}}() error = %v, wantErr %v", err, tt.wantErr)
                      return
                  }

                  {{#each return-values}}
                  {{#unless @last}}
                  if !reflect.DeepEqual(got{{#unless @first}}{{@index}}{{/unless}}, tt.want{{@index}}) {
                      t.Errorf("{{../function-name}}() got{{@index}} = %v, want %v", got{{#unless @first}}{{@index}}{{/unless}}, tt.want{{@index}})
                  }
                  {{/unless}}
                  {{/each}}
              })
          }
      }
    {{/if}}

dependencies:
  imports:
    {{#each imports}}
    - "{{package}}"
    {{/each}}

  {{#if receiver-type}}
  receiver_dependencies:
    - type: "{{receiver-type}}"
      package: "{{receiver-package}}"
      fields:
        {{#each receiver-fields}}
        - name: "{{name}}"
          type: "{{type}}"
          purpose: "{{purpose}}"
        {{/each}}
  {{/if}}

  components:
    {{#each component-deps}}
    - id: "{{id}}"
      type: "{{type}}"
      reason: "{{reason}}"
      methods_used: [{{methods}}]
    {{/each}}

acceptance_criteria:
  - criterion: "Function compiles with correct signature"
    verification: "Code builds without errors"

  - criterion: "All unit tests pass"
    verification: "go test -v {{package-path}}"

  - criterion: "Contract tests validate behavior"
    verification: "Contract tests pass"

  {{#each preconditions}}
  - criterion: "Precondition validated: {{condition}}"
    verification: "Precondition test passes"
  {{/each}}

  {{#each postconditions}}
  - criterion: "Postcondition guaranteed: {{condition}}"
    verification: "Postcondition test passes"
  {{/each}}

  {{#if pure-function}}
  - criterion: "Function is pure (no side effects, deterministic)"
    verification: "Purity tests pass"
  {{/if}}

  {{#if concurrent-safe}}
  - criterion: "Function is thread-safe"
    verification: "go test -race passes"
  {{/if}}

  - criterion: "Error handling covers all error cases"
    verification: "Error test cases pass"

  - criterion: "Edge cases handled correctly"
    verification: "Edge case tests pass"

  {{#if code-coverage-target}}
  - criterion: "Code coverage >= {{code-coverage-target}}%"
    verification: "go test -cover shows >= {{code-coverage-target}}%"
  {{/if}}

performance_requirements:
  {{#if time-budget}}
  execution_time:
    max: "{{max-execution-time}}"
    typical: "{{typical-execution-time}}"
  {{/if}}

  {{#if memory-budget}}
  memory:
    max_allocation: "{{max-memory}}"
    no_heap_escape: {{no-heap-escape}}
  {{/if}}

  {{#if benchmarks}}
  benchmark_targets:
    {{#each benchmark-targets}}
    - metric: "{{metric}}"
      target: "{{target}}"
    {{/each}}
  {{/if}}

documentation:
  godoc: |
    // {{function-name}} {{description}}
    //
    {{#if detailed-doc}}
    // {{detailed-doc}}
    //
    {{/if}}
    {{#if preconditions}}
    // Preconditions:
    {{#each preconditions}}
    //   - {{condition}}
    {{/each}}
    //
    {{/if}}
    {{#if postconditions}}
    // Postconditions:
    {{#each postconditions}}
    //   - {{condition}}
    {{/each}}
    //
    {{/if}}
    {{#each parameters}}
    // Parameters:
    //   {{name}}: {{description}}
    {{/each}}
    //
    {{#each return-values}}
    // Returns:
    //   {{#if name}}{{name}}: {{/if}}{{description}}
    {{/each}}
    {{#if errors}}
    //
    // Errors:
    {{#each errors}}
    //   - {{error-type}}: {{message}} ({{condition}})
    {{/each}}
    {{/if}}
    {{#if examples}}
    //
    // Example:
    {{#each examples}}
    //   {{code}}
    {{/each}}
    {{/if}}

  examples:
    {{#each examples}}
    - name: "Example{{../function-name}}_{{name}}"
      code: |
        func Example{{../function-name}}_{{name}}() {
            {{code}}
            // Output:
            {{output}}
        }
      file: "{{../package-path}}/example_test.go"
    {{/each}}

constitution_compliance:
  {{#each constitution-checks}}
  - rule: "{{rule}}"
    compliant: {{compliant}}
    {{#if not compliant}}
    justification: "{{justification}}"
    {{/if}}
  {{/each}}

code_quality:
  linting:
    golangci_lint: true
    custom_rules:
      {{#each lint-rules}}
      - rule: "{{rule}}"
        enforced: true
      {{/each}}

  style_guidelines:
    naming: "{{naming-convention}}"  # camelCase, PascalCase
    error_wrapping: {{use-error-wrapping}}
    early_returns: {{prefer-early-returns}}

  complexity_limits:
    cyclomatic: {{max-cyclomatic}}
    cognitive: {{max-cognitive}}
    max_lines: {{max-lines}}

tracking:
  status: "pending"
  assigned_to: null
  started_at: null
  completed_at: null
  tests_passing: false
  test_coverage: 0
  benchmarked: {{benchmarks}}
  code_reviewed: false
  documented: false
```
