# API Design Specification

## Overview
**API Style**: {{style}}
**Version**: {{version}}
**Authentication**: {{auth}}

## API Architecture

### REST API Design (if style=rest)

#### Base Configuration
- **Base URL**: `https://api.example.com/{{version}}`
- **Content Type**: `application/json`
- **HTTP Methods**: GET, POST, PUT, PATCH, DELETE

#### Resource Design
```
/users
/users/{id}
/users/{id}/orders
/orders
/orders/{id}
/orders/{id}/items
```

#### OpenAPI Specification
```yaml
openapi: 3.0.3
info:
  title: {{service-name}} API
  version: {{version}}
  description: API for {{service-name}}

servers:
  - url: https://api.example.com/{{version}}
    description: Production server
  - url: https://staging-api.example.com/{{version}}
    description: Staging server

paths:
  /users:
    get:
      summary: List users
      parameters:
        - name: page
          in: query
          schema:
            type: integer
            default: 1
        - name: limit
          in: query
          schema:
            type: integer
            default: 20
      responses:
        '200':
          description: List of users
          content:
            application/json:
              schema:
                type: object
                properties:
                  data:
                    type: array
                    items:
                      $ref: '#/components/schemas/User'
                  pagination:
                    $ref: '#/components/schemas/Pagination'

    post:
      summary: Create user
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: '#/components/schemas/CreateUserRequest'
      responses:
        '201':
          description: User created
          content:
            application/json:
              schema:
                $ref: '#/components/schemas/User'

components:
  schemas:
    User:
      type: object
      properties:
        id:
          type: string
          format: uuid
        email:
          type: string
          format: email
        name:
          type: string
        createdAt:
          type: string
          format: date-time

    CreateUserRequest:
      type: object
      required:
        - email
        - name
      properties:
        email:
          type: string
          format: email
        name:
          type: string
          minLength: 1
          maxLength: 100

    Pagination:
      type: object
      properties:
        page:
          type: integer
        limit:
          type: integer
        total:
          type: integer
        pages:
          type: integer
```

### GraphQL API Design (if style=graphql)

#### Schema Definition
```graphql
type Query {
  users(page: Int, limit: Int): UserConnection!
  user(id: ID!): User
  orders(userId: ID, status: OrderStatus): [Order!]!
}

type Mutation {
  createUser(input: CreateUserInput!): User!
  updateUser(id: ID!, input: UpdateUserInput!): User!
  deleteUser(id: ID!): Boolean!
}

type Subscription {
  userUpdated(id: ID!): User!
  orderStatusChanged(orderId: ID!): Order!
}

type User {
  id: ID!
  email: String!
  name: String!
  orders: [Order!]!
  createdAt: DateTime!
  updatedAt: DateTime!
}

type Order {
  id: ID!
  userId: ID!
  user: User!
  status: OrderStatus!
  items: [OrderItem!]!
  total: Float!
  createdAt: DateTime!
}

input CreateUserInput {
  email: String!
  name: String!
}

enum OrderStatus {
  PENDING
  CONFIRMED
  SHIPPED
  DELIVERED
  CANCELLED
}
```

#### Federation Configuration (if federation=true)
```graphql
extend type User @key(fields: "id") {
  id: ID! @external
  orders: [Order!]! @requires(fields: "id")
}
```

### gRPC API Design (if style=grpc)

