# Jaeger Tracing 集成总结

本文档总结了项目中 SQL 和 Cron 执行记录与 Jaeger 的集成方案。

## 🎯 集成目标

将 SQL 查询和 Cron 定时任务的执行记录整合到 Jaeger 分布式追踪系统，使用不同的 service 名称清晰区分各个组件。

## ✅ 已完成的工作

### 1. SQL Logger 追踪集成

**文件**: `internal/data/sqllogger/logger.go`

**改进内容**:
- ✅ 集成 OpenTelemetry tracing
- ✅ 使用独立的 tracer 名称：`helloworld-sql`
- ✅ 为每次 SQL 日志写入创建 span
- ✅ 记录详细的追踪属性：
  - `component`: sql-logger
  - `db.system`: postgres
  - `log.file`: 日志文件路径
  - `sql.preview`: SQL 语句预览（前 200 字符）
  - `sql.length`: SQL 语句长度
  - `bytes.written`: 写入字节数
- ✅ 支持上下文传递（`WriteWithContext` 方法）
- ✅ 错误处理和状态记录

**效果**:
- 在 Jaeger UI 中显示为独立的 `helloworld-sql` 服务
- 可追踪所有 SQL 查询的执行时间和内容
- 自动关联到父 span（如 HTTP 请求或 Cron 任务）

### 2. Cron Server 追踪集成

**文件**: `internal/server/cron.go`

**改进内容**:
- ✅ 集成 OpenTelemetry tracing
- ✅ 使用独立的 tracer 名称：`helloworld-cron`
- ✅ 为每个 Cron 任务执行创建 span
- ✅ 记录详细的追踪属性：
  - `component`: cron-scheduler
  - `job.name`: 任务名称
  - `job.spec`: Cron 表达式
- ✅ 添加任务生命周期事件：
  - `job.started`: 任务开始
  - `job.completed`: 任务完成
- ✅ 新增 `AddTracedJob` 方法，支持带上下文的任务
- ✅ Panic 捕获和错误追踪
- ✅ 服务启动和停止追踪

**效果**:
- 在 Jaeger UI 中显示为独立的 `helloworld-cron` 服务
- 可追踪所有定时任务的执行历史、频率和耗时
- 支持任务失败追踪和错误诊断

### 3. Tracer Provider 增强

**文件**: `internal/server/tracer.go`

**新增内容**:
- ✅ `SetTracerProviderWithMultiService`: 支持多服务名称配置
- ✅ `TracerConfig`: 追踪配置结构体
- ✅ `InitializeTracers`: 初始化所有组件的追踪器
- ✅ `GetComponentTracer`: 获取特定组件的追踪器
- ✅ `ShutdownTracer`: 优雅关闭追踪器

### 4. 文档和示例

**已创建的文档**:
- ✅ `docs/JAEGER_TRACING_GUIDE.md` - 完整的追踪集成指南（426 行）
- ✅ `docs/QUICK_START_TRACING.md` - 5 分钟快速开始指南（424 行）
- ✅ `docs/examples/tracing_example.go` - 详细的代码示例（440 行）
- ✅ `monitoring/README.md` - 监控设置指南（289 行）
- ✅ `docs/TRACING_INTEGRATION_SUMMARY.md` - 本文档

### 5. 部署和工具

**Docker Compose 配置**:
- ✅ `monitoring/docker-compose.yml` - Jaeger 容器编排
  - All-in-one 模式（开发）
  - Elasticsearch 后端配置（生产，已注释）
  - 完整的端口映射和健康检查

**采样策略配置**:
- ✅ `monitoring/jaeger/sampling_strategies.json`
  - 为不同服务配置独立的采样策略
  - 开发环境默认 100% 采样

**启动脚本**:
- ✅ `monitoring/start-jaeger.sh` - 功能完整的管理脚本（317 行）
  - 支持命令：start, stop, restart, status, logs, open, health, clean
  - 自动检查 Docker 和端口可用性
  - 彩色输出和友好提示

**Makefile 集成**:
- ✅ 新增 6 个 Jaeger 相关的 make 目标
  - `make jaeger-start` - 启动 Jaeger
  - `make jaeger-stop` - 停止 Jaeger
  - `make jaeger-status` - 查看状态
  - `make jaeger-logs` - 查看日志
  - `make jaeger-open` - 打开 UI
  - `make jaeger-restart` - 重启 Jaeger

## 🏗️ 架构设计

### Service 命名规范

```
helloworld (主服务)
├── helloworld-sql (SQL 查询追踪)
├── helloworld-cron (定时任务追踪)
├── helloworld-business (业务逻辑追踪)
├── helloworld-http (HTTP 请求)
├── helloworld-grpc (gRPC 调用)
└── helloworld-graphql (GraphQL 查询)
```

