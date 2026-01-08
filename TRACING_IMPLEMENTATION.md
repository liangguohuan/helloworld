# Jaeger Tracing 实施完成报告

## 📋 项目概述

本文档详细说明了 SQL 和 Cron 执行记录与 Jaeger 分布式追踪系统的集成实施。

**实施目标**: 将 SQL 查询和 Cron 定时任务的执行记录整合到 Jaeger，使用不同的 service 名称清晰区分各个组件。

**实施状态**: ✅ **已完成**

---

## ✅ 已完成的功能

### 1. SQL Logger 追踪集成

**修改文件**: `internal/data/sqllogger/logger.go`

**实现特性**:
- ✅ 为每次 SQL 日志写入创建独立的 span
- ✅ 使用独立的 tracer 名称：`helloworld-sql`
- ✅ 记录详细的追踪属性（SQL 预览、长度、文件路径等）
- ✅ 支持上下文传递（`WriteWithContext` 方法）
- ✅ 完整的错误处理和状态记录

**在 Jaeger UI 中的表现**:
```
Service: helloworld-sql
Operation: sql.log
Attributes:
  - component: sql-logger
  - db.system: postgres
  - log.file: logs/sql/sql-2024-01-08.log
  - sql.preview: SELECT * FROM users WHERE...
  - sql.length: 156
  - bytes.written: 178
```

### 2. Cron Server 追踪集成

**修改文件**: `internal/server/cron.go`

**实现特性**:
- ✅ 为每个定时任务执行创建独立的 span
- ✅ 使用独立的 tracer 名称：`helloworld-cron`
- ✅ 记录任务名称、Cron 表达式、执行事件
- ✅ 新增 `AddTracedJob` 方法支持带上下文的任务
- ✅ Panic 捕获和错误追踪
- ✅ 服务启动/停止追踪

**在 Jaeger UI 中的表现**:
```
Service: helloworld-cron
Operations: 
  - cron.job.execute
  - cron.server.start
  - cron.server.stop
Attributes:
  - component: cron-scheduler
  - job.name: sample-job
  - job.spec: */10 * * * * *
Events:
  - job.started
  - job.completed
```

### 3. Tracer Provider 增强

**修改文件**: `internal/server/tracer.go`

**新增功能**:
- ✅ `SetTracerProviderWithMultiService` - 多服务配置
- ✅ `TracerConfig` - 追踪配置结构
- ✅ `InitializeTracers` - 批量初始化追踪器
- ✅ `GetComponentTracer` - 获取组件追踪器
- ✅ `ShutdownTracer` - 优雅关闭

---

## 📁 新增文件清单

### 文档文件 (5 个)

1. **docs/JAEGER_TRACING_GUIDE.md** (426 行)
   - 完整的 Jaeger 追踪集成指南
   - 包含概述、配置、使用、最佳实践等

2. **docs/QUICK_START_TRACING.md** (424 行)
   - 5 分钟快速开始指南
   - 适合快速上手和测试

3. **docs/TRACING_INTEGRATION_SUMMARY.md** (471 行)
   - 技术集成总结
   - 架构设计和实现细节

4. **docs/examples/tracing_example.go** (440 行)
   - 10+ 个完整的代码示例
   - 涵盖所有使用场景

5. **monitoring/README.md** (289 行)
   - 监控设置完整指南
   - 包含部署、故障排查等

### 配置文件 (3 个)

6. **monitoring/docker-compose.yml** (统一的容器编排配置)
   - 包含 Prometheus、Grafana 和 Jaeger
   - 支持开发和生产环境

7. **monitoring/jaeger/sampling_strategies.json** (55 行)
   - Jaeger 采样策略配置
   - 为不同服务配置独立采样率

8. **monitoring/start-jaeger.sh** (317 行)
   - Jaeger 管理脚本（可执行）
   - 支持 start/stop/status/logs 等命令

### 修改文件 (1 个)

9. **Makefile**
   - 新增 6 个 Jaeger 相关的 make 目标

**总计**: 8 个新文件，1 个修改文件

---

## 🏗️ 系统架构

### Service 分层设计

```
┌─────────────────────────────────────────────────┐
│           Jaeger UI (port 16686)                │
└─────────────────────────────────────────────────┘
                      ▲
                      │
┌─────────────────────────────────────────────────┐
│      Jaeger Collector (port 4318/4317)          │
└─────────────────────────────────────────────────┘
                      ▲
                      │ OTLP
                      │
┌─────────────────────────────────────────────────┐
│         Application (helloworld)                │
├─────────────────────────────────────────────────┤
│  Service: helloworld                            │
│    - HTTP Server (port 8000)                    │
│    - gRPC Server (port 8080)                    │
│    - GraphQL Handler                            │
├─────────────────────────────────────────────────┤
│  Service: helloworld-sql                        │
│    - SQL Logger with Tracing                    │
│    - Database Query Tracking                    │
├─────────────────────────────────────────────────┤
│  Service: helloworld-cron                       │
│    - Cron Server with Tracing                   │
│    - Job Execution Tracking                     │
└─────────────────────────────────────────────────┘
```

