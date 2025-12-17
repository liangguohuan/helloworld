# API Documentation

This document provides comprehensive documentation for all Protocol Buffer (.proto) files in the API.

## Table of Contents

1. [Authentication Service (api/auth/v1/user.proto)](#authentication-service)
2. [Permission Service (api/auth/v1/permission.proto)](#permission-service)
3. [Company Service (api/base/v1/company.proto)](#company-service)

---

## Authentication Service

**File:** `api/auth/v1/user.proto`
**Package:** `api.auth.v1`

### Service: User

The User service provides user management and authentication functionality.

#### RPC Methods

| Method | HTTP Method | Path | Description |
|--------|-------------|------|-------------|
| `CreateUser` | POST | `/v1/users` | Create a new user |
| `UpdateUser` | PUT | `/v1/users/{id}` | Update an existing user |
| `DeleteUser` | DELETE | `/v1/users/{id}` | Delete a user |
| `GetUser` | GET | `/v1/users/{id}` | Get user details |
| `ListUser` | GET | `/v1/users` | List users with pagination |
| `Login` | POST | `/v1/login` | User login |

#### Message Definitions

##### CreateUserRequest
Creates a new user.

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `name` | `string` | `min_len: 1, max_len: 100` | User's name |
| `email` | `string` | `email: true` | User's email address |
| `password` | `string` | `min_len: 6` | User's password |

##### CreateUserReply
Response after creating a user.

| Field | Type | Description |
|-------|------|-------------|
| `user` | `UserInfo` | Created user information |

##### UpdateUserRequest
Updates an existing user.

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `id` | `int64` | `gt: 0` | User ID |
| `name` | `string` | `min_len: 1, max_len: 100` | Updated name |
| `email` | `string` | `email: true` | Updated email |

##### UpdateUserReply
Response after updating a user.

| Field | Type | Description |
|-------|------|-------------|
| `user` | `UserInfo` | Updated user information |

##### DeleteUserRequest
Deletes a user.

| Field | Type | Description |
|-------|------|-------------|
| `id` | `int64` | User ID |

##### DeleteUserReply
Empty response after deleting a user.

##### GetUserRequest
Gets user details.

| Field | Type | Description |
|-------|------|-------------|
| `id` | `int64` | User ID |

##### UserInfo
User information structure.

| Field | Type | JSON Name | Description |
|-------|------|-----------|-------------|
| `id` | `int64` | - | User ID |
| `name` | `string` | - | User's name |
| `email` | `string` | - | User's email |
| `phone` | `string` | - | User's phone number |
| `created_at` | `string` | `created_at` | Creation timestamp |
| `updated_at` | `string` | `updated_at` | Last update timestamp |
| `roles` | `repeated string` | - | User roles |

##### GetUserReply
Response with user details.

| Field | Type | Description |
|-------|------|-------------|
| `user` | `UserInfo` | User information |

##### ListUserRequest
Lists users with pagination.

| Field | Type | Description |
|-------|------|-------------|
| `page` | `int32` | Page number |
| `page_size` | `int32` | Items per page |
| `name` | `string` | Filter by name |

##### ListUserReply
Response with user list.

| Field | Type | Description |
|-------|------|-------------|
| `results` | `repeated UserInfo` | List of users |
| `total` | `int64` | Total number of users |

##### LoginRequest
User login request.

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `email` | `string` | `email: true` | User's email |
| `password` | `string` | `min_len: 6` | User's password |

##### LoginReply
Login response with authentication token.

| Field | Type | Description |
|-------|------|-------------|
| `token` | `string` | JWT authentication token |

---

## Permission Service

**File:** `api/auth/v1/permission.proto`
**Package:** `api.auth.v1`

### Service: Permission

The Permission service provides role-based access control (RBAC) and policy management.

#### RPC Methods

##### User-Role Management
| Method | HTTP Method | Path | Description |
|--------|-------------|------|-------------|
| `AddRoleForUser` | POST | `/v1/permissions/roles` | Add role to user |
| `DeleteRoleForUser` | DELETE | `/v1/permissions/roles` | Remove role from user |
| `GetRolesForUser` | GET | `/v1/permissions/roles/{user_id}` | Get user's roles |

##### Policy Management
| Method | HTTP Method | Path | Description |
|--------|-------------|------|-------------|
| `AddPolicy` | POST | `/v1/permissions/policies` | Add a policy rule |
| `DeletePolicy` | DELETE | `/v1/permissions/policies` | Delete a policy rule |
| `GetPolicies` | GET | `/v1/permissions/policies` | List policies with pagination |
| `UpdatePolicy` | PUT | `/v1/permissions/policies` | Update a policy rule |
| `ReloadPolicy` | POST | `/v1/permissions/reload` | Reload policies from storage |

##### Role Management
| Method | HTTP Method | Path | Description |
|--------|-------------|------|-------------|
| `ListRoles` | GET | `/v1/roles` | List roles with pagination |
| `CreateRole` | POST | `/v1/roles` | Create a new role |
| `UpdateRole` | PUT | `/v1/roles/{id}` | Update a role |
| `DeleteRole` | DELETE | `/v1/roles/{id}` | Delete a role |

#### Message Definitions

##### User-Role Management Messages

**AddRoleForUserRequest**
Adds a role to a user.

| Field | Type | Description |
|-------|------|-------------|
| `user_id` | `string` | User identifier |
| `role` | `string` | Role name |

**AddRoleForUserReply**
Response after adding role.

| Field | Type | Description |
|-------|------|-------------|
| `success` | `bool` | Operation success status |

**DeleteRoleForUserRequest**
Removes a role from a user.

| Field | Type | Description |
|-------|------|-------------|
| `user_id` | `string` | User identifier |
| `role` | `string` | Role name |

**DeleteRoleForUserReply**
Response after removing role.

| Field | Type | Description |
|-------|------|-------------|
| `success` | `bool` | Operation success status |

**GetRolesForUserRequest**
Gets roles for a user.

| Field | Type | Description |
|-------|------|-------------|
| `user_id` | `string` | User identifier |

**GetRolesForUserReply**
Response with user's roles.

| Field | Type | Description |
|-------|------|-------------|
| `roles` | `repeated string` | List of role names |

##### Policy Management Messages

**AddPolicyRequest**
Adds a policy rule.

| Field | Type | Description |
|-------|------|-------------|
| `subject` | `string` | Subject (user/role) |
| `object` | `string` | Object (resource) |
| `action` | `string` | Action (operation) |

**AddPolicyReply**
Response after adding policy.

| Field | Type | Description |
|-------|------|-------------|
| `success` | `bool` | Operation success status |

**DeletePolicyRequest**
Deletes a policy rule.

| Field | Type | Description |
|-------|------|-------------|
| `subject` | `string` | Subject (user/role) |
| `object` | `string` | Object (resource) |
| `action` | `string` | Action (operation) |

**DeletePolicyReply**
Response after deleting policy.

| Field | Type | Description |
|-------|------|-------------|
| `success` | `bool` | Operation success status |

**GetPoliciesRequest**
Lists policies with pagination.

| Field | Type | Description |
|-------|------|-------------|
| `page` | `int32` | Page number |
| `page_size` | `int32` | Items per page |
| `search` | `string` | Search across subject, object, action |

**PolicyRule**
Policy rule structure.

| Field | Type | Description |
|-------|------|-------------|
| `subject` | `string` | Subject (user/role) |
| `object` | `string` | Object (resource) |
| `action` | `string` | Action (operation) |

**GetPoliciesReply**
Response with policy list.

| Field | Type | Description |
|-------|------|-------------|
| `policies` | `repeated PolicyRule` | List of policy rules |
| `total` | `int32` | Total number of policies |

**UpdatePolicyRequest**
Updates a policy rule.

| Field | Type | Description |
|-------|------|-------------|
| `old_subject` | `string` | Original subject |
| `old_object` | `string` | Original object |
| `old_action` | `string` | Original action |
| `new_subject` | `string` | New subject |
| `new_object` | `string` | New object |
| `new_action` | `string` | New action |

**UpdatePolicyReply**
Response after updating policy.

| Field | Type | Description |
|-------|------|-------------|
| `success` | `bool` | Operation success status |

**ReloadPolicyRequest**
Empty request to reload policies.

**ReloadPolicyReply**
Response after reloading policies.

| Field | Type | Description |
|-------|------|-------------|
| `success` | `bool` | Operation success status |

##### Role Management Messages

**ListRolesRequest**
Lists roles with pagination.

| Field | Type | Description |
|-------|------|-------------|
| `page` | `int32` | Page number |
| `page_size` | `int32` | Items per page |
| `search` | `string` | Search/filter by name |

**RoleInfo**
Role information structure.

| Field | Type | Description |
|-------|------|-------------|
| `id` | `int32` | Role ID |
| `name` | `string` | Role name |
| `description` | `string` | Role description |
| `created_at` | `string` | Creation timestamp |
| `updated_at` | `string` | Last update timestamp |

**ListRolesReply**
Response with role list.

| Field | Type | Description |
|-------|------|-------------|
| `roles` | `repeated RoleInfo` | List of roles |
| `total` | `int32` | Total number of roles |

**CreateRoleRequest**
Creates a new role.

| Field | Type | Description |
|-------|------|-------------|
| `name` | `string` | Role name |
| `description` | `string` | Role description |

**CreateRoleReply**
Response after creating role.

| Field | Type | Description |
|-------|------|-------------|
| `role` | `RoleInfo` | Created role information |

**UpdateRoleRequest**
Updates a role.

| Field | Type | Description |
|-------|------|-------------|
| `id` | `int32` | Role ID |
| `name` | `string` | Updated role name |
| `description` | `string` | Updated role description |

**UpdateRoleReply**
Response after updating role.

| Field | Type | Description |
|-------|------|-------------|
| `role` | `RoleInfo` | Updated role information |

**DeleteRoleRequest**
Deletes a role.

| Field | Type | Description |
|-------|------|-------------|
| `id` | `int32` | Role ID |

**DeleteRoleReply**
Response after deleting role.

| Field | Type | Description |
|-------|------|-------------|
| `success` | `bool` | Operation success status |

---

## Company Service

**File:** `api/base/v1/company.proto`
**Package:** `api.base.v1`

### Service: Company

The Company service provides company management functionality.

#### RPC Methods

| Method | HTTP Method | Path | Description |
|--------|-------------|------|-------------|
| `CreateCompany` | POST | `/v1/companies` | Create a new company |
| `UpdateCompany` | PUT | `/v1/companies/{id}` | Update an existing company |
| `DeleteCompany` | DELETE | `/v1/companies/{id}` | Delete a company |
| `GetCompany` | GET | `/v1/companies/{id}` | Get company details |
| `ListCompany` | GET | `/v1/companies` | List companies with pagination |

#### Message Definitions

##### CreateCompanyRequest
Creates a new company.

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `name` | `string` | `min_len: 1, max_len: 200` | Company name |

##### CreateCompanyReply
Response after creating a company.

| Field | Type | Description |
|-------|------|-------------|
| `company` | `CompanyInfo` | Created company information |

##### UpdateCompanyRequest
Updates an existing company.

| Field | Type | Validation | Description |
|-------|------|------------|-------------|
| `id` | `int64` | `gt: 0` | Company ID |
| `name` | `string` | `min_len: 1, max_len: 200` | Updated company name |

##### UpdateCompanyReply
Response after updating a company.

| Field | Type | Description |
|-------|------|-------------|
| `company` | `CompanyInfo` | Updated company information |

##### DeleteCompanyRequest
Deletes a company.

| Field | Type | Description |
|-------|------|-------------|
| `id` | `int64` | Company ID |

##### DeleteCompanyReply
Empty response after deleting a company.

##### GetCompanyRequest
Gets company details.

| Field | Type | Description |
|-------|------|-------------|
| `id` | `int64` | Company ID |

##### CompanyInfo
Company information structure.

| Field | Type | JSON Name | Description |
|-------|------|-----------|-------------|
| `id` | `int64` | - | Company ID |
| `name` | `string` | - | Company name |
| `created_at` | `string` | `created_at` | Creation timestamp |
| `updated_at` | `string` | `updated_at` | Last update timestamp |

##### GetCompanyReply
Response with company details.

| Field | Type | Description |
|-------|------|-------------|
| `company` | `CompanyInfo` | Company information |

##### ListCompanyRequest
Lists companies with pagination.

| Field | Type | Description |
|-------|------|-------------|
| `page` | `int32` | Page number |
| `page_size` | `int32` | Items per page |
| `name` | `string` | Filter by name |

##### ListCompanyReply
Response with company list.

| Field | Type | Description |
|-------|------|-------------|
| `results` | `repeated CompanyInfo` | List of companies |
| `total` | `int64` | Total number of companies |

---

## Validation Rules Summary

### String Validations
- `min_len: N` - Minimum length of N characters
- `max_len: N` - Maximum length of N characters
- `email: true` - Must be a valid email format

### Integer Validations
- `gt: 0` - Must be greater than 0

### Common Patterns
- User names: 1-100 characters
- Company names: 1-200 characters
- Passwords: Minimum 6 characters
- Email addresses: Must be valid email format

---

## HTTP Endpoints Summary

### Authentication Endpoints
- `POST /v1/users` - Create user
- `PUT /v1/users/{id}` - Update user
- `DELETE /v1/users/{id}` - Delete user
- `GET /v1/users/{id}` - Get user
- `GET /v1/users` - List users
- `POST /v1/login` - User login

### Permission Endpoints
- `POST /v1/permissions/roles` - Add role to user
- `DELETE /v1/permissions/roles` - Remove role from user
- `GET /v1/permissions/roles/{user_id}` - Get user's roles
- `POST /v1/permissions/policies` - Add policy
- `DELETE /v1/permissions/policies` - Delete policy
- `GET /v1/permissions/policies` - List policies
- `PUT /v1/permissions/policies` - Update policy
- `POST /v1/permissions/reload` - Reload policies
- `GET /v1/roles` - List roles
- `POST /v1/roles` - Create role
- `PUT /v1/roles/{id}` - Update role
- `DELETE /v1/roles/{id}` - Delete role

### Company Endpoints
- `POST /v1/companies` - Create company
- `PUT /v1/companies/{id}` - Update company
- `DELETE /v1/companies/{id}` - Delete company
- `GET /v1/companies/{id}` - Get company
- `GET /v1/companies` - List companies

---

## Usage Examples

### Generate Documentation
To regenerate the OpenAPI specification from proto files:
```bash
make api
```

This will generate/update the `openapi.yaml` file in the root directory.

### View Documentation
1. Open `api/API_DOCUMENTATION.md` in VS Code for formatted Markdown view
2. Use the OpenAPI specification at `openapi.yaml` for API testing tools
3. Access the generated gRPC documentation through protocol buffer tools

### Testing Credentials
For testing purposes, you can use:
- Username: `admin`
- Password: `123456`

---

## Notes

- All timestamps are returned as ISO 8601 strings
- Pagination uses 1-based indexing for page numbers
- Validation rules are enforced at the API level
- HTTP endpoints map directly to gRPC service methods
- The system uses JWT tokens for authentication

---

## Related Files

- `openapi.yaml` - OpenAPI 3.0 specification
- `api/auth/v1/*.proto` - Authentication and permission proto definitions
- `api/base/v1/*.proto` - Company management proto definitions
- `Makefile` - Build and generation commands

---

## Maintenance

This documentation should be updated whenever:
1. New .proto files are added to the `api/` directory
2. Existing .proto files are modified
3. New services or messages are added
4. Validation rules change

To update this documentation manually, review all `.proto` files in the `api/` directory and update the tables and descriptions accordingly.
