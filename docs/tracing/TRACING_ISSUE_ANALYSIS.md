# Jaeger 追踪问题分析与解决方案

## 🔍 问题描述

在 Jaeger UI 中**只能看到 `helloworld` 服务**，而看不到文档中声称的独立服务：
- ❌ `helloworld-sql` (SQL Logger)
- ❌ `helloworld-cron` (Cron Server)

## 📊 实际情况

通过 Jaeger API 查询，当前状态如下：

### 服务列表
```json
{
    "data": ["helloworld", "jaeger-all-in-one"],
    "total": 2
}
```

### helloworld 服务的操作列表
```json
{
    "data": [
        "sql.log",              // ✅ SQL Logger 的追踪已存在
        "cron.server.start",    // ✅ Cron Server 的追踪已存在
        "cron.job.execute",     // ✅ Cron Job 的追踪已存在
        "/api.auth.v1.User/Login",
        "graphql.GetUsers",
        "graphql.GetRoles",
        "graphql.GetCompanies"
    ]
}
```

**结论**：追踪数据已经正确收集，只是没有以独立服务的形式出现。

## 🎯 根本原因

### OpenTelemetry 的工作原理

在 OpenTelemetry 中：

1. **Service Name（服务名称）**：
   - 由 `TracerProvider` 的 `Resource` 中的 `service.name` 属性定义
   - 用于在 Jaeger 中标识和分组追踪数据
   - 是服务级别的标识符

2. **Tracer Name（追踪器名称 / Instrumentation Library Name）**：
   - 通过 `otel.Tracer("name")` 设置
   - 只是一个库或组件的标识符
   - **不会**创建独立的服务
   - 会在 span 的 `instrumentation_library` 字段中体现

### 当前代码分析

#### 主应用初始化（cmd/server/main.go）
```go
// 为整个应用设置全局 TracerProvider
if bc.Trace != nil && bc.Trace.Endpoint != "" {
    if err := server.SetTracerProvider(bc.Trace.Endpoint, Name, Version); err != nil {
        panic(err)
    }
}
```

#### SQL Logger（internal/data/sqllogger/logger.go）
```go
func NewWriter(logDir string) *Writer {
    return &Writer{
        logDir: logDir,
        tracer: otel.Tracer("helloworld-sql"), // ❌ 只是 tracer 名称，不是服务名
    }
}
```

#### Cron Server（internal/server/cron.go）
```go
func NewCronServer(logger log.Logger) *CronServer {
    return &CronServer{
        tracer: otel.Tracer("helloworld-cron"), // ❌ 只是 tracer 名称，不是服务名
    }
}
```

#### TracerProvider 设置（internal/server/tracer.go）
```go
func SetTracerProvider(endpoint string, serviceName string, serviceVersion string) error {
    tp := tracesdk.NewTracerProvider(
        tracesdk.WithSampler(tracesdk.AlwaysSample()),
        tracesdk.WithBatcher(exp),
        tracesdk.WithResource(resource.NewWithAttributes(
            semconv.SchemaURL,
            semconv.ServiceNameKey.String(serviceName), // 所有组件共享这个服务名
            semconv.ServiceVersionKey.String(serviceVersion),
        )),
    )
    otel.SetTracerProvider(tp) // 设置全局 TracerProvider
    return nil
}
```

**问题所在**：
- 所有组件（主应用、SQL Logger、Cron Server）都使用同一个全局 `TracerProvider`
- 这个 TracerProvider 的服务名被设置为 `"helloworld"`
- 因此，所有组件的追踪数据都会归属于 `helloworld` 服务
- `otel.Tracer("helloworld-sql")` 和 `otel.Tracer("helloworld-cron")` 只是设置了 instrumentation library 的名称

## ✅ 当前追踪已经正常工作

虽然没有独立的服务显示，但追踪功能是**完全正常**的：

### 如何在 Jaeger UI 中查看

#### 方法 1：按操作名过滤
1. 访问 Jaeger UI: http://localhost:16686
2. Service 选择：`helloworld`
3. Operation 选择：
   - `sql.log` - 查看所有 SQL 日志追踪
   - `cron.job.execute` - 查看 Cron 任务执行
   - `cron.server.start` - 查看 Cron 服务启动

