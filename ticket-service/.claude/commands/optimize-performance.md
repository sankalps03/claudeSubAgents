# Optimize Performance

## Purpose
Analyze and optimize code performance with detailed recommendations.

## Usage
```
/optimize-performance METHOD-001
/optimize-performance --scope=service --target=latency
/optimize-performance --scope=database --focus=queries
```

## Parameters
- `component-name`: Specific component to optimize
- `--scope`: Optimization scope (method, service, database, api)
- `--target`: Performance target (latency, throughput, memory, cpu)
- `--profile`: Enable profiling (true/false)
- `--benchmark`: Generate benchmarks (true/false)
- `--auto-fix`: Apply automatic optimizations (true/false)

## Generates
- Performance analysis report
- Optimization recommendations
- Benchmarking results
- Optimized code versions
- Performance monitoring setup
- Load testing scenarios

## Template Location
`.claude/templates/optimize-performance.md`

## Agent Type
`performance-optimizer`