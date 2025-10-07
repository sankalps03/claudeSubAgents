# Fix Code Issues

## Purpose
Automatically fix code issues based on quality reports and static analysis.

## Usage
```
/fix-issues --from=quality-report.json
/fix-issues --type=security --severity=high
/fix-issues --scope=service --auto-commit=false
```

## Parameters
- `--from`: Source of issues (quality-report.json, sonar-report.xml, lint-output.txt)
- `--type`: Issue type (security, performance, maintainability, style, bugs)
- `--severity`: Issue severity (critical, high, medium, low)
- `--scope`: Fix scope (service, module, file)
- `--auto-commit`: Auto-commit fixes (true/false)
- `--backup`: Create backup before fixing (true/false)

## Generates
- Fixed code files
- Fix summary report
- Before/after comparison
- Regression test suggestions
- Commit messages
- Documentation updates

## Template Location
`.claude/templates/fix-issues.md`

## Agent Type
`issue-fixer`