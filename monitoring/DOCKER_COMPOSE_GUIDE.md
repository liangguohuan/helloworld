# Docker Compose 整合说明

本文档说明 `monitoring/docker-compose.yml` 的整合方案和使用方法。

## 📋 整合概述

所有监控服务已整合到统一的 `docker-compose.yml` 文件中，包括：

- **Prometheus** - 指标收集和存储
- **Grafana** - 可视化仪表板
- **Jaeger** - 分布式追踪

## 🎯 设计原则

### 统一管理
- 一个配置文件管理所有监控服务
- 统一的网络配置（monitoring network）
- 统一的卷管理

### 灵活启动
- 可以启动全部服务：`docker-compose up -d`
- 可以只启动单个服务：`docker-compose up -d jaeger`
- 可以启动多个服务：`docker-compose up -d prometheus grafana`

### 环境适配
- 开发环境：使用内存存储，快速启动
- 生产环境：通过注释切换到 Elasticsearch 持久化

## 🚀 使用方式

### 启动所有监控服务

```bash
cd monitoring
docker-compose up -d
```

访问：
- Prometheus: http://localhost:9090
- Grafana: http://localhost:3000 (admin/admin)
- Jaeger: http://localhost:16686

### 只启动 Jaeger

```bash
cd monitoring
docker-compose up -d jaeger

# 或使用管理脚本
./start-jaeger.sh start

# 或使用 Make 命令
make jaeger-start
```

### 只启动 Prometheus + Grafana

```bash
cd monitoring
docker-compose up -d prometheus grafana
```

### 查看服务状态

```bash
docker-compose ps
```

### 查看日志

```bash
# 查看所有服务日志
docker-compose logs -f

# 查看 Jaeger 日志
docker-compose logs -f jaeger

# 查看 Prometheus 日志
docker-compose logs -f prometheus
```

### 停止服务

```bash
# 停止所有服务
docker-compose down

# 停止单个服务
docker-compose stop jaeger

# 停止并删除数据卷
docker-compose down -v
```

## 📊 服务配置

### Jaeger 配置

```yaml
jaeger:
  image: jaegertracing/all-in-one:latest
  environment:
    - COLLECTOR_OTLP_ENABLED=true          # 启用 OTLP
    - SPAN_STORAGE_TYPE=memory              # 内存存储（开发）
    - MEMORY_MAX_TRACES=10000               # 最多保留 10000 条追踪
  ports:
    - "16686:16686"  # UI
    - "4318:4318"    # OTLP HTTP（主要）
    - "4317:4317"    # OTLP gRPC
  volumes:
    - ./jaeger/sampling_strategies.json:/etc/jaeger/sampling_strategies.json
```

#### Jaeger 端口说明

| 端口 | 协议 | 用途 | 应用配置 |
|------|------|------|----------|
| 16686 | HTTP | Jaeger UI | 浏览器访问 |
| 4318 | HTTP | OTLP HTTP 接收器 | `trace.endpoint: localhost:4318` |
| 4317 | gRPC | OTLP gRPC 接收器 | 可选 |
| 14268 | HTTP | Jaeger Collector HTTP | 采样策略查询 |
| 14250 | gRPC | Jaeger Collector gRPC | Agent 连接 |
| 14269 | HTTP | 管理端口 | 健康检查、指标 |

### Prometheus 配置

```yaml
prometheus:
  image: prom/prometheus:latest
  ports:
    - "9090:9090"
  volumes:
    - ./prometheus/prometheus.yml:/etc/prometheus/prometheus.yml
    - prometheus_data:/prometheus
```

### Grafana 配置

```yaml
grafana:
  image: grafana/grafana:latest
  ports:
    - "3000:3000"
  environment:
    - GF_SECURITY_ADMIN_USER=admin
    - GF_SECURITY_ADMIN_PASSWORD=admin
  volumes:
    - ./grafana/provisioning:/etc/grafana/provisioning
    - grafana_data:/var/lib/grafana
```

## 🔧 生产环境配置

### 使用 Elasticsearch 持久化 Jaeger 数据

1. 编辑 `docker-compose.yml`，取消以下服务的注释：
   - `elasticsearch`
   - `jaeger-collector`
   - `jaeger-query`
   - `elasticsearch_data` volume

2. 注释掉原来的 `jaeger` 服务

3. 启动服务：

```bash
cd monitoring

# 启动 Elasticsearch
docker-compose up -d elasticsearch

# 等待 Elasticsearch 就绪
sleep 30

# 启动 Jaeger 服务
docker-compose up -d jaeger-collector jaeger-query
```

4. 验证：
```bash
curl http://localhost:9200/_cluster/health
```

### 生产环境建议

**Jaeger**:
- 使用 Elasticsearch 持久化存储
- 配置数据保留策略（7-30 天）
- 调整采样率（10-50%）
- 配置资源限制

