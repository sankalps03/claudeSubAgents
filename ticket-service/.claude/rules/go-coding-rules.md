# Go Coding Rules - Mandatory Compliance

## Purpose
These rules MUST be followed by all gen agents when generating Go code. These rules prevent hallucination and ensure consistent, idiomatic Go code.

---

## 1. FORMATTING RULES (AUTO-ENFORCED)

### RULE-FMT-001: All generated code MUST be gofmt-compatible
**Enforcement**: Run `gofmt -w` on all generated .go files before returning
**Why**: Go community standard - non-negotiable

```go
// CORRECT:
func Calculate(x, y int) int {
    return x + y
}

// WRONG (will be rejected):
func Calculate(x,y int) int{
return x+y
}
```

### RULE-FMT-002: Import grouping MUST follow standard order
**Enforcement**: Use `goimports -w` on all files

```go
// CORRECT:
import (
    // Standard library (alphabetical)
    "context"
    "fmt"
    "net/http"

    // Third-party (alphabetical)
    "github.com/gin-gonic/gin"
    "go.uber.org/zap"

    // Local project (alphabetical)
    "myproject/internal/config"
    "myproject/pkg/logger"
)

// WRONG:
import (
    "myproject/internal/config"
    "fmt"
    "github.com/gin-gonic/gin"
)
```

### RULE-FMT-003: NEVER use tabs except after line numbers
**Enforcement**: Spaces for indentation in code

---

## 2. NAMING RULES (MANDATORY)

### RULE-NAME-001: Package names MUST be lowercase, single word, no underscores
```go
// CORRECT:
package httputil
package userservice
package configparser

// WRONG:
package HTTPUtil      // No uppercase
package user_service  // No underscores
package UserService   // No CamelCase
```

### RULE-NAME-002: Exported names MUST start with capital letter
```go
// CORRECT:
func NewClient() *Client
type UserRepository interface{}
const MaxRetries = 3

// WRONG:
func newClient() *Client  // Not exported - should be NewClient if public
```

### RULE-NAME-003: Unexported names MUST start with lowercase
```go
// CORRECT:
func parseURL(url string) error
type internalConfig struct{}
const defaultTimeout = 30

// WRONG:
func ParseURL(url string) error  // Should be unexported if internal
```

### RULE-NAME-004: Constants MUST use CamelCase, NEVER SCREAMING_SNAKE_CASE
```go
// CORRECT:
const MaxRetryCount = 3
const defaultTimeout = 30

// WRONG:
const MAX_RETRY_COUNT = 3  // Go doesn't use this style
const max_retry_count = 3  // No underscores
```

### RULE-NAME-005: Interface names for single-method MUST use -er suffix
```go
// CORRECT:
type Reader interface {
    Read([]byte) (int, error)
}

type Writer interface {
    Write([]byte) (int, error)
}

type Formatter interface {
    Format(string) string
}

// WRONG:
type ReadInterface interface {  // Don't use Interface suffix
    Read([]byte) (int, error)
}
```

### RULE-NAME-006: NEVER repeat package name in function names
```go
// CORRECT:
package yaml
func Parse(input string) (*Config, error)

// WRONG:
package yaml
func ParseYAML(input string) (*Config, error)  // Redundant - called as yaml.ParseYAML
```

### RULE-NAME-007: NEVER repeat receiver name in method names
```go
// CORRECT:
func (c *Config) WriteTo(w io.Writer) (int64, error)

// WRONG:
func (c *Config) WriteConfigTo(w io.Writer) (int64, error)  // Redundant
```

### RULE-NAME-008: Function names returning something MUST be noun-like
```go
// CORRECT:
func (c *Config) JobName(key string) (string, bool)
func (u *User) Age() int

// WRONG:
func (c *Config) GetJobName(key string) (string, bool)  // Avoid Get prefix
func (u *User) GetAge() int  // Avoid Get prefix
```

### RULE-NAME-009: Function names doing something MUST be verb-like
```go
// CORRECT:
func (c *Config) WriteDetail(w io.Writer) (int64, error)
func (u *User) UpdateAge(age int)

// WRONG:
func (c *Config) DetailWriter(w io.Writer) (int64, error)  // Not a verb
```

