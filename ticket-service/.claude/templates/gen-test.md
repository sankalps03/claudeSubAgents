# Test Generation: {{test-name}}

## Test Overview
**Test Target**: {{target}}
**Test Type**: {{type}}
**Test Framework**: {{framework}}
**Coverage Goal**: {{coverage}}%
**Language**: {{language}}

## Test Configuration

{{#if language == "go"}}
### Go Testing Setup
```go
package {{package}}_test

import (
    "context"
    "testing"
    "time"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    "github.com/stretchr/testify/mock"
    "github.com/stretchr/testify/suite"

    "{{module-path}}/{{package-path}}"
    "{{module-path}}/test/mocks"
    "{{module-path}}/test/fixtures"
)
```
{{/if}}

{{#if language == "typescript"}}
### TypeScript Testing Setup
```typescript
import { describe, it, expect, beforeEach, afterEach, jest } from '@jest/globals';
import { {{target}} } from '{{import-path}}';
import { mock{{dependency}} } from '../mocks';
import { create{{fixture}} } from '../fixtures';
```
{{/if}}

{{#if language == "python"}}
### Python Testing Setup
```python
import pytest
import unittest
from unittest.mock import Mock, patch, MagicMock
from {{module}}.{{package}} import {{target}}
from tests.fixtures import {{fixture}}
from tests.mocks import {{mock}}
```
{{/if}}

## Unit Tests

{{#if type == "unit"}}

### Test Suite Structure (Go)
```go
{{#if pattern == "table-driven"}}
func Test{{function-name}}(t *testing.T) {
    tests := []struct {
        name    string
        input   {{input-type}}
        want    {{output-type}}
        wantErr bool
        setup   func(*mocks.{{dependency}})
    }{
        {
            name: "{{test-case-1-name}}",
            input: {{test-case-1-input}},
            want: {{test-case-1-expected}},
            wantErr: false,
            setup: func(m *mocks.{{dependency}}) {
                m.On("{{method}}", mock.Anything, mock.Anything).
                    Return({{mock-return}}, nil)
            },
        },
        {
            name: "{{test-case-2-name}}",
            input: {{test-case-2-input}},
            want: {{zero-value}},
            wantErr: true,
            setup: func(m *mocks.{{dependency}}) {
                m.On("{{method}}", mock.Anything, mock.Anything).
                    Return({{zero-value}}, errors.New("mock error"))
            },
        },
        {{#each additional-test-cases}}
        {
            name: "{{name}}",
            input: {{input}},
            want: {{expected}},
            wantErr: {{expect-error}},
            setup: func(m *mocks.{{dependency}}) {
                {{setup-code}}
            },
        },
        {{/each}}
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Arrange
            mockDep := new(mocks.{{dependency}})
            if tt.setup != nil {
                tt.setup(mockDep)
            }

            svc := {{package}}.New{{service}}(mockDep)
            ctx := context.Background()

            // Act
            got, err := svc.{{function-name}}(ctx, tt.input)

            // Assert
            if tt.wantErr {
                require.Error(t, err)
                assert.Equal(t, tt.want, got)
            } else {
                require.NoError(t, err)
                assert.Equal(t, tt.want, got)
            }

            mockDep.AssertExpectations(t)
        })
    }
}
{{/if}}

{{#if pattern == "suite"}}
type {{test-suite-name}}Suite struct {
    suite.Suite
    ctx     context.Context
    cancel  context.CancelFunc
    {{#each dependencies}}
    {{name}} *mocks.{{type}}
    {{/each}}
    svc     *{{package}}.{{service}}
}

func (s *{{test-suite-name}}Suite) SetupTest() {
    s.ctx, s.cancel = context.WithTimeout(context.Background(), 10*time.Second)

    {{#each dependencies}}
    s.{{name}} = new(mocks.{{type}})
    {{/each}}

    s.svc = {{package}}.New{{service}}({{#each dependencies}}s.{{name}}{{#unless @last}}, {{/unless}}{{/each}})
}

func (s *{{test-suite-name}}Suite) TearDownTest() {
    s.cancel()
    {{#each dependencies}}
    s.{{name}}.AssertExpectations(s.T())
    {{/each}}
}

func (s *{{test-suite-name}}Suite) Test{{function-name}}_Success() {
    // Arrange
    input := {{test-input}}
    expected := {{expected-output}}

    {{#each mock-setups}}
    s.{{dependency}}.On("{{method}}", {{args}}).Return({{returns}})
    {{/each}}

    // Act
    result, err := s.svc.{{function-name}}(s.ctx, input)

    // Assert
    s.NoError(err)
    s.Equal(expected, result)
}

func (s *{{test-suite-name}}Suite) Test{{function-name}}_Error() {
    // Arrange
    input := {{invalid-input}}

    {{#each error-mock-setups}}
    s.{{dependency}}.On("{{method}}", {{args}}).Return({{zero-value}}, errors.New("{{error-message}}"))
    {{/each}}

    // Act
    result, err := s.svc.{{function-name}}(s.ctx, input)

    // Assert
    s.Error(err)
    s.Equal({{zero-value}}, result)
}

func Test{{test-suite-name}}Suite(t *testing.T) {
    suite.Run(t, new({{test-suite-name}}Suite))
}
{{/if}}

{{#if pattern == "subtests"}}
func Test{{function-name}}(t *testing.T) {
    t.Run("success case", func(t *testing.T) {
        // Arrange
        mockDep := new(mocks.{{dependency}})
        mockDep.On("{{method}}", mock.Anything, mock.Anything).
            Return({{success-return}}, nil)

        svc := {{package}}.New{{service}}(mockDep)
        ctx := context.Background()

        // Act
        result, err := svc.{{function-name}}(ctx, {{test-input}})

        // Assert
        require.NoError(t, err)
        assert.Equal(t, {{expected}}, result)
        mockDep.AssertExpectations(t)
    })

    t.Run("validation error", func(t *testing.T) {
        // Arrange
        mockDep := new(mocks.{{dependency}})
        svc := {{package}}.New{{service}}(mockDep)
        ctx := context.Background()

        // Act
        result, err := svc.{{function-name}}(ctx, {{invalid-input}})

        // Assert
        require.Error(t, err)
        assert.Contains(t, err.Error(), "{{validation-error}}")
        assert.Equal(t, {{zero-value}}, result)
    })

    t.Run("dependency error", func(t *testing.T) {
        // Arrange
        mockDep := new(mocks.{{dependency}})
        mockDep.On("{{method}}", mock.Anything, mock.Anything).
            Return({{zero-value}}, errors.New("dependency failed"))

        svc := {{package}}.New{{service}}(mockDep)
        ctx := context.Background()

        // Act
        result, err := svc.{{function-name}}(ctx, {{test-input}})

        // Assert
        require.Error(t, err)
        assert.Contains(t, err.Error(), "dependency failed")
        mockDep.AssertExpectations(t)
    })

    t.Run("context cancellation", func(t *testing.T) {
        // Arrange
        mockDep := new(mocks.{{dependency}})
        svc := {{package}}.New{{service}}(mockDep)
        ctx, cancel := context.WithCancel(context.Background())
        cancel() // Cancel immediately

        // Act
        result, err := svc.{{function-name}}(ctx, {{test-input}})

        // Assert
        require.Error(t, err)
        assert.ErrorIs(t, err, context.Canceled)
    })
}
{{/if}}
```

### Mock Definitions
```go
// Generated mock for {{dependency}} interface
type Mock{{dependency}} struct {
    mock.Mock
}

{{#each mock-methods}}
func (m *Mock{{dependency}}) {{name}}({{params}}) ({{returns}}) {
    args := m.Called({{param-names}})
    {{#each return-assignments}}
    {{assignment}}
    {{/each}}
    return {{return-values}}
}
{{/each}}
```

### Test Fixtures
```go
func create{{fixture-name}}() *{{type}} {
    return &{{type}}{
        {{#each fixture-fields}}
        {{name}}: {{value}},
        {{/each}}
    }
}

func create{{fixture-name}}WithOptions(opts ...func(*{{type}})) *{{type}} {
    fixture := create{{fixture-name}}()
    for _, opt := range opts {
        opt(fixture)
    }
    return fixture
}

func with{{field-name}}(value {{field-type}}) func(*{{type}}) {
    return func(f *{{type}}) {
        f.{{field-name}} = value
    }
}
```

{{/if}}

## Integration Tests

{{#if type == "integration"}}

### Database Integration Tests
```go
func TestIntegration_{{function-name}}(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test")
    }

    // Setup test database
    db := setupTestDB(t)
    defer teardownTestDB(t, db)

    // Run migrations
    runMigrations(t, db)

    // Create repository
    repo := {{package}}.New{{repository}}(db)
    ctx := context.Background()

    t.Run("create and retrieve", func(t *testing.T) {
        // Arrange
        entity := &{{entity}}{
            {{#each entity-fields}}
            {{name}}: {{test-value}},
            {{/each}}
        }

        // Act - Create
        err := repo.Create(ctx, entity)
        require.NoError(t, err)
        assert.NotEmpty(t, entity.ID)

        // Act - Retrieve
        retrieved, err := repo.GetByID(ctx, entity.ID)

        // Assert
        require.NoError(t, err)
        assert.Equal(t, entity.{{field}}, retrieved.{{field}})
    })

    t.Run("update entity", func(t *testing.T) {
        // Arrange
        entity := createTestEntity(t, repo)
        entity.{{field}} = {{updated-value}}

        // Act
        err := repo.Update(ctx, entity)

        // Assert
        require.NoError(t, err)

        // Verify
        updated, err := repo.GetByID(ctx, entity.ID)
        require.NoError(t, err)
        assert.Equal(t, {{updated-value}}, updated.{{field}})
    })

    t.Run("delete entity", func(t *testing.T) {
        // Arrange
        entity := createTestEntity(t, repo)

        // Act
        err := repo.Delete(ctx, entity.ID)

        // Assert
        require.NoError(t, err)

        // Verify deletion
        _, err = repo.GetByID(ctx, entity.ID)
        assert.Error(t, err)
    })

    t.Run("transaction rollback", func(t *testing.T) {
        // Arrange
        tx, err := db.BeginTx(ctx, nil)
        require.NoError(t, err)

        txRepo := {{package}}.New{{repository}}WithTx(tx)
        entity := &{{entity}}{
            {{#each entity-fields}}
            {{name}}: {{test-value}},
            {{/each}}
        }

        // Act
        err = txRepo.Create(ctx, entity)
        require.NoError(t, err)

        // Rollback
        tx.Rollback()

        // Assert - Entity should not exist
        _, err = repo.GetByID(ctx, entity.ID)
        assert.Error(t, err)
    })
}

func setupTestDB(t *testing.T) *sql.DB {
    dsn := os.Getenv("TEST_DATABASE_URL")
    if dsn == "" {
        t.Skip("TEST_DATABASE_URL not set")
    }

    db, err := sql.Open("postgres", dsn)
    require.NoError(t, err)

    err = db.Ping()
    require.NoError(t, err)

    return db
}

func teardownTestDB(t *testing.T, db *sql.DB) {
    // Clean up test data
    _, err := db.Exec("TRUNCATE TABLE {{table}} CASCADE")
    if err != nil {
        t.Logf("Failed to clean up: %v", err)
    }
    db.Close()
}
```

### API Integration Tests
```go
func TestIntegration_API_{{endpoint}}(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test")
    }

    // Setup test server
    server := setupTestServer(t)
    defer server.Close()

    client := &http.Client{Timeout: 10 * time.Second}

    t.Run("POST {{endpoint}} - success", func(t *testing.T) {
        // Arrange
        payload := map[string]interface{}{
            {{#each payload-fields}}
            "{{name}}": {{test-value}},
            {{/each}}
        }
        body, _ := json.Marshal(payload)

        // Act
        resp, err := client.Post(
            server.URL+"{{endpoint}}",
            "application/json",
            bytes.NewBuffer(body),
        )

        // Assert
        require.NoError(t, err)
        assert.Equal(t, http.StatusCreated, resp.StatusCode)

        var result {{response-type}}
        err = json.NewDecoder(resp.Body).Decode(&result)
        require.NoError(t, err)
        assert.NotEmpty(t, result.ID)
    })

    t.Run("GET {{endpoint}} - not found", func(t *testing.T) {
        // Act
        resp, err := client.Get(server.URL + "{{endpoint}}/nonexistent")

        // Assert
        require.NoError(t, err)
        assert.Equal(t, http.StatusNotFound, resp.StatusCode)
    })

    t.Run("PUT {{endpoint}} - validation error", func(t *testing.T) {
        // Arrange
        invalidPayload := map[string]interface{}{
            "{{field}}": {{invalid-value}},
        }
        body, _ := json.Marshal(invalidPayload)

        req, _ := http.NewRequest("PUT", server.URL+"{{endpoint}}/123", bytes.NewBuffer(body))
        req.Header.Set("Content-Type", "application/json")

        // Act
        resp, err := client.Do(req)

        // Assert
        require.NoError(t, err)
        assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
    })
}
```

### Message Queue Integration Tests
```go
func TestIntegration_MessageQueue_{{topic}}(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test")
    }

    // Setup message broker connection
    broker := setupTestBroker(t)
    defer broker.Close()

    ctx := context.Background()

    t.Run("publish and consume message", func(t *testing.T) {
        // Arrange
        message := &{{message-type}}{
            {{#each message-fields}}
            {{name}}: {{test-value}},
            {{/each}}
        }

        received := make(chan *{{message-type}}, 1)

        // Subscribe
        err := broker.Subscribe(ctx, "{{topic}}", func(msg *{{message-type}}) error {
            received <- msg
            return nil
        })
        require.NoError(t, err)

        // Act - Publish
        err = broker.Publish(ctx, "{{topic}}", message)
        require.NoError(t, err)

        // Assert - Receive
        select {
        case msg := <-received:
            assert.Equal(t, message.{{field}}, msg.{{field}})
        case <-time.After(5 * time.Second):
            t.Fatal("Timeout waiting for message")
        }
    })
}
```

{{/if}}

## End-to-End Tests

{{#if type == "e2e"}}

### E2E Test Scenarios
```go
func TestE2E_{{scenario}}(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping E2E test")
    }

    // Setup complete test environment
    env := setupE2EEnvironment(t)
    defer env.Cleanup()

    ctx := context.Background()

    t.Run("complete user flow", func(t *testing.T) {
        // Step 1: Create user
        user := createUser(t, env, &CreateUserRequest{
            {{#each user-fields}}
            {{name}}: {{test-value}},
            {{/each}}
        })
        assert.NotEmpty(t, user.ID)

        // Step 2: Authenticate
        token := authenticate(t, env, user.Email, user.Password)
        assert.NotEmpty(t, token)

        // Step 3: Perform action
        result := performAction(t, env, token, &ActionRequest{
            {{#each action-fields}}
            {{name}}: {{test-value}},
            {{/each}}
        })
        assert.Equal(t, {{expected-status}}, result.Status)

        // Step 4: Verify state
        state := getState(t, env, token, user.ID)
        assert.Equal(t, {{expected-state}}, state)

        // Step 5: Cleanup
        deleteUser(t, env, token, user.ID)
    })

    t.Run("error recovery flow", func(t *testing.T) {
        // Test system recovery from errors
        // ...
    })

    t.Run("concurrent users flow", func(t *testing.T) {
        // Test multiple concurrent users
        numUsers := 10
        var wg sync.WaitGroup
        errors := make(chan error, numUsers)

        for i := 0; i < numUsers; i++ {
            wg.Add(1)
            go func(userID int) {
                defer wg.Done()
                if err := runUserScenario(ctx, env, userID); err != nil {
                    errors <- err
                }
            }(i)
        }

        wg.Wait()
        close(errors)

        for err := range errors {
            t.Errorf("User scenario failed: %v", err)
        }
    })
}

type E2EEnvironment struct {
    Server      *httptest.Server
    DB          *sql.DB
    MessageBroker *broker.Client
    Cache       *redis.Client
}

func setupE2EEnvironment(t *testing.T) *E2EEnvironment {
    // Initialize all required services
    env := &E2EEnvironment{}

    // Setup database
    env.DB = setupTestDB(t)
    runMigrations(t, env.DB)

    // Setup cache
    env.Cache = setupTestCache(t)

    // Setup message broker
    env.MessageBroker = setupTestBroker(t)

    // Setup HTTP server
    env.Server = setupTestServer(t)

    return env
}

func (e *E2EEnvironment) Cleanup() {
    if e.Server != nil {
        e.Server.Close()
    }
    if e.DB != nil {
        e.DB.Close()
    }
    if e.Cache != nil {
        e.Cache.Close()
    }
    if e.MessageBroker != nil {
        e.MessageBroker.Close()
    }
}
```

{{/if}}

## Performance Tests

### Benchmark Tests
```go
func Benchmark{{function-name}}(b *testing.B) {
    // Setup
    {{benchmark-setup}}

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        {{function-call}}
    }
}

func Benchmark{{function-name}}_Parallel(b *testing.B) {
    // Setup
    {{benchmark-setup}}

    b.ResetTimer()
    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            {{function-call}}
        }
    })
}

func Benchmark{{function-name}}_MemoryAlloc(b *testing.B) {
    // Setup
    {{benchmark-setup}}

    b.ReportAllocs()
    b.ResetTimer()

    for i := 0; i < b.N; i++ {
        {{function-call}}
    }
}
```

### Load Tests
```go
func TestLoad_{{endpoint}}(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping load test")
    }

    server := setupTestServer(t)
    defer server.Close()

    // Load test configuration
    totalRequests := 10000
    concurrentUsers := 100

    var (
        successCount atomic.Int64
        errorCount   atomic.Int64
        totalLatency atomic.Int64
    )

    var wg sync.WaitGroup
    requestsPerUser := totalRequests / concurrentUsers

    startTime := time.Now()

    for i := 0; i < concurrentUsers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            client := &http.Client{Timeout: 30 * time.Second}

            for j := 0; j < requestsPerUser; j++ {
                reqStart := time.Now()

                resp, err := client.Get(server.URL + "{{endpoint}}")
                latency := time.Since(reqStart)

                if err != nil || resp.StatusCode != http.StatusOK {
                    errorCount.Add(1)
                } else {
                    successCount.Add(1)
                    totalLatency.Add(int64(latency))
                }

                if resp != nil {
                    resp.Body.Close()
                }
            }
        }()
    }

    wg.Wait()
    duration := time.Since(startTime)

    // Report results
    success := successCount.Load()
    errors := errorCount.Load()
    avgLatency := time.Duration(totalLatency.Load() / success)
    throughput := float64(totalRequests) / duration.Seconds()

    t.Logf("Load Test Results:")
    t.Logf("  Total Requests: %d", totalRequests)
    t.Logf("  Successful: %d", success)
    t.Logf("  Errors: %d", errors)
    t.Logf("  Duration: %v", duration)
    t.Logf("  Throughput: %.2f req/s", throughput)
    t.Logf("  Avg Latency: %v", avgLatency)

    // Assertions
    errorRate := float64(errors) / float64(totalRequests)
    assert.Less(t, errorRate, 0.01, "Error rate should be less than 1%%")
    assert.Less(t, avgLatency, 100*time.Millisecond, "Average latency should be less than 100ms")
}
```

## Test Utilities

### Helper Functions
```go
// Test context helpers
func testContext(t *testing.T) context.Context {
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    t.Cleanup(cancel)
    return ctx
}

// Assertion helpers
func assertNoError(t *testing.T, err error, msgAndArgs ...interface{}) {
    t.Helper()
    require.NoError(t, err, msgAndArgs...)
}

func assertEqual(t *testing.T, expected, actual interface{}, msgAndArgs ...interface{}) {
    t.Helper()
    assert.Equal(t, expected, actual, msgAndArgs...)
}

// Data builders
func build{{entity}}() *{{entity}} {
    return &{{entity}}{
        {{#each entity-fields}}
        {{name}}: {{default-value}},
        {{/each}}
    }
}

func with{{field}}(value {{type}}) func(*{{entity}}) {
    return func(e *{{entity}}) {
        e.{{field}} = value
    }
}
```

### Test Data Generation
```go
var (
    testCounter atomic.Int64
)

func uniqueString(prefix string) string {
    return fmt.Sprintf("%s_%d_%d", prefix, time.Now().UnixNano(), testCounter.Add(1))
}

func randomEmail() string {
    return fmt.Sprintf("test_%d@example.com", testCounter.Add(1))
}

func randomInt(min, max int) int {
    return min + rand.Intn(max-min)
}
```

## Coverage Analysis

### Coverage Requirements
- **Overall Coverage**: {{coverage}}%
- **Critical Paths**: 100%
- **Edge Cases**: 90%
- **Error Handling**: 95%

### Coverage Report Generation
```bash
# Run tests with coverage
go test -v -race -coverprofile=coverage.out ./...

# Generate HTML report
go tool cover -html=coverage.out -o coverage.html

# Check coverage threshold
go tool cover -func=coverage.out | grep total | awk '{print $3}' | sed 's/%//' | awk '{if ($1 < {{coverage}}) exit 1}'
```

## Test Documentation

### Test Plan
- **Scope**: {{test-scope}}
- **Objectives**: {{test-objectives}}
- **Test Levels**: Unit, Integration, E2E
- **Entry Criteria**: Code complete, builds successfully
- **Exit Criteria**: {{coverage}}% coverage, all tests passing

### Test Execution Strategy
1. **Local Development**: Run unit tests on every change
2. **Pre-commit**: Run unit tests and linters
3. **CI Pipeline**: Run all tests including integration and E2E
4. **Pre-deployment**: Run full test suite including load tests

### Test Maintenance
- Update tests when requirements change
- Remove obsolete tests
- Refactor test code for maintainability
- Keep fixtures and mocks up to date
