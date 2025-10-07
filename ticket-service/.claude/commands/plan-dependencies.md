# Plan Task Dependencies

## Purpose
Map task dependencies and create dependency graphs with critical path analysis.

## Usage
```
/plan-dependencies --visualize
/plan-dependencies --format=mermaid --critical-path=true
/plan-dependencies --export=json --parallel-tasks=true
```

## Parameters
- `--visualize`: Generate visual dependency graph (true/false)
- `--format`: Output format (mermaid, graphviz, json, yaml)
- `--critical-path`: Highlight critical path (true/false)
- `--parallel-tasks`: Identify parallel execution opportunities (true/false)
- `--bottlenecks`: Identify potential bottlenecks (true/false)
- `--resources`: Include resource constraints (true/false)

## Generates
- Dependency graph visualization
- Critical path analysis
- Parallel execution opportunities
- Bottleneck identification
- Resource conflict analysis
- Timeline optimization suggestions

## Template Location
`.claude/templates/plan-dependencies.md`

## Agent Type
`dependency-planner`

## Example Output
- Visual dependency diagrams
- Critical path highlighting
- Parallel task groups
- Resource optimization
- Risk analysis