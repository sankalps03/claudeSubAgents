# Task Generation Guide

## Overview

This guide explains how the `/plan-tasks` command generates **executable, gen-agent-ready tasks** from use-case driven planning artifacts.

---

## Prerequisites

Tasks are generated **AFTER** the `/plan` command completes. Required artifacts:

### Planning Artifacts
```
specs/001-feature/
├── plan.md                  # Main implementation plan
├── use-cases.md             # Use case specifications
├── phases.md                # Phase breakdown
├── components.md            # Component catalog
└── UC-*/                    # Per-use-case artifacts
    ├── data-model.md
    ├── api-contracts.yaml
    ├── service-design.md
    ├── event-flows.md
    ├── integration-design.md
    └── test-plan.md
```

---

## Task Generation Process

### Step 1: Load Planning Artifacts

```
/plan-tasks command
  ↓
Load use-cases.md → Identify all use cases
  ↓
Load phases.md → Understand phase grouping
  ↓
Load components.md → Get component details
  ↓
For each use case:
  Load UC-*/data-model.md → Extract entities/repos
  Load UC-*/api-contracts.yaml → Extract endpoints
  Load UC-*/service-design.md → Extract services
  Load UC-*/event-flows.md → Extract events
  Load UC-*/test-plan.md → Extract test strategy
```

### Step 2: Generate Tasks Per Use Case

For **each use case** (in priority order within each phase):

```mermaid
graph TD
    A[Use Case] --> B{Analyze Design Artifacts}
    B --> C[Generate Structure Tasks]
    B --> D[Generate Data Model Tasks]
    B --> E[Generate API Tasks]
    B --> F[Generate Event Tasks]
    B --> G[Generate Service Tasks]
    B --> H[Generate Test Tasks]

    C --> I[TDD Ordering]
    D --> I
    E --> I
    F --> I
    G --> I
    H --> I

    I --> J[Apply Dependencies]
    J --> K[Mark Parallel Tasks]
    K --> L[Output Task List]
```

### Step 3: Apply TDD Ordering

Tasks are ordered to follow **Test-Driven Development**:

```
1. Contract Tests (FAIL) - Define API/Event schemas
   ↓
2. Integration Tests (FAIL) - Define E2E flows
   ↓
3. Unit Test Stubs (FAIL) - Define component behavior
   ↓
4. Implementation - Make tests pass
   ↓
5. Refactoring - Improve while keeping tests green
```

**Example for UC-001 (Create Ticket)**:
```
UC001-T001 [P]: Create service structure
UC001-T002 [P]: Define TicketEntity model
UC001-T003 [P]: Create POST /tickets contract test (FAIL)
UC001-T004 [P]: Create TicketCreated event test (FAIL)
UC001-T005: Create integration test for UC-001 (FAIL)
UC001-T006: Implement TicketRepository (pass T002)
UC001-T007: Implement CreateTicketHandler (pass T003, T005)
UC001-T008: Implement TicketCreatedPublisher (pass T004)
UC001-T009: Verify integration test passes
UC001-T010: Code review and refactor
```

### Step 4: Identify Dependencies

Tasks have dependencies based on:
- **Use case dependencies**: UC-002 depends on UC-001
- **Component dependencies**: Service depends on Repository
- **Test dependencies**: Implementation depends on tests
- **Layer dependencies**: Domain → Application → Infrastructure

### Step 5: Mark Parallel Execution

Tasks marked **[P]** can run in parallel if they:
- Have no shared dependencies
- Modify different files
- Are in the same phase
- Don't require sequential execution

---

## Task Types and Templates

### 1. Structure Tasks

**Purpose**: Create project/service structure
**Template**: `structure.md`
**Gen Agent**: `/gen-structure`

**Example**:
```yaml
task:
  id: "UC001-T001"
  type: "structure"
  name: "Create ticket service structure"

implementation:
  gen_agent: "/gen-structure"
  gen_agent_params:
    service-name: "ticket-service"
    template: "microservice"
    language: "go"
    pattern: "hexagonal"
```

