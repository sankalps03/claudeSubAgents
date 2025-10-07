# Performance Optimization: {{target}}

## Performance Analysis Overview
**Target**: {{target}}
**Scope**: {{scope}}
**Language**: {{language}}
**Current Performance**: {{current-performance}}
**Target Performance**: {{target-performance}}
**Optimization Goal**: {{optimization-goal}}

## Performance Baseline

### Current Metrics
| Metric | Current | Target | Gap | Priority |
|--------|---------|--------|-----|----------|
| Response Time (p50) | {{p50-current}}ms | {{p50-target}}ms | {{p50-gap}}% | {{p50-priority}} |
| Response Time (p95) | {{p95-current}}ms | {{p95-target}}ms | {{p95-gap}}% | {{p95-priority}} |
| Response Time (p99) | {{p99-current}}ms | {{p99-target}}ms | {{p99-gap}}% | {{p99-priority}} |
| Throughput | {{throughput-current}} req/s | {{throughput-target}} req/s | {{throughput-gap}}% | {{throughput-priority}} |
| CPU Usage | {{cpu-current}}% | {{cpu-target}}% | {{cpu-gap}}% | {{cpu-priority}} |
| Memory Usage | {{memory-current}}MB | {{memory-target}}MB | {{memory-gap}}% | {{memory-priority}} |
| Latency | {{latency-current}}ms | {{latency-target}}ms | {{latency-gap}}% | {{latency-priority}} |

### Benchmark Results
```bash
# Current Performance Benchmarks
{{#each benchmarks}}
Benchmark{{name}}    {{iterations}} iterations    {{ns-per-op}} ns/op    {{bytes-per-op}} B/op    {{allocs-per-op}} allocs/op
{{/each}}

# Baseline Established: {{baseline-date}}
```

## Performance Bottlenecks

