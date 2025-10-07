# Design Service Architecture

## Purpose
Design individual service architecture with specific patterns and layers.

## Usage
```
/design-service user-service --pattern=hexagonal
/design-service order-service --pattern=clean --database=postgresql
/design-service notification-service --pattern=onion --messaging=nats
```

## Parameters
- `service-name`: Name of the service to design
- `--pattern`: Architecture pattern (hexagonal, clean, onion, layered, cqrs)
- `--database`: Database type (postgresql, mysql, mongodb, redis)
- `--messaging`: Messaging integration (nats, kafka, rabbitmq)
- `--cache`: Caching strategy (redis, in-memory, none)
- `--auth`: Authentication method (jwt, oauth2, basic, none)

## Generates
- Service architecture diagram
- Layer definitions and responsibilities
- Component interfaces
- Dependency injection configuration
- Error handling strategy
- Testing architecture

## Template Location
`.claude/templates/design-service.md`

## Agent Type
`service-architect`

## Example Output
- Detailed service structure
- Interface definitions
- Dependency mapping
- Data flow within service
- Integration points