# GraphQL Tracing Tags - Quick Reference

## 🔍 Essential Tags for Searching

### Most Useful Tags

1. **`graphql.operation.name`** - Search by specific operation
   - Example: `graphql.operation.name=GetUser`
   - Find all traces for a specific GraphQL operation

2. **`user.id`** - Track user activity
   - Example: `user.id=user_12345`
   - Debug issues for specific users

3. **`component=graphql`** - Filter all GraphQL traces
   - Example: `component=graphql`
   - Isolate GraphQL operations from other services

4. **`graphql.errors.count`** - Find errors
   - Example: `graphql.errors.count>0`
   - Quickly identify failed operations

5. **`graphql.operation.type`** - Filter by operation type
   - Example: `graphql.operation.type=mutation`
   - Separate queries from mutations

## 📋 Complete Tag List

### Component Tags
- `component` = `graphql`
- `db.system` = `graphql`

### HTTP Tags
- `http.method` = `POST`
- `http.url` = `/query`
- `http.target` = `/query`
- `http.status_code` = `200`

### User Tags
- `user.id` - User ID from JWT token
- `enduser.id` - Same as user.id (semantic convention)

### GraphQL Tags
- `graphql.operation.name` - Operation name (e.g., `GetUser`)
- `graphql.operation.type` - `query`, `mutation`, or `subscription`
- `graphql.query` - Full GraphQL query string
- `graphql.variables.count` - Number of variables
- `graphql.has_data` - `true` if response has data
- `graphql.errors.count` - Number of errors

### Error Tags (when present)
- `graphql.error.0.message` - Error message
- `graphql.error.0.path` - Error location

## 🎯 Common Search Scenarios

### Debug Production Issues

```bash
# Find all errors for a specific user
user.id=user_12345 graphql.errors.count>0

# Find slow mutations
graphql.operation.type=mutation duration>1s

# Find specific operation errors
graphql.operation.name=CreateOrder error=true
```

### Monitor Performance

```bash
# Find operations with many variables (complex queries)
graphql.variables.count>5

# Find all GraphQL operations in last hour
component=graphql
```

### User Activity Tracking

```bash
# All operations by user
user.id=user_12345

# User mutations only
user.id=user_12345 graphql.operation.type=mutation

# User errors
user.id=user_12345 error=true
```

### Operation Analysis

```bash
# Specific operation performance
graphql.operation.name=GetUserProfile

# All queries
graphql.operation.type=query

# All mutations
graphql.operation.type=mutation
```

## 💡 Tips for Effective Searching

1. **Start broad, then narrow**: Begin with `component=graphql`, then add specific filters

2. **Combine tags**: Use multiple tags for precise results
   ```
   user.id=user_123 graphql.operation.name=CreatePost
   ```

3. **Use duration filters**: Combine with Jaeger's duration filter
   ```
   component=graphql duration>500ms
   ```

4. **Check error status**: Use `error=true` or `graphql.errors.count>0`

5. **Time range matters**: Always set appropriate time range in Jaeger UI

## 🚀 Advanced Searches

### Find Patterns

```bash
# Find operations that returned no data
component=graphql graphql.has_data=false

# Find operations with multiple errors
graphql.errors.count>1

# Complex queries from specific user
user.id=user_123 graphql.variables.count>3
```

### Performance Analysis

```bash
# Slow GraphQL operations
component=graphql duration>1s

# Fast successful operations
component=graphql duration<100ms error=false
```

### Compare Operations

```bash
# Compare same operation across users
graphql.operation.name=GetDashboard

# Then filter by user.id in results
```

## 📊 Jaeger UI Navigation

1. Open Jaeger: http://localhost:16686
2. Select Service: `helloworld`
3. Click "Tags" to add filters
4. Common workflow:
   - Set time range
   - Add `component=graphql`
   - Add specific filters
   - Click "Find Traces"

## 🔗 Related Documentation

- [GraphQL Jaeger Integration Guide](./graphql-jaeger-integration.md)
- [OpenTelemetry Semantic Conventions](https://opentelemetry.io/docs/specs/semconv/)