### RULE-NAME-010: Receiver names MUST be short (1-2 letters) and consistent
```go
// CORRECT:
type Config struct{}
func (c *Config) Load() error {}
func (c *Config) Save() error {}  // Same receiver name 'c'

type UserService struct{}
func (us *UserService) Create() error {}
func (us *UserService) Update() error {}  // Same receiver name 'us'

// WRONG:
func (cfg *Config) Load() error {}
func (c *Config) Save() error {}  // Inconsistent receiver names

// WRONG:
func (config *Config) Load() error {}  // Too long
```

### RULE-NAME-011: Variable names SHOULD be short in limited scope
```go
// CORRECT:
for i, v := range items {  // Short names in loop
    process(v)
}

// In longer scope, use descriptive names:
userRepository := NewUserRepository()

// WRONG:
for itemIndex, itemValue := range items {  // Too verbose for loop
    process(itemValue)
}
```

---

## 3. ERROR HANDLING RULES (CRITICAL)

### RULE-ERR-001: NEVER ignore errors
```go
// CORRECT:
data, err := os.ReadFile("config.txt")
if err != nil {
    return fmt.Errorf("reading config: %w", err)
}

// WRONG:
data, _ := os.ReadFile("config.txt")  // NEVER use _ for errors
```

### RULE-ERR-002: ALWAYS use %w verb for error wrapping
```go
// CORRECT:
if err != nil {
    return fmt.Errorf("processing request: %w", err)
}

// WRONG:
if err != nil {
    return fmt.Errorf("processing request: %v", err)  // Use %w not %v
}
```

### RULE-ERR-003: Error MUST be last return value
```go
// CORRECT:
func LoadConfig(path string) (*Config, error)
func ProcessData(input []byte) (Result, int, error)

// WRONG:
func LoadConfig(path string) (error, *Config)  // Error must be last
```

### RULE-ERR-004: Add context to errors, don't repeat what's already known
```go
// CORRECT:
if err := os.Open("settings.txt"); err != nil {
    return fmt.Errorf("launch codes unavailable: %w", err)
}

// WRONG (redundant):
if err := os.Open("settings.txt"); err != nil {
    return fmt.Errorf("could not open settings.txt: %w", err)  // os.Open already says this
}
```

### RULE-ERR-005: Place %w at the END of error format strings
```go
// CORRECT:
fmt.Errorf("couldn't find file: %w", err)
fmt.Errorf("connection refused on port %d: %w", port, err)

// WRONG:
fmt.Errorf("%w: couldn't find file", err)  // %w should be at end
```

### RULE-ERR-006: Use sentinel errors for known error conditions
```go
// CORRECT:
var (
    ErrNotFound = errors.New("not found")
    ErrDuplicate = errors.New("duplicate entry")
)

func Find(id string) (*User, error) {
    if user == nil {
        return nil, ErrNotFound
    }
    return user, nil
}

// Check with errors.Is:
if errors.Is(err, ErrNotFound) {
    // handle
}
```

### RULE-ERR-007: NEVER panic in library code (except for unrecoverable errors)
```go
// CORRECT:
func ParseConfig(data []byte) (Config, error) {
    var cfg Config
    if err := json.Unmarshal(data, &cfg); err != nil {
        return Config{}, fmt.Errorf("parsing config: %w", err)
    }
    return cfg, nil
}

// WRONG:
func ParseConfig(data []byte) Config {
    var cfg Config
    if err := json.Unmarshal(data, &cfg); err != nil {
        panic(err)  // NEVER panic in library code
    }
    return cfg
}

// EXCEPTION - panic is OK for:
func init() {
    if criticalResource == nil {
        panic("critical resource not initialized")  // OK in init
    }
}
```

---

## 4. COMMENT AND DOCUMENTATION RULES

### RULE-DOC-001: ALL exported names MUST have comments
```go
// CORRECT:

// Config holds application configuration.
type Config struct {
    Port int
}

// NewConfig creates a new Config with default values.
func NewConfig() *Config {
    return &Config{Port: 8080}
}

// WRONG:
type Config struct {  // Missing comment
    Port int
}
```

