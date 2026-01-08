# GraphQL OpenTelemetry Tracing

本文档说明 GraphQL Handler 中 OpenTelemetry 跟踪的实现细节。

## 概述

GraphQL Handler 使用 `Tracer` 拦截器实现 OpenTelemetry 分布式跟踪，参考 `internal/middleware/tracing.go` 的实现模式，提供完整的请求/响应载荷捕获和详细的错误信息记录。

## 功能特性

### 1. 请求信息捕获

- **操作信息**
  - `graphql.operation.name`: GraphQL 操作名称
  - `graphql.operation.type`: 操作类型 (query/mutation/subscription)
  - `graphql.query`: 完整的 GraphQL 查询语句
  - `graphql.document.operations`: 文档中的操作数量

- **请求载荷** (request.payload)
  - 捕获所有 GraphQL 变量
  - 自动过滤敏感字段（密码、令牌等）
  - JSON 格式存储，便于查询和分析
  - 单个变量也作为独立属性存储 (`graphql.variables.{name}`)

- **HTTP 信息**
  - `http.method`: HTTP 方法
  - `http.url`: 请求 URL
  - `http.target`: 请求目标路径

- **用户信息**
  - `user.id`: 用户 ID（从上下文提取）
  - `enduser.id`: 终端用户 ID

### 2. 响应信息捕获

- **响应载荷** (response.payload)
  - 捕获完整的 GraphQL 响应数据
  - 自动过滤敏感字段
  - JSON 格式存储
  - `graphql.has_data`: 标识是否有数据返回

- **响应扩展**
  - `graphql.response.extensions`: 响应扩展信息（如性能指标等）

- **状态信息**
  - `http.status_code`: HTTP 状态码
  - `error`: 布尔值，标识是否有错误

### 3. 错误信息捕获（重点增强）

#### 详细错误属性

每个 GraphQL 错误都会记录以下信息：

- **基础信息**
  - `graphql.errors.count`: 错误总数
  - `graphql.error.{i}.message`: 错误消息
  - `graphql.error.{i}.path`: 错误路径

- **错误扩展** (Extensions)
  - `graphql.error.{i}.extensions`: 完整的扩展信息（JSON）
  - `graphql.error.{i}.code`: 错误代码（如 UNAUTHORIZED, FORBIDDEN 等）

- **位置信息**
  - `graphql.error.{i}.locations`: 错误在查询中的位置（行列号）

- **聚合错误信息**
  - `error.message`: 所有错误消息的组合（用分号分隔）
  - 使用 `span.RecordError()` 记录错误事件，便于错误追踪和告警

#### Span 状态

- **成功**: `codes.Ok` - 无错误发生
- **失败**: `codes.Error` - 有 GraphQL 错误或无响应返回

### 4. 敏感数据过滤

自动过滤以下敏感字段（不区分大小写）：

```go
- password, passwd, pwd
- token, access_token, refresh_token, jwt, bearer
- secret, api_key, apikey
- credit_card, card_number, cvv, ccv
- ssn, social_security
- private_key, privatekey
- authorization
- key, cert, certificate
- pin, otp, code
```

敏感字段值会被替换为 `***REDACTED***`

### 5. 递归过滤

- 支持嵌套对象的递归过滤
- 支持数组中对象的过滤
- 确保所有层级的敏感数据都被正确处理

## 使用示例

### 查询跟踪数据

在 OpenTelemetry 后端（如 Jaeger、Zipkin）中，可以通过以下属性搜索：

```
# 搜索特定操作
graphql.operation.name=getUserInfo

# 搜索包含错误的请求
error=true

# 搜索特定错误代码
graphql.error.0.code=UNAUTHORIZED

# 搜索特定用户的请求
user.id=user123
```

### 示例 Span 属性

#### 成功的查询

```json
{
  "component": "graphql",
  "graphql.operation.name": "getUser",
  "graphql.operation.type": "query",
  "request.payload": "{\"id\":\"123\"}",
  "response.payload": "{\"user\":{\"id\":\"123\",\"name\":\"John\",\"password\":\"***REDACTED***\"}}",
  "graphql.has_data": true,
  "http.status_code": 200,
  "error": false,
  "user.id": "admin"
}
```

#### 包含错误的请求

```json
{
  "component": "graphql",
  "graphql.operation.name": "updateUser",
  "graphql.operation.type": "mutation",
  "request.payload": "{\"id\":\"123\",\"password\":\"***REDACTED***\"}",
  "graphql.errors.count": 1,
  "graphql.error.0.message": "user admin not allowed to write users",
  "graphql.error.0.code": "FORBIDDEN",
  "graphql.error.0.path": "[\"updateUser\"]",
  "error.message": "user admin not allowed to write users",
  "http.status_code": 200,
  "error": true,
  "user.id": "admin"
}
```

## 与 Kratos 中间件的对比

| 特性 | GraphQL Tracer | Kratos Middleware |
|------|----------------|-------------------|
| 请求载荷 | `request.payload` (GraphQL 变量) | `request.payload` (gRPC/HTTP body) |
| 响应载荷 | `response.payload` (GraphQL data) | `response.payload` (gRPC/HTTP body) |
| 错误处理 | GraphQL errors 数组 | 单个错误对象 |
| 敏感数据过滤 | ✅ 支持 | ✅ 支持 |
| 递归过滤 | ✅ 支持 | ✅ 支持 |
| 错误扩展 | ✅ GraphQL extensions | ❌ N/A |

## 性能考虑

1. **响应大小限制**: 对于大型响应，JSON 序列化可能影响性能，建议配合采样策略使用
2. **敏感数据过滤**: 过滤过程会进行 JSON 解析，但只在启用跟踪时执行
3. **采样**: 建议在生产环境配置适当的采样率（如 0.1 表示 10%）

## 配置建议

```go
// 在生产环境设置采样率
import (
    sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// 使用父采样器和比率采样器
sampler := sdktrace.ParentBased(
    sdktrace.TraceIDRatioBased(0.1), // 10% 采样率
)
```

## 故障排查

### 看不到响应数据

- 检查 `graphql.has_data` 属性
- 确认响应不为空
- 验证 JSON 序列化是否成功

### 错误信息不够详细

- 查看 `graphql.error.{i}.extensions` 获取完整错误扩展
- 检查 `graphql.error.{i}.locations` 了解错误位置
- 使用 `error.message` 获取聚合的错误描述

### 敏感数据未被过滤

- 检查字段名是否包含在 `sensitiveFields` 列表中
- 确认字段名匹配不区分大小写
- 考虑添加自定义敏感字段关键词

## 参考

- [OpenTelemetry Go SDK](https://pkg.go.dev/go.opentelemetry.io/otel)
- [gqlgen Documentation](https://gqlgen.com/)
- [OpenTelemetry Semantic Conventions](https://opentelemetry.io/docs/specs/semconv/)