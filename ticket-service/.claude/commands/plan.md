---
description: Execute use-case driven implementation planning workflow using design agents to generate detailed technical plans.
---

The user input to you can be provided directly by the agent or as a command argument - you **MUST** consider it before proceeding with the prompt (if not empty).

User input:

$ARGUMENTS

## Planning Philosophy
- **Use Case First**: Planning revolves around end-to-end use cases, not components
- **Testable Iterations**: Each phase/use case results in a working, testable increment
- **Small Batches**: Prefer smaller, iterative phases over big-bang component delivery
- **Mapping**: Use Case → Phases → Components → Test Cases

## Execution Flow

1. **Setup and Validation**
   - Run `.specify/scripts/bash/setup-plan.sh --json` from repo root
   - Parse JSON for FEATURE_SPEC, IMPL_PLAN, SPECS_DIR, BRANCH (use absolute paths)
   - Check FEATURE_SPEC for `## Clarifications` section
   - If missing/incomplete clarifications, PAUSE and suggest running `/clarify` first
   - Continue only if: (a) Clarifications exist OR (b) explicit user override

2. **Load Context**
   - Read feature specification (FEATURE_SPEC)
   - Extract user stories and acceptance criteria
   - Read constitution (`.specify/memory/constitution.md`)
   - Identify functional and non-functional requirements

3. **Extract Use Cases**
   - Identify all end-to-end use cases from feature spec
   - For each use case, define:
     * Primary actor and goal
     * Preconditions and postconditions
     * Main success scenario (happy path)
     * Alternative flows and error cases
     * Acceptance criteria
   - Prioritize use cases by business value and dependencies
   - Output: `use-cases.md` in SPECS_DIR

4. **Design Agent Orchestration**
   For each use case (in priority order):

   a. **Identify Required Design Agents**
      - Analyze use case to determine which design aspects are needed:
        * `/design-data` - if use case involves data entities
        * `/design-api` - if use case has external interfaces
        * `/design-service` - for business logic and service layer
        * `/design-events` - if use case triggers or consumes events
        * `/design-integration` - if use case integrates with external systems

   b. **Execute Design Agents**
      - Run identified design agents with use-case-specific parameters
      - Collect design artifacts in `SPECS_DIR/use-case-{N}/`:
        * data-model.md (from /design-data)
        * api-contracts.yaml (from /design-api)
        * service-design.md (from /design-service)
        * event-flows.md (from /design-events)
        * integration-design.md (from /design-integration)

   c. **Create Use Case Test Plan**
      - Map use case scenarios to test cases
      - Define contract tests (API, events)
      - Define integration tests (end-to-end flow)
      - Define unit tests (business logic)
      - Output: `SPECS_DIR/use-case-{N}/test-plan.md`

5. **Phase Mapping**
   - Group related use cases into implementation phases
   - Each phase must:
     * Deliver working, testable functionality
     * Be independently deployable (if architecture allows)
     * Build incrementally on previous phases
   - Define phase dependencies and parallel execution opportunities
   - Output: `phases.md` in SPECS_DIR

6. **Component Identification**
   - From design artifacts, extract required components:
     * Data models and repositories
     * Services and business logic
     * API handlers and controllers
     * Event publishers/subscribers
     * Integration adapters
   - Map components to use cases and phases
   - Identify shared components across use cases
   - Output: `components.md` in SPECS_DIR

7. **Constitution Validation**
   - Validate design against constitution rules
   - Check for violations in:
     * Architecture patterns
     * Technology choices
     * Complexity constraints
   - Document any violations with justification
   - If violations cannot be justified, refactor design
   - Output: Update constitution-check section in plan.md

8. **Generate Implementation Plan**
   - Load `.specify/templates/plan-template.md`
   - Fill in all sections with use-case driven structure
   - Include:
     * Use case breakdown
     * Phase-by-phase plan with deliverables
     * Component mapping
     * Test strategy per use case
     * Dependency graph
     * Risk assessment
   - Incorporate user-provided details from $ARGUMENTS
   - Output: Complete plan.md at IMPL_PLAN path

9. **Clarifying Questions** (if needed)
   - If any ambiguities found during planning:
     * Stop execution
     * Generate specific clarifying questions
     * Group by category (data, API, events, integration)
     * Suggest running `/clarify` with questions
     * Wait for user input before continuing

10. **Verification and Reporting**
    - Verify all artifacts generated:
      * use-cases.md
      * phases.md
      * components.md
      * plan.md
      * Per use-case design artifacts
      * Per use-case test plans
    - Check no ERROR states
    - Generate summary report with:
      * Branch name
      * Total use cases identified
      * Number of phases
      * Component count
      * File paths to all artifacts
    - Status: Ready for `/tasks` command

Use absolute paths for all file operations.
