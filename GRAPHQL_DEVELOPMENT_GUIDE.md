# GraphQL 开发指南

本文档为项目提供详细的GraphQL开发指南，帮助新手快速上手GraphQL开发。

## 目录

1. [项目概述](#项目概述)
2. [GraphQL架构说明](#graphql架构说明)
3. [开发环境设置](#开发环境设置)
4. [GraphQL Schema设计](#graphql-schema设计)
5. [Resolver实现](#resolver实现)
6. [添加新的GraphQL类型](#添加新的graphql类型)
7. [添加新的查询和变更](#添加新的查询和变更)
8. [添加字段解析器](#添加字段解析器)
9. [权限控制](#权限控制)
10. [测试和调试](#测试和调试)
11. [代码生成](#代码生成)
12. [常见问题](#常见问题)

## 项目概述

本项目是一个基于Go语言的微服务项目，使用以下技术栈：
- **框架**: Kratos微服务框架
- **ORM**: Ent (Entity Framework)
- **GraphQL**: gqlgen
- **数据库**: 支持多种数据库（通过Ent）
- **权限控制**: Casbin RBAC

项目采用分层架构：
- `api/`: Protocol Buffer定义和API文档
- `internal/biz/`: 业务逻辑层
- `internal/data/`: 数据访问层（Ent）
- `internal/service/`: 服务层
- `internal/graphql/`: GraphQL相关代码
- `cmd/server/`: 应用入口

## GraphQL架构说明

### 文件结构

```
internal/graphql/
├── generate.go          # 代码生成指令
├── gqlgen.yml          # gqlgen配置文件
├── models_gen.go       # 生成的模型代码
├── tools.go           # 工具文件
├── generated/         # 生成的GraphQL代码
│   └── generated.go   # GraphQL执行器
├── handler/           # GraphQL处理器
│   └── handler.go    # HTTP处理器
├── resolver/          # 解析器实现
│   ├── resolver.go   # 解析器依赖注入
│   ├── schema.resolvers.go  # 自定义解析器
│   └── ent.resolvers.go    # Ent生成的解析器
└── schema/           # GraphQL Schema定义
    ├── schema.graphqls     # 自定义Schema
    ├── ent.graphqls        # Ent生成的Schema
    └── directive.graphqls  # 指令定义
```

### 技术栈

1. **gqlgen**: Go语言的GraphQL实现框架
2. **Ent集成**: 自动从Ent模型生成GraphQL类型
3. **Relay规范**: 支持分页和全局对象标识
4. **自定义指令**: 支持权限控制等自定义指令

## 开发环境设置

### 前置要求

1. **Go 1.19+**: 确保已安装Go语言环境
2. **gqlgen**: 代码生成工具
   ```bash
   go install github.com/99designs/gqlgen@latest
   ```
3. **Ent**: ORM框架
   ```bash
   go install entgo.io/ent/cmd/ent@latest
   ```

### 环境初始化

1. 克隆项目并进入项目目录：
   ```bash
   cd /Users/liangguohuan/go/src/helloworld
   ```

2. 安装依赖：
   ```bash
   make init
   ```

3. 生成所有代码：
   ```bash
   make all
   ```

4. 启动服务：
   ```bash
   make restart
   ```

### 测试账号

开发测试时可以使用以下账号：
- **用户名**: admin
- **密码**: 123456

## GraphQL Schema设计

### Schema文件说明

项目中有三个主要的Schema文件：

1. **ent.graphqls**: 由Ent自动生成的Schema，包含：
   - 所有Ent模型对应的GraphQL类型
   - 分页连接类型（Connection/Edge）
   - 查询方法（companies, roles, users等）
   - 输入类型（WhereInput, CreateInput, UpdateInput）

2. **schema.graphqls**: 自定义Schema扩展，包含：
   - 自定义类型扩展（如User.roles字段）
   - 自定义查询和变更
   - 自定义指令使用

3. **directive.graphqls**: 自定义指令定义

### 类型系统

#### 基础类型
- **标量类型**: ID, String, Int, Boolean, Time
- **对象类型**: User, Company, Role
- **接口类型**: Node（遵循Relay规范）
- **输入类型**: CreateUserInput, UpdateUserInput等

#### 分页类型（Relay规范）
```graphql
type UserConnection {
  edges: [UserEdge]
  pageInfo: PageInfo!
  totalCount: Int!
}

type UserEdge {
  node: User
  cursor: Cursor!
}

type PageInfo {
  hasNextPage: Boolean!
  hasPreviousPage: Boolean!
  startCursor: Cursor
  endCursor: Cursor
}
```

### 查询示例

#### 基本查询
```graphql
# 查询单个用户
query {
  node(id: "1") {
    ... on User {
      id
      name
      email
      roles
    }
  }
}

# 查询用户列表（分页）
query {
  users(first: 10, where: { name: "admin" }) {
    edges {
      node {
        id
        name
        email
      }
    }
    pageInfo {
      hasNextPage
      endCursor
    }
    totalCount
  }
}
```

#### 自定义查询
```graphql
# 查询用户角色
query {
  getUserRoles(userId: "1")
}

# 批量查询用户角色
query {
  getUsersRoles(userIds: ["1", "2", "3"]) {
    userId
    roles
  }
}
```

### 变更示例
```graphql
# 添加用户角色
mutation {
  addUserRole(userId: "1", role: "admin")
}

# 删除用户角色
mutation {
  deleteUserRole(userId: "1", role: "admin")
}
```

## Resolver实现

### Resolver结构

```go
type Resolver struct {
    client *ent.Client  // Ent数据库客户端
    uc     *biz.CasbinUsecase  // 业务逻辑用例
}

type mutationResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }
type userResolver struct{ *Resolver }
```

### Resolver方法示例

#### 查询解析器
```go
// GetUserRoles 解析器实现
func (r *queryResolver) GetUserRoles(ctx context.Context, userID string) ([]string, error) {
    roles, err := r.uc.GetRolesForUser(ctx, userID)
    if err != nil {
        return nil, err
    }
    return roles, nil
}
```

#### 变更解析器
```go
// AddUserRole 解析器实现
func (r *mutationResolver) AddUserRole(ctx context.Context, userID string, role string) (bool, error) {
    success, err := r.uc.AddRoleForUser(ctx, userID, role)
    if err != nil {
        return false, err
    }
    return success, nil
}
```

#### 字段解析器
```go
// User.roles 字段解析器
func (r *userResolver) Roles(ctx context.Context, obj *ent.User) ([]string, error) {
    userID := fmt.Sprintf("%d", obj.ID)
    roles, err := r.uc.GetRolesForUser(ctx, userID)
    if err != nil {
        // 错误处理：返回空数组避免查询中断
        return []string{}, nil
    }
    return roles, nil
}
```

## 添加新的GraphQL类型

### 步骤1：定义Ent模型

如果类型对应数据库表，首先在Ent中定义模型：

```go
// internal/data/ent/schema/product.go
package schema

import (
    "entgo.io/ent"
    "entgo.io/ent/schema/field"
)

type Product struct {
    ent.Schema
}

func (Product) Fields() []ent.Field {
    return []ent.Field{
        field.String("name"),
        field.Float("price"),
        field.Int("stock"),
    }
}
```

### 步骤2：生成Ent代码

```bash
# 进入ent目录
cd internal/data/ent

# 生成Ent代码
go generate ./...
```

### 步骤3：生成GraphQL类型

Ent会自动生成对应的GraphQL类型到 `ent.graphqls` 文件中。

### 步骤4：自定义类型扩展

如果需要扩展自动生成的类型，在 `schema.graphqls` 中添加：

```graphql
extend type Product {
  # 自定义字段
  formattedPrice: String!
  isInStock: Boolean!
}
```

## 添加新的查询和变更

### 步骤1：在Schema中定义

在 `schema.graphqls` 中添加查询或变更定义：

```graphql
extend type Query {
  # 产品查询
  product(id: ID!): Product
  products(
    after: Cursor
    first: Int
    before: Cursor
    last: Int
    where: ProductWhereInput
  ): ProductConnection! @auth(policy: "/products", act: "read")
}

extend type Mutation {
  # 产品管理
  createProduct(input: CreateProductInput!): Product! @auth(policy: "/products", act: "create")
  updateProduct(id: ID!, input: UpdateProductInput!): Product! @auth(policy: "/products", act: "update")
  deleteProduct(id: ID!): Boolean! @auth(policy: "/products", act: "delete")
}
```

### 步骤2：生成Resolver代码

运行gqlgen生成解析器骨架：

```bash
# 在项目根目录执行
go generate ./...
```

### 步骤3：实现Resolver

在 `schema.resolvers.go` 中实现解析器方法：

```go
// Product 查询解析器
func (r *queryResolver) Product(ctx context.Context, id int64) (*ent.Product, error) {
    return r.client.Product.Get(ctx, id)
}

// Products 查询解析器
func (r *queryResolver) Products(ctx context.Context, after *ent.Cursor, first *int, before *ent.Cursor, last *int, where *ent.ProductWhereInput) (*ent.ProductConnection, error) {
    return r.client.Product.Query().
        Paginate(ctx, after, first, before, last,
            ent.WithProductFilter(where.Filter),
        )
}

// CreateProduct 变更解析器
func (r *mutationResolver) CreateProduct(ctx context.Context, input ent.CreateProductInput) (*ent.Product, error) {
    return r.client.Product.Create().
        SetName(input.Name).
        SetPrice(input.Price).
        SetStock(input.Stock).
        Save(ctx)
}
```

### 步骤4：添加业务逻辑

如果查询需要复杂的业务逻辑，在 `internal/biz/` 中添加用例：

```go
// internal/biz/product.go
package biz

import (
    "context"
    "helloworld/internal/data/ent"
)

type ProductUsecase struct {
    client *ent.Client
}

func (uc *ProductUsecase) CreateProduct(ctx context.Context, input *ent.CreateProductInput) (*ent.Product, error) {
    // 业务逻辑验证
    if input.Price <= 0 {
        return nil, errors.New("价格必须大于0")
    }
    
    // 创建产品
    return uc.client.Product.Create().
        SetName(input.Name).
        SetPrice(input.Price).
        SetStock(input.Stock).
        Save(ctx)
}
```

## 添加字段解析器

### 步骤1：在Schema中定义字段

在 `schema.graphqls` 中扩展类型添加字段：

```graphql
extend type Product {
  # 计算字段
  formattedPrice: String!
  isInStock: Boolean!
  category: Category
}
```

### 步骤2：实现字段解析器

在 `schema.resolvers.go` 中添加字段解析器：

```go
// FormattedPrice 字段解析器
func (r *productResolver) FormattedPrice(ctx context.Context, obj *ent.Product) (string, error) {
    return fmt.Sprintf("¥%.2f", obj.Price), nil
}

// IsInStock 字段解析器
func (r *productResolver) IsInStock(ctx context.Context, obj *ent.Product) (bool, error) {
    return obj.Stock > 0, nil
}

// Category 字段解析器
func (r *productResolver) Category(ctx context.Context, obj *ent.Product) (*ent.Category, error) {
    return obj.QueryCategory().Only(ctx)
}
```

## 权限控制

### 权限指令

项目使用 `@auth` 指令进行权限控制：

```graphql
extend type Query {
  products: ProductConnection! @auth(policy: "/products", act: "read")
}

extend type Mutation {
  createProduct(input: CreateProductInput!): Product! @auth(policy: "/products", act: "create")
}
```

### 指令参数

- `policy`: 资源路径（如 "/products"）
- `act`: 操作类型（"create", "read", "update", "delete"）

### 权限验证流程

1. **请求到达**: GraphQL请求包含JWT token
2. **中间件验证**: `internal/middleware/casbin.go` 验证token
3. **指令执行**: `@auth` 指令检查用户权限
4. **解析器执行**: 只有通过权限检查的请求才会执行解析器

### 添加新权限

1. 在Casbin策略中添加规则：
   ```
   p, admin, /products, create
   p, user, /products, read
   ```

2. 在Schema中使用 `@auth` 指令保护资源

## 测试和调试

### GraphQL Playground

服务启动后，可以通过以下地址访问GraphQL Playground：

```
http://localhost:8000/graphql
```

### 测试查询

#### 测试用户角色查询
```graphql
query {
  getUserRoles(userId: "1")
}
```

#### 测试添加角色
```graphql
mutation {
  addUserRole(userId: "1", role: "admin")
}
```

#### 测试分页查询
```graphql
query {
  users(first: 5) {
    edges {
      node {
        id
        name
        email
        roles
      }
    }
    pageInfo {
      hasNextPage
      endCursor
    }
    totalCount
  }
}
```

### 调试技巧

1. **查看SQL日志**: SQL查询日志在 `logs/sql/` 目录
2. **错误处理**: GraphQL错误会返回详细的错误信息
3. **性能监控**: 使用GraphQL查询复杂度分析

## 代码生成

### gqlgen配置

`gqlgen.yml` 配置文件说明：

```yaml
schema:
  - "schema/*.graphqls"  # Schema文件路径

exec:
  filename: generated/generated.go  # 生成的执行器代码
  package: generated

resolver:
  layout: follow-schema  # 解析器布局方式
  dir: resolver  # 解析器目录
  package: resolver
  filename_template: "{name}.resolvers.go"  # 解析器文件名模板

autobind:
  - helloworld/internal/data/ent  # 自动绑定Ent类型

models:
  ID:
    model:
      - github.com/99designs/gqlgen/graphql.Int64  # ID类型映射
```

### 生成命令

#### 生成所有GraphQL代码
```bash
# 在项目根目录执行
go generate ./...
```

#### 仅生成GraphQL代码
```bash
# 进入graphql目录
cd internal/graphql

# 运行gqlgen
go run github.com/99designs/gqlgen generate
```

#### 重新生成Ent和GraphQL代码
```bash
# 完整重新生成
make all
```

### 生成流程

1. **Schema变更**: 修改 `.graphqls` 文件
2. **运行生成**: `go generate ./...`
3. **实现解析器**: 在生成的骨架代码中实现业务逻辑
4. **测试验证**: 使用GraphQL Playground测试

## 常见问题

### 1. 代码生成失败

**问题**: 运行 `go generate ./...` 失败

**解决方案**:
1. 检查gqlgen是否安装：`go install github.com/99designs/gqlgen@latest`
2. 检查Schema语法是否正确
3. 检查gqlgen.yml配置

### 2. 类型不匹配

**问题**: Ent类型和GraphQL类型不匹配

**解决方案**:
1. 检查 `autobind` 配置是否正确
2. 确保Ent模型已正确生成
3. 检查类型映射配置

### 3. 权限验证失败

**问题**: `@auth` 指令验证失败

**解决方案**:
1. 检查JWT token是否正确
2. 检查Casbin策略配置
3. 验证用户角色和权限

### 4. 分页查询错误

**问题**: 分页查询返回空或错误

**解决方案**:
1. 检查cursor格式是否正确
2. 验证where条件语法
3. 检查数据库数据

### 5. 字段解析器不执行

**问题**: 自定义字段返回null

**解决方案**:
1. 检查字段解析器方法签名是否正确
2. 验证解析器是否已注册
3. 检查错误处理

## 最佳实践

### 1. Schema设计
- 使用描述性的类型和字段名
- 遵循GraphQL命名规范（camelCase）
- 为字段添加文档注释
- 使用接口实现多态

### 2. Resolver实现
- 保持解析器简洁，将复杂逻辑移到biz层
- 正确处理错误和空值
- 使用数据加载器优化N+1查询
- 实现适当的日志记录

### 3. 性能优化
- 使用分页避免返回大量数据
- 实现查询复杂度限制
- 使用数据加载器批量查询
- 缓存频繁访问的数据

### 4. 安全性
- 对所有变更操作使用 `@auth` 指令
- 验证输入数据
- 防止GraphQL查询攻击（深度限制、查询复杂度限制）
- 使用HTTPS传输敏感数据
- 定期更新依赖库

### 5. 代码维护
- 保持Schema和Resolver同步
- 编写单元测试
- 使用版本控制
- 文档及时更新

## 总结

本指南涵盖了从环境设置到高级开发的完整GraphQL开发流程。通过遵循这些步骤和最佳实践，您可以：

1. **快速上手**: 使用现有的项目结构和工具链
2. **高效开发**: 利用Ent和gqlgen的代码生成能力
3. **安全可靠**: 集成Casbin权限控制和最佳安全实践
4. **易于维护**: 遵循分层架构和代码规范

### 下一步

1. **实践练习**: 尝试添加一个新的GraphQL类型和查询
2. **深入学习**: 研究gqlgen和Ent的官方文档
3. **性能优化**: 实现数据加载器和查询缓存
4. **监控部署**: 添加GraphQL查询监控和性能分析

### 资源链接

- [gqlgen官方文档](https://gqlgen.com/)
- [Ent官方文档](https://entgo.io/)
- [GraphQL官方规范](https://graphql.org/)
- [Kratos微服务框架](https://go-kratos.dev/)

---

**最后更新**: 2025年12月17日  
**维护者**: 项目开发团队  
**版本**: 1.0.0

> 提示：本文档会根据项目发展持续更新，请定期查看最新版本。