### 追踪层次结构

```
HTTP Request (helloworld)
  └─> Business Logic (helloworld-business)
      ├─> SQL Query (helloworld-sql)
      ├─> Cache Operation (helloworld-business)
      └─> External API Call (helloworld-business)

Cron Job (helloworld-cron)
  └─> Job Execution (helloworld-cron)
      └─> SQL Query (helloworld-sql)
          └─> Batch Processing (helloworld-business)
```

### 数据流

```
Application
    ↓
OpenTelemetry SDK
    ↓
OTLP Exporter (HTTP/gRPC)
    ↓
Jaeger Collector (port 4318/4317)
    ↓
Storage (Memory/Elasticsearch)
    ↓
Jaeger Query UI (port 16686)
```

## 📊 在 Jaeger UI 中的表现

### 服务列表

在 Jaeger UI 的 Service 下拉菜单中，会看到以下独立的服务：

1. **helloworld** - 主服务
   - Operations: HTTP 路径、gRPC 方法、GraphQL 操作

2. **helloworld-sql** - SQL 追踪
   - Operations: `sql.log`
   - 显示所有数据库查询

3. **helloworld-cron** - Cron 追踪
   - Operations: `cron.job.execute`, `cron.server.start`, `cron.server.stop`
   - 显示所有定时任务执行

### 追踪详情

每个 span 包含：
- **Span Name**: 操作名称
- **Service**: 服务名称
- **Duration**: 执行时间
- **Tags**: 属性标签
- **Logs**: 事件日志
- **Process**: 进程信息

### 依赖关系图

在 Dependencies 视图中可以看到：
```
helloworld ──┬──> helloworld-sql
             └──> helloworld-cron ──> helloworld-sql
```

## 🚀 使用方式

### 快速开始（3 步）

```bash
# 1. 启动 Jaeger
make jaeger-start
# 或
cd monitoring && ./start-jaeger.sh start

# 2. 确保配置正确（configs/config.yaml）
# trace:
#   endpoint: localhost:4318
# data:
#   database:
#     debug: true  # 必须启用以追踪 SQL

# 3. 启动应用
go run cmd/server/main.go -conf configs

# 4. 访问 Jaeger UI
make jaeger-open
# 或访问 http://localhost:16686
```

### 添加自定义追踪

```go
import (
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/attribute"
)

func YourBusinessLogic(ctx context.Context) error {
    tracer := otel.Tracer("helloworld-business")
    ctx, span := tracer.Start(ctx, "your.operation")
    defer span.End()
    
    span.SetAttributes(
        attribute.String("key", "value"),
    )
    
    // 你的代码...
    
    return nil
}
```

### 添加带追踪的 Cron 任务

```go
cronServer := server.NewCronServer(logger)

_, err := cronServer.AddTracedJob(
    "0 */1 * * * *",  // 每分钟
    "my-task",        // 任务名
    func(ctx context.Context) error {
        // 任务逻辑，ctx 包含追踪信息
        return processData(ctx)
    },
)
```

## 🔧 配置说明

### 应用配置（configs/config.yaml）

```yaml
# Jaeger 追踪配置
trace:
  endpoint: localhost:4318  # Jaeger OTLP HTTP endpoint

# 数据库配置（必须启用 debug 才能追踪 SQL）
data:
  database:
    driver: postgres
    source: postgres://user:pass@localhost:5432/db?sslmode=disable
    debug: true  # ⚠️ 启用 SQL 追踪
```

### 采样策略（monitoring/jaeger/sampling_strategies.json）

```json
{
  "service_strategies": [
    {
      "service": "helloworld-sql",
      "type": "probabilistic",
      "param": 1.0  // 1.0 = 100% 采样
    },
    {
      "service": "helloworld-cron",
      "type": "probabilistic",
      "param": 1.0
    }
  ],
  "default_strategy": {
    "type": "probabilistic",
    "param": 0.1  // 默认 10% 采样
  }
}
```

采样类型：
- `probabilistic`: 概率采样（param: 0.0-1.0）
- `ratelimiting`: 速率限制（param: 每秒追踪数）
- `const`: 常量采样（param: 0 或 1）

## 📈 监控和分析

### 关键指标

1. **SQL 性能**
   - Service: `helloworld-sql`
   - 关注点：慢查询（> 100ms）、查询频率

2. **Cron 任务健康**
   - Service: `helloworld-cron`
   - 关注点：任务失败率、执行时间趋势

