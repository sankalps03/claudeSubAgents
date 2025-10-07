# Design System Architecture

## Purpose
Design complete system architecture with patterns and messaging systems.

## Usage
```
/design-system --pattern=microservices --messaging=nats
/design-system --pattern=monolithic --messaging=kafka
/design-system --pattern=serverless --messaging=sqs
```

## Parameters
- `--pattern`: Architecture pattern (microservices, monolithic, serverless, event-driven)
- `--messaging`: Messaging system (nats, kafka, rabbitmq, sqs, pulsar)
- `--database`: Database type (postgresql, mysql, mongodb, cassandra)
- `--cache`: Caching layer (redis, memcached, hazelcast)
- `--gateway`: API Gateway (kong, istio, envoy, nginx)

## Generates
- System architecture diagrams
- Technology stack decisions
- Communication patterns
- Data flow diagrams
- Deployment architecture
- Infrastructure requirements

## Template Location
`.claude/templates/design-system.md`

## Agent Type
`design-architect`

## Example Output
- High-level system diagram
- Service boundaries and responsibilities
- Technology selection rationale
- Scalability considerations
- Security architecture overview