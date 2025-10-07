# Code Refactoring: {{target}}

## Refactoring Overview
**Target**: {{target}}
**Refactoring Type**: {{refactoring-type}}
**Scope**: {{scope}}
**Language**: {{language}}
**Estimated Effort**: {{estimated-effort}}
**Risk Level**: {{risk-level}}

## Refactoring Goals

### Primary Objectives
{{#each primary-objectives}}
- {{objective}}
  - **Current State**: {{current-state}}
  - **Desired State**: {{desired-state}}
  - **Success Criteria**: {{success-criteria}}
{{/each}}

### Secondary Objectives
{{#each secondary-objectives}}
- {{objective}}
  - **Benefit**: {{benefit}}
{{/each}}

## Current Code Analysis

### Code Structure
```{{language}}
{{current-code}}
```

### Issues Identified
{{#each issues}}
#### {{issue-name}}
**Category**: {{category}}
**Severity**: {{severity}}

**Description**: {{description}}

**Impact**:
- Maintainability: {{maintainability-impact}}
- Performance: {{performance-impact}}
- Testability: {{testability-impact}}
- Readability: {{readability-impact}}

**Evidence**:
```{{language}}
{{evidence-code}}
```

{{/each}}

### Metrics Before Refactoring
| Metric | Value | Target |
|--------|-------|--------|
| Cyclomatic Complexity | {{complexity-before}} | {{complexity-target}} |
| Lines of Code | {{loc-before}} | {{loc-target}} |
| Function Count | {{function-count-before}} | {{function-count-target}} |
| Duplication | {{duplication-before}}% | {{duplication-target}}% |
| Test Coverage | {{coverage-before}}% | {{coverage-target}}% |
| Coupling | {{coupling-before}} | {{coupling-target}} |
| Cohesion | {{cohesion-before}} | {{cohesion-target}} |

## Design Patterns

{{#each design-patterns}}
### {{pattern-name}} Pattern

#### Pattern Description
{{pattern-description}}

#### When to Use
{{#each use-cases}}
- {{use-case}}
{{/each}}

#### Implementation

**Before (Anti-pattern)**:
```{{language}}
{{before-code}}
```

**Issues**:
{{#each issues}}
- {{issue}}
{{/each}}

**After (Pattern Applied)**:
```{{language}}
{{after-code}}
```

**Benefits**:
{{#each benefits}}
- {{benefit}}
{{/each}}

#### Pattern Components
{{#each components}}
**{{component-name}}**:
```{{language}}
{{component-code}}
```

{{component-description}}

{{/each}}

#### Usage Example
```{{language}}
{{usage-example}}
```

{{/each}}

## Refactoring Techniques

### Extract Method
{{#each extract-method-refactorings}}
#### {{method-name}}

**Before**:
```{{language}}
{{before-code}}
```

**Problems**:
- Method too long ({{line-count}} lines)
- Multiple responsibilities
- Difficult to test
- Poor readability

**After**:
```{{language}}
{{after-code}}
```

**Extracted Methods**:
{{#each extracted-methods}}
```{{language}}
{{method-code}}
```

**Purpose**: {{purpose}}

{{/each}}

**Benefits**:
- Improved readability
- Better testability
- Single responsibility
- Easier to maintain

{{/each}}

### Extract Interface
{{#each extract-interface-refactorings}}
#### {{interface-name}}

**Before**: Concrete dependency
```{{language}}
{{before-code}}
```

**After**: Interface abstraction
```{{language}}
// Interface definition
{{interface-code}}

// Implementation
{{implementation-code}}

// Usage
{{usage-code}}
```

**Benefits**:
- Dependency inversion
- Easier testing (mocking)
- Flexibility to change implementations
- Better separation of concerns

{{/each}}

### Replace Conditional with Polymorphism
{{#each polymorphism-refactorings}}
#### {{refactoring-name}}

**Before**: Complex conditionals
```{{language}}
{{before-code}}
```

**Problems**:
- High cyclomatic complexity
- Difficult to extend
- Violates Open/Closed Principle
- Hard to test all branches

**After**: Polymorphic design
```{{language}}
// Base type/interface
{{base-type-code}}

// Concrete implementations
{{#each implementations}}
{{implementation-code}}

{{/each}}

// Factory or strategy pattern
{{factory-code}}

// Usage
{{usage-code}}
```

**Benefits**:
- Open for extension, closed for modification
- Each class has single responsibility
- Easier to add new types
- Improved testability

{{/each}}

### Introduce Parameter Object
{{#each parameter-object-refactorings}}
#### {{object-name}}

**Before**: Long parameter list
```{{language}}
{{before-code}}
```

**Problems**:
- Too many parameters ({{parameter-count}})
- Difficult to understand
- Hard to maintain
- Error-prone

**After**: Parameter object
```{{language}}
// Parameter object
{{parameter-object-code}}

// Refactored function
{{after-code}}
```

**Benefits**:
- Clearer intent
- Easier to extend
- Better encapsulation
- Reduced coupling

{{/each}}

### Replace Magic Numbers with Constants
{{#each magic-number-refactorings}}
**Before**:
```{{language}}
{{before-code}}
```

**After**:
```{{language}}
{{constants-definition}}

{{after-code}}
```

**Replaced Values**:
{{#each replacements}}
- `{{magic-value}}` → `{{constant-name}}` ({{meaning}})
{{/each}}

{{/each}}

### Decompose Conditional
{{#each conditional-refactorings}}
#### {{function-name}}

**Before**: Complex conditional
```{{language}}
{{before-code}}
```

**After**: Decomposed with helper methods
```{{language}}
{{helper-methods}}

{{after-code}}
```

**Benefits**:
- Self-documenting code
- Easier to understand logic
- Reusable conditions
- Better testability

{{/each}}

### Replace Nested Conditional with Guard Clauses
{{#each guard-clause-refactorings}}
**Before**: Deep nesting
```{{language}}
{{before-code}}
```

**Nesting Level**: {{nesting-level}}

**After**: Guard clauses
```{{language}}
{{after-code}}
```

**Benefits**:
- Reduced nesting
- Fail-fast approach
- Improved readability
- Clearer flow

{{/each}}

## Architectural Refactoring

### Layer Separation
{{#if layer-refactoring}}
#### Before: Layering Violation
```
{{current-architecture}}
```

**Issues**:
{{#each layering-issues}}
- {{issue}}
{{/each}}

#### After: Clean Layer Separation
```
{{refactored-architecture}}
```

**Implementation**:

**Domain Layer**:
```{{language}}
{{domain-layer-code}}
```

**Application Layer**:
```{{language}}
{{application-layer-code}}
```

**Infrastructure Layer**:
```{{language}}
{{infrastructure-layer-code}}
```

**Interface Layer**:
```{{language}}
{{interface-layer-code}}
```

**Benefits**:
- Clear boundaries
- Better testability
- Easier to change
- Domain-centric design

{{/if}}

### Dependency Injection
{{#each dependency-injection-refactorings}}
#### {{component-name}}

**Before**: Hard-coded dependencies
```{{language}}
{{before-code}}
```

**Problems**:
- Tight coupling
- Difficult to test
- Cannot swap implementations
- Violates DIP

**After**: Dependency injection
```{{language}}
// Dependencies as interfaces
{{interfaces-code}}

// Constructor injection
{{constructor-code}}

// Wire dependencies
{{wiring-code}}
```

**Dependency Injection Methods**:
- **Constructor Injection**: {{#if constructor-injection}}✓{{else}}✗{{/if}}
- **Method Injection**: {{#if method-injection}}✓{{else}}✗{{/if}}
- **Property Injection**: {{#if property-injection}}✓{{else}}✗{{/if}}

**Benefits**:
- Loose coupling
- Easy to test (mock dependencies)
- Flexible configuration
- Better separation of concerns

{{/each}}

### Repository Pattern
{{#if repository-refactoring}}
**Before**: Direct database access in business logic
```{{language}}
{{before-repository-code}}
```

**After**: Repository abstraction
```{{language}}
// Repository interface
{{repository-interface-code}}

// Repository implementation
{{repository-implementation-code}}

// Service using repository
{{service-code}}
```

**Benefits**:
- Abstraction over data access
- Easier to test
- Can change database implementation
- Centralized data access logic

{{/if}}

### Service Layer
{{#if service-layer-refactoring}}
**Before**: Business logic in handlers
```{{language}}
{{before-service-code}}
```

**After**: Dedicated service layer
```{{language}}
// Service interface
{{service-interface-code}}

// Service implementation
{{service-implementation-code}}

// Thin handler
{{handler-code}}
```

**Benefits**:
- Business logic reusability
- Better testability
- Clear separation of concerns
- Handler focuses on HTTP concerns

{{/if}}

## Code Organization

### Package Structure
{{#if package-refactoring}}
#### Before
```
{{before-package-structure}}
```

**Issues**:
{{#each package-issues}}
- {{issue}}
{{/each}}

#### After
```
{{after-package-structure}}
```

**Organization Principles**:
{{#each organization-principles}}
- {{principle}}
{{/each}}

**Package Responsibilities**:
{{#each packages}}
**{{package-name}}**:
- {{responsibility}}
- Exports: {{exports}}
- Dependencies: {{dependencies}}
{{/each}}

{{/if}}

### File Organization
{{#each file-refactorings}}
#### {{file-name}}

**Before**: {{before-lines}} lines, multiple concerns

**After**: Split into focused files
{{#each split-files}}
- `{{filename}}` ({{lines}} lines): {{purpose}}
{{/each}}

**Benefits**:
- Easier to navigate
- Single responsibility per file
- Better code discovery
- Reduced merge conflicts

{{/each}}

## Error Handling Refactoring

### Consistent Error Handling
{{#if error-handling-refactoring}}
**Before**: Inconsistent error handling
```{{language}}
{{before-error-code}}
```

**Issues**:
- Inconsistent error types
- Lost context
- Difficult to handle errors properly
- No error wrapping

**After**: Structured error handling
```{{language}}
// Custom error types
{{error-types-code}}

// Error creation helpers
{{error-helpers-code}}

// Error handling in code
{{after-error-code}}
```

**Error Handling Strategy**:
{{#each error-strategies}}
- {{strategy}}
{{/each}}

{{/if}}

## Testing Improvements

### Test Refactoring
{{#each test-refactorings}}
#### {{test-name}}

**Before**: {{test-issues}}
```{{language}}
{{before-test-code}}
```

**After**: Improved test
```{{language}}
{{after-test-code}}
```

**Improvements**:
{{#each improvements}}
- {{improvement}}
{{/each}}

{{/each}}

### Test Helpers
```{{language}}
{{#each test-helpers}}
// {{helper-name}}: {{purpose}}
{{helper-code}}

{{/each}}
```

## Refactoring Steps

### Step-by-Step Plan
{{#each refactoring-steps}}
#### Step {{step-number}}: {{step-name}}
**Objective**: {{objective}}
**Risk**: {{risk}}
**Duration**: {{duration}}

**Actions**:
{{#each actions}}
{{order}}. {{action}}
{{/each}}

**Validation**:
{{#each validation-steps}}
- {{validation}}
{{/each}}

**Rollback Plan**:
{{rollback-plan}}

{{/each}}

### Migration Strategy
{{#if migration-required}}
**Migration Type**: {{migration-type}}

**Phases**:
{{#each migration-phases}}
#### Phase {{phase-number}}: {{phase-name}}
**Duration**: {{duration}}
**Risk**: {{risk}}

**Steps**:
{{#each steps}}
{{order}}. {{step}}
{{/each}}

**Success Criteria**:
{{#each criteria}}
- {{criterion}}
{{/each}}

{{/each}}

**Backwards Compatibility**:
{{backwards-compatibility-strategy}}

{{/if}}

## Testing Strategy

### Pre-Refactoring Tests
```{{language}}
{{#each pre-refactoring-tests}}
// {{test-name}}: Ensure current behavior is captured
{{test-code}}

{{/each}}
```

### Refactoring Validation
{{#each validation-tests}}
**{{test-category}}**:
{{#each tests}}
- [ ] {{test-name}}: {{test-description}}
{{/each}}
{{/each}}

### Regression Testing
```bash
# Run full test suite
{{test-command}}

# Expected results:
# - All existing tests pass
# - Coverage maintained or improved: {{coverage-before}}% → {{coverage-after}}%
# - No new failures
```

## Metrics After Refactoring

### Improvement Metrics
| Metric | Before | After | Improvement |
|--------|--------|-------|-------------|
| Cyclomatic Complexity | {{complexity-before}} | {{complexity-after}} | {{complexity-improvement}}% |
| Lines of Code | {{loc-before}} | {{loc-after}} | {{loc-improvement}}% |
| Function Count | {{function-count-before}} | {{function-count-after}} | {{function-count-improvement}}% |
| Duplication | {{duplication-before}}% | {{duplication-after}}% | {{duplication-improvement}}% |
| Test Coverage | {{coverage-before}}% | {{coverage-after}}% | {{coverage-improvement}}% |
| Coupling | {{coupling-before}} | {{coupling-after}} | {{coupling-improvement}}% |
| Cohesion | {{cohesion-before}} | {{cohesion-after}} | {{cohesion-improvement}}% |
| Maintainability Index | {{maintainability-before}} | {{maintainability-after}} | {{maintainability-improvement}}% |

### Quality Improvements
{{#each quality-improvements}}
- {{improvement}}: {{before}} → {{after}}
{{/each}}

## Risks and Mitigation

### Identified Risks
{{#each risks}}
#### {{risk-name}}
**Probability**: {{probability}}
**Impact**: {{impact}}
**Risk Level**: {{risk-level}}

**Description**: {{description}}

**Mitigation Strategy**:
{{#each mitigation-steps}}
- {{step}}
{{/each}}

**Contingency Plan**:
{{contingency-plan}}

{{/each}}

## Documentation Updates

### Code Documentation
{{#each documentation-updates}}
- [ ] {{file}}: {{update-description}}
{{/each}}

### Architecture Documentation
- [ ] Update architecture diagrams
- [ ] Update component interactions
- [ ] Update data flow diagrams
- [ ] Update deployment diagrams

### Developer Guide
- [ ] Update setup instructions
- [ ] Update coding guidelines
- [ ] Update contribution guide
- [ ] Add migration guide

## Deployment Plan

### Deployment Strategy
**Strategy**: {{deployment-strategy}}

**Phases**:
{{#each deployment-phases}}
#### Phase {{phase-number}}: {{phase-name}}
**Target**: {{target-environment}}
**Date**: {{deployment-date}}

**Pre-deployment**:
{{#each pre-deployment-steps}}
- {{step}}
{{/each}}

**Deployment**:
{{#each deployment-steps}}
- {{step}}
{{/each}}

**Post-deployment**:
{{#each post-deployment-steps}}
- {{step}}
{{/each}}

**Monitoring**:
{{#each monitoring-points}}
- {{metric}}: {{threshold}}
{{/each}}

**Rollback Criteria**:
{{#each rollback-criteria}}
- {{criterion}}
{{/each}}

{{/each}}

## Success Criteria

### Technical Success Criteria
{{#each technical-criteria}}
- [ ] {{criterion}}
  - **Measurement**: {{measurement}}
  - **Target**: {{target}}
{{/each}}

### Business Success Criteria
{{#each business-criteria}}
- [ ] {{criterion}}
  - **Measurement**: {{measurement}}
  - **Target**: {{target}}
{{/each}}

## Follow-up Actions

### Immediate Actions
{{#each immediate-actions}}
- [ ] {{action}} (Owner: {{owner}}, Due: {{due-date}})
{{/each}}

### Future Improvements
{{#each future-improvements}}
- [ ] {{improvement}}
  - **Benefit**: {{benefit}}
  - **Effort**: {{effort}}
  - **Priority**: {{priority}}
{{/each}}

## Lessons Learned

### What Went Well
{{#each successes}}
- {{success}}
{{/each}}

### What Could Be Improved
{{#each improvements}}
- {{improvement}}
{{/each}}

### Recommendations for Future Refactorings
{{#each recommendations}}
- {{recommendation}}
{{/each}}
