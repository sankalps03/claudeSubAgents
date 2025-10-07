# Spec-Driven Development with Claude Code Subagents

**A Comprehensive Guide to Building Software with AI-Powered Commands and Use-Case-Driven Planning**

---

## Table of Contents

1. [Executive Summary](#executive-summary)
2. [Introduction](#introduction)
3. [Core Concepts](#core-concepts)
4. [Architecture Overview](#architecture-overview)
5. [The .claude Folder Structure](#the-claude-folder-structure)
6. [Command System Deep Dive](#command-system-deep-dive)
7. [The Spec-Driven Development Workflow](#the-spec-driven-development-workflow)
8. [Use-Case-Driven Planning](#use-case-driven-planning)
9. [Design Agents and Orchestration](#design-agents-and-orchestration)
10. [Code Generation Rules and Quality](#code-generation-rules-and-quality)
11. [Constitution-Based Governance](#constitution-based-governance)
12. [Practical Example: End-to-End Feature Development](#practical-example-end-to-end-feature-development)
13. [Best Practices](#best-practices)
14. [Comparison with Traditional Development](#comparison-with-traditional-development)
15. [Benefits and Trade-offs](#benefits-and-trade-offs)
16. [Conclusion](#conclusion)

---

## Executive Summary

Spec-Driven Development (SDD) with Claude Code Subagents is a revolutionary approach to software development that leverages AI-powered commands to transform natural language feature descriptions into production-ready code. This methodology combines:

- **Constitutional AI Governance**: Project-specific rules that constrain AI behavior
- **Use-Case-Driven Planning**: Features built around end-to-end user journeys
- **Specialized Design Agents**: Modular AI agents for different design aspects
- **Test-Driven Development**: Tests written before implementation
- **Quality Enforcement**: Language-specific rules preventing hallucination

The system enables developers to go from a one-sentence feature request to a fully implemented, tested, and documented codebase through a series of slash commands, each executing a specialized AI agent with specific responsibilities.

---

## Introduction

### The Problem with Traditional Development

Traditional software development faces several challenges:

1. **Specification Ambiguity**: Requirements often lack clarity, leading to rework
2. **Component-First Thinking**: Building layers (DB → Service → API → UI) means no working feature until all layers are complete
3. **Manual Orchestration**: Developers must coordinate multiple design concerns manually
4. **Inconsistent Quality**: Code quality varies based on developer experience
5. **Slow Feedback Loops**: Issues discovered late in the development cycle

### The Spec-Driven Development Solution

Spec-Driven Development addresses these challenges through:

- **Explicit Clarification**: AI identifies ambiguities before implementation
- **Use-Case-First Approach**: Each phase delivers working, testable functionality
- **Automated Orchestration**: Design agents work together seamlessly
- **Enforced Standards**: Language-specific rules ensure consistent quality
- **Built-in TDD**: Tests generated before implementation

---

## Core Concepts

### 1. Slash Commands as Entry Points

Slash commands (e.g., `/specify`, `/plan`, `/tasks`) serve as the primary interface to specialized AI agents. Each command:

- Has a dedicated prompt template in `.claude/commands/`
- Executes a specific phase of the development workflow
- Takes optional arguments for customization
- Produces artifacts (markdown files, YAML specs, etc.)

### 2. Specialized AI Agents (Subagents)

Each slash command invokes a specialized agent with a focused responsibility:

| Agent Type | Responsibility | Input | Output |
|------------|---------------|-------|--------|
| **Specify Agent** | Convert natural language to spec | Feature description | `spec.md` |
| **Plan Agent** | Create implementation plan | `spec.md` | `plan.md`, use cases, phases |
| **Design Agents** | Design specific aspects | Use case requirements | Design documents |
| **Tasks Agent** | Generate task breakdown | Plan + designs | `tasks.md` |
| **Implement Agent** | Execute implementation | `tasks.md` | Working code |
| **Analyze Agent** | Quality & consistency check | All artifacts | Analysis report |

### 3. Constitution as Governance Layer

The **constitution** (`.specify/memory/constitution.md`) defines non-negotiable principles:

- **Architectural constraints** (e.g., "no external databases")
- **Technology choices** (e.g., "NATS for messaging")
- **Performance requirements** (e.g., "<50ms authorization checks")
- **Security rules** (e.g., "fail closed, deny by default")

All agents must validate their outputs against the constitution.

### 4. Templates as Blueprints

Templates in `.specify/templates/` provide structure:

- **spec-template.md**: Structure for feature specifications
- **plan-template.md**: Structure for implementation plans
- **tasks-template.md**: Structure for task lists
- **task-templates/**: Individual task templates (API endpoint, test, data model, etc.)

Templates include:
- Placeholder tokens (e.g., `[FEATURE_NAME]`)
- Required sections
- Validation checklists
- Execution flow diagrams

### 5. Rules as Quality Gates

Language-specific rules (`.claude/rules/*.md`) enforce coding standards:

- **Formatting rules**: gofmt, import ordering
- **Naming conventions**: CamelCase, no underscores
- **Error handling**: Never ignore errors, use `%w` for wrapping
- **Concurrency**: Explicit goroutine exit conditions
- **Testing**: Table-driven tests, use `t.Helper()`

Agents must validate generated code against these rules before returning.

---

## Architecture Overview

### System Components

```
┌─────────────────────────────────────────────────────────────────┐
│                         User Interface                          │
│                    (Claude Code Terminal)                       │
└────────────────────────┬────────────────────────────────────────┘
                         │ Slash Commands
                         ▼
┌─────────────────────────────────────────────────────────────────┐
│                     Command Router                              │
│              (.claude/commands/*.md)                            │
└────────────┬───────────┬───────────┬───────────┬────────────────┘
             │           │           │           │
             ▼           ▼           ▼           ▼
      ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐
      │ Specify  │ │   Plan   │ │  Tasks   │ │Implement │
      │  Agent   │ │  Agent   │ │  Agent   │ │  Agent   │
      └────┬─────┘ └────┬─────┘ └────┬─────┘ └────┬─────┘
           │            │            │            │
           ▼            ▼            ▼            ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Shared Resources                             │
├─────────────────────────────────────────────────────────────────┤
│  • Constitution (.specify/memory/constitution.md)               │
│  • Templates (.specify/templates/*.md)                          │
│  • Rules (.claude/rules/*.md)                                   │
│  • Scripts (.specify/scripts/bash/*.sh)                         │
└─────────────────────────────────────────────────────────────────┘
           │            │            │            │
           ▼            ▼            ▼            ▼
┌─────────────────────────────────────────────────────────────────┐
│                      Artifact Storage                           │
│                   (specs/###-feature-name/)                     │
├─────────────────────────────────────────────────────────────────┤
│  • spec.md                                                      │
│  • plan.md, use-cases.md, phases.md, components.md             │
│  • tasks.md                                                     │
│  • UC-###/ (per-use-case design artifacts)                     │
│  • Source code (internal/, cmd/, pkg/)                         │
└─────────────────────────────────────────────────────────────────┘
```

### Information Flow

```
Natural Language Description
         │
         ▼
    /specify ────→ spec.md (with [NEEDS CLARIFICATION] markers)
         │
         ▼
  (Clarifications resolved)
         │
         ▼
    /plan ────────→ plan.md + use-cases.md + design artifacts
         │              │
         │              ├─→ /design-data
         │              ├─→ /design-api
         │              ├─→ /design-service
         │              ├─→ /design-events
         │              └─→ /design-integration
         ▼
    /tasks ───────→ tasks.md (ordered, dependency-aware)
         │
         ▼
  /implement ────→ Working Code (with tests)
         │
         ▼
   /analyze ─────→ Quality Report
```

---

## The .claude Folder Structure

The `.claude` folder is the heart of the command system:

```
.claude/
├── commands/              # Slash command definitions
│   ├── specify.md         # Convert description → spec
│   ├── plan.md            # Create implementation plan
│   ├── tasks.md           # Generate task breakdown
│   ├── implement.md       # Execute implementation
│   ├── analyze.md         # Quality analysis
│   ├── clarify.md         # Interactive clarification
│   ├── constitution.md    # Update constitution
│   ├── design-system.md   # System architecture design
│   ├── design-api.md      # API contract design
│   ├── design-data.md     # Data model design
│   ├── design-service.md  # Service layer design
│   ├── design-events.md   # Event flow design
│   ├── design-integration.md # External integration design
│   ├── gen-*.md           # Code generation commands
│   ├── check-quality.md   # Code quality checks
│   ├── optimize-performance.md
│   ├── refactor-code.md
│   └── fix-issues.md
│
├── templates/             # Document templates
│   ├── design-system.md
│   ├── design-api.md
│   ├── gen-handler.md
│   └── ...
│
├── rules/                 # Language-specific rules
│   ├── go-coding-rules.md       # Go best practices
│   ├── gen-structure-rules.md   # Struct generation rules
│   ├── gen-api-rules.md         # API generation rules
│   ├── gen-event-rules.md       # Event handling rules
│   ├── gen-test-rules.md        # Test generation rules
│   └── ...
│
└── settings.local.json    # Permissions configuration
```

### Command File Anatomy

Each command file (e.g., `.claude/commands/specify.md`) contains:

```markdown
---
description: Short description of what this command does
---

The user input to you can be provided directly by the agent or as a
command argument - you **MUST** consider it before proceeding.

User input:

$ARGUMENTS

[Detailed instructions for the AI agent...]

1. Step 1: [What to do]
2. Step 2: [How to process]
3. Step 3: [What to output]
...
```

**Key Components:**

1. **Frontmatter**: Contains metadata (description, parameters)
2. **User Input Section**: Receives arguments from command invocation
3. **Execution Steps**: Detailed instructions for the AI agent
4. **Validation Rules**: Quality checks before returning
5. **Output Specification**: What artifacts to produce

---

## Command System Deep Dive

### 1. The `/specify` Command

**Purpose**: Convert natural language feature description into structured specification

**Process:**

```
User: /specify "Add user authentication with email and password"
         ↓
1. Run create-new-feature.sh (creates branch, initializes spec file)
2. Load spec-template.md
3. Parse feature description
4. Extract: actors, actions, data, constraints
5. Identify ambiguities → mark with [NEEDS CLARIFICATION]
6. Generate user scenarios (Given-When-Then)
7. Generate functional requirements (FR-001, FR-002, ...)
8. Identify key entities
9. Run review checklist
10. Write spec.md
         ↓
Output: specs/###-feature-name/spec.md
```

**Example Output Structure:**

```markdown
# Feature Specification: User Authentication

## User Scenarios & Testing
**Given** new user with email, **When** they submit registration,
**Then** account is created and confirmation email sent

## Requirements
- FR-001: System MUST validate email format
- FR-002: System MUST [NEEDS CLARIFICATION: password requirements?]
- FR-003: System MUST send confirmation email

## Key Entities
- **User**: Email, hashed password, status
```

**Critical Feature**: The AI explicitly marks ambiguities instead of making assumptions.

---

### 2. The `/plan` Command

**Purpose**: Create comprehensive implementation plan with use-case-driven approach

**Process:**

```
User: /plan
         ↓
1. Run setup-plan.sh (validates prerequisites)
2. Load spec.md and constitution.md
3. Extract use cases from specification
4. For each use case:
   a. Determine required design agents
   b. Execute design agents:
      - /design-data (if entities needed)
      - /design-api (if external interfaces needed)
      - /design-service (for business logic)
      - /design-events (if pub/sub needed)
      - /design-integration (if external systems)
   c. Create test plan for use case
5. Map use cases to phases
6. Identify shared components
7. Validate against constitution
8. Generate plan.md
         ↓
Output: plan.md, use-cases.md, phases.md, components.md
        UC-###/ (per-use-case design artifacts)
```

**Key Innovation: Use-Case-First Approach**

Traditional (component-first):
```
Phase 1: Database models
Phase 2: Repository layer
Phase 3: Service layer
Phase 4: API layer
Problem: No working feature until Phase 4 complete
```

Use-Case-Driven:
```
Phase 1: UC-001 (Create User) - Complete E2E flow
Phase 2: UC-002 (Login User) - Complete E2E flow
Benefit: Working feature after each phase
```

---

### 3. Design Agent Orchestration

The `/plan` command orchestrates multiple design agents:

#### `/design-data`
**Responsibility**: Design data models and repositories

**Output**:
```markdown
# Data Model

## Entities

### User
- **Attributes**: id, email, password_hash, created_at, status
- **Validations**: email format, password strength
- **Relationships**: Has many Sessions

### Session
- **Attributes**: id, user_id, token, expires_at
- **Relationships**: Belongs to User

## Repository Interfaces

### UserRepository
- CreateUser(email, passwordHash) -> (User, error)
- FindByEmail(email) -> (User, error)
- UpdateStatus(id, status) -> error
```

#### `/design-api`
**Responsibility**: Design API contracts (REST/gRPC)

**Output** (OpenAPI/YAML):
```yaml
/auth/register:
  post:
    summary: Register new user
    requestBody:
      required: true
      content:
        application/json:
          schema:
            type: object
            properties:
              email: { type: string, format: email }
              password: { type: string, minLength: 8 }
    responses:
      201:
        description: User created
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/User'
      400:
        description: Invalid input
```

#### `/design-service`
**Responsibility**: Design service layer and business logic

**Output**:
```markdown
# Service Design

## AuthService

### CreateUser(email, password)
**Responsibility**: Register new user with validation

**Steps**:
1. Validate email format
2. Check email uniqueness
3. Hash password (bcrypt, cost 12)
4. Create user record
5. Send confirmation email
6. Return user entity

**Error Handling**:
- EmailInvalidError: Return 400
- EmailExistsError: Return 409
- HashingError: Log error, return 500
```

#### `/design-events`
**Responsibility**: Design event flows (pub/sub)

**Output**:
```markdown
# Event Flows

## UserCreated Event

**Subject**: `tenant.{tenantID}.users.created`

**Schema**:
```json
{
  "event_id": "uuid",
  "timestamp": "RFC3339",
  "tenant_id": "string",
  "user_id": "string",
  "email": "string"
}
```

**Subscribers**:
- EmailService: Send welcome email
- AuditService: Log user creation
```

---

### 4. The `/tasks` Command

**Purpose**: Generate ordered, dependency-aware task list

**Process:**

```
User: /tasks
         ↓
1. Load plan.md, use-cases.md, phases.md
2. Load all design artifacts (data-model.md, api-contracts.yaml, etc.)
3. For each phase:
   a. Generate test tasks (TDD):
      - Contract tests (API schema validation)
      - Contract tests (Event schema validation)
      - Integration tests (E2E use case flow)
   b. Generate implementation tasks:
      - Data models
      - Repositories
      - Services
      - API handlers
      - Event publishers/subscribers
   c. Determine task dependencies
   d. Mark parallel opportunities [P]
4. Order tasks by dependencies
5. Generate tasks.md
         ↓
Output: tasks.md (executable task list)
```

**Example tasks.md:**

```markdown
# Tasks: User Authentication Feature

## Phase 1: Core Authentication (UC-001: Register User)

### Setup Tasks
- [ ] T001: Initialize project structure
- [ ] T002: Add dependencies (bcrypt, email library)

### Test Tasks (TDD - write first, expect failures)
- [ ] T003: [P] Write contract test: POST /auth/register schema validation
- [ ] T004: [P] Write contract test: UserCreated event schema validation
- [ ] T005: Write integration test: End-to-end user registration flow

### Implementation Tasks
- [ ] T006: [P] Implement User entity struct
- [ ] T007: [P] Implement Session entity struct
- [ ] T008: Implement UserRepository (depends on T006)
- [ ] T009: Implement AuthService (depends on T008)
- [ ] T010: Implement RegisterHandler API endpoint (depends on T009)
- [ ] T011: Implement UserCreatedPublisher (depends on T006)

### Validation Tasks
- [ ] T012: Run tests - all should pass
- [ ] T013: Run linters (golangci-lint)

[P] = Can run in parallel with other [P] tasks
```

**Critical Features:**

1. **TDD Ordering**: Tests written before implementation
2. **Dependency Tracking**: Tasks ordered by dependencies
3. **Parallel Opportunities**: Tasks that can run simultaneously marked with [P]
4. **Executable**: Each task is specific enough for AI to complete

---

### 5. The `/implement` Command

**Purpose**: Execute all tasks and generate working code

**Process:**

```
User: /implement
         ↓
1. Load tasks.md
2. Parse task phases and dependencies
3. For each phase:
   a. Execute setup tasks
   b. Execute test tasks (they will fail - TDD)
   c. Execute implementation tasks:
      - Use gen-* agents (gen-structure, gen-method, gen-api, etc.)
      - Apply coding rules from .claude/rules/
      - Validate against constitution
   d. Run tests (should now pass)
   e. Mark completed tasks [X] in tasks.md
4. Report progress after each task
5. Handle errors (halt if non-parallel task fails)
         ↓
Output: Working code + tests
```

**Code Generation Agents:**

| Agent | Purpose | Rules Applied |
|-------|---------|---------------|
| `/gen-structure` | Generate Go structs | gen-structure-rules.md |
| `/gen-method` | Generate struct methods | gen-method-rules.md |
| `/gen-api` | Generate API handlers | gen-api-rules.md, go-coding-rules.md |
| `/gen-event` | Generate event publishers | gen-event-rules.md |
| `/gen-test` | Generate tests | gen-test-rules.md |

---

### 6. The `/analyze` Command

**Purpose**: Cross-artifact consistency and quality analysis

**Process:**

```
User: /analyze
         ↓
1. Load spec.md, plan.md, tasks.md
2. Load constitution.md
3. Build semantic models:
   - Requirements inventory
   - User story inventory
   - Task coverage mapping
4. Detection passes:
   a. Duplication detection
   b. Ambiguity detection
   c. Underspecification detection
   d. Constitution alignment check
   e. Coverage gap analysis
   f. Inconsistency detection
5. Assign severity (CRITICAL, HIGH, MEDIUM, LOW)
6. Generate analysis report
         ↓
Output: Analysis report (no file modifications)
```

**Example Report:**

```markdown
### Specification Analysis Report

| ID | Category | Severity | Location | Summary | Recommendation |
|----|----------|----------|----------|---------|----------------|
| A1 | Duplication | HIGH | spec.md:L120-134 | Two similar requirements for password validation | Merge into FR-002 |
| A2 | Ambiguity | CRITICAL | spec.md:L89 | "Fast response" - no measurable criteria | Specify <100ms p95 |
| C1 | Constitution | CRITICAL | plan.md:L45 | Uses PostgreSQL (violates in-memory-only rule) | Use in-memory store |
| G1 | Coverage Gap | MEDIUM | FR-007 | No task for "export user data" requirement | Add task T014 |

### Coverage Summary
- Total Requirements: 15
- Total Tasks: 12
- Coverage: 80% (3 requirements unmapped)

### Next Actions
- CRITICAL issues found: Resolve before /implement
- Run /plan to adjust architecture (constitution violation)
```

---

## The Spec-Driven Development Workflow

### Complete Development Lifecycle

```
1. Feature Request (Natural Language)
   │
   ▼
2. /specify → spec.md
   │  └─→ Identifies [NEEDS CLARIFICATION] markers
   │
   ▼
3. Clarification Loop (if needed)
   │  • Developer reviews spec
   │  • Resolves ambiguities
   │  • Updates spec manually or via /clarify
   │
   ▼
4. /plan → Comprehensive plan
   │  ├─→ Extracts use cases
   │  ├─→ Orchestrates design agents
   │  ├─→ Creates phases
   │  └─→ Validates constitution
   │
   ▼
5. /analyze → Quality check (optional but recommended)
   │  └─→ Identifies issues before implementation
   │
   ▼
6. /tasks → Executable task list
   │  ├─→ TDD ordering
   │  ├─→ Dependency tracking
   │  └─→ Parallel opportunities
   │
   ▼
7. /implement → Working code
   │  ├─→ Executes tasks in order
   │  ├─→ Applies coding rules
   │  ├─→ Runs tests
   │  └─→ Validates quality
   │
   ▼
8. Review & Iterate
   │  • Manual code review
   │  • Integration testing
   │  • Deploy
   │
   ▼
9. Production
```

### Branching Strategy

Each feature gets its own branch:

```bash
# Created by /specify automatically
git checkout -b 001-user-authentication

# Artifacts stored in
specs/001-user-authentication/
├── spec.md
├── plan.md
├── tasks.md
└── UC-001/
    ├── data-model.md
    ├── api-contracts.yaml
    └── ...
```

---

## Use-Case-Driven Planning

### Philosophy Shift

**Traditional Component-First:**
```
Phase 1: Design all data models
Phase 2: Implement all repositories
Phase 3: Implement all services
Phase 4: Implement all API endpoints

Problem: No working feature until Phase 4
Risk: Integration issues discovered late
```

**Use-Case-Driven:**
```
Phase 1: UC-001 (Register User) - E2E working
Phase 2: UC-002 (Login User) - E2E working
Phase 3: UC-003 (Reset Password) - E2E working

Benefit: Working feature after each phase
Risk Reduction: Integration tested incrementally
```

### Use Case Anatomy

```markdown
### UC-001: Register User

**Actor**: Anonymous User
**Goal**: Create account and gain access
**Priority**: High

**Preconditions**:
- User has valid email address
- Email not already registered

**Main Success Scenario**:
1. User submits email and password
2. System validates email format
3. System checks email uniqueness
4. System hashes password
5. System creates user record
6. System sends confirmation email
7. System returns user ID

**Postconditions**:
- User record exists in database
- UserCreated event published
- Confirmation email sent

**Alternative Flows**:
- 2a. Email invalid → Return 400 with error
- 3a. Email exists → Return 409 with error
- 6a. Email send fails → Log error, continue

**Acceptance Criteria**:
- ✓ Email validation follows RFC 5322
- ✓ Password hashed with bcrypt cost 12
- ✓ UserCreated event published within 100ms
- ✓ Response time <200ms p95
```

### Phase Mapping

```markdown
## Phase 1: Core Authentication
**Use Cases**: UC-001 (Register), UC-002 (Login)
**Deliverable**: Users can register and login
**Duration**: 3 days
**Tests**: 5 contract tests, 2 integration tests, 8 unit tests

**Components Delivered**:
- User entity
- UserRepository
- AuthService
- RegisterHandler (API)
- LoginHandler (API)
- UserCreatedPublisher (Event)

**Success Criteria**:
- All tests passing
- Coverage >80%
- Constitution validated
- Can register and login via API
```

### Component Mapping

```markdown
## Component Catalog

### UserRepository
- **Type**: Data Access
- **Used by**: UC-001, UC-002, UC-003
- **Phase**: 1
- **Dependencies**: User entity
- **Test Coverage**: 3 unit tests

### AuthService
- **Type**: Business Logic
- **Used by**: UC-001, UC-002
- **Phase**: 1
- **Dependencies**: UserRepository, EmailService
- **Test Coverage**: 5 unit tests, 2 integration tests
```

---

## Design Agents and Orchestration

### Agent Selection Logic

The `/plan` command determines which design agents to invoke based on use case analysis:

```python
def select_design_agents(use_case):
    agents = []

    # Analyze use case description
    if has_entities(use_case):
        agents.append('/design-data')

    if has_external_interface(use_case):
        agents.append('/design-api')

    if has_business_logic(use_case):
        agents.append('/design-service')

    if has_events(use_case):
        agents.append('/design-events')

    if has_external_systems(use_case):
        agents.append('/design-integration')

    return agents
```

### Agent Invocation

```bash
# Automatically invoked by /plan for UC-001

/design-data --database=in-memory --pattern=crud
  └─→ Generates: UC-001/data-model.md

/design-api --style=rest --auth=tenant
  └─→ Generates: UC-001/api-contracts.yaml

/design-service --pattern=hexagonal
  └─→ Generates: UC-001/service-design.md

/design-events --broker=nats --pattern=pub-sub
  └─→ Generates: UC-001/event-flows.md
```

### Design Artifact Consolidation

After all design agents complete:

1. **Identify Shared Components**: Components used by multiple use cases
2. **Resolve Conflicts**: Ensure consistent naming and interfaces
3. **Build Dependency Graph**: Determine build order
4. **Create Test Plan**: Map tests to use cases

---

## Code Generation Rules and Quality

### The Problem: AI Hallucination

Without constraints, AI may generate:
- Incorrect idioms (e.g., SCREAMING_CASE in Go)
- Ignored errors
- Missing comments on exported functions
- Inefficient patterns

### The Solution: Language-Specific Rules

**Example: Go Coding Rules** (`.claude/rules/go-coding-rules.md`)

```markdown
### RULE-ERR-001: NEVER ignore errors
```go
// CORRECT:
data, err := os.ReadFile("config.txt")
if err != nil {
    return fmt.Errorf("reading config: %w", err)
}

// WRONG:
data, _ := os.ReadFile("config.txt")  // NEVER use _ for errors
```

### RULE-ERR-002: ALWAYS use %w verb for error wrapping
```go
// CORRECT:
if err != nil {
    return fmt.Errorf("processing request: %w", err)
}

// WRONG:
if err != nil {
    return fmt.Errorf("processing request: %v", err)  // Use %w not %v
}
```
```

### Enforcement Checklist

Before returning generated code, agents must verify:

- [ ] Code passes `gofmt` (no changes when running gofmt)
- [ ] Code passes `goimports` (imports properly organized)
- [ ] All exported names have comments
- [ ] No errors are ignored (no `_` for errors)
- [ ] Error wrapping uses `%w` verb
- [ ] Package names are lowercase, no underscores
- [ ] Constants use CamelCase, not SCREAMING_CASE
- [ ] No global mutable state
- [ ] All goroutines have explicit exit conditions

### Validation Commands

```bash
# Run automatically by /implement
gofmt -w generated_file.go
goimports -w generated_file.go
golangci-lint run generated_file.go
go test -v -race ./...
go vet ./...
```

If any command fails, the agent **fixes the code** before returning.

---

## Constitution-Based Governance

### What is a Constitution?

The **constitution** (`.specify/memory/constitution.md`) is a set of **immutable principles** that govern the project. Think of it as the "law of the land" for the codebase.

### Example Constitution: OneOps IAM Module

```markdown
# Constitution: OneOps User & Access Management

## 1. Foundational Principles

1. **Least Privilege by Default**
   - All access is denied unless explicitly granted
   - Temporary access preferred over standing privileges

2. **Policy-Driven Architecture**
   - Access controlled through RBAC and ABAC policies
   - Policies must be human-readable and auditable

3. **Fail-Safe Security**
   - System must always fail closed (deny access)
   - Explicit deny overrides grant

4. **Zero Trust Alignment**
   - No implicit trust
   - Service-to-service auth required

## 2. Core Rules of Access

1. **Evaluation Formula**
   - Access granted only if:
     (User has Policy) AND
     (Policy Role permits Action) AND
     (Resource matches Policy Scope)

2. **Auditability**
   - Every action must have justification
   - Audit logs immutable, cryptographically signed

## 3. Operational Principles

1. **Performance Standards**
   - Authorization check: <50ms P99
   - Admin UI load: <3s P95
   - SCIM events: <30s

2. **Scalability**
   - Support: 250k users, 1M groups, 50k policies
   - Services must scale horizontally
```

### Constitution Validation

The `/analyze` command checks for violations:

```markdown
### Constitution Alignment Issues

| ID | Principle Violated | Location | Issue | Recommendation |
|----|-------------------|----------|-------|----------------|
| C1 | In-Memory Only | plan.md:L45 | Uses PostgreSQL | Use in-memory store |
| C2 | Performance | service-design.md:L89 | No caching (likely >50ms) | Add caching layer |
| C3 | Fail-Safe Security | api-contracts.yaml:L23 | Returns 200 on auth failure | Return 401/403 |
```

### Updating the Constitution

```bash
/constitution "Add Principle 7: AI with Accountability - AI may recommend but not automatically grant access"
```

Process:
1. Load existing constitution
2. Identify placeholders or new sections
3. Update with user input
4. Increment version (semantic versioning)
5. Propagate changes to templates
6. Generate sync impact report

---

## Practical Example: End-to-End Feature Development

### Scenario: Multi-Tenant Ticket Management System

**Initial Request**: "Build a ticket management system where users can create, view, and comment on tickets. Each tenant's data must be isolated."

### Step 1: Specification

```bash
/specify "Build a ticket management system where users can create, view, and comment on tickets. Each tenant's data must be isolated."
```

**Output** (`specs/002-ticket-system/spec.md`):

```markdown
# Feature Specification: Multi-Tenant Ticket Management

## User Scenarios & Testing

### Primary User Story
As a **Tenant User**, I need to create support tickets, view my tickets,
and add comments, so that I can track and resolve issues.

### Acceptance Scenarios
1. **Given** authenticated user in Tenant A, **When** user creates ticket,
   **Then** ticket stored in Tenant A namespace only
2. **Given** user in Tenant A, **When** user views tickets,
   **Then** only Tenant A tickets returned

## Requirements

- FR-001: System MUST allow users to create tickets with title and description
- FR-002: System MUST isolate tenant data using tenant_id
- FR-003: System MUST [NEEDS CLARIFICATION: max ticket title length?]
- FR-004: System MUST allow adding comments to tickets
- FR-005: System MUST publish TicketCreated event
- FR-006: System MUST [NEEDS CLARIFICATION: ticket priority system needed?]

## Key Entities
- **Ticket**: title, description, status, tenant_id, created_at
- **Comment**: ticket_id, author, content, created_at
```

**Action**: Developer resolves clarifications:
- FR-003: Max title length = 255 characters
- FR-006: No priority system in MVP

### Step 2: Planning

```bash
/plan
```

**Output**:

```markdown
# Implementation Plan: Multi-Tenant Ticket Management

## Use Cases

### UC-001: Create Ticket
**Actor**: Tenant User
**Main Scenario**:
1. User submits ticket (title, description)
2. System validates tenant context
3. System generates unique ticket ID
4. System stores ticket with tenant_id
5. System publishes TicketCreated event
6. System returns ticket

### UC-002: List Tickets
**Actor**: Tenant User
**Main Scenario**:
1. User requests ticket list
2. System filters by tenant_id
3. System returns paginated tickets

### UC-003: Add Comment
**Actor**: Tenant User
**Main Scenario**:
1. User submits comment for ticket
2. System validates ticket exists in user's tenant
3. System stores comment
4. System publishes CommentAdded event

## Phases

### Phase 1: Core Ticket CRUD (UC-001, UC-002)
**Duration**: 2 days
**Deliverable**: Can create and list tickets E2E

### Phase 2: Comments (UC-003)
**Duration**: 1 day
**Deliverable**: Can comment on tickets

## Components

### TicketRepository
- CreateTicket(tenantID, title, desc) -> (Ticket, error)
- ListTickets(tenantID, page, limit) -> ([]Ticket, error)
- **Used by**: UC-001, UC-002
- **Phase**: 1

### CommentRepository
- AddComment(ticketID, author, content) -> (Comment, error)
- **Used by**: UC-003
- **Phase**: 2

### TicketCreatedPublisher
- Publish(ticket) -> error
- **Event**: tenant.{tenantID}.tickets.created
- **Phase**: 1
```

**Design Artifacts Generated**:
```
specs/002-ticket-system/
├── plan.md
├── use-cases.md
├── phases.md
├── components.md
└── UC-001/
    ├── data-model.md
    ├── api-contracts.yaml
    ├── service-design.md
    ├── event-flows.md
    └── test-plan.md
```

### Step 3: Task Generation

```bash
/tasks
```

**Output** (`specs/002-ticket-system/tasks.md`):

```markdown
# Tasks: Multi-Tenant Ticket Management

## Phase 1: Core Ticket CRUD

### Setup
- [ ] T001: Initialize project structure (cmd/, internal/, pkg/)
- [ ] T002: Add dependencies (NATS client, UUID library)

### Tests (TDD - Write First)
- [ ] T003: [P] Write contract test: POST /tickets schema validation
- [ ] T004: [P] Write contract test: GET /tickets schema validation
- [ ] T005: [P] Write contract test: TicketCreated event schema
- [ ] T006: Write integration test: Create ticket E2E with NATS
- [ ] T007: Write integration test: List tickets with tenant isolation

### Implementation
- [ ] T008: [P] Implement Ticket entity struct (internal/domain/ticket.go)
- [ ] T009: Implement TicketRepository interface (internal/repository/ticket.go)
- [ ] T010: Implement InMemoryTicketRepository (internal/repository/memory/ticket.go)
- [ ] T011: Implement CreateTicketHandler (internal/service/ticket_service.go)
- [ ] T012: Implement ListTicketsHandler (internal/service/ticket_service.go)
- [ ] T013: Implement TicketCreatedPublisher (internal/events/ticket_publisher.go)
- [ ] T014: Wire dependencies (cmd/server/main.go)

### Validation
- [ ] T015: Run all tests (should pass)
- [ ] T016: Run linters (golangci-lint)
- [ ] T017: Manual E2E test via curl

## Phase 2: Comments

### Tests (TDD)
- [ ] T018: [P] Write contract test: POST /tickets/{id}/comments
- [ ] T019: Write integration test: Add comment E2E

### Implementation
- [ ] T020: Implement Comment entity
- [ ] T021: Implement CommentRepository
- [ ] T022: Implement AddCommentHandler
- [ ] T023: Implement CommentAddedPublisher

### Validation
- [ ] T024: Run all tests
```

### Step 4: Implementation

```bash
/implement
```

**Process**:

```
Executing T001: Initialize project structure
  ✓ Created cmd/server/main.go
  ✓ Created internal/domain/
  ✓ Created internal/repository/
  ✓ Created internal/service/

Executing T003: Write contract test: POST /tickets schema validation
  ✓ Generated internal/api/ticket_contract_test.go
  ✗ Test fails (expected - TDD)

Executing T008: Implement Ticket entity struct
  • Loading gen-structure rules
  • Generating Ticket struct
  • Validating against go-coding-rules.md
  • Running gofmt
  ✓ Generated internal/domain/ticket.go

...

Executing T015: Run all tests
  ✓ All 7 tests passing
  ✓ Coverage: 85%

Phase 1 complete: Core Ticket CRUD working E2E
```

**Generated Code Example** (`internal/domain/ticket.go`):

```go
package domain

import (
    "time"
    "github.com/google/uuid"
)

// Ticket represents a support ticket within a tenant's namespace.
type Ticket struct {
    ID          string
    TenantID    string
    Title       string
    Description string
    Status      TicketStatus
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

// TicketStatus represents the current state of a ticket.
type TicketStatus string

const (
    TicketStatusOpen       TicketStatus = "open"
    TicketStatusInProgress TicketStatus = "in_progress"
    TicketStatusClosed     TicketStatus = "closed"
)

// NewTicket creates a new Ticket with generated ID and timestamps.
func NewTicket(tenantID, title, description string) (*Ticket, error) {
    if tenantID == "" {
        return nil, ErrTenantIDRequired
    }
    if title == "" {
        return nil, ErrTitleRequired
    }
    if len(title) > 255 {
        return nil, ErrTitleTooLong
    }

    now := time.Now()
    return &Ticket{
        ID:          uuid.New().String(),
        TenantID:    tenantID,
        Title:       title,
        Description: description,
        Status:      TicketStatusOpen,
        CreatedAt:   now,
        UpdatedAt:   now,
    }, nil
}
```

**Note**: Code follows all rules from `go-coding-rules.md`:
- ✓ Comments start with struct name
- ✓ No underscores in names
- ✓ Errors properly handled
- ✓ Validation before creation

### Step 5: Quality Analysis

```bash
/analyze
```

**Output**:

```markdown
### Specification Analysis Report

✅ No critical issues found

### Coverage Summary
- Total Requirements: 5
- Total Tasks: 24
- Coverage: 100%

### Code Quality
- All tests passing (7/7)
- Test coverage: 85%
- No linter errors
- Constitution compliance: ✓
  - ✓ Tenant isolation via tenant_id
  - ✓ NATS for messaging
  - ✓ In-memory repository (no PostgreSQL)

### Recommendations
- [LOW] Add performance tests for list endpoint with 10k tickets
- [MEDIUM] Document NATS subject naming convention in README
```

---

## Best Practices

### 1. Always Start with `/specify`

Don't jump straight to implementation. The spec phase:
- Forces clear thinking about requirements
- Identifies ambiguities early
- Creates documentation for future developers
- Enables better planning

### 2. Resolve All `[NEEDS CLARIFICATION]` Before Planning

Ambiguities compound through the workflow:
```
Ambiguous Spec → Ambiguous Plan → Incorrect Tasks → Wrong Implementation
```

Stop and clarify before proceeding.

### 3. Review Design Artifacts Before Implementation

After `/plan`, review:
- `use-cases.md`: Are these the right use cases?
- `phases.md`: Is the phase breakdown logical?
- `components.md`: Are components appropriately scoped?
- `UC-*/api-contracts.yaml`: Do APIs make sense?

### 4. Run `/analyze` Before `/implement`

Catch issues before generating code:
- Coverage gaps
- Constitution violations
- Inconsistencies
- Duplications

Fixing these in the spec/plan phase is 10x faster than in code.

### 5. Trust TDD Ordering

Tests-first feels unnatural but prevents:
- Implementation bias (writing code to pass tests vs writing tests to validate code)
- Missing test cases
- Poor test coverage

Let tests fail initially—that's the point.

### 6. Mark Tasks as Complete Immediately

Don't batch completions. Update `tasks.md` after each task:
```markdown
- [X] T008: Implement Ticket entity struct
- [ ] T009: Implement TicketRepository interface  ← Currently working
- [ ] T010: Implement InMemoryTicketRepository
```

Provides clear progress tracking.

### 7. Update Constitution as You Learn

If you discover new principles (e.g., "All list endpoints must support pagination"):
```bash
/constitution "Add Principle 8: Pagination - All list endpoints must support limit/offset pagination"
```

Constitution evolves with the project.

### 8. Use Parallel Tasks When Possible

Tasks marked `[P]` can run simultaneously:
```bash
# Run multiple gen agents in parallel
/gen-structure Ticket
/gen-structure Comment
/gen-api POST /tickets
```

Speeds up implementation significantly.

### 9. Validate Against Real Use Cases

After implementation, manually test the primary use case:
```bash
# UC-001: Create Ticket
curl -X POST http://localhost:8080/tickets \
  -H "X-Tenant-ID: tenant-a" \
  -d '{"title": "Login broken", "description": "Cannot login"}'

# Verify tenant isolation
curl http://localhost:8080/tickets \
  -H "X-Tenant-ID: tenant-a"  # Should see ticket

curl http://localhost:8080/tickets \
  -H "X-Tenant-ID: tenant-b"  # Should NOT see ticket
```

### 10. Iterate in Small Batches

Don't try to implement everything at once:
```
Phase 1 → Review → Deploy → Gather Feedback
Phase 2 → Review → Deploy → Gather Feedback
```

Smaller batches reduce risk and enable faster learning.

---

## Comparison with Traditional Development

| Aspect | Traditional Development | Spec-Driven Development |
|--------|------------------------|-------------------------|
| **Specification** | Informal, often incomplete | Formal, with explicit ambiguity marking |
| **Planning** | Component-first (layers) | Use-case-first (E2E journeys) |
| **Design** | Manual, inconsistent | Automated via design agents |
| **Code Generation** | Manual implementation | AI-generated with quality rules |
| **Quality Assurance** | Post-implementation | Built-in (TDD, linters, constitution) |
| **Testing** | After implementation | Before implementation (TDD) |
| **Documentation** | Often neglected | Generated automatically |
| **Governance** | Ad-hoc code reviews | Constitution-based enforcement |
| **Feedback Loop** | Late (after all components done) | Early (after each use case) |
| **Parallel Work** | Difficult (many dependencies) | Explicit (tasks marked [P]) |

### Time Comparison (Example: Auth Feature)

**Traditional Approach:**
```
Day 1-2: Design phase (meetings, diagrams)
Day 3-4: Database schema and migrations
Day 5-6: Repository layer
Day 7-8: Service layer
Day 9-10: API layer
Day 11: Integration testing (discover issues)
Day 12-13: Fix integration issues
Day 14: Documentation
Total: 14 days
First working feature: Day 11
```

**Spec-Driven Approach:**
```
Day 1: /specify + clarifications
Day 2: /plan + review
Day 3: /tasks + /implement (Phase 1: Register)
  → Working feature: Register E2E
Day 4: /implement (Phase 2: Login)
  → Working feature: Login E2E
Day 5: /implement (Phase 3: Reset Password)
  → Working feature: Reset Password E2E
Total: 5 days
First working feature: Day 3
```

**Key Differences:**
- 64% faster (5 vs 14 days)
- Working feature on Day 3 vs Day 11
- Incremental validation vs late integration
- Automated quality checks vs manual reviews

---

## Benefits and Trade-offs

### Benefits

#### 1. Faster Development
- **Automated orchestration**: AI handles routine design and coding
- **Parallel execution**: Clear task dependencies enable parallelism
- **Reduced rework**: Issues caught early in spec/plan phase

#### 2. Higher Quality
- **Enforced standards**: Language-specific rules prevent common mistakes
- **TDD by default**: Tests written before implementation
- **Constitution compliance**: Automated validation of architectural principles

#### 3. Better Documentation
- **Spec-first approach**: Requirements documented before code
- **Design artifacts**: Comprehensive design docs for each use case
- **Traceability**: Clear mapping from requirement → use case → task → code

#### 4. Reduced Cognitive Load
- **Focused agents**: Each agent has a specific responsibility
- **Clear workflow**: Step-by-step process to follow
- **Explicit ambiguities**: AI identifies what it doesn't know

#### 5. Incremental Value Delivery
- **Use-case-driven phases**: Each phase delivers working functionality
- **Early feedback**: Stakeholders can test after each phase
- **Risk reduction**: Integration tested incrementally

#### 6. Onboarding Efficiency
- **Standardized process**: New developers follow established workflow
- **Comprehensive docs**: Spec and design artifacts provide context
- **Learning by example**: Generated code exemplifies best practices

### Trade-offs

#### 1. Initial Setup Overhead
**Cost**: Creating `.claude/` structure, rules, constitution, templates
**Mitigation**: Template repositories with common configurations
**When it pays off**: After 2-3 features (setup cost amortized)

#### 2. Rigidity
**Cost**: Constitution and rules can feel constraining
**Mitigation**: Constitution is versioned and evolvable
**When it helps**: Prevents "move fast and break things" tech debt

#### 3. AI Limitations
**Cost**: AI may not understand complex domain logic
**Mitigation**:
- Use clarifications (`[NEEDS CLARIFICATION]`)
- Manual review of generated code
- Refactor with human judgment
**When AI excels**: Boilerplate, CRUD, API handlers, tests

#### 4. Over-Engineering Risk
**Cost**: Process overhead for tiny features
**Mitigation**: Use pragmatically:
- Small features (<1 day): Skip `/plan`, go straight to implementation
- Medium features (1-3 days): Use `/specify` → `/implement`
- Large features (>3 days): Full workflow
**When full process helps**: Complex features with ambiguity

#### 5. Tooling Dependency
**Cost**: Relies on Claude Code CLI availability
**Mitigation**:
- All artifacts are readable markdown (not locked-in)
- Can continue manually if tooling unavailable
- Spec/plan/tasks valuable even without AI implementation
**Fallback**: Use artifacts as guides for manual development

---

## Conclusion

Spec-Driven Development with Claude Code Subagents represents a paradigm shift in software development:

### Key Innovations

1. **Constitutional AI Governance**: AI operates within project-specific constraints
2. **Use-Case-First Planning**: Deliver working features incrementally
3. **Specialized Agent Orchestration**: Modular design with focused responsibilities
4. **Explicit Ambiguity Handling**: AI identifies what it doesn't know
5. **Quality-by-Design**: Standards enforced at generation time, not post-hoc

### When to Use This Approach

**Ideal For:**
- Medium to large features (>3 days)
- Teams valuing consistency and quality
- Projects with strict architectural constraints
- Distributed teams needing clear documentation
- Codebases with long-term maintenance needs

**Less Ideal For:**
- Prototypes and MVPs (may be overkill)
- Highly creative/experimental work (constitution may constrain)
- Very small features (<1 day)
- Projects with constantly changing requirements (spec overhead)

### The Future of Development

This approach suggests a future where:
- **Developers become orchestrators**: Guiding AI agents rather than writing every line
- **Specifications become executable**: Formal specs automatically become code
- **Quality is automated**: Best practices enforced by AI, not manual reviews
- **Iteration is faster**: Small-batch, use-case-driven delivery becomes the norm

### Getting Started

1. **Start small**: Try `/specify` on your next feature
2. **Build a constitution**: Document your team's non-negotiables
3. **Create rules**: Codify your team's coding standards
4. **Iterate**: Refine templates and rules based on what works
5. **Share**: Contribute patterns back to the community

### Final Thoughts

Spec-Driven Development with Claude Code Subagents is not about replacing developers—it's about **amplifying developer productivity** by:
- Automating the routine
- Enforcing the important
- Documenting the essential
- Enabling faster iteration

The developer's role evolves from "code writer" to "system architect," focusing on:
- Defining clear requirements
- Making architectural decisions
- Validating AI outputs
- Ensuring business value

This is the future of software development: **human creativity guided by AI execution, governed by explicit principles, delivering value incrementally.**

---

## Appendix: Quick Reference

### Common Commands

```bash
# Create specification from description
/specify "Feature description here"

# Create implementation plan
/plan

# Check quality and consistency
/analyze

# Generate task breakdown
/tasks

# Execute implementation
/implement

# Update project constitution
/constitution "Add principle here"

# Design-specific commands
/design-data --database=in-memory
/design-api --style=rest
/design-events --broker=nats
```

### Directory Structure Reference

```
project/
├── .claude/
│   ├── commands/           # Slash command definitions
│   ├── templates/          # Output templates
│   ├── rules/              # Language-specific rules
│   └── settings.local.json # Permissions
│
├── .specify/
│   ├── memory/
│   │   └── constitution.md # Project principles
│   ├── templates/          # Spec/plan templates
│   └── scripts/
│       └── bash/           # Helper scripts
│
├── specs/
│   └── ###-feature-name/
│       ├── spec.md         # Feature specification
│       ├── plan.md         # Implementation plan
│       ├── tasks.md        # Task breakdown
│       ├── use-cases.md    # Use case catalog
│       ├── phases.md       # Phase plan
│       ├── components.md   # Component catalog
│       └── UC-###/         # Per-use-case artifacts
│           ├── data-model.md
│           ├── api-contracts.yaml
│           ├── service-design.md
│           ├── event-flows.md
│           └── test-plan.md
│
├── cmd/                    # Application entry points
├── internal/               # Private application code
│   ├── domain/             # Entities
│   ├── repository/         # Data access
│   ├── service/            # Business logic
│   ├── api/                # API handlers
│   └── events/             # Event publishers/subscribers
│
└── pkg/                    # Public library code
```

### Key Files

| File | Purpose | Created By |
|------|---------|------------|
| `.claude/commands/specify.md` | Specification command | Initial setup |
| `.specify/memory/constitution.md` | Project principles | `/constitution` |
| `specs/###-feature/spec.md` | Feature specification | `/specify` |
| `specs/###-feature/plan.md` | Implementation plan | `/plan` |
| `specs/###-feature/tasks.md` | Task breakdown | `/tasks` |
| `.claude/rules/go-coding-rules.md` | Go quality rules | Initial setup |

---

**Document Version**: 1.0
**Last Updated**: 2025-10-07
**Author**: Generated from ticket-service .claude analysis
**License**: MIT