### RULE-DOC-002: Comments MUST be complete sentences starting with the name
```go
// CORRECT:

// Sqrt returns the square root of x.
// It panics if x is negative.
func Sqrt(x float64) float64

// WRONG:

// Returns the square root
func Sqrt(x float64) float64  // Doesn't start with function name

// square root of x
func Sqrt(x float64) float64  // Not a complete sentence
```

### RULE-DOC-003: Package comment MUST be a complete sentence
```go
// CORRECT:

// Package httputil provides HTTP utility functions for common web operations.
package httputil

// WRONG:

// HTTP utilities
package httputil  // Not a complete sentence
```

### RULE-DOC-004: NEVER document context cancellation behavior (it's implied)
```go
// CORRECT:

// FetchUser retrieves user data from the database.
func FetchUser(ctx context.Context, id string) (*User, error)

// WRONG:

// FetchUser retrieves user data from the database.
// It returns ctx.Err() if the context is canceled.  // This is implied, don't state
func FetchUser(ctx context.Context, id string) (*User, error)
```

---

## 5. FUNCTION AND METHOD DESIGN RULES

### RULE-FUNC-001: Keep function signatures simple (max 3-4 parameters)
```go
// CORRECT:
func NewClient(addr string, timeout time.Duration) *Client

// If more params needed, use options struct:
type ClientOptions struct {
    Address string
    Timeout time.Duration
    Retries int
    Logger  *log.Logger
}

func NewClient(opts ClientOptions) *Client

// WRONG:
func NewClient(addr string, timeout time.Duration, retries int,
    logger *log.Logger, debug bool, compression bool) *Client  // Too many params
```

### RULE-FUNC-002: Use pointer receivers when method modifies receiver
```go
// CORRECT:
func (u *User) UpdateAge(age int) {
    u.Age = age  // Modifies receiver - MUST use pointer
}

// Value receiver for read-only:
func (u User) String() string {
    return fmt.Sprintf("%s (%d)", u.Name, u.Age)
}
```

### RULE-FUNC-003: Use pointer receivers for large structs (avoid copying)
```go
// CORRECT:
type LargeStruct struct {
    Data [10000]byte
}

func (l *LargeStruct) Process() {  // Pointer to avoid copy
    // ...
}

// WRONG:
func (l LargeStruct) Process() {  // Copies 10KB on every call
    // ...
}
```

### RULE-FUNC-004: Use pointer receivers if struct contains sync.Mutex
```go
// CORRECT:
type Cache struct {
    mu   sync.Mutex
    data map[string]interface{}
}

func (c *Cache) Set(key string, val interface{}) {  // MUST be pointer
    c.mu.Lock()
    defer c.mu.Unlock()
    c.data[key] = val
}

// WRONG:
func (c Cache) Set(key string, val interface{}) {  // Copies mutex - illegal
    c.mu.Lock()
    defer c.mu.Unlock()
    c.data[key] = val
}
```

### RULE-FUNC-005: Be CONSISTENT with receiver types across all methods
```go
// CORRECT:
type Config struct{}

func (c *Config) Load() error {}
func (c *Config) Save() error {}
func (c *Config) Validate() error {}  // All use pointer receiver

// WRONG:
func (c *Config) Load() error {}
func (c Config) Save() error {}   // Inconsistent - mixing pointer and value
func (c *Config) Validate() error {}
```

---

## 6. CONCURRENCY RULES

### RULE-CONC-001: ALWAYS provide explicit goroutine exit conditions
```go
// CORRECT:
func process(ctx context.Context, data <-chan string) {
    go func() {
        for {
            select {
            case item := <-data:
                handle(item)
            case <-ctx.Done():
                return  // Explicit exit
            }
        }
    }()
}

// WRONG:
func process(data <-chan string) {
    go func() {
        for item := range data {  // No way to stop this goroutine
            handle(item)
        }
    }()  // Goroutine leak
}
```

