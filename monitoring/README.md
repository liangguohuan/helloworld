# Monitoring Setup Guide

本目录包含应用监控相关的配置文件，包括 Jaeger 分布式追踪和其他监控工具的设置。

## 目录结构

```
monitoring/
├── README.md                          # 本文件
├── docker-compose.yml                 # 统一的容器编排配置（包含 Prometheus、Grafana、Jaeger）
├── start-jaeger.sh                    # Jaeger 管理脚本
├── prometheus/
│   └── prometheus.yml                 # Prometheus 配置
├── grafana/
│   └── provisioning/                  # Grafana 配置
└── jaeger/
    └── sampling_strategies.json       # Jaeger 采样策略配置
```

## Jaeger 分布式追踪

### 快速启动

1. **启动 Jaeger (开发环境)**

```bash
cd monitoring
./start-jaeger.sh start
# 或
docker-compose up -d jaeger
```

2. **验证 Jaeger 是否启动成功**

```bash
docker ps | grep jaeger
```

3. **访问 Jaeger UI**

打开浏览器访问：http://localhost:16686

4. **停止 Jaeger**

```bash
./start-jaeger.sh stop
# 或
docker-compose stop jaeger
```

### 端口说明

| 端口 | 协议 | 用途 |
|------|------|------|
| 16686 | HTTP | Jaeger UI 界面 |
| 4318 | HTTP | OTLP HTTP 接收器（推荐） |
| 4317 | gRPC | OTLP gRPC 接收器 |
| 14268 | HTTP | Jaeger Collector HTTP |
| 14250 | gRPC | Jaeger Collector gRPC |
| 6831 | UDP | Jaeger Agent (legacy) |
| 6832 | UDP | Jaeger Agent (legacy) |
| 14269 | HTTP | 健康检查和管理接口 |

### 应用配置

在 `configs/config.yaml` 中配置 Jaeger endpoint：

```yaml
trace:
  endpoint: localhost:4318  # OTLP HTTP endpoint
```

### 服务名称规范

应用中不同组件使用独立的 tracer 名称，在 Jaeger UI 中会显示为不同的服务：

| Service Name | 组件 | 说明 |
|--------------|------|------|
| `helloworld` | 主服务 | HTTP/gRPC/GraphQL 请求 |
| `helloworld-sql` | SQL Logger | 数据库查询追踪 |
| `helloworld-cron` | Cron Server | 定时任务追踪 |
| `helloworld-business` | 业务逻辑 | 自定义业务追踪 |

### 采样策略

采样策略定义在 `jaeger/sampling_strategies.json` 文件中。

**开发环境**（当前配置）：
- 采样率：100% (`param: 1.0`)
- 捕获所有追踪数据

**生产环境建议**：
```json
{
  "service_strategies": [
    {
      "service": "helloworld",
      "type": "probabilistic",
      "param": 0.1  // 10% 采样率
    },
    {
      "service": "helloworld-sql",
      "type": "ratelimiting",
      "param": 10  // 每秒最多 10 条
    }
  ],
  "default_strategy": {
    "type": "probabilistic",
    "param": 0.01  // 默认 1% 采样率
  }
}
```

采样类型说明：
- `probabilistic`: 概率采样，param 为采样率（0.0-1.0）
- `ratelimiting`: 速率限制，param 为每秒最大追踪数
- `const`: 常量采样，param=1 全部采样，param=0 不采样

## 生产环境部署

### 使用 Elasticsearch 持久化

1. **取消 docker-compose.yml 中 Elasticsearch 相关服务的注释**

2. **启动完整的 Jaeger 架构**

```bash
docker-compose up -d elasticsearch
# 等待 Elasticsearch 启动完成
sleep 30
docker-compose up -d jaeger-collector jaeger-query
```

3. **配置数据保留策略**

Elasticsearch 会持久化所有追踪数据，建议配置数据保留策略：

```bash
# 只保留最近 7 天的数据
curl -X PUT "localhost:9200/_ilm/policy/jaeger-ilm-policy" -H 'Content-Type: application/json' -d'
{
  "policy": {
    "phases": {
      "hot": {
        "actions": {}
      },
      "delete": {
        "min_age": "7d",
        "actions": {
          "delete": {}
        }
      }
    }
  }
}
'
```

