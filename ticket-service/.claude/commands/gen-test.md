# Generate Test Files

## Purpose
Generate comprehensive test files for code components with various test types.

## Usage
```
/gen-test METHOD-001 --type=unit
/gen-test UserService --type=integration --coverage=100
/gen-test PaymentAPI --type=contract --provider=payment-service
```

## Parameters
- `component-name`: Component or method to test
- `--type`: Test type (unit, integration, e2e, contract, load, security)
- `--framework`: Test framework (jest, pytest, ginkgo, junit)
- `--coverage`: Coverage target percentage (80, 90, 100)
- `--mocking`: Mocking strategy (manual, auto, none)
- `--parallel`: Parallel test execution (true/false)

## Generates
- Complete test suite
- Test fixtures and data
- Mock implementations
- Test configuration
- Coverage reports
- CI/CD integration

## Template Location
`.claude/templates/gen-test.md`

## Agent Type
`test-generator`