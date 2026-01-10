# Security Optimization Changes

This document outlines the security optimizations implemented to address sensitive information hardcoding and improve JWT design.

## Changes Made

### 1. Kratos Config Source Chaining (Option 1)

**File: `cmd/server/main.go`**

Implemented config source chaining where environment variables override file configuration:

```go
c := config.New(
    config.WithSource(
        // File source first (base configuration)
        file.NewSource(flagconf),
        // Environment variables override (with APP_ prefix)
        newEnvSource("APP_"),
    ),
)
```

**How it works:**
- Environment variables with `APP_` prefix override config file values
- Variable names are converted: `APP_DATA_DATABASE_SOURCE` → `data.database.source`
- Clean separation: No template syntax in config files

### 2. Enhanced JWT Token Design

**File: `internal/biz/user.go`**

JWT tokens now include standard claims for better security and future extensibility:

```go
claims := jwt.MapClaims{
    "user_id": userID,           // User identifier
    "jti":     generateJTI(),    // JWT ID for potential revocation
    "iat":     now.Unix(),       // Issued at timestamp
    "exp":     now.Add(time.Hour * 24).Unix(), // Expiration time
    "iss":     "helloworld",     // Issuer (service name)
    "aud":     "api",            // Audience (target service)
}
```

**Benefits:**
- **Standard compliance**: Follows JWT RFC 7519 standard claims
- **Token revocation ready**: `jti` claim enables future token blacklist/revocation
- **Better debugging**: `iat`, `iss`, `aud` provide context for token validation
- **Security**: All tokens are signed with configurable secret key

### 3. Clean Configuration Files

**File: `configs/config.yaml`**

Configuration files now contain only default values without template syntax:

```yaml
data:
  database:
    source: postgres://root:12345678@127.0.0.1:5432/laravel?sslmode=disable
  redis:
    addr: 127.0.0.1:6379
auth:
  key: test_key
```

**Benefits:**
- **Cleaner configs**: No template syntax cluttering YAML files
- **Better tooling**: Standard YAML parsers work without modification
- **Clear defaults**: Default values are explicitly shown

## Usage Instructions

### Development Environment

Set environment variables with `APP_` prefix before running the server:

```bash
# Option 1: Export variables (using APP_ prefix)
export APP_DATA_DATABASE_SOURCE="postgres://user:password@localhost:5432/dbname?sslmode=disable"
export APP_DATA_REDIS_ADDR="localhost:6379"
export APP_AUTH_KEY="your-secure-jwt-secret-key"

# Option 2: Run with inline variables
APP_DATA_DATABASE_SOURCE="postgres://user:password@localhost:5432/dbname?sslmode=disable" \
APP_DATA_REDIS_ADDR="localhost:6379" \
APP_AUTH_KEY="your-secure-jwt-secret-key" \
./helloworld
```

### Docker Environment

When running with Docker, use `-e` flags with `APP_` prefix:

```bash
docker run -d \
  -p 8000:8000 \
  -p 8080:8080 \
  -e APP_DATA_DATABASE_SOURCE="postgres://user:password@postgres:5432/dbname?sslmode=disable" \
  -e APP_DATA_REDIS_ADDR="redis:6379" \
  -e APP_AUTH_KEY="your-secure-jwt-secret-key" \
  your-app-image
```

### Kubernetes Environment

Use environment variables with `APP_` prefix in your deployment:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: helloworld
spec:
  template:
    spec:
      containers:
      - name: app
        image: your-app-image
        env:
        - name: APP_DATA_DATABASE_SOURCE
          valueFrom:
            secretKeyRef:
              name: db-secret
              key: connection-string
        - name: APP_DATA_REDIS_ADDR
          value: "redis-service:6379"
        - name: APP_AUTH_KEY
          valueFrom:
            secretKeyRef:
              name: jwt-secret
              key: secret-key
```

### Environment Variable Mapping

| Config Path | Environment Variable | Example |
|-------------|---------------------|---------|
| `data.database.source` | `APP_DATA_DATABASE_SOURCE` | `postgres://user:pass@host:5432/db` |
| `data.redis.addr` | `APP_DATA_REDIS_ADDR` | `redis:6379` |
| `auth.key` | `APP_AUTH_KEY` | `your-secret-key-here` |

**Conversion Rules:**
1. Add `APP_` prefix
2. Convert dots to underscores: `data.database.source` → `DATA_DATABASE_SOURCE`
3. Uppercase everything: `DATA_DATABASE_SOURCE`

## Security Benefits

1. **No hardcoded secrets**: Sensitive information is externalized from code
2. **Environment-specific configs**: Different values for dev/staging/prod
3. **Secrets management**: Can integrate with vaults, Kubernetes secrets, etc.
4. **Token revocation ready**: JWT design supports future blacklist implementation
5. **Standard compliance**: JWT tokens follow industry standards

## Testing

To test the changes:

1. Set environment variables with correct naming:
   ```bash
   export APP_AUTH_KEY="test_secret_key_123"
   export APP_DATA_DATABASE_SOURCE="postgres://root:12345678@127.0.0.1:5432/laravel?sslmode=disable"
   export APP_DATA_REDIS_ADDR="127.0.0.1:6379"
   ```

2. Build and run:
   ```bash
   make build
   ./bin/server
   ```

3. Test login to verify:
   - JWT generation includes new claims (jti, iat, iss, aud)
   - Environment variables properly override config defaults
   - Application starts with configured values

## Notes

- Default values are provided for backward compatibility during development
- In production, always set environment variables explicitly
- JWT secret should be a strong, randomly generated string
- Consider implementing token revocation using the `jti` claim in the future