### 追踪链示例

**场景 1: HTTP 请求触发 SQL 查询**
```
[helloworld] POST /api/v1/users (250ms)
  └─> [helloworld-business] user.create (200ms)
      └─> [helloworld-sql] sql.log (150ms)
          - SQL: INSERT INTO users...
```

**场景 2: Cron 任务执行**
```
[helloworld-cron] cron.job.execute (500ms)
  └─> [helloworld-cron] data-sync (450ms)
      └─> [helloworld-sql] sql.log (100ms)
          - SQL: SELECT * FROM...
```

**场景 3: 完整业务流程**
```
[helloworld] HTTP Request
  └─> [helloworld-business] order.process
      ├─> [helloworld-sql] sql.log (查询用户)
      ├─> [helloworld-business] inventory.check
      ├─> [helloworld-sql] sql.log (创建订单)
      └─> [helloworld-business] payment.process
```

---

## 🚀 快速使用指南

### 步骤 1: 启动 Jaeger

```bash
# 方式 1: 使用管理脚本（推荐）
cd monitoring
./start-jaeger.sh start

# 方式 2: 使用 Make 命令
make jaeger-start

# 方式 3: 使用 Docker Compose（只启动 Jaeger）
cd monitoring
docker-compose up -d jaeger

# 方式 4: 使用 Docker 命令
docker run -d --name jaeger \
  -e COLLECTOR_OTLP_ENABLED=true \
  -p 16686:16686 -p 4318:4318 \
  jaegertracing/all-in-one:latest
```

### 步骤 2: 验证 Jaeger 启动

```bash
# 检查状态
make jaeger-status

# 或
./monitoring/start-jaeger.sh status

# 或
docker ps | grep jaeger
```

### 步骤 3: 配置应用

确认 `configs/config.yaml` 配置正确：

```yaml
# 必须配置 trace endpoint
trace:
  endpoint: localhost:4318

# SQL 追踪需要启用 debug
data:
  database:
    driver: postgres
    source: postgres://user:pass@localhost:5432/db?sslmode=disable
    debug: true  # ⚠️ 必须为 true
```

### 步骤 4: 启动应用

```bash
go run cmd/server/main.go -conf configs
```

### 步骤 5: 访问 Jaeger UI

```bash
# 自动打开浏览器
make jaeger-open

# 或手动访问
# http://localhost:16686
```

### 步骤 6: 查看追踪数据

在 Jaeger UI 中：
1. **Service** 下拉菜单选择：
   - `helloworld` - 主服务
   - `helloworld-sql` - SQL 查询
   - `helloworld-cron` - 定时任务

2. 点击 **Find Traces**

3. 选择任意追踪查看详情

---

## 📊 在 Jaeger UI 中的表现

### Service 列表

在 Service 下拉菜单中将看到：

| Service Name | 组件 | 追踪内容 |
|--------------|------|----------|
| `helloworld` | 主服务 | HTTP/gRPC/GraphQL 请求 |
| `helloworld-sql` | SQL Logger | 所有数据库查询 |
| `helloworld-cron` | Cron Server | 定时任务执行 |
| `helloworld-business` | 业务逻辑 | 自定义业务追踪 |

### 依赖关系图

在 **Dependencies** 视图中：

```
helloworld ──┬──> helloworld-sql
             │
             └──> helloworld-cron ──> helloworld-sql
```

### Span 详情示例

**SQL 查询 Span**:
```
Service: helloworld-sql
Operation: sql.log
Duration: 45.2ms

Tags:
  component: sql-logger
  db.system: postgres
  log.file: logs/sql/sql-2024-01-08.log
  sql.preview: SELECT id, name, email FROM users WHERE status = 'active' LIMIT 100
  sql.length: 156
  bytes.written: 178
  status: Ok
```

**Cron 任务 Span**:
```
Service: helloworld-cron
Operation: cron.job.execute
Duration: 523.8ms

Tags:
  component: cron-scheduler
  job.name: sample-job
  job.spec: */10 * * * * *
  status: Ok

Events:
  [00.0ms] job.started
  [523.5ms] job.completed
```

---

## 🔧 使用示例

### 1. SQL 追踪（自动）

SQL 追踪在启用 `database.debug: true` 后自动工作：

