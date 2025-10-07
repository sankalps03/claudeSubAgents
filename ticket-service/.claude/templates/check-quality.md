# Code Quality Analysis: {{target}}

## Quality Analysis Overview
**Target**: {{target}}
**Scope**: {{scope}}
**Language**: {{language}}
**Analysis Date**: {{analysis-date}}
**Quality Score**: {{quality-score}}/100

## Code Metrics

### Complexity Metrics
| Metric | Value | Threshold | Status |
|--------|-------|-----------|--------|
| Cyclomatic Complexity | {{cyclomatic-complexity}} | {{cc-threshold}} | {{cc-status}} |
| Cognitive Complexity | {{cognitive-complexity}} | {{cog-threshold}} | {{cog-status}} |
| Lines of Code (LOC) | {{loc}} | {{loc-threshold}} | {{loc-status}} |
| Comment Ratio | {{comment-ratio}}% | {{comment-threshold}}% | {{comment-status}} |
| Function Count | {{function-count}} | {{func-threshold}} | {{func-status}} |
| Average Function Length | {{avg-func-length}} | {{func-length-threshold}} | {{func-length-status}} |
| Max Nesting Depth | {{max-nesting}} | {{nesting-threshold}} | {{nesting-status}} |

### Maintainability Index
```
Maintainability Index: {{maintainability-index}}/100

Calculation:
MI = 171 - 5.2 × ln(HV) - 0.23 × CC - 16.2 × ln(LOC)

Where:
- HV (Halstead Volume): {{halstead-volume}}
- CC (Cyclomatic Complexity): {{cyclomatic-complexity}}
- LOC (Lines of Code): {{loc}}

Rating:
{{#if maintainability-index >= 85}}✓ Excellent (85-100): Easy to maintain{{/if}}
{{#if maintainability-index >= 65 && maintainability-index < 85}}⚠ Good (65-84): Moderately maintainable{{/if}}
{{#if maintainability-index >= 20 && maintainability-index < 65}}⚠ Moderate (20-64): Difficult to maintain{{/if}}
{{#if maintainability-index < 20}}✗ Poor (0-19): Very difficult to maintain{{/if}}
```

### Code Coverage
```
Overall Coverage: {{overall-coverage}}%

By Type:
- Line Coverage:     {{line-coverage}}% {{#if line-coverage >= 80}}✓{{else}}✗{{/if}}
- Branch Coverage:   {{branch-coverage}}% {{#if branch-coverage >= 75}}✓{{else}}✗{{/if}}
- Function Coverage: {{function-coverage}}% {{#if function-coverage >= 90}}✓{{else}}✗{{/if}}

Critical Paths:
{{#each critical-paths}}
- {{path}}: {{coverage}}% {{#if coverage >= 100}}✓{{else}}✗{{/if}}
{{/each}}

Uncovered Areas:
{{#each uncovered-areas}}
- {{file}}:{{line-start}}-{{line-end}}: {{description}}
{{/each}}
```

## Code Quality Issues

