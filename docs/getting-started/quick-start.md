# 快速启动指南

欢迎来到 HelloWorld 项目！本指南将帮助你在 5 分钟内启动项目并运行。

## 📋 前置要求

在开始之前，请确保你的开发环境已安装：

- **Go**: 1.19 或更高版本
- **Docker**: 用于运行数据库和 Jaeger
- **Make**: 构建工具（macOS/Linux 自带，Windows 需安装）
- **Git**: 版本控制工具

## 🚀 5 分钟快速开始

### 步骤 1: 克隆项目

```bash
git clone <your-repo-url>
cd helloworld
```

### 步骤 2: 启动依赖服务

使用 Docker Compose 启动 PostgreSQL、Redis 和 Jaeger：

```bash
cd monitoring
docker-compose up -d
cd ..
```

**验证服务状态**：
```bash
docker-compose ps
```

你应该看到以下服务正在运行：
- PostgreSQL (端口 5432)
- Redis (端口 6379)
- Jaeger (端口 16686, 4318)

### 步骤 3: 安装项目依赖

```bash
# 安装 Go 依赖
make init

# 生成所有代码（GraphQL 和 Ent）
make all
```

### 步骤 4: 配置环境变量（可选）

创建 `.env` 文件或设置环境变量：

```bash
# 开发环境可以使用默认配置
# 生产环境请设置以下环境变量：
export APP_DATA_DATABASE_SOURCE="postgres://user:password@localhost:5432/helloworld?sslmode=disable"
export APP_DATA_REDIS_ADDR="localhost:6379"
export APP_AUTH_KEY="your-jwt-secret-key"
```

### 步骤 5: 启动应用

```bash
# 启动服务
make restart

# 或者直接运行
go run cmd/server/main.go -conf configs
```

服务启动后，你会看到类似以下的输出：

```
level=INFO msg=[Server] helloworld:2025-01-12 10:00:00 server starting ...
level=INFO msg=[Server] helloworld:2025-01-12 10:00:00 http server started on [:8000]
level=INFO msg=[Server] helloworld:2025-01-12 10:00:00 grpc server started on [:8080]
```

## ✅ 验证安装

### 1. 访问 GraphQL Playground

打开浏览器访问：**http://localhost:8000/graphql**

你应该能看到 GraphQL Playground 界面。

### 2. 测试 GraphQL 查询

在 GraphQL Playground 中运行以下查询：

```graphql
query {
  users(first: 5) {
    edges {
      node {
        id
        name
        email
      }
    }
  }
}
```

### 3. 查看分布式追踪

打开 Jaeger UI：**http://localhost:16686**

在 Service 下拉菜单中，你应该能看到：
- `helloworld` - 主服务
- `helloworld-sql` - SQL 追踪
- `helloworld-cron` - Cron 任务追踪

## 🎯 常用命令

### 开发命令

```bash
# 启动服务
make restart

# 停止服务
make stop

# 重新生成代码
make all

# 只生成 GraphQL 代码
make graphql

# 只生成 Ent 代码
make ent

# 运行测试
make test
```

### 监控命令

```bash
# 启动 Jaeger
make jaeger-start

# 打开 Jaeger UI
make jaeger-open

# 查看 Jaeger 日志
make jaeger-logs

# 停止 Jaeger
make jaeger-stop
```

### 数据库命令

```bash
# 运行数据库迁移
make migrate

# 创建新的迁移文件
make migrate-create name=create_users_table
```

## 📁 项目结构速览

```
helloworld/
├── cmd/server/          # 应用入口
├── internal/            # 内部代码
│   ├── biz/            # 业务逻辑
│   ├── data/           # 数据访问
│   ├── graphql/        # GraphQL 实现
│   └── server/         # HTTP/gRPC/Cron 服务器
├── api/                # API 定义
├── configs/            # 配置文件
├── docs/               # 项目文档
└── monitoring/         # 监控配置
```