#### Protocol Buffer Definition
```protobuf
syntax = "proto3";

package {{service-name}}.v1;

import "google/protobuf/timestamp.proto";
import "google/protobuf/empty.proto";

service UserService {
  rpc GetUser(GetUserRequest) returns (User);
  rpc ListUsers(ListUsersRequest) returns (ListUsersResponse);
  rpc CreateUser(CreateUserRequest) returns (User);
  rpc UpdateUser(UpdateUserRequest) returns (User);
  rpc DeleteUser(DeleteUserRequest) returns (google.protobuf.Empty);

  // Streaming methods (if streaming configured)
  rpc StreamUsers(google.protobuf.Empty) returns (stream User);
  rpc BulkCreateUsers(stream CreateUserRequest) returns (BulkCreateUsersResponse);
}

message User {
  string id = 1;
  string email = 2;
  string name = 3;
  google.protobuf.Timestamp created_at = 4;
  google.protobuf.Timestamp updated_at = 5;
}

message GetUserRequest {
  string id = 1;
}

message ListUsersRequest {
  int32 page = 1;
  int32 limit = 2;
  string filter = 3;
}

message ListUsersResponse {
  repeated User users = 1;
  Pagination pagination = 2;
}

message CreateUserRequest {
  string email = 1;
  string name = 2;
}

message Pagination {
  int32 page = 1;
  int32 limit = 2;
  int32 total = 3;
  int32 pages = 4;
}
```

## Authentication & Authorization

### JWT Authentication (if auth=jwt)
```yaml
securitySchemes:
  BearerAuth:
    type: http
    scheme: bearer
    bearerFormat: JWT

security:
  - BearerAuth: []
```

### OAuth2 Authentication (if auth=oauth2)
```yaml
securitySchemes:
  OAuth2:
    type: oauth2
    flows:
      authorizationCode:
        authorizationUrl: https://auth.example.com/oauth/authorize
        tokenUrl: https://auth.example.com/oauth/token
        scopes:
          read: Read access
          write: Write access
          admin: Admin access
```

### API Key Authentication (if auth=api-key)
```yaml
securitySchemes:
  ApiKeyAuth:
    type: apiKey
    in: header
    name: X-API-Key
```

## Rate Limiting

### Token Bucket Strategy (if rate-limit=token-bucket)
- **Rate**: 100 requests per minute
- **Burst**: 20 requests
- **Headers**:
  - `X-RateLimit-Limit`
  - `X-RateLimit-Remaining`
  - `X-RateLimit-Reset`

### Sliding Window Strategy (if rate-limit=sliding-window)
- **Window**: 1 minute
- **Limit**: 100 requests
- **Precision**: 10 seconds

## Error Handling

### Standard Error Response
```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid input provided",
    "details": [
      {
        "field": "email",
        "message": "Invalid email format"
      }
    ],
    "requestId": "req_123456789"
  }
}
```

### HTTP Status Codes
- `200` - Success
- `201` - Created
- `400` - Bad Request
- `401` - Unauthorized
- `403` - Forbidden
- `404` - Not Found
- `422` - Unprocessable Entity
- `429` - Too Many Requests
- `500` - Internal Server Error

## Versioning Strategy

### URL Versioning
- `/v1/users`
- `/v2/users`

### Header Versioning
- `Accept: application/vnd.api+json;version=1`

### Parameter Versioning
- `/users?version=1`

## Documentation

### API Documentation
- Interactive documentation with Swagger UI
- Code examples in multiple languages
- Authentication flow examples
- Error response examples

### SDK Generation
- Client libraries for popular languages
- Auto-generated from OpenAPI/GraphQL/Proto specs
- Versioned releases
- Migration guides

## Testing Strategy

### Contract Testing
- API contract validation
- Consumer-driven contracts
- Breaking change detection

### Load Testing
- Performance benchmarks
- Scalability testing
- Rate limiting validation

### Security Testing
- Authentication testing
- Authorization testing
- Input validation testing

## Monitoring & Observability

### Metrics
- Request count
- Response time
- Error rate
- Rate limit violations

### Logging
- Request/response logging
- Error logging
- Performance logging

### Tracing
- Distributed tracing
- Request correlation
- Performance bottlenecks

## Deployment Considerations

### API Gateway Integration
- Routing configuration
- Load balancing
- SSL termination
- CORS configuration

### CDN Configuration
- Caching strategies
- Geographic distribution
- Performance optimization

## Migration Strategy

### Backward Compatibility
- Deprecation timeline
- Migration guides
- Legacy support

### Breaking Changes
- Version management
- Communication strategy
- Rollback procedures