#### 方法 2：使用 Tags 过滤
在 Jaeger UI 的搜索框中使用 Tags：
- `component=sql-logger` - 过滤所有 SQL 相关的追踪
- `component=cron-scheduler` - 过滤所有 Cron 相关的追踪
- `db.system=postgres` - 过滤数据库操作

#### 方法 3：查看 Instrumentation Library
在 Span 详情中可以看到 `instrumentation_library` 字段：
- `helloworld-sql` - SQL Logger 创建的 spans
- `helloworld-cron` - Cron Server 创建的 spans

## 🔧 解决方案

根据不同的需求，有以下几种解决方案：

### 方案 1：保持现状（推荐）✅

**原因**：
- 这是 OpenTelemetry 的**标准做法**
- 单个应用使用单个服务名
- 通过 attributes 和 operation 名称区分不同组件
- 性能最好，资源占用最少
- 符合微服务架构的最佳实践

**优点**：
- ✅ 追踪链路完整，可以看到请求从 HTTP/gRPC → 业务逻辑 → SQL 的完整流程
- ✅ 所有组件的追踪数据在一个服务下，便于关联分析
- ✅ 不需要修改代码
- ✅ 资源占用少（只有一个 TracerProvider）

**使用指南**：
```
1. 在 Jaeger UI 中选择 helloworld 服务
2. 使用 Operation 下拉框或 Tags 过滤查看不同组件的追踪
3. 在追踪链中可以清楚地看到不同组件的 spans
```

**更新文档**：
- 修改 TRACING_IMPLEMENTATION.md，说明所有追踪都在 `helloworld` 服务下
- 添加如何通过 Operation 和 Tags 过滤的说明

---

### 方案 2：创建独立的 TracerProvider（不推荐）⚠️

如果**必须**要在 Jaeger 中看到独立的服务，需要为每个组件创建独立的 TracerProvider。

**警告**：这种方式有明显的缺点：
- ⚠️ 追踪链路会断开（无法看到完整的请求流程）
- ⚠️ 资源占用增加（多个 TracerProvider，多个 exporter）
- ⚠️ 代码复杂度增加
- ⚠️ 不符合 OpenTelemetry 最佳实践

#### 实现步骤

##### 1. 修改 SQL Logger

```go
// internal/data/sqllogger/logger.go
package sqllogger

import (
    "context"
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
    "go.opentelemetry.io/otel/sdk/resource"
    tracesdk "go.opentelemetry.io/otel/sdk/trace"
    semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
)

type Writer struct {
    logDir string
    tracer trace.Tracer
    tp     *tracesdk.TracerProvider // 独立的 TracerProvider
}

func NewWriter(logDir string, endpoint string) *Writer {
    // 创建独立的 exporter
    exp, err := otlptracehttp.New(context.Background(),
        otlptracehttp.WithEndpoint(endpoint),
        otlptracehttp.WithInsecure(),
    )
    if err != nil {
        log.Printf("Failed to create SQL tracer exporter: %v", err)
        return &Writer{logDir: logDir}
    }

    // 创建独立的 TracerProvider，服务名为 helloworld-sql
    tp := tracesdk.NewTracerProvider(
        tracesdk.WithSampler(tracesdk.AlwaysSample()),
        tracesdk.WithBatcher(exp),
        tracesdk.WithResource(resource.NewWithAttributes(
            semconv.SchemaURL,
            semconv.ServiceNameKey.String("helloworld-sql"), // 独立的服务名
            semconv.ServiceVersionKey.String("v1.0.0"),
        )),
    )

    return &Writer{
        logDir: logDir,
        tracer: tp.Tracer("sql-logger"),
        tp:     tp,
    }
}

// Close 关闭 TracerProvider
func (w *Writer) Close() error {
    if w.tp != nil {
        return w.tp.Shutdown(context.Background())
    }
    return nil
}
```

##### 2. 修改 Cron Server

