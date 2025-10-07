# Component Catalog: {{feature-name}}

**Feature Branch**: {{branch}}
**Generated**: {{date}}
**Total Components**: {{component-count}}

## Overview

This document catalogs all components required for {{feature-name}}, their relationships, and mapping to use cases and phases.

## Component Summary

| Component | Type | Layer | Use Cases | Phase | Shared | Status |
|-----------|------|-------|-----------|-------|--------|--------|
{{#each components}}
| {{name}} | {{type}} | {{layer}} | {{use-case-count}} | {{phase}} | {{#if shared}}✓{{/if}} | {{status}} |
{{/each}}

---

## Component Details

{{#each components}}
### {{id}}: {{name}}

#### Overview
**Type**: {{type}}
**Layer**: {{layer}}
**Package**: `{{package-path}}`
**Implementation Phase**: {{phase}}

#### Purpose
{{purpose}}

#### Responsibilities
{{#each responsibilities}}
- {{responsibility}}
{{/each}}

#### Use Cases
{{#each use-cases}}
- **{{id}}**: {{name}}
  - Role: {{role-in-use-case}}
{{/each}}

---

#### Interface Definition

```{{language}}
{{#if language == "go"}}
// {{name}} {{description}}
type {{name}} interface {
    {{#each methods}}
    // {{description}}
    {{signature}}
    {{/each}}
}
{{/if}}
```

#### Dependencies

**Depends On**:
{{#each dependencies}}
- **{{component-name}}**: {{reason}}
  - Type: {{dependency-type}}
  - Required: {{#if required}}Yes{{else}}No{{/if}}
{{/each}}

**Used By**:
{{#each used-by}}
- **{{component-name}}**: {{usage-context}}
{{/each}}

---

#### Data Access

{{#if data-entities}}
**Entities**:
{{#each data-entities}}
- **{{entity-name}}**: {{operations}}
{{/each}}
{{/if}}

{{#if repositories}}
**Repositories**:
{{#each repositories}}
- `{{repository-name}}`: {{operations}}
{{/each}}
{{/if}}

{{#if external-data}}
**External Data Sources**:
{{#each external-data}}
- **{{source}}**: {{access-pattern}}
{{/each}}
{{/if}}

---

#### Events

{{#if events-published}}
**Publishes**:
{{#each events-published}}
- **{{event-name}}**: {{trigger-condition}}
  - Subject: `{{subject}}`
  - Payload: {{payload-schema}}
{{/each}}
{{/if}}

{{#if events-consumed}}
**Consumes**:
{{#each events-consumed}}
- **{{event-name}}**: {{handling-behavior}}
  - Subject: `{{subject}}`
  - Handler: `{{handler-method}}`
{{/each}}
{{/if}}

---

#### Configuration

{{#if configuration}}
{{#each configuration}}
**{{key}}**: {{value}}
- Type: {{type}}
- Default: {{default}}
- Required: {{#if required}}Yes{{else}}No{{/if}}
- Description: {{description}}
{{/each}}
{{/if}}

---

#### Error Handling

{{#each error-cases}}
**{{error-type}}**: {{description}}
- Detection: {{detection-method}}
- Response: {{response-action}}
- Recovery: {{recovery-strategy}}
- User Impact: {{user-impact}}
{{/each}}

---

#### Testing Strategy

##### Unit Tests
- **Location**: `{{unit-test-path}}`
- **Coverage Target**: {{coverage-target}}%
- **Key Scenarios**:
{{#each unit-test-scenarios}}
  - {{scenario}}
{{/each}}

##### Integration Tests
{{#if integration-tests}}
- **Location**: `{{integration-test-path}}`
- **Dependencies**: {{test-dependencies}}
- **Scenarios**:
{{#each integration-test-scenarios}}
  - {{scenario}}
{{/each}}
{{/if}}

##### Contract Tests (if applicable)
{{#if contract-tests}}
- **Location**: `{{contract-test-path}}`
- **Validates**: {{validates}}
{{/if}}

---

#### Performance Considerations

{{#if performance-requirements}}
**Requirements**:
{{#each performance-requirements}}
- {{metric}}: {{target}}
{{/each}}

**Optimization Strategies**:
{{#each optimizations}}
- {{strategy}}: {{description}}
{{/each}}
{{/if}}

---

#### Security Considerations

{{#if security-requirements}}
{{#each security-requirements}}
- **{{category}}**: {{requirement}}
  - Implementation: {{implementation}}
  - Validation: {{validation-method}}
{{/each}}
{{/if}}

---

#### Implementation Notes

{{#if implementation-notes}}
{{#each implementation-notes}}
- {{note}}
{{/each}}
{{/if}}

**Estimated Complexity**: {{complexity}}
**Estimated LoC**: {{estimated-loc}}
**Estimated Effort**: {{estimated-effort}}

---

#### Status Tracking

- [ ] Interface defined
- [ ] Dependencies identified
- [ ] Test plan created
- [ ] Contract tests written (if applicable)
- [ ] Unit tests written
- [ ] Implementation complete
- [ ] Unit tests passing
- [ ] Integration tests passing (if applicable)
- [ ] Code reviewed
- [ ] Performance validated
- [ ] Security reviewed
- [ ] Documentation complete
- [ ] Deployed

**Current Status**: {{status}}
**Owner**: {{owner}}
**Last Updated**: {{last-updated}}

---
{{/each}}

## Component Architecture

### Layer Organization

```
┌─────────────────────────────────────────┐
│         Presentation Layer              │
│  {{#each presentation-components}}{{name}}{{/each}}
└─────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────┐
│         Application Layer               │
│  {{#each application-components}}{{name}}{{/each}}
└─────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────┐
│           Domain Layer                  │
│  {{#each domain-components}}{{name}}{{/each}}
└─────────────────────────────────────────┘
                    ↓
┌─────────────────────────────────────────┐
│       Infrastructure Layer              │
│  {{#each infrastructure-components}}{{name}}{{/each}}
└─────────────────────────────────────────┘
```

### Dependency Graph

```mermaid
graph TD
{{#each dependencies}}
    {{from}}[{{from-name}}] --> {{to}}[{{to-name}}]
{{/each}}
```

### Component Interactions by Use Case

{{#each use-cases}}
#### {{id}}: {{name}}

```mermaid
sequenceDiagram
{{#each interactions}}
    {{from}} ->> {{to}}: {{message}}
    {{#if response}}
    {{to}} -->> {{from}}: {{response}}
    {{/if}}
{{/each}}
```
{{/each}}

---

## Shared Components

Components used across multiple use cases or phases:

{{#each shared-components}}
### {{name}}

**Shared Across**:
{{#each use-cases}}
- Use Case {{id}}: {{usage-description}}
{{/each}}

**Shared Across Phases**:
{{#each phases}}
- Phase {{number}}: {{usage-in-phase}}
{{/each}}

**Rationale for Sharing**: {{sharing-rationale}}

**Implementation Priority**: {{priority}}

**Coordination Required**:
{{#each coordination}}
- {{requirement}}
{{/each}}

**Risk of Sharing**: {{risk-level}}
- Mitigation: {{mitigation-strategy}}

{{/each}}

---

## Component Groups by Type

### Data Components (Models, Repositories)
{{#each data-components}}
- **{{name}}**: {{description}}
  - Entities: {{entity-count}}
  - Repositories: {{repository-count}}
{{/each}}

### Service Components (Business Logic)
{{#each service-components}}
- **{{name}}**: {{description}}
  - Methods: {{method-count}}
  - Dependencies: {{dependency-count}}
{{/each}}

### API Components (Controllers, Handlers)
{{#each api-components}}
- **{{name}}**: {{description}}
  - Endpoints: {{endpoint-count}}
  - Middlewares: {{middleware-count}}
{{/each}}

### Event Components (Publishers, Subscribers)
{{#each event-components}}
- **{{name}}**: {{description}}
  - Publishes: {{publish-count}} events
  - Subscribes: {{subscribe-count}} events
{{/each}}

### Integration Components (Adapters, Clients)
{{#each integration-components}}
- **{{name}}**: {{description}}
  - External Systems: {{system-count}}
  - Protocols: {{protocols}}
{{/each}}

---

## Implementation Order

### Build Order (Respecting Dependencies)

{{#each build-order}}
**Step {{@index}}**: {{step-name}}
- Components: {{#each components}}{{name}}{{/each}}
- Rationale: {{rationale}}
- Can Parallelize: {{#if can-parallel}}Yes{{else}}No{{/if}}
- Estimated Effort: {{effort}}
{{/each}}

### Critical Path Components

{{#each critical-path}}
**{{name}}**
- Required By: {{#each blockers}}{{component-name}}{{/each}}
- Impact if Delayed: {{delay-impact}}
- Priority: CRITICAL
{{/each}}

---

## Quality Metrics

### Code Quality Targets

| Metric | Target | Current |
|--------|--------|---------|
| Test Coverage | {{coverage-target}}% | {{current-coverage}}% |
| Cyclomatic Complexity | < {{complexity-limit}} | {{current-complexity}} |
| Code Duplication | < {{duplication-limit}}% | {{current-duplication}}% |
| Technical Debt | < {{debt-limit}} days | {{current-debt}} days |

### Performance Targets

{{#each performance-targets}}
| {{component-name}} | {{metric}} | Target | Current |
|--------------------|-----------|--------|---------|
{{#each targets}}
| {{component}} | {{metric-name}} | {{target}} | {{current}} |
{{/each}}
{{/each}}

---

## Risk Assessment

### Component Risks

{{#each component-risks}}
**{{component-name}}**: {{risk-description}}
- **Probability**: {{probability}}
- **Impact**: {{impact}}
- **Mitigation**: {{mitigation}}
- **Owner**: {{risk-owner}}
{{/each}}

### Integration Risks

{{#each integration-risks}}
**{{from}} → {{to}}**: {{risk-description}}
- **Impact**: {{impact}}
- **Mitigation**: {{mitigation}}
{{/each}}

---

## Documentation Requirements

{{#each components}}
### {{name}}
- [ ] Interface documentation
- [ ] Implementation guide
- [ ] API documentation (if applicable)
- [ ] Configuration guide
- [ ] Troubleshooting guide
- [ ] Examples and usage patterns
{{/each}}

---

## Progress Summary

**Components**:
- Total: {{total-components}}
- Complete: {{complete-components}}
- In Progress: {{in-progress-components}}
- Not Started: {{not-started-components}}

**By Phase**:
{{#each phases}}
- Phase {{number}}: {{complete-count}}/{{total-count}} complete
{{/each}}

**Overall Completion**: {{completion-percentage}}%

---

*This catalog is used to generate implementation tasks and track component development*
