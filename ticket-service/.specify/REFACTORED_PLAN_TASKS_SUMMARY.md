# Refactored /plan-tasks Summary

## What Was Changed

The `/plan-tasks` command has been **completely refactored** to support **use-case driven, gen-agent-ready task generation** with comprehensive implementation details.

---

## Key Improvements

### 1. **Use Case Driven Structure**

**Before**:
```
/plan-tasks → Hierarchical WBS (Epics → Features → Stories → Tasks)
```

**After**:
```
/plan-tasks → Use Case → Phase → Components → Tasks
             ↓
    References all /plan outputs:
    - use-cases.md
    - phases.md
    - components.md
    - UC-*/design artifacts
```

### 2. **Gen Agent Integration**

**Before**: Generic task descriptions
**After**: Each task includes:
- Exact gen agent command
- Full parameter specification
- Design artifact reference
- Acceptance criteria
- Validation method

**Example**:
```yaml
task:
  id: "UC001-T007"
  type: "api-endpoint"
  gen_agent: "/gen-api"
  gen_agent_params:
    endpoint: "POST:/tickets"
    handler: "CreateTicketHandler"
    auth: "tenant"
    validation: "strict"
```

### 3. **TDD Ordering Built-In**

Tasks automatically ordered:
1. Contract tests (FAIL)
2. Integration tests (FAIL)
3. Unit test stubs (FAIL)
4. Implementation (PASS)
5. Refactoring

### 4. **Comprehensive Task Templates**

Created **12 task templates** with full implementation details:

| Template | Purpose | Lines | Size |
|----------|---------|-------|------|
| `api-endpoint.md` | HTTP/gRPC endpoints | 567 | 19KB |
| `event-publisher.md` | NATS event publishers | 560 | 16KB |
| `event-subscriber.md` | NATS event consumers | 697 | 21KB |
| `function.md` | Functions and methods | 564 | 15KB |
| `test-contract.md` | Contract tests | 706 | 20KB |
| `test-integration.md` | Integration tests | 667 | 17KB |
| `test-unit.md` | Unit tests | 607 | 16KB |
| `structure.md` | Project scaffolding | 754 | 18KB |
| `data-model.md` | Entities and repositories | 749 | 20KB |
| `task.md` | Enhanced task template | Updated | - |
| `method.md` | Enhanced method template | Updated | - |
| `code-block.md` | Enhanced code block template | Updated | - |

**Total**: ~178KB of detailed specifications

---

## New Task Templates Features

### Every Template Includes:

✅ **Task Metadata**
- ID, use case, phase, type
- Parallel execution flag
- Effort estimation
- Dependencies

✅ **Complete Specification**
- Purpose and description
- Input/output definitions
- Business rules
- Constraints

✅ **Implementation Details**
- Gen agent command with parameters
- Step-by-step code generation
- Code templates
- Design patterns to apply

✅ **Test Requirements**
- Contract tests
- Integration tests
- Unit tests
- Test data and fixtures

✅ **Dependencies**
- Required imports
- Component dependencies
- External dependencies

✅ **Acceptance Criteria**
- Verification methods
- Success metrics
- Quality gates

✅ **Constitution Compliance**
- Rule checks
- Compliance status
- Justifications if needed

✅ **Tracking Fields**
- Status
- Assigned to
- Timestamps
- Test coverage
- Code review status

---

## Template Details

### 1. API Endpoint Template (`api-endpoint.md`)

**Sections**:
- HTTP method, path, handler name
- Authentication and authorization
- Request/response schemas
- Path/query parameters
- Middleware configuration
- Error handling mappings
- OpenAPI spec generation
- Contract and integration tests

**Gen Agent**: `/gen-api`

**Example Task**:
```yaml
UC001-T007: Implement POST /tickets
  Gen Agent: /gen-api POST:/tickets --handler=CreateTicketHandler
  Auth: tenant
  Validation: strict
  Cache: redis
  Contract Test: tests/contract/create_ticket_test.go (FAIL initially)
  Integration Test: tests/integration/create_ticket_test.go (FAIL initially)
```