### 高可用部署

对于生产环境的高可用部署，建议：

1. **多实例 Collector**：部署多个 jaeger-collector 实例
2. **负载均衡**：在 collector 前使用负载均衡器
3. **存储集群**：使用 Elasticsearch 集群
4. **分离查询**：独立部署 jaeger-query 服务

示例架构：
```
App Instances → Load Balancer → Jaeger Collectors → Elasticsearch Cluster
                                      ↓
                                Jaeger Query UI
```

## 监控 Jaeger 本身

### 健康检查

```bash
# 检查 Jaeger 健康状态
curl http://localhost:14269/

# 检查指标
curl http://localhost:14269/metrics
```

### 查看日志

```bash
docker logs jaeger
docker logs -f jaeger  # 实时查看
```

### 资源监控

```bash
# 查看容器资源使用
docker stats jaeger
```

## 故障排查

### 问题：应用无法连接到 Jaeger

**解决方案**：
1. 检查 Jaeger 是否运行：`docker ps | grep jaeger`
2. 检查端口是否开放：`netstat -an | grep 4318`
3. 检查防火墙设置
4. 验证配置文件中的 endpoint 地址

### 问题：在 Jaeger UI 中看不到追踪数据

**解决方案**：
1. 检查应用是否启用了追踪（`trace.endpoint` 配置）
2. 检查采样率设置
3. 查看应用日志是否有错误
4. 在 Jaeger UI 中调整时间范围
5. 检查 Service 下拉菜单中是否有对应的服务名

### 问题：追踪数据丢失

**可能原因**：
1. 内存模式下容器重启会丢失数据
2. 采样率过低
3. 缓冲区溢出（高并发场景）

**解决方案**：
1. 使用 Elasticsearch 持久化存储
2. 调整采样策略
3. 增加 collector 实例数量

### 问题：Jaeger 占用过多内存

**解决方案**：
1. 调整内存限制：
```yaml
# docker-compose.yml 中的 jaeger 服务
environment:
  - MEMORY_MAX_TRACES=5000  # 减少内存中保存的追踪数
```

2. 使用持久化存储代替内存模式

3. 降低采样率

## 与 Prometheus 集成

Jaeger 可以暴露 Prometheus 格式的指标：

```yaml
# prometheus.yml
scrape_configs:
  - job_name: 'jaeger'
    static_configs:
      - targets: ['localhost:14269']
```

监控指标包括：
- `jaeger_collector_spans_received_total`: 接收的 span 总数
- `jaeger_collector_spans_rejected_total`: 拒绝的 span 总数
- `jaeger_collector_traces_received_total`: 接收的追踪总数

## 最佳实践

### 开发环境
- ✅ 使用 all-in-one 模式
- ✅ 100% 采样率
- ✅ 内存存储
- ✅ 启用详细日志

### 测试环境
- ✅ 使用 collector + query 分离
- ✅ 50-100% 采样率
- ✅ Elasticsearch 存储
- ✅ 配置数据保留策略

### 生产环境
- ✅ 高可用架构（多实例）
- ✅ 10-50% 采样率或速率限制
- ✅ Elasticsearch 集群
- ✅ 监控 Jaeger 本身
- ✅ 配置告警
- ✅ 定期审查追踪数据

## 相关资源

- [Jaeger 官方文档](https://www.jaegertracing.io/docs/)
- [OpenTelemetry 文档](https://opentelemetry.io/docs/)
- [项目追踪指南](../docs/tracing/JAEGER_TRACING_GUIDE.md)
- [快速开始指南](../docs/tracing/QUICK_START_TRACING.md)
- [追踪示例代码](../docs/examples/tracing_example.go)

## 支持

如有问题，请查看：
1. Jaeger UI 的错误信息
2. 应用日志
3. Jaeger 容器日志：`docker logs jaeger` 或 `./start-jaeger.sh logs`
4. 项目文档中的故障排查部分

## 启动所有监控服务

如果需要同时启动 Prometheus、Grafana 和 Jaeger：

```bash
cd monitoring
docker-compose up -d
```

访问：
- Prometheus: http://localhost:9090
- Grafana: http://localhost:3000 (admin/admin)
- Jaeger: http://localhost:16686