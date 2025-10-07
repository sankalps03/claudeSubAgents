# Generate Go Code

## Purpose
Generate idiomatic Go code for methods, functions, and implementations with proper patterns, concurrency, naming conventions, and code structures.

## Usage
```
/gen-go-code createUserRepository --type=repository
/gen-go-code processOrdersConcurrently --concurrency=worker-pool --workers=10
/gen-go-code validateEmail --type=utility --errors=sentinel
/gen-go-code NewCacheService --type=constructor --pattern=functional-options
```

## Parameters
- `function-name`: Function/method identifier or description
- `--type`: Code type (repository, service, utility, constructor, interface, middleware)
- `--concurrency`: Concurrency pattern (none, goroutines, channels, worker-pool, pipeline, fan-out-fan-in, semaphore, context-cancel)
- `--workers`: Number of workers for worker-pool pattern
- `--errors`: Error handling style (sentinel, wrapped, custom-type, panic-recover)
- `--pattern`: Design pattern (functional-options, builder, factory, singleton, dependency-injection)
- `--receiver`: Receiver type and name (e.g., "s *Service", "u User")
- `--interface`: Generate interface definition (true/false)
- `--test`: Generate tests (true/false, default: true)
- `--benchmark`: Generate benchmarks (true/false)

## Generates
- Idiomatic Go code with proper naming conventions
- Complete function/method implementation
- Interface definitions (if specified)
- Error handling with Go best practices
- Concurrency patterns (goroutines, channels, sync primitives)
- Constructor functions with proper initialization
- Unit tests and benchmarks
- Documentation comments

## Template Location
`.claude/templates/gen-go-code.md`

## Agent Type
`go-code-generator`