### 2. Event Publisher Template (`event-publisher.md`)

**Sections**:
- Event name and schema
- NATS subject pattern
- JetStream configuration
- Publishing flow with retry
- Idempotency handling
- Batch publishing support
- Dead letter queue
- Contract tests for event schema

**Gen Agent**: `/gen-event`

**Example Task**:
```yaml
UC001-T008: Implement TicketCreated publisher
  Gen Agent: /gen-event TicketCreated --schema=json --broker=nats
  Subject: tenant.{tenantID}.tickets.created
  Contract Test: tests/contract/ticket_created_event_test.go (FAIL initially)
```

### 3. Event Subscriber Template (`event-subscriber.md`)

**Sections**:
- Consumer configuration (pull/push)
- Handler implementation
- Idempotency and deduplication
- Circuit breaker
- Retry logic
- Worker pool for concurrency
- DLQ handling

**Gen Agent**: `/gen-event --consumer`

**Example Task**:
```yaml
UC002-T005: Handle TicketCreated event
  Gen Agent: /gen-event TicketCreated --consumer --handler=HandleTicketCreated
  Consumer Group: activity-service
  Concurrency: 10 workers
```

### 4. Data Model Template (`data-model.md`)

**Sections**:
- Entity definition with fields
- Repository interface
- CRUD operations
- Migration scripts (up/down)
- Validation rules
- Soft delete and audit
- Relationships and constraints
- Repository tests

**Gen Agent**: `/gen-go-code --type=repository`

**Example Task**:
```yaml
UC001-T006: Implement TicketRepository
  Gen Agent: /gen-go-code TicketRepository --type=repository --database=in-memory
  Entity: Ticket
  Operations: Create, FindByID, FindByTenantID, Update, Delete
```

### 5. Contract Test Template (`test-contract.md`)

**Sections**:
- API contract validation
- Event schema validation
- JSON Schema definitions
- Breaking change detection
- Backward compatibility
- Contract versioning

**Gen Agent**: `/gen-test --type=contract`

**Example Task**:
```yaml
UC001-T003: Contract test for POST /tickets
  Gen Agent: /gen-test POST_/tickets --type=contract --validates=schema
  Validates: Request/response schema
  Initial State: FAILING (TDD)
```

### 6. Integration Test Template (`test-integration.md`)

**Sections**:
- E2E test scenarios
- Testcontainers setup (NATS, PostgreSQL, Redis)
- Test data fixtures
- Component integration
- Performance assertions
- Cleanup and isolation

**Gen Agent**: `/gen-test --type=integration`

**Example Task**:
```yaml
UC001-T005: Integration test for UC-001
  Gen Agent: /gen-test UC-001 --type=integration
  Scenario: User creates ticket successfully
  Setup: NATS server, in-memory repo
  Initial State: FAILING (TDD)
```

### 7. Unit Test Template (`test-unit.md`)

**Sections**:
- Table-driven tests
- Mock generation
- Happy path, error, edge cases
- Coverage targets (code + branch)
- Race detection
- Benchmarks

**Gen Agent**: `/gen-test --type=unit`

**Example Task**:
```yaml
UC001-T011: Unit tests for TicketRepository
  Gen Agent: /gen-test TicketRepository --type=unit --coverage=90
  Test Cases: 15
  Coverage Target: 90%
```

### 8. Structure Template (`structure.md`)

**Sections**:
- Directory layout
- Package organization
- Layer boundaries
- Naming conventions
- Architecture constraints
- Initial files (README, go.mod, etc.)

**Gen Agent**: `/gen-structure`

**Example Task**:
```yaml
UC001-T001: Create ticket service structure
  Gen Agent: /gen-structure ticket-service --template=microservice --pattern=hexagonal
  Language: go
  Layers: domain, application, infrastructure, interfaces
```

### 9. Function Template (`function.md`)

**Sections**:
- Function signature
- Pure function guidelines
- Error handling
- Table-driven tests
- Benchmarks
- Documentation