{{#each bottlenecks}}
### {{bottleneck-name}}
**Impact**: {{impact}}
**Location**: {{location}}
**Type**: {{type}}
**Severity**: {{severity}}

**Current Performance**:
```
Time: {{current-time}}
Memory: {{current-memory}}
CPU: {{current-cpu}}
```

**Profiling Data**:
```
{{profiling-output}}
```

**Root Cause**: {{root-cause}}

**Optimization Strategy**: {{strategy}}

{{/each}}

## Algorithm Optimization

{{#each algorithm-optimizations}}
### {{function-name}}

#### Current Implementation
**Time Complexity**: O({{current-time-complexity}})
**Space Complexity**: O({{current-space-complexity}})

```{{language}}
{{current-implementation}}
```

**Performance**:
```
Input Size: {{input-size}}
Execution Time: {{current-execution-time}}
Memory Usage: {{current-memory-usage}}
```

#### Optimized Implementation
**Time Complexity**: O({{optimized-time-complexity}})
**Space Complexity**: O({{optimized-space-complexity}})

```{{language}}
{{optimized-implementation}}
```

**Performance**:
```
Input Size: {{input-size}}
Execution Time: {{optimized-execution-time}}
Memory Usage: {{optimized-memory-usage}}
Improvement: {{improvement-factor}}x faster, {{memory-reduction}}% less memory
```

#### Benchmark Comparison
```go
func Benchmark{{function-name}}_Current(b *testing.B) {
    {{benchmark-setup}}
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        {{current-call}}
    }
}

func Benchmark{{function-name}}_Optimized(b *testing.B) {
    {{benchmark-setup}}
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        {{optimized-call}}
    }
}

// Results:
// Current:   {{current-benchmark-result}}
// Optimized: {{optimized-benchmark-result}}
// Speedup:   {{speedup}}x
```

{{/each}}

## Memory Optimization

### Memory Profiling Analysis
```
Total Allocated: {{total-allocated}}
In Use: {{in-use}}
System Memory: {{system-memory}}

Top Allocations:
{{#each top-allocations}}
{{percentage}}% - {{function}} ({{size}})
{{/each}}
```

### Memory Optimization Strategies

{{#each memory-optimizations}}
#### {{optimization-name}}
**Location**: {{location}}
**Current Allocation**: {{current-allocation}}
**Optimized Allocation**: {{optimized-allocation}}
**Savings**: {{savings}}

**Problem**:
```{{language}}
{{problematic-code}}
```

**Issue**: {{issue-description}}

**Solution**:
```{{language}}
{{optimized-code}}
```

**Explanation**: {{explanation}}

**Memory Profile Before**:
```
{{memory-before}}
```

**Memory Profile After**:
```
{{memory-after}}
```

{{/each}}

### Object Pooling
```go
// Implement object pooling for frequently allocated objects
var {{object-name}}Pool = sync.Pool{
    New: func() interface{} {
        return &{{object-type}}{
            {{#each pool-fields}}
            {{name}}: {{default-value}},
            {{/each}}
        }
    },
}

func get{{object-name}}() *{{object-type}} {
    return {{object-name}}Pool.Get().(*{{object-type}})
}

func put{{object-name}}(obj *{{object-type}}) {
    // Reset object state
    {{#each reset-statements}}
    {{statement}}
    {{/each}}

    {{object-name}}Pool.Put(obj)
}

// Usage
func {{function-name}}() {
    obj := get{{object-name}}()
    defer put{{object-name}}(obj)

    // Use obj
    {{usage-code}}
}
```

### Slice Preallocation
```go
// Before: Repeated allocations
{{#each slice-optimizations}}
// ❌ Bad - causes multiple allocations
func {{function-name}}_Slow() []{{type}} {
    var result []{{type}}
    for _, item := range {{items}} {
        result = append(result, {{transform}})
    }
    return result
}

// ✓ Good - preallocate capacity
func {{function-name}}_Fast() []{{type}} {
    result := make([]{{type}}, 0, len({{items}}))
    for _, item := range {{items}} {
        result = append(result, {{transform}})
    }
    return result
}

// Benchmark results:
// Slow: {{slow-benchmark}}
// Fast: {{fast-benchmark}}
// Improvement: {{improvement}}x faster, {{alloc-reduction}} fewer allocations
{{/each}}
```

## Concurrency Optimization

### Goroutine Optimization
```go
{{#each goroutine-optimizations}}
// {{optimization-name}}

// Before: Inefficient concurrency
{{before-code}}

// After: Optimized concurrency
{{after-code}}

// Performance Comparison:
// Before: {{before-perf}}
// After:  {{after-perf}}
// Improvement: {{improvement}}

// Resource Usage:
// Goroutines: {{goroutines-before}} → {{goroutines-after}}
// Memory: {{memory-before}} → {{memory-after}}
{{/each}}
```

### Worker Pool Pattern
```go
type WorkerPool struct {
    workers    int
    jobs       chan Job
    results    chan Result
    wg         sync.WaitGroup
}

func NewWorkerPool(workers int, jobQueueSize int) *WorkerPool {
    return &WorkerPool{
        workers: workers,
        jobs:    make(chan Job, jobQueueSize),
        results: make(chan Result, jobQueueSize),
    }
}

func (p *WorkerPool) Start(ctx context.Context) {
    for i := 0; i < p.workers; i++ {
        p.wg.Add(1)
        go p.worker(ctx, i)
    }
}

func (p *WorkerPool) worker(ctx context.Context, id int) {
    defer p.wg.Done()

    for {
        select {
        case <-ctx.Done():
            return
        case job, ok := <-p.jobs:
            if !ok {
                return
            }

            result := job.Process()

            select {
            case p.results <- result:
            case <-ctx.Done():
                return
            }
        }
    }
}

func (p *WorkerPool) Submit(job Job) {
    p.jobs <- job
}

func (p *WorkerPool) Stop() {
    close(p.jobs)
    p.wg.Wait()
    close(p.results)
}

// Performance Comparison:
// Without pool: {{without-pool-perf}}
// With pool:    {{with-pool-perf}}
// Improvement:  {{pool-improvement}}x
```

### Channel Buffer Optimization
```go
{{#each channel-optimizations}}
// {{optimization-name}}

// Before: Unbuffered channel causing blocking
{{before-code}}
// Throughput: {{before-throughput}}

// After: Buffered channel reducing contention
{{after-code}}
// Throughput: {{after-throughput}}
// Improvement: {{improvement}}%

// Optimal buffer size determined by:
// - {{factor-1}}
// - {{factor-2}}
// - {{factor-3}}
{{/each}}
```

## Database Optimization

### Query Optimization
{{#each query-optimizations}}
#### {{query-name}}
**Current Execution Time**: {{current-time}}ms
**Optimized Execution Time**: {{optimized-time}}ms
**Improvement**: {{improvement}}%

**Current Query**:
```sql
{{current-query}}
```

**Execution Plan**:
```
{{current-execution-plan}}
```

**Issues**:
{{#each issues}}
- {{issue}}
{{/each}}

**Optimized Query**:
```sql
{{optimized-query}}
```

**Optimized Execution Plan**:
```
{{optimized-execution-plan}}
```

**Optimizations Applied**:
{{#each optimizations}}
- {{optimization}}
{{/each}}

{{/each}}

### Index Optimization
```sql
{{#each index-optimizations}}
-- {{index-name}}: {{description}}

-- Analysis
EXPLAIN ANALYZE {{query}};
-- Before: {{before-cost}}
-- After:  {{after-cost}}

-- Create optimized index
CREATE INDEX {{#if concurrent}}CONCURRENTLY {{/if}}{{index-name}}
    ON {{table}} {{#if method}}USING {{method}}{{/if}}
    ({{columns}})
    {{#if include}}INCLUDE ({{include}}){{/if}}
    {{#if where}}WHERE {{where}}{{/if}};

-- Impact:
-- Query time: {{query-time-before}}ms → {{query-time-after}}ms
-- Improvement: {{improvement}}%
{{/each}}
```

### Connection Pooling
```go
type DBConfig struct {
    MaxOpenConns    int
    MaxIdleConns    int
    ConnMaxLifetime time.Duration
    ConnMaxIdleTime time.Duration
}

// Optimized configuration based on profiling
var optimizedConfig = DBConfig{
    MaxOpenConns:    {{max-open-conns}},    // Based on {{rationale-open}}
    MaxIdleConns:    {{max-idle-conns}},    // Based on {{rationale-idle}}
    ConnMaxLifetime: {{conn-lifetime}},      // Based on {{rationale-lifetime}}
    ConnMaxIdleTime: {{conn-idle-time}},     // Based on {{rationale-idle-time}}
}

func setupDatabase(dsn string) (*sql.DB, error) {
    db, err := sql.Open("postgres", dsn)
    if err != nil {
        return nil, err
    }

    db.SetMaxOpenConns(optimizedConfig.MaxOpenConns)
    db.SetMaxIdleConns(optimizedConfig.MaxIdleConns)
    db.SetConnMaxLifetime(optimizedConfig.ConnMaxLifetime)
    db.SetConnMaxIdleTime(optimizedConfig.ConnMaxIdleTime)

    return db, nil
}

// Performance Impact:
// Before optimization: {{before-db-perf}}
// After optimization:  {{after-db-perf}}
// Connection wait time: {{wait-time-before}}ms → {{wait-time-after}}ms
```

### Batch Operations
```go
{{#each batch-optimizations}}
// {{operation-name}}

// Before: Individual operations
func {{function-name}}_Slow(items []{{type}}) error {
    for _, item := range items {
        if err := db.Exec("{{single-query}}", item.{{field}}); err != nil {
            return err
        }
    }
    return nil
}
// Time for 1000 items: {{slow-time}}ms

// After: Batch operation
func {{function-name}}_Fast(items []{{type}}) error {
    tx, err := db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    stmt, err := tx.Prepare("{{batch-query}}")
    if err != nil {
        return err
    }
    defer stmt.Close()

    for _, item := range items {
        if _, err := stmt.Exec({{params}}); err != nil {
            return err
        }
    }

    return tx.Commit()
}
// Time for 1000 items: {{fast-time}}ms
// Improvement: {{improvement}}x faster
{{/each}}
```

## Caching Strategy

### Cache Implementation
```go
{{#each cache-implementations}}
// {{cache-name}}: {{description}}

type {{cache-type}} struct {
    cache      *cache.Cache
    ttl        time.Duration
    maxSize    int
    hitRate    atomic.Uint64
    missRate   atomic.Uint64
}

func New{{cache-type}}(ttl time.Duration, maxSize int) *{{cache-type}} {
    return &{{cache-type}}{
        cache:   cache.New(ttl, ttl*2),
        ttl:     ttl,
        maxSize: maxSize,
    }
}

func (c *{{cache-type}}) Get(key string) ({{value-type}}, bool) {
    if val, found := c.cache.Get(key); found {
        c.hitRate.Add(1)
        return val.({{value-type}}), true
    }
    c.missRate.Add(1)
    return {{zero-value}}, false
}

func (c *{{cache-type}}) Set(key string, value {{value-type}}) {
    c.cache.Set(key, value, c.ttl)
}

func (c *{{cache-type}}) GetHitRate() float64 {
    hits := c.hitRate.Load()
    misses := c.missRate.Load()
    total := hits + misses
    if total == 0 {
        return 0
    }
    return float64(hits) / float64(total)
}

// Performance Impact:
// Without cache: {{without-cache-perf}}
// With cache:    {{with-cache-perf}}
// Hit rate:      {{hit-rate}}%
// Speedup:       {{speedup}}x
{{/each}}
```

### Multi-Level Caching
```go
type MultiLevelCache struct {
    l1 *InMemoryCache    // Fast, small, local
    l2 *RedisCache       // Slower, larger, distributed
}

func (c *MultiLevelCache) Get(ctx context.Context, key string) (interface{}, error) {
    // Try L1 cache first
    if val, found := c.l1.Get(key); found {
        return val, nil
    }

    // Try L2 cache
    val, err := c.l2.Get(ctx, key)
    if err == nil {
        // Populate L1 cache
        c.l1.Set(key, val)
        return val, nil
    }

    // Cache miss
    return nil, ErrCacheMiss
}

// Performance:
// L1 hit:  {{l1-hit-time}}µs ({{l1-hit-rate}}% of requests)
// L2 hit:  {{l2-hit-time}}ms ({{l2-hit-rate}}% of requests)
// DB hit:  {{db-hit-time}}ms ({{db-hit-rate}}% of requests)
// Average: {{avg-time}}ms
```

## Network Optimization

### HTTP Client Optimization
```go
{{#each http-optimizations}}
// {{optimization-name}}

// Before: Default HTTP client
{{before-code}}

// After: Optimized HTTP client
var optimizedHTTPClient = &http.Client{
    Timeout: {{timeout}},
    Transport: &http.Transport{
        MaxIdleConns:        {{max-idle-conns}},
        MaxIdleConnsPerHost: {{max-idle-per-host}},
        MaxConnsPerHost:     {{max-conns-per-host}},
        IdleConnTimeout:     {{idle-timeout}},
        DisableCompression:  {{disable-compression}},
        ForceAttemptHTTP2:   {{force-http2}},
        DialContext: (&net.Dialer{
            Timeout:   {{dial-timeout}},
            KeepAlive: {{keepalive}},
        }).DialContext,
    },
}

// Performance Impact:
// Before: {{before-perf}}
// After:  {{after-perf}}
// Improvement: {{improvement}}%
{{/each}}
```

### Request Batching
```go
type RequestBatcher struct {
    batchSize     int
    flushInterval time.Duration
    queue         chan Request
    processor     func([]Request) error
}

func NewRequestBatcher(batchSize int, flushInterval time.Duration, processor func([]Request) error) *RequestBatcher {
    b := &RequestBatcher{
        batchSize:     batchSize,
        flushInterval: flushInterval,
        queue:         make(chan Request, batchSize*2),
        processor:     processor,
    }
    go b.run()
    return b
}

func (b *RequestBatcher) run() {
    ticker := time.NewTicker(b.flushInterval)
    defer ticker.Stop()

    batch := make([]Request, 0, b.batchSize)

    for {
        select {
        case req := <-b.queue:
            batch = append(batch, req)
            if len(batch) >= b.batchSize {
                b.flush(batch)
                batch = make([]Request, 0, b.batchSize)
            }
        case <-ticker.C:
            if len(batch) > 0 {
                b.flush(batch)
                batch = make([]Request, 0, b.batchSize)
            }
        }
    }
}

// Performance:
// Individual requests: {{individual-perf}}
// Batched requests:    {{batched-perf}}
// Improvement:         {{improvement}}x
```

## I/O Optimization

### Buffered I/O
```go
{{#each io-optimizations}}
// {{optimization-name}}

// Before: Unbuffered I/O
{{before-code}}
// Time: {{before-time}}ms

// After: Buffered I/O
{{after-code}}
// Time: {{after-time}}ms
// Improvement: {{improvement}}x faster

// Buffer size optimization:
// Tested sizes: {{tested-sizes}}
// Optimal size: {{optimal-size}} ({{rationale}})
{{/each}}
```

### Async I/O
```go
type AsyncWriter struct {
    writer  io.Writer
    queue   chan []byte
    done    chan struct{}
    wg      sync.WaitGroup
}

func NewAsyncWriter(w io.Writer, queueSize int) *AsyncWriter {
    aw := &AsyncWriter{
        writer: w,
        queue:  make(chan []byte, queueSize),
        done:   make(chan struct{}),
    }
    aw.wg.Add(1)
    go aw.run()
    return aw
}

func (aw *AsyncWriter) Write(p []byte) (n int, err error) {
    data := make([]byte, len(p))
    copy(data, p)
    aw.queue <- data
    return len(p), nil
}

func (aw *AsyncWriter) run() {
    defer aw.wg.Done()
    for {
        select {
        case data := <-aw.queue:
            aw.writer.Write(data)
        case <-aw.done:
            return
        }
    }
}

// Performance:
// Sync writes:  {{sync-perf}}
// Async writes: {{async-perf}}
// Improvement:  {{improvement}}x
```

## String Optimization

### String Builder
```go
{{#each string-optimizations}}
// {{optimization-name}}

// Before: String concatenation
{{before-code}}
// Allocations: {{before-allocs}}
// Time: {{before-time}}µs

// After: strings.Builder
{{after-code}}
// Allocations: {{after-allocs}}
// Time: {{after-time}}µs
// Improvement: {{improvement}}x faster, {{alloc-reduction}}% fewer allocations
{{/each}}
```

## Profiling Results

### CPU Profile
```
Total samples: {{total-samples}}
Duration: {{duration}}

Top functions by CPU time:
{{#each cpu-top-functions}}
{{percentage}}% {{function}} ({{samples}} samples)
{{/each}}

Hotspots:
{{#each cpu-hotspots}}
{{location}}: {{percentage}}% of total time
{{code-snippet}}
{{/each}}
```

### Memory Profile
```
Total allocated: {{total-allocated}}
In use: {{in-use}}

Top allocations:
{{#each memory-top-allocations}}
{{size}} ({{percentage}}%) {{function}}
{{/each}}

Memory hotspots:
{{#each memory-hotspots}}
{{location}}: {{allocation-size}}
{{code-snippet}}
{{/each}}
```

### Goroutine Profile
```
Total goroutines: {{total-goroutines}}

Goroutine states:
{{#each goroutine-states}}
{{state}}: {{count}}
{{/each}}

Long-running goroutines:
{{#each long-running}}
{{duration}} - {{function}}
{{stack-trace}}
{{/each}}
```

## Optimization Results

### Performance Improvements
| Metric | Before | After | Improvement |
|--------|--------|-------|-------------|
| Response Time (p50) | {{p50-before}}ms | {{p50-after}}ms | {{p50-improvement}}% |
| Response Time (p95) | {{p95-before}}ms | {{p95-after}}ms | {{p95-improvement}}% |
| Response Time (p99) | {{p99-before}}ms | {{p99-after}}ms | {{p99-improvement}}% |
| Throughput | {{throughput-before}} req/s | {{throughput-after}} req/s | {{throughput-improvement}}% |
| CPU Usage | {{cpu-before}}% | {{cpu-after}}% | {{cpu-improvement}}% |
| Memory Usage | {{memory-before}}MB | {{memory-after}}MB | {{memory-improvement}}% |
| Error Rate | {{error-rate-before}}% | {{error-rate-after}}% | {{error-rate-improvement}}% |

### Cost Savings
```
Infrastructure Cost Reduction:
- CPU: {{cpu-cost-reduction}}
- Memory: {{memory-cost-reduction}}
- Network: {{network-cost-reduction}}
- Storage: {{storage-cost-reduction}}

Total Monthly Savings: {{total-savings}}
Annual Savings: {{annual-savings}}
```

## Monitoring & Validation

### Performance Monitoring
```go
type PerformanceMonitor struct {
    metrics *PerformanceMetrics
}

func (m *PerformanceMonitor) RecordRequest(duration time.Duration, size int) {
    m.metrics.RequestDuration.Observe(duration.Seconds())
    m.metrics.RequestSize.Observe(float64(size))
    m.metrics.RequestCount.Inc()
}

// Alerts
// - Response time p95 > {{p95-threshold}}ms
// - Throughput < {{throughput-threshold}} req/s
// - Error rate > {{error-threshold}}%
// - Memory usage > {{memory-threshold}}%
```

### Load Testing
```bash
# Before optimization
{{load-test-command-before}}
# Results: {{load-test-results-before}}

# After optimization
{{load-test-command-after}}
# Results: {{load-test-results-after}}

# Improvement: {{load-test-improvement}}
```

## Recommendations

### Implemented Optimizations
{{#each implemented-optimizations}}
- [x] {{optimization}}
  - Impact: {{impact}}
  - Effort: {{effort}}
  - Result: {{result}}
{{/each}}

### Planned Optimizations
{{#each planned-optimizations}}
- [ ] {{optimization}}
  - Expected Impact: {{expected-impact}}
  - Estimated Effort: {{estimated-effort}}
  - Priority: {{priority}}
{{/each}}
