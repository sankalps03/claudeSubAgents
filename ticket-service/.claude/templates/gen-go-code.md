# Go Code Implementation: {{function-name}}

## Code Overview
**Function/Method**: {{function-name}}
**Type**: {{type}}
**Concurrency Pattern**: {{concurrency}}
**Error Handling**: {{errors}}
**Design Pattern**: {{pattern}}

## Implementation

### Interface Definition (if interface=true)
```go
{{#if interface}}
// {{function-name}}er defines the contract for {{function-name}} operations
type {{function-name}}er interface {
    {{function-name}}(ctx context.Context, {{#each params}}{{name}} {{type}}{{#unless @last}}, {{/unless}}{{/each}}) ({{#each returns}}{{type}}{{#unless @last}}, {{/unless}}{{/each}})
    {{#each additional-methods}}
    {{name}}(ctx context.Context, {{params}}) {{returns}}
    {{/each}}
}
{{/if}}
```

### Main Implementation

{{#if type == "constructor"}}
```go
{{#if pattern == "functional-options"}}
// {{function-name}}Option defines a functional option for configuring {{struct-name}}
type {{function-name}}Option func(*{{struct-name}})

// With{{option-name}} sets the {{option-name}} option
{{#each options}}
func With{{name}}({{param-name}} {{param-type}}) {{function-name}}Option {
    return func(s *{{struct-name}}) {
        s.{{field-name}} = {{param-name}}
    }
}
{{/each}}

// {{function-name}} creates a new {{struct-name}} with the provided options
func {{function-name}}(opts ...{{function-name}}Option) *{{struct-name}} {
    // Default configuration
    s := &{{struct-name}}{
        {{#each default-fields}}
        {{name}}: {{default-value}},
        {{/each}}
    }

    // Apply options
    for _, opt := range opts {
        opt(s)
    }

    // Validation
    if err := s.validate(); err != nil {
        panic(fmt.Sprintf("invalid configuration: %v", err))
    }

    return s
}

func (s *{{struct-name}}) validate() error {
    {{#each validations}}
    if {{condition}} {
        return fmt.Errorf("{{error-message}}")
    }
    {{/each}}
    return nil
}
{{else}}
// {{function-name}} creates a new {{struct-name}} instance
func {{function-name}}({{#each params}}{{name}} {{type}}{{#unless @last}}, {{/unless}}{{/each}}) *{{struct-name}} {
    return &{{struct-name}}{
        {{#each fields}}
        {{name}}: {{value}},
        {{/each}}
    }
}
{{/if}}
```
{{/if}}

{{#if type == "repository"}}
```go
// {{function-name}} implements data access operations for {{entity}}
func (r *{{receiver-name}}) {{function-name}}(ctx context.Context, {{#each params}}{{name}} {{type}}{{#unless @last}}, {{/unless}}{{/each}}) ({{#each returns}}{{type}}{{#unless @last}}, {{/unless}}{{/each}}) {
    // Context deadline check
    if err := ctx.Err(); err != nil {
        return {{zero-values}}, fmt.Errorf("context error: %w", err)
    }

    {{#if operation == "query"}}
    // Prepare query
    query := `{{sql-query}}`

    // Execute query with context
    rows, err := r.db.QueryContext(ctx, query, {{query-args}})
    if err != nil {
        return {{zero-values}}, fmt.Errorf("query failed: %w", err)
    }
    defer rows.Close()

    // Scan results
    var results []{{entity}}
    for rows.Next() {
        var item {{entity}}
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
    tx, err := r.db.BeginTx(ctx, nil)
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
        return {{zero-values}}, fmt.Errorf("commit transaction: %w", err)
    }

    return id, nil
    {{/if}}
}
```
{{/if}}

{{#if type == "service"}}
```go
// {{function-name}} implements business logic for {{operation}}
func (s *{{receiver-name}}) {{function-name}}(ctx context.Context, {{#each params}}{{name}} {{type}}{{#unless @last}}, {{/unless}}{{/each}}) ({{#each returns}}{{type}}{{#unless @last}}, {{/unless}}{{/each}}) {
    // Create span for tracing
    ctx, span := s.tracer.Start(ctx, "{{function-name}}")
    defer span.End()

    // Input validation
    if err := s.validate{{function-name}}Input({{validation-params}}); err != nil {
        return {{zero-values}}, fmt.Errorf("validation failed: %w", err)
    }

    // Business logic implementation
    {{#each business-logic-steps}}
    // {{description}}
    {{code}}
    {{/each}}

    // Log operation
    s.logger.Info("{{function-name}} completed",
        {{#each log-fields}}
        "{{key}}", {{value}},
        {{/each}}
    )

    return {{return-values}}
}

func (s *{{receiver-name}}) validate{{function-name}}Input({{#each params}}{{name}} {{type}}{{#unless @last}}, {{/unless}}{{/each}}) error {
    {{#each validations}}
    if {{condition}} {
        return {{error-type}}{"{{error-message}}"}
    }
    {{/each}}
    return nil
}
```
{{/if}}

{{#if type == "utility"}}
```go
// {{function-name}} {{description}}
func {{function-name}}({{#each params}}{{name}} {{type}}{{#unless @last}}, {{/unless}}{{/each}}) ({{#each returns}}{{type}}{{#unless @last}}, {{/unless}}{{/each}}) {
    {{#if errors == "sentinel"}}
    // Sentinel errors for common cases
    var (
        Err{{function-name}}Invalid = errors.New("invalid {{param-name}}")
        Err{{function-name}}Failed  = errors.New("{{function-name}} operation failed")
    )
    {{/if}}

    // Implementation
    {{implementation-code}}

    return {{return-values}}
}
```
{{/if}}

{{#if type == "middleware"}}
```go
// {{function-name}} is a middleware that {{description}}
func {{function-name}}({{#each deps}}{{name}} {{type}}{{#unless @last}}, {{/unless}}{{/each}}) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Pre-processing
        {{pre-processing}}

        // Call next handler
        c.Next()

        // Post-processing
        {{post-processing}}
    }
}
```
{{/if}}

### Concurrency Implementation

{{#if concurrency == "goroutines"}}
```go
// {{function-name}}Concurrent processes items concurrently using goroutines
func (s *{{receiver-name}}) {{function-name}}Concurrent(ctx context.Context, items []{{item-type}}) error {
    var wg sync.WaitGroup
    errChan := make(chan error, len(items))

    for _, item := range items {
        wg.Add(1)
        go func(item {{item-type}}) {
            defer wg.Done()

            if err := s.{{function-name}}(ctx, item); err != nil {
                errChan <- fmt.Errorf("process item %v: %w", item, err)
            }
        }(item)
    }

    wg.Wait()
    close(errChan)

    // Collect errors
    var errs []error
    for err := range errChan {
        errs = append(errs, err)
    }

    if len(errs) > 0 {
        return fmt.Errorf("{{function-name}} failed: %v", errs)
    }

    return nil
}
```
{{/if}}

{{#if concurrency == "worker-pool"}}
```go
// {{function-name}}WithWorkerPool processes items using a worker pool
func (s *{{receiver-name}}) {{function-name}}WithWorkerPool(ctx context.Context, items []{{item-type}}) error {
    numWorkers := {{workers}}
    jobs := make(chan {{item-type}}, len(items))
    results := make(chan error, len(items))

    // Start workers
    var wg sync.WaitGroup
    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for job := range jobs {
                select {
                case <-ctx.Done():
                    results <- ctx.Err()
                    return
                default:
                    if err := s.{{function-name}}(ctx, job); err != nil {
                        results <- fmt.Errorf("worker error: %w", err)
                    } else {
                        results <- nil
                    }
                }
            }
        }()
    }

    // Send jobs
    for _, item := range items {
        jobs <- item
    }
    close(jobs)

    // Wait for workers
    wg.Wait()
    close(results)

    // Collect errors
    var errs []error
    for err := range results {
        if err != nil {
            errs = append(errs, err)
        }
    }

    if len(errs) > 0 {
        return fmt.Errorf("{{function-name}} errors: %v", errs)
    }

    return nil
}
```
{{/if}}

{{#if concurrency == "pipeline"}}
```go
// {{function-name}}Pipeline implements a pipeline pattern
func (s *{{receiver-name}}) {{function-name}}Pipeline(ctx context.Context, items []{{item-type}}) <-chan {{result-type}} {
    out := make(chan {{result-type}})

    go func() {
        defer close(out)

        // Stage 1: {{stage1-name}}
        stage1 := s.{{stage1-func}}(ctx, items)

        // Stage 2: {{stage2-name}}
        stage2 := s.{{stage2-func}}(ctx, stage1)

        // Stage 3: {{stage3-name}}
        stage3 := s.{{stage3-func}}(ctx, stage2)

        // Send results
        for result := range stage3 {
            select {
            case out <- result:
            case <-ctx.Done():
                return
            }
        }
    }()

    return out
}

func (s *{{receiver-name}}) {{stage-func}}(ctx context.Context, in <-chan {{input-type}}) <-chan {{output-type}} {
    out := make(chan {{output-type}})

    go func() {
        defer close(out)
        for item := range in {
            select {
            case <-ctx.Done():
                return
            default:
                // Process item
                result := s.process{{stage-name}}(item)
                out <- result
            }
        }
    }()

    return out
}
```
{{/if}}

{{#if concurrency == "fan-out-fan-in"}}
```go
// {{function-name}}FanOut fans out work to multiple goroutines
func (s *{{receiver-name}}) {{function-name}}FanOut(ctx context.Context, items []{{item-type}}) ([]{{result-type}}, error) {
    // Fan-out: distribute work
    numWorkers := {{workers}}
    resultChans := make([]<-chan {{result-type}}, numWorkers)

    for i := 0; i < numWorkers; i++ {
        resultChans[i] = s.{{function-name}}Worker(ctx, items, i, numWorkers)
    }

    // Fan-in: merge results
    return s.{{function-name}}FanIn(ctx, resultChans...)
}

func (s *{{receiver-name}}) {{function-name}}Worker(ctx context.Context, items []{{item-type}}, workerID, totalWorkers int) <-chan {{result-type}} {
    out := make(chan {{result-type}})

    go func() {
        defer close(out)

        // Process assigned items
        for i := workerID; i < len(items); i += totalWorkers {
            select {
            case <-ctx.Done():
                return
            default:
                result := s.{{function-name}}(ctx, items[i])
                out <- result
            }
        }
    }()

    return out
}

func (s *{{receiver-name}}) {{function-name}}FanIn(ctx context.Context, channels ...<-chan {{result-type}}) ([]{{result-type}}, error) {
    var wg sync.WaitGroup
    var mu sync.Mutex
    var results []{{result-type}}

    wg.Add(len(channels))

    for _, ch := range channels {
        go func(c <-chan {{result-type}}) {
            defer wg.Done()
            for result := range c {
                select {
                case <-ctx.Done():
                    return
                default:
                    mu.Lock()
                    results = append(results, result)
                    mu.Unlock()
                }
            }
        }(ch)
    }

    wg.Wait()

    if ctx.Err() != nil {
        return nil, ctx.Err()
    }

    return results, nil
}
```
{{/if}}

{{#if concurrency == "semaphore"}}
```go
// {{function-name}}WithSemaphore limits concurrent operations using a semaphore
func (s *{{receiver-name}}) {{function-name}}WithSemaphore(ctx context.Context, items []{{item-type}}, maxConcurrent int) error {
    sem := make(chan struct{}, maxConcurrent)
    var wg sync.WaitGroup
    errChan := make(chan error, len(items))

    for _, item := range items {
        wg.Add(1)

        go func(item {{item-type}}) {
            defer wg.Done()

            // Acquire semaphore
            select {
            case sem <- struct{}{}:
                defer func() { <-sem }()
            case <-ctx.Done():
                errChan <- ctx.Err()
                return
            }

            // Process item
            if err := s.{{function-name}}(ctx, item); err != nil {
                errChan <- fmt.Errorf("process item: %w", err)
            }
        }(item)
    }

    wg.Wait()
    close(errChan)

    // Collect errors
    var errs []error
    for err := range errChan {
        errs = append(errs, err)
    }

    if len(errs) > 0 {
        return fmt.Errorf("{{function-name}} failed: %v", errs)
    }

    return nil
}
```
{{/if}}

{{#if concurrency == "context-cancel"}}
```go
// {{function-name}}WithCancel supports graceful cancellation
func (s *{{receiver-name}}) {{function-name}}WithCancel(ctx context.Context, items []{{item-type}}) error {
    ctx, cancel := context.WithCancel(ctx)
    defer cancel()

    var wg sync.WaitGroup
    errChan := make(chan error, 1)

    for _, item := range items {
        wg.Add(1)

        go func(item {{item-type}}) {
            defer wg.Done()

            select {
            case <-ctx.Done():
                return
            default:
                if err := s.{{function-name}}(ctx, item); err != nil {
                    select {
                    case errChan <- err:
                        cancel() // Cancel other goroutines on first error
                    default:
                    }
                }
            }
        }(item)
    }

    // Wait in separate goroutine
    done := make(chan struct{})
    go func() {
        wg.Wait()
        close(done)
    }()

    // Wait for completion or error
    select {
    case err := <-errChan:
        return fmt.Errorf("{{function-name}} failed: %w", err)
    case <-done:
        return nil
    case <-ctx.Done():
        return ctx.Err()
    }
}
```
{{/if}}

### Error Handling

{{#if errors == "sentinel"}}
```go
// Sentinel errors for {{function-name}}
var (
    Err{{function-name}}NotFound   = errors.New("{{entity}} not found")
    Err{{function-name}}Invalid    = errors.New("invalid {{entity}}")
    Err{{function-name}}Duplicate  = errors.New("{{entity}} already exists")
    Err{{function-name}}Failed     = errors.New("{{function-name}} operation failed")
)

// Usage in function
if {{condition}} {
    return {{zero-values}}, Err{{function-name}}NotFound
}
```
{{/if}}

{{#if errors == "wrapped"}}
```go
// Error wrapping with context
if err != nil {
    return {{zero-values}}, fmt.Errorf("{{function-name}} failed for %s: %w", {{context-info}}, err)
}

// Error unwrapping
if errors.Is(err, sql.ErrNoRows) {
    return {{zero-values}}, fmt.Errorf("{{entity}} not found: %w", err)
}
```
{{/if}}

{{#if errors == "custom-type"}}
```go
// {{function-name}}Error represents errors from {{function-name}}
type {{function-name}}Error struct {
    Op      string        // Operation that failed
    {{#each error-fields}}
    {{name}} {{type}}     // {{description}}
    {{/each}}
    Err     error         // Underlying error
}

func (e *{{function-name}}Error) Error() string {
    if e.Err != nil {
        return fmt.Sprintf("{{function-name}} %s: %v", e.Op, e.Err)
    }
    return fmt.Sprintf("{{function-name}} %s failed", e.Op)
}

func (e *{{function-name}}Error) Unwrap() error {
    return e.Err
}

// Usage
return {{zero-values}}, &{{function-name}}Error{
    Op:  "{{operation}}",
    Err: err,
}
```
{{/if}}

{{#if errors == "panic-recover"}}
```go
// {{function-name}} with panic recovery
func (s *{{receiver-name}}) {{function-name}}(ctx context.Context, {{#each params}}{{name}} {{type}}{{#unless @last}}, {{/unless}}{{/each}}) (result {{result-type}}, err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("panic in {{function-name}}: %v\nstack: %s", r, debug.Stack())
            s.logger.Error("panic recovered", "error", err)
        }
    }()

    // Function implementation
    {{implementation-code}}

    return result, nil
}
```
{{/if}}

## Testing Implementation

### Unit Tests
```go
func Test{{function-name}}_Success(t *testing.T) {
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

func Test{{function-name}}_Error(t *testing.T) {
    tests := []struct {
        name      string
        input     {{input-type}}
        wantErr   error
    }{
        {{#each error-test-cases}}
        {
            name:    "{{name}}",
            input:   {{input}},
            wantErr: {{expected-error}},
        },
        {{/each}}
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            _, err := {{function-name}}(tt.input)
            assert.ErrorIs(t, err, tt.wantErr)
        })
    }
}

{{#if concurrency != "none"}}
func Test{{function-name}}_Concurrency(t *testing.T) {
    // Test concurrent execution
    numGoroutines := 100
    var wg sync.WaitGroup
    errChan := make(chan error, numGoroutines)

    for i := 0; i < numGoroutines; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            if err := {{test-call}}; err != nil {
                errChan <- err
            }
        }(i)
    }

    wg.Wait()
    close(errChan)

    for err := range errChan {
        t.Errorf("concurrent execution error: %v", err)
    }
}

func Test{{function-name}}_ContextCancellation(t *testing.T) {
    ctx, cancel := context.WithCancel(context.Background())

    // Cancel immediately
    cancel()

    _, err := {{test-call-with-ctx}}
    assert.ErrorIs(t, err, context.Canceled)
}
{{/if}}
```

### Table-Driven Tests
```go
func Test{{function-name}}_TableDriven(t *testing.T) {
    tests := []struct {
        name    string
        {{#each test-params}}
        {{name}} {{type}}
        {{/each}}
        want    {{result-type}}
        wantErr bool
    }{
        {{#each test-cases}}
        {
            name:    "{{name}}",
            {{#each params}}
            {{param-name}}: {{param-value}},
            {{/each}}
            want:    {{expected-result}},
            wantErr: {{expect-error}},
        },
        {{/each}}
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := {{function-name}}({{test-args}})

            if tt.wantErr {
                assert.Error(t, err)
                return
            }

            require.NoError(t, err)
            assert.Equal(t, tt.want, got)
        })
    }
}
```

### Benchmark Tests
```go
{{#if benchmark}}
func Benchmark{{function-name}}(b *testing.B) {
    // Setup
    {{benchmark-setup}}

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        {{function-name}}({{benchmark-args}})
    }
}

func Benchmark{{function-name}}_Parallel(b *testing.B) {
    // Setup
    {{benchmark-setup}}

    b.ResetTimer()
    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            {{function-name}}({{benchmark-args}})
        }
    })
}
{{/if}}
```

## Go Best Practices Applied

### Naming Conventions
- **Exported names**: Start with uppercase ({{exported-example}})
- **Unexported names**: Start with lowercase ({{unexported-example}})
- **Interfaces**: Named with -er suffix ({{interface-example}})
- **Getters**: No "Get" prefix (use `User()` not `GetUser()`)
- **Package names**: Short, lowercase, no underscores

### Code Structure
- **Early returns**: Return early to reduce nesting
- **Error handling**: Check errors immediately after function calls
- **Context first**: Context is always the first parameter
- **Defer cleanup**: Use defer for cleanup operations
- **Zero values**: Leverage zero values for initialization

### Concurrency Guidelines
- **Sync primitives**: Use sync.Mutex, sync.RWMutex, sync.WaitGroup appropriately
- **Channel direction**: Specify channel direction in function signatures
- **Goroutine leaks**: Always ensure goroutines can exit
- **Race conditions**: Run tests with `-race` flag
- **Context propagation**: Pass context through call chain

### Performance Considerations
- **Preallocate slices**: Use `make([]T, 0, capacity)` when size is known
- **String concatenation**: Use `strings.Builder` for multiple concatenations
- **Avoid allocations**: Reuse buffers and objects when possible
- **Pointer receivers**: Use pointer receivers for large structs or when mutating
- **Benchmarking**: Profile code to identify bottlenecks

## Documentation

### Function Documentation
```go
// {{function-name}} {{brief-description}}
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
// Example:
//   {{example-usage}}
//
// Errors:
{{#each possible-errors}}
//   - {{error-name}}: {{error-condition}}
{{/each}}
func {{function-name}}({{params}}) {{returns}} {
    // Implementation
}
```

### Package Documentation
```go
// Package {{package-name}} {{package-description}}
//
// {{detailed-package-description}}
//
// Example usage:
//   {{package-example}}
package {{package-name}}
```

## Dependencies and Imports
```go
import (
    // Standard library
    "context"
    "errors"
    "fmt"
    "sync"
    "time"

    // Third-party
    {{#each external-deps}}
    "{{import-path}}"
    {{/each}}

    // Internal
    {{#each internal-deps}}
    "{{module-path}}/{{package-path}}"
    {{/each}}
)
```
