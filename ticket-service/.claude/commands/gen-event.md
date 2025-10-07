# Generate Event Definitions

## Purpose
Generate event definitions with schemas, metadata, and versioning support.

## Usage
```
/gen-event UserCreatedEvent
/gen-event OrderStatusChanged --schema=avro --version=v2
/gen-event PaymentProcessed --broker=nats --retry=true
```

## Parameters
- `event-name`: Event name and identifier
- `--schema`: Schema format (json, avro, protobuf)
- `--version`: Event version (v1, v2, etc.)
- `--broker`: Message broker (nats, kafka, rabbitmq)
- `--retry`: Retry mechanism (true/false)
- `--ordering`: Message ordering (true/false)
- `--persistence`: Event persistence (true/false)

## Generates
- Event schema definition
- Event metadata
- Publisher implementation
- Subscriber template
- Versioning strategy
- Documentation

## Template Location
`.claude/templates/gen-event.md`

## Agent Type
`event-generator`