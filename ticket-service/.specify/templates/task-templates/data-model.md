# {{task-id}}: {{model-name}}

```yaml
task:
  id: "{{task-id}}"
  use_case: "{{use-case-id}}"
  phase: {{phase}}
  type: "data-model"
  name: "{{model-name}}"
  priority: "{{priority}}"

metadata:
  model_name: "{{model-name}}"
  model_type: "{{model-type}}"  # entity, aggregate, value-object, dto
  storage_type: "{{storage-type}}"  # postgres, mongodb, redis, in-memory
  file_path: "{{file-path}}"
  package: "{{package-name}}"
  parallel: {{can-parallelize}}
  estimated_minutes: {{estimated-minutes}}

specification:
  data_model:
    name: "{{model-name}}"
    type: "{{model-type}}"
    description: "{{description}}"
    purpose: "{{purpose}}"
    domain: "{{domain-context}}"

  {{#if entity}}
  entity:
    identity:
      field: "{{id-field}}"
      type: "{{id-type}}"  # uuid, auto-increment, composite
      generation: "{{id-generation}}"  # auto, manual, sequence

    lifecycle:
      mutable: {{is-mutable}}
      versioned: {{is-versioned}}
      {{#if soft-delete}}
      soft_delete: true
      delete_field: "{{delete-field}}"
      {{/if}}
      {{#if audit}}
      auditable: true
      audit_fields:
        - created_at
        - created_by
        - updated_at
        - updated_by
      {{/if}}

    {{#if aggregate-root}}
    aggregate:
      is_root: true
      bounded_context: "{{bounded-context}}"
      entities:
        {{#each child-entities}}
        - "{{name}}"
        {{/each}}
      value_objects:
        {{#each value-objects}}
        - "{{name}}"
        {{/each}}
    {{/if}}
  {{/if}}

  schema:
    {{#if table}}
    table:
      name: "{{table-name}}"
      schema: "{{schema-name}}"
      {{#if partitioned}}
      partitioning:
        strategy: "{{partition-strategy}}"  # range, hash, list
        key: "{{partition-key}}"
      {{/if}}
    {{/if}}

    {{#if collection}}
    collection:
      name: "{{collection-name}}"
      database: "{{database-name}}"
      {{#if sharded}}
      sharding:
        key: "{{shard-key}}"
        strategy: "{{shard-strategy}}"
      {{/if}}
    {{/if}}

    fields:
      {{#each fields}}
      {{name}}:
        type: "{{type}}"
        {{#if db-type}}
        db_type: "{{db-type}}"
        {{/if}}
        nullable: {{nullable}}
        {{#if default}}
        default: {{default}}
        {{/if}}
        description: "{{description}}"

        {{#if primary-key}}
        primary_key: true
        {{/if}}

        {{#if unique}}
        unique: true
        {{/if}}

        {{#if indexed}}
        indexed: true
        index_type: "{{index-type}}"  # btree, hash, gin, gist
        {{/if}}

        {{#if foreign-key}}
        foreign_key:
          table: "{{fk-table}}"
          column: "{{fk-column}}"
          on_delete: "{{on-delete}}"  # cascade, set-null, restrict
          on_update: "{{on-update}}"
        {{/if}}

        {{#if validation}}
        validation:
          {{#each validations}}
          - rule: "{{rule}}"
            params: {{params}}
            message: "{{message}}"
          {{/each}}
        {{/if}}

        {{#if computed}}
        computed: true
        expression: "{{expression}}"
        {{/if}}

        {{#if encrypted}}
        encrypted: true
        algorithm: "{{encryption-algorithm}}"
        {{/if}}
      {{/each}}

  constraints:
    unique_constraints:
      {{#each unique-constraints}}
      - name: "{{name}}"
        columns: [{{columns}}]
      {{/each}}

    check_constraints:
      {{#each check-constraints}}
      - name: "{{name}}"
        condition: "{{condition}}"
        description: "{{description}}"
      {{/each}}

    {{#if composite-keys}}
    composite_keys:
      {{#each composite-keys}}
      - name: "{{name}}"
        columns: [{{columns}}]
        type: "{{type}}"  # primary, unique, foreign
      {{/each}}
    {{/if}}

  indexes:
    {{#each indexes}}
    - name: "{{name}}"
      type: "{{type}}"  # btree, hash, gin, gist, unique, fulltext
      columns: [{{columns}}]
      {{#if partial}}
      where: "{{where-clause}}"
      {{/if}}
      {{#if concurrent}}
      concurrent: true
      {{/if}}
      purpose: "{{purpose}}"
    {{/each}}

  relationships:
    {{#each relationships}}
    - name: "{{name}}"
      type: "{{type}}"  # one-to-one, one-to-many, many-to-many
      target: "{{target-entity}}"
      {{#if foreign-key}}
      foreign_key: "{{foreign-key}}"
      {{/if}}
      {{#if junction-table}}
      junction_table: "{{junction-table}}"
      {{/if}}
      cascade: "{{cascade-behavior}}"
      lazy_loading: {{lazy-loading}}
      description: "{{description}}"
    {{/each}}

  invariants:
    {{#each invariants}}
    - rule: "{{rule}}"
      description: "{{description}}"
      enforcement: "{{enforcement}}"  # database, application, both
      validation_code: |
        {{validation-code}}
    {{/each}}

  business_rules:
    {{#each business-rules}}
    - rule: "{{rule}}"
      description: "{{description}}"
      enforcement_point: "{{enforcement}}"  # create, update, delete, always
    {{/each}}

implementation:
  gen_agent: "/gen-data-model"
  gen_agent_params:
    model_type: "{{model-type}}"
    storage: "{{storage-type}}"
    {{#if entity}}
    aggregate: {{aggregate-root}}
    {{/if}}
    {{#if versioned}}
    versioning: true
    {{/if}}

  go_struct:
    definition: |
      // {{model-name}} {{description}}
      type {{model-name}} struct {
          {{#each fields}}
          {{field-name}} {{go-type}} `{{struct-tags}}`
          {{/each}}
      }

    struct_tags:
      {{#each fields}}
      {{name}}:
        json: "{{json-tag}}"
        {{#if db-tag}}
        db: "{{db-tag}}"
        {{/if}}
        {{#if validation}}
        validate: "{{validate-tag}}"
        {{/if}}
        {{#if custom-tags}}
        {{#each custom-tags}}
        {{tag-name}}: "{{tag-value}}"
        {{/each}}
        {{/if}}
      {{/each}}

    constructor: |
      // New{{model-name}} creates a new {{model-name}} instance
      func New{{model-name}}(
          {{#each constructor-params}}
          {{name}} {{type}},
          {{/each}}
      ) (*{{model-name}}, error) {
          model := &{{model-name}}{
              {{#each field-assignments}}
              {{field}}: {{value}},
              {{/each}}
          }

          {{#if validation}}
          if err := model.Validate(); err != nil {
              return nil, fmt.Errorf("invalid {{model-name}}: %w", err)
          }
          {{/if}}

          return model, nil
      }

    methods:
      {{#each methods}}
      - name: "{{name}}"
        receiver: "{{receiver}}"
        description: "{{description}}"
        signature: "{{signature}}"
        implementation: |
          {{code}}
      {{/each}}

    validation:
      method: |
        // Validate validates the {{model-name}}
        func (m *{{model-name}}) Validate() error {
            validator := validator.New()
            if err := validator.Struct(m); err != nil {
                return err
            }

            {{#each custom-validations}}
            // {{description}}
            {{validation-code}}
            {{/each}}

            {{#each invariants}}
            // Invariant: {{rule}}
            {{validation-code}}
            {{/each}}

            return nil
        }

  {{#if postgres}}
  database_migration:
    up: |
      CREATE TABLE IF NOT EXISTS {{table-name}} (
          {{#each fields}}
          {{db-name}} {{db-type}}{{#if not nullable}} NOT NULL{{/if}}{{#if default}} DEFAULT {{default}}{{/if}},
          {{/each}}

          {{#if primary-key}}
          PRIMARY KEY ({{primary-key-columns}}),
          {{/if}}

          {{#each unique-constraints}}
          CONSTRAINT {{name}} UNIQUE ({{columns}}),
          {{/each}}

          {{#each check-constraints}}
          CONSTRAINT {{name}} CHECK ({{condition}}),
          {{/each}}

          {{#each foreign-keys}}
          CONSTRAINT {{name}} FOREIGN KEY ({{columns}})
              REFERENCES {{ref-table}}({{ref-columns}})
              ON DELETE {{on-delete}}
              ON UPDATE {{on-update}},
          {{/each}}

          {{#if audit}}
          created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
          created_by VARCHAR(255),
          updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
          updated_by VARCHAR(255),
          {{/if}}

          {{#if soft-delete}}
          deleted_at TIMESTAMPTZ,
          {{/if}}

          {{#if versioned}}
          version INTEGER NOT NULL DEFAULT 1
          {{/if}}
      );

      {{#each indexes}}
      CREATE {{#if unique}}UNIQUE {{/if}}INDEX {{#if concurrent}}CONCURRENTLY {{/if}}{{name}}
          ON {{../table-name}} USING {{type}} ({{columns}})
          {{#if partial}}WHERE {{where-clause}}{{/if}};
      {{/each}}

      {{#if audit}}
      CREATE TRIGGER update_{{table-name}}_updated_at
          BEFORE UPDATE ON {{table-name}}
          FOR EACH ROW
          EXECUTE FUNCTION update_updated_at_column();
      {{/if}}

    down: |
      DROP TABLE IF EXISTS {{table-name}} CASCADE;

    migration_file: "{{timestamp}}_create_{{table-name-snake}}.sql"
  {{/if}}

  {{#if mongodb}}
  mongodb_schema:
    validation: |
      db.createCollection("{{collection-name}}", {
          validator: {
              $jsonSchema: {
                  bsonType: "object",
                  required: [{{required-fields}}],
                  properties: {
                      {{#each fields}}
                      {{name}}: {
                          bsonType: "{{bson-type}}",
                          description: "{{description}}"
                          {{#if validation}}
                          {{validation-rules}}
                          {{/if}}
                      },
                      {{/each}}
                  }
              }
          }
      });

    indexes: |
      {{#each indexes}}
      db.{{collection-name}}.createIndex(
          { {{index-spec}} },
          {
              name: "{{name}}",
              {{#if unique}}unique: true,{{/if}}
              {{#if sparse}}sparse: true,{{/if}}
              {{#if partial}}partialFilterExpression: {{where-clause}},{{/if}}
          }
      );
      {{/each}}
  {{/if}}

  repository_interface:
    definition: |
      // {{model-name}}Repository defines operations for {{model-name}}
      type {{model-name}}Repository interface {
          // Create creates a new {{model-name}}
          Create(ctx context.Context, model *{{model-name}}) error

          // FindByID retrieves a {{model-name}} by ID
          FindByID(ctx context.Context, id {{id-type}}) (*{{model-name}}, error)

          // Update updates an existing {{model-name}}
          Update(ctx context.Context, model *{{model-name}}) error

          // Delete deletes a {{model-name}}
          Delete(ctx context.Context, id {{id-type}}) error

          {{#if list}}
          // List retrieves all {{model-name}}s with pagination
          List(ctx context.Context, limit, offset int) ([]*{{model-name}}, error)
          {{/if}}

          {{#each custom-queries}}
          // {{name}} {{description}}
          {{signature}}
          {{/each}}
      }

  repository_implementation:
    {{#if postgres}}
    postgres: |
      type {{model-name}}RepositoryPostgres struct {
          db *sql.DB
      }

      func New{{model-name}}Repository(db *sql.DB) *{{model-name}}RepositoryPostgres {
          return &{{model-name}}RepositoryPostgres{db: db}
      }

      func (r *{{model-name}}RepositoryPostgres) Create(ctx context.Context, model *{{model-name}}) error {
          query := `
              INSERT INTO {{table-name}} ({{insert-columns}})
              VALUES ({{insert-placeholders}})
              {{#if id-generation equals "auto"}}
              RETURNING {{id-field}}
              {{/if}}
          `

          {{#if id-generation equals "auto"}}
          err := r.db.QueryRowContext(ctx, query, {{insert-values}}).Scan(&model.{{id-field-name}})
          {{else}}
          _, err := r.db.ExecContext(ctx, query, {{insert-values}})
          {{/if}}

          if err != nil {
              return fmt.Errorf("failed to create {{model-name}}: %w", err)
          }

          return nil
      }

      func (r *{{model-name}}RepositoryPostgres) FindByID(ctx context.Context, id {{id-type}}) (*{{model-name}}, error) {
          query := `
              SELECT {{select-columns}}
              FROM {{table-name}}
              WHERE {{id-field}} = $1
              {{#if soft-delete}}
              AND deleted_at IS NULL
              {{/if}}
          `

          model := &{{model-name}}{}
          err := r.db.QueryRowContext(ctx, query, id).Scan({{scan-destinations}})

          if err == sql.ErrNoRows {
              return nil, ErrNotFound
          }

          if err != nil {
              return nil, fmt.Errorf("failed to find {{model-name}}: %w", err)
          }

          return model, nil
      }

      func (r *{{model-name}}RepositoryPostgres) Update(ctx context.Context, model *{{model-name}}) error {
          query := `
              UPDATE {{table-name}}
              SET {{update-set-clause}}
                  {{#if audit}}
                  , updated_at = NOW()
                  {{/if}}
                  {{#if versioned}}
                  , version = version + 1
                  {{/if}}
              WHERE {{id-field}} = ${{id-param-position}}
              {{#if versioned}}
              AND version = ${{version-param-position}}
              {{/if}}
          `

          result, err := r.db.ExecContext(ctx, query, {{update-values}})
          if err != nil {
              return fmt.Errorf("failed to update {{model-name}}: %w", err)
          }

          rows, err := result.RowsAffected()
          if err != nil {
              return fmt.Errorf("failed to get rows affected: %w", err)
          }

          if rows == 0 {
              {{#if versioned}}
              return ErrOptimisticLock
              {{else}}
              return ErrNotFound
              {{/if}}
          }

          return nil
      }

      func (r *{{model-name}}RepositoryPostgres) Delete(ctx context.Context, id {{id-type}}) error {
          {{#if soft-delete}}
          query := `
              UPDATE {{table-name}}
              SET deleted_at = NOW()
              WHERE {{id-field}} = $1
              AND deleted_at IS NULL
          `
          {{else}}
          query := `
              DELETE FROM {{table-name}}
              WHERE {{id-field}} = $1
          `
          {{/if}}

          result, err := r.db.ExecContext(ctx, query, id)
          if err != nil {
              return fmt.Errorf("failed to delete {{model-name}}: %w", err)
          }

          rows, err := result.RowsAffected()
          if err != nil {
              return fmt.Errorf("failed to get rows affected: %w", err)
          }

          if rows == 0 {
              return ErrNotFound
          }

          return nil
      }

      {{#each custom-queries}}
      func (r *{{../model-name}}RepositoryPostgres) {{name}}({{params}}) ({{returns}}) {
          {{implementation}}
      }
      {{/each}}
    {{/if}}

  errors:
    definitions: |
      var (
          // ErrNotFound is returned when a {{model-name}} is not found
          ErrNotFound = errors.New("{{model-name}} not found")

          {{#if versioned}}
          // ErrOptimisticLock is returned when optimistic locking fails
          ErrOptimisticLock = errors.New("{{model-name}} was modified by another transaction")
          {{/if}}

          {{#each custom-errors}}
          // {{name}} {{description}}
          {{name}} = errors.New("{{message}}")
          {{/each}}
      )

testing:
  contract_tests:
    - name: "Test{{model-name}}_Schema"
      description: "Validate data model schema"
      type: "contract"
      file: "{{package-path}}/{{model-name-snake}}_test.go"
      initial_state: "FAILING"

  unit_tests:
    - name: "Test{{model-name}}_Creation"
      description: "Test model creation and validation"
      file: "{{package-path}}/{{model-name-snake}}_test.go"

    - name: "Test{{model-name}}_Validation"
      description: "Test validation rules"
      test_cases:
        {{#each validation-test-cases}}
        - "{{case}}"
        {{/each}}
      file: "{{package-path}}/{{model-name-snake}}_test.go"

    {{#each invariants}}
    - name: "Test{{../model-name}}_Invariant_{{@index}}"
      description: "Test invariant: {{rule}}"
      file: "{{../package-path}}/{{../model-name-snake}}_test.go"
    {{/each}}

  integration_tests:
    - name: "TestRepository_{{model-name}}_CRUD"
      description: "Test repository CRUD operations"
      setup:
        - "Start test database"
        - "Run migrations"
      test_steps:
        - "Create {{model-name}}"
        - "Retrieve by ID"
        - "Update {{model-name}}"
        - "Delete {{model-name}}"
      file: "{{package-path}}/repository_test.go"

    {{#each custom-queries}}
    - name: "TestRepository_{{../model-name}}_{{name}}"
      description: "Test custom query: {{name}}"
      file: "{{../package-path}}/repository_test.go"
    {{/each}}

    {{#if versioned}}
    - name: "TestRepository_{{model-name}}_OptimisticLocking"
      description: "Test optimistic locking behavior"
      file: "{{package-path}}/repository_test.go"
    {{/if}}

dependencies:
  imports:
    - "context"
    - "database/sql"
    - "fmt"
    - "errors"
    - "time"
    {{#if validation}}
    - "github.com/go-playground/validator/v10"
    {{/if}}
    {{#if uuid}}
    - "github.com/google/uuid"
    {{/if}}
    {{#each custom-imports}}
    - "{{import}}"
    {{/each}}

  database_driver:
    {{#if postgres}}
    - "github.com/lib/pq"
    {{/if}}
    {{#if mongodb}}
    - "go.mongodb.org/mongo-driver/mongo"
    {{/if}}

acceptance_criteria:
  - criterion: "Data model struct compiles"
    verification: "go build succeeds"

  - criterion: "Database migration executes successfully"
    verification: "Migration up/down works"

  - criterion: "Validation rules enforced"
    verification: "Validation tests pass"

  - criterion: "Invariants hold"
    verification: "Invariant tests pass"

  - criterion: "Repository CRUD operations work"
    verification: "Integration tests pass"

  {{#if versioned}}
  - criterion: "Optimistic locking prevents conflicts"
    verification: "Concurrent update test passes"
  {{/if}}

  {{#if indexes}}
  - criterion: "Indexes created correctly"
    verification: "Database inspection shows indexes"
  {{/if}}

  - criterion: "Constraints enforced at database level"
    verification: "Constraint violation tests fail correctly"

documentation:
  model_documentation:
    path: "docs/models/{{model-name}}.md"
    content: |
      # {{model-name}}

      ## Description
      {{description}}

      ## Type
      {{model-type}}

      ## Schema
      {{#if table}}
      **Table:** `{{table-name}}`
      {{/if}}
      {{#if collection}}
      **Collection:** `{{collection-name}}`
      {{/if}}

      ## Fields
      {{#each fields}}
      - `{{name}}` ({{type}}): {{description}}
        {{#if validation}}
        - Validation: {{validation}}
        {{/if}}
      {{/each}}

      ## Relationships
      {{#each relationships}}
      - {{name}} ({{type}}): {{description}}
      {{/each}}

      ## Invariants
      {{#each invariants}}
      - {{rule}}: {{description}}
      {{/each}}

      ## Usage
      ```go
      {{usage-example}}
      ```

constitution_compliance:
  {{#each constitution-checks}}
  - rule: "{{rule}}"
    compliant: {{compliant}}
    {{#if not compliant}}
    justification: "{{justification}}"
    {{/if}}
  {{/each}}

tracking:
  status: "pending"
  assigned_to: null
  started_at: null
  completed_at: null
  migration_created: false
  migration_tested: false
  repository_implemented: false
  tests_passing: false
  documented: false
```