```go
// internal/server/cron.go
package server

import (
    "context"
    "go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
    "go.opentelemetry.io/otel/sdk/resource"
    tracesdk "go.opentelemetry.io/otel/sdk/trace"
    semconv "go.opentelemetry.io/otel/semconv/v1.4.0"
)

type CronServer struct {
    c      *cron.Cron
    log    *log.Helper
    tracer trace.Tracer
    tp     *tracesdk.TracerProvider // 独立的 TracerProvider
}

func NewCronServer(logger log.Logger, endpoint string) *CronServer {
    // 创建独立的 exporter
    exp, err := otlptracehttp.New(context.Background(),
        otlptracehttp.WithEndpoint(endpoint),
        otlptracehttp.WithInsecure(),
    )
    if err != nil {
        log.Printf("Failed to create Cron tracer exporter: %v", err)
    }

    // 创建独立的 TracerProvider，服务名为 helloworld-cron
    tp := tracesdk.NewTracerProvider(
        tracesdk.WithSampler(tracesdk.AlwaysSample()),
        tracesdk.WithBatcher(exp),
        tracesdk.WithResource(resource.NewWithAttributes(
            semconv.SchemaURL,
            semconv.ServiceNameKey.String("helloworld-cron"), // 独立的服务名
            semconv.ServiceVersionKey.String("v1.0.0"),
        )),
    )

    c := cron.New(cron.WithSeconds())
    l := log.NewHelper(logger)
    s := &CronServer{
        c:      c,
        log:    l,
        tracer: tp.Tracer("cron-scheduler"),
        tp:     tp,
    }

    // 注册任务...
    return s
}

func (s *CronServer) Stop(ctx context.Context) error {
    s.log.Info("Stopping Cron Server")
    ctx = s.c.Stop()
    <-ctx.Done()

    // 关闭 TracerProvider
    if s.tp != nil {
        s.tp.Shutdown(context.Background())
    }

    return nil
}
```

##### 3. 修改初始化代码

```go
// internal/data/data.go
func NewData(c *conf.Data, logger log.Logger, endpoint string) (*Data, func(), error) {
    // ...
    if c.Database.Debug {
        logDir := "logs/sql"
        sqlWriter := sqllogger.NewWriter(logDir, endpoint) // 传入 endpoint
        stdlog.SetOutput(sqlWriter)
        client = client.Debug()
        
        cleanup = func() {
            sqlWriter.Close() // 记得关闭
        }
    }
    // ...
}
```

```go
// cmd/server/wire.go
func initApp(confServer *conf.Server, confData *conf.Data, ...) (*kratos.App, func(), error) {
    // ...
    cronServer := server.NewCronServer(logger, confData.Trace.Endpoint)
    // ...
}
```

**缺点再次强调**：
1. **追踪链路断开**：当 HTTP 请求触发 SQL 查询时，无法在 Jaeger 中看到完整的调用链
2. **context 传播失效**：`WriteWithContext(ctx, data)` 无法与父 span 关联
3. **资源浪费**：多个 exporter 会创建多个连接，增加网络和内存开销
4. **违背原则**：一个应用应该有一个服务名，这是分布式追踪的基本原则

---

### 方案 3：混合方案（折中）🤔

保持使用全局 TracerProvider，但在 span 中添加自定义的 `service.name` attribute：

```go
// internal/data/sqllogger/logger.go
func (w *Writer) Write(p []byte) (n int, err error) {
    ctx := context.Background()
    ctx, span := w.tracer.Start(ctx, "sql.log",
        trace.WithSpanKind(trace.SpanKindInternal),
        trace.WithAttributes(
            attribute.String("component", "sql-logger"),
            attribute.String("db.system", "postgres"),
            attribute.String("service.name.override", "helloworld-sql"), // 自定义属性
        ),
    )
    defer span.End()
    // ...
}
```

然后在 Jaeger UI 中可以通过 `service.name.override=helloworld-sql` 进行过滤。

**优点**：
- ✅ 追踪链路保持完整
- ✅ 只有一个 TracerProvider
- ✅ 可以通过自定义属性过滤