### RULE-CONC-002: ALWAYS close channels from sender side
```go
// CORRECT:
func producer() <-chan int {
    ch := make(chan int)
    go func() {
        defer close(ch)  // Sender closes
        for i := 0; i < 10; i++ {
            ch <- i
        }
    }()
    return ch
}

// WRONG:
func consumer(ch <-chan int) {
    for v := range ch {
        process(v)
    }
    close(ch)  // Consumer should NOT close
}
```

### RULE-CONC-003: Specify channel direction in function signatures
```go
// CORRECT:
func producer() <-chan int          // Send-only from function perspective
func consumer(data <-chan string)   // Receive-only
func transform(in <-chan int, out chan<- string)  // Explicit directions

// WRONG:
func producer() chan int  // Unspecified direction
```

### RULE-CONC-004: Context MUST be first parameter
```go
// CORRECT:
func FetchUser(ctx context.Context, id string) (*User, error)

// WRONG:
func FetchUser(id string, ctx context.Context) (*User, error)  // ctx should be first
```

### RULE-CONC-005: NEVER call t.Fatal from goroutine in tests
```go
// CORRECT:
func TestConcurrent(t *testing.T) {
    errChan := make(chan error, 1)
    go func() {
        if err := process(); err != nil {
            errChan <- err  // Send error, don't call t.Fatal
        }
    }()

    if err := <-errChan; err != nil {
        t.Errorf("process failed: %v", err)  // Check in main goroutine
    }
}

// WRONG:
func TestConcurrent(t *testing.T) {
    go func() {
        if err := process(); err != nil {
            t.Fatal(err)  // NEVER call t.Fatal from goroutine
        }
    }()
}
```

---

## 7. TESTING RULES

### RULE-TEST-001: Use table-driven tests for multiple test cases
```go
// CORRECT:
func TestParseInt(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    int
        wantErr bool
    }{
        {name: "valid positive", input: "42", want: 42, wantErr: false},
        {name: "valid negative", input: "-10", want: -10, wantErr: false},
        {name: "invalid input", input: "abc", want: 0, wantErr: true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := ParseInt(tt.input)
            if (err != nil) != tt.wantErr {
                t.Errorf("ParseInt() error = %v, wantErr %v", err, tt.wantErr)
                return
            }
            if got != tt.want {
                t.Errorf("ParseInt() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

### RULE-TEST-002: Use t.Helper() in test helper functions
```go
// CORRECT:
func mustLoadData(t *testing.T, filename string) []byte {
    t.Helper()  // Mark as helper
    data, err := os.ReadFile(filename)
    if err != nil {
        t.Fatalf("failed to load %s: %v", filename, err)
    }
    return data
}
```

### RULE-TEST-003: Test functions MUST be named TestXxx
```go
// CORRECT:
func TestUserCreate(t *testing.T) {}
func TestUser_UpdateAge(t *testing.T) {}

// WRONG:
func testUserCreate(t *testing.T) {}  // Must start with Test
func UserCreateTest(t *testing.T) {}  // Wrong format
```

### RULE-TEST-004: Benchmark functions MUST be named BenchmarkXxx
```go
// CORRECT:
func BenchmarkParseInt(b *testing.B) {
    for i := 0; i < b.N; i++ {
        ParseInt("12345")
    }
}
```

### RULE-TEST-005: Use t.Error over t.Fatal except for setup failures
```go
// CORRECT:
func TestProcess(t *testing.T) {
    // Setup failure - OK to use Fatal:
    data := mustLoadData(t, "testdata/input.txt")

    // Test failure - use Error:
    result := Process(data)
    if result != expected {
        t.Errorf("Process() = %v, want %v", result, expected)  // Use Error
    }
}
```

---

## 8. PERFORMANCE RULES

### RULE-PERF-001: Preallocate slices when size is known
```go
// CORRECT:
func processItems(items []string) []Result {
    results := make([]Result, 0, len(items))  // Preallocate capacity
    for _, item := range items {
        results = append(results, process(item))
    }
    return results
}

