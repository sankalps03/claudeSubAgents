# Generate Configuration Files

## Purpose
Generate configuration files for all environments with proper structure and validation.

## Usage
```
/gen-config --env=all --format=yaml
/gen-config --env=production --format=json --secrets=vault
/gen-config --env=development --format=toml --validation=strict
```

## Parameters
- `--env`: Environment (all, development, staging, production, test)
- `--format`: Config format (yaml, json, toml, env, properties)
- `--secrets`: Secret management (vault, k8s-secrets, env-vars, files)
- `--validation`: Validation level (strict, basic, none)
- `--template`: Configuration template (microservice, monolith, worker)

## Generates
- Environment-specific config files
- Configuration schema validation
- Secret management setup
- Environment variable templates
- Configuration documentation

## Template Location
`.claude/templates/gen-config.md`

## Agent Type
`config-generator`