{{#if language == "go"}}
### Go-Specific Issues

#### golangci-lint Results
```bash
Total Issues: {{total-issues}}
By Severity:
- Error:   {{error-count}}
- Warning: {{warning-count}}
- Info:    {{info-count}}
```

{{#each linter-issues}}
#### {{linter-name}} ({{issue-count}} issues)
```
{{#each issues}}
{{file}}:{{line}}:{{column}} - {{severity}}: {{message}}
{{/each}}
```

**Fix Recommendation**:
{{fix-recommendation}}

{{/each}}

#### Common Go Antipatterns Detected
{{#each go-antipatterns}}
##### {{pattern-name}}
**Location**: {{location}}
**Description**: {{description}}

**Current Code**:
```go
{{current-code}}
```

**Recommended Fix**:
```go
{{recommended-code}}
```

**Rationale**: {{rationale}}

{{/each}}

{{/if}}

### Code Smells

{{#each code-smells}}
#### {{smell-name}}
**Category**: {{category}}
**Severity**: {{severity}}
**Occurrences**: {{occurrences}}

**Locations**:
{{#each locations}}
- {{file}}:{{line}} - {{context}}
{{/each}}

**Description**: {{description}}

**Impact**:
- Readability: {{readability-impact}}
- Maintainability: {{maintainability-impact}}
- Performance: {{performance-impact}}

**Refactoring Suggestion**:
{{refactoring-suggestion}}

**Example Fix**:
```{{language}}
// Before
{{before-code}}

// After
{{after-code}}
```

{{/each}}

### Design Pattern Violations

{{#each pattern-violations}}
#### {{pattern-name}} Violation
**Location**: {{location}}
**Expected Pattern**: {{expected-pattern}}
**Actual Implementation**: {{actual-implementation}}

**Issue**:
{{issue-description}}

**Correct Implementation**:
```{{language}}
{{correct-implementation}}
```

**Benefits of Correction**:
{{#each benefits}}
- {{benefit}}
{{/each}}

{{/each}}

## Best Practices Compliance

### Go Best Practices
{{#if language == "go"}}
| Practice | Status | Details |
|----------|--------|---------|
| Effective Go guidelines | {{effective-go-status}} | {{effective-go-details}} |
| Error handling patterns | {{error-handling-status}} | {{error-handling-details}} |
| Context usage | {{context-status}} | {{context-details}} |
| Interface design | {{interface-status}} | {{interface-details}} |
| Concurrency patterns | {{concurrency-status}} | {{concurrency-details}} |
| Package organization | {{package-status}} | {{package-details}} |
| Naming conventions | {{naming-status}} | {{naming-details}} |
| Documentation | {{docs-status}} | {{docs-details}} |

#### Error Handling Analysis
```go
// Good error handling examples found:
{{#each good-error-examples}}
{{location}}:
{{code}}
{{/each}}

// Poor error handling examples:
{{#each poor-error-examples}}
{{location}}:
{{code}}

Recommendation:
{{recommendation}}
{{/each}}
```

#### Context Propagation
```
Context Analysis:
- Functions with context: {{context-functions}}/{{total-functions}}
- Context properly propagated: {{context-propagated}}%
- Context deadline checks: {{deadline-checks}}

Issues:
{{#each context-issues}}
- {{file}}:{{line}}: {{issue}}
{{/each}}
```

#### Concurrency Safety
```
Race Condition Analysis:
- Potential data races: {{potential-races}}
- Unprotected shared variables: {{unprotected-vars}}
- Missing synchronization: {{missing-sync}}

Recommendations:
{{#each race-fixes}}
- {{file}}:{{line}}: {{recommendation}}
{{/each}}
```

{{/if}}

### SOLID Principles

#### Single Responsibility Principle (SRP)
{{#each srp-violations}}
**Violation**: {{struct-name}}
**Responsibilities**: {{#each responsibilities}}{{.}}{{#unless @last}}, {{/unless}}{{/each}}

**Recommendation**: Split into:
{{#each recommended-structs}}
- {{name}}: {{responsibility}}
{{/each}}

{{/each}}

#### Open/Closed Principle (OCP)
{{#each ocp-violations}}
**Violation**: {{location}}
**Issue**: {{issue}}

**Current**:
```{{language}}
{{current-code}}
```

**Better Design**:
```{{language}}
{{improved-code}}
```

{{/each}}

#### Liskov Substitution Principle (LSP)
{{#each lsp-violations}}
**Violation**: {{interface-name}}
**Issue**: {{issue}}
**Impact**: {{impact}}

**Fix**: {{fix-description}}

{{/each}}

#### Interface Segregation Principle (ISP)
{{#each isp-violations}}
**Violation**: {{interface-name}}
**Methods**: {{method-count}}
**Issue**: Interface too large

**Current**:
```go
{{current-interface}}
```

**Recommended Split**:
```go
{{#each recommended-interfaces}}
{{interface-code}}

{{/each}}
```

{{/each}}

#### Dependency Inversion Principle (DIP)
{{#each dip-violations}}
**Violation**: {{location}}
**Issue**: Depends on concrete implementation

**Current**:
```{{language}}
{{current-code}}
```

**Improved**:
```{{language}}
{{improved-code}}
```

{{/each}}

## Security Analysis

### Security Vulnerabilities
{{#each security-vulnerabilities}}
#### {{vulnerability-name}}
**Severity**: {{severity}}
**CWE**: {{cwe-id}}
**CVSS Score**: {{cvss-score}}

**Location**: {{location}}

**Description**: {{description}}

**Vulnerable Code**:
```{{language}}
{{vulnerable-code}}
```

**Fix**:
```{{language}}
{{fixed-code}}
```

**References**:
{{#each references}}
- {{.}}
{{/each}}

{{/each}}

### Security Best Practices
| Practice | Status | Issues |
|----------|--------|--------|
| Input validation | {{input-validation-status}} | {{input-validation-issues}} |
| SQL injection prevention | {{sql-injection-status}} | {{sql-injection-issues}} |
| XSS prevention | {{xss-status}} | {{xss-issues}} |
| Authentication | {{auth-status}} | {{auth-issues}} |
| Authorization | {{authz-status}} | {{authz-issues}} |
| Sensitive data handling | {{sensitive-data-status}} | {{sensitive-data-issues}} |
| Cryptography usage | {{crypto-status}} | {{crypto-issues}} |
| Dependency vulnerabilities | {{dependency-status}} | {{dependency-issues}} |

## Performance Analysis

### Performance Issues
{{#each performance-issues}}
#### {{issue-name}}
**Severity**: {{severity}}
**Location**: {{location}}
**Impact**: {{impact}}

**Problem**:
```{{language}}
{{problematic-code}}
```

**Performance Impact**:
- Time Complexity: {{time-complexity-current}} → {{time-complexity-optimized}}
- Space Complexity: {{space-complexity-current}} → {{space-complexity-optimized}}
- Estimated Improvement: {{improvement-estimate}}

**Optimization**:
```{{language}}
{{optimized-code}}
```

**Benchmarks**:
```
Before: {{before-benchmark}}
After:  {{after-benchmark}}
Improvement: {{improvement-percentage}}%
```

{{/each}}

### Memory Leaks
{{#each memory-leaks}}
**Location**: {{location}}
**Type**: {{leak-type}}
**Severity**: {{severity}}

**Description**: {{description}}

**Fix**:
{{fix-description}}

```{{language}}
{{fix-code}}
```

{{/each}}

### Algorithm Efficiency
{{#each inefficient-algorithms}}
**Function**: {{function-name}}
**Current Complexity**: {{current-complexity}}
**Optimal Complexity**: {{optimal-complexity}}

**Current Implementation**:
```{{language}}
{{current-implementation}}
```

**Optimized Implementation**:
```{{language}}
{{optimized-implementation}}
```

**Performance Gain**: {{performance-gain}}

{{/each}}

## Documentation Quality

### Documentation Coverage
```
Overall Documentation: {{doc-coverage}}%

By Type:
- Public APIs:     {{public-api-doc}}% ({{public-api-documented}}/{{public-api-total}})
- Exported Types:  {{exported-types-doc}}% ({{exported-types-documented}}/{{exported-types-total}})
- Exported Funcs:  {{exported-funcs-doc}}% ({{exported-funcs-documented}}/{{exported-funcs-total}})
- Complex Logic:   {{complex-logic-doc}}% ({{complex-logic-documented}}/{{complex-logic-total}})
```

### Missing Documentation
{{#each undocumented-items}}
**{{type}}**: {{name}}
**Location**: {{location}}
**Visibility**: {{visibility}}
**Complexity**: {{complexity}}
**Priority**: {{priority}}

**Suggested Documentation**:
```{{language}}
{{suggested-doc}}
```

{{/each}}

### Documentation Quality Issues
{{#each doc-quality-issues}}
**Location**: {{location}}
**Issue**: {{issue-type}}

**Current**:
```
{{current-doc}}
```

**Improved**:
```
{{improved-doc}}
```

{{/each}}

## Testing Quality

### Test Coverage Analysis
```
Test Files: {{test-file-count}}
Test Functions: {{test-function-count}}
Test Lines: {{test-lines}}
Production Lines: {{production-lines}}
Test/Production Ratio: {{test-ratio}}
```

### Test Quality Metrics
| Metric | Value | Target | Status |
|--------|-------|--------|--------|
| Test Coverage | {{test-coverage}}% | {{coverage-target}}% | {{coverage-status}} |
| Assertion Count | {{assertion-count}} | N/A | N/A |
| Test Isolation | {{test-isolation}}% | 100% | {{isolation-status}} |
| Test Independence | {{test-independence}}% | 100% | {{independence-status}} |
| Mock Usage | {{mock-usage}}% | {{mock-target}}% | {{mock-status}} |

### Missing Tests
{{#each missing-tests}}
**Function**: {{function-name}}
**Coverage**: {{current-coverage}}%
**Priority**: {{priority}}

**Untested Scenarios**:
{{#each untested-scenarios}}
- {{scenario}}
{{/each}}

**Suggested Tests**:
```{{language}}
{{suggested-test}}
```

{{/each}}

### Test Smells
{{#each test-smells}}
#### {{smell-name}}
**Location**: {{location}}
**Type**: {{type}}
**Severity**: {{severity}}

**Issue**: {{issue}}

**Current Test**:
```{{language}}
{{current-test}}
```

**Improved Test**:
```{{language}}
{{improved-test}}
```

{{/each}}

## Dependency Analysis

### Dependency Health
```
Total Dependencies: {{total-dependencies}}
Direct Dependencies: {{direct-dependencies}}
Transitive Dependencies: {{transitive-dependencies}}

Health Score: {{dependency-health-score}}/100

Issues:
- Outdated: {{outdated-count}}
- Vulnerable: {{vulnerable-count}}
- Deprecated: {{deprecated-count}}
- Unused: {{unused-count}}
```

### Vulnerable Dependencies
{{#each vulnerable-dependencies}}
**Package**: {{package-name}}
**Version**: {{current-version}}
**Vulnerability**: {{vulnerability-id}}
**Severity**: {{severity}}

**Description**: {{description}}

**Fix**: Upgrade to {{fixed-version}}

**Migration Guide**:
{{migration-guide}}

{{/each}}

### Outdated Dependencies
{{#each outdated-dependencies}}
**Package**: {{package-name}}
**Current**: {{current-version}}
**Latest**: {{latest-version}}
**Type**: {{update-type}}

**Changes**: {{change-summary}}

**Update Command**:
```bash
{{update-command}}
```

{{/each}}

## Code Duplication

### Duplication Analysis
```
Total Duplicated Lines: {{duplicated-lines}}
Duplication Percentage: {{duplication-percentage}}%
Duplicated Blocks: {{duplicated-blocks}}
```

### Duplicated Code Blocks
{{#each duplicated-blocks}}
#### Block {{block-id}}
**Lines**: {{line-count}}
**Instances**: {{instance-count}}
**Files**:
{{#each files}}
- {{file}}:{{start-line}}-{{end-line}}
{{/each}}

**Duplicated Code**:
```{{language}}
{{code}}
```

**Refactoring Suggestion**:
{{refactoring-type}}

**Proposed Solution**:
```{{language}}
{{refactored-code}}
```

**Usage Example**:
```{{language}}
{{usage-example}}
```

{{/each}}

## Recommendations

### Priority 1 (Critical) - Fix Immediately
{{#each critical-recommendations}}
{{order}}. **{{title}}**
   - File: {{file}}
   - Issue: {{issue}}
   - Impact: {{impact}}
   - Fix: {{fix}}
   - Effort: {{effort}}
{{/each}}

### Priority 2 (High) - Fix Soon
{{#each high-recommendations}}
{{order}}. **{{title}}**
   - File: {{file}}
   - Issue: {{issue}}
   - Impact: {{impact}}
   - Fix: {{fix}}
   - Effort: {{effort}}
{{/each}}

### Priority 3 (Medium) - Plan to Fix
{{#each medium-recommendations}}
{{order}}. **{{title}}**
   - File: {{file}}
   - Issue: {{issue}}
   - Impact: {{impact}}
   - Fix: {{fix}}
   - Effort: {{effort}}
{{/each}}

### Priority 4 (Low) - Nice to Have
{{#each low-recommendations}}
{{order}}. **{{title}}**
   - File: {{file}}
   - Issue: {{issue}}
   - Impact: {{impact}}
   - Fix: {{fix}}
   - Effort: {{effort}}
{{/each}}

## Quality Improvement Plan

### Short Term (1-2 weeks)
{{#each short-term-improvements}}
- [ ] {{task}}
  - **Goal**: {{goal}}
  - **Expected Impact**: {{impact}}
  - **Effort**: {{effort}}
{{/each}}

### Medium Term (1-2 months)
{{#each medium-term-improvements}}
- [ ] {{task}}
  - **Goal**: {{goal}}
  - **Expected Impact**: {{impact}}
  - **Effort**: {{effort}}
{{/each}}

### Long Term (3-6 months)
{{#each long-term-improvements}}
- [ ] {{task}}
  - **Goal**: {{goal}}
  - **Expected Impact**: {{impact}}
  - **Effort**: {{effort}}
{{/each}}

## Quality Gates

### CI/CD Quality Gates
```yaml
quality_gates:
  # Code Coverage
  coverage:
    minimum: {{minimum-coverage}}%
    critical_paths: 100%

  # Complexity
  complexity:
    cyclomatic: {{max-cyclomatic}}
    cognitive: {{max-cognitive}}

  # Security
  security:
    vulnerabilities:
      critical: 0
      high: 0
      medium: {{max-medium-vulnerabilities}}

  # Code Quality
  code_quality:
    maintainability_index: {{min-maintainability}}
    duplication: {{max-duplication}}%
    code_smells: {{max-code-smells}}

  # Testing
  testing:
    test_ratio: {{min-test-ratio}}
    test_isolation: 100%

  # Dependencies
  dependencies:
    vulnerable: 0
    outdated_major: {{max-outdated-major}}
```

## Summary Report

### Quality Score Breakdown
```
Overall Score: {{overall-score}}/100

Component Scores:
- Code Complexity:      {{complexity-score}}/20
- Test Coverage:        {{coverage-score}}/20
- Code Quality:         {{quality-score}}/20
- Security:             {{security-score}}/20
- Documentation:        {{documentation-score}}/10
- Performance:          {{performance-score}}/10

Trend: {{#if score-improving}}↑ Improving{{else}}{{#if score-declining}}↓ Declining{{else}}→ Stable{{/if}}{{/if}}
```

### Action Items
```
Total Issues: {{total-issues}}
- Critical: {{critical-count}} (must fix)
- High:     {{high-count}} (should fix)
- Medium:   {{medium-count}} (plan to fix)
- Low:      {{low-count}} (nice to have)

Estimated Effort: {{total-effort}} hours
```
