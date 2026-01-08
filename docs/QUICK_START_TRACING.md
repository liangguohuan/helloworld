# Jaeger Tracing 快速开始指南

这是一个 5 分钟快速指南，帮助你在项目中启用 Jaeger 分布式追踪，并看到 SQL 和 Cron 任务的执行记录。

## 🚀 5 分钟快速开始

### 步骤 1: 启动 Jaeger

```bash
cd monitoring
./start-jaeger.sh start
```

或者使用 Docker 命令：

```bash
docker run -d --name jaeger \
  -e COLLECTOR_OTLP_ENABLED=true \
  -p 16686:16686 \
  -p 4318:4318 \
  jaegertracing/all-in-one:latest
```

**验证启动成功**：

```bash
./start-jaeger.sh status
# 或
docker ps | grep jaeger
```

### 步骤 2: 配置应用

确认 `configs/config.yaml` 中有 trace 配置：

```yaml
data:
  database:
    driver: postgres
    source: postgres://user:pass@localhost:5432/dbname?sslmode=disable
    debug: true  # ⚠️ 必须启用以追踪 SQL

trace:
  endpoint: localhost:4318  # Jaeger OTLP endpoint
```

### 步骤 3: 启动应用

```bash
go run cmd/server/main.go -conf configs
```

### 步骤 4: 访问 Jaeger UI

打开浏览器访问：**http://localhost:16686**

或使用快捷命令：

```bash
cd monitoring
./start-jaeger.sh open
```

### 步骤 5: 查看追踪数据

在 Jaeger UI 中：

1. **Service** 下拉菜单选择：
   - `helloworld` - 主服务（HTTP/gRPC 请求）
   - `helloworld-sql` - SQL 查询
   - `helloworld-cron` - 定时任务

2. 点击 **Find Traces** 按钮

3. 点击任意追踪查看详细信息

## 📊 查看不同组件的追踪

### SQL 查询追踪

**Service**: `helloworld-sql`  
**Operation**: `sql.log`

SQL 追踪会自动捕获：
- SQL 语句内容（前 200 字符）
- 执行时间
- 日志文件路径
- 字节数

**触发方式**：执行任何数据库操作

```bash
# 调用 API 触发数据库查询
curl http://localhost:8000/api/v1/users
```

### Cron 任务追踪

**Service**: `helloworld-cron`  
**Operations**: 
- `cron.server.start` - 服务启动
- `cron.job.execute` - 任务执行
- `cron.server.stop` - 服务停止

Cron 追踪会自动捕获：
- 任务名称
- Cron 表达式
- 执行时间
- 任务事件（started, completed）
- 错误信息（如果失败）

**查看方式**：
1. 选择 Service: `helloworld-cron`
2. 选择 Operation: `cron.job.execute`
3. 查看定时任务的执行历史

### HTTP/gRPC 请求追踪

**Service**: `helloworld`  
**Operations**: API 路径，如 `/api/v1/users`

主服务追踪会捕获：
- 请求路径
- 响应状态码
- 请求耗时
- 请求和响应内容（已过滤敏感数据）

## 🎯 实战示例

### 示例 1: 追踪完整的用户创建流程

```bash
# 1. 发起创建用户请求
curl -X POST http://localhost:8000/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"张三","email":"zhang@example.com"}'

# 2. 在 Jaeger UI 中查看
# - Service: helloworld
# - 找到 POST /api/v1/users 的追踪
# - 展开查看子 span，可以看到：
#   - SQL INSERT 语句（来自 helloworld-sql）
#   - 数据验证过程
#   - 响应返回
```

### 示例 2: 追踪 Cron 任务执行

默认的示例 Cron 任务每 10 秒执行一次。

```bash
# 1. 等待任务执行（最多 10 秒）

# 2. 在 Jaeger UI 中
# - Service 选择: helloworld-cron
# - Operation 选择: cron.job.execute
# - 查看任务执行记录
```

### 示例 3: 查看跨组件的追踪链

当一个 HTTP 请求触发 SQL 查询时，会形成追踪链：

```
HTTP Request (helloworld)
  └─> Business Logic (helloworld)
      └─> SQL Query (helloworld-sql)
```

在 Jaeger UI 中点击任意 HTTP 请求的追踪，展开后可以看到完整的调用链。

## 🔍 Jaeger UI 使用技巧

### 1. 按服务过滤

```
Service: helloworld-sql
```

### 2. 按时间范围过滤

使用顶部的时间选择器，如：
- Last Hour
- Last 6 Hours
- Custom Range

### 3. 按标签过滤

```
Tags 输入框:
component=sql-logger
job.name=sample-job
http.status_code=200
```

### 4. 按持续时间过滤

```
Min Duration: 100ms  # 只看慢请求
Max Duration: 5s
```

### 5. 比较追踪

选择多个追踪，点击 "Compare" 按钮，对比性能差异。

### 6. 查看依赖图

点击顶部的 **"Dependencies"** 标签，查看服务依赖关系图：

```
helloworld ──> helloworld-sql
           └──> helloworld-cron
```

## 🛠️ 自定义追踪

### 在业务代码中添加追踪