// WRONG:
func processItems(items []string) []Result {
    var results []Result  // No preallocate - multiple allocations
    for _, item := range items {
        results = append(results, process(item))
    }
    return results
}
```

### RULE-PERF-002: Use strings.Builder for string concatenation in loops
```go
// CORRECT:
func buildMessage(parts []string) string {
    var builder strings.Builder
    for _, part := range parts {
        builder.WriteString(part)
    }
    return builder.String()
}

// WRONG:
func buildMessage(parts []string) string {
    result := ""
    for _, part := range parts {
        result += part  // Creates new string each iteration
    }
    return result
}
```

---

## 9. PACKAGE STRUCTURE RULES

### RULE-PKG-001: Define interfaces in CONSUMER package, not provider
```go
// CORRECT:

// In package 'service':
type UserRepository interface {  // Define where you USE it
    FindByID(id string) (*User, error)
}

type UserService struct {
    repo UserRepository  // Consumer defines interface
}

// In package 'repository':
type SQLUserRepo struct{}

func (r *SQLUserRepo) FindByID(id string) (*User, error) {  // Implements interface
    // ...
}

// WRONG:

// In package 'repository':
type UserRepository interface {  // Don't define in provider package
    FindByID(id string) (*User, error)
}
```

---

## 10. ANTI-PATTERN RULES (NEVER DO THESE)

### RULE-ANTI-001: NEVER use underscores in names (except test files)
```go
// CORRECT:
const MaxRetryCount = 3
func parseUserData() {}

// WRONG:
const max_retry_count = 3
func parse_user_data() {}
```

### RULE-ANTI-002: NEVER use ALL_CAPS for constants
```go
// CORRECT:
const DefaultTimeout = 30

// WRONG:
const DEFAULT_TIMEOUT = 30
```

### RULE-ANTI-003: NEVER use global mutable state
```go
// WRONG:
var registry = make(map[string]*Plugin)

func Register(name string, p *Plugin) {
    registry[name] = p  // Global mutable state
}

// CORRECT:
type Registry struct {
    plugins map[string]*Plugin
}

func NewRegistry() *Registry {
    return &Registry{plugins: make(map[string]*Plugin)}
}

func (r *Registry) Register(name string, p *Plugin) {
    r.plugins[name] = p
}
```

### RULE-ANTI-004: NEVER create assertion helpers in tests
```go
// WRONG:
func assertEqual(t *testing.T, got, want int) {
    if got != want {
        t.Errorf("got %d, want %d", got, want)
    }
}

// CORRECT - inline the assertion:
if got != want {
    t.Errorf("got %d, want %d", got, want)
}
```

### RULE-ANTI-005: NEVER forget defer for cleanup
```go
// CORRECT:
file, err := os.Open("file.txt")
if err != nil {
    return err
}
defer file.Close()  // ALWAYS defer cleanup

// WRONG:
file, err := os.Open("file.txt")
if err != nil {
    return err
}
// ... do work ...
file.Close()  // Might be skipped if error occurs
```

---

## ENFORCEMENT CHECKLIST

Before returning generated code, gen agents MUST verify:

- [ ] Code passes `gofmt` (no changes when running gofmt)
- [ ] Code passes `goimports` (imports properly organized)
- [ ] All exported names have comments
- [ ] No errors are ignored (no `_` for errors)
- [ ] Error wrapping uses `%w` verb
- [ ] Package names are lowercase, no underscores
- [ ] Constants use CamelCase, not SCREAMING_CASE
- [ ] No global mutable state
- [ ] All goroutines have explicit exit conditions
- [ ] Channels closed from sender side
- [ ] Context is first parameter if present
- [ ] No `panic` in library code
- [ ] Test helpers use `t.Helper()`
- [ ] Table-driven tests for multiple cases
- [ ] No underscores in names (except test files)

---

## VALIDATION COMMANDS

Run these commands on generated code before returning:

```bash
# Format code
gofmt -w generated_file.go

# Organize imports
goimports -w generated_file.go

# Run linters
golangci-lint run generated_file.go

# Run tests
go test -v -race ./...

# Check for common issues
go vet ./...
```

If any command fails, FIX THE CODE before returning.

---

**These rules are MANDATORY. Non-compliance is considered a code generation failure.**
