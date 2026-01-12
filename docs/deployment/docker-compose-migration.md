# Docker Compose 配置整合说明

## 📋 变更概述

已将独立的 `docker-compose.jaeger.yaml` 整合到统一的 `docker-compose.yml` 中。

### 删除的文件
- ❌ `monitoring/docker-compose.jaeger.yaml`

### 修改的文件
- ✅ `monitoring/docker-compose.yml` - 整合 Jaeger 配置
- ✅ `monitoring/start-jaeger.sh` - 更新使用统一配置
- ✅ `monitoring/README.md` - 更新文档说明

### 新增的文件
- ✅ `monitoring/DOCKER_COMPOSE_GUIDE.md` - 详细使用指南

## 🔄 使用方式变更

### 旧方式（已废弃）
```bash
cd monitoring
docker-compose -f docker-compose.jaeger.yaml up -d
docker-compose -f docker-compose.jaeger.yaml down
```

### 新方式（推荐）

#### 1. 只启动 Jaeger
```bash
cd monitoring

# 方式 1: 使用 docker-compose（推荐）
docker-compose up -d jaeger

# 方式 2: 使用管理脚本
./start-jaeger.sh start

# 方式 3: 使用 Make 命令
make jaeger-start
```

#### 2. 启动所有监控服务
```bash
cd monitoring
docker-compose up -d

# 将启动：
# - Prometheus (http://localhost:9090)
# - Grafana (http://localhost:3000)
# - Jaeger (http://localhost:16686)
```

#### 3. 启动部分服务
```bash
cd monitoring

# 只启动 Prometheus 和 Grafana
docker-compose up -d prometheus grafana

# 只启动 Jaeger 和 Prometheus
docker-compose up -d jaeger prometheus
```

## ✅ 功能对比

| 功能 | 旧方式 | 新方式 | 说明 |
|------|--------|--------|------|
| 启动 Jaeger | `docker-compose -f docker-compose.jaeger.yaml up -d` | `docker-compose up -d jaeger` | ✅ 更简洁 |
| 停止 Jaeger | `docker-compose -f docker-compose.jaeger.yaml down` | `docker-compose stop jaeger` | ✅ 不影响其他服务 |
| 查看日志 | `docker-compose -f docker-compose.jaeger.yaml logs` | `docker-compose logs jaeger` | ✅ 更简洁 |
| 配置文件 | 单独的 jaeger yaml | 统一的 docker-compose.yml | ✅ 统一管理 |
| 网络配置 | 独立网络 | monitoring 统一网络 | ✅ 服务互联 |
| 启动所有服务 | 需要分别启动 | `docker-compose up -d` | ✅ 一键启动 |

## 🎯 优势

### 1. 统一管理
- 所有监控服务在一个配置文件中
- 便于版本控制和维护
- 减少配置文件数量

### 2. 灵活启动
- 可以选择启动单个或多个服务
- 互不干扰
- 按需启动，节省资源

### 3. 服务互联
- 统一的 monitoring 网络
- 服务间可以通过服务名互相访问
- 便于配置服务发现

### 4. 简化命令
- 不需要 `-f` 参数指定文件
- 命令更简短
- 更符合 Docker Compose 标准用法

## 📊 配置对比

### Jaeger 配置（保持不变）

所有 Jaeger 配置功能完全保留：
- ✅ OTLP 支持
- ✅ 采样策略配置
- ✅ 健康检查
- ✅ 所有端口映射
- ✅ Elasticsearch 持久化支持（可选）

### 新增功能

- ✅ 与 Prometheus 和 Grafana 共享网络
- ✅ 可以在 Prometheus 中抓取 Jaeger 指标
- ✅ 可以在 Grafana 中展示 Jaeger 数据

## 🚀 快速验证

### 验证整合成功

```bash
cd monitoring

# 1. 启动 Jaeger
docker-compose up -d jaeger

# 2. 检查状态
docker-compose ps

# 应该看到：
# NAME      IMAGE                                PORTS
# jaeger    jaegertracing/all-in-one:latest      ...16686->16686, 4318->4318...

# 3. 访问 Jaeger UI
open http://localhost:16686

# 4. 停止
docker-compose stop jaeger
```

### 验证旧脚本兼容性

```bash
cd monitoring

# 管理脚本已更新，使用方式不变
./start-jaeger.sh start
./start-jaeger.sh status
./start-jaeger.sh open
./start-jaeger.sh stop
```

### 验证 Make 命令

```bash
# Make 命令使用方式不变
make jaeger-start
make jaeger-status
make jaeger-open
make jaeger-stop
```

## 📚 更新的文档

所有相关文档已更新，无需担心文档过期：

- ✅ `monitoring/README.md`
- ✅ `monitoring/DOCKER_COMPOSE_GUIDE.md` (新增)
- ✅ `docs/tracing/JAEGER_TRACING_GUIDE.md`
- ✅ `docs/tracing/QUICK_START_TRACING.md`
- ✅ `docs/tracing/TRACING_INTEGRATION_SUMMARY.md`
- ✅ `docs/tracing/TRACING_IMPLEMENTATION.md`
- ✅ `docs/tracing/VERIFICATION_CHECKLIST.md`

## 🔍 故障排查

### 如果遇到问题

1. **端口冲突**
```bash
# 检查端口占用
lsof -i :16686

# 停止旧的 Jaeger 容器
docker stop jaeger
docker rm jaeger
```

2. **配置文件位置错误**
```bash
# 确保在 monitoring 目录
cd monitoring
pwd  # 应该显示 .../helloworld/monitoring

# 验证配置文件
ls -la docker-compose.yml
```

3. **网络问题**
```bash
# 重新创建网络
docker-compose down
docker-compose up -d jaeger
```

## 💡 最佳实践

### 开发环境
```bash
# 只启动需要的服务
docker-compose up -d jaeger

# 完成后停止
docker-compose stop jaeger
```

### 测试环境
```bash
# 启动所有监控服务
docker-compose up -d

# 配置采样率
vim jaeger/sampling_strategies.json
docker-compose restart jaeger
```

### 生产环境
```bash
# 使用 Elasticsearch 持久化
# 编辑 docker-compose.yml，取消相关服务注释
vim docker-compose.yml

# 启动
docker-compose up -d elasticsearch
sleep 30
docker-compose up -d jaeger-collector jaeger-query
```

## 📝 迁移检查清单

- [x] 删除旧的 docker-compose.jaeger.yaml
- [x] 整合配置到 docker-compose.yml
- [x] 更新 start-jaeger.sh 脚本
- [x] 更新所有相关文档
- [x] 测试新的启动方式
- [x] 验证所有功能正常
- [x] 提交代码到 Git

## 🎉 总结

整合完成！现在你可以：

✅ 使用更简洁的命令启动 Jaeger  
✅ 统一管理所有监控服务  
✅ 灵活选择启动哪些服务  
✅ 享受更好的服务互联  

所有旧的使用方式（脚本、Make 命令）继续有效，但底层已切换到统一配置。

---

**迁移日期**: 2024-01-08  
**状态**: ✅ 完成并提交
