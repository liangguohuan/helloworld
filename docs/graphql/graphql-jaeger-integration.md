# GraphQL Jaeger Tracing Integration

This document describes the Jaeger tracing integration for the GraphQL `/query` endpoint.

## Overview

The GraphQL query route `/query` is now fully integrated with Jaeger distributed tracing using OpenTelemetry. Every GraphQL operation will automatically create trace spans with detailed information about the query execution.

## Architecture

```
Client Request → HTTP Server (Kratos Tracing Middleware) → GraphQL Handler (OpenTelemetry) → Jaeger
```

### Components

1. **HTTP Server Middleware** (`internal/server/http.go`)
   - Kratos tracing middleware enabled
   - Captures HTTP-level tracing information

2. **GraphQL Handler** (`internal/graphql/handler/handler.go`)
   - OpenTelemetry tracing interceptor
   - Captures GraphQL-specific operation details

3. **Tracer Provider** (`internal/server/tracer.go`)
   - OTLP HTTP exporter
   - Sends traces to Jaeger on `localhost:4318`

## Trace Information Captured

For each GraphQL query on the `/query` endpoint, the following information is traced:

### Span Attributes (Tags)

The following tags are added to each GraphQL span for easy searching and filtering in Jaeger:

#### Component & System Tags
| Tag | Description | Example | Use Case |
|-----|-------------|---------|----------|
| `component` | Service component type | `graphql` | Filter all GraphQL traces |
| `db.system` | Database/query system | `graphql` | Standard semantic convention |

#### HTTP Tags
| Tag | Description | Example | Use Case |
|-----|-------------|---------|----------|
| `http.method` | HTTP method | `POST` | Filter by HTTP method |
| `http.url` | URL path | `/query` | Filter by endpoint |
| `http.target` | Request target | `/query` | Standard semantic convention |
| `http.status_code` | HTTP status code | `200` | Filter by status |

#### User Context Tags
| Tag | Description | Example | Use Case |
|-----|-------------|---------|----------|
| `user.id` | Authenticated user ID | `user_12345` | **Track specific user activity** |
| `enduser.id` | End user ID (semantic) | `user_12345` | Standard semantic convention |

#### GraphQL Operation Tags
| Tag | Description | Example | Use Case |
|-----|-------------|---------|----------|
| `graphql.operation.name` | GraphQL operation name | `GetUser`, `CreatePost` | **Search by operation** |
| `graphql.operation.type` | Operation type | `query`, `mutation`, `subscription` | Filter by operation type |
| `graphql.query` | Raw GraphQL query | `query GetUser { user(id: 1) { name } }` | Debug exact queries |
| `graphql.variables.count` | Number of variables | `2` | Identify complex queries |
| `graphql.has_data` | Whether response has data | `true` | Filter successful queries |
| `graphql.errors.count` | Number of errors | `1` | **Find failed operations** |

#### Error Tags (when errors occur)
| Tag | Description | Example | Use Case |
|-----|-------------|---------|----------|
| `graphql.error.0.message` | First error message | `User not found` | Debug specific errors |
| `graphql.error.0.path` | Error path in query | `[user, 0, name]` | Identify error location |

### Span Status

- **Success**: `codes.Ok` when the query executes without errors
- **Error**: `codes.Error` when GraphQL errors occur

### Span Naming

Spans are named based on the GraphQL operation:
- Named operation: `graphql.GetUser`
- Anonymous operation: `graphql.operation`

## Searching Traces in Jaeger

With the added tags, you can easily search for traces in Jaeger using various filters:

### Common Search Queries

1. **Find all GraphQL operations:**
   ```
   component=graphql
   ```

2. **Find specific operation by name:**
   ```
   graphql.operation.name=GetUser
   ```

3. **Find all queries by a specific user:**
   ```
   user.id=user_12345
   ```

4. **Find all failed GraphQL operations:**
   ```
   component=graphql error=true
   ```
   or
   ```
   graphql.errors.count>0
   ```

5. **Find all mutations:**
   ```
   graphql.operation.type=mutation
   ```

6. **Find queries with many variables:**
   ```
   graphql.variables.count>5
   ```

7. **Combine filters (user + operation):**
   ```
   user.id=user_12345 graphql.operation.name=CreatePost
   ```

### Search Tips

- Use the **Tags** dropdown in Jaeger UI to see all available tags
- Combine multiple tags for precise filtering
- Use time range filters to narrow down results
- Click on a trace to see all span attributes in detail

## Configuration

### Jaeger Service

The Jaeger service is configured in `monitoring/docker-compose.yml`:

```yaml
jaeger:
  image: jaegertracing/all-in-one:latest
  container_name: jaeger
  ports:
    - "16686:16686"  # Jaeger UI
    - "4318:4318"    # OTLP HTTP receiver
    - "14250:14250"  # gRPC receiver
  restart: unless-stopped
```

### Application Configuration

The trace endpoint is configured in `configs/config.yaml`:

```yaml
trace:
  endpoint: localhost:4318
```

## Usage

### 1. Start Jaeger

```bash
cd monitoring
docker-compose up -d jaeger
```

### 2. Start the Application

```bash
cd cmd/server
go run . -conf ../../configs
```

### 3. Make a GraphQL Query

```bash
curl -X POST http://localhost:8000/query \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{
    "query": "query GetUsers { users { id name email } }",
    "operationName": "GetUsers"
  }'
```

### 4. View Traces in Jaeger

Open your browser and navigate to:
```
http://localhost:16686
```

1. Select service: `helloworld`
2. Select operation: `graphql.GetUsers`
3. Click "Find Traces"

## Trace Example

When you execute a GraphQL query, you'll see a trace with the following structure:

```
helloworld: HTTP POST /query
├─ helloworld: graphql.GetUsers
   ├─ Attributes:
   │  ├─ graphql.operation.name: GetUsers
   │  ├─ graphql.operation.type: query
   │  ├─ graphql.query: query GetUsers { users { id name email } }
   │  └─ graphql.variables.count: 0
   └─ Status: Ok
```

If there are errors:

```
helloworld: HTTP POST /query
├─ helloworld: graphql.GetUsers
   ├─ Attributes:
   │  ├─ graphql.operation.name: GetUsers
   │  ├─ graphql.operation.type: query
   │  ├─ graphql.query: query GetUsers { users { id name email } }
   │  ├─ graphql.error.0.message: User not found
   │  └─ graphql.error.0.path: [users, 0]
   └─ Status: Error: GraphQL errors occurred
```

## Security Considerations

### Sensitive Data Filtering

Currently, the GraphQL tracing captures:
- ✅ Operation name
- ✅ Operation type
- ✅ Raw query
- ✅ Variable count (not values)

If you need to trace variable values, you should implement filtering to avoid capturing sensitive data like passwords, tokens, etc.

### Example: Adding Variable Filtering

```go
// In handler.go, add after capturing variables count:
if len(oc.Variables) > 0 {
    filtered := filterSensitiveVariables(oc.Variables)
    if data, err := json.Marshal(filtered); err == nil {
        span.SetAttributes(attribute.String("graphql.variables", string(data)))
    }
}
```

## Performance Considerations

- **Sampling**: Currently set to `AlwaysSample()` in development
- **Production**: Consider using `ParentBased(root=TraceIDRatioBased(0.1))` for 10% sampling

To adjust sampling in `internal/server/tracer.go`:

```go
tracesdk.WithSampler(tracesdk.ParentBased(
    tracesdk.TraceIDRatioBased(0.1), // 10% sampling
)),
```

## Troubleshooting

### No traces appearing in Jaeger

1. **Check Jaeger is running:**
   ```bash
   docker ps | grep jaeger
   ```

2. **Verify trace endpoint:**
   ```bash
   curl http://localhost:4318/v1/traces
   ```

3. **Check application logs:**
   Look for tracer initialization errors

4. **Verify request format:**
   Ensure you're sending proper GraphQL queries with `Content-Type: application/json`

### Traces missing GraphQL details

- Ensure the request reaches the GraphQL handler (not blocked by auth)
- Check JWT token is valid
- Verify the operation name is set in the GraphQL query

## Related Files

- [`internal/graphql/handler/handler.go`](../internal/graphql/handler/handler.go) - GraphQL tracing implementation
- [`internal/server/http.go`](../internal/server/http.go) - HTTP server with tracing middleware
- [`internal/server/tracer.go`](../internal/server/tracer.go) - OpenTelemetry tracer configuration
- [`internal/middleware/tracing.go`](../internal/middleware/tracing.go) - Custom tracing middleware
- [`monitoring/docker-compose.yml`](../monitoring/docker-compose.yml) - Jaeger service configuration

## Further Reading

- [OpenTelemetry Go Documentation](https://opentelemetry.io/docs/instrumentation/go/)
- [Jaeger Documentation](https://www.jaegertracing.io/docs/)
- [GraphQL Best Practices](https://graphql.org/learn/best-practices/)
- [Kratos Tracing Middleware](https://go-kratos.dev/docs/component/middleware/tracing)
