# Issue Fix: {{issue-title}}

## Issue Overview
**Issue ID**: {{issue-id}}
**Title**: {{issue-title}}
**Type**: {{issue-type}}
**Severity**: {{severity}}
**Priority**: {{priority}}
**Status**: {{status}}
**Reporter**: {{reporter}}
**Assignee**: {{assignee}}
**Created**: {{created-date}}
**Updated**: {{updated-date}}

## Issue Description

### Problem Statement
{{problem-statement}}

### Expected Behavior
{{expected-behavior}}

### Actual Behavior
{{actual-behavior}}

### Steps to Reproduce
{{#each reproduction-steps}}
{{step-number}}. {{step}}
{{/each}}

### Environment
- **OS**: {{os}}
- **Language**: {{language}}
- **Framework Version**: {{framework-version}}
- **Dependencies**: {{dependencies}}

## Root Cause Analysis

### Investigation Process
{{#each investigation-steps}}
#### {{step-name}}
**Method**: {{method}}
**Findings**: {{findings}}

{{#if logs}}
**Logs**:
```
{{logs}}
```
{{/if}}

{{#if stack-trace}}
**Stack Trace**:
```
{{stack-trace}}
```
{{/if}}

{{/each}}

### Root Cause
**Category**: {{root-cause-category}}
**Description**: {{root-cause-description}}

**Affected Components**:
{{#each affected-components}}
- {{component}}: {{impact}}
{{/each}}

**Why It Happened**:
{{#each why-analysis}}
{{level}}. {{reason}}
{{/each}}

### Code Analysis
**Problematic Code**:
```{{language}}
{{problematic-code}}
```

**Location**: {{file-path}}:{{line-number}}

**Issue Explanation**:
{{issue-explanation}}

**Impact**:
- **Users Affected**: {{users-affected}}
- **Frequency**: {{frequency}}
- **Data Integrity**: {{data-integrity-impact}}
- **Performance**: {{performance-impact}}
- **Security**: {{security-impact}}

## Fix Implementation

### Fix Strategy
**Approach**: {{fix-approach}}

**Considerations**:
{{#each considerations}}
- {{consideration}}
{{/each}}

**Trade-offs**:
{{#each tradeoffs}}
- **Option**: {{option}}
  - **Pros**: {{#each pros}}{{.}}{{#unless @last}}, {{/unless}}{{/each}}
  - **Cons**: {{#each cons}}{{.}}{{#unless @last}}, {{/unless}}{{/each}}
  - **Selected**: {{#if selected}}Yes{{else}}No{{/if}}
{{/each}}

### Code Changes

{{#each code-changes}}
#### {{change-name}}
**File**: {{file-path}}
**Type**: {{change-type}}

**Before**:
```{{language}}
{{before-code}}
```

**After**:
```{{language}}
{{after-code}}
```

**Explanation**: {{explanation}}

**Why This Fixes the Issue**: {{fix-rationale}}

{{/each}}

### Additional Changes

{{#if database-migration}}
#### Database Migration
**Migration File**: {{migration-file}}

```sql
{{migration-code}}
```

**Rollback**:
```sql
{{rollback-code}}
```

**Impact**: {{migration-impact}}
{{/if}}

{{#if config-changes}}
#### Configuration Changes
{{#each config-changes}}
**File**: {{config-file}}
**Changes**:
```{{format}}
{{config-diff}}
```
{{/each}}
{{/if}}

{{#if dependency-updates}}
#### Dependency Updates
{{#each dependency-updates}}
- {{package}}: {{old-version}} → {{new-version}}
  - **Reason**: {{reason}}
  - **Breaking Changes**: {{#if breaking}}{{breaking-changes}}{{else}}None{{/if}}
{{/each}}
{{/if}}

## Testing

### Test Cases

{{#each test-cases}}
#### Test Case {{test-number}}: {{test-name}}
**Type**: {{test-type}}
**Purpose**: {{purpose}}

**Setup**:
```{{language}}
{{setup-code}}
```

**Test**:
```{{language}}
{{test-code}}
```

**Expected Result**: {{expected-result}}

**Actual Result**: {{#if tested}}{{actual-result}}{{else}}Not yet tested{{/if}}

**Status**: {{#if tested}}{{#if passed}}✓ Passed{{else}}✗ Failed{{/if}}{{else}}⧗ Pending{{/if}}

{{/each}}

### Unit Tests
```{{language}}
{{#each unit-tests}}
func Test{{function-name}}_{{scenario}}(t *testing.T) {
    // Arrange
    {{arrange-code}}

    // Act
    {{act-code}}

    // Assert
    {{assert-code}}
}

{{/each}}
```

### Integration Tests
```{{language}}
{{#each integration-tests}}
func TestIntegration_{{test-name}}(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test")
    }

    // Setup
    {{setup-code}}

    // Execute
    {{execute-code}}

    // Verify
    {{verify-code}}

    // Cleanup
    {{cleanup-code}}
}

{{/each}}
```

### Regression Tests
```{{language}}
{{#each regression-tests}}
// Test for issue #{{issue-id}}: {{issue-title}}
func TestRegression_Issue{{issue-id}}(t *testing.T) {
    {{test-code}}
}

{{/each}}
```

### Manual Testing Checklist
{{#each manual-tests}}
- [ ] {{test-description}}
  - **Steps**: {{steps}}
  - **Expected**: {{expected}}
  - **Tested By**: {{tester}}
  - **Result**: {{result}}
{{/each}}

## Validation

### Pre-Fix Validation
**Reproducing the Issue**:
```bash
{{reproduce-command}}
```

**Output Before Fix**:
```
{{before-output}}
```

### Post-Fix Validation
**Testing the Fix**:
```bash
{{test-command}}
```

**Output After Fix**:
```
{{after-output}}
```

### Performance Impact
{{#if performance-testing}}
**Before Fix**:
```
{{performance-before}}
```

**After Fix**:
```
{{performance-after}}
```

**Impact**: {{performance-impact}}
{{/if}}

### Coverage Analysis
```
Coverage Before: {{coverage-before}}%
Coverage After:  {{coverage-after}}%
Change: {{coverage-change}}%

Newly Covered Lines:
{{#each newly-covered}}
- {{file}}:{{line-range}}
{{/each}}
```

## Related Issues

### Similar Issues
{{#each related-issues}}
- **{{issue-id}}**: {{issue-title}}
  - **Status**: {{status}}
  - **Relationship**: {{relationship}}
  - **Action**: {{action}}
{{/each}}

### Duplicate Issues
{{#each duplicate-issues}}
- **{{issue-id}}**: {{issue-title}}
  - **Action**: Close as duplicate of this fix
{{/each}}

## Prevention

### How to Prevent Similar Issues
{{#each prevention-measures}}
{{order}}. {{measure}}
{{/each}}

### Code Review Checklist Addition
{{#each checklist-items}}
- [ ] {{item}}
{{/each}}

### Linter Rules
{{#if new-linter-rules}}
**New Linter Rules**:
{{#each linter-rules}}
```{{language}}
{{rule-config}}
```
**Purpose**: {{purpose}}
{{/each}}
{{/if}}

### Unit Test Templates
{{#if test-templates}}
**Add Test Template**:
```{{language}}
{{test-template}}
```
{{/if}}

### Documentation Updates
{{#each documentation-updates}}
- [ ] {{document}}: {{update}}
{{/each}}

## Deployment Plan

### Pre-Deployment Checklist
{{#each pre-deployment-checks}}
- [ ] {{check}}
{{/each}}

### Deployment Steps
{{#each deployment-steps}}
#### Step {{step-number}}: {{step-name}}
**Environment**: {{environment}}

**Commands**:
```bash
{{commands}}
```

**Validation**:
```bash
{{validation-commands}}
```

**Expected Output**:
```
{{expected-output}}
```

**Rollback Procedure**:
```bash
{{rollback-commands}}
```

{{/each}}

### Post-Deployment Verification
{{#each post-deployment-checks}}
- [ ] {{check}}
  - **Method**: {{method}}
  - **Expected**: {{expected}}
  - **Verified**: {{#if verified}}✓{{else}}⧗{{/if}}
{{/each}}

### Monitoring
**Metrics to Monitor**:
{{#each monitoring-metrics}}
- {{metric}}
  - **Threshold**: {{threshold}}
  - **Alert**: {{alert-condition}}
  - **Duration**: {{monitoring-duration}}
{{/each}}

**Alerts**:
{{#each alerts}}
- {{alert-name}}: {{condition}}
{{/each}}

## Rollback Plan

### Rollback Triggers
{{#each rollback-triggers}}
- {{trigger}}
{{/each}}

### Rollback Steps
{{#each rollback-steps}}
{{step-number}}. {{step}}
   ```bash
   {{commands}}
   ```
{{/each}}

### Rollback Validation
{{#each rollback-validation}}
- [ ] {{validation}}
{{/each}}

## Communication Plan

### Stakeholder Communication
{{#each stakeholders}}
**{{stakeholder-type}}**: {{stakeholder-name}}
- **Notification Method**: {{method}}
- **Message**: {{message}}
- **Timing**: {{timing}}
{{/each}}

### Release Notes
```markdown
## Bug Fixes

### {{issue-title}} (#{{issue-id}})
**Severity**: {{severity}}

**Issue**: {{brief-description}}

**Fix**: {{fix-description}}

**Impact**: {{impact-description}}

**Action Required**: {{#if action-required}}{{action-required-details}}{{else}}None{{/if}}
```

### User Communication
{{#if user-communication}}
**User-Facing Message**:
```
{{user-message}}
```

**Channels**:
{{#each communication-channels}}
- {{channel}}: {{message-template}}
{{/each}}
{{/if}}

## Risk Assessment

### Risks
{{#each risks}}
#### {{risk-name}}
**Probability**: {{probability}}
**Impact**: {{impact}}
**Risk Level**: {{risk-level}}

**Description**: {{description}}

**Mitigation**:
{{#each mitigation-steps}}
- {{step}}
{{/each}}

**Contingency**:
{{contingency-plan}}

{{/each}}

### Impact Analysis
**Affected Users**: {{affected-users}}
**Affected Features**: {{#each affected-features}}{{.}}{{#unless @last}}, {{/unless}}{{/each}}
**Downtime Required**: {{downtime}}
**Data Migration Required**: {{#if data-migration}}Yes - {{migration-details}}{{else}}No{{/if}}

## Common Issue Patterns

{{#if issue-type == "null-pointer"}}
### Null Pointer / Nil Reference
**Pattern**: Attempting to access member of nil/null object

**Fix Pattern**:
```{{language}}
// Before - Unsafe access
{{unsafe-code}}

// After - Safe access with nil check
{{safe-code}}

// Or use optional/error handling
{{optional-code}}
```

**Prevention**:
- Always check for nil/null before dereferencing
- Use optional types where appropriate
- Initialize variables properly
- Add linter rules to catch potential nil dereferences
{{/if}}

{{#if issue-type == "race-condition"}}
### Race Condition
**Pattern**: Concurrent access to shared state without synchronization

**Fix Pattern**:
```{{language}}
// Before - Unsafe concurrent access
{{unsafe-concurrent-code}}

// After - Protected with mutex
{{mutex-protected-code}}

// Or use channels
{{channel-based-code}}

// Or use atomic operations
{{atomic-code}}
```

**Prevention**:
- Run tests with race detector: `go test -race`
- Use mutexes for shared state
- Prefer channels for communication
- Use sync primitives correctly
- Design for immutability
{{/if}}

{{#if issue-type == "memory-leak"}}
### Memory Leak
**Pattern**: Resources not properly released

**Fix Pattern**:
```{{language}}
// Before - Resource leak
{{leaking-code}}

// After - Proper cleanup
{{cleanup-code}}
```

**Prevention**:
- Always close resources (defer close())
- Cancel contexts
- Stop goroutines properly
- Profile memory usage
- Use finalizers cautiously
{{/if}}

{{#if issue-type == "sql-injection"}}
### SQL Injection
**Pattern**: Unsafe SQL query construction

**Fix Pattern**:
```{{language}}
// Before - Vulnerable to SQL injection
{{vulnerable-sql}}

// After - Parameterized query
{{safe-sql}}
```

**Prevention**:
- Always use parameterized queries
- Never concatenate user input into SQL
- Use ORM with proper escaping
- Input validation
- Code review for SQL construction
{{/if}}

{{#if issue-type == "deadlock"}}
### Deadlock
**Pattern**: Circular waiting for locks

**Fix Pattern**:
```{{language}}
// Before - Potential deadlock
{{deadlock-code}}

// After - Consistent lock ordering
{{fixed-lock-code}}

// Or use timeout
{{timeout-code}}
```

**Prevention**:
- Establish lock ordering
- Use timeouts
- Avoid nested locks
- Use deadlock detection tools
- Design to minimize lock contention
{{/if}}

{{#if issue-type == "off-by-one"}}
### Off-by-One Error
**Pattern**: Incorrect loop bounds or array indexing

**Fix Pattern**:
```{{language}}
// Before - Off by one
{{off-by-one-code}}

// After - Correct bounds
{{corrected-code}}
```

**Prevention**:
- Use range-based loops when possible
- Careful with < vs <=
- Add boundary tests
- Use slice operations safely
{{/if}}

## Documentation

### Code Comments
```{{language}}
{{#each code-comments}}
// {{comment}}
{{code}}

{{/each}}
```

### Technical Documentation
**Updated Documentation**:
{{#each tech-doc-updates}}
- {{document}}: {{section}} - {{update}}
{{/each}}

### Knowledge Base Article
{{#if kb-article}}
**Title**: {{kb-title}}
**Category**: {{kb-category}}

**Content**:
```markdown
{{kb-content}}
```
{{/if}}

## Metrics

### Issue Resolution Metrics
| Metric | Value |
|--------|-------|
| Time to Detect | {{time-to-detect}} |
| Time to Diagnose | {{time-to-diagnose}} |
| Time to Fix | {{time-to-fix}} |
| Time to Deploy | {{time-to-deploy}} |
| Total Resolution Time | {{total-time}} |

### Quality Metrics
| Metric | Before | After | Improvement |
|--------|--------|-------|-------------|
| Test Coverage | {{coverage-before}}% | {{coverage-after}}% | {{coverage-improvement}}% |
| Code Complexity | {{complexity-before}} | {{complexity-after}} | {{complexity-improvement}} |
| Static Analysis Issues | {{static-before}} | {{static-after}} | {{static-improvement}} |

## Follow-up Actions

### Immediate Actions
{{#each immediate-actions}}
- [ ] {{action}} (Owner: {{owner}}, Due: {{due}})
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

### Team Learnings
{{#each learnings}}
- {{learning}}
{{/each}}

### Process Improvements
{{#each process-improvements}}
- {{improvement}}
  - **Current Process**: {{current}}
  - **Improved Process**: {{improved}}
  - **Expected Benefit**: {{benefit}}
{{/each}}

## Sign-Off

### Verification Sign-Off
- [ ] Developer: {{developer}} - {{dev-sign-off-date}}
- [ ] Code Reviewer: {{reviewer}} - {{review-date}}
- [ ] QA: {{qa-engineer}} - {{qa-date}}
- [ ] Product Owner: {{po}} - {{po-date}}

### Deployment Approval
- [ ] Development: {{dev-approval}}
- [ ] Staging: {{staging-approval}}
- [ ] Production: {{prod-approval}}

## References

### Related Documentation
{{#each documentation-refs}}
- [{{title}}]({{url}})
{{/each}}

### External Resources
{{#each external-refs}}
- [{{title}}]({{url}}) - {{description}}
{{/each}}

### Commits
{{#each commits}}
- {{commit-hash}}: {{commit-message}}
{{/each}}

### Pull Requests
{{#each pull-requests}}
- [PR #{{pr-number}}]({{pr-url}}): {{pr-title}}
{{/each}}