### 2. Data Model Tasks

**Purpose**: Create entities and repositories
**Template**: `data-model.md`
**Gen Agent**: `/gen-go-code --type=repository`

**Example**:
```yaml
task:
  id: "UC001-T002"
  type: "data-model"
  name: "Implement TicketRepository"

specification:
  entity: "Ticket"
  repository: "TicketRepository"
  operations:
    - Create
    - FindByID
    - FindByTenantID
```

### 3. API Endpoint Tasks

**Purpose**: Create HTTP/gRPC endpoints
**Template**: `api-endpoint.md`
**Gen Agent**: `/gen-api`

**Example**:
```yaml
task:
  id: "UC001-T007"
  type: "api-endpoint"
  name: "Implement POST /tickets endpoint"

specification:
  endpoint:
    method: "POST"
    path: "/tickets"
    handler: "CreateTicketHandler"
    auth: "tenant"
    validation: "strict"
```

### 4. Event Publisher Tasks

**Purpose**: Create event publishers
**Template**: `event-publisher.md`
**Gen Agent**: `/gen-event`

**Example**:
```yaml
task:
  id: "UC001-T008"
  type: "event-publisher"
  name: "Implement TicketCreated publisher"

specification:
  event_name: "TicketCreated"
  subject: "tenant.{tenantID}.tickets.created"
  schema: "json"
  broker: "nats"
```

### 5. Event Subscriber Tasks

**Purpose**: Create event subscribers
**Template**: `event-subscriber.md`
**Gen Agent**: `/gen-event --consumer`

**Example**:
```yaml
task:
  id: "UC002-T005"
  type: "event-subscriber"
  name: "Handle TicketCreated event"

specification:
  event_name: "TicketCreated"
  handler: "HandleTicketCreated"
  consumer_group: "activity-service"
```

### 6. Service Method Tasks

**Purpose**: Implement business logic methods
**Template**: `method.md`
**Gen Agent**: `/gen-method`

**Example**:
```yaml
task:
  id: "UC001-T009"
  type: "service-method"
  name: "Implement HandleCreateTicket method"

specification:
  method_name: "HandleCreateTicket"
  receiver: "*TicketService"
  parameters:
    - name: "msg"
      type: "*nats.Msg"
```

### 7. Function Tasks

**Purpose**: Implement utility/helper functions
**Template**: `function.md`
**Gen Agent**: `/gen-go-code`

**Example**:
```yaml
task:
  id: "UC001-T010"
  type: "function"
  name: "Implement validateTicketInput"

specification:
  function_name: "validateTicketInput"
  parameters:
    - name: "input"
      type: "TicketInput"
  returns:
    - type: "error"
```

### 8. Contract Test Tasks

**Purpose**: Validate API/Event contracts
**Template**: `test-contract.md`
**Gen Agent**: `/gen-test --type=contract`

**Example**:
```yaml
task:
  id: "UC001-T003"
  type: "test-contract"
  name: "Contract test for POST /tickets"

specification:
  validates: "POST /tickets endpoint schema"
  contract_type: "api"
  initial_state: "FAILING"
```

### 9. Integration Test Tasks

**Purpose**: Test end-to-end use case flows
**Template**: `test-integration.md`
**Gen Agent**: `/gen-test --type=integration`

**Example**:
```yaml
task:
  id: "UC001-T005"
  type: "test-integration"
  name: "Integration test for UC-001"

specification:
  use_case: "UC-001"
  scenario: "User creates a ticket successfully"
  setup:
    - "Start test NATS server"
    - "Initialize in-memory repository"
```

### 10. Unit Test Tasks

**Purpose**: Test individual components
**Template**: `test-unit.md`
**Gen Agent**: `/gen-test --type=unit`