**Prometheus**:
- 配置远程存储
- 设置数据保留时间
- 配置告警规则

**Grafana**:
- 使用外部数据库
- 配置 LDAP/OAuth 认证
- 备份仪表板配置

## 🌐 网络配置

所有服务在同一个 `monitoring` 网络中：

```yaml
networks:
  monitoring:
    driver: bridge
```

优势：
- 服务间可以通过服务名互相访问
- 与外部网络隔离，提高安全性
- 便于服务发现

示例：在 Prometheus 中抓取 Jaeger 指标
```yaml
# prometheus.yml
scrape_configs:
  - job_name: 'jaeger'
    static_configs:
      - targets: ['jaeger:14269']  # 使用服务名
```

## 💾 数据持久化

### 数据卷

```yaml
volumes:
  prometheus_data:     # Prometheus 数据
  grafana_data:        # Grafana 配置和仪表板
  # elasticsearch_data:  # Elasticsearch 数据（生产环境）
```

### 备份数据

```bash
# 备份 Prometheus 数据
docker run --rm -v monitoring_prometheus_data:/data -v $(pwd):/backup alpine tar czf /backup/prometheus-backup.tar.gz /data

# 备份 Grafana 数据
docker run --rm -v monitoring_grafana_data:/data -v $(pwd):/backup alpine tar czf /backup/grafana-backup.tar.gz /data
```

### 恢复数据

```bash
# 恢复 Prometheus 数据
docker run --rm -v monitoring_prometheus_data:/data -v $(pwd):/backup alpine tar xzf /backup/prometheus-backup.tar.gz -C /

# 恢复 Grafana 数据
docker run --rm -v monitoring_grafana_data:/data -v $(pwd):/backup alpine tar xzf /backup/grafana-backup.tar.gz -C /
```

## 🔍 故障排查

### 问题 1: 端口冲突

```bash
# 查看端口占用
lsof -i :16686
lsof -i :4318
lsof -i :9090
lsof -i :3000

# 修改 docker-compose.yml 中的端口映射
ports:
  - "26686:16686"  # 使用其他端口
```

### 问题 2: 服务启动失败

```bash
# 查看日志
docker-compose logs jaeger

# 检查配置文件
docker-compose config

# 重新创建容器
docker-compose up -d --force-recreate jaeger
```

### 问题 3: 数据丢失

- Jaeger 使用内存存储，容器重启会丢失数据
- 解决：切换到 Elasticsearch 持久化

### 问题 4: 网络问题

```bash
# 检查网络
docker network ls | grep monitoring

# 重新创建网络
docker-compose down
docker-compose up -d
```

## 📚 相关文档

- [Jaeger 追踪指南](../docs/tracing/JAEGER_TRACING_GUIDE.md)
- [快速开始](../docs/tracing/QUICK_START_TRACING.md)
- [监控设置详细说明](./README.md)
- [追踪集成总结](../docs/tracing/TRACING_INTEGRATION_SUMMARY.md)

## 🎯 最佳实践

### 开发环境
```bash
# 只启动需要的服务
docker-compose up -d jaeger

# 开发完成后停止
docker-compose stop jaeger
```

### 测试环境
```bash
# 启动所有监控服务
docker-compose up -d

# 配置适当的采样率
# 编辑 jaeger/sampling_strategies.json
```

### 生产环境
```bash
# 使用 Elasticsearch 持久化
# 取消 docker-compose.yml 中相关服务的注释

# 配置资源限制
# 添加 deploy 配置
```

## 🔄 迁移说明

### 从 docker-compose.jaeger.yaml 迁移

之前的 `docker-compose.jaeger.yaml` 已合并到 `docker-compose.yml`：

**旧方式**:
```bash
docker-compose -f docker-compose.jaeger.yaml up -d
```

**新方式**:
```bash
# 只启动 Jaeger
docker-compose up -d jaeger

# 或使用脚本
./start-jaeger.sh start
```

所有功能保持不变，但现在可以更灵活地管理所有监控服务。

## 💡 提示

1. **首次启动** - 建议按顺序启动：
   ```bash
   docker-compose up -d prometheus
   docker-compose up -d grafana
   docker-compose up -d jaeger
   ```

2. **健康检查** - 所有服务都配置了健康检查，可以通过以下命令查看：
   ```bash
   docker-compose ps
   ```

3. **日志查看** - 使用 `-f` 参数实时查看日志：
   ```bash
   docker-compose logs -f jaeger
   ```

4. **资源监控** - 查看容器资源使用：
   ```bash
   docker stats jaeger prometheus grafana
   ```

---

**更新日期**: 2024-01-08  
**版本**: v2.0.0 - 整合所有监控服务到统一配置