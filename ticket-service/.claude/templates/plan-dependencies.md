# Task Dependencies & Critical Path: {{feature-name}}

## Dependency Analysis Overview
**Feature**: {{feature-name}}
**Total Tasks**: {{total-tasks}}
**Critical Path Length**: {{critical-path-length}}
**Estimated Duration**: {{total-duration}}
**Parallelization Factor**: {{parallelization-factor}}

## Task Dependency Graph

### Visual Representation
```mermaid
graph TD
    {{#each tasks}}
    {{id}}[{{name}}]
    {{#each dependencies}}
    {{.}} --> {{../id}}
    {{/each}}
    {{/each}}

    classDef critical fill:#ff6b6b,stroke:#c92a2a,stroke-width:3px
    classDef parallel fill:#51cf66,stroke:#2f9e44,stroke-width:2px
    classDef blocked fill:#ffd43b,stroke:#f59f00,stroke-width:2px

    {{#each critical-path-tasks}}
    class {{.}} critical
    {{/each}}
```

### Dependency Matrix
| Task ID | Task Name | Depends On | Blocks | Status | Duration |
|---------|-----------|------------|--------|--------|----------|
{{#each tasks}}
| {{id}} | {{name}} | {{#each dependencies}}{{.}}{{#unless @last}}, {{/unless}}{{/each}} | {{#each blocked-by}}{{.}}{{#unless @last}}, {{/unless}}{{/each}} | {{status}} | {{duration}} |
{{/each}}

## Critical Path Analysis

### Critical Path Tasks
**Path**: {{#each critical-path}}{{task-name}}{{#unless @last}} → {{/unless}}{{/each}}

**Total Duration**: {{critical-path-duration}}
**Bottleneck Tasks**: {{#each bottlenecks}}{{.}}{{#unless @last}}, {{/unless}}{{/each}}

```
{{#each critical-path}}
┌─────────────────────────────────────────┐
│ {{task-id}}: {{task-name}}              │
│ Duration: {{duration}}                   │
│ Resource: {{resource}}                   │
│ Risk Level: {{risk-level}}               │
└─────────────────────────────────────────┘
           ↓
{{/each}}
```

### Critical Path Optimization
{{#each optimization-opportunities}}
#### {{opportunity}}
**Impact**: {{impact}}
**Effort**: {{effort}}
**Priority**: {{priority}}

**Strategy**:
{{#each strategies}}
- {{strategy}}
{{/each}}

**Expected Improvement**: {{improvement}}
{{/each}}

## Dependency Types

### Hard Dependencies
```
{{#each hard-dependencies}}
{{task-a}} --[MUST complete before]--> {{task-b}}
Reason: {{reason}}
Type: {{dependency-type}}
{{/each}}
```

**Hard Dependency Categories**:
1. **Technical Dependencies**: {{#each technical-deps}}{{.}}{{#unless @last}}, {{/unless}}{{/each}}
2. **Data Dependencies**: {{#each data-deps}}{{.}}{{#unless @last}}, {{/unless}}{{/each}}
3. **Resource Dependencies**: {{#each resource-deps}}{{.}}{{#unless @last}}, {{/unless}}{{/each}}
4. **Sequential Logic**: {{#each sequential-deps}}{{.}}{{#unless @last}}, {{/unless}}{{/each}}

### Soft Dependencies
```
{{#each soft-dependencies}}
{{task-a}} --[PREFERABLY before]--> {{task-b}}
Reason: {{reason}}
Impact if violated: {{impact}}
{{/each}}
```

### External Dependencies
```
{{#each external-dependencies}}
Task: {{task-name}}
External Dependency: {{external-entity}}
Type: {{type}}
Owner: {{owner}}
SLA: {{sla}}
Risk: {{risk}}
Mitigation: {{mitigation}}
{{/each}}
```

## Parallel Execution Opportunities

### Parallelizable Task Groups
{{#each parallel-groups}}
#### Group {{group-id}}: {{group-name}}
**Concurrent Tasks**: {{task-count}}
**Duration**: {{max-duration}}
**Resource Requirements**: {{resource-requirements}}

```
Parallel Execution:
┌──────────────┐
│ {{tasks.[0]}} │ ({{durations.[0]}})
├──────────────┤
│ {{tasks.[1]}} │ ({{durations.[1]}})
├──────────────┤
│ {{tasks.[2]}} │ ({{durations.[2]}})
└──────────────┘
```

**Prerequisites**: {{#each prerequisites}}{{.}}{{#unless @last}}, {{/unless}}{{/each}}
**Outputs**: {{#each outputs}}{{.}}{{#unless @last}}, {{/unless}}{{/each}}

{{/each}}

### Task Scheduling

#### Gantt Chart
```
{{#each timeline}}
Week {{week}}: {{#each tasks}}[{{task-id}}]{{#unless @last}} {{/unless}}{{/each}}
{{/each}}
```

#### Optimized Schedule
```go
type TaskSchedule struct {
    TaskID       string
    StartTime    time.Time
    EndTime      time.Time
    Dependencies []string
    AssignedTo   string
    Priority     int
}

var schedule = []TaskSchedule{
    {{#each scheduled-tasks}}
    {
        TaskID:       "{{id}}",
        StartTime:    time.Date({{start-date}}),
        EndTime:      time.Date({{end-date}}),
        Dependencies: []string{ {{#each dependencies}}"{{.}}"{{#unless @last}}, {{/unless}}{{/each}} },
        AssignedTo:   "{{assignee}}",
        Priority:     {{priority}},
    },
    {{/each}}
}
```

## Resource Allocation

### Resource Requirements
{{#each resources}}
#### {{resource-name}}
**Type**: {{type}}
**Availability**: {{availability}}%
**Required For**: {{task-count}} tasks
**Utilization**: {{utilization}}%

**Task Assignment**:
| Time Period | Task | Allocation |
|-------------|------|------------|
{{#each assignments}}
| {{time-period}} | {{task-name}} | {{allocation}}% |
{{/each}}

**Conflicts**: {{#if conflicts}}{{#each conflicts}}{{.}}{{#unless @last}}, {{/unless}}{{/each}}{{else}}None{{/if}}

{{/each}}

### Resource Leveling
**Objective**: Balance resource utilization and minimize conflicts

**Original Utilization**:
```
{{#each original-utilization}}
{{resource}}: {{#each periods}}{{utilization}}% {{/each}}
{{/each}}
```

**Leveled Utilization**:
```
{{#each leveled-utilization}}
{{resource}}: {{#each periods}}{{utilization}}% {{/each}}
{{/each}}
```

**Adjustments Made**:
{{#each adjustments}}
- {{task-name}}: {{original-date}} → {{new-date}} (Reason: {{reason}})
{{/each}}

## Risk Analysis

### Dependency Risks
{{#each dependency-risks}}
#### {{risk-name}}
**Severity**: {{severity}}
**Probability**: {{probability}}
**Impact**: {{impact}}

**Affected Tasks**: {{#each affected-tasks}}{{.}}{{#unless @last}}, {{/unless}}{{/each}}

**Risk Description**: {{description}}

**Mitigation Strategy**:
{{#each mitigations}}
- {{mitigation}}
{{/each}}

**Contingency Plan**:
{{#each contingencies}}
- {{contingency}}
{{/each}}

**Risk Owner**: {{owner}}
**Review Date**: {{review-date}}

{{/each}}

### Blocking Risk Assessment
```go
type BlockingRisk struct {
    TaskID           string
    BlockedTasks     []string
    BlockingDuration time.Duration
    Impact           string
    MitigationPlan   string
}

var blockingRisks = []BlockingRisk{
    {{#each blocking-risks}}
    {
        TaskID:           "{{task-id}}",
        BlockedTasks:     []string{ {{#each blocked-tasks}}"{{.}}"{{#unless @last}}, {{/unless}}{{/each}} },
        BlockingDuration: {{duration}},
        Impact:           "{{impact}}",
        MitigationPlan:   "{{mitigation}}",
    },
    {{/each}}
}
```

## Dependency Management

### Dependency Resolution Strategy
```go
type DependencyResolver struct {
    tasks        map[string]*Task
    dependencies map[string][]string
    resolved     map[string]bool
    inProgress   map[string]bool
}

func (r *DependencyResolver) ResolveDependencies(taskID string) ([]string, error) {
    if r.resolved[taskID] {
        return nil, nil
    }

    if r.inProgress[taskID] {
        return nil, fmt.Errorf("circular dependency detected for task: %s", taskID)
    }

    r.inProgress[taskID] = true

    var executionOrder []string

    // Resolve dependencies first
    for _, depID := range r.dependencies[taskID] {
        depOrder, err := r.ResolveDependencies(depID)
        if err != nil {
            return nil, err
        }
        executionOrder = append(executionOrder, depOrder...)
    }

    // Add current task
    executionOrder = append(executionOrder, taskID)

    r.resolved[taskID] = true
    delete(r.inProgress, taskID)

    return executionOrder, nil
}

func (r *DependencyResolver) GetExecutionOrder() ([]string, error) {
    var order []string
    seen := make(map[string]bool)

    for taskID := range r.tasks {
        if r.resolved[taskID] {
            continue
        }

        taskOrder, err := r.ResolveDependencies(taskID)
        if err != nil {
            return nil, err
        }

        for _, id := range taskOrder {
            if !seen[id] {
                order = append(order, id)
                seen[id] = true
            }
        }
    }

    return order, nil
}
```

### Circular Dependency Detection
```go
type CircularDependencyDetector struct {
    graph map[string][]string
}

func (d *CircularDependencyDetector) DetectCycles() ([][]string, error) {
    visited := make(map[string]bool)
    recStack := make(map[string]bool)
    var cycles [][]string

    var dfs func(node string, path []string) bool
    dfs = func(node string, path []string) bool {
        visited[node] = true
        recStack[node] = true
        path = append(path, node)

        for _, neighbor := range d.graph[node] {
            if !visited[neighbor] {
                if dfs(neighbor, path) {
                    return true
                }
            } else if recStack[neighbor] {
                // Found cycle
                cycleStart := 0
                for i, n := range path {
                    if n == neighbor {
                        cycleStart = i
                        break
                    }
                }
                cycles = append(cycles, path[cycleStart:])
                return true
            }
        }

        recStack[node] = false
        return false
    }

    for node := range d.graph {
        if !visited[node] {
            if dfs(node, []string{}) {
                return cycles, fmt.Errorf("circular dependency detected")
            }
        }
    }

    return cycles, nil
}
```

## Task Execution Workflow

### Execution States
```go
type TaskState string

const (
    TaskStateBlocked    TaskState = "blocked"
    TaskStateReady      TaskState = "ready"
    TaskStateInProgress TaskState = "in_progress"
    TaskStateCompleted  TaskState = "completed"
    TaskStateFailed     TaskState = "failed"
)

type Task struct {
    ID           string
    Name         string
    State        TaskState
    Dependencies []string
    Duration     time.Duration
    StartTime    *time.Time
    EndTime      *time.Time
    AssignedTo   string
    Priority     int
}

func (t *Task) CanStart(completedTasks map[string]bool) bool {
    for _, dep := range t.Dependencies {
        if !completedTasks[dep] {
            return false
        }
    }
    return true
}

func (t *Task) Start() error {
    if t.State != TaskStateReady {
        return fmt.Errorf("task not ready to start: %s", t.State)
    }

    now := time.Now()
    t.StartTime = &now
    t.State = TaskStateInProgress
    return nil
}

func (t *Task) Complete() error {
    if t.State != TaskStateInProgress {
        return fmt.Errorf("task not in progress: %s", t.State)
    }

    now := time.Now()
    t.EndTime = &now
    t.State = TaskStateCompleted
    return nil
}
```

### Dependency Tracker
```go
type DependencyTracker struct {
    tasks         map[string]*Task
    completed     map[string]bool
    readyQueue    []string
    mu            sync.RWMutex
}

func NewDependencyTracker(tasks []*Task) *DependencyTracker {
    tracker := &DependencyTracker{
        tasks:      make(map[string]*Task),
        completed:  make(map[string]bool),
        readyQueue: make([]string, 0),
    }

    for _, task := range tasks {
        tracker.tasks[task.ID] = task
    }

    tracker.updateReadyQueue()
    return tracker
}

func (t *DependencyTracker) MarkCompleted(taskID string) error {
    t.mu.Lock()
    defer t.mu.Unlock()

    task, exists := t.tasks[taskID]
    if !exists {
        return fmt.Errorf("task not found: %s", taskID)
    }

    if err := task.Complete(); err != nil {
        return err
    }

    t.completed[taskID] = true
    t.updateReadyQueue()

    return nil
}

func (t *DependencyTracker) GetReadyTasks() []*Task {
    t.mu.RLock()
    defer t.mu.RUnlock()

    ready := make([]*Task, 0, len(t.readyQueue))
    for _, taskID := range t.readyQueue {
        ready = append(ready, t.tasks[taskID])
    }

    return ready
}

func (t *DependencyTracker) updateReadyQueue() {
    t.readyQueue = make([]string, 0)

    for taskID, task := range t.tasks {
        if t.completed[taskID] || task.State == TaskStateInProgress {
            continue
        }

        if task.CanStart(t.completed) {
            task.State = TaskStateReady
            t.readyQueue = append(t.readyQueue, taskID)
        } else {
            task.State = TaskStateBlocked
        }
    }

    // Sort by priority
    sort.Slice(t.readyQueue, func(i, j int) bool {
        return t.tasks[t.readyQueue[i]].Priority > t.tasks[t.readyQueue[j]].Priority
    })
}
```

## Progress Tracking

### Metrics
```go
type ProgressMetrics struct {
    TotalTasks        int
    CompletedTasks    int
    InProgressTasks   int
    BlockedTasks      int
    PercentComplete   float64
    EstimatedComplete time.Time
    VelocityPerDay    float64
}

func CalculateProgress(tasks []*Task) ProgressMetrics {
    metrics := ProgressMetrics{
        TotalTasks: len(tasks),
    }

    var totalDuration time.Duration
    var completedDuration time.Duration

    for _, task := range tasks {
        totalDuration += task.Duration

        switch task.State {
        case TaskStateCompleted:
            metrics.CompletedTasks++
            completedDuration += task.Duration
        case TaskStateInProgress:
            metrics.InProgressTasks++
        case TaskStateBlocked:
            metrics.BlockedTasks++
        }
    }

    if totalDuration > 0 {
        metrics.PercentComplete = float64(completedDuration) / float64(totalDuration) * 100
    }

    return metrics
}
```

### Burndown Chart Data
```go
type BurndownData struct {
    Date          time.Time
    Remaining     int
    Completed     int
    IdealRemaining int
}

func GenerateBurndown(tasks []*Task, startDate, endDate time.Time) []BurndownData {
    totalTasks := len(tasks)
    totalDays := int(endDate.Sub(startDate).Hours() / 24)

    var burndown []BurndownData

    for day := 0; day <= totalDays; day++ {
        date := startDate.AddDate(0, 0, day)
        completed := countCompletedBy(tasks, date)
        remaining := totalTasks - completed
        idealRemaining := totalTasks - (totalTasks * day / totalDays)

        burndown = append(burndown, BurndownData{
            Date:           date,
            Remaining:      remaining,
            Completed:      completed,
            IdealRemaining: idealRemaining,
        })
    }

    return burndown
}
```

## Communication Plan

### Dependency Change Protocol
1. **Notification**: Alert affected task owners immediately
2. **Impact Assessment**: Evaluate downstream effects
3. **Schedule Adjustment**: Update timelines as needed
4. **Documentation**: Record change and rationale
5. **Approval**: Get stakeholder sign-off if critical path affected

### Status Reporting
```
Daily:
- Completed tasks
- In-progress tasks
- Blocked tasks and blockers
- Risks and issues

Weekly:
- Progress vs. plan
- Critical path status
- Resource utilization
- Upcoming milestones

Monthly:
- Overall progress
- Scope changes
- Timeline adjustments
- Lessons learned
```

## Dependency Optimization Recommendations

{{#each recommendations}}
### {{title}}
**Priority**: {{priority}}
**Impact**: {{impact}}
**Effort**: {{effort}}

**Current State**: {{current-state}}

**Proposed Change**: {{proposed-change}}

**Expected Benefits**:
{{#each benefits}}
- {{benefit}}
{{/each}}

**Implementation Steps**:
{{#each steps}}
{{order}}. {{step}}
{{/each}}

**Risks**:
{{#each risks}}
- {{risk}}
{{/each}}

{{/each}}
