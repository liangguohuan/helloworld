# GraphQL 快速启动指南

本文档为新手提供最简化的GraphQL开发入门指南。

## 5分钟快速开始

### 步骤1：环境准备

```bash
# 1. 确保Go已安装（1.19+）
go version

# 2. 安装必要工具
go install github.com/99designs/gqlgen@latest
go install entgo.io/ent/cmd/ent@latest

# 3. 进入项目目录
cd /Users/liangguohuan/go/src/helloworld
```

### 步骤2：启动服务

```bash
# 1. 安装依赖
make init

# 2. 生成所有代码
make all

# 3. 启动服务
make restart
```

### 步骤3：访问GraphQL Playground

打开浏览器访问：http://localhost:8000/graphql

### 步骤4：测试查询

在GraphQL Playground中尝试以下查询：

```graphql
# 测试用户查询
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
    totalCount
  }
}

# 测试登录（使用测试账号）
# 注意：实际登录需要通过REST API获取token
```

## 开发第一个GraphQL功能

### 目标：添加一个简单的"Hello World"查询

#### 步骤1：在Schema中添加查询

编辑 `internal/graphql/schema/schema.graphqls`，在文件末尾添加：

```graphql
extend type Query {
  # 简单的Hello World查询
  hello(name: String!): String!
}
```

#### 步骤2：生成Resolver代码

```bash
# 生成GraphQL代码
go generate ./...
```

#### 步骤3：实现Resolver

编辑 `internal/graphql/resolver/schema.resolvers.go`，在文件末尾添加：

```go
// Hello 查询解析器
func (r *queryResolver) Hello(ctx context.Context, name string) (string, error) {
    return fmt.Sprintf("Hello, %s!", name), nil
}
```

#### 步骤4：重启服务

```bash
# 重启服务
make restart
```

#### 步骤5：测试新功能

在GraphQL Playground中测试：

```graphql
query {
  hello(name: "World")
}
```

应该返回：
```json
{
  "data": {
    "hello": "Hello, World!"
  }
}
```

## 常用开发命令

### 代码生成
```bash
# 生成所有代码（包括Ent和GraphQL）
make all

# 仅生成GraphQL代码
go generate ./...

# 重新生成Ent模型
cd internal/data/ent && go generate ./...
```

### 服务管理
```bash
# 启动/重启服务
make restart

# 构建项目
make build

# 查看帮助
make help
```

### 数据库操作
```bash
# 生成数据库迁移（如果使用迁移）
# 根据项目配置而定
```

## 调试技巧

### 1. 查看日志
```bash
# 查看服务日志（在终端中）
# 服务启动后会显示日志信息

# SQL日志在 logs/sql/ 目录
```

### 2. GraphQL错误
- GraphQL错误会返回详细的错误信息
- 检查Playground中的"Errors"标签页
- 查看服务终端输出的错误日志

### 3. 权限问题
- 确保使用正确的JWT token
- 检查用户角色和权限
- 验证 `@auth` 指令配置

## 测试账号

- **用户名**: admin
- **密码**: 123456

> 注意：GraphQL Playground本身不处理登录，需要通过REST API登录获取token，然后在Playground的Headers中添加：`{"Authorization": "Bearer YOUR_TOKEN"}`

## 下一步学习

完成快速入门后，建议：

1. **阅读完整文档**：查看 `GRAPHQL_DEVELOPMENT_GUIDE.md`
2. **学习示例**：查看 `GRAPHQL_EXAMPLE_WORKFLOW.md`
3. **实践练习**：按照示例添加一个完整的功能
4. **深入理解**：研究现有代码（用户、角色、公司管理）

## 常见问题

### Q1: 代码生成失败怎么办？
A: 检查：
1. gqlgen是否安装：`go install github.com/99designs/gqlgen@latest`
2. Schema语法是否正确
3. 文件权限是否足够

### Q2: 服务启动失败怎么办？
A: 检查：
1. 端口8000是否被占用
2. 数据库连接配置
3. 依赖是否完整安装

### Q3: GraphQL查询返回空数据？
A: 检查：
1. 数据库是否有数据
2. 权限是否正确
3. 查询条件是否匹配

### Q4: 如何添加新的数据库表？
A: 参考 `GRAPHQL_EXAMPLE_WORKFLOW.md` 中的产品管理示例

## 获取帮助

1. **查看现有代码**：参考 `internal/graphql/` 目录
2. **阅读API文档**：查看 `../../api/API_DOCUMENTATION.md`
3. **检查Makefile**：了解可用命令
4. **查看.clinerules**：了解项目特定规则

---

**快速参考**：
- 主文档：`GRAPHQL_DEVELOPMENT_GUIDE.md`
- 示例：`GRAPHQL_EXAMPLE_WORKFLOW.md`
- API文档：`../../api/API_DOCUMENTATION.md`
- 构建命令：`Makefile`

**记住**：遇到问题时，先检查日志，再查看文档，最后参考现有代码实现。
