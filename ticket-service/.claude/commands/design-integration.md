# Design Integration Architecture

## Purpose
Design external service integrations with patterns and error handling.

## Usage
```
/design-integration stripe-api --pattern=adapter
/design-integration auth0 --pattern=facade --retry=exponential
/design-integration webhook-service --pattern=circuit-breaker
```

## Parameters
- `integration-name`: Name of the external service
- `--pattern`: Integration pattern (adapter, facade, gateway, proxy)
- `--retry`: Retry strategy (linear, exponential, circuit-breaker)
- `--auth`: Authentication method (api-key, oauth2, jwt, basic)
- `--protocol`: Communication protocol (http, grpc, websocket, graphql)
- `--fallback`: Fallback strategy (cache, default, queue, fail-fast)

## Generates
- Integration architecture diagrams
- Adapter implementations
- Error handling strategies
- Circuit breaker configurations
- Monitoring and alerting setup
- Testing strategies for integrations

## Template Location
`.claude/templates/design-integration.md`

## Agent Type
`integration-architect`