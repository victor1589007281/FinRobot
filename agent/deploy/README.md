# FinRobot Agent 部署指南

## 📋 目录

- [快速开始](#快速开始)
- [Docker 部署](#docker-部署)
- [Kubernetes 部署](#kubernetes-部署)
- [配置说明](#配置说明)
- [监控与运维](#监控与运维)

---

## 🚀 快速开始

### 环境要求

- Go 1.22+
- Docker 24.0+
- Kubernetes 1.28+ (可选)
- kubectl & kustomize (K8S 部署)

### 本地运行

```bash
# 克隆仓库
cd FinRobot/agent

# 安装依赖
make deps

# 运行测试
make test

# 构建
make build

# 运行
./bin/finrobot --help
```

---

## 🐳 Docker 部署

### 构建镜像

```bash
# 构建 Docker 镜像
make docker-build

# 或手动构建
docker build -t finrobot/agent:latest .
```

### 运行容器

```bash
# 设置环境变量
export OPENAI_API_KEY="your-key"
export FINNHUB_API_KEY="your-key"
export FMP_API_KEY="your-key"

# 运行容器
docker run --rm -it \
  -e OPENAI_API_KEY=$OPENAI_API_KEY \
  -e FINNHUB_API_KEY=$FINNHUB_API_KEY \
  -e FMP_API_KEY=$FMP_API_KEY \
  -v $(pwd)/output:/app/output \
  finrobot/agent:latest forecast --ticker AAPL
```

### Docker Compose 示例

```yaml
version: '3.8'
services:
  finrobot:
    image: finrobot/agent:latest
    environment:
      - OPENAI_API_KEY=${OPENAI_API_KEY}
      - FINNHUB_API_KEY=${FINNHUB_API_KEY}
      - FMP_API_KEY=${FMP_API_KEY}
    volumes:
      - ./config.yaml:/app/config.yaml:ro
      - ./output:/app/output
      - ./reports:/app/reports
    command: ["forecast", "--ticker", "MSFT"]
```

---

## ☸️ Kubernetes 部署

### 架构图

```mermaid
graph TB
    subgraph "**Kubernetes Cluster**"
        subgraph "**finrobot namespace**"
            SA[**ServiceAccount**]
            CM[**ConfigMap**]
            SEC[**Secret**]
            DEP[**Deployment**]
            HPA[**HPA**]
            PDB[**PDB**]
            CJ1[**CronJob: Daily Forecast**]
            CJ2[**CronJob: Weekly Report**]
        end
    end
    
    DEP --> SA
    DEP --> CM
    DEP --> SEC
    HPA --> DEP
    PDB --> DEP
    CJ1 --> SA
    CJ1 --> CM
    CJ1 --> SEC
    CJ2 --> SA
    CJ2 --> CM
    CJ2 --> SEC
    
    style SA fill:#e1f5ff,stroke:#333,stroke-width:2px,color:#000
    style CM fill:#e1ffe1,stroke:#333,stroke-width:2px,color:#000
    style SEC fill:#ffe1e1,stroke:#333,stroke-width:2px,color:#000
    style DEP fill:#fff3e1,stroke:#333,stroke-width:2px,color:#000
    style HPA fill:#f5e1ff,stroke:#333,stroke-width:2px,color:#000
    style PDB fill:#fffacd,stroke:#333,stroke-width:2px,color:#000
    style CJ1 fill:#ffd7d7,stroke:#333,stroke-width:2px,color:#000
    style CJ2 fill:#e8e1ff,stroke:#333,stroke-width:2px,color:#000
```

### 部署步骤

#### 1. 准备 Secret

首先修改 `kubernetes/secret.yaml` 中的 API 密钥：

```bash
# 编辑 secret.yaml 或使用 kubectl 创建
kubectl create secret generic finrobot-secrets \
  --namespace finrobot \
  --from-literal=OPENAI_API_KEY="your-openai-key" \
  --from-literal=FINNHUB_API_KEY="your-finnhub-key" \
  --from-literal=FMP_API_KEY="your-fmp-key" \
  --from-literal=SEC_API_KEY="your-sec-key"
```

#### 2. 使用 Kustomize 部署

```bash
# 查看将要部署的资源
kubectl kustomize deploy/kubernetes/

# 部署
kubectl apply -k deploy/kubernetes/

# 或使用 make
make k8s-deploy
```

#### 3. 验证部署

```bash
# 查看所有资源
kubectl get all -n finrobot

# 查看 Pod 状态
kubectl get pods -n finrobot

# 查看日志
kubectl logs -f -n finrobot -l app.kubernetes.io/name=finrobot
```

### 资源清单

| 文件 | 资源类型 | 描述 |
|------|---------|------|
| `namespace.yaml` | Namespace | 创建 finrobot 命名空间 |
| `serviceaccount.yaml` | ServiceAccount, Role, RoleBinding | 服务账户与权限 |
| `configmap.yaml` | ConfigMap | 应用配置 |
| `secret.yaml` | Secret | API 密钥（需要替换） |
| `deployment.yaml` | Deployment | 主应用部署 |
| `cronjob.yaml` | CronJob | 定时任务（每日预测、每周报告） |
| `hpa.yaml` | HorizontalPodAutoscaler | 自动扩缩容 |
| `pdb.yaml` | PodDisruptionBudget | Pod 中断预算 |

### 定时任务说明

| CronJob | 调度时间 | 功能 |
|---------|---------|------|
| `finrobot-daily-forecast` | 周一至周五 08:00 (ET) | 每日股票预测 |
| `finrobot-weekly-report` | 周日 06:00 (ET) | 每周分析报告 |

---

## ⚙️ 配置说明

### 环境变量

| 变量 | 必需 | 描述 |
|------|------|------|
| `OPENAI_API_KEY` | ✅ | OpenAI API 密钥 |
| `FINNHUB_API_KEY` | ❌ | FinnHub API 密钥 |
| `FMP_API_KEY` | ❌ | Financial Modeling Prep 密钥 |
| `SEC_API_KEY` | ❌ | SEC 数据 API 密钥 |

### 配置文件

```yaml
# config.yaml
llm:
  provider: openai
  model: gpt-4o
  base_url: https://api.openai.com/v1
  timeout: 120
  temperature: 0.5

agent:
  default: Expert_Investor
  max_turns: 50
  human_input_mode: NEVER

output:
  work_dir: /app/output
  report_dir: /app/reports
```

---

## 📊 监控与运维

### 资源限制

| 资源 | 请求 | 限制 |
|------|------|------|
| CPU | 100m | 500m |
| 内存 | 256Mi | 1Gi |

### HPA 配置

- **最小副本**: 1
- **最大副本**: 5
- **CPU 阈值**: 70%
- **内存阈值**: 80%

### 健康检查

- **存活探针**: 30秒间隔
- **就绪探针**: 10秒间隔

### 常用运维命令

```bash
# 查看日志
make k8s-logs

# 手动触发 CronJob
kubectl create job --from=cronjob/finrobot-daily-forecast manual-forecast -n finrobot

# 扩缩容
kubectl scale deployment finrobot --replicas=3 -n finrobot

# 删除部署
make k8s-delete
```

---

## 🔐 安全最佳实践

1. **使用 External Secrets Operator** 或 **Sealed Secrets** 管理敏感信息
2. **启用 NetworkPolicy** 限制 Pod 间通信
3. **定期更新镜像** 修复安全漏洞
4. **使用非 root 用户** 运行容器（已配置）
5. **只读根文件系统**（已配置）

---

## 📝 故障排查

### Pod 无法启动

```bash
# 查看 Pod 详情
kubectl describe pod <pod-name> -n finrobot

# 查看事件
kubectl get events -n finrobot --sort-by='.lastTimestamp'
```

### API 调用失败

```bash
# 检查 Secret 是否正确
kubectl get secret finrobot-secrets -n finrobot -o yaml

# 进入容器调试
kubectl exec -it <pod-name> -n finrobot -- /bin/sh
```

### 性能问题

```bash
# 查看资源使用
kubectl top pods -n finrobot

# 查看 HPA 状态
kubectl get hpa -n finrobot
```
