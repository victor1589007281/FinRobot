# FinRobot - Golang + Eino Edition

> 使用 CloudWeGo Eino 框架和 Golang 实现的金融 AI Agent 平台

## 📖 简介

这是 [FinRobot](https://github.com/AI4Finance-Foundation/FinRobot) 项目的 Golang 版本，使用字节跳动开源的 [Eino](https://github.com/cloudwego/eino) 框架实现 AI Agent 功能。

## 🏗️ 架构

```
┌─────────────────────────────────────────────────────────────────┐
│                         FinRobot Agent                           │
├─────────────────────────────────────────────────────────────────┤
│  CLI Layer                                                       │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────────────┐│
│  │ forecast │ │ report   │ │ analyze  │ │ chat                 ││
│  └──────────┘ └──────────┘ └──────────┘ └──────────────────────┘│
├─────────────────────────────────────────────────────────────────┤
│  Agent Workflow Layer                                            │
│  ┌────────────────────┐ ┌────────────────────────────────────┐  │
│  │ SingleAssistant    │ │ MultiAssistant                     │  │
│  │ - SingleAssistant  │ │ - MultiAssistant                   │  │
│  │ - SingleAssistantRAG│ │ - MultiAssistantWithLeader        │  │
│  └────────────────────┘ └────────────────────────────────────┘  │
├─────────────────────────────────────────────────────────────────┤
│  Agent Library                                                   │
│  ┌────────────┐ ┌────────────┐ ┌────────────┐ ┌────────────┐   │
│  │Market      │ │Expert      │ │Financial   │ │Data        │   │
│  │Analyst     │ │Investor    │ │Analyst     │ │Analyst     │   │
│  └────────────┘ └────────────┘ └────────────┘ └────────────┘   │
├─────────────────────────────────────────────────────────────────┤
│  Tools Layer                                                     │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────────────┐│
│  │FinnHub   │ │YFinance  │ │FMP       │ │SEC Filings           ││
│  │API       │ │API       │ │API       │ │                      ││
│  └──────────┘ └──────────┘ └──────────┘ └──────────────────────┘│
├─────────────────────────────────────────────────────────────────┤
│  Functional Layer                                                │
│  ┌──────────┐ ┌──────────┐ ┌──────────┐ ┌──────────────────────┐│
│  │Report    │ │Chart     │ │PDF       │ │Text                  ││
│  │Analysis  │ │Utils     │ │Report    │ │Utils                 ││
│  └──────────┘ └──────────┘ └──────────┘ └──────────────────────┘│
├─────────────────────────────────────────────────────────────────┤
│  LLM Layer (Eino)                                                │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │ OpenAI ChatModel                                           │ │
│  └────────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

## 🚀 快速开始

### 环境要求

- Go 1.22+
- OpenAI API Key
- FinnHub API Key (可选)
- FMP API Key (可选)

### 安装

```bash
cd agent
go mod tidy
```

### 设置环境变量

```bash
export OPENAI_API_KEY=your_openai_api_key
export FINNHUB_API_KEY=your_finnhub_api_key  # 可选
export FMP_API_KEY=your_fmp_api_key          # 可选
```

### 运行

```bash
# 构建
go build -o finrobot ./cmd/main.go

# 市场预测
./finrobot forecast --ticker NVDA --date 2024-05-10

# 生成研究报告
./finrobot report --ticker MSFT --year 2023 --output ./reports

# 财务分析
./finrobot analyze --ticker AAPL --type summary

# 交互式聊天
./finrobot chat --agent Market_Analyst

# 查看帮助
./finrobot --help
```

## 📁 项目结构

```
agent/
├── cmd/
│   └── main.go                     # CLI 入口
├── internal/
│   ├── agents/                     # Agent 实现
│   │   ├── finrobot.go             # 核心 FinRobot Agent
│   │   ├── library.go              # Agent 库定义
│   │   ├── prompts.go              # 系统提示词
│   │   └── workflow/               # 工作流
│   │       ├── single.go           # SingleAssistant
│   │       └── multi.go            # MultiAssistant
│   ├── datasource/                 # 数据源适配器
│   │   ├── interface.go            # 数据源接口
│   │   ├── finnhub.go              # FinnHub API
│   │   ├── yfinance.go             # YFinance API
│   │   ├── fmp.go                  # Financial Modeling Prep
│   │   └── sec.go                  # SEC Filings
│   ├── functional/                 # 功能模块
│   │   ├── analyzer.go             # 报表分析工具
│   │   ├── charting.go             # 图表生成
│   │   └── reportlab.go            # PDF 报告生成
│   ├── tools/                      # Eino Tool 注册
│   │   ├── interface.go            # 工具接口
│   │   └── datasource_tools.go     # 数据源工具
│   ├── llm/                        # LLM 封装
│   │   ├── client.go               # LLM 客户端接口
│   │   └── openai.go               # OpenAI 适配
│   └── config/                     # 配置管理
│       └── config.go
├── go.mod
├── go.sum
└── README.md
```

## ⚙️ 配置

### 配置文件 (config.yaml)

```yaml
llm:
  provider: openai
  model: gpt-4o
  api_key: ${OPENAI_API_KEY}
  base_url: https://api.openai.com/v1
  timeout: 120
  temperature: 0.5

api_keys:
  finnhub: ${FINNHUB_API_KEY}
  fmp: ${FMP_API_KEY}
  sec: ${SEC_API_KEY}

agent:
  default: Expert_Investor
  max_turns: 50
  human_input_mode: NEVER

output:
  work_dir: ./output
  report_dir: ./reports
```

### 环境变量

| 变量 | 说明 | 必需 |
|------|------|------|
| `OPENAI_API_KEY` | OpenAI API Key | ✅ |
| `FINNHUB_API_KEY` | FinnHub API Key | ❌ |
| `FMP_API_KEY` | Financial Modeling Prep API Key | ❌ |
| `SEC_API_KEY` | SEC API Key | ❌ |

## 📊 功能说明

### 1. 市场预测 (forecast)

使用 Market Analyst Agent 分析公司新闻、财务数据，预测股价走势。

```bash
finrobot forecast --ticker NVDA --date 2024-05-10
```

输出示例：
- 正面发展因素 (2-4 条)
- 潜在担忧因素 (2-4 条)
- 下周股价预测 (涨跌幅度)
- 分析支持摘要

### 2. 研究报告 (report)

使用 Expert Investor Agent 生成专业的股权研究报告。

```bash
finrobot report --ticker MSFT --year 2023 --output ./reports
```

报告包含：
- 公司概述
- 市场定位
- 财务分析 (收入表、资产负债表、现金流)
- 风险评估
- 竞争对手分析

### 3. 财务分析 (analyze)

执行特定类型的财务分析。

```bash
# 公司概述
finrobot analyze --ticker AAPL --type summary

# 收入表分析
finrobot analyze --ticker AAPL --type income

# 资产负债表分析
finrobot analyze --ticker AAPL --type balance

# 现金流分析
finrobot analyze --ticker AAPL --type cashflow

# 风险评估
finrobot analyze --ticker AAPL --type risk
```

### 4. 交互式聊天 (chat)

与 FinRobot Agent 进行交互式对话。

```bash
finrobot chat --agent Market_Analyst
```

可用 Agent:
- `Market_Analyst` - 市场分析师
- `Expert_Investor` - 专家投资者
- `Financial_Analyst` - 财务分析师
- `Data_Analyst` - 数据分析师

## 🔧 API 使用示例

```go
package main

import (
    "context"
    "fmt"

    "github.com/AI4Finance-Foundation/FinRobot/agent/internal/agents/workflow"
    "github.com/AI4Finance-Foundation/FinRobot/agent/internal/llm"
    "github.com/AI4Finance-Foundation/FinRobot/agent/internal/tools"
)

func main() {
    ctx := context.Background()

    // 创建工具
    dsTools := tools.NewDataSourceTools("FINNHUB_KEY", "FMP_KEY")
    registry := tools.NewRegistry()
    dsTools.RegisterAll(registry)

    // 创建 Agent
    assistant, _ := workflow.NewSingleAssistant(&workflow.SingleAssistantConfig{
        AgentName: "Market_Analyst",
        LLMConfig: &llm.Config{
            Provider: "openai",
            Model:    "gpt-4o",
            APIKey:   "YOUR_OPENAI_KEY",
        },
        Tools: registry.GetAll(),
    })

    // 执行分析
    response, _ := assistant.Chat(ctx, "Analyze NVDA stock for potential investment")
    fmt.Println(response)
}
```

## 🧪 测试

### 运行单元测试

```bash
# 运行所有单元测试
make test

# 或直接使用 go test
go test -v ./internal/...
```

### 运行带覆盖率的测试

```bash
make test-coverage

# 查看覆盖率报告
open coverage/coverage.html
```

### 运行集成测试

集成测试需要有效的 API 密钥：

```bash
# 设置环境变量
export OPENAI_API_KEY=your-key
export FINNHUB_API_KEY=your-key
export FMP_API_KEY=your-key

# 运行集成测试
make test-integration
```

## 🔍 代码检查

```bash
# 运行 linter
make lint

# 自动修复 lint 问题
make lint-fix

# 格式化代码
make fmt

# 运行 go vet
make vet
```

## 🐳 Docker 部署

```bash
# 构建 Docker 镜像
make docker-build

# 运行容器
make docker-run

# 推送镜像
make docker-push
```

## ☸️ Kubernetes 部署

详细部署指南请参考 [deploy/README.md](deploy/README.md)

```bash
# 部署到 K8S
make k8s-deploy

# 查看日志
make k8s-logs

# 删除部署
make k8s-delete
```

### K8S 资源清单

| 资源 | 描述 |
|------|------|
| Namespace | finrobot 命名空间 |
| ServiceAccount | 服务账户与 RBAC |
| ConfigMap | 应用配置 |
| Secret | API 密钥 |
| Deployment | 主应用部署 |
| CronJob | 定时任务 (每日预测/每周报告) |
| HPA | 自动扩缩容 |
| PDB | Pod 中断预算 |

## 🔄 CI/CD

本项目使用 GitHub Actions 进行 CI/CD:

- **Lint**: golangci-lint 代码检查
- **Test**: 单元测试 + 覆盖率
- **Build**: 多平台构建 (Linux/macOS/Windows)
- **Docker**: 镜像构建和推送
- **Security**: 漏洞扫描 (govulncheck, gosec, trivy)
- **Release**: 自动发布

## 📚 参考

- [原版 FinRobot (Python)](https://github.com/AI4Finance-Foundation/FinRobot)
- [Eino Framework](https://github.com/cloudwego/eino)
- [FinRobot 白皮书](https://arxiv.org/abs/2405.14767)

## 📄 License

Apache License 2.0

## ⚠️ 免责声明

本项目仅供学习和研究目的。生成的金融分析报告不构成投资建议，在进行任何投资决策前，请咨询专业的金融顾问。
