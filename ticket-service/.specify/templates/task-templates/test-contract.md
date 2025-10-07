# {{task-id}}: {{test-name}}

```yaml
task:
  id: "{{task-id}}"
  use_case: "{{use-case-id}}"
  phase: {{phase}}
  type: "test-contract"
  name: "{{test-name}}"
  priority: "{{priority}}"

metadata:
  test_name: "{{test-name}}"
  contract_type: "{{contract-type}}"  # api-contract, event-contract, interface-contract, data-contract
  target_component: "{{target-component}}"
  file_path: "{{file-path}}"
  package: "{{package-name}}"
  parallel: {{can-parallelize}}
  estimated_minutes: {{estimated-minutes}}

specification:
  contract:
    type: "{{contract-type}}"
    description: "{{description}}"
    purpose: "{{purpose}}"
    owner: "{{contract-owner}}"

  {{#if api-contract}}
  api_contract:
    endpoint: "{{endpoint}}"
    method: "{{http-method}}"

    request_schema:
      format: "json-schema"
      schema: |
        {{request-schema-json}}

    response_schema:
      format: "json-schema"
      schema: |
        {{response-schema-json}}

    status_codes:
      {{#each status-codes}}
      - code: {{code}}
        description: "{{description}}"
        schema: |
          {{schema}}
      {{/each}}

    headers:
      request:
        {{#each request-headers}}
        - name: "{{name}}"
          required: {{required}}
          pattern: "{{pattern}}"
        {{/each}}

      response:
        {{#each response-headers}}
        - name: "{{name}}"
          required: {{required}}
          pattern: "{{pattern}}"
        {{/each}}
  {{/if}}

  {{#if event-contract}}
  event_contract:
    event_type: "{{event-type}}"
    subject: "{{nats-subject}}"
    version: "{{event-version}}"

    schema:
      format: "json-schema"
      schema: |
        {{event-schema-json}}

    metadata_requirements:
      {{#each metadata-fields}}
      - field: "{{field}}"
        type: "{{type}}"
        required: {{required}}
        format: "{{format}}"
      {{/each}}

    ordering_guarantees: "{{ordering}}"  # ordered, unordered, partitioned
    delivery_semantics: "{{delivery}}"  # at-least-once, at-most-once, exactly-once
  {{/if}}

  {{#if interface-contract}}
  interface_contract:
    interface_name: "{{interface-name}}"
    package: "{{interface-package}}"

    methods:
      {{#each methods}}
      - name: "{{name}}"
        signature: "{{signature}}"
        behavior: "{{behavior}}"
        preconditions:
          {{#each preconditions}}
          - "{{condition}}"
          {{/each}}
        postconditions:
          {{#each postconditions}}
          - "{{condition}}"
          {{/each}}
        errors:
          {{#each errors}}
          - type: "{{type}}"
            condition: "{{condition}}"
          {{/each}}
      {{/each}}
  {{/if}}

  {{#if data-contract}}
  data_contract:
    entity: "{{entity-name}}"
    storage: "{{storage-type}}"  # database, cache, message-queue

    schema:
      {{#each fields}}
      - name: "{{name}}"
        type: "{{type}}"
        required: {{required}}
        {{#if constraints}}
        constraints:
          {{#each constraints}}
          - "{{constraint}}"
          {{/each}}
        {{/if}}
        {{#if format}}
        format: "{{format}}"
        {{/if}}
      {{/each}}

    invariants:
      {{#each invariants}}
      - rule: "{{rule}}"
        description: "{{description}}"
      {{/each}}

    {{#if relationships}}
    relationships:
      {{#each relationships}}
      - type: "{{type}}"  # one-to-one, one-to-many, many-to-many
        entity: "{{entity}}"
        constraint: "{{constraint}}"
      {{/each}}
    {{/if}}
  {{/if}}

  validation_rules:
    {{#each validation-rules}}
    - rule: "{{rule}}"
      description: "{{description}}"
      severity: "{{severity}}"  # error, warning
    {{/each}}

  breaking_changes:
    policy: "{{breaking-change-policy}}"  # none-allowed, semver, explicit-approval
    detection: "{{detection-method}}"  # automated, manual

  versioning:
    version: "{{contract-version}}"
    changelog:
      {{#each changelog}}
      - version: "{{version}}"
        date: "{{date}}"
        changes: "{{changes}}"
      {{/each}}

implementation:
  gen_agent: "/gen-contract-test"
  gen_agent_params:
    contract_type: "{{contract-type}}"
    target: "{{target-component}}"
    schema_validation: true
    {{#if api-contract}}
    openapi_spec: "{{openapi-spec-path}}"
    {{/if}}
    {{#if event-contract}}
    event_schema: "{{event-schema-path}}"
    {{/if}}

  test_structure:
    framework: "testing"  # Go standard testing
    {{#if json-schema}}
    schema_validator: "github.com/xeipuuv/gojsonschema"
    {{/if}}

  {{#if api-contract}}
  api_contract_tests:
    request_validation:
      test: |
        func Test{{test-name}}_RequestSchema(t *testing.T) {
            tests := []struct {
                name    string
                payload interface{}
                valid   bool
            }{
                {{#each request-test-cases}}
                {
                    name:    "{{name}}",
                    payload: {{payload}},
                    valid:   {{valid}},
                },
                {{/each}}
            }

            schemaLoader := gojsonschema.NewStringLoader(`{{request-schema-json}}`)

            for _, tt := range tests {
                t.Run(tt.name, func(t *testing.T) {
                    payloadLoader := gojsonschema.NewGoLoader(tt.payload)
                    result, err := gojsonschema.Validate(schemaLoader, payloadLoader)

                    require.NoError(t, err, "Schema validation should not error")

                    if tt.valid {
                        assert.True(t, result.Valid(), "Expected valid payload: %v", result.Errors())
                    } else {
                        assert.False(t, result.Valid(), "Expected invalid payload")
                    }
                })
            }
        }

    response_validation:
      test: |
        func Test{{test-name}}_ResponseSchema(t *testing.T) {
            tests := []struct {
                name     string
                response interface{}
                status   int
                valid    bool
            }{
                {{#each response-test-cases}}
                {
                    name:     "{{name}}",
                    response: {{response}},
                    status:   {{status}},
                    valid:    {{valid}},
                },
                {{/each}}
            }

            for _, tt := range tests {
                t.Run(tt.name, func(t *testing.T) {
                    // Get schema for status code
                    schema := getSchemaForStatus(tt.status)
                    schemaLoader := gojsonschema.NewStringLoader(schema)
                    responseLoader := gojsonschema.NewGoLoader(tt.response)

                    result, err := gojsonschema.Validate(schemaLoader, responseLoader)

                    require.NoError(t, err)

                    if tt.valid {
                        assert.True(t, result.Valid(), "Expected valid response: %v", result.Errors())
                    } else {
                        assert.False(t, result.Valid(), "Expected invalid response")
                    }
                })
            }
        }

    headers_validation:
      test: |
        func Test{{test-name}}_Headers(t *testing.T) {
            tests := []struct {
                name    string
                headers map[string]string
                valid   bool
            }{
                {{#each header-test-cases}}
                {
                    name:    "{{name}}",
                    headers: map[string]string{ {{headers}} },
                    valid:   {{valid}},
                },
                {{/each}}
            }

            for _, tt := range tests {
                t.Run(tt.name, func(t *testing.T) {
                    valid := validateHeaders(tt.headers, requiredHeaders)
                    assert.Equal(t, tt.valid, valid)
                })
            }
        }

    status_codes_validation:
      test: |
        func Test{{test-name}}_StatusCodes(t *testing.T) {
            allowedCodes := map[int]bool{
                {{#each status-codes}}
                {{code}}: true,
                {{/each}}
            }

            // Test endpoint returns only documented status codes
            t.Run("OnlyDocumentedStatusCodes", func(t *testing.T) {
                // This would be verified via integration tests
                // checking actual API responses
            })
        }
  {{/if}}

  {{#if event-contract}}
  event_contract_tests:
    schema_validation:
      test: |
        func Test{{test-name}}_EventSchema(t *testing.T) {
            tests := []struct {
                name  string
                event interface{}
                valid bool
            }{
                {{#each event-test-cases}}
                {
                    name:  "{{name}}",
                    event: {{event}},
                    valid: {{valid}},
                },
                {{/each}}
            }

            schemaLoader := gojsonschema.NewStringLoader(`{{event-schema-json}}`)

            for _, tt := range tests {
                t.Run(tt.name, func(t *testing.T) {
                    eventLoader := gojsonschema.NewGoLoader(tt.event)
                    result, err := gojsonschema.Validate(schemaLoader, eventLoader)

                    require.NoError(t, err)

                    if tt.valid {
                        assert.True(t, result.Valid(), "Expected valid event: %v", result.Errors())
                    } else {
                        assert.False(t, result.Valid(), "Expected invalid event")
                    }
                })
            }
        }

    metadata_validation:
      test: |
        func Test{{test-name}}_EventMetadata(t *testing.T) {
            requiredFields := []string{
                {{#each metadata-fields}}
                "{{field}}",
                {{/each}}
            }

            tests := []struct {
                name  string
                event map[string]interface{}
                valid bool
            }{
                {{#each metadata-test-cases}}
                {
                    name:  "{{name}}",
                    event: map[string]interface{}{ {{event}} },
                    valid: {{valid}},
                },
                {{/each}}
            }

            for _, tt := range tests {
                t.Run(tt.name, func(t *testing.T) {
                    valid := true
                    for _, field := range requiredFields {
                        if _, ok := tt.event[field]; !ok {
                            valid = false
                            break
                        }
                    }

                    assert.Equal(t, tt.valid, valid)
                })
            }
        }

    backward_compatibility:
      test: |
        func Test{{test-name}}_BackwardCompatibility(t *testing.T) {
            // Test that old event versions can still be parsed
            previousVersions := []string{
                {{#each previous-versions}}
                "{{version}}",
                {{/each}}
            }

            for _, version := range previousVersions {
                t.Run("Version_"+version, func(t *testing.T) {
                    schema := loadSchemaVersion(version)
                    event := generateSampleEvent(version)

                    schemaLoader := gojsonschema.NewStringLoader(schema)
                    eventLoader := gojsonschema.NewGoLoader(event)

                    result, err := gojsonschema.Validate(schemaLoader, eventLoader)

                    require.NoError(t, err)
                    assert.True(t, result.Valid(), "Backward compatibility broken for version %s", version)
                })
            }
        }
  {{/if}}

  {{#if interface-contract}}
  interface_contract_tests:
    method_signatures:
      test: |
        func Test{{test-name}}_MethodSignatures(t *testing.T) {
            // Verify interface methods match contract
            var _ {{interface-name}} = (*{{implementation-type}})(nil)

            // This test compiles only if signatures match
            t.Run("SignaturesMatch", func(t *testing.T) {
                // Compilation is the test
            })
        }

    behavior_contract:
      test: |
        func Test{{test-name}}_BehaviorContract(t *testing.T) {
            {{#each methods}}
            t.Run("{{name}}_Behavior", func(t *testing.T) {
                impl := New{{../implementation-type}}({{constructor-args}})

                {{#each behavior-tests}}
                t.Run("{{test-name}}", func(t *testing.T) {
                    // Test: {{description}}
                    {{test-code}}
                })
                {{/each}}
            })
            {{/each}}
        }

    precondition_validation:
      test: |
        func Test{{test-name}}_Preconditions(t *testing.T) {
            {{#each methods}}
            t.Run("{{name}}_Preconditions", func(t *testing.T) {
                impl := New{{../implementation-type}}({{constructor-args}})

                {{#each preconditions}}
                t.Run("Violates_{{@index}}", func(t *testing.T) {
                    // Precondition: {{condition}}
                    {{violation-test-code}}
                })
                {{/each}}
            })
            {{/each}}
        }

    postcondition_validation:
      test: |
        func Test{{test-name}}_Postconditions(t *testing.T) {
            {{#each methods}}
            t.Run("{{name}}_Postconditions", func(t *testing.T) {
                impl := New{{../implementation-type}}({{constructor-args}})

                {{#each postconditions}}
                t.Run("Guarantees_{{@index}}", func(t *testing.T) {
                    // Postcondition: {{condition}}
                    {{guarantee-test-code}}
                })
                {{/each}}
            })
            {{/each}}
        }
  {{/if}}

  {{#if data-contract}}
  data_contract_tests:
    schema_validation:
      test: |
        func Test{{test-name}}_DataSchema(t *testing.T) {
            tests := []struct {
                name string
                data interface{}
                valid bool
            }{
                {{#each data-test-cases}}
                {
                    name: "{{name}}",
                    data: {{data}},
                    valid: {{valid}},
                },
                {{/each}}
            }

            for _, tt := range tests {
                t.Run(tt.name, func(t *testing.T) {
                    err := validateDataSchema(tt.data)

                    if tt.valid {
                        assert.NoError(t, err)
                    } else {
                        assert.Error(t, err)
                    }
                })
            }
        }

    invariants_validation:
      test: |
        func Test{{test-name}}_Invariants(t *testing.T) {
            {{#each invariants}}
            t.Run("{{rule}}", func(t *testing.T) {
                // Invariant: {{description}}
                {{validation-code}}
            })
            {{/each}}
        }

    constraints_validation:
      test: |
        func Test{{test-name}}_Constraints(t *testing.T) {
            {{#each fields}}
            {{#if constraints}}
            t.Run("{{name}}_Constraints", func(t *testing.T) {
                {{#each constraints}}
                t.Run("{{@index}}", func(t *testing.T) {
                    // Constraint: {{constraint}}
                    {{constraint-test-code}}
                })
                {{/each}}
            })
            {{/if}}
            {{/each}}
        }
  {{/if}}

  breaking_change_detection:
    test: |
      func Test{{test-name}}_NoBreakingChanges(t *testing.T) {
          currentSchema := loadCurrentSchema()
          previousSchema := loadPreviousSchema()

          changes := detectSchemaChanges(previousSchema, currentSchema)

          var breakingChanges []string
          for _, change := range changes {
              if change.IsBreaking {
                  breakingChanges = append(breakingChanges, change.Description)
              }
          }

          if len(breakingChanges) > 0 {
              t.Errorf("Breaking changes detected:\n%s", strings.Join(breakingChanges, "\n"))
          }
      }

  helpers:
    {{#each helper-functions}}
    - name: "{{name}}"
      description: "{{description}}"
      code: |
        {{code}}
    {{/each}}

testing:
  meta_tests:
    - name: "Test{{test-name}}_TestCoverage"
      description: "Verify contract tests cover all scenarios"
      file: "{{file-path}}"

  continuous_validation:
    enabled: {{continuous-validation}}
    {{#if continuous-validation}}
    frequency: "{{validation-frequency}}"
    on_events:
      - "pre-commit"
      - "pre-push"
      - "ci-pipeline"
    {{/if}}

dependencies:
  imports:
    - "testing"
    - "github.com/stretchr/testify/assert"
    - "github.com/stretchr/testify/require"
    {{#if json-schema}}
    - "github.com/xeipuuv/gojsonschema"
    {{/if}}
    {{#each custom-imports}}
    - "{{import}}"
    {{/each}}

  test_fixtures:
    {{#each fixtures}}
    - name: "{{name}}"
      path: "{{path}}"
      description: "{{description}}"
    {{/each}}

  external_schemas:
    {{#each external-schemas}}
    - name: "{{name}}"
      path: "{{path}}"
      version: "{{version}}"
    {{/each}}

acceptance_criteria:
  - criterion: "All contract test cases pass"
    verification: "go test -v {{file-path}}"

  - criterion: "Schema validation tests cover valid and invalid cases"
    verification: "Test cases include both positive and negative scenarios"

  {{#if api-contract}}
  - criterion: "Request and response schemas validated"
    verification: "Schema validation tests pass"

  - criterion: "All documented status codes tested"
    verification: "Status code tests pass"
  {{/if}}

  {{#if event-contract}}
  - criterion: "Event schema and metadata validated"
    verification: "Event schema tests pass"

  - criterion: "Backward compatibility maintained"
    verification: "Backward compatibility tests pass"
  {{/if}}

  {{#if interface-contract}}
  - criterion: "Interface methods signatures match contract"
    verification: "Code compiles"

  - criterion: "Preconditions and postconditions validated"
    verification: "Contract behavior tests pass"
  {{/if}}

  {{#if data-contract}}
  - criterion: "Data schema and constraints validated"
    verification: "Schema validation tests pass"

  - criterion: "Invariants hold for all test cases"
    verification: "Invariant tests pass"
  {{/if}}

  - criterion: "No breaking changes introduced"
    verification: "Breaking change detection test passes"

  - criterion: "Contract version documented"
    verification: "Version in contract specification"

documentation:
  contract_spec:
    path: "docs/contracts/{{contract-name}}.md"
    content: |
      # {{contract-name}} Contract

      ## Version
      {{contract-version}}

      ## Description
      {{description}}

      ## Contract Type
      {{contract-type}}

      ## Schema
      ```json
      {{schema-json}}
      ```

      ## Validation Rules
      {{#each validation-rules}}
      - {{rule}}: {{description}}
      {{/each}}

      ## Breaking Change Policy
      {{breaking-change-policy}}

      ## Changelog
      {{#each changelog}}
      ### {{version}} ({{date}})
      {{changes}}
      {{/each}}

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
  tests_passing: false
  test_coverage: 100
  contract_published: false
  stakeholders_approved: false
```
