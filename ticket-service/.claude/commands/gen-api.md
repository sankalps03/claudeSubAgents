# Generate API Endpoints

## Purpose
Generate complete API endpoints with routing, middleware, and validation.

## Usage
```
/gen-api POST:/users --handler=CreateUser
/gen-api GET:/users/{id} --auth=jwt --cache=redis
/gen-api PUT:/orders/{id}/status --validation=strict
```

## Parameters
- `endpoint`: HTTP endpoint definition (METHOD:/path)
- `--handler`: Handler function name
- `--auth`: Authentication method (jwt, oauth2, api-key, none)
- `--validation`: Validation level (strict, basic, none)
- `--cache`: Caching strategy (redis, in-memory, none)
- `--rate-limit`: Rate limiting (true/false)
- `--middleware`: Additional middleware (cors, logging, metrics)

## Generates
- Complete endpoint implementation
- Routing configuration
- Middleware chain
- Request/response schemas
- OpenAPI documentation
- Integration tests

## Template Location
`.claude/templates/gen-api.md`

## Agent Type
`api-generator`