**Gen Agent**: `/gen-go-code`

**Example Task**:
```yaml
UC001-T010: Implement validateTicketInput
  Gen Agent: /gen-go-code validateTicketInput --type=utility --errors=wrapped
  Parameters: input TicketInput
  Returns: error
  Pure: true
```

---

## New Command Structure

### Updated `/plan-tasks` Command

**Location**: `.claude/commands/plan-tasks.md`

**New Features**:
- References all `/plan` outputs
- Loads use cases, phases, components
- Generates tasks per use case
- Applies TDD ordering automatically
- Marks parallel tasks with [P]
- Assigns gen agents
- Creates dependency graph

**Usage**:
```bash
/plan-tasks                    # Generate all tasks
/plan-tasks --use-case=UC-001  # Generate for specific use case
/plan-tasks --phase=1          # Generate for specific phase
```

---

## Output Structure

### Generated Files

```
specs/001-feature/
├── tasks.md                      # Main task list (human-readable)
├── tasks/                        # Individual task specs (machine-readable)
│   ├── UC001-T001.yaml          # Structure task
│   ├── UC001-T002.yaml          # Data model task
│   ├── UC001-T003.yaml          # Contract test task
│   ├── UC001-T004.yaml          # Event test task
│   ├── UC001-T005.yaml          # Integration test task
│   ├── UC001-T006.yaml          # Repository implementation
│   ├── UC001-T007.yaml          # API endpoint implementation
│   ├── UC001-T008.yaml          # Event publisher implementation
│   ├── UC001-T009.yaml          # Verification task
│   ├── UC001-T010.yaml          # Unit tests
│   └── UC001-T011.yaml          # Code review
├── task-dependency-graph.mmd     # Mermaid diagram
└── task-execution-order.md       # Recommended sequence
```

### tasks.md Structure

```markdown
# Implementation Tasks: Feature Name

## Task Overview
[Phase/use case summary table]

## Phase 1: Core Functionality

### Use Case: UC-001 - Create Ticket

#### Task Breakdown for UC-001
[Task summary table]

#### UC001-T001: Create service structure [P]
Gen Agent: /gen-structure ticket-service --template=microservice
Effort: 15min
Dependencies: None
Acceptance: Directory structure created

#### UC001-T002: Define TicketEntity model [P]
Gen Agent: /gen-go-code TicketEntity --type=model
Effort: 20min
Dependencies: UC001-T001
Acceptance: Entity struct defined with validation tags

#### UC001-T003: Create POST /tickets contract test [P] (FAIL)
Gen Agent: /gen-test POST_/tickets --type=contract
Effort: 30min
Dependencies: None
Initial State: FAILING (TDD)
Acceptance: Test fails with proper error message

... [More tasks]

## Task Dependency Graph
[Mermaid diagram showing dependencies]

## Execution Order
[Step-by-step sequence]

## Progress Tracking
[Current status metrics]
```

---

## Benefits of Refactored Approach

### 1. **Gen Agent Ready**
Every task can be executed by a gen agent:
```bash
# Task UC001-T007
/gen-api POST:/tickets --handler=CreateTicketHandler --auth=tenant

# Task UC001-T003
/gen-test POST_/tickets --type=contract --validates=schema

# Task UC001-T006
/gen-go-code TicketRepository --type=repository --database=in-memory
```

### 2. **TDD Enforced**
Task ordering guarantees tests before implementation:
- Contract tests generate first (FAIL)
- Integration tests next (FAIL)
- Implementation last (PASS)

### 3. **Full Traceability**
```
Business Need → Use Case → Phase → Component → Task → Gen Agent → Code
```

### 4. **Parallel Execution**
Tasks marked [P] can run simultaneously:
```
UC001-T001 [P] ─┐
UC001-T002 [P] ─┼─→ All run in parallel → Faster delivery
UC001-T003 [P] ─┘
```

