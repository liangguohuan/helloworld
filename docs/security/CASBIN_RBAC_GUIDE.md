# Casbin RBAC Guide

This document outlines the Role-Based Access Control (RBAC) implementation using Casbin in the helloworld application.

## Overview

Casbin is used for authorization across all transport layers:
- **HTTP/REST**: Via Kratos middleware
- **gRPC**: Via Kratos middleware  
- **GraphQL**: Via custom directives

## Policy Naming Conventions

### Resource (Object) Format

Resources follow a consistent naming pattern based on the transport layer:

#### 1. HTTP/REST Resources
```
Pattern: /api.{package}.{version}.{Service}/{Method}
Example: /api.auth.v1.User/Login
```

#### 2. gRPC Resources  
```
Pattern: /api.{package}.{version}.{Service}/{Method}
Example: /api.auth.v1.User/Login
```

#### 3. GraphQL Resources
```
Pattern: {Type}.{field} or {Mutation}.{name} or {Query}.{name}
Example: Query.users, Mutation.createUser, User.email
```

### Action Format

Actions vary by transport layer:

#### 1. HTTP/REST Actions
```
HTTP Method: GET, POST, PUT, DELETE, PATCH, etc.
Example: GET, POST
```

#### 2. gRPC Actions
```
Fixed: "call"
Example: call
```

#### 3. GraphQL Actions
```
Operation Type: query, mutation, subscription
Example: query, mutation
```

## Policy Examples

### HTTP/REST Policies
```
p, admin, /api.auth.v1.User/Login, POST     # Admin can login
p, user, /api.auth.v1.User/GetUser, GET     # User can get user info
p, admin, /api.auth.v1.User/*, *            # Admin can do all user operations
```

### gRPC Policies
```
p, admin, /api.auth.v1.User/Login, call     # Admin can call login
p, user, /api.auth.v1.User/GetUser, call    # User can call GetUser
```

### GraphQL Policies
```
p, admin, Query.users, query                # Admin can query users
p, user, Query.me, query                    # User can query own info
p, admin, Mutation.createUser, mutation     # Admin can create users
```

## Role Hierarchy

Roles follow a hierarchical structure:
```
admin > manager > user > guest
```

Example role assignments:
```
g, alice, admin
g, bob, manager  
g, charlie, user
g, anonymous, guest
```

## Model Configuration

The RBAC model is defined in `internal/data/rbac_model.conf`:

```conf
[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && keyMatch(r.obj, p.obj) && regexMatch(r.act, p.act) || r.sub == "1"
```

**Key Features:**
- `keyMatch`: Supports wildcard (*) matching for resources
- `regexMatch`: Supports regex patterns for actions  
- `r.sub == "1"`: User ID "1" (admin) bypasses all checks

## Implementation Details

### 1. HTTP/gRPC Middleware
- Uses Kratos `selector` middleware for JWT + Casbin
- Whitelist: `/api.auth.v1.User/Login` and `/api.auth.v1.User/CreateUser`
- Resources extracted from `info.Operation()` 
- Actions: HTTP method for REST, "call" for gRPC

### 2. GraphQL Directives
- Custom `@auth` directive in schema
- Requires `policy` and `act` parameters
- Integrated with Casbin enforcement
- Example: `@auth(policy: "Query.users", act: "query")`

### 3. Casbin Usecase
Located in `internal/biz/casbin.go`:
- `Enforce(ctx, userID, resource, action)`
- Loads policies from database
- Supports runtime policy updates

## Administration

### Web UI
Accessible at `/casbin` for policy management.

### Default Policies
Initial policies are loaded from database seeds.

### Policy Storage
Policies are stored in the `casbin_rules` table with schema:
- `ptype`: "p" (policy), "g" (role assignment)
- `v0`: subject (user/role)
- `v1`: resource/object
- `v2`: action
- `v3`, `v4`, `v5`: optional fields

## Best Practices

1. **Least Privilege**: Grant minimum required permissions
2. **Role Hierarchy**: Use role inheritance for simplicity
3. **Resource Naming**: Follow consistent naming conventions
4. **Testing**: Test policies with different user roles
5. **Auditing**: Regularly review and audit policies

## Troubleshooting

### Common Issues

1. **Permission Denied**
   - Check user role assignments (`g` policies)
   - Verify resource/action matches policy
   - Check role hierarchy

2. **Policy Not Working**
   - Ensure Casbin enforcer is reloaded after policy changes
   - Verify policy syntax in database
   - Check model matcher logic

3. **Performance Issues**
   - Policies are cached in memory
   - Consider policy optimization for large rule sets
   - Use wildcards judiciously

## References

- [Casbin Documentation](https://casbin.org/docs/overview)
- [Kratos Middleware](https://go-kratos.dev/docs/component/middleware/)
- [GraphQL Directives](https://gqlgen.com/reference/directives/)