## 🔧 配置说明

### 应用配置 (configs/config.yaml)

主要配置项：

```yaml
server:
  http:
    addr: ":8000"      # HTTP 服务端口
  grpc:
    addr: ":8080"      # gRPC 服务端口

data:
  database:
    source: "postgres://..."  # 数据库连接
    debug: true              # 开发环境启用 SQL 日志
  redis:
    addr: "localhost:6379"    # Redis 地址

trace:
  endpoint: "localhost:4318"  # Jaeger OTLP 端点

auth:
  key: "test_key"             # JWT 密钥（生产环境请使用环境变量）
```

## 🐛 常见问题

### 问题 1: 端口已被占用

**错误信息**: `bind: address already in use`

**解决方案**:
```bash
# 查找占用端口的进程
lsof -i :8000
lsof -i :8080

# 杀死进程
kill -9 <PID>

# 或修改配置文件中的端口
```

### 问题 2: 数据库连接失败

**错误信息**: `connection refused` 或 `connection error`

**解决方案**:
```bash
# 检查 PostgreSQL 是否运行
docker ps | grep postgres

# 查看数据库日志
docker logs <postgres-container-id>

# 重启数据库
docker restart <postgres-container-id>
```

### 问题 3: 代码生成失败

**错误信息**: `command not found: gqlgen` 或 `ent`

**解决方案**:
```bash
# 安装必需的工具
go install github.com/99designs/gqlgen@latest
go install entgo.io/ent/cmd/ent@latest

# 确保 $GOPATH/bin 在 $PATH 中
export PATH=$PATH:$(go env GOPATH)/bin

# 重新生成代码
make all
```

### 问题 4: Jaeger 没有追踪数据

**检查清单**:
1. ✅ Jaeger 是否正在运行：`make jaeger-status`
2. ✅ 配置文件中 `trace.endpoint` 是否正确
3. ✅ 数据库配置中 `debug` 是否为 `true`（用于 SQL 追踪）
4. ✅ 是否执行了会产生追踪的操作（API 调用、Cron 任务等）

**解决方案**:
```bash
# 重启 Jaeger
make jaeger-restart

# 重启应用
make restart

# 等待 10 秒让 Cron 任务执行
# 然后刷新 Jaeger UI
```

## 📚 下一步学习

现在你已经成功启动了项目，接下来可以：

### GraphQL 开发
- 📖 [GraphQL 快速入门](../graphql/quick-start.md) - 学习 GraphQL 基础
- 📖 [GraphQL 开发指南](../graphql/development-guide.md) - 完整教程
- 📖 [GraphQL 示例工作流](../graphql/example-workflow.md) - 实战示例

### 分布式追踪
- 📖 [Jaeger 快速入门](../tracing/quick-start.md) - 学习如何使用 Jaeger
- 📖 [追踪集成总结](../tracing/integration-summary.md) - 了解追踪架构

### 权限与安全
- 📖 [Casbin RBAC 指南](../security/casbin-rbac-guide.md) - 权限控制
- 📖 [安全优化指南](../security/optimization.md) - 安全最佳实践

### 部署与运维
- 📖 [Docker Compose 迁移指南](../deployment/docker-compose-migration.md) - 容器化部署
- 📖 [项目概述](../01-OVERVIEW.md) - 了解完整架构

## 🎉 开始开发

现在你已经准备好开始开发了！建议从以下任务开始：

1. **探索 GraphQL API**: 在 Playground 中尝试不同的查询
2. **查看追踪数据**: 在 Jaeger UI 中观察请求链路
3. **阅读代码**: 查看 `internal/` 目录下的代码实现
4. **修改功能**: 尝试添加一个新的查询或变更

祝你开发愉快！ 🚀

---

**需要帮助？**
- 📖 查看 [完整文档索引](../00-INDEX.md)
- 💬 提交 Issue 或 Pull Request
- 📧 联系项目维护团队
