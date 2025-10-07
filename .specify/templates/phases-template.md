# Implementation Phases: {{feature-name}}

**Feature Branch**: {{branch}}
**Generated**: {{date}}
**Total Phases**: {{phase-count}}

## Phase Strategy

### Approach
- **Incremental Delivery**: Each phase delivers working, testable functionality
- **TDD Driven**: Tests written before implementation in each phase
- **Small Batches**: Prefer smaller phases with quick feedback cycles
- **Independent Deployment**: Phases are independently deployable where possible

### Success Criteria per Phase
1. All use cases in phase have passing tests
2. Integration tests validate end-to-end flows
3. Performance targets met (if applicable)
4. Code reviewed and approved
5. Documentation updated
6. Ready for deployment

---

## Phase Overview

| Phase | Name | Use Cases | Duration | Dependencies | Status |
|-------|------|-----------|----------|--------------|--------|
{{#each phases}}
| {{number}} | {{name}} | {{use-case-count}} | {{duration}} | {{#if dependencies}}Phase {{dependencies}}{{else}}None{{/if}} | {{status}} |
{{/each}}

### Timeline Visualization
```
{{#each phases}}
Phase {{number}}: {{name}} [{{duration}}]
{{#if dependencies}}  ↓ (depends on Phase {{dependencies}}){{/if}}
{{/each}}

Total Estimated Duration: {{total-duration}}
```

---

## Detailed Phase Plans

{{#each phases}}
### Phase {{number}}: {{name}}

#### Goal
{{goal}}

#### Business Value
{{business-value}}

#### Deliverables
{{#each deliverables}}
- **{{name}}**: {{description}}
  - Type: {{type}}
  - Owner: {{owner}}
  - Acceptance: {{acceptance-criteria}}
{{/each}}

---

#### Use Cases in This Phase

{{#each use-cases}}
##### {{id}}: {{name}}
- **Priority**: {{priority}}
- **Complexity**: {{complexity}}
- **Effort**: {{effort}}
- **Acceptance Criteria Count**: {{ac-count}}
- **Design Artifacts**: {{artifact-count}}
{{/each}}

**Total Use Cases**: {{use-case-count}}
**Total Acceptance Criteria**: {{total-ac}}

---

#### Components to Implement

| Component | Type | Shared | Dependencies | Estimated Lines |
|-----------|------|--------|--------------|-----------------|
{{#each components}}
| {{name}} | {{type}} | {{#if shared}}Yes ({{shared-with}}){{else}}No{{/if}} | {{dependencies}} | {{estimated-loc}} |
{{/each}}

**Total Components**: {{component-count}}
**Shared Components**: {{shared-count}}

---

#### Testing Strategy

##### Contract Tests
{{#each contract-tests}}
- **{{name}}**
  - Type: {{type}}
  - Validates: {{validates}}
  - Initial State: FAILING (TDD)
  - Location: `{{file-path}}`
{{/each}}

##### Integration Tests
{{#each integration-tests}}
- **{{name}}**
  - Use Case: {{use-case-id}}
  - Scenario: {{scenario}}
  - Setup Requirements: {{setup}}
  - Initial State: FAILING (TDD)
  - Location: `{{file-path}}`
{{/each}}

##### Unit Tests
- Estimated Unit Tests: {{unit-test-count}}
- Coverage Target: {{coverage-target}}%
- Written during component implementation

##### Performance Tests (if applicable)
{{#if performance-tests}}
{{#each performance-tests}}
- **{{name}}**: {{target}}
  - Scenario: {{scenario}}
  - Success Criteria: {{criteria}}
{{/each}}
{{/if}}

**Total Tests in Phase**: {{total-test-count}}

---

#### Implementation Order (TDD)

{{#each implementation-steps}}
{{step}}. **{{task}}**
   - Type: {{type}}
   - Reason: {{rationale}}
   - Output: {{output}}
   - Estimated Effort: {{effort}}
   {{#if can-parallelize}}
   - 🔀 **Can parallelize with step {{parallel-with}}**
   {{/if}}
{{/each}}

---

#### Parallel Execution Tracks

{{#if parallel-tracks}}
##### Track A: {{track-a-name}}
{{#each track-a-tasks}}
- {{task}}
{{/each}}

##### Track B: {{track-b-name}}
{{#each track-b-tasks}}
- {{task}}
{{/each}}

**Synchronization Point**: {{sync-point}}
**Estimated Time Savings**: {{time-savings}}

{{else}}
⚠️ Sequential execution required (no parallelization opportunities)
{{/if}}

---

#### Dependencies

##### External Dependencies
{{#if external-dependencies}}
{{#each external-dependencies}}
- **{{name}}**: {{description}}
  - Type: {{type}}
  - Availability: {{availability}}
  - Risk: {{risk-level}}
  - Mitigation: {{mitigation}}
{{/each}}
{{else}}
✅ No external dependencies
{{/if}}

##### Phase Dependencies
{{#if phase-dependencies}}
**Requires Completion of**:
{{#each phase-dependencies}}
- Phase {{phase-number}}: {{phase-name}}
  - Reason: {{reason}}
  - Deliverable Needed: {{deliverable}}
{{/each}}

**Enables**:
{{#each enables}}
- Phase {{phase-number}}: {{phase-name}}
  - Benefit: {{benefit}}
{{/each}}
{{else}}
✅ Independent phase (no dependencies)
{{/if}}

---

#### Risks and Mitigation

{{#each risks}}
##### {{category}}: {{title}}
- **Description**: {{description}}
- **Probability**: {{probability}}
- **Impact**: {{impact}}
- **Risk Score**: {{score}}
- **Mitigation**: {{mitigation-strategy}}
- **Contingency**: {{contingency-plan}}
- **Owner**: {{owner}}
{{/each}}

**Highest Risk**: {{highest-risk}}
**Overall Phase Risk**: {{phase-risk-level}}

---

#### Acceptance Criteria for Phase {{number}}

{{#each phase-acceptance}}
- [ ] {{criterion}}
  - **Verified By**: {{verification-method}}
  - **Success Metric**: {{metric}}
{{/each}}

---

#### Definition of Done

{{#each dod}}
- [ ] {{criterion}}
{{/each}}

##### Automated Checks
```bash
# All tests pass
make test-phase-{{number}}

# Performance benchmarks met
make benchmark-phase-{{number}}

# Code quality gates passed
make quality-check-phase-{{number}}

# Integration tests pass
make integration-test-phase-{{number}}
```

---

#### Deployment Strategy

**Deployment Type**: {{deployment-type}}

{{#if deployment-type == "incremental"}}
##### Incremental Deployment Steps
{{#each deployment-steps}}
{{step}}. {{action}}
   - Validation: {{validation}}
   - Rollback Trigger: {{rollback-trigger}}
{{/each}}

##### Feature Flags
{{#each feature-flags}}
- `{{flag-name}}`: {{description}}
  - Default: {{default-value}}
  - Rollout: {{rollout-strategy}}
{{/each}}
{{/if}}

{{#if deployment-type == "all-at-once"}}
##### All-at-Once Deployment
- **Readiness**: {{readiness-criteria}}
- **Rollback Plan**: {{rollback-plan}}
- **Monitoring**: {{monitoring-strategy}}
{{/if}}

---

#### Monitoring and Observability

##### Metrics to Track
{{#each metrics}}
- **{{name}}**: {{description}}
  - Target: {{target}}
  - Alert Threshold: {{threshold}}
  - Dashboard: {{dashboard-link}}
{{/each}}

##### Logging
- **Log Level**: {{log-level}}
- **Key Events**: {{#each log-events}}{{event}}{{/each}}
- **Trace IDs**: {{trace-strategy}}

##### Alerts
{{#each alerts}}
- **{{name}}**: {{condition}}
  - Severity: {{severity}}
  - Action: {{action}}
  - Owner: {{owner}}
{{/each}}

---

#### Estimated Effort

| Category | Effort |
|----------|--------|
| Design & Planning | {{design-effort}} |
| Test Writing | {{test-effort}} |
| Implementation | {{implementation-effort}} |
| Code Review | {{review-effort}} |
| Testing & QA | {{qa-effort}} |
| Documentation | {{doc-effort}} |
| **Total** | **{{total-effort}}** |

**Team Size**: {{team-size}}
**Estimated Calendar Duration**: {{calendar-duration}}

---

#### Progress Tracking

##### Use Case Completion
{{#each use-cases}}
- [ ] {{id}}: {{name}}
  - [ ] Design artifacts created
  - [ ] Contract tests written (failing)
  - [ ] Integration tests written (failing)
  - [ ] Components implemented
  - [ ] Unit tests passing
  - [ ] Integration tests passing
  - [ ] Code reviewed
  - [ ] Performance validated
{{/each}}

##### Component Completion
{{#each components}}
- [ ] {{name}}
  - [ ] Interface defined
  - [ ] Tests written
  - [ ] Implementation complete
  - [ ] Tests passing
  - [ ] Reviewed
{{/each}}

##### Overall Phase Progress
- [ ] All contract tests written
- [ ] All integration tests written
- [ ] All components implemented
- [ ] All tests passing (100%)
- [ ] Code coverage ≥ {{coverage-target}}%
- [ ] Performance targets met
- [ ] Security review passed
- [ ] Documentation updated
- [ ] Deployed to staging
- [ ] Phase acceptance criteria met
- [ ] Ready for next phase

**Status**: {{status}}
**Completion**: {{completion-percentage}}%

---
{{/each}}

## Cross-Phase Concerns

### Shared Components Schedule
{{#each shared-components}}
#### {{name}}
- **Type**: {{type}}
- **Used By Phases**: {{#each phases}}{{number}}{{/each}}
- **Implementation Phase**: {{implementation-phase}}
- **Rationale**: {{rationale}}
- **Owner**: {{owner}}
{{/each}}

### Integration Points
{{#each integration-points}}
#### {{name}}
- **Between Phases**: {{phase-1}} ↔ {{phase-2}}
- **Type**: {{type}}
- **Contract**: {{contract-definition}}
- **Validation**: {{validation-method}}
{{/each}}

### Technical Debt and Refactoring
{{#each tech-debt}}
#### {{category}}
- **Introduced in Phase**: {{phase}}
- **Impact**: {{impact}}
- **Refactoring Plan**: {{plan}}
- **Target Phase**: {{target-phase}}
{{/each}}

## Summary Statistics

- **Total Phases**: {{total-phases}}
- **Total Use Cases**: {{total-use-cases}}
- **Total Components**: {{total-components}}
- **Total Tests**: {{total-tests}}
- **Total Effort**: {{total-effort}}
- **Estimated Duration**: {{total-duration}}
- **Parallel Tracks**: {{parallel-track-count}}
- **Dependencies**: {{dependency-count}}
- **Risks**: {{risk-count}} ({{high-risk-count}} high, {{medium-risk-count}} medium, {{low-risk-count}} low)

## Next Steps

1. Review and approve phase breakdown
2. Assign ownership for each phase
3. Set up project tracking (issues, tasks, milestones)
4. Generate detailed task list with `/tasks` command
5. Begin Phase 1 implementation

---

*This document guides incremental feature delivery with testable milestones*
