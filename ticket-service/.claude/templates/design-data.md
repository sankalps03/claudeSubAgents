# Data Architecture Design: {{service-name}}

## Data Overview
**Service**: {{service-name}}
**Database Type**: {{database-type}}
**Data Model**: {{data-model}}
**Scaling Strategy**: {{scaling}}
**Consistency Model**: {{consistency}}

## Domain Entities

### Entity Definitions

{{#each entities}}
#### {{name}} Entity
**Description**: {{description}}
**Lifecycle**: {{lifecycle}}
**Ownership**: {{owner}}

```go
type {{name}} struct {
    // Identity
    ID        {{id-type}}   `json:"id" db:"id"`

    // Attributes
    {{#each attributes}}
    {{name}}  {{type}}       `json:"{{json-name}}" db:"{{db-column}}" {{#if validation}}validate:"{{validation}}"{{/if}}`
    {{/each}}

    // Relationships
    {{#each relationships}}
    {{name}}  {{#if many}}[]{{/if}}{{type}} `json:"{{json-name}}{{#if many}},omitempty{{/if}}"`
    {{/each}}

    // Metadata
    CreatedAt time.Time     `json:"created_at" db:"created_at"`
    UpdatedAt time.Time     `json:"updated_at" db:"updated_at"`
    {{#if soft-delete}}
    DeletedAt *time.Time    `json:"deleted_at,omitempty" db:"deleted_at"`
    {{/if}}
    Version   int           `json:"version" db:"version"` // Optimistic locking
}
```

**Business Rules**:
{{#each business-rules}}
- {{rule}}
{{/each}}

**Invariants**:
{{#each invariants}}
- {{invariant}}
{{/each}}

{{/each}}

## Database Schema Design

{{#if database-type == "postgresql"}}

### PostgreSQL Schema

#### Table Definitions
```sql
{{#each tables}}
-- {{description}}
CREATE TABLE {{name}} (
    -- Primary Key
    id {{id-column-type}} PRIMARY KEY {{#if id-strategy == "uuid"}}DEFAULT gen_random_uuid(){{/if}}{{#if id-strategy == "serial"}}GENERATED ALWAYS AS IDENTITY{{/if}},

    -- Attributes
    {{#each columns}}
    {{name}} {{type}} {{#if not-null}}NOT NULL{{/if}} {{#if default}}DEFAULT {{default}}{{/if}}{{#if unique}}UNIQUE{{/if}},
    {{/each}}

    -- Foreign Keys
    {{#each foreign-keys}}
    {{column}} {{type}} {{#if not-null}}NOT NULL{{/if}} REFERENCES {{table}}({{ref-column}}) ON DELETE {{on-delete}} ON UPDATE {{on-update}},
    {{/each}}

    -- Metadata
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    {{#if soft-delete}}
    deleted_at TIMESTAMPTZ,
    {{/if}}
    version INTEGER NOT NULL DEFAULT 1,

    -- Constraints
    {{#each constraints}}
    CONSTRAINT {{name}} {{definition}},
    {{/each}}

    -- Indexes inline
    {{#each indexes}}
    {{#if unique}}UNIQUE {{/if}}INDEX {{name}} ({{columns}}){{#if where}} WHERE {{where}}{{/if}}
    {{/each}}
);

-- Table comments
COMMENT ON TABLE {{name}} IS '{{description}}';
{{#each column-comments}}
COMMENT ON COLUMN {{table}}.{{column}} IS '{{comment}}';
{{/each}}

-- Additional indexes
{{#each additional-indexes}}
CREATE {{#if unique}}UNIQUE {{/if}}INDEX {{#if concurrent}}CONCURRENTLY {{/if}}{{name}}
    ON {{table}} {{#if method}}USING {{method}}{{/if}} ({{columns}})
    {{#if include}}INCLUDE ({{include}}){{/if}}
    {{#if where}}WHERE {{where}}{{/if}};
{{/each}}

{{/each}}

-- Triggers for updated_at
{{#each tables}}
CREATE OR REPLACE FUNCTION update_{{name}}_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    NEW.version = OLD.version + 1;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER {{name}}_updated_at
    BEFORE UPDATE ON {{name}}
    FOR EACH ROW
    EXECUTE FUNCTION update_{{name}}_updated_at();
{{/each}}
```

#### Views
```sql
{{#each views}}
-- {{description}}
CREATE OR REPLACE VIEW {{name}} AS
{{query}};

{{#if materialized}}
-- Materialized view variant
CREATE MATERIALIZED VIEW {{name}}_materialized AS
{{query}}
WITH DATA;

-- Refresh policy
CREATE UNIQUE INDEX ON {{name}}_materialized ({{unique-columns}});

-- Refresh trigger or schedule
{{refresh-strategy}}
{{/if}}
{{/each}}
```

#### Partitioning Strategy
```sql
{{#if partitioning}}
{{#each partitioned-tables}}
-- Partition {{name}} by {{partition-strategy}}
CREATE TABLE {{name}} (
    {{columns}}
) PARTITION BY {{partition-strategy}} ({{partition-key}});

-- Create partitions
{{#each partitions}}
CREATE TABLE {{name}}_{{partition-suffix}}
    PARTITION OF {{name}}
    FOR VALUES {{partition-range}};

CREATE INDEX ON {{name}}_{{partition-suffix}} ({{index-columns}});
{{/each}}

-- Partition maintenance
CREATE OR REPLACE FUNCTION create_{{name}}_partition(partition_date DATE)
RETURNS VOID AS $$
DECLARE
    partition_name TEXT;
    start_date DATE;
    end_date DATE;
BEGIN
    partition_name := '{{name}}_' || TO_CHAR(partition_date, 'YYYY_MM');
    start_date := DATE_TRUNC('month', partition_date);
    end_date := start_date + INTERVAL '1 month';

    EXECUTE format(
        'CREATE TABLE IF NOT EXISTS %I PARTITION OF {{name}} FOR VALUES FROM (%L) TO (%L)',
        partition_name, start_date, end_date
    );
END;
$$ LANGUAGE plpgsql;
{{/each}}
{{/if}}
```

{{/if}}

{{#if database-type == "mongodb"}}

### MongoDB Schema

#### Collection Schemas
```javascript
{{#each collections}}
// {{description}}
db.createCollection("{{name}}", {
    validator: {
        $jsonSchema: {
            bsonType: "object",
            required: [{{#each required}}"{{.}}"{{#unless @last}}, {{/unless}}{{/each}}],
            properties: {
                _id: {
                    bsonType: "objectId",
                    description: "Unique identifier"
                },
                {{#each fields}}
                {{name}}: {
                    bsonType: "{{bson-type}}",
                    {{#if description}}description: "{{description}}",{{/if}}
                    {{#if pattern}}pattern: "{{pattern}}",{{/if}}
                    {{#if minimum}}minimum: {{minimum}},{{/if}}
                    {{#if maximum}}maximum: {{maximum}},{{/if}}
                    {{#if enum}}enum: [{{#each enum}}"{{.}}"{{#unless @last}}, {{/unless}}{{/each}}],{{/if}}
                },
                {{/each}}
                createdAt: {
                    bsonType: "date",
                    description: "Creation timestamp"
                },
                updatedAt: {
                    bsonType: "date",
                    description: "Last update timestamp"
                }
            }
        }
    },
    validationLevel: "{{validation-level}}",
    validationAction: "{{validation-action}}"
});

// Indexes
{{#each indexes}}
db.{{collection}}.createIndex(
    { {{#each keys}}{{name}}: {{direction}}{{#unless @last}}, {{/unless}}{{/each}} },
    {
        {{#if unique}}unique: true,{{/if}}
        {{#if sparse}}sparse: true,{{/if}}
        {{#if partial-filter}}partialFilterExpression: {{partial-filter}},{{/if}}
        name: "{{index-name}}"
    }
);
{{/each}}

{{/each}}
```

#### Embedded vs Referenced Documents
```javascript
// Embedded document pattern (one-to-few)
{
    _id: ObjectId("..."),
    {{#each embedded-collections}}
    {{name}}: [
        {
            {{#each fields}}
            {{name}}: {{example-value}},
            {{/each}}
        }
    ],
    {{/each}}
}

// Referenced document pattern (one-to-many)
{
    _id: ObjectId("..."),
    {{#each referenced-collections}}
    {{name}}_ids: [ObjectId("..."), ObjectId("...")],
    {{/each}}
}
```

{{/if}}

## Data Access Patterns

### Repository Interface
```go
type {{entity}}Repository interface {
    // Basic CRUD
    Create(ctx context.Context, entity *{{entity}}) error
    GetByID(ctx context.Context, id {{id-type}}) (*{{entity}}, error)
    Update(ctx context.Context, entity *{{entity}}) error
    Delete(ctx context.Context, id {{id-type}}) error

    // Query methods
    {{#each query-methods}}
    {{name}}(ctx context.Context, {{params}}) ({{returns}}, error)
    {{/each}}

    // Batch operations
    BatchCreate(ctx context.Context, entities []*{{entity}}) error
    BatchUpdate(ctx context.Context, entities []*{{entity}}) error
    BatchDelete(ctx context.Context, ids []{{id-type}}) error

    // Pagination
    List(ctx context.Context, opts ListOptions) ([]*{{entity}}, *Pagination, error)

    // Transactions
    WithTx(tx *sql.Tx) {{entity}}Repository
}

type ListOptions struct {
    Page     int
    PageSize int
    SortBy   string
    SortDir  string
    Filters  map[string]interface{}
}

type Pagination struct {
    Page       int
    PageSize   int
    TotalPages int
    TotalItems int64
}
```

### Repository Implementation
```go
type {{entity|lowercase}}Repository struct {
    db *sql.DB
    tx *sql.Tx
}

func New{{entity}}Repository(db *sql.DB) {{entity}}Repository {
    return &{{entity|lowercase}}Repository{db: db}
}

func (r *{{entity|lowercase}}Repository) Create(ctx context.Context, entity *{{entity}}) error {
    query := `
        INSERT INTO {{table}} ({{columns}})
        VALUES ({{placeholders}})
        RETURNING id, created_at, updated_at, version
    `

    err := r.getDB().QueryRowContext(ctx, query, {{args}}).Scan(
        &entity.ID,
        &entity.CreatedAt,
        &entity.UpdatedAt,
        &entity.Version,
    )

    if err != nil {
        return fmt.Errorf("create {{entity}}: %w", err)
    }

    return nil
}

func (r *{{entity|lowercase}}Repository) GetByID(ctx context.Context, id {{id-type}}) (*{{entity}}, error) {
    query := `
        SELECT {{columns}}
        FROM {{table}}
        WHERE id = $1 {{#if soft-delete}}AND deleted_at IS NULL{{/if}}
    `

    entity := &{{entity}}{}
    err := r.getDB().QueryRowContext(ctx, query, id).Scan({{scan-destinations}})

    if err == sql.ErrNoRows {
        return nil, ErrNotFound
    }
    if err != nil {
        return nil, fmt.Errorf("get {{entity}} by id: %w", err)
    }

    return entity, nil
}

func (r *{{entity|lowercase}}Repository) Update(ctx context.Context, entity *{{entity}}) error {
    query := `
        UPDATE {{table}}
        SET {{set-clauses}},
            updated_at = NOW(),
            version = version + 1
        WHERE id = ${{id-param}}
            AND version = ${{version-param}}
            {{#if soft-delete}}AND deleted_at IS NULL{{/if}}
        RETURNING updated_at, version
    `

    err := r.getDB().QueryRowContext(ctx, query, {{args}}).Scan(
        &entity.UpdatedAt,
        &entity.Version,
    )

    if err == sql.ErrNoRows {
        return ErrOptimisticLock
    }
    if err != nil {
        return fmt.Errorf("update {{entity}}: %w", err)
    }

    return nil
}

func (r *{{entity|lowercase}}Repository) getDB() dbInterface {
    if r.tx != nil {
        return r.tx
    }
    return r.db
}

type dbInterface interface {
    ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
    QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
    QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
}
```

## Data Migration Strategy

### Migration Files
```sql
-- migrations/{{timestamp}}_{{migration-name}}.up.sql
{{#each migration-steps}}
{{sql-statement}};
{{/each}}

-- migrations/{{timestamp}}_{{migration-name}}.down.sql
{{#each rollback-steps}}
{{sql-statement}};
{{/each}}
```

### Migration Tool Configuration
```go
// migrations/migrations.go
package migrations

import (
    "database/sql"
    "embed"

    "github.com/golang-migrate/migrate/v4"
    "github.com/golang-migrate/migrate/v4/database/postgres"
    "github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed *.sql
var migrationFS embed.FS

func RunMigrations(db *sql.DB) error {
    driver, err := postgres.WithInstance(db, &postgres.Config{})
    if err != nil {
        return err
    }

    source, err := iofs.New(migrationFS, ".")
    if err != nil {
        return err
    }

    m, err := migrate.NewWithInstance("iofs", source, "postgres", driver)
    if err != nil {
        return err
    }

    return m.Up()
}
```

## Data Consistency

### Transaction Patterns
```go
// Transaction wrapper
func (r *{{entity|lowercase}}Repository) WithTransaction(ctx context.Context, fn func(repo {{entity}}Repository) error) error {
    tx, err := r.db.BeginTx(ctx, &sql.TxOptions{
        Isolation: sql.LevelReadCommitted,
    })
    if err != nil {
        return fmt.Errorf("begin transaction: %w", err)
    }

    txRepo := &{{entity|lowercase}}Repository{db: r.db, tx: tx}

    err = fn(txRepo)
    if err != nil {
        if rbErr := tx.Rollback(); rbErr != nil {
            return fmt.Errorf("rollback failed: %v (original error: %w)", rbErr, err)
        }
        return err
    }

    if err := tx.Commit(); err != nil {
        return fmt.Errorf("commit transaction: %w", err)
    }

    return nil
}

// Saga pattern for distributed transactions
type {{saga-name}}Saga struct {
    steps []SagaStep
}

type SagaStep struct {
    Execute    func(ctx context.Context) error
    Compensate func(ctx context.Context) error
}

func (s *{{saga-name}}Saga) Execute(ctx context.Context) error {
    executed := []int{}

    for i, step := range s.steps {
        if err := step.Execute(ctx); err != nil {
            // Compensate in reverse order
            for j := len(executed) - 1; j >= 0; j-- {
                if compErr := s.steps[executed[j]].Compensate(ctx); compErr != nil {
                    // Log compensation error
                }
            }
            return err
        }
        executed = append(executed, i)
    }

    return nil
}
```

### Optimistic Locking
```go
// Version-based optimistic locking
func (r *{{entity|lowercase}}Repository) UpdateWithOptimisticLock(ctx context.Context, entity *{{entity}}) error {
    query := `
        UPDATE {{table}}
        SET {{columns}},
            version = version + 1
        WHERE id = $1 AND version = $2
        RETURNING version
    `

    var newVersion int
    err := r.db.QueryRowContext(ctx, query, {{args}}, entity.Version).Scan(&newVersion)

    if err == sql.ErrNoRows {
        return ErrOptimisticLockFailed
    }
    if err != nil {
        return err
    }

    entity.Version = newVersion
    return nil
}
```

## Caching Strategy

### Cache Patterns
```go
// Cache-aside pattern
func (r *{{entity|lowercase}}Repository) GetByIDWithCache(ctx context.Context, id {{id-type}}) (*{{entity}}, error) {
    cacheKey := fmt.Sprintf("{{entity}}:%v", id)

    // Try cache first
    if cached, err := r.cache.Get(ctx, cacheKey); err == nil {
        var entity {{entity}}
        if err := json.Unmarshal([]byte(cached), &entity); err == nil {
            return &entity, nil
        }
    }

    // Cache miss - get from database
    entity, err := r.GetByID(ctx, id)
    if err != nil {
        return nil, err
    }

    // Update cache
    if data, err := json.Marshal(entity); err == nil {
        r.cache.Set(ctx, cacheKey, string(data), {{ttl}})
    }

    return entity, nil
}

// Write-through pattern
func (r *{{entity|lowercase}}Repository) UpdateWithCache(ctx context.Context, entity *{{entity}}) error {
    // Update database first
    if err := r.Update(ctx, entity); err != nil {
        return err
    }

    // Update cache
    cacheKey := fmt.Sprintf("{{entity}}:%v", entity.ID)
    if data, err := json.Marshal(entity); err == nil {
        r.cache.Set(ctx, cacheKey, string(data), {{ttl}})
    }

    return nil
}

// Cache invalidation
func (r *{{entity|lowercase}}Repository) InvalidateCache(ctx context.Context, id {{id-type}}) error {
    cacheKey := fmt.Sprintf("{{entity}}:%v", id)
    return r.cache.Delete(ctx, cacheKey)
}
```

## Data Archival

### Archival Strategy
```sql
-- Archive old data
CREATE TABLE {{table}}_archive (LIKE {{table}} INCLUDING ALL);

-- Archive function
CREATE OR REPLACE FUNCTION archive_{{table}}(cutoff_date TIMESTAMP)
RETURNS INTEGER AS $$
DECLARE
    archived_count INTEGER;
BEGIN
    WITH archived AS (
        DELETE FROM {{table}}
        WHERE created_at < cutoff_date
        RETURNING *
    )
    INSERT INTO {{table}}_archive
    SELECT * FROM archived;

    GET DIAGNOSTICS archived_count = ROW_COUNT;
    RETURN archived_count;
END;
$$ LANGUAGE plpgsql;
```

## Performance Optimization

### Indexing Strategy
```sql
{{#each performance-indexes}}
-- {{description}}
CREATE INDEX {{#if concurrent}}CONCURRENTLY {{/if}}{{name}}
    ON {{table}} {{#if method}}USING {{method}}{{/if}}
    ({{columns}})
    {{#if include}}INCLUDE ({{include}}){{/if}}
    {{#if where}}WHERE {{where}}{{/if}};

ANALYZE {{table}};
{{/each}}
```

### Query Optimization
```go
// Use prepared statements for repeated queries
var getByIDStmt *sql.Stmt

func (r *{{entity|lowercase}}Repository) prepareStatements() error {
    var err error
    getByIDStmt, err = r.db.Prepare(`
        SELECT {{columns}}
        FROM {{table}}
        WHERE id = $1
    `)
    return err
}

// Batch queries
func (r *{{entity|lowercase}}Repository) GetByIDs(ctx context.Context, ids []{{id-type}}) ([]*{{entity}}, error) {
    query := `
        SELECT {{columns}}
        FROM {{table}}
        WHERE id = ANY($1)
    `

    rows, err := r.db.QueryContext(ctx, query, pq.Array(ids))
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    entities := make([]*{{entity}}, 0, len(ids))
    for rows.Next() {
        entity := &{{entity}}{}
        if err := rows.Scan({{scan-destinations}}); err != nil {
            return nil, err
        }
        entities = append(entities, entity)
    }

    return entities, rows.Err()
}
```

## Data Security

### Encryption
```go
// Column-level encryption
type EncryptedField struct {
    Value     string
    encrypted bool
}

func (f *EncryptedField) Encrypt(key []byte) error {
    if f.encrypted {
        return nil
    }

    ciphertext, err := encryptAES([]byte(f.Value), key)
    if err != nil {
        return err
    }

    f.Value = base64.StdEncoding.EncodeToString(ciphertext)
    f.encrypted = true
    return nil
}

func (f *EncryptedField) Decrypt(key []byte) error {
    if !f.encrypted {
        return nil
    }

    ciphertext, err := base64.StdEncoding.DecodeString(f.Value)
    if err != nil {
        return err
    }

    plaintext, err := decryptAES(ciphertext, key)
    if err != nil {
        return err
    }

    f.Value = string(plaintext)
    f.encrypted = false
    return nil
}
```

### Access Control
```sql
-- Row-level security
ALTER TABLE {{table}} ENABLE ROW LEVEL SECURITY;

CREATE POLICY {{table}}_access_policy ON {{table}}
    FOR ALL
    USING ({{access-condition}})
    WITH CHECK ({{write-condition}});
```

## Backup and Recovery

### Backup Strategy
```bash
# Full backup
pg_dump -Fc {{database}} > backup_$(date +%Y%m%d_%H%M%S).dump

# Point-in-time recovery setup
# postgresql.conf
wal_level = replica
archive_mode = on
archive_command = 'cp %p /archive/%f'
```

### Disaster Recovery Plan
1. **Regular Backups**: Daily full backups, continuous WAL archiving
2. **Replication**: Streaming replication to standby servers
3. **Testing**: Monthly recovery drills
4. **Documentation**: Recovery runbooks and procedures
