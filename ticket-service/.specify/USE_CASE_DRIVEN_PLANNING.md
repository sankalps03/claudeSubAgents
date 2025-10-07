# Use Case Driven Planning Guide

## Overview

This document describes the **use-case driven planning approach** implemented in the `/plan` command. This methodology ensures that every feature is planned around end-to-end user journeys, delivering testable increments in small batches.

## Core Principles

### 1. Use Case First
Planning revolves around **complete user journeys**, not technical components.

**Traditional Approach** ❌:
```
Plan → Database Layer → Service Layer → API Layer → UI Layer
Problem: No working feature until all layers complete
```

**Use Case Driven** ✅:
```
Use Case 1 (E2E) → Working Feature
Use Case 2 (E2E) → Working Feature
Each delivers testable value
```

### 2. Testable Iterations
Every phase/use case delivers a **working, independently testable increment**.

**Requirements**:
- Complete end-to-end flow (no partial features)
- All tests passing (contract + integration + unit)
- Independently deployable (where architecture allows)
- Business value delivered

### 3. Small Batches
Prefer **smaller phases** with quick feedback over big-bang releases.

**Benefits**:
- Faster feedback cycles
- Reduced integration risk
- Earlier value delivery
- Easier to course-correct

### 4. Clear Mapping
Every element traces from business to code:

```
Use Case → Phase → Components → Test Cases → Tasks
   ↓         ↓          ↓           ↓          ↓
 User      When to   What to    How to     Detailed
 Value     Deliver    Build     Verify      Steps
```

---

## Planning Workflow

### Step 1: Extract Use Cases (`/plan` Step 3)

From the feature specification, identify all end-to-end use cases.

**For Each Use Case, Define**:
- Primary actor and goal
- Preconditions and postconditions
- Main success scenario (happy path)
- Alternative flows and error cases
- Acceptance criteria (testable)

**Output**: `use-cases.md`

**Example**:
```markdown
### UC-001: Create Ticket
**Actor**: Tenant User
**Goal**: Create a new support ticket

**Main Scenario**:
1. User submits ticket details (title, description)
2. System validates tenant ID and permissions
3. System generates unique ticket ID
4. System stores ticket in tenant-specific namespace
5. System publishes TicketCreated event
6. System returns ticket ID to user

**Acceptance Criteria**:
- ✓ Ticket has unique ID within tenant
- ✓ Ticket stored in correct tenant namespace
- ✓ TicketCreated event published to correct subject
- ✓ Response time < 100ms (p95)
```

---

### Step 2: Design Agent Orchestration (`/plan` Step 4)

For each use case, automatically determine which design aspects are needed and invoke specialized design agents.

#### Design Agent Selection Logic

| Design Agent | Invoked When | Output |
|--------------|--------------|--------|
| `/design-data` | Use case involves entities | `data-model.md` |
| `/design-api` | Use case has external interfaces | `api-contracts.yaml` |
| `/design-service` | Use case needs business logic | `service-design.md` |
| `/design-events` | Use case publishes/consumes events | `event-flows.md` |
| `/design-integration` | Use case integrates external systems | `integration-design.md` |

#### Example for UC-001 (Create Ticket)

**Agents Invoked**:
1. `/design-data --database=in-memory`
   - Entities: Ticket, Activity
   - Repositories: TicketRepository

2. `/design-api --style=rest --auth=tenant`
   - Endpoint: POST /tickets
   - Contract: Request/response schemas

3. `/design-service --pattern=hexagonal`
   - Service: TicketService
   - Use case handler: CreateTicketHandler

4. `/design-events --broker=nats --pattern=pub-sub`
   - Event: TicketCreated
   - Subject: `tenant.{tenantID}.tickets.created`

**Output Structure**:
```
specs/001-ticket-feature/
├── use-cases.md
└── UC-001/
    ├── data-model.md
    ├── api-contracts.yaml
    ├── service-design.md
    ├── event-flows.md
    └── test-plan.md
```

---

### Step 3: Create Use Case Test Plan (`/plan` Step 4c)

For each use case, define complete test strategy.

**Test Levels**:

1. **Contract Tests** (fail initially, TDD)
   - Validate API contracts
   - Validate event schemas
   - No business logic, just structure

2. **Integration Tests** (fail initially, TDD)
   - Validate end-to-end use case flow
   - Real NATS, real repositories (in-memory)
   - Verify all components work together

3. **Unit Tests** (written during implementation)
   - Validate business logic
   - Isolated component testing

**Output**: `UC-001/test-plan.md`

---

### Step 4: Phase Mapping (`/plan` Step 5)

Group related use cases into implementation phases.

**Phase Criteria**:
- Delivers working, testable functionality
- Builds incrementally on previous phases
- Independently deployable (if possible)
- Has clear acceptance criteria