```go
package biz

import (
    "context"
    "go.opentelemetry.io/otel"
    "go.opentelemetry.io/otel/attribute"
    "go.opentelemetry.io/otel/codes"
)

func ProcessOrder(ctx context.Context, orderID string) error {
    // 创建追踪器
    tracer := otel.Tracer("helloworld-business")
    
    // 开始 span
    ctx, span := tracer.Start(ctx, "order.process")
    defer span.End()
    
    // 添加属性
    span.SetAttributes(
        attribute.String("order.id", orderID),
        attribute.String("user.id", "user-123"),
    )
    
    // 添加事件
    span.AddEvent("validation.started")
    
    // 你的业务逻辑
    if err := validateOrder(ctx, orderID); err != nil {
        span.RecordError(err)
        span.SetStatus(codes.Error, "validation failed")
        return err
    }
    
    span.AddEvent("validation.completed")
    span.SetStatus(codes.Ok, "order processed")
    return nil
}
```

### 添加新的 Cron 任务（带追踪）

```go
// 在 wire_gen.go 或 server 初始化时
cronServer := server.NewCronServer(logger)

// 添加带追踪的任务
_, err := cronServer.AddTracedJob(
    "0 0 * * * *",     // 每小时执行
    "hourly-report",   // 任务名称
    func(ctx context.Context) error {
        // ctx 包含追踪信息，传递给下游函数
        return generateReport(ctx)
    },
)
```

## 📈 监控关键指标

### SQL 性能监控

1. Service: `helloworld-sql`
2. 按 Duration 排序
3. 找出慢查询（> 100ms）
4. 优化查询或添加索引

### Cron 任务监控

1. Service: `helloworld-cron`
2. 查看任务执行频率
3. 检查是否有失败的任务（红色标记）
4. 分析任务耗时趋势

### API 性能监控

1. Service: `helloworld`
2. 按 Operation 分组
3. 查看各个 API 的 P95 响应时间
4. 找出性能瓶颈

## 🐛 常见问题

### Q1: 看不到任何追踪数据？

**检查清单**：
```bash
# 1. Jaeger 是否运行
docker ps | grep jaeger

# 2. 应用是否配置了 trace.endpoint
cat configs/config.yaml | grep -A 1 trace

# 3. SQL 追踪需要启用 debug
cat configs/config.yaml | grep -A 3 database
# 确保 debug: true

# 4. 查看应用日志
tail -f logs/app.log
```

### Q2: 只能看到主服务，看不到 SQL 和 Cron？

**SQL 追踪**：
- 必须设置 `data.database.debug: true`
- 必须有数据库操作才会产生追踪

**Cron 追踪**：
- Cron 任务需要被触发才有追踪
- 默认示例任务 10 秒执行一次

### Q3: 追踪数据太多，如何过滤？

**使用采样策略**：

编辑 `monitoring/jaeger/sampling_strategies.json`：

```json
{
  "service_strategies": [
    {
      "service": "helloworld-sql",
      "type": "probabilistic",
      "param": 0.1  // 只采样 10%
    }
  ]
}
```

重启 Jaeger 生效：
```bash
cd monitoring
./start-jaeger.sh restart
```

### Q4: 如何持久化追踪数据？

默认使用内存存储，容器重启会丢失数据。

**使用 Elasticsearch**：

1. 编辑 `monitoring/docker-compose.yml`
2. 取消 elasticsearch 相关服务的注释
3. 重新启动

```bash
cd monitoring
docker-compose -f docker-compose.yml up -d
```

## 📚 下一步

- 📖 阅读完整文档：[JAEGER_TRACING_GUIDE.md](./JAEGER_TRACING_GUIDE.md)
- 💻 查看代码示例：[tracing_example.go](./examples/tracing_example.go)
- 🔧 配置生产环境：[monitoring/README.md](../monitoring/README.md)

## 🎉 总结

现在你已经：

- ✅ 启动了 Jaeger
- ✅ 配置了应用追踪
- ✅ 能够在 Jaeger UI 中查看：
  - SQL 查询追踪（helloworld-sql）
  - Cron 任务追踪（helloworld-cron）
  - HTTP/gRPC 请求追踪（helloworld）
- ✅ 了解了如何添加自定义追踪

**关键点回顾**：

1. **不同组件使用不同的 Service 名称**：
   - `helloworld` - 主服务
   - `helloworld-sql` - SQL 追踪
   - `helloworld-cron` - Cron 追踪

2. **SQL 追踪要求**：
   - 必须启用 `database.debug: true`

3. **Cron 追踪自动启用**：
   - 使用 `NewCronServer()` 创建的任务自动追踪
   - 使用 `AddTracedJob()` 添加带上下文的任务

4. **追踪链自动关联**：
   - HTTP 请求 → 业务逻辑 → SQL 查询
   - 通过 context 传递追踪信息

**有用的命令**：

```bash
# 启动 Jaeger
./monitoring/start-jaeger.sh start

# 查看状态
./monitoring/start-jaeger.sh status

# 打开 UI
./monitoring/start-jaeger.sh open

# 查看日志
./monitoring/start-jaeger.sh logs

# 停止 Jaeger
./monitoring/start-jaeger.sh stop
```

Happy Tracing! 🎯