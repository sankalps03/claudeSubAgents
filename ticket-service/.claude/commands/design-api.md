# Design API Architecture

## Purpose
Design REST/GraphQL/gRPC APIs with comprehensive specifications and contracts.

## Usage
```
/design-api --style=rest --version=v1
/design-api --style=graphql --federation=true
/design-api --style=grpc --streaming=bidirectional
```

## Parameters
- `--style`: API style (rest, graphql, grpc, websocket)
- `--version`: API version (v1, v2, etc.)
- `--auth`: Authentication method (jwt, oauth2, api-key, basic)
- `--federation`: GraphQL federation support (true/false)
- `--streaming`: gRPC streaming type (unary, server, client, bidirectional)
- `--rate-limit`: Rate limiting strategy (token-bucket, sliding-window)
- `--docs`: Documentation format (openapi, asyncapi, graphql-schema)

## Generates
- OpenAPI/GraphQL/Proto specifications
- Endpoint definitions and contracts
- Authentication and authorization schemes
- Error handling patterns
- Request/response schemas
- Rate limiting configuration

## Template Location
`.claude/templates/design-api.md`

## Agent Type
`api-architect`

## Example Output
- Complete API specification
- Contract definitions
- Security policies
- Documentation standards
- Testing strategies