**Example**:
```
Phase 1: Core Ticket Management
├── UC-001: Create Ticket
├── UC-002: Get Ticket
└── UC-003: List Tickets
Deliverable: Basic CRUD operations working E2E

Phase 2: Ticket Activities
├── UC-004: Add Comment
├── UC-005: Change Status
└── UC-006: View Activity Log
Deliverable: Full ticket lifecycle tracking

Phase 3: Advanced Features
├── UC-007: Search Tickets
└── UC-008: Export Tickets
Deliverable: Enhanced user experience
```

**Output**: `phases.md`

---

### Step 5: Component Identification (`/plan` Step 6)

Extract required components from design artifacts.

**Component Sources**:
- Data models → from `data-model.md`
- Repositories → from `data-model.md`
- Services → from `service-design.md`
- API handlers → from `api-contracts.yaml`
- Event publishers/subscribers → from `event-flows.md`

**Component Mapping**:
```
Component: TicketRepository
├── Used by Use Cases: UC-001, UC-002, UC-003
├── Implemented in Phase: 1
└── Type: Data Access

Component: TicketCreatedPublisher
├── Used by Use Cases: UC-001
├── Implemented in Phase: 1
└── Type: Event Publisher
```

**Output**: `components.md`

---

### Step 6: Constitution Validation (`/plan` Step 7)

Validate design against project constitution.

**Validation Checks**:
- ✓ All communication through NATS (no HTTP between services)
- ✓ No external databases (in-memory only)
- ✓ Tenant isolation at subject level
- ✓ Only minimal components (no prohibited features)

**If Violations**:
1. Document violation
2. Provide justification
3. Consider simpler alternative
4. Get approval before proceeding

**Output**: Constitution check section in `plan.md`

---

### Step 7: Generate Complete Plan (`/plan` Step 8)

Assemble all artifacts into comprehensive implementation plan.

**Plan Includes**:
- Use case breakdown with scenarios
- Phase-by-phase delivery plan
- Component catalog with dependencies
- Test strategy per use case
- Risk assessment
- Dependency graphs
- Effort estimates

**Output**: `plan.md`

---

### Step 8: Clarifying Questions (`/plan` Step 9)

If ambiguities found, generate specific questions.

**Question Categories**:
- Data model ambiguities
- API contract uncertainties
- Event flow clarifications
- Integration details needed

**Action**: Stop and suggest `/clarify` command

---

### Step 9: Verification and Reporting (`/plan` Step 10)

Verify all artifacts generated and report status.

**Verification Checklist**:
- ✓ `use-cases.md` created
- ✓ `phases.md` created
- ✓ `components.md` created
- ✓ `plan.md` completed
- ✓ Per use-case design artifacts
- ✓ Per use-case test plans
- ✓ Constitution validation passed
- ✓ No ERROR states

**Report Includes**:
- Total use cases identified
- Number of phases
- Component count
- File paths to all artifacts

---

## Design Agent Integration

### How Design Agents Are Invoked

The `/plan` command orchestrates multiple design agents:

```mermaid
graph TD
    A[/plan command] --> B[Extract Use Cases]
    B --> C{For each Use Case}
    C --> D{Needs Data?}
    D -->|Yes| E[/design-data]
    C --> F{Needs API?}
    F -->|Yes| G[/design-api]
    C --> H{Needs Events?}
    H -->|Yes| I[/design-events]
    C --> J{Needs Service?}
    J -->|Yes| K[/design-service]
    C --> L{Needs Integration?}
    L -->|Yes| M[/design-integration]

    E --> N[Collect Artifacts]
    G --> N
    I --> N
    K --> N
    M --> N

    N --> O[Generate Test Plan]
    O --> P[Map to Phases]
```

### Design Agent Parameters

Agents are invoked with use-case-specific parameters derived from the spec:

**Example**:
```bash
# From constitution and spec analysis
/design-data --database=in-memory --pattern=crud

# From API requirements
/design-api --style=rest --auth=tenant --rate-limit=true

# From event requirements
/design-events --broker=nats --pattern=pub-sub --ordering=false

# From architecture requirements
/design-service --pattern=hexagonal

# If external systems detected
/design-integration stripe-api --pattern=adapter --retry=exponential
```

---

## Benefits of This Approach

### 1. Business Value Focus
Every phase delivers working functionality that users can test.

### 2. Risk Reduction
Small increments mean issues are caught early.

### 3. Parallel Development
Independent use cases can be developed in parallel.

### 4. Clear Testing Strategy
Tests defined upfront for each use case.

### 5. Traceability
Direct mapping from business need to code.

### 6. Constitution Compliance
Automated validation against project principles.

