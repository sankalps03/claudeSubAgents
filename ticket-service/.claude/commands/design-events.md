# Design Event-Driven Architecture

## Purpose
Design event-driven architecture with messaging patterns and event flows.

## Usage
```
/design-events --broker=nats --pattern=event-sourcing
```

## Parameters
- `--broker`: Message broker (nats)
- `--pattern`: Event pattern (pub-sub, req-reply)
- `--ordering`: Message ordering requirement (true/false)
- `--durability`: Message durability (persistent)

## Generates
- Event schemas and definitions
- Topic/queue topology
- Event flow diagrams
- Saga orchestration patterns
- Dead letter queue strategies
- Event versioning strategies

## Template Location
`.claude/templates/design-events.md`

## Agent Type
`event-architect`