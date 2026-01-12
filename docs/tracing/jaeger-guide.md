# Jaeger Tracing Integration Guide

本指南介绍如何在项目中使用 Jaeger 进行分布式追踪，特别是如何为不同组件（SQL、Cron、HTTP、gRPC）使用独立的服务名称以便在 Jaeger UI 中清晰区分。

## 概述

项目已集成 OpenTelemetry 和 Jaeger，支持以下组件的追踪：

- **helloworld-sql**: SQL 查询执行追踪
- **helloworld-cron**: 定时任务执行追踪
- **helloworld-http**: HTTP API 请求追踪
- **helloworld-grpc**: gRPC 服务调用追踪
- **helloworld-graphql**: GraphQL 查询追踪

每个组件使用独立的 tracer 名称，在 Jaeger UI 中会显示为不同的服务，便于监控和调试。

## 快速开始

### 1. 启动 Jaeger

使用 Docker 启动 Jaeger all-in-one：

```bash
docker run -d --name jaeger \
  -e COLLECTOR_OTLP_ENABLED=true \
  -p 16686:16686 \
  -p 4318:4318 \
  jaegertracing/all-in-one:latest
```

端口说明：
- `16686`: Jaeger UI
- `4318`: OTLP HTTP 接收端口

### 2. 访问 Jaeger UI

打开浏览器访问：http://localhost:16686

### 3. 配置应用

在 `configs/config.yaml` 中配置 Jaeger endpoint：

```yaml
data:
  database:
    driver: postgres
    source: postgresql://user:password@localhost:5432/dbname?sslmode=disable
    debug: true  # 启用 SQL 追踪

server:
  http:
    addr: 0.0.0.0:8000
  grpc:
    addr: 0.0.0.0:9000
  
tracing:
  endpoint: localhost:4318  # Jaeger OTLP endpoint
  service_name: helloworld
  service_version: v1.0.0
```

## 组件追踪详解

### SQL 查询追踪

**Service Name**: `helloworld-sql`

SQL logger 会自动为每个查询创建 span，包含以下信息：

- **Span Name**: `sql.log`
- **Attributes**:
  - `component`: sql-logger
  - `db.system`: postgres
  - `log.file`: 日志文件路径
  - `sql.preview`: SQL 语句预览（前 200 字符）
  - `sql.length`: SQL 语句长度
  - `bytes.written`: 写入字节数

**示例代码**：

```go
// SQL 追踪自动启用，当 database.debug = true 时
client := data.EntClient()
users, err := client.User.Query().All(ctx)
// 会自动生成追踪信息
```

**在 Jaeger 中查看**：
1. 选择 Service: `helloworld-sql`
2. 查看 Operation: `sql.log`
3. 点击 trace 查看详细的 SQL 执行信息

### Cron 任务追踪

**Service Name**: `helloworld-cron`

Cron 服务为每个定时任务创建 span：

- **Span Name**: `cron.job.execute`
- **Attributes**:
  - `component`: cron-scheduler
  - `job.name`: 任务名称
  - `job.spec`: Cron 表达式
- **Events**:
  - `job.started`: 任务开始
  - `job.completed`: 任务完成

**示例代码**：

```go
// 方式 1: 使用 tracedJob 包装简单函数
cronServer := NewCronServer(logger)

// 方式 2: 使用 AddTracedJob 添加带上下文的任务
_, err := cronServer.AddTracedJob(
    "*/5 * * * * *",  // 每 5 秒执行
    "data-sync",       // 任务名称
    func(ctx context.Context) error {
        // ctx 包含追踪信息，可以传递给其他服务
        return syncData(ctx)
    },
)
```

**在 Jaeger 中查看**：
1. 选择 Service: `helloworld-cron`
2. 查看 Operation: `cron.job.execute`
3. 可以看到任务执行频率、耗时和错误

### HTTP 服务追踪

**Service Name**: `helloworld` (主服务)

HTTP 请求自动追踪：

```go
// HTTP 追踪已在 internal/server/http.go 中配置
// 使用 tracing.Server() 中间件
```

### gRPC 服务追踪

**Service Name**: `helloworld` (主服务)

gRPC 调用自动追踪：

```go
// gRPC 追踪已在 internal/server/grpc.go 中配置
// 使用 tracing.Server() 中间件
```

### GraphQL 查询追踪

**Service Name**: `helloworld` (主服务)

GraphQL 操作自动追踪：

```go
// GraphQL 追踪已在 internal/graphql/handler/tracing.go 中配置
// 使用自定义 Tracer 拦截器
```

## 高级用法

### 手动创建 Span

在业务代码中手动创建追踪：

```go
import (
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/attribute"
    "go.opentelemetry.io/otel/trace"
)

func ProcessOrder(ctx context.Context, orderID string) error {
    tracer := otel.Tracer("helloworld-business")
    ctx, span := tracer.Start(ctx, "process.order",
        trace.WithAttributes(
            attribute.String("order.id", orderID),
        ),
    )
    defer span.End()
    
    // 添加事件
    span.AddEvent("order.validated")
    
    // 记录错误
    if err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, err.Error())
        return err
    }
    
    span.SetStatus(codes.Ok, "order processed")
    return nil
}
```

### 跨服务追踪

在调用其他服务时传递追踪上下文：

```go
import (
    "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// HTTP 客户端
client := &http.Client{
    Transport: otelhttp.NewTransport(http.DefaultTransport),
}

req, _ := http.NewRequestWithContext(ctx, "GET", "http://api.example.com", nil)
resp, err := client.Do(req)
```

### 自定义属性

为 span 添加自定义属性：

