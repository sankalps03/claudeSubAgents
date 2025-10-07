# Generate Method Implementation

## Purpose
Generate individual methods with complete implementation and error handling.

## Usage
```
/gen-method METHOD-001-ValidateUser
/gen-method calculateTax --type=business-logic --validation=true
/gen-method hashPassword --type=utility --secure=true
```

## Parameters
- `method-name`: Method identifier or description
- `--type`: Method type (business-logic, utility, data-access, integration)
- `--validation`: Input validation (true/false)
- `--async`: Asynchronous method (true/false)
- `--error-handling`: Error handling strategy (return-error, throw-exception, result-type)
- `--logging`: Logging level (none, basic, detailed, debug)
- `--metrics`: Performance metrics (true/false)

## Generates
- Complete method implementation
- Parameter validation
- Error handling
- Logging statements# Generate API Endpoints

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
- Performance monitoring
- Unit tests

## Template Location
`.claude/templates/gen-method.md`

## Agent Type
`method-generator`