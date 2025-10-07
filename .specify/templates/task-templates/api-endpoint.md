# {{task-id}}: {{endpoint-name}}

```yaml
task:
  id: "{{task-id}}"
  use_case: "{{use-case-id}}"
  phase: {{phase}}
  type: "api-endpoint"
  name: "{{endpoint-name}}"
  priority: "{{priority}}"

metadata:
  http_method: "{{http-method}}"
  path: "{{endpoint-path}}"
  handler_name: "{{handler-name}}"
  file_path: "{{file-path}}"
  package: "{{package-name}}"
  parallel: {{can-parallelize}}
  estimated_minutes: {{estimated-minutes}}

specification:
  endpoint:
    method: "{{http-method}}"
    path: "{{endpoint-path}}"
    summary: "{{summary}}"
    description: "{{description}}"

  authentication:
    required: {{auth-required}}
    method: "{{auth-method}}"  # jwt, api-key, tenant, none
    scopes: [{{auth-scopes}}]

  request:
    content_type: "application/json"
    schema:
      {{#each request-fields}}
      {{name}}:
        type: "{{type}}"
        required: {{required}}
        validation: "{{validation}}"
        description: "{{description}}"
        example: {{example}}
      {{/each}}

    path_parameters:
      {{#each path-params}}
      {{name}}:
        type: "{{type}}"
        required: true
        description: "{{description}}"
        pattern: "{{pattern}}"
      {{/each}}

    query_parameters:
      {{#each query-params}}
      {{name}}:
        type: "{{type}}"
        required: {{required}}
        default: {{default}}
        description: "{{description}}"
      {{/each}}

    headers:
      required:
        - "Content-Type: application/json"
        {{#if auth-required}}
        - "Authorization: Bearer {token}"
        {{/if}}
        {{#each custom-headers}}
        - "{{name}}: {{description}}"
        {{/each}}

  response:
    success:
      status_code: {{success-code}}
      content_type: "application/json"
      schema:
        {{#each response-fields}}
        {{name}}:
          type: "{{type}}"
          description: "{{description}}"
          example: {{example}}
        {{/each}}

    errors:
      {{#each error-responses}}
      {{status-code}}:
        description: "{{description}}"
        schema:
          error:
            type: "string"
            example: "{{error-example}}"
          details:
            type: "object"
            example: {{details-example}}
      {{/each}}

implementation:
  gen_agent: "/gen-api"
  gen_agent_params:
    endpoint: "{{http-method}}:{{endpoint-path}}"
    handler: "{{handler-name}}"
    auth: "{{auth-method}}"
    validation: "{{validation-level}}"
    {{#if cache}}
    cache: "{{cache-strategy}}"
    {{/if}}
    {{#if rate-limit}}
    rate-limit: true
    {{/if}}
    middleware: [{{middleware-list}}]

  handler_structure:
    signature: "func (h *{{handler-struct}}) {{handler-name}}(c *gin.Context)"

    implementation_steps:
      1:
        step: "Extract path parameters"
        code: |
          {{#each path-params}}
          {{name}} := c.Param("{{name}}")
          {{/each}}

      2:
        step: "Parse request body"
        code: |
          var req {{request-struct}}
          if err := c.ShouldBindJSON(&req); err != nil {
              c.JSON(400, gin.H{"error": "Invalid request format"})
              return
          }

      3:
        step: "Extract query parameters"
        code: |
          {{#each query-params}}
          {{name}} := c.Query("{{name}}")
          {{/each}}

      {{#if auth-required}}
      4:
        step: "Authenticate and authorize"
        code: |
          userID, err := h.auth.GetUserFromContext(c)
          if err != nil {
              c.JSON(401, gin.H{"error": "Unauthorized"})
              return
          }
          {{#if tenant-isolation}}
          tenantID := c.GetHeader("X-Tenant-ID")
          if !h.auth.CanAccessTenant(userID, tenantID) {
              c.JSON(403, gin.H{"error": "Forbidden"})
              return
          }
          {{/if}}
      {{/if}}

      5:
        step: "Validate input"
        code: |
          if err := h.validator.Struct(req); err != nil {
              c.JSON(422, gin.H{
                  "error": "Validation failed",
                  "details": formatValidationErrors(err),
              })
              return
          }

      {{#if cache}}
      6:
        step: "Check cache"
        code: |
          cacheKey := fmt.Sprintf("{{cache-key-pattern}}", {{cache-key-args}})
          if cached, err := h.cache.Get(c.Request.Context(), cacheKey); err == nil {
              var response {{response-struct}}
              if err := json.Unmarshal(cached, &response); err == nil {
                  c.Header("X-Cache", "HIT")
                  c.JSON(200, response)
                  return
              }
          }
      {{/if}}

      7:
        step: "Call service layer"
        code: |
          result, err := h.service.{{service-method}}(c.Request.Context(), {{service-args}})
          if err != nil {
              h.handleError(c, err)
              return
          }

      {{#if cache}}
      8:
        step: "Update cache"
        code: |
          if data, err := json.Marshal(result); err == nil {
              h.cache.Set(c.Request.Context(), cacheKey, data, {{cache-ttl}})
          }
      {{/if}}

      9:
        step: "Return response"
        code: |
          c.JSON({{success-code}}, result)

  error_handling:
    strategy: "Domain error mapping"
    mappings:
      {{#each error-mappings}}
      - domain_error: "{{domain-error}}"
        http_status: {{http-status}}
        message: "{{message}}"
      {{/each}}

    handler_function: |
      func (h *{{handler-struct}}) handleError(c *gin.Context, err error) {
          switch {
          {{#each error-mappings}}
          case errors.Is(err, domain.{{domain-error}}):
              c.JSON({{http-status}}, gin.H{"error": "{{message}}"})
          {{/each}}
          default:
              h.logger.Error("Internal server error", "error", err)
              c.JSON(500, gin.H{"error": "Internal server error"})
          }
      }

  middleware:
    {{#each middlewares}}
    - name: "{{name}}"
      order: {{order}}
      config: {{config}}
    {{/each}}

  structs_to_create:
    request:
      name: "{{request-struct}}"
      fields:
        {{#each request-fields}}
        - name: "{{name}}"
          type: "{{go-type}}"
          json_tag: "{{json-tag}}"
          validate_tag: "{{validate-tag}}"
        {{/each}}

    response:
      name: "{{response-struct}}"
      fields:
        {{#each response-fields}}
        - name: "{{name}}"
          type: "{{go-type}}"
          json_tag: "{{json-tag}}"
        {{/each}}

testing:
  contract_tests:
    - name: "Test{{handler-name}}_RequestSchema"
      description: "Validate request schema matches contract"
      type: "contract"
      file: "tests/contract/{{handler-name-snake}}_test.go"
      initial_state: "FAILING"

    - name: "Test{{handler-name}}_ResponseSchema"
      description: "Validate response schema matches contract"
      type: "contract"
      file: "tests/contract/{{handler-name-snake}}_test.go"
      initial_state: "FAILING"

  integration_tests:
    - name: "TestAPI_{{handler-name}}_Success"
      description: "Test successful request flow"
      setup:
        - "Mock service layer"
        - "Setup test server"
      test_steps:
        - "Create valid request"
        - "Send {{http-method}} to {{endpoint-path}}"
        - "Assert {{success-code}} response"
        - "Assert response schema"
      file: "tests/integration/{{handler-name-snake}}_test.go"

    - name: "TestAPI_{{handler-name}}_ValidationError"
      description: "Test validation error handling"
      test_cases:
        {{#each validation-test-cases}}
        - invalid_field: "{{field}}"
          error_expected: "{{error}}"
        {{/each}}
      file: "tests/integration/{{handler-name-snake}}_test.go"

    {{#if auth-required}}
    - name: "TestAPI_{{handler-name}}_Unauthorized"
      description: "Test authentication failure"
      test_steps:
        - "Send request without auth header"
        - "Assert 401 response"
      file: "tests/integration/{{handler-name-snake}}_test.go"
    {{/if}}

  unit_tests:
    - name: "Test{{handler-name}}_ServiceCall"
      description: "Test service layer integration"
      file: "internal/handlers/{{handler-name-snake}}_test.go"

openapi_spec:
  path: "{{endpoint-path}}"
  method: "{{http-method-lower}}"
  spec: |
    {{http-method-lower}}:
      summary: {{summary}}
      description: {{description}}
      tags:
        - {{api-tag}}
      {{#if auth-required}}
      security:
        - {{auth-method}}: []
      {{/if}}
      parameters:
        {{#each path-params}}
        - name: {{name}}
          in: path
          required: true
          schema:
            type: {{openapi-type}}
          description: {{description}}
        {{/each}}
        {{#each query-params}}
        - name: {{name}}
          in: query
          required: {{required}}
          schema:
            type: {{openapi-type}}
          description: {{description}}
        {{/each}}
      {{#if has-request-body}}
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/{{request-struct}}'
      {{/if}}
      responses:
        '{{success-code}}':
          description: Successful response
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/{{response-struct}}'
        {{#each error-responses}}
        '{{status-code}}':
          description: {{description}}
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/ErrorResponse'
        {{/each}}

dependencies:
  imports:
    - "github.com/gin-gonic/gin"
    - "{{module-path}}/internal/domain"
    - "{{module-path}}/internal/service"
    {{#if validation}}
    - "github.com/go-playground/validator/v10"
    {{/if}}
    {{#if cache}}
    - "{{module-path}}/pkg/cache"
    {{/if}}

  components:
    - id: "{{service-component-id}}"
      type: "service"
      reason: "Business logic execution"

    {{#if auth-required}}
    - id: "{{auth-component-id}}"
      type: "middleware"
      reason: "Authentication"
    {{/if}}

    {{#if cache}}
    - id: "{{cache-component-id}}"
      type: "infrastructure"
      reason: "Caching"
    {{/if}}

acceptance_criteria:
  - criterion: "Endpoint responds to {{http-method}} {{endpoint-path}}"
    verification: "curl -X {{http-method}} {{base-url}}{{endpoint-path}}"

  - criterion: "Request schema validated"
    verification: "Contract test passes"

  - criterion: "Response schema matches contract"
    verification: "Contract test passes"

  {{#if auth-required}}
  - criterion: "Returns 401 without authentication"
    verification: "Integration test passes"
  {{/if}}

  - criterion: "Returns {{success-code}} for valid request"
    verification: "Integration test passes"

  - criterion: "Error responses include proper codes and messages"
    verification: "All error scenario tests pass"

  {{#if rate-limit}}
  - criterion: "Rate limiting enforced"
    verification: "Load test shows 429 responses"
  {{/if}}

performance_requirements:
  latency:
    p50: "{{p50-target}}"
    p95: "{{p95-target}}"
    p99: "{{p99-target}}"
  throughput: "{{throughput-target}} req/s"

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
```
