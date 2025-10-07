# Check Code Quality

## Purpose
Analyze code quality metrics and generate comprehensive quality reports.

## Usage
```
/check-quality --scope=service
/check-quality --scope=module --threshold=8.0
/check-quality --scope=file --detailed=true
```

## Parameters
- `--scope`: Analysis scope (service, module, file, function)
- `--threshold`: Quality threshold (1-10 scale)
- `--detailed`: Detailed analysis (true/false)
- `--metrics`: Specific metrics (complexity, maintainability, duplication, coverage)
- `--export`: Export format (json, xml, html, pdf)
- `--compare`: Compare with baseline (true/false)

## Generates
- Quality score report
- Code complexity analysis
- Maintainability index
- Technical debt assessment
- Improvement recommendations
- Trend analysis

## Template Location
`.claude/templates/check-quality.md`

## Agent Type
`quality-analyzer`