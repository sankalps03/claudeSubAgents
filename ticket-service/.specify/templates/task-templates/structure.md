# {{task-id}}: {{structure-name}}

```yaml
task:
  id: "{{task-id}}"
  use_case: "{{use-case-id}}"
  phase: {{phase}}
  type: "structure"
  name: "{{structure-name}}"
  priority: "{{priority}}"

metadata:
  structure_name: "{{structure-name}}"
  structure_type: "{{structure-type}}"  # project-scaffold, package, module, component, layer
  scope: "{{scope}}"  # service-wide, feature-specific, shared
  file_path: "{{file-path}}"
  package: "{{package-name}}"
  parallel: {{can-parallelize}}
  estimated_minutes: {{estimated-minutes}}

specification:
  structure:
    type: "{{structure-type}}"
    description: "{{description}}"
    purpose: "{{purpose}}"
    architecture_layer: "{{layer}}"  # presentation, application, domain, infrastructure

  {{#if project-scaffold}}
  project_structure:
    root: "{{project-root}}"
    layout: "{{layout-style}}"  # standard-go, clean-architecture, hexagonal, ddd

    directories:
      {{#each directories}}
      - path: "{{path}}"
        purpose: "{{purpose}}"
        contains: "{{contains}}"
        {{#if subdirectories}}
        subdirectories:
          {{#each subdirectories}}
          - path: "{{path}}"
            purpose: "{{purpose}}"
          {{/each}}
        {{/if}}
      {{/each}}

    standard_files:
      {{#each standard-files}}
      - name: "{{name}}"
        path: "{{path}}"
        type: "{{type}}"  # go-module, config, documentation, script
        required: {{required}}
        template: "{{template}}"
      {{/each}}
  {{/if}}

  {{#if package}}
  package_structure:
    name: "{{package-name}}"
    path: "{{package-path}}"
    purpose: "{{package-purpose}}"
    visibility: "{{visibility}}"  # public, internal, private

    files:
      {{#each package-files}}
      - name: "{{name}}"
        purpose: "{{purpose}}"
        exports:
          {{#each exports}}
          - type: "{{type}}"  # type, function, interface, constant, variable
            name: "{{name}}"
            visibility: "{{visibility}}"
          {{/each}}
      {{/each}}

    dependencies:
      internal:
        {{#each internal-deps}}
        - "{{package}}"
        {{/each}}

      external:
        {{#each external-deps}}
        - "{{package}}"
        {{/each}}
  {{/if}}

  {{#if component}}
  component_structure:
    name: "{{component-name}}"
    type: "{{component-type}}"  # handler, service, repository, middleware, client
    pattern: "{{pattern}}"  # interface-implementation, factory, singleton, adapter

    files:
      interface:
        {{#if has-interface}}
        name: "{{interface-file}}"
        path: "{{interface-path}}"
        defines:
          {{#each interfaces}}
          - name: "{{name}}"
            methods:
              {{#each methods}}
              - "{{signature}}"
              {{/each}}
          {{/each}}
        {{/if}}

      implementation:
        name: "{{implementation-file}}"
        path: "{{implementation-path}}"
        implements:
          {{#each implementations}}
          - interface: "{{interface}}"
            type: "{{type}}"
          {{/each}}

      {{#if has-factory}}
      factory:
        name: "{{factory-file}}"
        path: "{{factory-path}}"
        provides:
          {{#each factory-functions}}
          - "{{function}}"
          {{/each}}
      {{/if}}

      {{#if has-config}}
      config:
        name: "{{config-file}}"
        path: "{{config-path}}"
        defines:
          - "Configuration struct"
          - "Default values"
          - "Validation"
      {{/if}}

    dependencies:
      injected:
        {{#each injected-deps}}
        - name: "{{name}}"
          type: "{{type}}"
          purpose: "{{purpose}}"
        {{/each}}
  {{/if}}

  {{#if layer}}
  layer_structure:
    layer_name: "{{layer-name}}"
    layer_type: "{{layer-type}}"  # api, handler, service, domain, repository, infrastructure

    organization:
      by: "{{organization}}"  # feature, type, domain-entity

      {{#if by-feature}}
      features:
        {{#each features}}
        - name: "{{name}}"
          path: "{{path}}"
          components:
            {{#each components}}
            - type: "{{type}}"
              file: "{{file}}"
            {{/each}}
        {{/each}}
      {{/if}}

      {{#if by-type}}
      types:
        {{#each types}}
        - type: "{{type}}"
          path: "{{path}}"
          purpose: "{{purpose}}"
        {{/each}}
      {{/if}}

    interfaces:
      public:
        {{#each public-interfaces}}
        - name: "{{name}}"
          package: "{{package}}"
          purpose: "{{purpose}}"
        {{/each}}

      internal:
        {{#each internal-interfaces}}
        - name: "{{name}}"
          package: "{{package}}"
          purpose: "{{purpose}}"
        {{/each}}

    contracts:
      {{#each contracts}}
      - type: "{{type}}"
        definition: "{{definition}}"
        enforced_by: "{{enforcement}}"
      {{/each}}
  {{/if}}

  naming_conventions:
    directories:
      style: "{{dir-naming}}"  # lowercase, snake_case, kebab-case
      examples:
        {{#each dir-examples}}
        - "{{example}}"
        {{/each}}

    files:
      style: "{{file-naming}}"  # snake_case, camelCase
      suffixes:
        {{#each file-suffixes}}
        - type: "{{type}}"
          suffix: "{{suffix}}"
          example: "{{example}}"
        {{/each}}

    packages:
      style: "{{package-naming}}"
      rules:
        {{#each package-rules}}
        - "{{rule}}"
        {{/each}}

  architectural_constraints:
    dependency_rules:
      {{#each dependency-rules}}
      - rule: "{{rule}}"
        description: "{{description}}"
        enforced: {{enforced}}
      {{/each}}

    layer_boundaries:
      {{#each layer-boundaries}}
      - layer: "{{layer}}"
        can_depend_on: [{{dependencies}}]
        cannot_depend_on: [{{forbidden}}]
      {{/each}}

    coupling_constraints:
      {{#each coupling-constraints}}
      - constraint: "{{constraint}}"
        rationale: "{{rationale}}"
      {{/each}}

implementation:
  gen_agent: "/gen-structure"
  gen_agent_params:
    structure_type: "{{structure-type}}"
    layout: "{{layout-style}}"
    {{#if package}}
    package_name: "{{package-name}}"
    {{/if}}
    {{#if component}}
    component_type: "{{component-type}}"
    {{/if}}

  {{#if project-scaffold}}
  scaffold_generation:
    commands:
      {{#each scaffold-commands}}
      - description: "{{description}}"
        command: "{{command}}"
      {{/each}}

    directory_creation:
      script: |
        #!/bin/bash
        set -e

        # Create directory structure
        {{#each directories}}
        mkdir -p {{path}}
        {{/each}}

        echo "Directory structure created successfully"

    file_generation:
      {{#each standard-files}}
      - file: "{{path}}"
        content: |
          {{content}}
      {{/each}}

    initialization:
      - command: "go mod init {{module-name}}"
        description: "Initialize Go module"

      {{#if go-work}}
      - command: "go work init"
        description: "Initialize Go workspace"
      {{/if}}

      {{#if dependencies}}
      - command: "go get {{dependencies}}"
        description: "Install dependencies"
      {{/if}}

      - command: "go mod tidy"
        description: "Clean up dependencies"
  {{/if}}

  {{#if package}}
  package_generation:
    package_declaration: |
      // Package {{package-name}} {{package-purpose}}
      package {{package-name}}

    {{#each package-files}}
    {{name}}:
      path: "{{../package-path}}/{{name}}"
      content: |
        package {{../package-name}}

        {{#each imports}}
        import "{{package}}"
        {{/each}}

        {{#each exports}}
        {{#if type equals "interface"}}
        // {{name}} {{description}}
        type {{name}} interface {
            {{#each methods}}
            {{method}}
            {{/each}}
        }
        {{/if}}

        {{#if type equals "type"}}
        // {{name}} {{description}}
        type {{name}} {{definition}}
        {{/if}}

        {{#if type equals "constant"}}
        // {{name}} {{description}}
        const {{name}} = {{value}}
        {{/if}}
        {{/each}}
    {{/each}}
  {{/if}}

  {{#if component}}
  component_generation:
    {{#if has-interface}}
    interface_file:
      path: "{{interface-path}}/{{interface-file}}"
      content: |
        package {{package-name}}

        import (
            {{#each interface-imports}}
            "{{import}}"
            {{/each}}
        )

        {{#each interfaces}}
        // {{name}} {{description}}
        type {{name}} interface {
            {{#each methods}}
            {{signature}}
            {{/each}}
        }
        {{/each}}
    {{/if}}

    implementation_file:
      path: "{{implementation-path}}/{{implementation-file}}"
      content: |
        package {{package-name}}

        import (
            {{#each implementation-imports}}
            "{{import}}"
            {{/each}}
        )

        {{#each implementations}}
        // {{type}} implements {{interface}}
        type {{type}} struct {
            {{#each fields}}
            {{name}} {{field-type}}
            {{/each}}
        }

        // New{{type}} creates a new instance of {{type}}
        func New{{type}}(
            {{#each fields}}
            {{name}} {{field-type}},
            {{/each}}
        ) *{{type}} {
            return &{{type}}{
                {{#each fields}}
                {{name}}: {{name}},
                {{/each}}
            }
        }

        {{#each methods}}
        // {{name}} {{description}}
        {{implementation}}
        {{/each}}
        {{/each}}

    {{#if has-factory}}
    factory_file:
      path: "{{factory-path}}/{{factory-file}}"
      content: |
        package {{package-name}}

        {{#each factory-functions}}
        // {{name}} {{description}}
        {{implementation}}
        {{/each}}
    {{/if}}

    {{#if has-config}}
    config_file:
      path: "{{config-path}}/{{config-file}}"
      content: |
        package {{package-name}}

        // Config holds configuration for {{component-name}}
        type Config struct {
            {{#each config-fields}}
            {{name}} {{type}} `{{tags}}`
            {{/each}}
        }

        // DefaultConfig returns default configuration
        func DefaultConfig() *Config {
            return &Config{
                {{#each config-fields}}
                {{name}}: {{default}},
                {{/each}}
            }
        }

        // Validate validates the configuration
        func (c *Config) Validate() error {
            {{validation-code}}
        }
    {{/if}}
  {{/if}}

  {{#if layer}}
  layer_generation:
    {{#if by-feature}}
    {{#each features}}
    feature_{{name-snake}}:
      base_path: "{{path}}"
      files:
        {{#each components}}
        - name: "{{file}}"
          type: "{{type}}"
          content: |
            {{content-template}}
        {{/each}}
    {{/each}}
    {{/if}}

    shared_components:
      {{#each shared-components}}
      - name: "{{name}}"
        path: "{{path}}"
        purpose: "{{purpose}}"
        template: "{{template}}"
      {{/each}}
  {{/if}}

  file_templates:
    {{#each file-templates}}
    {{name}}:
      description: "{{description}}"
      template: |
        {{template-content}}
    {{/each}}

  documentation_files:
    {{#each docs}}
    - name: "{{name}}"
      path: "{{path}}"
      content: |
        {{content}}
    {{/each}}

testing:
  structure_validation:
    - name: "Test_DirectoryStructure"
      description: "Validate directory structure exists"
      test: |
        func Test_DirectoryStructure(t *testing.T) {
            requiredDirs := []string{
                {{#each directories}}
                "{{path}}",
                {{/each}}
            }

            for _, dir := range requiredDirs {
                _, err := os.Stat(dir)
                assert.NoError(t, err, "Directory should exist: %s", dir)
            }
        }

    - name: "Test_PackageStructure"
      description: "Validate package organization"
      test: |
        func Test_PackageStructure(t *testing.T) {
            // Verify packages are properly organized
            // Verify no circular dependencies
            // Verify dependency rules are followed
        }

    {{#if architectural-constraints}}
    - name: "Test_ArchitecturalConstraints"
      description: "Validate architectural constraints"
      test: |
        func Test_ArchitecturalConstraints(t *testing.T) {
            {{#each dependency-rules}}
            // Verify: {{rule}}
            {{/each}}
        }
    {{/if}}

  linting:
    enabled: true
    tools:
      - golangci-lint
      {{#if arch-linting}}
      - go-arch-lint
      {{/if}}

    rules:
      {{#each lint-rules}}
      - "{{rule}}"
      {{/each}}

dependencies:
  imports:
    {{#each imports}}
    - "{{package}}"
    {{/each}}

  external_dependencies:
    {{#each external-deps}}
    - package: "{{package}}"
      version: "{{version}}"
      purpose: "{{purpose}}"
    {{/each}}

  internal_dependencies:
    {{#each internal-deps}}
    - package: "{{package}}"
      purpose: "{{purpose}}"
    {{/each}}

acceptance_criteria:
  {{#if project-scaffold}}
  - criterion: "All required directories created"
    verification: "ls -la shows all directories"

  - criterion: "Go module initialized"
    verification: "go.mod file exists"

  - criterion: "Standard files present"
    verification: "Required files exist (README.md, .gitignore, etc.)"

  - criterion: "Project builds successfully"
    verification: "go build succeeds"
  {{/if}}

  {{#if package}}
  - criterion: "Package compiles without errors"
    verification: "go build {{package-path}}"

  - criterion: "Package exports correct symbols"
    verification: "godoc shows expected public API"

  - criterion: "No circular dependencies"
    verification: "go mod graph shows no cycles"
  {{/if}}

  {{#if component}}
  - criterion: "Interface defined correctly"
    verification: "Interface compiles"

  - criterion: "Implementation satisfies interface"
    verification: "var _ Interface = (*Implementation)(nil) compiles"

  - criterion: "Constructor function works"
    verification: "Can instantiate component"
  {{/if}}

  {{#if layer}}
  - criterion: "Layer organization follows convention"
    verification: "Directory structure matches specification"

  - criterion: "Layer boundaries respected"
    verification: "Dependency rules validated"
  {{/if}}

  - criterion: "Naming conventions followed"
    verification: "All files and packages follow naming rules"

  - criterion: "Documentation files present"
    verification: "Required documentation exists"

  {{#if architectural-constraints}}
  - criterion: "Architectural constraints satisfied"
    verification: "Constraint validation tests pass"
  {{/if}}

  - criterion: "Linting passes"
    verification: "golangci-lint run passes"

best_practices:
  organization:
    {{#each organization-practices}}
    - "{{practice}}"
    {{/each}}

  documentation:
    - "Package documentation in doc.go"
    - "Exported symbols have godoc comments"
    - "README.md in each major package"
    - "Architecture decision records (ADRs) when applicable"

  testing:
    - "Tests in _test.go files"
    - "Test files alongside source files"
    - "Integration tests in separate package"
    - "Test fixtures in testdata directories"

  configuration:
    - "Environment-specific configs separated"
    - "Secrets managed externally"
    - "Default values documented"
    - "Configuration validation on startup"

constitution_compliance:
  {{#each constitution-checks}}
  - rule: "{{rule}}"
    compliant: {{compliant}}
    {{#if not compliant}}
    justification: "{{justification}}"
    {{/if}}
  {{/each}}

documentation:
  structure_overview:
    path: "docs/architecture/{{structure-name}}.md"
    content: |
      # {{structure-name}}

      ## Overview
      {{description}}

      ## Purpose
      {{purpose}}

      {{#if project-scaffold}}
      ## Directory Structure
      ```
      {{directory-tree}}
      ```

      ## Directory Purposes
      {{#each directories}}
      - `{{path}}`: {{purpose}}
      {{/each}}
      {{/if}}

      {{#if package}}
      ## Package Organization
      {{package-organization-doc}}

      ## Public API
      {{#each public-interfaces}}
      ### {{name}}
      {{purpose}}
      {{/each}}
      {{/if}}

      {{#if component}}
      ## Component Structure
      {{component-structure-doc}}

      ## Dependencies
      {{#each injected-deps}}
      - {{name}}: {{purpose}}
      {{/each}}
      {{/if}}

      {{#if layer}}
      ## Layer Architecture
      {{layer-architecture-doc}}

      ## Contracts
      {{#each contracts}}
      - {{type}}: {{definition}}
      {{/each}}
      {{/if}}

      {{#if architectural-constraints}}
      ## Architectural Constraints
      {{#each dependency-rules}}
      - {{rule}}: {{description}}
      {{/each}}
      {{/if}}

  diagrams:
    {{#each diagrams}}
    - name: "{{name}}"
      type: "{{type}}"  # directory-tree, component-diagram, dependency-graph
      path: "{{path}}"
      format: "{{format}}"  # mermaid, plantuml, ascii
      content: |
        {{diagram-content}}
    {{/each}}

maintenance:
  refactoring_guidelines:
    {{#each refactoring-guidelines}}
    - guideline: "{{guideline}}"
      rationale: "{{rationale}}"
    {{/each}}

  migration_path:
    {{#if migration}}
    from: "{{migration-from}}"
    to: "{{migration-to}}"
    steps:
      {{#each migration-steps}}
      - step: "{{step}}"
        description: "{{description}}"
      {{/each}}
    {{/if}}

  evolution_strategy:
    {{#each evolution-rules}}
    - rule: "{{rule}}"
      approach: "{{approach}}"
    {{/each}}

tracking:
  status: "pending"
  assigned_to: null
  started_at: null
  completed_at: null
  directories_created: false
  files_generated: false
  builds_successfully: false
  tests_passing: false
  documented: false
  reviewed: false
```