```go
span.SetAttributes(
    attribute.String("user.id", userID),
    attribute.String("tenant.id", tenantID),
    attribute.Int("items.count", len(items)),
    attribute.Bool("is.premium", isPremium),
)
```

## Jaeger UI 使用技巧

### 按服务查看

1. 在 Service 下拉菜单选择：
   - `helloworld`: 主服务（HTTP/gRPC/GraphQL）
   - `helloworld-sql`: SQL 查询
   - `helloworld-cron`: 定时任务

### 按操作查看

每个服务有不同的操作：
- SQL: `sql.log`
- Cron: `cron.job.execute`, `cron.server.start`, `cron.server.stop`
- HTTP: `/api/v1/users`, `/graphql` 等
- gRPC: `helloworld.v1.UserService/GetUser` 等

### 过滤追踪

使用 Tags 过滤：
```
component=sql-logger
job.name=data-sync
http.status_code=500
```

### 分析性能

1. 查看 Duration：找出慢查询和慢任务
2. 查看 Errors：筛选错误追踪
3. 使用 Compare 功能：对比不同时间段的性能

## 最佳实践

### 1. 敏感数据过滤

SQL logger 自动截取前 200 字符，避免记录完整的大型查询结果。在自定义追踪中也要注意：

```go
// ❌ 不要记录敏感数据
span.SetAttributes(
    attribute.String("password", password),  // 危险！
)

// ✅ 只记录必要的标识符
span.SetAttributes(
    attribute.String("user.id", userID),
)
```

### 2. 合理的采样率

生产环境建议配置采样率：

```go
// 在 tracer.go 中修改
tracesdk.WithSampler(tracesdk.TraceIDRatioBased(0.1))  // 10% 采样
```

### 3. Span 命名规范

- 使用小写和点分隔：`database.query`, `cache.get`
- 包含操作类型：`user.create`, `order.update`
- 保持简洁：避免包含参数值

### 4. 错误处理

始终记录错误到 span：

```go
if err != nil {
    span.RecordError(err)
    span.SetStatus(codes.Error, err.Error())
    return err
}
```

### 5. Context 传递

确保在函数调用链中传递 context：

```go
func ProcessRequest(ctx context.Context) error {
    // 传递 ctx 到下游函数
    return validateUser(ctx)
}

func validateUser(ctx context.Context) error {
    // ctx 包含追踪信息
    _, span := tracer.Start(ctx, "validate.user")
    defer span.End()
    // ...
}
```

## 常见问题

### Q: 为什么看不到追踪数据？

A: 检查以下项：
1. Jaeger 是否正常运行：`docker ps | grep jaeger`
2. 配置的 endpoint 是否正确
3. 应用是否启用了 debug 模式（SQL 追踪需要）
4. 防火墙是否阻止了端口 4318

### Q: 如何区分不同环境的追踪？

A: 在 `tracer.go` 中修改 environment 属性：

```go
attribute.String("environment", os.Getenv("ENV")),  // development/staging/production
```

### Q: SQL 追踪影响性能吗？

A: 有轻微影响，建议：
- 开发环境：全部启用
- 测试环境：启用但使用采样
- 生产环境：谨慎启用或使用低采样率

### Q: 如何持久化 Jaeger 数据？

A: 配置 Jaeger 使用数据库后端：

```bash
docker run -d --name jaeger \
  -e SPAN_STORAGE_TYPE=elasticsearch \
  -e ES_SERVER_URLS=http://elasticsearch:9200 \
  -p 16686:16686 \
  -p 4318:4318 \
  jaegertracing/all-in-one:latest
```

## 监控指标

通过 Jaeger 可以监控：

1. **吞吐量**: 每秒请求数（RPS）
2. **延迟**: P50, P95, P99 响应时间
3. **错误率**: 失败请求百分比
4. **依赖关系**: 服务间调用图

## 生产环境部署

### 使用 Jaeger Agent

```yaml
# docker-compose.yml
version: '3'
services:
  jaeger-agent:
    image: jaegertracing/jaeger-agent:latest
    ports:
      - "6831:6831/udp"
      - "4318:4318"
    environment:
      - REPORTER_GRPC_HOST_PORT=jaeger-collector:14250
    depends_on:
      - jaeger-collector
      
  jaeger-collector:
    image: jaegertracing/jaeger-collector:latest
    ports:
      - "14250:14250"
    environment:
      - SPAN_STORAGE_TYPE=elasticsearch
      
  jaeger-query:
    image: jaegertracing/jaeger-query:latest
    ports:
      - "16686:16686"
```

### 性能优化

1. **使用批量导出**：已在 `tracer.go` 中配置 `WithBatcher()`
2. **异步发送**：追踪数据异步发送，不阻塞主流程
3. **采样策略**：生产环境使用适当的采样率
4. **数据保留**：配置 Jaeger 数据保留策略

## 参考资源

- [OpenTelemetry Go SDK](https://github.com/open-telemetry/opentelemetry-go)
- [Jaeger Documentation](https://www.jaegertracing.io/docs/)
- [Kratos Tracing Middleware](https://go-kratos.dev/docs/component/middleware/tracing)

## 总结

通过为不同组件使用独立的 tracer 名称（`helloworld-sql`, `helloworld-cron` 等），我们可以在 Jaeger UI 中清晰地区分和监控各个子系统的性能表现。这种架构使得：

- ✅ 故障定位更快速
- ✅ 性能瓶颈更清晰
- ✅ 服务依赖更明确
- ✅ 监控粒度更细致

建议在开发阶段充分利用追踪功能，帮助理解系统行为并优化性能。