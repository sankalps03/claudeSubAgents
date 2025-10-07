# Refactor Code

## Purpose
Refactor code using design patterns and best practices while maintaining functionality.

## Usage
```
/refactor-code METHOD-001 --pattern=strategy
/refactor-code UserService --pattern=decorator --preserve-api=true
/refactor-code --scope=module --pattern=factory --dry-run=true
```

## Parameters
- `component-name`: Component to refactor
- `--pattern`: Design pattern to apply (strategy, factory, observer, decorator, adapter)
- `--scope`: Refactoring scope (method, class, module, service)
- `--preserve-api`: Maintain API compatibility (true/false)
- `--dry-run`: Preview changes without applying (true/false)
- `--backup`: Create backup before refactoring (true/false)

## Generates
- Refactored code implementation
- API compatibility analysis
- Refactoring impact assessment
- Migration guide
- Updated tests
- Documentation updates

## Template Location
`.claude/templates/refactor-code.md`

## Agent Type
`code-refactorer`