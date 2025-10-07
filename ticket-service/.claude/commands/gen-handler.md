# Generate Request Handler

## Purpose
Generate complete request handlers for HTTP/NATS/gRPC with error handling and validation.

## Usage
```
/gen-handler HANDLER-001-CreateUser
/gen-handler GetUserById --protocol=http --validation=true
/gen-handler ProcessPayment --protocol=nats --retry=exponential
```

## Parameters
- `handler-name`: Handler identifier or description
- `--protocol`: Protocol type (http, nats, grpc, websocket)
- `--method`: HTTP method (GET, POST, PUT, DELETE) or message type
- `--validation`: Input validation (true/false)
- `--auth`: Authentication required (true/false)
- `--retry`: Retry strategy (none, linear, exponential, circuit-breaker)
- `--middleware`: Middleware chain (cors, rate-limit, logging, metrics)

## Generates
- Complete handler implementation
- Input/output DTOs
- Validation rules
- Error handling
- Middleware integration
- Unit tests

## Template Location
`.claude/templates/gen-handler.md`

## Agent Type
`handler-generator`