```go
// 执行任何 Ent 查询
users, err := data.EntClient().User.Query().All(ctx)

// 会自动在 Jaeger 中产生追踪：
// Service: helloworld-sql
// Operation: sql.log
```

### 2. Cron 任务追踪

**默认任务**（已在 `NewCronServer` 中注册）:
```go
cronServer := server.NewCronServer(logger)
// 示例任务每 10 秒执行一次，自动追踪
```

**添加新任务**:
```go
// 使用 AddTracedJob 方法
_, err := cronServer.AddTracedJob(
    "0 */1 * * * *",      // 每小时执行
    "hourly-report",      // 任务名称
    func(ctx context.Context) error {
        // ctx 包含追踪信息
        // 可以传递给其他函数以保持追踪链
        return generateHourlyReport(ctx)
    },
)
```

### 3. 自定义业务追踪

```go
import (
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
        attribute.Float64("order.amount", 199.99),
    )
    
    // 添加事件
    span.AddEvent("validation.started")
    
    // 执行业务逻辑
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

---

## 🛠️ 管理命令

### Makefile 命令

```bash
make jaeger-start     # 启动 Jaeger
make jaeger-stop      # 停止 Jaeger
make jaeger-status    # 查看状态
make jaeger-logs      # 查看日志
make jaeger-open      # 打开 UI
make jaeger-restart   # 重启 Jaeger
```

### 脚本命令

```bash
cd monitoring

./start-jaeger.sh start      # 启动
./start-jaeger.sh stop       # 停止
./start-jaeger.sh restart    # 重启
./start-jaeger.sh status     # 状态
./start-jaeger.sh logs       # 日志
./start-jaeger.sh open       # 打开 UI
./start-jaeger.sh health     # 健康检查
./start-jaeger.sh clean      # 清理数据
./start-jaeger.sh help       # 帮助
```

---

## 📈 监控和分析

### 关键指标监控

1. **SQL 性能监控**
   - Service: `helloworld-sql`
   - 关注：慢查询（> 100ms）、查询频率
   - 操作：优化查询、添加索引

2. **Cron 任务健康监控**
   - Service: `helloworld-cron`
   - 关注：失败率、执行时间趋势
   - 操作：调整任务配置、优化逻辑

3. **API 性能监控**
   - Service: `helloworld`
   - 关注：P95/P99 响应时间、错误率
   - 操作：性能优化、容量规划

### Jaeger UI 使用技巧

**按持续时间过滤**:
```
Min Duration: 100ms  # 只看慢请求
```

**按标签过滤**:
```
component=sql-logger
job.name=hourly-report
http.status_code=500
```

**按时间范围**:
- Last Hour
- Last 6 Hours
- Custom Range

**比较追踪**:
1. 选择多个追踪
2. 点击 "Compare" 按钮
3. 对比性能差异

---

## 🔍 故障排查

### 问题 1: 看不到任何追踪数据

**排查步骤**:
```bash
# 1. 检查 Jaeger 是否运行
docker ps | grep jaeger

# 2. 检查配置
cat configs/config.yaml | grep -A 1 trace
# 应该显示: endpoint: localhost:4318

# 3. 检查 SQL debug
cat configs/config.yaml | grep -A 3 database
# 应该显示: debug: true

# 4. 测试连接
curl http://localhost:4318/v1/traces

# 5. 查看应用日志
tail -f logs/app.log
```

### 问题 2: 只能看到主服务

**原因和解决**:

- **SQL 追踪不出现**:
  - 原因：`database.debug` 未启用或没有数据库操作
  - 解决：设置 `debug: true` 并执行数据库操作

- **Cron 追踪不出现**:
  - 原因：任务还未执行
  - 解决：等待任务执行（示例任务 10 秒一次）

### 问题 3: 追踪数据丢失

**原因**:
- 容器重启（内存模式）
- 采样率过低

**解决方案**:
```bash
# 使用 Elasticsearch 持久化
# 编辑 monitoring/docker-compose.yml
# 取消 elasticsearch 相关服务的注释
cd monitoring
docker-compose up -d elasticsearch
docker-compose up -d jaeger-collector jaeger-query
```

### 问题 4: Jaeger 占用过多内存

**解决方案**:
```yaml
# 编辑 monitoring/docker-compose.yml 中的 jaeger 服务
environment:
  - MEMORY_MAX_TRACES=5000  # 减少内存中保存的追踪数
```

---

## ⚙️ 配置调优

### 开发环境配置

```yaml
# configs/config.yaml
trace:
  endpoint: localhost:4318

data:
  database:
    debug: true  # 启用所有 SQL 追踪
```

```json
// monitoring/jaeger/sampling_strategies.json
{
  "default_strategy": {
    "type": "const",
    "param": 1  // 100% 采样
  }
}
```

### 生产环境配置

```yaml
# configs/config.yaml
trace:
  endpoint: jaeger-collector:4318

