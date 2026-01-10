# GraphQL 开发文档汇总

本文档汇总了项目中所有GraphQL相关的开发文档，为开发者提供完整的学习和参考资源。

## 文档列表

### 1. 核心开发指南
**文件**: `GRAPHQL_DEVELOPMENT_GUIDE.md`
**描述**: 完整的GraphQL开发指南，涵盖从基础到高级的所有内容
**适用对象**: 所有开发者，特别是新手
**内容**:
- 项目概述和架构说明
- 开发环境设置
- GraphQL Schema设计
- Resolver实现
- 添加新类型、查询、变更
- 权限控制
- 测试和调试
- 代码生成
- 常见问题和最佳实践

### 2. 示例工作流
**文件**: `GRAPHQL_EXAMPLE_WORKFLOW.md`
**描述**: 通过完整示例展示如何添加新功能
**适用对象**: 需要实践指导的开发者
**内容**:
- 添加产品管理功能的完整步骤
- 从Ent模型到GraphQL API的完整流程
- 代码示例和测试查询
- 权限配置示例

### 3. 快速启动指南
**文件**: `GRAPHQL_QUICK_START.md`
**描述**: 5分钟快速入门指南
**适用对象**: 新手开发者，需要快速上手
**内容**:
- 环境准备和服务启动
- 第一个"Hello World"功能开发
- 常用命令和调试技巧
- 常见问题解答

### 4. API文档
**文件**: `../../api/API_DOCUMENTATION.md`
**描述**: REST API和gRPC API文档
**适用对象**: 需要了解整体API架构的开发者
**内容**:
- 认证服务（User）
- 权限服务（Permission）
- 公司服务（Company）
- 所有API端点和消息定义

## 学习路径

### 新手开发者
1. **第一步**: 阅读 `GRAPHQL_QUICK_START.md` - 5分钟快速开始
2. **第二步**: 实践"Hello World"示例
3. **第三步**: 阅读 `GRAPHQL_DEVELOPMENT_GUIDE.md` 的前几章
4. **第四步**: 按照 `GRAPHQL_EXAMPLE_WORKFLOW.md` 实践完整功能

### 有经验开发者
1. **第一步**: 浏览 `GRAPHQL_DEVELOPMENT_GUIDE.md` 了解项目架构
2. **第二步**: 查看 `GRAPHQL_EXAMPLE_WORKFLOW.md` 了解开发流程
3. **第三步**: 参考现有代码实现
4. **第四步**: 查看 `../../api/API_DOCUMENTATION.md` 了解API设计

### 架构师/技术负责人
1. **第一步**: 阅读 `GRAPHQL_DEVELOPMENT_GUIDE.md` 中的架构说明
2. **第二步**: 查看现有GraphQL实现
3. **第三步**: 了解权限控制和安全设计
4. **第四步**: 评估性能和扩展性考虑

## 技术栈概览

### 核心框架
- **Go**: 主要编程语言
- **Kratos**: 微服务框架
- **gqlgen**: GraphQL实现框架
- **Ent**: ORM框架

### 数据库和存储
- 支持多种数据库（通过Ent）
- Casbin用于权限管理
- 数据库迁移支持

### 安全和权限
- JWT认证
- Casbin RBAC权限控制
- GraphQL指令权限验证
- 输入验证和过滤

### 开发工具
- Makefile构建系统
- 代码生成工具（gqlgen, ent）
- GraphQL Playground
- SQL日志记录

## 开发工作流

### 1. 添加新功能的标准流程
```
定义Ent模型 → 生成Ent代码 → 扩展GraphQL Schema → 
生成Resolver代码 → 实现业务逻辑 → 添加权限控制 → 
测试验证 → 文档更新
```

### 2. 代码生成流程
```bash
# 完整流程
make init      # 安装依赖
make all       # 生成所有代码
make restart   # 启动服务

# 开发中的常用命令
go generate ./...              # 生成GraphQL代码
cd internal/data/ent && go generate ./...  # 生成Ent代码
```

### 3. 测试流程
1. 启动服务：`make restart`
2. 访问GraphQL Playground：http://localhost:8000/graphql
3. 执行测试查询
4. 查看日志和错误信息

## 最佳实践总结

### Schema设计
- 使用描述性名称
- 遵循GraphQL命名规范
- 添加文档注释
- 使用接口实现多态

### Resolver实现
- 保持解析器简洁
- 业务逻辑放在biz层
- 正确处理错误
- 使用数据加载器优化性能

### 安全性
- 所有变更操作使用 `@auth` 指令
- 验证输入数据
- 防止GraphQL查询攻击
- 使用HTTPS传输敏感数据

### 性能优化
- 使用分页避免大量数据
- 实现查询复杂度限制
- 缓存频繁访问的数据
- 监控查询性能

## 常见任务参考

### 添加新数据库表
参考：`GRAPHQL_EXAMPLE_WORKFLOW.md` 中的产品管理示例

### 添加新查询
1. 在 `schema.graphqls` 中定义查询
2. 运行 `go generate ./...`
3. 在 `schema.resolvers.go` 中实现解析器
4. 添加权限控制（如果需要）

### 添加新字段
1. 在 `schema.graphqls` 中扩展类型
2. 运行 `go generate ./...`
3. 实现字段解析器

### 配置权限
1. 在Casbin策略中添加规则
2. 在Schema中使用 `@auth` 指令
3. 测试权限验证

## 故障排除

### 代码生成问题
- 检查工具是否安装：`gqlgen`, `ent`
- 检查Schema语法
- 查看错误日志

### 服务启动问题
- 检查端口占用
- 检查数据库连接
- 查看服务日志

### 权限问题
- 检查JWT token
- 验证用户角色
- 检查Casbin策略

### 查询问题
- 检查数据库数据
- 验证查询语法
- 查看GraphQL错误信息

## 资源链接

### 官方文档
- [gqlgen文档](https://gqlgen.com/)
- [Ent文档](https://entgo.io/)
- [GraphQL规范](https://graphql.org/)
- [Kratos框架](https://go-kratos.dev/)

### 项目文档
- `GRAPHQL_DEVELOPMENT_GUIDE.md` - 完整开发指南
- `GRAPHQL_EXAMPLE_WORKFLOW.md` - 示例工作流
- `GRAPHQL_QUICK_START.md` - 快速入门
- `../../api/API_DOCUMENTATION.md` - API文档

### 工具和命令
- `Makefile` - 构建命令
- `.clinerules/` - 项目特定规则
- 现有代码参考 - `internal/graphql/`

## 更新和维护

### 文档更新
当以下情况发生时，需要更新文档：
1. 技术栈变更
2. 架构调整
3. 新增重要功能
4. 发现常见问题的新解决方案

### 代码维护
1. 定期更新依赖
2. 运行测试确保兼容性
3. 检查安全漏洞
4. 优化性能问题

---

**最后更新**: 2025年12月17日  
**维护团队**: 项目开发团队  
**文档版本**: 1.0.0

> 提示：本文档会持续更新，请定期查看最新版本。如有问题或建议，请联系开发团队。