---

## Example: Complete Planning Flow

### Input: Feature Specification
```markdown
# Feature: Multi-Tenant Ticket Management

## Requirements
- FR-001: Users can create tickets within their tenant
- FR-002: Users can view their tenant's tickets
- FR-003: Ticket activities are tracked
```

### Step 1: Use Cases Extracted
```
UC-001: Create Ticket (Actor: User, Priority: High)
UC-002: View Ticket (Actor: User, Priority: High)
UC-003: List Tickets (Actor: User, Priority: Medium)
UC-004: Add Activity (Actor: System, Priority: High)
```

### Step 2: Design Agents Invoked

**For UC-001**:
- `/design-data` → TicketEntity, TicketRepository
- `/design-api` → POST /tickets contract
- `/design-service` → CreateTicketHandler
- `/design-events` → TicketCreated event

**For UC-002**:
- `/design-api` → GET /tickets/{id} contract
- `/design-service` → GetTicketHandler
- (Reuses TicketRepository from UC-001)

### Step 3: Test Plans Created
```
UC-001 Test Plan:
├── Contract Test: POST /tickets schema validation
├── Contract Test: TicketCreated event schema validation
├── Integration Test: End-to-end ticket creation flow
└── Unit Tests: CreateTicketHandler logic
```

### Step 4: Phases Mapped
```
Phase 1: Core Operations (UC-001, UC-002, UC-003)
  Deliverable: Basic ticket CRUD working E2E
  Duration: 3 days

Phase 2: Activity Tracking (UC-004)
  Deliverable: Activity log functional
  Duration: 2 days
```

### Step 5: Components Identified
```
Shared Components:
├── TicketRepository (used by UC-001, UC-002, UC-003)
├── TicketEntity (used by all UCs)
└── TenantValidator (used by UC-001, UC-003)

Use Case Specific:
├── CreateTicketHandler (UC-001)
├── GetTicketHandler (UC-002)
└── ListTicketsHandler (UC-003)
```

### Step 6: Constitution Validated
```
✓ All NATS communication (no HTTP between services)
✓ In-memory only (no PostgreSQL/MongoDB)
✓ Tenant isolation via NATS subjects
✓ Only required components (no UI, no auth)
```

### Step 7: Plan Generated
Complete `plan.md` with all sections filled.

### Step 8: Ready for `/tasks`
The `/tasks` command will now:
1. Load plan and all design artifacts
2. Generate ordered task list
3. Apply TDD ordering (tests first)
4. Mark parallel opportunities
5. Output `tasks.md`

---

## File Structure After `/plan`

```
specs/001-ticket-management/
├── spec.md                    # From /specify
├── plan.md                    # Main plan (from /plan)
├── use-cases.md               # All use cases
├── phases.md                  # Phase breakdown
├── components.md              # Component catalog
├── UC-001/                    # Per use-case artifacts
│   ├── data-model.md
│   ├── api-contracts.yaml
│   ├── service-design.md
│   ├── event-flows.md
│   └── test-plan.md
├── UC-002/
│   ├── api-contracts.yaml
│   ├── service-design.md
│   └── test-plan.md
└── UC-003/
    ├── api-contracts.yaml
    ├── service-design.md
    └── test-plan.md
```

---

## Comparison: Old vs New Approach

### Old Approach (Component-First)
```
Phase 0: Research
Phase 1: Design data models and contracts
Phase 2: Task planning
Problem: No working feature until all components done
```

### New Approach (Use-Case-First)
```
Phase 1: Core Use Cases (UC-001, UC-002)
  → Working, testable ticket management
Phase 2: Advanced Use Cases (UC-003, UC-004)
  → Working, testable activity tracking
Benefit: Working features incrementally delivered
```

---

## Integration with `/tasks` Command

The `/tasks` command consumes planning artifacts:

**Inputs to `/tasks`**:
- `plan.md` - Overall plan
- `phases.md` - Phase breakdown
- `components.md` - Component catalog
- `UC-*/test-plan.md` - Test strategies

**Outputs from `/tasks`**:
- `tasks.md` - Ordered, executable task list

**Task Generation Strategy**:
1. For Phase 1:
   - Generate contract tests (all failing)
   - Generate integration tests (all failing)
   - Generate component implementation tasks
   - Apply TDD ordering
   - Mark parallel opportunities [P]

---

## Summary

**Use Case Driven Planning** ensures:
- ✅ End-to-end user value in every phase
- ✅ Testable increments from day one
- ✅ Small batches with fast feedback
- ✅ Clear traceability from business to code
- ✅ Automated design agent orchestration
- ✅ Constitution compliance validation
- ✅ Risk reduction through incremental delivery

**Next Command**: `/tasks` to generate executable task list