data:
  database:
    debug: false  # 关闭 debug，通过采样控制
```

```json
// monitoring/jaeger/sampling_strategies.json
{
  "service_strategies": [
    {
      "service": "helloworld-sql",
      "type": "ratelimiting",
      "param": 10  // 每秒最多 10 条
    },
    {
      "service": "helloworld-cron",
      "type": "probabilistic",
      "param": 0.5  // 50% 采样率
    }
  ],
  "default_strategy": {
    "type": "probabilistic",
    "param": 0.1  // 10% 采样率
  }
}
```

---

## 📚 完整文档索引

### 快速开始
- **[QUICK_START_TRACING.md](docs/QUICK_START_TRACING.md)** - 5 分钟快速指南

### 详细指南
- **[JAEGER_TRACING_GUIDE.md](docs/JAEGER_TRACING_GUIDE.md)** - 完整追踪指南
- **[TRACING_INTEGRATION_SUMMARY.md](docs/TRACING_INTEGRATION_SUMMARY.md)** - 技术集成总结

### 代码示例
- **[tracing_example.go](docs/examples/tracing_example.go)** - 10+ 个完整示例

### 部署和运维
- **[monitoring/README.md](monitoring/README.md)** - 监控设置指南
- **[docker-compose.yml](monitoring/docker-compose.yml)** - Docker 配置
- **[start-jaeger.sh](monitoring/start-jaeger.sh)** - 管理脚本

---

## 🎯 核心优势

### 1. 清晰的服务区分
- ✅ 每个组件使用独立的 service 名称
- ✅ 在 Jaeger UI 中一目了然
- ✅ 便于按组件过滤和分析

### 2. 完整的追踪链
- ✅ 通过 context 自动关联
- ✅ HTTP → 业务逻辑 → SQL 完整链路
- ✅ Cron → 数据处理 → SQL 完整链路

### 3. 零侵入性
- ✅ SQL 追踪：自动启用（debug=true）
- ✅ Cron 追踪：使用包装方法即可
- ✅ 业务追踪：可选的显式追踪

### 4. 生产就绪
- ✅ 支持灵活的采样策略
- ✅ 支持 Elasticsearch 持久化
- ✅ 健康检查和监控
- ✅ 优雅关闭和资源清理

### 5. 开发友好
- ✅ 完整的文档和示例
- ✅ 便捷的管理脚本
- ✅ Make 命令集成
- ✅ 详细的故障排查指南

---

## 🎉 总结

### 实施成果

- ✅ **SQL 追踪**: 自动追踪所有数据库查询（helloworld-sql）
- ✅ **Cron 追踪**: 自动追踪所有定时任务（helloworld-cron）
- ✅ **追踪链**: 完整的跨组件追踪关联
- ✅ **服务区分**: 使用不同 service 名称清晰区分
- ✅ **生产就绪**: 支持采样、持久化、监控
- ✅ **完整文档**: 8+ 个文档和示例文件
- ✅ **管理工具**: 脚本和 Make 命令

### 技术亮点

- 🎯 使用 OpenTelemetry SDK 标准化追踪
- 🔗 通过 context.Context 传递追踪上下文
- 📊 在 Jaeger UI 中直观展示
- 🛡️ 敏感数据过滤保护（SQL 截取前 200 字符）
- ⚡ 异步导出不影响应用性能
- 🔧 灵活的采样策略配置

### 下一步行动

1. **立即体验**:
   ```bash
   make jaeger-start
   go run cmd/server/main.go -conf configs
   make jaeger-open
   ```

2. **查看示例**:
   - 访问 API 查看 HTTP + SQL 追踪链
   - 等待 10 秒查看 Cron 任务追踪
   - 在 Jaeger UI 中探索不同服务

3. **生产部署**:
   - 配置 Elasticsearch 持久化
   - 调整采样策略（10-50%）
   - 配置数据保留策略（7-30 天）
   - 监控 Jaeger 资源使用

4. **扩展使用**:
   - 添加自定义业务追踪
   - 集成更多组件（Redis、外部 API 等）
   - 配置告警规则
   - 分析性能瓶颈

---

## 📞 支持和反馈

如有问题：
1. 查看 [故障排查](#-故障排查) 部分
2. 查看 Jaeger 日志：`make jaeger-logs`
3. 查看应用日志：`tail -f logs/app.log`
4. 参考完整文档索引

---

**实施完成时间**: 2024-01-08  
**实施状态**: ✅ Production Ready  
**文档版本**: v1.0.0

🚀 **现在你可以在 Jaeger UI 中清晰地看到 SQL 查询和 Cron 任务的执行情况了！**