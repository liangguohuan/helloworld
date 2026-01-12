# GraphQL 开发示例工作流

本文档通过一个完整的示例展示如何使用GraphQL开发指南来添加新的功能。

## 示例：添加产品管理功能

### 步骤1：定义Ent模型

创建文件 `internal/data/ent/schema/product.go`：

```go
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
        field.String("name").
            NotEmpty().
            MaxLen(200),
        field.Float("price").
            Positive(),
        field.Int("stock").
            NonNegative(),
        field.String("description").
            Optional().
            MaxLen(1000),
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

### 步骤3：检查生成的GraphQL类型

Ent会自动在 `internal/graphql/schema/ent.graphqls` 中添加：
- `Product` 类型
- `ProductConnection` 和 `ProductEdge` 分页类型
- `ProductWhereInput` 过滤条件
- `CreateProductInput` 和 `UpdateProductInput`

### 步骤4：扩展Schema

在 `internal/graphql/schema/schema.graphqls` 末尾添加：

```graphql
extend type Query {
  # 产品查询
  product(id: ID!): Product @auth(policy: "/products", act: "read")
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

extend type Product {
  # 自定义计算字段
  formattedPrice: String!
  isInStock: Boolean!
  stockStatus: String!
}
```

### 步骤5：生成Resolver代码

```bash
# 在项目根目录执行
go generate ./...
```

### 步骤6：实现Resolver

在 `internal/graphql/resolver/schema.resolvers.go` 中添加：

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
        SetNillableDescription(input.Description).
        Save(ctx)
}

// UpdateProduct 变更解析器
func (r *mutationResolver) UpdateProduct(ctx context.Context, id int64, input ent.UpdateProductInput) (*ent.Product, error) {
    return r.client.Product.UpdateOneID(id).
        SetName(input.Name).
        SetPrice(input.Price).
        SetStock(input.Stock).
        SetNillableDescription(input.Description).
        Save(ctx)
}

// DeleteProduct 变更解析器
func (r *mutationResolver) DeleteProduct(ctx context.Context, id int64) (bool, error) {
    err := r.client.Product.DeleteOneID(id).Exec(ctx)
    if err != nil {
        return false, err
    }
    return true, nil
}

// FormattedPrice 字段解析器
func (r *productResolver) FormattedPrice(ctx context.Context, obj *ent.Product) (string, error) {
    return fmt.Sprintf("¥%.2f", obj.Price), nil
}

// IsInStock 字段解析器
func (r *productResolver) IsInStock(ctx context.Context, obj *ent.Product) (bool, error) {
    return obj.Stock > 0, nil
}

// StockStatus 字段解析器
func (r *productResolver) StockStatus(ctx context.Context, obj *ent.Product) (string, error) {
    switch {
    case obj.Stock == 0:
        return "缺货", nil
    case obj.Stock < 10:
        return "库存紧张", nil
    default:
        return "充足", nil
    }
}
```

### 步骤7：添加业务逻辑（可选）

如果需要复杂的业务逻辑，创建 `internal/biz/product.go`：

```go
package biz

import (
    "context"
    "errors"
    "helloworld/internal/data/ent"
)

type ProductUsecase struct {
    client *ent.Client
}

func NewProductUsecase(client *ent.Client) *ProductUsecase {
    return &ProductUsecase{client: client}
}

func (uc *ProductUsecase) CreateProduct(ctx context.Context, input *ent.CreateProductInput) (*ent.Product, error) {
    // 业务逻辑验证
    if input.Price <= 0 {
        return nil, errors.New("价格必须大于0")
    }
    
    // 检查产品名称是否已存在
    exists, err := uc.client.Product.Query().
        Where(ent.ProductName(input.Name)).
        Exist(ctx)
    if err != nil {
        return nil, err
    }
    if exists {
        return nil, errors.New("产品名称已存在")
    }
    
    // 创建产品
    return uc.client.Product.Create().
        SetName(input.Name).
        SetPrice(input.Price).
        SetStock(input.Stock).
        SetNillableDescription(input.Description).
        Save(ctx)
}
```

### 步骤8：更新Resolver依赖

修改 `internal/graphql/resolver/resolver.go`：

```go
type Resolver struct {
    client *ent.Client
    uc     *biz.CasbinUsecase
    pu     *biz.ProductUsecase  // 新增
}

func NewResolver(client *ent.Client, uc *biz.CasbinUsecase, pu *biz.ProductUsecase) *Resolver {
    return &Resolver{client: client, uc: uc, pu: pu}
}
```

### 步骤9：测试GraphQL查询

启动服务后，在GraphQL Playground中测试：

```graphql
# 创建产品
mutation {
  createProduct(input: {
    name: "示例产品",
    price: 99.99,
    stock: 100,
    description: "这是一个示例产品"
  }) {
    id
    name
    formattedPrice
    isInStock
    stockStatus
  }
}

# 查询产品列表
query {
  products(first: 10) {
    edges {
      node {
        id
        name
        price
        formattedPrice
        stock
        isInStock
        stockStatus
      }
    }
    totalCount
  }
}

# 查询单个产品
query {
  product(id: 1) {
    id
    name
    formattedPrice
    isInStock
    stockStatus
  }
}

# 更新产品
mutation {
  updateProduct(id: 1, input: {
    name: "更新后的产品名",
    price: 89.99,
    stock: 50
  }) {
    id
    name
    formattedPrice
    stock
  }
}

# 删除产品
mutation {
  deleteProduct(id: 1)
}
```

### 步骤10：添加权限控制

在Casbin策略中添加规则：

```
p, admin, /products, create
p, admin, /products, update
p, admin, /products, delete
p, user, /products, read
```

## 总结

通过这个完整的工作流示例，您可以看到：

1. **从模型到API的完整流程**：Ent模型 → GraphQL类型 → Resolver实现
2. **代码生成的优势**：大部分样板代码自动生成
3. **权限集成**：无缝集成Casbin权限控制
4. **自定义扩展**：轻松添加计算字段和业务逻辑

这个示例展示了GraphQL开发指南中描述的最佳实践的实际应用。

---

**相关文件**：
- `GRAPHQL_DEVELOPMENT_GUIDE.md` - 完整的开发指南
- `../../api/API_DOCUMENTATION.md` - REST API文档
- `Makefile` - 构建和生成命令

**下一步**：
1. 按照这个工作流添加其他业务功能
2. 实现更复杂的业务逻辑
3. 添加单元测试和集成测试
4. 优化查询性能
