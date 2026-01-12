# HelloWorld 项目文档中心

欢迎使用 HelloWorld 项目文档中心。本文档帮助你快速找到需要的技术文档。

## 📚 文档导航

### 快速开始
- [项目概述](./01-OVERVIEW.md) - 项目简介和架构概览
- [快速启动指南](./getting-started/quick-start.md) - 5分钟快速上手

### 核心技术
#### GraphQL 开发
- [GraphQL 开发指南](./graphql/development-guide.md) - 完整的 GraphQL 开发教程
- [GraphQL 快速入门](./graphql/quick-start.md) - 5分钟快速开始
- [GraphQL 示例工作流](./graphql/example-workflow.md) - 实战示例演示
- [GraphQL 与 Jaeger 集成](./graphql/jaeger-integration.md) - 分布式追踪集成
- [GraphQL 追踪标签](./graphql/tracing-tags.md) - 追踪标签说明

#### 分布式追踪 (Tracing)
- [Jaeger 追踪快速入门](./tracing/quick-start.md) - 5分钟启用追踪
- [Jaeger 追踪实施指南](./tracing/implementation.md) - 完整实施文档
- [追踪集成总结](./tracing/integration-summary.md) - 集成概览
- [Jaeger 追踪完整指南](./tracing/jaeger-guide.md) - 详细使用指南
- [追踪验证清单](./tracing/verification-checklist.md) - 验证检查项
- [追踪问题分析](./tracing/issue-analysis.md) - 问题排查

#### 安全与权限
- [Casbin RBAC 指南](./security/casbin-rbac-guide.md) - 权限控制指南
- [安全优化指南](./security/optimization.md) - 安全最佳实践

#### 部署运维
- [Docker Compose 迁移指南](./deployment/docker-compose-migration.md) - 容器化部署
- [部署最佳实践](./deployment/best-practices.md) - 生产环境部署

## 🗂️ 按角色查看

### 新手开发者
推荐阅读顺序：
1. [项目概述](./01-OVERVIEW.md)
2. [快速启动指南](./getting-started/quick-start.md)
3. [GraphQL 快速入门](./graphql/quick-start.md)
4. [GraphQL 开发指南](./graphql/development-guide.md)

### 有经验开发者
推荐阅读顺序：
1. [项目概述](./01-OVERVIEW.md)
2. [GraphQL 示例工作流](./graphql/example-workflow.md)
3. [分布式追踪指南](./tracing/quick-start.md)
4. [安全与权限](./security/casbin-rbac-guide.md)

### 运维工程师
推荐阅读顺序：
1. [部署最佳实践](./deployment/best-practices.md)
2. [Docker Compose 迁移指南](./deployment/docker-compose-migration.md)
3. [Jaeger 追踪完整指南](./tracing/jaeger-guide.md)
4. [安全优化指南](./security/optimization.md)

### 架构师
推荐阅读顺序：
1. [项目概述](./01-OVERVIEW.md)
2. [GraphQL 开发指南](./graphql/development-guide.md) - 架构部分
3. [追踪集成总结](./tracing/integration-summary.md)
4. [安全优化指南](./security/optimization.md)

## 🔍 按主题查找

### 开发相关
- GraphQL 开发：[GraphQL 文档目录](./graphql/)
- 追踪集成：[Tracing 文档目录](./tracing/)
- 权限控制：[Security 文档目录](./security/)

### 部署相关
- 容器化：[Deployment 文档目录](./deployment/)
- 监控追踪：[Tracing 文档目录](./tracing/)

### 最佳实践
- 开发规范：[GraphQL 开发指南](./graphql/development-guide.md)
- 安全实践：[安全优化指南](./security/optimization.md)
- 部署实践：[部署最佳实践](./deployment/best-practices.md)

## 📖 文档规范

### 命名规范
- **索引文档**：使用数字前缀（如 `00-INDEX.md`）
- **指南文档**：使用小写字母和连字符（如 `development-guide.md`）
- **快速入门**：使用 `quick-start.md` 或 `quick-start-*.md`
- **示例文档**：使用 `example-*.md` 或 `*-example.md`

### 文档类型
- **INDEX**: 索引或导航文档
- **GUIDE**: 完整的指南文档
- **QUICK**: 快速入门或快速参考
- **EXAMPLE**: 示例和演示
- **README**: 目录说明文档

## 🔗 外部资源

### 官方文档
- [Kratos 框架](https://go-kratos.dev/)
- [gqlgen 文档](https://gqlgen.com/)
- [Ent ORM](https://entgo.io/)
- [GraphQL 规范](https://graphql.org/)
- [Jaeger 追踪](https://www.jaegertracing.io/)
- [OpenTelemetry](https://opentelemetry.io/)

### 相关工具
- [Docker](https://docs.docker.com/)
- [PostgreSQL](https://www.postgresql.org/docs/)
- [Redis](https://redis.io/documentation)
- [Casbin](https://casbin.org/docs/overview)

## 📝 贡献指南

### 如何更新文档
1. 确定文档类型和位置
2. 使用统一的命名规范
3. 更新相关索引文档
4. 检查内部链接引用
5. 提交 PR 并说明变更内容

### 文档模板
参考现有文档的结构和格式，确保：
- 清晰的标题层次
- 代码示例完整可运行
- 必要的注意事项和警告
- 相关文档的交叉引用

---

**最后更新**: 2025-01-12
**文档版本**: 2.0.0
**维护团队**: HelloWorld 开发团队

> 💡 提示：建议收藏本页面作为文档入口，方便快速查找所需内容。
