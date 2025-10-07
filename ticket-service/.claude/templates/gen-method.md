# Method Implementation: {{method-name}}

## Method Overview
**Method Name**: {{method-name}}
**Type**: {{type}}
**Validation**: {{validation}}
**Error Handling**: {{error-handling}}
**Logging**: {{logging}}

## Implementation

### Method Signature
```{{language}}
{{#if language == "go"}}
func ({{receiver}}) {{method-name}}(ctx context.Context, {{#each params}}{{name}} {{type}}{{#unless @last}}, {{/unless}}{{/each}}) ({{#each returns}}{{type}}{{#unless @last}}, {{/unless}}{{/each}}) {
{{/if}}
{{#if language == "typescript"}}
{{async}} {{method-name}}({{#each params}}{{name}}: {{type}}{{#unless @last}}, {{/unless}}{{/each}}): Promise<{{return-type}}> {
{{/if}}
{{#if language == "python"}}
{{async}} def {{method-name}}(self, {{#each params}}{{name}}: {{type}}{{#unless @last}}, {{/unless}}{{/each}}) -> {{return-type}}:
{{/if}}
```

### Complete Implementation

{{#if type == "business-logic"}}
```{{language}}
{{#if language == "go"}}
// {{method-name}} {{description}}
func ({{receiver}}) {{method-name}}(ctx context.Context, {{params}}) ({{returns}}) {
    {{#if logging != "none"}}
    // Logging
    {{receiver-var}}.logger.Info("{{method-name}} started",
        {{#each log-fields}}
        "{{key}}", {{value}},
        {{/each}}
    )
    defer func() {
        {{receiver-var}}.logger.Info("{{method-name}} completed")
    }()
    {{/if}}

    {{#if validation}}
    // Input validation
    if err := {{receiver-var}}.validate{{method-name}}Input({{validation-params}}); err != nil {
        {{#if error-handling == "return-error"}}
        return {{zero-values}}, fmt.Errorf("validation failed: %w", err)
        {{/if}}
        {{#if error-handling == "throw-exception"}}
        panic(fmt.Sprintf("validation failed: %v", err))
        {{/if}}
    }
    {{/if}}

    {{#if metrics}}
    // Metrics
    start := time.Now()
    defer func() {
        duration := time.Since(start)
        {{receiver-var}}.metrics.RecordDuration("{{method-name}}", duration)
    }()
    {{/if}}

    // Business logic implementation
    {{#each business-steps}}
    // Step {{@index}}: {{description}}
    {{code}}
    {{#if error-check}}
    if err != nil {
        {{#if ../logging == "detailed"}}
        {{../receiver-var}}.logger.Error("{{description}} failed", "error", err)
        {{/if}}
        return {{zero-values}}, fmt.Errorf("{{error-message}}: %w", err)
    }
    {{/if}}
    {{/each}}

    {{#if logging == "detailed"}}
    {{receiver-var}}.logger.Debug("{{method-name}} result", "result", result)
    {{/if}}

    return {{return-values}}
}
{{/if}}

{{#if language == "typescript"}}
/**
 * {{description}}
 {{#each params}}
 * @param {{name}} - {{param-description}}
 {{/each}}
 * @returns {{return-description}}
 */
async {{method-name}}({{params}}): Promise<{{return-type}}> {
    {{#if logging != "none"}}
    this.logger.info('{{method-name}} started', { {{log-params}} });
    {{/if}}

    {{#if validation}}
    // Input validation
    this.validate{{method-name}}Input({{validation-params}});
    {{/if}}

    {{#if metrics}}
    const startTime = Date.now();
    {{/if}}

    try {
        // Business logic
        {{business-logic}}

        {{#if logging != "none"}}
        this.logger.info('{{method-name}} completed');
        {{/if}}

        return result;
    } catch (error) {
        {{#if logging != "none"}}
        this.logger.error('{{method-name}} failed', { error });
        {{/if}}
        {{#if error-handling == "throw-exception"}}
        throw new {{error-class}}('{{error-message}}', error);
        {{else}}
        throw error;
        {{/if}}
    } finally {
        {{#if metrics}}
        const duration = Date.now() - startTime;
        this.metrics.recordDuration('{{method-name}}', duration);
        {{/if}}
    }
}
{{/if}}
```
{{/if}}

{{#if type == "utility"}}
```{{language}}
{{#if language == "go"}}
// {{method-name}} {{description}}
func {{method-name}}({{params}}) ({{returns}}) {
    {{#if validation}}
    // Input validation
    {{#each validations}}
    if {{condition}} {
        return {{zero-values}}, errors.New("{{error-message}}")
    }
    {{/each}}
    {{/if}}

    // Utility logic
    {{implementation}}

    return {{return-values}}
}
{{/if}}

{{#if language == "typescript"}}
/**
 * {{description}}
 */
export function {{method-name}}({{params}}): {{return-type}} {
    {{#if validation}}
    // Validation
    {{#each validations}}
    if ({{condition}}) {
        throw new ValidationError('{{error-message}}');
    }
    {{/each}}
    {{/if}}

    // Implementation
    {{implementation}}

    return result;
}
{{/if}}
```
{{/if}}

{{#if type == "data-access"}}
```{{language}}
{{#if language == "go"}}
// {{method-name}} {{description}}
func ({{receiver}}) {{method-name}}(ctx context.Context, {{params}}) ({{returns}}) {
    {{#if logging != "none"}}
    {{receiver-var}}.logger.Debug("{{method-name}} executing", {{log-params}})
    {{/if}}

    {{#if operation == "query"}}
    // Prepare query
    query := `
        {{sql-query}}
    `

    // Execute query
    rows, err := {{receiver-var}}.db.QueryContext(ctx, query, {{query-args}})
    if err != nil {
        return {{zero-values}}, fmt.Errorf("query execution failed: %w", err)
    }
    defer rows.Close()

    // Scan results
    var results []{{entity-type}}
    for rows.Next() {
        var item {{entity-type}}
        if err := rows.Scan({{scan-fields}}); err != nil {
            return {{zero-values}}, fmt.Errorf("scan failed: %w", err)
        }
        results = append(results, item)
    }

    if err := rows.Err(); err != nil {
        return {{zero-values}}, fmt.Errorf("rows iteration error: %w", err)
    }

    return results, nil
    {{/if}}

    {{#if operation == "insert"}}
    // Begin transaction
    tx, err := {{receiver-var}}.db.BeginTx(ctx, nil)
    if err != nil {
        return {{zero-values}}, fmt.Errorf("begin transaction: %w", err)
    }
    defer tx.Rollback()

    // Execute insert
    query := `{{sql-query}}`
    result, err := tx.ExecContext(ctx, query, {{exec-args}})
    if err != nil {
        return {{zero-values}}, fmt.Errorf("insert failed: %w", err)
    }

    // Get inserted ID
    id, err := result.LastInsertId()
    if err != nil {
        return {{zero-values}}, fmt.Errorf("get insert id: %w", err)
    }

    // Commit transaction
    if err := tx.Commit(); err != nil {
        return {{zero-values}}, fmt.Errorf("commit failed: %w", err)
    }

    {{#if logging != "none"}}
    {{receiver-var}}.logger.Info("{{method-name}} successful", "id", id)
    {{/if}}

    return id, nil
    {{/if}}

    {{#if operation == "update"}}
    query := `{{sql-query}}`
    result, err := {{receiver-var}}.db.ExecContext(ctx, query, {{exec-args}})
    if err != nil {
        return fmt.Errorf("update failed: %w", err)
    }

    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("get rows affected: %w", err)
    }

    if rowsAffected == 0 {
        return ErrNotFound
    }

    return nil
    {{/if}}

    {{#if operation == "delete"}}
    query := `{{sql-query}}`
    result, err := {{receiver-var}}.db.ExecContext(ctx, query, {{exec-args}})
    if err != nil {
        return fmt.Errorf("delete failed: %w", err)
    }

    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("get rows affected: %w", err)
    }

    if rowsAffected == 0 {
        return ErrNotFound
    }

    return nil
    {{/if}}
}
{{/if}}
```
{{/if}}

{{#if type == "integration"}}
```{{language}}
{{#if language == "go"}}
// {{method-name}} {{description}}
func ({{receiver}}) {{method-name}}(ctx context.Context, {{params}}) ({{returns}}) {
    {{#if logging != "none"}}
    {{receiver-var}}.logger.Info("calling external service", "service", "{{external-service}}")
    {{/if}}

    {{#if metrics}}
    start := time.Now()
    defer func() {
        {{receiver-var}}.metrics.RecordExternalCallDuration("{{external-service}}", time.Since(start))
    }()
    {{/if}}

    // Prepare request
    {{request-preparation}}

    // Execute request with retry
    var response {{response-type}}
    err := {{receiver-var}}.retryClient.Do(ctx, func() error {
        resp, err := {{receiver-var}}.httpClient.Do(req)
        if err != nil {
            return fmt.Errorf("request failed: %w", err)
        }
        defer resp.Body.Close()

        if resp.StatusCode != http.StatusOK {
            return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
        }

        if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
            return fmt.Errorf("decode response: %w", err)
        }

        return nil
    })

    if err != nil {
        {{#if logging != "none"}}
        {{receiver-var}}.logger.Error("external service call failed", "error", err)
        {{/if}}
        return {{zero-values}}, fmt.Errorf("{{external-service}} call failed: %w", err)
    }

    return response, nil
}
{{/if}}
```
{{/if}}

### Validation Logic (if validation=true)
```{{language}}
{{#if language == "go"}}
func ({{receiver}}) validate{{method-name}}Input({{params}}) error {
    validator := validator.New()

    // Struct validation
    if err := validator.Struct(input); err != nil {
        return fmt.Errorf("struct validation: %w", err)
    }

    // Custom validation rules
    {{#each custom-validations}}
    if {{condition}} {
        return errors.New("{{error-message}}")
    }
    {{/each}}

    return nil
}
{{/if}}

{{#if language == "typescript"}}
private validate{{method-name}}Input({{params}}): void {
    {{#each validations}}
    if ({{condition}}) {
        throw new ValidationError('{{error-message}}');
    }
    {{/each}}
}
{{/if}}
```

### Error Handling

{{#if error-handling == "return-error"}}
```{{language}}
{{#if language == "go"}}
// Sentinel errors
var (
    Err{{method-name}}Invalid   = errors.New("invalid {{param-name}}")
    Err{{method-name}}NotFound  = errors.New("{{entity}} not found")
    Err{{method-name}}Failed    = errors.New("{{method-name}} operation failed")
)

// Error handling in method
if err != nil {
    return {{zero-values}}, fmt.Errorf("{{operation}} failed: %w", err)
}
{{/if}}
```
{{/if}}

{{#if error-handling == "throw-exception"}}
```{{language}}
{{#if language == "typescript"}}
// Custom error classes
class {{method-name}}Error extends Error {
    constructor(message: string, public readonly cause?: Error) {
        super(message);
        this.name = '{{method-name}}Error';
    }
}

// Throw in method
throw new {{method-name}}Error('{{error-message}}', originalError);
{{/if}}
```
{{/if}}

{{#if error-handling == "result-type"}}
```{{language}}
{{#if language == "go"}}
// Result type
type {{method-name}}Result struct {
    Data  {{data-type}}
    Error error
}

// Return result
return {{method-name}}Result{
    Data:  result,
    Error: nil,
}
{{/if}}

{{#if language == "typescript"}}
type Result<T, E = Error> =
    | { ok: true; value: T }
    | { ok: false; error: E };

// Return result
return { ok: true, value: result };
// or
return { ok: false, error: new Error('failed') };
{{/if}}
```
{{/if}}

### Logging Implementation (if logging != "none")

{{#if logging == "basic"}}
```{{language}}
{{#if language == "go"}}
{{receiver-var}}.logger.Info("{{method-name}} started")
{{receiver-var}}.logger.Error("{{method-name}} failed", "error", err)
{{/if}}
```
{{/if}}

{{#if logging == "detailed"}}
```{{language}}
{{#if language == "go"}}
{{receiver-var}}.logger.Info("{{method-name}} started",
    {{#each log-fields}}
    "{{key}}", {{value}},
    {{/each}}
)

{{receiver-var}}.logger.Debug("{{method-name}} processing",
    "step", "{{step-name}}",
    "details", details,
)

{{receiver-var}}.logger.Error("{{method-name}} failed",
    "error", err,
    "context", context,
)
{{/if}}
```
{{/if}}

{{#if logging == "debug"}}
```{{language}}
{{#if language == "go"}}
{{receiver-var}}.logger.Debug("{{method-name}} input", "params", params)
{{receiver-var}}.logger.Debug("{{method-name}} intermediate", "state", state)
{{receiver-var}}.logger.Debug("{{method-name}} output", "result", result)
{{/if}}
```
{{/if}}

### Performance Metrics (if metrics=true)
```{{language}}
{{#if language == "go"}}
var (
    {{method-name}}Counter = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "{{method-name}}_total",
            Help: "Total number of {{method-name}} calls",
        },
        []string{"status"},
    )

    {{method-name}}Duration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "{{method-name}}_duration_seconds",
            Help: "Duration of {{method-name}} calls",
            Buckets: prometheus.DefBuckets,
        },
        []string{"status"},
    )
)

// Record metrics
start := time.Now()
defer func() {
    duration := time.Since(start)
    status := "success"
    if err != nil {
        status = "error"
    }
    {{method-name}}Counter.WithLabelValues(status).Inc()
    {{method-name}}Duration.WithLabelValues(status).Observe(duration.Seconds())
}()
{{/if}}
```

## Testing

### Unit Tests
```{{language}}
{{#if language == "go"}}
func Test{{method-name}}_Success(t *testing.T) {
    // Arrange
    {{#each test-setup}}
    {{code}}
    {{/each}}

    // Act
    result, err := {{test-call}}

    // Assert
    require.NoError(t, err)
    assert.Equal(t, expected, result)
}

func Test{{method-name}}_ValidationError(t *testing.T) {
    // Test validation failures
    tests := []struct {
        name    string
        input   {{input-type}}
        wantErr error
    }{
        {{#each validation-test-cases}}
        {
            name:    "{{name}}",
            input:   {{input}},
            wantErr: {{expected-error}},
        },
        {{/each}}
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            _, err := {{method-name}}(tt.input)
            assert.ErrorIs(t, err, tt.wantErr)
        })
    }
}

func Test{{method-name}}_Error(t *testing.T) {
    // Test error scenarios
}
{{/if}}

{{#if language == "typescript"}}
describe('{{method-name}}', () => {
    it('should {{success-case}}', async () => {
        // Arrange
        {{test-setup}}

        // Act
        const result = await {{method-name}}({{test-params}});

        // Assert
        expect(result).toEqual(expected);
    });

    it('should handle validation errors', async () => {
        // Test validation
        await expect({{method-name}}(invalidInput)).rejects.toThrow(ValidationError);
    });

    it('should handle errors', async () => {
        // Test error handling
    });
});
{{/if}}
```

### Integration Tests (if type=integration)
```{{language}}
{{#if language == "go"}}
func TestIntegration{{method-name}}(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping integration test")
    }

    // Setup
    {{integration-test-setup}}

    // Test
    result, err := {{method-name}}({{test-params}})

    // Assert
    require.NoError(t, err)
    assert.NotNil(t, result)

    // Cleanup
    {{integration-test-cleanup}}
}
{{/if}}
```

## Documentation

### Method Documentation
```{{language}}
{{#if language == "go"}}
// {{method-name}} {{brief-description}}
//
// {{detailed-description}}
//
// Parameters:
{{#each params}}
//   - {{name}}: {{description}}
{{/each}}
//
// Returns:
{{#each returns}}
//   - {{type}}: {{description}}
{{/each}}
//
// Errors:
{{#each possible-errors}}
//   - {{error-name}}: {{error-condition}}
{{/each}}
//
// Example:
//   {{example-code}}
{{/if}}

{{#if language == "typescript"}}
/**
 * {{description}}
 *
 * {{detailed-description}}
 *
 {{#each params}}
 * @param {{name}} - {{param-description}}
 {{/each}}
 * @returns {{return-description}}
 * @throws {{error-types}}
 *
 * @example
 * {{example-code}}
 */
{{/if}}
```

## Performance Considerations
- {{#each performance-notes}}
- {{note}}
{{/each}}

## Security Considerations
- {{#each security-notes}}
- {{note}}
{{/each}}
