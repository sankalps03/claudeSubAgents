# Implementation Tasks: {{feature-name}}

**Feature Branch**: {{branch}}
**Generated**: {{date}}
**Source Plan**: [plan.md](./plan.md)

## Task Generation Strategy

This document contains **executable tasks** generated from:
- `use-cases.md` - Use case specifications
- `phases.md` - Phase breakdown
- `components.md` - Component catalog
- `UC-*/` - Per-use-case design artifacts

**Approach**: Use Case → Phase → Component → Task (TDD ordered)

---

## Task Overview

| Phase | Use Case | Total Tasks | Contract Tests | Integration Tests | Implementation | Status |
|-------|----------|-------------|----------------|-------------------|----------------|--------|
{{#each phases}}
| {{number}} | {{#each use-cases}}{{id}}{{/each}} | {{total-tasks}} | {{contract-count}} | {{integration-count}} | {{impl-count}} | {{status}} |
{{/each}}
| **Total** | **{{total-use-cases}}** | **{{total-tasks}}** | **{{total-contract}}** | **{{total-integration}}** | **{{total-impl}}** | - |

---

## Task Execution Principles

### 1. TDD Ordering (Test-Driven Development)
```
✓ Contract tests FIRST (API, events) → FAIL initially
✓ Integration tests NEXT (E2E flows) → FAIL initially
✓ Unit test stubs → FAIL initially
✓ Implementation LAST → Make all tests PASS
```

### 2. Parallel Execution
Tasks marked with **[P]** can run in parallel with other [P] tasks in the same phase.

### 3. Dependencies
Tasks must wait for their dependencies to complete before starting.

### 4. Gen Agent Assignment
Each task includes recommended gen agent for automated execution.

---

{{#each phases}}
# Phase {{number}}: {{name}}

**Goal**: {{goal}}
**Duration**: {{duration}}
**Deliverable**: {{deliverable}}

## Phase Overview

| Metric | Value |
|--------|-------|
| Use Cases | {{use-case-count}} |
| Total Tasks | {{task-count}} |
| Parallel Tasks | {{parallel-count}} |
| Estimated Effort | {{total-effort}} |
| Critical Path Tasks | {{critical-count}} |

---

{{#each use-cases}}
## Use Case: {{id}} - {{name}}

**Priority**: {{priority}} | **Actor**: {{actor}} | **Complexity**: {{complexity}}

### Business Value
{{business-value}}

### Acceptance Criteria (Use Case Level)
{{#each acceptance-criteria}}
- [ ] **AC-{{@index}}**: {{criterion}}
{{/each}}

### Use Case Dependencies
{{#if dependencies}}
**Requires**: {{#each dependencies}}{{id}}{{/each}}
{{else}}
✅ No dependencies (can start immediately)
{{/if}}

---

### Task Breakdown for {{id}}

#### Task Summary

| ID | Task Name | Type | Gen Agent | Parallel | Effort | Dependencies |
|----|-----------|------|-----------|----------|--------|--------------|
{{#each tasks}}
| [{{id}}](#{{id-anchor}}) | {{name}} | {{type}} | {{gen-agent}} | {{#if parallel}}✓{{/if}} | {{effort}} | {{dependencies}} |
{{/each}}

**Total Tasks**: {{task-count}} | **Parallel**: {{parallel-count}} | **Effort**: {{total-effort}}

---

{{#each tasks}}
### {{id}}: {{name}}

{{#if parallel}}**[P] PARALLEL EXECUTION ALLOWED**{{/if}}

**Type**: {{type}} | **Gen Agent**: `{{gen-agent}}` | **Effort**: {{effort}}

#### Task Description
{{description}}

#### Dependencies
{{#if dependencies}}
**Must Complete First**:
{{#each dependencies}}
- [{{task-id}}](#{{task-id-anchor}}): {{task-name}}
{{/each}}
{{else}}
✅ No dependencies
{{/if}}

#### Acceptance Criteria
{{#each acceptance-criteria}}
- [ ] {{criterion}}
  - Verification: {{verification}}
{{/each}}

#### Implementation Details

{{#if type == "structure"}}
**Gen Agent Command**:
```bash
/gen-structure {{component-name}} --template={{template-type}} --language=go
```

**Generates**:
{{#each generates}}
- {{file-path}}: {{description}}
{{/each}}

**Validation**:
- [ ] Directory structure created
- [ ] Package structure follows conventions
- [ ] README.md exists
- [ ] go.mod initialized

{{/if}}

{{#if type == "api-endpoint"}}
**Gen Agent Command**:
```bash
/gen-api {{http-method}}:{{endpoint-path}} --handler={{handler-name}} --auth={{auth}} --validation={{validation}}
```

**Design Artifact**: `{{design-artifact-path}}`

**Endpoint Details**:
- Method: {{http-method}}
- Path: {{endpoint-path}}
- Handler: {{handler-name}}
- Auth: {{auth-method}}

**Contract Test** (MUST FAIL INITIALLY):
- File: `{{contract-test-path}}`
- Validates request/response schema

**Integration Test** (MUST FAIL INITIALLY):
- File: `{{integration-test-path}}`
- Validates E2E flow

{{/if}}

{{#if type == "event-publisher"}}
**Gen Agent Command**:
```bash
/gen-event {{event-name}} --schema=json --broker=nats --version={{version}}
```

**Design Artifact**: `{{design-artifact-path}}`

**Event Details**:
- Event: {{event-name}}
- Subject: `{{subject-pattern}}`
- Schema: {{schema-format}}

**Contract Test** (MUST FAIL INITIALLY):
- File: `{{contract-test-path}}`
- Validates event schema

{{/if}}

{{#if type == "event-subscriber"}}
**Gen Agent Command**:
```bash
/gen-event {{event-name}} --consumer --handler={{handler-name}}
```

**Design Artifact**: `{{design-artifact-path}}`

**Subscriber Details**:
- Event: {{event-name}}
- Handler: {{handler-name}}
- Consumer Group: {{consumer-group}}

{{/if}}

{{#if type == "data-model"}}
**Gen Agent Command**:
```bash
/gen-go-code {{entity-name}} --type=repository --database={{database}}
```

**Design Artifact**: `{{design-artifact-path}}`

**Components**:
- Entity: {{entity-name}}
- Repository: {{repository-name}}
- Operations: {{operations}}

{{/if}}

{{#if type == "service-method"}}
**Gen Agent Command**:
```bash
/gen-method {{method-name}} --type={{method-type}} --validation=true
```

**Design Artifact**: `{{design-artifact-path}}`

**Method Details**:
- Name: {{method-name}}
- Receiver: {{receiver}}
- Type: {{method-type}}

**Unit Test** (MUST FAIL INITIALLY):
- File: `{{unit-test-path}}`
- Coverage target: {{coverage-target}}%

{{/if}}

{{#if type == "function"}}
**Gen Agent Command**:
```bash
/gen-go-code {{function-name}} --type=utility --errors={{error-handling}}
```

**Function Details**:
- Name: {{function-name}}
- Purpose: {{purpose}}
- Pure: {{#if pure}}Yes{{else}}No{{/if}}

{{/if}}

{{#if type == "test-contract"}}
**Gen Agent Command**:
```bash
/gen-test {{component-name}} --type=contract --validates={{validates}}
```

**Design Artifact**: `{{contract-artifact-path}}`

**Test Details**:
- Validates: {{validates}}
- Type: {{contract-type}}
- Initial State: **FAILING** (TDD)

**Implementation**:
```go
{{test-template}}
```

{{/if}}

{{#if type == "test-integration"}}
**Gen Agent Command**:
```bash
/gen-test {{use-case-id}} --type=integration
```

**Design Artifact**: `{{test-plan-path}}`

**Test Scenario**:
{{test-scenario}}

**Setup Requirements**:
{{#each setup}}
- {{requirement}}
{{/each}}

**Test Steps**:
{{#each test-steps}}
{{step}}. {{action}}
{{/each}}

**Initial State**: **FAILING** (TDD)

{{/if}}

{{#if type == "test-unit"}}
**Gen Agent Command**:
```bash
/gen-test {{component-name}} --type=unit --coverage={{coverage}}
```

**Test Details**:
- Component: {{component-name}}
- Coverage Target: {{coverage}}%
- Test Cases: {{test-case-count}}

{{/if}}

#### Constitution Compliance
{{#each constitution-checks}}
- [ ] {{rule}}: {{#if compliant}}✅ Compliant{{else}}⚠️ {{justification}}{{/if}}
{{/each}}

#### Artifact References
{{#if design-artifact}}
- **Design**: [{{design-artifact}}]({{design-artifact-path}})
{{/if}}
{{#if contract}}
- **Contract**: [{{contract}}]({{contract-path}})
{{/if}}
{{#if test-plan}}
- **Test Plan**: [{{test-plan}}]({{test-plan-path}})
{{/if}}

#### Detailed Spec
Full task specification: [`tasks/{{id}}.yaml`](./tasks/{{id}}.yaml)

#### Tracking
```yaml
status: {{status}}
assigned_to: {{assigned-to}}
started_at: {{started-at}}
completed_at: {{completed-at}}
tests_passing: {{tests-passing}}
code_reviewed: {{code-reviewed}}
```

---
{{/each}}

{{/each}}

---

{{/each}}

## Task Dependency Graph

```mermaid
graph TD
{{#each dependencies}}
    {{from}}[{{from-name}}] --> {{to}}[{{to-name}}]
{{/each}}

{{#each parallel-groups}}
    subgraph "Parallel Group {{@index}}"
    {{#each tasks}}
        {{id}}[{{name}}]
    {{/each}}
    end
{{/each}}
```

## Critical Path

The following tasks form the **critical path** (longest dependency chain):

{{#each critical-path}}
{{step}}. **{{task-id}}**: {{task-name}} ({{effort}})
{{/each}}

**Total Critical Path Duration**: {{critical-path-duration}}

---

## Execution Order (TDD + Dependencies)

### Recommended Execution Sequence

{{#each execution-order}}
#### Step {{@index}}: {{step-name}}

**Tasks** (can run in parallel if marked [P]):
{{#each tasks}}
- {{#if parallel}}**[P]**{{/if}} **{{id}}**: {{name}}
  - Gen Agent: `{{gen-agent}}`
  - Command: `{{command}}`
  - Effort: {{effort}}
{{/each}}

**Wait for**: {{#if wait-for}}{{wait-for}}{{else}}None (start immediately){{/if}}

**Validation**: {{validation}}

---
{{/each}}

## Progress Tracking

### Overall Progress

| Metric | Count | Percentage |
|--------|-------|------------|
| Total Tasks | {{total-tasks}} | 100% |
| Completed | {{completed-tasks}} | {{completed-percentage}}% |
| In Progress | {{in-progress-tasks}} | {{in-progress-percentage}}% |
| Not Started | {{not-started-tasks}} | {{not-started-percentage}}% |
| Blocked | {{blocked-tasks}} | {{blocked-percentage}}% |

### Per Phase Progress

{{#each phases}}
#### Phase {{number}}: {{name}}

| Use Case | Tasks | Completed | In Progress | Not Started | Progress |
|----------|-------|-----------|-------------|-------------|----------|
{{#each use-cases}}
| {{id}} | {{task-count}} | {{completed}} | {{in-progress}} | {{not-started}} | {{progress}}% |
{{/each}}
| **Total** | **{{total}}** | **{{completed}}** | **{{in-progress}}** | **{{not-started}}** | **{{progress}}%** |

{{/each}}

### Test Coverage

| Test Type | Required | Passing | Failing | Coverage |
|-----------|----------|---------|---------|----------|
| Contract Tests | {{contract-required}} | {{contract-passing}} | {{contract-failing}} | {{contract-coverage}}% |
| Integration Tests | {{integration-required}} | {{integration-passing}} | {{integration-failing}} | {{integration-coverage}}% |
| Unit Tests | {{unit-required}} | {{unit-passing}} | {{unit-failing}} | {{unit-coverage}}% |
| **Total** | **{{total-required}}** | **{{total-passing}}** | **{{total-failing}}** | **{{total-coverage}}%** |

---

## Resource Allocation

### By Skill

| Skill | Task Count | Estimated Hours |
|-------|------------|-----------------|
{{#each skills}}
| {{skill}} | {{task-count}} | {{hours}} |
{{/each}}
| **Total** | **{{total-tasks}}** | **{{total-hours}}** |

### By Developer

| Developer | Assigned Tasks | Estimated Hours | Completed |
|-----------|----------------|-----------------|-----------|
{{#each developers}}
| {{name}} | {{task-count}} | {{hours}} | {{completed}}/{{total}} |
{{/each}}

---

## Risk Assessment

### High-Risk Tasks

{{#each high-risk-tasks}}
**{{id}}**: {{name}}
- **Risk**: {{risk-description}}
- **Probability**: {{probability}}
- **Impact**: {{impact}}
- **Mitigation**: {{mitigation}}

{{/each}}

### Blockers and Issues

{{#each blockers}}
**{{id}}**: {{description}}
- **Affected Tasks**: {{#each tasks}}{{id}}{{/each}}
- **Resolution**: {{resolution}}
- **Owner**: {{owner}}

{{/each}}

---

## Validation Checklist

Before marking phase complete:

{{#each phases}}
### Phase {{number}}: {{name}}

#### Use Case Validation
{{#each use-cases}}
**{{id}}**: {{name}}
- [ ] All tasks completed
- [ ] All contract tests passing
- [ ] All integration tests passing
- [ ] All unit tests passing (>={{coverage}}% coverage)
- [ ] Code reviewed and approved
- [ ] Constitution compliance verified
- [ ] Performance targets met
- [ ] Documentation updated

{{/each}}

#### Phase Deliverable
- [ ] {{deliverable}} is complete and tested
- [ ] Integration with previous phases validated
- [ ] Deployed to staging environment
- [ ] Acceptance criteria met
- [ ] Ready for next phase

---
{{/each}}

## Next Steps

### After All Tasks Complete

1. **Final Integration Testing**
   - Run complete test suite
   - Verify all use cases work together
   - Performance testing under load

2. **Documentation Review**
   - API documentation complete
   - Architecture diagrams updated
   - Runbooks created

3. **Deployment Preparation**
   - Staging deployment validated
   - Production readiness checklist
   - Rollback plan documented

4. **Handoff**
   - Feature demo
   - Training materials
   - Support documentation

---

*Generated from use-case driven plan*
*TDD ordering applied: Tests → Implementation*
*Parallel execution opportunities marked with [P]*