3. **API 响应时间**
   - Service: `helloworld`
   - 关注点：P95/P99 延迟、错误率

### 最佳实践

**开发环境**:
- ✅ 100% 采样率
- ✅ 内存存储
- ✅ 详细的属性和日志

**生产环境**:
- ✅ 10-50% 采样率或速率限制
- ✅ Elasticsearch 持久化存储
- ✅ 配置数据保留策略（7-30 天）
- ✅ 监控 Jaeger 本身的资源使用
- ✅ 过滤敏感数据

## 🎯 核心优势

### 1. 清晰的服务区分

每个组件使用独立的 service 名称，在 Jaeger UI 中一目了然：
- 不会混淆不同组件的追踪
- 便于按组件过滤和分析
- 清晰的依赖关系图

### 2. 完整的追踪链

通过 context 传递，自动关联：
```
HTTP Request → Business Logic → SQL Query
Cron Job → Data Processing → SQL Query
```

### 3. 丰富的元数据

每个 span 包含详细信息：
- SQL: 查询内容、执行时间、文件路径
- Cron: 任务名称、Cron 表达式、执行事件
- 业务: 自定义属性和事件

### 4. 零侵入性

- SQL 追踪：自动启用（当 debug=true）
- Cron 追踪：使用包装的方法即可
- 业务追踪：可选的显式追踪

### 5. 生产就绪

- 支持采样策略
- 支持持久化存储
- 健康检查和监控
- 优雅关闭

## 📖 参考文档

### 快速开始
- [5 分钟快速开始](./QUICK_START_TRACING.md)

### 完整指南
- [Jaeger 追踪集成指南](./JAEGER_TRACING_GUIDE.md)
- [监控设置指南](../monitoring/README.md)

### 代码示例
- [追踪示例代码](./examples/tracing_example.go)

### 配置文件
- [Docker Compose 配置](../monitoring/docker-compose.yml)
- [采样策略配置](../monitoring/jaeger/sampling_strategies.json)

### 工具脚本
- [Jaeger 管理脚本](../monitoring/start-jaeger.sh)

## 🔍 故障排查

### 常见问题

1. **看不到追踪数据**
   - 检查 Jaeger 是否运行：`make jaeger-status`
   - 检查配置：`trace.endpoint` 是否正确
   - 检查 SQL 追踪：`database.debug` 是否为 true

2. **只能看到主服务**
   - SQL 需要数据库操作才产生追踪
   - Cron 需要任务执行才产生追踪
   - 等待 10 秒让示例 Cron 任务执行

3. **追踪数据丢失**
   - 内存模式：容器重启会丢失
   - 解决：使用 Elasticsearch 持久化

4. **性能影响**
   - 开发：可忽略
   - 生产：使用适当的采样率（10-50%）

### 调试命令

```bash
# 查看 Jaeger 状态
make jaeger-status

# 查看 Jaeger 日志
make jaeger-logs

# 检查健康
curl http://localhost:14269/

# 查看指标
curl http://localhost:14269/metrics

# 查看采样策略
curl http://localhost:14268/sampling?service=helloworld
```

## 🎉 总结

### 已实现的功能

- ✅ SQL 查询自动追踪（helloworld-sql）
- ✅ Cron 任务自动追踪（helloworld-cron）
- ✅ 完整的追踪链关联
- ✅ 丰富的元数据和事件
- ✅ 错误追踪和诊断
- ✅ 生产环境配置
- ✅ 完整的文档和示例
- ✅ 便捷的管理工具

### 技术特点

- 🎯 使用不同 service 名称清晰区分组件
- 🔗 通过 context 自动关联追踪链
- 📊 在 Jaeger UI 中直观展示
- 🛡️ 敏感数据过滤保护
- ⚡ 异步导出不影响性能
- 🔧 灵活的采样策略配置

### 下一步建议

1. **启用追踪**
   ```bash
   make jaeger-start
   go run cmd/server/main.go -conf configs
   ```

2. **体验功能**
   - 访问 API 查看 HTTP + SQL 追踪链
   - 等待 Cron 任务执行查看定时任务追踪
   - 在 Jaeger UI 中探索不同服务

3. **生产部署**
   - 配置 Elasticsearch 持久化
   - 调整采样策略
   - 配置数据保留策略
   - 监控 Jaeger 自身

4. **深入学习**
   - 阅读完整文档
   - 查看代码示例
   - 添加自定义追踪

---

**项目追踪集成完成！** 🚀

现在你可以在 Jaeger UI 中清晰地看到 SQL 查询和 Cron 任务的执行情况，它们以独立的服务名称呈现，便于监控和调试。