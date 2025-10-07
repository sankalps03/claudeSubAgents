# Generate Project Structure

## Purpose
Generate complete project/service folder structure with templates and conventions.

## Usage
```
/gen-structure SERVICE-001 --template=microservice
/gen-structure user-service --template=hexagonal --language=go
/gen-structure api-gateway --template=gateway --framework=fastapi
```

## Parameters
- `service-name`: Name of the service or project
- `--template`: Structure template (microservice, monolith, library, gateway, worker)
- `--language`: Programming language (go, typescript, python, java, rust)
- `--framework`: Framework choice (gin, fastapi, spring-boot, express, actix)
- `--pattern`: Architecture pattern (hexagonal, clean, layered, ddd)
- `--database`: Database integration (postgresql, mongodb, redis)

## Generates
- Complete folder hierarchy
- Configuration files
- Dockerfile and docker-compose
- CI/CD pipeline files
- Documentation templates
- Environment setup

## Template Location
`.claude/templates/gen-structure.md`

## Agent Type
`structure-generator`