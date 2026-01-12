# HelloWorld 项目概述

## 🎯 项目简介

HelloWorld 是一个基于 Go 语言和 Kratos 框架构建的微服务项目，提供了完整的用户认证、权限管理、GraphQL API 和分布式追踪等功能。

## 🏗️ 技术架构

### 核心框架
- **语言**: Go 1.19+
- **框架**: [Kratos](https://go-kratos.dev/) - Go 微服务框架
- **API**: GraphQL (gqlgen) + REST/gRPC
- **ORM**: [Ent](https://entgo.io/) - Facebook 开源的 Go ORM

### 数据存储
- **主数据库**: PostgreSQL
- **缓存**: Redis
- **权限引擎**: Casbin (RBAC)

### 可观测性
- **分布式追踪**: Jaeger + OpenTelemetry
- **日志**: 结构化日志
- **监控**: Prometheus + Grafana (可选)

## 📦 项目结构

```
helloworld/
├── cmd/                    # 命令行入口
│   └── server/
│       └── main.go        # 服务启动入口
├── internal/              # 内部代码
│   ├── biz/              # 业务逻辑层
│   ├── data/             # 数据访问层
│   │   └── ent/          # Ent ORM 模型
│   ├── graphql/          # GraphQL 实现
│   ├── server/           # 服务器组件 (HTTP, gRPC, Cron)
│   └── service/          # 服务接口实现
├── api/                   # API 定义 (protobuf)
├── configs/              # 配置文件
├── docs/                 # 项目文档
├── monitoring/           # 监控配置 (Jaeger, Prometheus)
├── pkg/                  # 公共包
├── scripts/              # 脚本工具
└── third_party/          # 第三方资源
```

## 🚀 核心功能

### 1. 用户认证与授权
- JWT Token 认证
- 用户注册、登录、密码管理
- 基于角色的访问控制 (RBAC)
- Casbin 策略引擎集成

### 2. GraphQL API
- 类型安全的 GraphQL API
- 自动代码生成 (Schema → Resolver)
- 权限指令支持 (@auth)
- 分页和关联查询
- GraphQL Playground 调试界面

### 3. 数据管理
- Ent ORM 自动迁移
- 类型安全的查询构建器
- 关联关系管理
- 事务支持

### 4. 分布式追踪
- SQL 查询自动追踪
- Cron 任务执行追踪
- HTTP/gRPC 请求追踪
- Jaeger UI 可视化
- OpenTelemetry 标准集成

### 5. 定时任务
- Cron 表达式支持
- 任务追踪和监控
- 失败重试机制
- 优雅关闭

## 🎨 开发特性

### 代码生成
```bash
# 生成所有代码
make all

# 单独生成
go generate ./...              # GraphQL
cd internal/data/ent && go generate ./...  # Ent
```

### 开发工具
- **Makefile**: 统一的构建命令
- **配置管理**: 支持环境变量覆盖
- **热重载**: 开发环境自动重启
- **SQL 日志**: 开发环境 SQL 调试

### 测试与调试
- GraphQL Playground: http://localhost:8000/graphql
- Jaeger UI: http://localhost:16686
- 结构化日志输出
- 错误追踪和诊断

## 📊 服务端口

| 服务 | 端口 | 说明 |
|------|------|------|
| HTTP API | 8000 | REST API 和 GraphQL Playground |
| gRPC API | 8080 | gRPC 服务 |
| PostgreSQL | 5432 | 数据库 |
| Redis | 6379 | 缓存 |
| Jaeger UI | 16686 | 追踪界面 |
| Jaeger Collector | 4318 | OTLP HTTP 端口 |
| Prometheus | 9090 | 监控指标 (可选) |
| Grafana | 3000 | 监控面板 (可选) |

## 🔐 安全特性

### 认证与授权
- JWT Token 认证
- Token 刷新机制
- RBAC 权限模型
- GraphQL 指令权限验证

### 数据安全
- 密码哈希存储 (bcrypt)
- 敏感信息环境变量管理
- SQL 注入防护 (参数化查询)
- 输入验证和过滤

### 追踪中的安全
- SQL 参数脱敏
- 敏感字段过滤
- 可配置的数据脱敏规则

## 🌐 部署架构

### 开发环境
```
┌─────────────┐
│  开发者机器  │
│             │
│  ┌────────┐ │
│  │ App    │ │  ◄── Go 应用
│  └────────┘ │
│       ↓     │
│  ┌────────┐ │
│  │ Jaeger │ │  ◄── 分布式追踪
│  └────────┘ │
└─────────────┘
```

### 生产环境
```
              ┌─────────────┐
              │   负载均衡   │
              └──────┬──────┘
                     │
        ┌────────────┴────────────┐
        │                         │
   ┌────▼────┐              ┌────▼────┐
   │ App-1   │              │ App-2   │
   └────┬────┘              └────┬────┘
        │                         │
        └────────────┬────────────┘
                     │
        ┌────────────┼────────────┐
        │            │            │
   ┌────▼───┐  ┌────▼───┐  ┌────▼───┐
   │  PG    │  │ Redis  │  │ Jaeger │
   └────────┘  └────────┘  └────────┘
```

## 📚 学习路径

### 初级开发者
1. 阅读 [快速启动指南](./getting-started/quick-start.md)
2. 了解项目结构
3. 运行第一个 GraphQL 查询
4. 查看 Jaeger 追踪

### 中级开发者
1. 阅读 [GraphQL 开发指南](./graphql/development-guide.md)
2. 学习 Ent ORM 使用
3. 理解权限控制机制
4. 添加新功能

### 高级开发者
1. 深入理解架构设计
2. 性能优化和调优
3. 生产环境部署
4. 监控和故障排查

## 🔧 常用命令

### 启动服务
```bash
# 开发环境
make restart

# 生产环境
./bin/server -conf /path/to/configs
```

### 代码生成
```bash
make all          # 生成所有代码
make graphql      # 只生成 GraphQL
make ent          # 只生成 Ent
```

### 数据库
```bash
make migrate      # 运行迁移
make migrate-create name=create_table  # 创建迁移
```

### 监控
```bash
make jaeger-start     # 启动 Jaeger
make jaeger-open      # 打开 Jaeger UI
make jaeger-stop      # 停止 Jaeger
```

## 🎯 下一步

- 开始开发：[快速启动指南](./getting-started/quick-start.md)
- GraphQL 开发：[GraphQL 快速入门](./graphql/quick-start.md)
- 分布式追踪：[Jaeger 快速入门](./tracing/quick-start.md)
- 部署上线：[部署最佳实践](./deployment/best-practices.md)

## 📞 获取帮助

- 📖 查看完整文档：[文档中心](./00-INDEX.md)
- 💬 提交 Issue：GitHub Issues
- 📧 联系团队：项目维护团队

---

**项目版本**: 1.0.0
**最后更新**: 2025-01-12
**技术栈**: Go + Kratos + GraphQL + Ent + Jaeger
