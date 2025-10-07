# OneOps User & Access Management Service

**Feature**: 001-oneops-user-access
**Architecture**: Hexagonal Architecture (Ports & Adapters)
**Language**: Go 1.21+
**Database**: PostgreSQL 15+ with Row-Level Security

## Overview

Enterprise-grade Identity and Access Management (IAM) service with:
- Multi-tenant isolation (PostgreSQL RLS)
- RBAC + ABAC hybrid authorization
- Passwordless authentication + SSO (SAML/OIDC)
- Cryptographic audit trail
- <50ms P99 authorization latency

## Project Structure

```
user-access-service/
├── cmd/                    # Application entrypoints
│   └── api/               # HTTP API server
├── internal/              # Private application code
│   ├── domain/           # Domain layer (entities, value objects)
│   ├── application/      # Application layer (use cases, services)
│   ├── infrastructure/   # Infrastructure layer (repositories, clients)
│   └── interface/        # Interface layer (HTTP handlers, middleware)
├── pkg/                  # Public libraries (can be imported)
├── migrations/           # Database migrations
│   ├── 001_create_users_table.up.sql
│   └── 001_create_users_table.down.sql
├── tests/               # Test suites
│   ├── contract/       # Contract tests (API schemas)
│   ├── integration/    # Integration tests (E2E flows)
│   └── unit/           # Unit tests (business logic)
├── configs/            # Configuration files
├── docs/              # Documentation
└── scripts/           # Build and deployment scripts
```

## Database Schema

### Tables Created (Migration 001)
- **tenants**: Multi-tenant isolation base table
- **users**: User entities with profile attributes (JSONB)
- **user_roles**: Many-to-many user-role assignments
- **roles**: RBAC roles with inheritance support
- **audit_logs**: Immutable audit trail with HMAC signatures

### Row-Level Security (RLS)
All tables enforce tenant isolation via PostgreSQL RLS:
```sql
USING (tenant_id = current_setting('app.tenant_id')::uuid)
```

## Getting Started

### Prerequisites
- Go 1.21+
- PostgreSQL 15+
- Docker (optional)

### Database Setup
```bash
# Run up migration
psql -h localhost -U postgres -d oneops -f migrations/001_create_users_table.up.sql

# Verify tables created
psql -h localhost -U postgres -d oneops -c "\dt"
```

### Run Service
```bash
# Install dependencies
go mod download

# Run API server
go run cmd/api/main.go
```

## Implementation Progress

### UC-001: User Registration & Onboarding
**Status**: In Progress
**Tasks**: 98 code-block level tasks
**Progress**: 1/98 tasks complete (1%)

- [x] TASK-UC001-001: Database migration files created
- [ ] TASK-UC001-002: Define User entity struct
- [ ] TASK-UC001-003: Define value objects (CreateUserInput, etc.)
- [ ] ... 95 more tasks

See [UC-001/tasks.md](../specs/001-oneops-user-access/UC-001/tasks.md) for complete task breakdown.

## Design Artifacts

- **Use Case Specs**: [specs/001-oneops-user-access/use-cases.md](../specs/001-oneops-user-access/use-cases.md)
- **Data Model**: [specs/001-oneops-user-access/UC-001/data-model.md](../specs/001-oneops-user-access/UC-001/data-model.md)
- **API Contracts**: [specs/001-oneops-user-access/UC-001/api-contracts.yaml](../specs/001-oneops-user-access/UC-001/api-contracts.yaml)
- **Architecture**: [specs/001-oneops-user-access/architecture.md](../specs/001-oneops-user-access/architecture.md)

## Performance Targets

| Metric | Target | Strategy |
|--------|--------|----------|
| Authorization (RBAC) | <50ms P99 | Redis cache, indexed queries |
| Authorization (ABAC) | <100ms P99 | Redis cache, scope optimization |
| User creation | <100ms P95 | Indexed email uniqueness |
| SSO authentication | <3s P95 | SAML validation, JIT provisioning |

## Testing Strategy

### TDD Approach
1. **Contract Tests**: Validate API schemas (written first, fail initially)
2. **Integration Tests**: E2E use case flows (written second, fail initially)
3. **Implementation**: Make tests pass
4. **Unit Tests**: Code-block level validation

### Test Coverage Requirements
- Contract tests: All API endpoints
- Integration tests: All use case happy paths + error cases
- Unit tests: >80% code coverage
- Performance tests: Latency targets verified under load

## Next Steps

1. **TASK-UC001-002**: Define User entity struct with validation tags
2. **TASK-UC001-003**: Define value objects (CreateUserInput, UpdateUserInput, BulkUserInput)
3. **TASK-UC001-010**: Write contract tests for POST /v1/users endpoint
4. Continue with [task execution order](../specs/001-oneops-user-access/UC-001/tasks.md#execution-strategy)

---

*Generated from UC-001 design artifacts*
*Code-block level task breakdown for maximum granularity*
