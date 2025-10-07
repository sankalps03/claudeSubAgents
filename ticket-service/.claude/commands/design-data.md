# Design Data Architecture

## Purpose
Design data models, database schema, and data management strategies.

## Usage
```
/design-data --database=postgresql
/design-data --database=mongodb --pattern=event-sourcing
/design-data --database=cassandra --consistency=eventual
```

## Parameters
- `--database`: Database type (postgresql, mysql, mongodb, cassandra, redis)
- `--pattern`: Data pattern (crud, event-sourcing, cqrs, microservices)
- `--consistency`: Consistency model (strong, eventual, bounded-staleness)
- `--sharding`: Sharding strategy (hash, range, directory, none)
- `--replication`: Replication strategy (master-slave, master-master, cluster)
- `--migration`: Migration strategy (blue-green, rolling, canary)

## Generates
- Entity Relationship Diagrams (ERD)
- Database schema definitions
- Migration scripts
- Data access patterns
- Performance optimization strategies
- Backup and recovery plans

## Template Location
`.claude/templates/design-data.md`

## Agent Type
`data-architect`

## Example Output
- Complete database schema
- Entity definitions
- Index strategies
- Query optimization
- Data governance policies