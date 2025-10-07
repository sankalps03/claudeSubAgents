# Use Cases: {{feature-name}}

**Feature Branch**: {{branch}}
**Generated**: {{date}}
**Source**: {{spec-file}}

## Overview

This document defines all end-to-end use cases for the {{feature-name}} feature. Each use case represents a complete user journey from start to finish, with testable acceptance criteria.

## Use Case Index

| ID | Use Case | Actor | Priority | Dependencies | Phase |
|----|----------|-------|----------|--------------|-------|
{{#each use-cases}}
| {{id}} | {{name}} | {{actor}} | {{priority}} | {{dependencies}} | {{phase}} |
{{/each}}

---

## Use Case Details

{{#each use-cases}}
### {{id}}: {{name}}

#### Overview
**Primary Actor**: {{primary-actor}}
**Goal**: {{goal}}
**Priority**: {{priority}}
**Complexity**: {{complexity}}
**Estimated Effort**: {{effort}}

#### Stakeholders and Interests
{{#each stakeholders}}
- **{{name}}**: {{interest}}
{{/each}}

#### Preconditions
{{#each preconditions}}
- {{description}}
{{/each}}

#### Minimal Guarantees (what system promises even if use case fails)
{{#each minimal-guarantees}}
- {{guarantee}}
{{/each}}

#### Success Guarantees (what system promises on successful completion)
{{#each success-guarantees}}
- {{guarantee}}
{{/each}}

---

#### Main Success Scenario (Happy Path)

{{#each main-scenario}}
{{step}}. **{{actor}}**: {{action}}
   {{#if system-response}}
   → **System**: {{system-response}}
   {{/if}}
{{/each}}

---

#### Extensions (Alternative Flows)

{{#each extensions}}
##### {{id}}: {{name}}
**Trigger**: {{trigger}}
**At Step**: {{at-step}}

{{#each steps}}
{{substep}}. {{action}}
{{/each}}

**Outcome**: {{outcome}}
{{/each}}

---

#### Error Handling

{{#each error-cases}}
##### Error {{id}}: {{error-name}}
**Condition**: {{condition}}
**At Step**: {{at-step}}
**System Response**: {{response}}
**Recovery**: {{recovery-action}}
**User Impact**: {{user-impact}}
{{/each}}

---

#### Special Requirements

{{#if performance-requirements}}
##### Performance
{{#each performance-requirements}}
- {{requirement}}: {{target}}
{{/each}}
{{/if}}

{{#if security-requirements}}
##### Security
{{#each security-requirements}}
- {{requirement}}
{{/each}}
{{/if}}

{{#if usability-requirements}}
##### Usability
{{#each usability-requirements}}
- {{requirement}}
{{/each}}
{{/if}}

---

#### Technology and Data Variations

{{#if data-variations}}
##### Data Variations
{{#each data-variations}}
- **{{scenario}}**: {{handling}}
{{/each}}
{{/if}}

{{#if technology-variations}}
##### Technology Variations
{{#each technology-variations}}
- **{{platform}}**: {{specific-behavior}}
{{/each}}
{{/if}}

---

#### Frequency of Occurrence
**Expected Frequency**: {{frequency}}
**Peak Load**: {{peak-load}}
**Concurrent Users**: {{concurrent-users}}

---

#### Acceptance Criteria (Testable)

{{#each acceptance-criteria}}
- [ ] **AC-{{@index}}**: {{criterion}}
  - **Test Method**: {{test-method}}
  - **Success Metric**: {{success-metric}}
{{/each}}

---

#### Related Use Cases

{{#if extends}}
**Extends**: {{#each extends}}{{use-case-id}}{{/each}}
{{/if}}

{{#if included-by}}
**Included By**: {{#each included-by}}{{use-case-id}}{{/each}}
{{/if}}

{{#if generalizes}}
**Generalizes**: {{#each generalizes}}{{use-case-id}}{{/each}}
{{/if}}

---

#### Design Artifacts Required

- [ ] Data Model (entities, repositories)
- [ ] API Contracts (endpoints, schemas)
- [ ] Service Design (business logic layers)
{{#if events}}
- [ ] Event Flows (publish/subscribe)
{{/if}}
{{#if integrations}}
- [ ] Integration Design (external systems)
{{/if}}

**Artifact Location**: `specs/{{feature-id}}/{{id}}/`

---

#### Questions and Clarifications

{{#if clarifications}}
{{#each clarifications}}
**Q{{@index}}**: {{question}}
- **Category**: {{category}}
- **Impact**: {{impact}}
- **Status**: {{status}}
{{#if answer}}
- **Answer**: {{answer}}
{{/if}}
{{/each}}
{{else}}
✅ No open questions
{{/if}}

---
{{/each}}

## Use Case Relationships

### Dependency Graph
```mermaid
graph TD
{{#each dependencies}}
    {{from}}[{{from-name}}] --> {{to}}[{{to-name}}]
{{/each}}
```

### Include/Extend Relationships
```mermaid
graph LR
{{#each relationships}}
    {{from}}[{{from-name}}] {{relation-type}} {{to}}[{{to-name}}]
{{/each}}
```

## Use Case Prioritization

### MoSCoW Prioritization
**Must Have** (MVP):
{{#each must-have}}
- {{id}}: {{name}}
{{/each}}

**Should Have** (v1.1):
{{#each should-have}}
- {{id}}: {{name}}
{{/each}}

**Could Have** (Future):
{{#each could-have}}
- {{id}}: {{name}}
{{/each}}

**Won't Have** (Out of Scope):
{{#each wont-have}}
- {{id}}: {{name}} - Reason: {{reason}}
{{/each}}

### Value vs. Complexity Matrix
```
High Value │ {{high-value-low-complexity}} │ {{high-value-high-complexity}}
Low Value  │ {{low-value-low-complexity}}  │ {{low-value-high-complexity}}
           └─────────────────────────────────────────────────────
             Low Complexity                  High Complexity
```

## Implementation Notes

### Phase Assignment Rationale
{{#each phases}}
**Phase {{number}}**: {{name}}
{{#each use-cases}}
- {{id}}: {{reason-for-phase}}
{{/each}}
{{/each}}

### Shared Components Identified
{{#each shared-components}}
- **{{component-name}}**: Used by {{#each use-cases}}{{id}}{{/each}}
  - Rationale: {{why-shared}}
  - Implementation Priority: {{priority}}
{{/each}}

### Testing Strategy Summary
- **Total Use Cases**: {{total-count}}
- **Contract Tests Required**: {{contract-test-count}}
- **Integration Tests Required**: {{integration-test-count}}
- **Performance Tests Required**: {{performance-test-count}}
- **Test Coverage Target**: {{coverage-target}}%

---

## Validation Checklist

- [ ] All use cases have unique IDs
- [ ] All use cases have defined actors and goals
- [ ] All main scenarios are complete (start to finish)
- [ ] All error cases have recovery paths
- [ ] All acceptance criteria are testable
- [ ] All dependencies are identified
- [ ] All special requirements are captured
- [ ] All use cases map to phases
- [ ] No use case violates constitution
- [ ] All clarifications have been addressed

---

*This document serves as input for design agents and phase planning*