### 5. **Complete Specifications**
No ambiguity - gen agents have everything needed:
- Exact parameters
- Expected behavior
- Test requirements
- Acceptance criteria

### 6. **Progress Visibility**
Clear tracking:
- Task status (pending/in-progress/completed)
- Test status (failing/passing)
- Dependencies (waiting for/blocking)
- Effort (estimated/actual)

---

## Comparison: Before vs After

### Before Refactoring

```markdown
Task 1.1.1: Create Login Component
- Description: Implement UI components
- Acceptance Criteria:
  ✓ Component structure defined
  ✓ Props interface created
- Estimation: 4 hours
```

❌ **Problems**:
- No gen agent assignment
- No implementation details
- No test strategy
- No design artifact reference
- Generic, not use-case specific

### After Refactoring

```yaml
task:
  id: "UC001-T007"
  use_case: "UC-001"
  type: "api-endpoint"
  name: "Implement POST /tickets"

implementation:
  gen_agent: "/gen-api"
  gen_agent_params:
    endpoint: "POST:/tickets"
    handler: "CreateTicketHandler"
    auth: "tenant"
    validation: "strict"
    cache: "redis"

  design_artifact: "specs/001-feature/UC-001/api-contracts.yaml"

testing:
  contract_test:
    file: "tests/contract/create_ticket_test.go"
    initial_state: "FAILING"

  integration_test:
    file: "tests/integration/create_ticket_test.go"
    setup: ["Start NATS", "Initialize repo"]

acceptance_criteria:
  - criterion: "Endpoint responds to POST /tickets"
    verification: "curl -X POST http://localhost:8080/tickets"
  - criterion: "Contract test passes"
    verification: "go test ./tests/contract/"
```

✅ **Benefits**:
- Gen agent ready
- Full implementation spec
- Test strategy defined
- Design artifact linked
- Use case specific

---

## Documentation Created

1. **TASK_GENERATION_GUIDE.md** - Complete guide to task generation
2. **REFACTORED_PLAN_TASKS_SUMMARY.md** - This summary
3. **Updated /plan-tasks command** - With use-case driven approach
4. **tasks-usecase-template.md** - Main tasks.md template
5. **12 task templates** - Comprehensive specifications

---

## Next Steps

### To Use the Refactored System

1. **Run /plan** to generate use-case driven plan
2. **Run /plan-tasks** to generate executable tasks
3. **Execute tasks** using gen agents in order
4. **Track progress** in tasks.md
5. **Verify tests** pass before marking complete

### Example Workflow

```bash
# 1. Create feature spec
/specify "Add ticket creation functionality"

# 2. Generate use-case driven plan
/plan

# Output:
#   use-cases.md (UC-001: Create Ticket)
#   phases.md (Phase 1: Core Operations)
#   components.md (TicketRepository, CreateTicketHandler, etc.)
#   UC-001/data-model.md
#   UC-001/api-contracts.yaml
#   UC-001/service-design.md
#   UC-001/event-flows.md

# 3. Generate executable tasks
/plan-tasks

# Output:
#   tasks.md (11 tasks for UC-001)
#   tasks/UC001-T001.yaml
#   tasks/UC001-T002.yaml
#   ... (detailed specs for each task)

# 4. Execute tasks (manual or automated)
/gen-structure ticket-service --template=microservice
/gen-go-code TicketEntity --type=model
/gen-test POST_/tickets --type=contract
# ... etc

# 5. Verify and track
go test ./... # All tests pass
# Mark tasks complete
# Move to next phase
```

---

## Summary

The **refactored `/plan-tasks`** command now:

✅ **References all /plan outputs** (use cases, phases, components, designs)
✅ **Generates gen-agent-ready tasks** with exact commands
✅ **Enforces TDD ordering** (tests before implementation)
✅ **Provides complete specifications** (no ambiguity)
✅ **Enables parallel execution** (marked with [P])
✅ **Tracks progress** (status, tests, reviews)
✅ **Ensures traceability** (business need → code)

**Result**: Automated, test-driven, use-case-centric development with full implementation details for gen agents.