**缺点**：
- ⚠️ 仍然不会在服务列表中显示独立服务
- ⚠️ 需要记住使用自定义属性名

---

## 📝 推荐行动

### 立即行动
1. ✅ **不需要修改代码** - 当前实现是正确的
2. ✅ **更新文档** - 修正 TRACING_IMPLEMENTATION.md 中的误导性描述

### 文档更新建议

#### TRACING_IMPLEMENTATION.md 需要修改的部分

**错误描述**：
```markdown
### Service 列表
在 Jaeger UI 中会看到以下服务：
- helloworld (主服务)
- helloworld-sql (SQL 日志服务)
- helloworld-cron (定时任务服务)
```

**应该改为**：
```markdown
### Service 列表
在 Jaeger UI 中会看到：
- helloworld (主服务 - 包含所有组件的追踪)

### 组件区分
不同组件的追踪通过以下方式区分：

#### 按 Operation 名称：
- `sql.log` - SQL Logger 的追踪
- `cron.job.execute` - Cron 任务执行
- `cron.server.start/stop` - Cron 服务生命周期

#### 按 Component 属性：
- `component=sql-logger` - 所有 SQL 相关追踪
- `component=cron-scheduler` - 所有 Cron 相关追踪

#### 按 Instrumentation Library：
在 Span 详情中可以看到：
- `helloworld-sql` - SQL Logger 创建的 spans
- `helloworld-cron` - Cron Server 创建的 spans
```

### 验证步骤

1. **验证 SQL 追踪**：
```bash
# 确保 debug 模式开启
grep "debug: true" configs/config.yaml

# 执行一些会触发 SQL 查询的操作
curl -X POST http://localhost:8000/api/auth/login -d '...'

# 在 Jaeger UI 中查看
# Service: helloworld
# Operation: sql.log
```

2. **验证 Cron 追踪**：
```bash
# Cron 任务每 15 分钟执行一次
# 等待任务执行或修改 cron 表达式为更频繁的执行

# 在 Jaeger UI 中查看
# Service: helloworld
# Operation: cron.job.execute
```

3. **验证追踪链路**：
```bash
# 执行一个会触发 SQL 的 API 请求
curl http://localhost:8000/api/users

# 在 Jaeger 中应该能看到完整的追踪链：
# HTTP Request → Business Logic → SQL Query
```

## 🎓 OpenTelemetry 最佳实践

### Service Name 的正确理解

在分布式系统中：
- **一个应用 = 一个服务名**
- 不同组件通过 `instrumentation library` 和 `attributes` 区分
- 跨服务调用才应该使用不同的服务名

### 何时使用多个服务名

只有在以下情况下才应该使用不同的服务名：
1. **物理隔离的服务**：不同的进程、不同的部署单元
2. **独立的微服务**：有自己的生命周期、独立部署
3. **不同的应用**：完全不同的代码库

### 当前架构的正确性

当前的实现是**正确**的，因为：
- SQL Logger 和 Cron Server 是**同一个应用的不同组件**
- 它们运行在**同一个进程**中
- 它们共享**同一个配置和生命周期**
- 使用同一个服务名是**符合最佳实践**的

## 📚 参考资料

- [OpenTelemetry Service Name](https://opentelemetry.io/docs/concepts/resources/#service)
- [Instrumentation Library](https://opentelemetry.io/docs/concepts/instrumentation/libraries/)
- [Jaeger Best Practices](https://www.jaegertracing.io/docs/latest/architecture/)

## 🎯 结论

**当前实现没有问题**，追踪功能已经正常工作。文档中关于"独立服务"的描述是不准确的。

**推荐做法**：
1. ✅ 保持当前代码不变
2. ✅ 更新文档，移除关于独立服务的描述
3. ✅ 添加如何在 Jaeger UI 中查看和过滤不同组件追踪的说明
4. ✅ 强调追踪链路的完整性优势

**Jaeger 使用方式**：
- 在 Service 下拉框选择 `helloworld`
- 使用 Operation 下拉框或 Tags 过滤不同组件
- 享受完整的端到端追踪链路！🎉