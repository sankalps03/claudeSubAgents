# Use Case Driven Implementation Plan: [FEATURE]

**Branch**: `[###-feature-name]` | **Date**: [DATE] | **Spec**: [link]

## Planning Philosophy
- **Use Case First**: Planning revolves around end-to-end use cases
- **Testable Iterations**: Each phase delivers working, testable functionality
- **Small Batches**: Incremental delivery over big-bang releases
- **Clear Mapping**: Use Case → Phase → Components → Tests

## Summary
[High-level feature description and business value]

## Use Cases Overview

### Use Case Identification
| ID | Use Case | Actor | Priority | Phase | Status |
|----|----------|-------|----------|-------|--------|
| UC-001 | [Use case name] | [Actor] | High | 1 | Planned |
| UC-002 | [Use case name] | [Actor] | High | 1 | Planned |
| UC-003 | [Use case name] | [Actor] | Medium | 2 | Planned |

### Use Case Dependencies
```mermaid
graph TD
    UC001[UC-001: Primary Use Case] --> UC002[UC-002: Dependent Use Case]
    UC001 --> UC003[UC-003: Alternative Flow]
    UC002 --> UC004[UC-004: Extension]
```

## Technical Context
**Language/Version**: [e.g., Go 1.21]
**Primary Dependencies**: [e.g., NATS 2.10, PostgreSQL 15]
**Architecture Pattern**: [e.g., Hexagonal, Clean, Event-Driven]
**Testing Framework**: [e.g., Go testing, Testify]
**Target Platform**: [e.g., Linux containers, Kubernetes]
**Performance Goals**: [e.g., <100ms p95 latency, 1000 req/s]
**Constraints**: [From constitution and requirements]

## Constitution Check
*GATE: Must pass before use case design*

### Compliance Verification
- [ ] All use cases align with constitutional principles
- [ ] No prohibited technologies or patterns used
- [ ] Complexity constraints respected
- [ ] Bounded scope maintained
- [ ] NATS-centric communication (if applicable to constitution)
- [ ] No external databases (if applicable to constitution)

### Violations and Justifications
| Violation | Use Case | Justification | Alternative Considered |
|-----------|----------|---------------|------------------------|
| [If any] | [UC-ID] | [Why needed] | [Why rejected] |

---

## Use Case Detailed Design