**Example**:
```yaml
task:
  id: "UC001-T011"
  type: "test-unit"
  name: "Unit tests for TicketRepository"

specification:
  component: "TicketRepository"
  coverage_target: 90
  test_cases:
    - "Test Create happy path"
    - "Test Create with duplicate ID"
    - "Test FindByID not found"
```

---

## Task Metadata

Every task includes:

```yaml
task:
  id: "UC001-T001"               # Unique identifier
  use_case: "UC-001"             # Parent use case
  phase: 1                       # Implementation phase
  type: "api-endpoint"           # Task type
  name: "Create POST /tickets"   # Human-readable name
  priority: "high"               # Priority level

metadata:
  parallel: true                 # Can run in parallel [P]
  estimated_minutes: 45          # Time estimate
  gen_agent: "/gen-api"          # Gen agent to execute
  gen_agent_params:              # Parameters for gen agent
    endpoint: "POST:/tickets"
    handler: "CreateTicketHandler"

dependencies:
  - "UC001-T002"                 # Must complete first
  - "UC001-T003"

acceptance_criteria:
  - criterion: "Endpoint responds correctly"
    verification: "Integration test passes"

tracking:
  status: "pending"              # pending/in_progress/completed
  assigned_to: null
  started_at: null
  completed_at: null
  tests_passing: false
  code_reviewed: false
```

---

## Output Structure

After `/plan-tasks` completes:

```
specs/001-feature/
├── tasks.md                      # Main task list (human-readable)
├── tasks/                        # Individual task files (machine-readable)
│   ├── UC001-T001.yaml
│   ├── UC001-T002.yaml
│   ├── UC001-T003.yaml
│   └── ...
├── task-dependency-graph.mmd     # Mermaid dependency diagram
└── task-execution-order.md       # Recommended execution sequence
```

### tasks.md Structure

```markdown
# Implementation Tasks: Feature Name

## Task Overview
[Summary table of all tasks by phase and use case]

## Phase 1: Core Functionality

### Use Case: UC-001 - Create Ticket

#### Task Breakdown for UC-001

| ID | Task Name | Type | Gen Agent | Parallel | Effort | Dependencies |
|----|-----------|------|-----------|----------|--------|--------------|
[Table of tasks]

#### UC001-T001: Create service structure
[Full task details with gen agent command]

#### UC001-T002: Define TicketEntity
[Full task details with gen agent command]

...

## Task Dependency Graph
[Mermaid diagram]

## Execution Order
[Step-by-step execution sequence]

## Progress Tracking
[Current progress metrics]
```

---

## Execution Workflow

### For Developers

1. **Review tasks.md**
   - Understand task breakdown
   - Identify your assigned tasks
   - Check dependencies

2. **Execute tasks in order**
   ```bash
   # Example: Execute UC001-T003
   /gen-test POST_/tickets --type=contract --validates=schema

   # Verify test fails (TDD)
   go test ./tests/contract/

   # Example: Execute UC001-T007
   /gen-api POST:/tickets --handler=CreateTicketHandler

   # Verify tests pass
   go test ./tests/contract/
   go test ./tests/integration/
   ```

3. **Mark progress**
   - Update task status in tracking
   - Link to PR/commit
   - Update test status

### For Automation

Tasks can be executed by automation:

```bash
# Parse tasks.md or tasks/*.yaml
# For each task in execution order:
#   1. Check dependencies complete
#   2. Execute gen agent command
#   3. Run tests
#   4. Mark complete if tests pass
#   5. Move to next task
```

---

## Benefits of This Approach

### 1. **Traceability**
Every task traces back to:
- Use case (business requirement)
- Phase (delivery milestone)
- Design artifact (technical spec)
- Gen agent (execution tool)

### 2. **Automation-Ready**
Each task includes:
- Exact gen agent command
- Full specification
- Clear acceptance criteria
- Automated verification

