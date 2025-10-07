# Service Architecture Design: {{service-name}}

## Overview
Description of the {{service-name}} service and its primary responsibilities.

## Architecture Pattern
**Selected Pattern**: {{pattern}}
**Justification**: Why this pattern fits the service requirements.

## Service Boundaries

### Core Responsibilities
- Primary business logic
- Data management
- External integrations

### Anti-patterns (What this service does NOT do)
- Responsibilities that belong to other services
- Cross-cutting concerns handled elsewhere

## Layer Architecture

### Presentation Layer (Adapters)
**REST Controllers**
- Endpoint definitions
- Request/response mapping
- Validation rules

**Message Handlers**
- Event subscribers
- Command handlers
- Message routing

### Application Layer (Use Cases)
**Services**
- Business orchestration
- Transaction management
- Cross-cutting concerns

**DTOs**
- Data transfer objects
- Mapping strategies
- Validation rules

### Domain Layer (Business Logic)
**Entities**
- Core business objects
- Business rules
- Domain events

**Value Objects**
- Immutable data structures
- Business validation
- Equality semantics

**Domain Services**
- Complex business logic
- Multi-entity operations
- Domain policies

### Infrastructure Layer (Adapters)
**Repositories**
- Data access patterns
- Query optimization
- Transaction handling

**External Services**
- Third-party integrations
- Message publishing
- File system access

## Component Interfaces

### Primary Ports (Incoming)
```
{{service-name}}Service
├── Create{{entity}}UseCase
├── Update{{entity}}UseCase
├── Delete{{entity}}UseCase
└── Get{{entity}}UseCase
```

### Secondary Ports (Outgoing)
```
{{service-name}}Repository
├── Save(entity)
├── FindById(id)
├── FindByCriteria(criteria)
└── Delete(id)

External Services
├── NotificationService
├── PaymentService
└── AuditService
```

## Data Management

### Database Strategy
**Type**: {{database}}
**Schema Design**:
- Table structure
- Indexes and constraints
- Relationships

**Transaction Management**:
- ACID requirements
- Isolation levels
- Distributed transactions

### Caching Strategy
**Type**: {{cache}}
**Policies**:
- Cache-aside pattern
- TTL configuration
- Invalidation strategy

## Integration Points

### Messaging Integration
**Type**: {{messaging}}
**Event Publishing**:
- Domain events
- Integration events
- Event sourcing (if applicable)

**Event Consumption**:
- Subscribed topics
- Message handling
- Dead letter queues

### Authentication
**Method**: {{auth}}
**Implementation**:
- Token validation
- Authorization policies
- Security context

## Error Handling Strategy

### Exception Hierarchy
- Domain exceptions
- Infrastructure exceptions
- Validation exceptions

### Error Propagation
- Logging strategy
- Error transformation
- Circuit breakers

### Resilience Patterns
- Retry policies
- Timeout configuration
- Fallback mechanisms

## Testing Architecture

### Unit Testing
- Domain logic testing
- Use case testing
- Repository testing

### Integration Testing
- Database integration
- Message integration
- External service integration

### Contract Testing
- API contracts
- Message contracts
- Database contracts

## Performance Considerations

### Scalability
- Horizontal scaling
- Load balancing
- Resource optimization

### Monitoring
- Application metrics
- Performance counters
- Health checks

## Security Design

### Input Validation
- Request validation
- SQL injection prevention
- XSS protection

### Data Protection
- Encryption at rest
- Encryption in transit
- PII handling

## Deployment Configuration

### Container Setup
- Dockerfile configuration
- Environment variables
- Health check endpoints

### Kubernetes Manifests
- Deployment configuration
- Service definitions
- ConfigMaps and Secrets

## Configuration Management

### Environment Variables
- Database connections
- External service URLs
- Feature flags

### Configuration Files
- Application settings
- Logging configuration
- Monitoring setup

## API Design

### REST Endpoints
```
GET    /{{service-name}}/{{entity}}s
POST   /{{service-name}}/{{entity}}s
GET    /{{service-name}}/{{entity}}s/{id}
PUT    /{{service-name}}/{{entity}}s/{id}
DELETE /{{service-name}}/{{entity}}s/{id}
```

### Message Schemas
- Command schemas
- Event schemas
- Query schemas

## Migration Strategy
Plan for evolving the service architecture over time.

## Risk Assessment
- Technical risks
- Operational risks
- Business risks

## Metrics & KPIs
- Performance metrics
- Business metrics
- Operational metrics