{{#each use-cases}}
### {{id}}: {{name}}

**Priority**: {{priority}} | **Phase**: {{phase}} | **Complexity**: {{complexity}}

#### Description
{{description}}

#### Actors
- **Primary**: {{primary-actor}}
- **Secondary**: {{#each secondary-actors}}{{name}}{{/each}}

#### Preconditions
{{#each preconditions}}
- {{condition}}
{{/each}}

#### Main Success Scenario
{{#each main-flow}}
{{step}}. {{action}}
{{/each}}

#### Alternative Flows
{{#each alternative-flows}}
**{{name}}**:
{{#each steps}}
{{step}}. {{action}}
{{/each}}
{{/each}}

#### Error Cases
{{#each error-cases}}
- **{{error}}**: {{handling}}
{{/each}}

#### Postconditions
{{#each postconditions}}
- {{condition}}
{{/each}}

#### Acceptance Criteria
{{#each acceptance-criteria}}
- [ ] {{criterion}}
{{/each}}

---

#### Design Artifacts for {{id}}

##### Data Design
**Design Agent**: `/design-data`
**Output**: `specs/{{feature-id}}/{{id}}/data-model.md`

**Entities Involved**:
{{#each entities}}
- **{{name}}**: {{description}}
  - Fields: {{#each fields}}{{name}} ({{type}}){{/each}}
  - Relationships: {{relationships}}
  - Validation: {{validation-rules}}
{{/each}}

**Repository Interfaces**:
{{#each repositories}}
- `{{name}}Repository`: {{operations}}
{{/each}}

##### API Design
**Design Agent**: `/design-api`
**Output**: `specs/{{feature-id}}/{{id}}/api-contracts.yaml`

**Endpoints**:
{{#each endpoints}}
- **{{method}} {{path}}**
  - Request: {{request-schema}}
  - Response: {{response-schema}}
  - Auth: {{auth-requirement}}
  - Errors: {{error-codes}}
{{/each}}

##### Service Design
**Design Agent**: `/design-service`
**Output**: `specs/{{feature-id}}/{{id}}/service-design.md`

**Services**:
{{#each services}}
- **{{name}}Service**
  - Layer: {{layer}}
  - Responsibilities: {{responsibilities}}
  - Dependencies: {{#each deps}}{{name}}{{/each}}
  - Key Methods: {{#each methods}}{{signature}}{{/each}}
{{/each}}

##### Event Design (if applicable)
**Design Agent**: `/design-events`
**Output**: `specs/{{feature-id}}/{{id}}/event-flows.md`

**Events Published**:
{{#each events-published}}
- **{{event-name}}**: {{description}}
  - Subject: {{subject-pattern}}
  - Payload: {{payload-schema}}
  - Trigger: {{trigger-condition}}
{{/each}}

**Events Consumed**:
{{#each events-consumed}}
- **{{event-name}}**: {{description}}
  - Handler: {{handler-name}}
  - Action: {{action-taken}}
{{/each}}

##### Integration Design (if applicable)
**Design Agent**: `/design-integration`
**Output**: `specs/{{feature-id}}/{{id}}/integration-design.md`

**External Systems**:
{{#each integrations}}
- **{{system-name}}**
  - Protocol: {{protocol}}
  - Pattern: {{pattern}}
  - Auth: {{auth-method}}
  - Retry: {{retry-strategy}}
  - Fallback: {{fallback-behavior}}
{{/each}}

---

#### Test Strategy for {{id}}

##### Contract Tests
**Goal**: Validate API contracts and event schemas

{{#each contract-tests}}
**Test**: {{name}}
- **Type**: {{type}} (API/Event)
- **Validates**: {{validates}}
- **Location**: `tests/contract/{{filename}}`
- **Must Fail Initially**: Yes (TDD)
{{/each}}

##### Integration Tests
**Goal**: Validate end-to-end use case flow

{{#each integration-tests}}
**Test**: {{name}}
- **Scenario**: {{scenario}}
- **Setup**: {{setup-requirements}}
- **Steps**: {{#each steps}}{{action}}{{/each}}
- **Assertions**: {{#each assertions}}{{assertion}}{{/each}}
- **Location**: `tests/integration/{{filename}}`
{{/each}}

##### Unit Tests
**Goal**: Validate business logic and individual components

{{#each unit-tests}}
**Test**: {{name}}
- **Component**: {{component}}
- **Covers**: {{coverage-area}}
- **Location**: `tests/unit/{{filename}}`
{{/each}}

##### Performance Tests (if applicable)
{{#if performance-requirements}}
**Requirements**:
- Latency: {{latency-target}}
- Throughput: {{throughput-target}}
- Concurrent Users: {{concurrent-users}}

**Test Scenarios**:
{{#each perf-tests}}
- {{scenario}}: {{expected-result}}
{{/each}}
{{/if}}

---

#### Components for {{id}}

| Component | Type | Responsibility | Shared Across Use Cases |
|-----------|------|----------------|-------------------------|
{{#each components}}
| {{name}} | {{type}} | {{responsibility}} | {{#if shared}}Yes{{else}}No{{/if}} |
{{/each}}

---
{{/each}}

## Phase Breakdown

### Phase Mapping Strategy
Use cases are grouped into phases based on:
- Business value and priority
- Technical dependencies
- Incremental functionality delivery
- Testability of each phase

{{#each phases}}
### Phase {{number}}: {{name}}

**Goal**: {{goal}}
**Duration Estimate**: {{duration}}
**Deliverable**: {{deliverable}}

#### Use Cases in This Phase
{{#each use-cases}}
- **{{id}}**: {{name}} (Priority: {{priority}})
{{/each}}

#### Phase Dependencies
**Requires**:
{{#each dependencies}}
- Phase {{phase-number}}: {{reason}}
{{/each}}

**Enables**:
{{#each enables}}
- Phase {{phase-number}}: {{benefit}}
{{/each}}

#### Phase Deliverables
{{#each deliverables}}
- [ ] {{deliverable}}
  - Components: {{#each components}}{{name}}{{/each}}
  - Tests: {{test-coverage}}
  - Acceptance: {{acceptance-criteria}}
{{/each}}

#### Testing Milestone for Phase {{number}}
**Definition of Done**:
{{#each dod}}
- [ ] {{criterion}}
{{/each}}

**Integration Test Scenario**:
```gherkin
Feature: {{feature-name}}

  Scenario: {{scenario-name}}
    Given {{precondition}}
    When {{action}}
    Then {{expected-result}}
```

#### Parallel Execution Opportunities
{{#if parallel-tracks}}
**Track A**: {{track-a-components}}
**Track B**: {{track-b-components}}
Both tracks can be developed in parallel as they have no shared dependencies.
{{/if}}

---
{{/each}}

## Component Catalog

### Component Overview
| Component | Type | Use Cases | Phase | Owner | Status |
|-----------|------|-----------|-------|-------|--------|
{{#each all-components}}
| {{name}} | {{type}} | {{#each use-cases}}{{id}}{{/each}} | {{phase}} | {{owner}} | {{status}} |
{{/each}}

### Component Dependencies
```mermaid
graph TD
{{#each component-dependencies}}
    {{from}} --> {{to}}
{{/each}}
```

### Shared Components
{{#each shared-components}}
#### {{name}}
- **Type**: {{type}}
- **Used By**: {{#each use-cases}}{{id}}{{/each}}
- **Interface**: `{{interface-definition}}`
- **Implementation Priority**: {{priority}}
- **Rationale**: {{why-shared}}
{{/each}}

## Implementation Strategy

### TDD Approach
1. **Write Contract Tests**: For APIs and events (all fail initially)
2. **Write Integration Tests**: For use case scenarios (all fail initially)
3. **Implement Components**: Make tests pass incrementally
4. **Write Unit Tests**: As components are implemented
5. **Refactor**: Improve design while keeping tests green

### Development Order
{{#each development-order}}
{{step}}. {{task}}
   - Reason: {{rationale}}
   - Outputs: {{#each outputs}}{{output}}{{/each}}
{{/each}}

### Incremental Delivery
Each phase delivers:
- Working functionality (no partial features)
- Passing tests (contract + integration + unit)
- Updated documentation
- Deployable artifact (if architecture allows)

## Risk Assessment

### Technical Risks per Use Case
{{#each use-cases}}
**{{id}}**: {{name}}
{{#each risks}}
- **Risk**: {{description}}
  - **Probability**: {{probability}}
  - **Impact**: {{impact}}
  - **Mitigation**: {{mitigation-strategy}}
{{/each}}
{{/each}}

### Cross-Cutting Risks
{{#each cross-cutting-risks}}
- **{{category}}**: {{description}}
  - **Affected Use Cases**: {{#each affected}}{{id}}{{/each}}
  - **Mitigation**: {{mitigation}}
{{/each}}

## Complexity Tracking

### Complexity Metrics
| Use Case | Cyclomatic Complexity | Component Count | Integration Points | Risk Level |
|----------|----------------------|-----------------|-------------------|------------|
{{#each use-cases}}
| {{id}} | {{complexity}} | {{component-count}} | {{integration-count}} | {{risk}} |
{{/each}}

### Constitutional Violations
{{#if violations}}
| Violation | Use Case | Justification | Approved By |
|-----------|----------|---------------|-------------|
{{#each violations}}
| {{rule}} | {{use-case}} | {{justification}} | {{approver}} |
{{/each}}
{{else}}
✅ No constitutional violations
{{/if}}

## Progress Tracking

### Use Case Status
{{#each use-cases}}
- [ ] **{{id}}**: {{name}}
  - [ ] Design complete
  - [ ] Contract tests written
  - [ ] Integration tests written
  - [ ] Components implemented
  - [ ] All tests passing
  - [ ] Code reviewed
  - [ ] Deployed to staging
{{/each}}

### Phase Status
{{#each phases}}
- [ ] **Phase {{number}}**: {{name}}
  - [ ] All use cases designed
  - [ ] All tests written and failing
  - [ ] All components implemented
  - [ ] All tests passing
  - [ ] Phase acceptance criteria met
  - [ ] Ready for next phase
{{/each}}

### Artifact Generation Status
- [ ] use-cases.md created
- [ ] phases.md created
- [ ] components.md created
- [ ] All design artifacts generated per use case
- [ ] All test plans created per use case
- [ ] Constitution validation passed
- [ ] Ready for `/tasks` command

## Next Steps

### For `/tasks` Command
The `/tasks` command will:
1. Load this plan and all design artifacts
2. Generate ordered task list from:
   - Phase {{first-phase}} use cases
   - Contract tests → Integration tests → Component implementation
3. Apply TDD ordering (tests before implementation)
4. Mark parallel execution opportunities with [P]
5. Estimate effort per task
6. Output: `tasks.md` ready for execution

### Ready State Checklist
- [ ] All use cases documented with acceptance criteria
- [ ] All design agents executed per use case
- [ ] All artifacts generated and validated
- [ ] Constitution check passed
- [ ] Phase breakdown complete with deliverables
- [ ] Component catalog complete
- [ ] Test strategy defined per use case
- [ ] Risk assessment complete
- [ ] No blocking ambiguities remain

---

*Generated using use-case driven planning approach*
*Based on Constitution: `.specify/memory/constitution.md`*