### 3. **TDD by Default**
Task ordering enforces:
- Tests written first (fail)
- Implementation second (pass)
- Refactoring third (green)

### 4. **Parallel Execution**
Tasks marked [P] enable:
- Faster delivery
- Multiple developers
- Concurrent CI/CD

### 5. **Progress Tracking**
Clear visibility into:
- What's done
- What's in progress
- What's blocked
- What's next

---

## Example: Complete Task Flow

### Use Case: UC-001 (Create Ticket)

**Generated Tasks** (11 tasks total):

```
Phase 1: Core Functionality

UC001-T001 [P]: Create ticket service structure
  Gen Agent: /gen-structure ticket-service --template=microservice
  Effort: 15min
  Status: PENDING → IN_PROGRESS → COMPLETED

UC001-T002 [P]: Define TicketEntity model
  Gen Agent: /gen-go-code TicketEntity --type=model
  Effort: 20min
  Status: PENDING → IN_PROGRESS → COMPLETED

UC001-T003 [P]: Create POST /tickets contract test (FAIL)
  Gen Agent: /gen-test POST_/tickets --type=contract
  Effort: 30min
  Initial State: FAILING ✓
  Status: PENDING → IN_PROGRESS → COMPLETED

UC001-T004 [P]: Create TicketCreated event test (FAIL)
  Gen Agent: /gen-test TicketCreated --type=contract --event
  Effort: 25min
  Initial State: FAILING ✓
  Status: PENDING → IN_PROGRESS → COMPLETED

UC001-T005: Create integration test for UC-001 (FAIL)
  Gen Agent: /gen-test UC-001 --type=integration
  Effort: 45min
  Dependencies: T003, T004
  Initial State: FAILING ✓
  Status: PENDING → IN_PROGRESS → COMPLETED

UC001-T006: Implement TicketRepository
  Gen Agent: /gen-go-code TicketRepository --type=repository
  Effort: 60min
  Dependencies: T002
  Makes Pass: T002 tests
  Status: PENDING → IN_PROGRESS → COMPLETED

UC001-T007: Implement CreateTicketHandler
  Gen Agent: /gen-api POST:/tickets --handler=CreateTicketHandler
  Effort: 90min
  Dependencies: T006
  Makes Pass: T003, T005
  Status: PENDING → IN_PROGRESS → COMPLETED

UC001-T008: Implement TicketCreatedPublisher
  Gen Agent: /gen-event TicketCreated --publisher
  Effort: 45min
  Dependencies: T007
  Makes Pass: T004
  Status: PENDING → IN_PROGRESS → COMPLETED

UC001-T009: Verify integration test passes
  Type: validation
  Effort: 10min
  Dependencies: T008
  Status: PENDING → IN_PROGRESS → COMPLETED

UC001-T010: Unit tests for business logic
  Gen Agent: /gen-test CreateTicketHandler --type=unit
  Effort: 60min
  Dependencies: T007
  Coverage: 90%+
  Status: PENDING → IN_PROGRESS → COMPLETED

UC001-T011: Code review and refactor
  Type: review
  Effort: 30min
  Dependencies: All above
  Status: PENDING → IN_PROGRESS → COMPLETED
```

**Total Effort**: ~7 hours
**Parallel Opportunities**: T001, T002, T003, T004 (save ~1 hour)
**TDD Verified**: ✓ Tests fail before implementation
**Acceptance**: All use case ACs met

---

## Summary

The `/plan-tasks` command transforms **use-case driven plans** into **executable tasks** that are:

✅ **Detailed**: Full specifications for gen agents
✅ **Ordered**: TDD with dependency resolution
✅ **Traceable**: From business need to code
✅ **Parallel**: Optimized for fast delivery
✅ **Testable**: Clear acceptance criteria
✅ **Automated**: Ready for gen agent execution

**Result**: Developers and automation have a clear, ordered path from use case to working, tested feature.
