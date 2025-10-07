# Generate Use Case Tasks

## Purpose
Generate detailed, executable tasks from use-case driven plan artifacts. Tasks are organized by use case and phase, broken down to the smallest assignable level for generation agents.

## Usage
```
/plan-tasks
/plan-tasks --use-case=UC-001
/plan-tasks --phase=1
/plan-tasks --gen-agent-ready=true
```

## Prerequisites
Must be run AFTER `/plan` command has generated:
- `use-cases.md` - Use case specifications
- `phases.md` - Phase breakdown
- `components.md` - Component catalog
- `UC-*/data-model.md` - Data design per use case
- `UC-*/api-contracts.yaml` - API contracts per use case
- `UC-*/service-design.md` - Service design per use case
- `UC-*/event-flows.md` - Event design per use case
- `UC-*/test-plan.md` - Test strategy per use case

## Parameters
- `--use-case`: Generate tasks for specific use case (e.g., UC-001)
- `--phase`: Generate tasks for specific phase (e.g., 1)
- `--gen-agent-ready`: Include gen-agent assignment hints (default: true)
- `--tdd-order`: Apply TDD ordering (tests before implementation, default: true)
- `--parallel-tags`: Mark parallel execution opportunities with [P] (default: true)

## Task Generation Strategy

### 1. Load Planning Artifacts
- Read `use-cases.md` for all use cases
- Read `phases.md` for phase grouping
- Read `components.md` for component details
- For each use case, read design artifacts from `UC-*/`

### 2. Generate Tasks Per Use Case
For each use case (in priority order):

**Phase-Level Tasks** (per use case):
- Phase setup and initialization
- Phase completion and validation

**Component-Level Tasks**:
- Structure/file creation tasks
- Interface definition tasks
- Implementation tasks
- Test tasks

**Test-First Ordering** (TDD):
1. Contract tests (API, events) - FAIL initially
2. Integration tests (E2E flow) - FAIL initially
3. Unit test stubs - FAIL initially
4. Component implementation - Make tests PASS
5. Refactoring and optimization

### 3. Task Types Generated

| Task Type | Gen Agent | Template | Example |
|-----------|-----------|----------|---------|
| Structure | `/gen-structure` | `structure.md` | Create service folder |
| API Endpoint | `/gen-api` | `api-endpoint.md` | POST /tickets handler |
| Event Publisher | `/gen-event` | `event-publisher.md` | TicketCreated publisher |
| Event Subscriber | `/gen-event` | `event-subscriber.md` | TicketCreated handler |
| Data Model | `/gen-go-code --type=repository` | `data-model.md` | TicketRepository |
| Service Method | `/gen-method` | `method.md` | HandleCreateTicket |
| Function | `/gen-go-code` | `function.md` | validateTicketInput |
| Contract Test | `/gen-test --type=contract` | `test-contract.md` | API schema test |
| Integration Test | `/gen-test --type=integration` | `test-integration.md` | E2E use case test |
| Unit Test | `/gen-test --type=unit` | `test-unit.md` | Service logic test |

### 4. Task Metadata
Each task includes:
- **ID**: Unique identifier (e.g., UC001-T001)
- **Use Case**: Parent use case (e.g., UC-001)
- **Phase**: Implementation phase (e.g., 1)
- **Type**: Task type (structure, api, event, test, etc.)
- **Gen Agent**: Recommended generation agent
- **Dependencies**: Other task IDs required first
- **Parallel**: Can run in parallel with other tasks [P]
- **Estimated Effort**: Time estimate
- **Acceptance Criteria**: How to verify completion
- **Implementation Details**: Full specification for gen agent

## Generates
- `tasks.md` - Complete ordered task list
- Per-task YAML files in `specs/FEATURE/tasks/`
- Task dependency graph
- Execution order with TDD and parallel optimization
- Gen-agent assignments for automated generation

## Template Location
`.specify/templates/tasks-template.md`
`.specify/templates/task-templates/` - Individual task templates

## Agent Type
`task-generator`

## Example Workflow

```bash
# After /plan completes
/plan-tasks

# Output: tasks.md with structure:
# Phase 1: UC-001 (Create Ticket)
#   UC001-T001 [P]: Create ticket service structure
#   UC001-T002 [P]: Define TicketEntity model
#   UC001-T003 [P]: Create POST /tickets contract test (FAIL)
#   UC001-T004 [P]: Create TicketCreated event test (FAIL)
#   UC001-T005: Create integration test for UC-001 (FAIL)
#   UC001-T006: Implement TicketRepository (tests pass)
#   UC001-T007: Implement CreateTicketHandler (tests pass)
#   UC001-T008: Implement TicketCreatedPublisher (tests pass)
#   UC001-T009: Run integration test (PASS)
#   UC001-T010: Code review and refactor
#
# Phase 1: UC-002 (View Ticket)
#   ...
```

## Output Structure
```
specs/001-feature/
├── tasks.md                      # Main task list
├── tasks/
│   ├── UC001-T001.yaml          # Individual task details
│   ├── UC001-T002.yaml
│   └── ...
└── task-dependency-graph.mmd    # Mermaid diagram
```