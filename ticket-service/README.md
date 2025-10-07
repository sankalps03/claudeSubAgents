# Ticket Service - User Management API

Multi-tenant user management service with comprehensive RBAC, audit logging, and compliance features.

## Features

- ✅ Multi-tenant architecture with row-level security (RLS)
- ✅ RESTful API for user CRUD operations
- ✅ Bulk user operations with dry-run mode
- ✅ Comprehensive audit logging with HMAC signatures
- ✅ PostgreSQL with JSONB support
- ✅ Full test coverage (unit + integration tests)

## Quick Start

### Prerequisites

- Go 1.21+
- PostgreSQL 15+

### 1. Setup Database

```bash
# Create database
createdb ticket_service

# Run migrations
psql -d ticket_service -f migrations/001_create_users_table.up.sql
```

### 2. Configure Environment

```bash
# Copy example config
cp .env.example .env

# Edit .env with your settings
vim .env
```

### 3. Run Server

```bash
# Build and run
go run cmd/server/main.go

# Or build binary
go build -o bin/ticket-service cmd/server/main.go
./bin/ticket-service
```

Server will start on `http://localhost:8080`

## API Endpoints

### Health Check
```bash
GET /health
```

### User Management

**Create User**
```bash
POST /v1/users
Headers:
  X-Tenant-ID: <tenant-uuid>
  X-Actor-User-ID: <user-uuid>
Body:
{
  "email": "user@example.com",
  "display_name": "John Doe",
  "user_type": "human",
  "auth_method": "password"
}
```

**Get User**
```bash
GET /v1/users/:id
Headers:
  X-Tenant-ID: <tenant-uuid>
```

**List Users**
```bash
GET /v1/users?limit=10&offset=0&status=active
Headers:
  X-Tenant-ID: <tenant-uuid>
```

**Update User**
```bash
PATCH /v1/users/:id
Headers:
  X-Tenant-ID: <tenant-uuid>
  X-Actor-User-ID: <user-uuid>
Body:
{
  "display_name": "Jane Doe"
}
```

**Deactivate User**
```bash
DELETE /v1/users/:id
Headers:
  X-Tenant-ID: <tenant-uuid>
  X-Actor-User-ID: <user-uuid>
```

**Bulk Create Users**
```bash
POST /v1/users/bulk
Headers:
  X-Tenant-ID: <tenant-uuid>
  X-Actor-User-ID: <user-uuid>
Body:
{
  "operation": "create",
  "dry_run": false,
  "users": [
    {"email": "user1@example.com", "display_name": "User 1"},
    {"email": "user2@example.com", "display_name": "User 2"}
  ]
}
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `DB_HOST` | localhost | PostgreSQL host |
| `DB_PORT` | 5432 | PostgreSQL port |
| `DB_USER` | postgres | Database user |
| `DB_PASSWORD` | postgres | Database password |
| `DB_NAME` | ticket_service | Database name |
| `SERVER_PORT` | 8080 | HTTP server port |
| `AUDIT_SIGNING_KEY` | - | HMAC signing key for audit logs (32 bytes) |
| `ENVIRONMENT` | development | Environment (development/production) |

## Testing

### Unit Tests
```bash
# Run all unit tests
go test ./internal/...

# Run with coverage
go test ./internal/... -cover

# Run specific package
go test ./internal/service/... -v
```

### Integration Tests
```bash
# Setup test database
createdb ticket_service_test
psql -d ticket_service_test -f migrations/001_create_users_table.up.sql

# Run integration tests
go test ./tests/integration/... -v

# With custom test DB
TEST_DB_NAME=my_test_db go test ./tests/integration/... -v
```

## Project Structure

```
ticket-service/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── domain/
│   │   ├── user/                # User domain entities
│   │   └── audit/               # Audit domain entities
│   ├── repository/              # Data access layer
│   │   ├── postgres_user_repository.go
│   │   └── postgres_audit_repository.go
│   ├── service/                 # Business logic layer
│   │   └── user_service.go
│   └── handler/                 # HTTP handlers
│       └── user_handler.go
├── tests/
│   └── integration/             # Integration tests
├── migrations/                  # Database migrations
└── README.md
```

## Development

### Build
```bash
go build -o bin/ticket-service cmd/server/main.go
```

### Run with hot reload (using air)
```bash
# Install air
go install github.com/cosmtrek/air@latest

# Run with air
air
```

### Database Migrations

**Apply migration**
```bash
psql -d ticket_service -f migrations/001_create_users_table.up.sql
```

**Rollback migration**
```bash
psql -d ticket_service -f migrations/001_create_users_table.down.sql
```

## Example Usage

### 1. Create a Tenant (Manual - via psql)
```sql
INSERT INTO tenants (tenant_id, tenant_name, status)
VALUES ('123e4567-e89b-12d3-a456-426614174000', 'acme-corp', 'active');
```

### 2. Create Users via API
```bash
# Create user
curl -X POST http://localhost:8080/v1/users \
  -H "Content-Type: application/json" \
  -H "X-Tenant-ID: 123e4567-e89b-12d3-a456-426614174000" \
  -H "X-Actor-User-ID: 123e4567-e89b-12d3-a456-426614174000" \
  -d '{
    "email": "admin@acme-corp.com",
    "display_name": "Admin User",
    "user_type": "human",
    "auth_method": "password"
  }'
```

### 3. List Users
```bash
curl http://localhost:8080/v1/users?limit=10 \
  -H "X-Tenant-ID: 123e4567-e89b-12d3-a456-426614174000"
```

## Production Deployment

### Environment Setup
```bash
export ENVIRONMENT=production
export DB_HOST=prod-db.example.com
export DB_PASSWORD=<secure-password>
export AUDIT_SIGNING_KEY=<32-byte-random-key>
export SERVER_PORT=8080
```

### Run as Service (systemd)
```ini
[Unit]
Description=Ticket Service
After=network.target

[Service]
Type=simple
User=ticketservice
WorkingDirectory=/opt/ticket-service
ExecStart=/opt/ticket-service/bin/ticket-service
Restart=on-failure
EnvironmentFile=/opt/ticket-service/.env

[Install]
WantedBy=multi-user.target
```

## Security Considerations

- ✅ Row-Level Security (RLS) for tenant isolation
- ✅ Audit logs are immutable (INSERT-only)
- ✅ HMAC-SHA256 signatures for audit integrity
- ✅ Email uniqueness per tenant
- ✅ Input validation at all layers
- ⚠️  **Change `AUDIT_SIGNING_KEY` in production!**
- ⚠️  **Use SSL/TLS for database connections in production**
- ⚠️  **Implement proper authentication middleware**

## License

Proprietary - OneOps Platform
