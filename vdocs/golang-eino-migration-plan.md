# FinRobot Golang + Eino 框架迁移计划

> 基于 CloudWeGo Eino 框架，使用 Golang 完整复制 FinRobot 功能

## 📋 项目概述

### 目标
将 Python 版 FinRobot 金融 AI Agent 平台完整迁移到 Golang，使用字节跳动 CloudWeGo 开源的 Eino 框架实现。

### 输出目录
```
TradingAgents/agent/finrobot/
```

---

## 🏗️ FinRobot 原始架构分析

```mermaid
graph TB
    subgraph "**Agent 层**"
        A[**FinRobot Agent**]
        B[**SingleAssistant**]
        C[**MultiAssistant**]
        D[**RAG Agent**]
    end
    
    subgraph "**数据源层**"
        E[**FinnHub API**]
        F[**YFinance API**]
        G[**FMP API**]
        H[**SEC Filings**]
    end
    
    subgraph "**功能层**"
        I[**报表分析**]
        J[**图表生成**]
        K[**PDF 报告**]
        L[**回测引擎**]
    end
    
    A --> B
    A --> C
    A --> D
    B --> E
    B --> F
    B --> G
    B --> H
    B --> I
    B --> J
    B --> K
    B --> L
    
    style A fill:#ffe1e1,stroke:#333,stroke-width:2px,color:#000
    style B fill:#e1ffe1,stroke:#333,stroke-width:2px,color:#000
    style C fill:#e1f5ff,stroke:#333,stroke-width:2px,color:#000
    style D fill:#fff3e1,stroke:#333,stroke-width:2px,color:#000
    style E fill:#f5e1ff,stroke:#333,stroke-width:2px,color:#000
    style F fill:#f5e1ff,stroke:#333,stroke-width:2px,color:#000
    style G fill:#f5e1ff,stroke:#333,stroke-width:2px,color:#000
    style H fill:#f5e1ff,stroke:#333,stroke-width:2px,color:#000
```

---

## 🔧 Eino 框架核心概念映射

| FinRobot (Python/AutoGen) | Eino (Golang) | 说明 |
|---------------------------|---------------|------|
| `AssistantAgent` | `ChatModelAgent` | 核心 Agent 实现 |
| `UserProxyAgent` | `Runner` | 执行器 |
| `register_function` | `InferTool` / `NewTool` | 工具注册 |
| `GroupChat` | `SubAgents` | 多 Agent 组合 |
| `nested_chats` | `Sequential` / `Parallel` | 工作流编排 |
| `llm_config` | `ChatModel` | LLM 配置 |

---

## 📁 目标目录结构

```
TradingAgents/agent/finrobot/
├── cmd/
│   └── main.go                     # CLI 入口
├── internal/
│   ├── agents/                     # Agent 实现
│   │   ├── finrobot.go             # 核心 FinRobot Agent
│   │   ├── library.go              # Agent 库定义
│   │   ├── prompts.go              # 系统提示词
│   │   └── workflow/               # 工作流
│   │       ├── single.go           # SingleAssistant
│   │       ├── single_rag.go       # SingleAssistantRAG
│   │       ├── single_shadow.go    # SingleAssistantShadow
│   │       ├── multi.go            # MultiAssistant
│   │       └── multi_leader.go     # MultiAssistantWithLeader
│   ├── datasource/                 # 数据源适配器
│   │   ├── interface.go            # 数据源接口
│   │   ├── finnhub.go              # FinnHub API
│   │   ├── yfinance.go             # YFinance API
│   │   ├── fmp.go                  # Financial Modeling Prep
│   │   ├── sec.go                  # SEC Filings
│   │   └── reddit.go               # Reddit 数据
│   ├── functional/                 # 功能模块
│   │   ├── analyzer.go             # 报表分析工具
│   │   ├── charting.go             # 图表生成
│   │   ├── reportlab.go            # PDF 报告生成
│   │   ├── quantitative.go         # 量化分析
│   │   ├── text.go                 # 文本处理
│   │   └── rag.go                  # RAG 功能
│   ├── tools/                      # Eino Tool 注册
│   │   ├── registry.go             # 工具注册中心
│   │   ├── datasource_tools.go     # 数据源工具
│   │   └── analysis_tools.go       # 分析工具
│   ├── llm/                        # LLM 封装
│   │   ├── client.go               # 通用 LLM 客户端
│   │   └── openai.go               # OpenAI 适配
│   └── config/                     # 配置管理
│       └── config.go
├── pkg/                            # 公共包
│   └── utils/
│       └── utils.go
├── go.mod
├── go.sum
└── README.md
```

---

## 📝 功能模块详细分解

### 1. Agent 层 (Priority: P0)

#### 1.1 核心 Agent 定义
- [ ] **FinRobot Agent 基类** - 基于 Eino ChatModelAgent
- [ ] **Agent Library** - 预定义 Agent 配置库
  - Market_Analyst
  - Expert_Investor
  - Financial_Analyst
  - Data_Analyst
  - Software_Developer

#### 1.2 工作流模式
- [ ] **SingleAssistant** - 单 Agent 对话
- [ ] **SingleAssistantRAG** - 带检索增强的单 Agent
- [ ] **SingleAssistantShadow** - 影子 Agent（用于指令解析）
- [ ] **MultiAssistant** - 多 Agent 群聊
- [ ] **MultiAssistantWithLeader** - 带领导者的多 Agent

### 2. 数据源层 (Priority: P0)

#### 2.1 FinnHub 集成
- [ ] `GetCompanyProfile(symbol)` - 获取公司简介
- [ ] `GetCompanyNews(symbol, start, end)` - 获取公司新闻
- [ ] `GetBasicFinancials(symbol)` - 获取基本财务数据
- [ ] `GetBasicFinancialsHistory(symbol, freq, start, end)` - 历史财务数据

#### 2.2 YFinance 集成
- [ ] `GetStockData(symbol, start, end)` - 股票价格数据
- [ ] `GetStockInfo(symbol)` - 股票基本信息
- [ ] `GetCompanyInfo(symbol)` - 公司信息
- [ ] `GetIncomeStmt(symbol)` - 利润表
- [ ] `GetBalanceSheet(symbol)` - 资产负债表
- [ ] `GetCashFlow(symbol)` - 现金流量表
- [ ] `GetAnalystRecommendations(symbol)` - 分析师建议

#### 2.3 FMP (Financial Modeling Prep) 集成
- [ ] `GetSECReport(symbol, year)` - SEC 报告
- [ ] `GetFinancialMetrics(symbol, years)` - 财务指标
- [ ] `GetCompetitorMetrics(symbol, competitors)` - 竞对分析
- [ ] `GetHistoricalMarketCap(symbol, date)` - 历史市值
- [ ] `GetTargetPrice(symbol)` - 目标价格

#### 2.4 SEC Filings 集成
- [ ] `Get10KSection(symbol, year, section)` - 获取 10-K 报告章节
- [ ] `ParseSECFiling(url)` - 解析 SEC 文件

### 3. 功能层 (Priority: P1)

#### 3.1 报表分析工具 (ReportAnalysisUtils)
- [ ] `AnalyzeIncomeStmt()` - 利润表分析
- [ ] `AnalyzeBalanceSheet()` - 资产负债表分析
- [ ] `AnalyzeCashFlow()` - 现金流分析
- [ ] `AnalyzeSegmentStmt()` - 分部分析
- [ ] `IncomeSummarization()` - 收入汇总
- [ ] `GetRiskAssessment()` - 风险评估
- [ ] `GetCompetitorsAnalysis()` - 竞对分析
- [ ] `AnalyzeBusinessHighlights()` - 业务亮点
- [ ] `AnalyzeCompanyDescription()` - 公司描述
- [ ] `GetKeyData()` - 关键数据

#### 3.2 图表生成 (ChartUtils)
- [ ] `PlotSharePerformance()` - 股价表现图
- [ ] `PlotPEEPS()` - PE 和 EPS 图
- [ ] `PlotFinancialMetrics()` - 财务指标图

#### 3.3 PDF 报告生成 (ReportLabUtils)
- [ ] `BuildAnnualReport()` - 生成年度研究报告 PDF

#### 3.4 量化分析 (QuantitativeUtils)
- [ ] 回测引擎集成（可选）

### 4. 工具注册层 (Priority: P0)

#### 4.1 Eino Tool 定义
- [ ] 使用 `InferTool` 自动推断参数
- [ ] 工具描述和文档
- [ ] 工具分组管理

---

## 🚀 开发阶段

### Phase 1: 基础框架搭建 (Week 1)
```
目标：建立项目结构，完成 LLM 和 Agent 基础类
```

| 任务 | 预估时间 | 优先级 |
|------|----------|--------|
| 项目初始化和 go.mod 配置 | 2h | P0 |
| LLM Client 封装 (OpenAI) | 4h | P0 |
| FinRobot Agent 基类实现 | 8h | P0 |
| Agent Library 配置 | 4h | P0 |
| 基础工具注册机制 | 4h | P0 |

### Phase 2: 数据源集成 (Week 2)
```
目标：完成所有数据源 API 的 Golang 实现
```

| 任务 | 预估时间 | 优先级 |
|------|----------|--------|
| FinnHub API 集成 | 8h | P0 |
| YFinance API 集成 | 8h | P0 |
| FMP API 集成 | 8h | P0 |
| SEC Filings 解析 | 8h | P1 |

### Phase 3: 工作流实现 (Week 3)
```
目标：实现所有 Agent 工作流模式
```

| 任务 | 预估时间 | 优先级 |
|------|----------|--------|
| SingleAssistant 工作流 | 8h | P0 |
| SingleAssistantRAG 工作流 | 8h | P1 |
| SingleAssistantShadow 工作流 | 6h | P1 |
| MultiAssistant 群聊 | 8h | P1 |
| MultiAssistantWithLeader | 6h | P2 |

### Phase 4: 功能模块 (Week 4)
```
目标：完成分析和报告生成功能
```

| 任务 | 预估时间 | 优先级 |
|------|----------|--------|
| ReportAnalysisUtils | 12h | P0 |
| ChartUtils (go-echarts) | 8h | P1 |
| PDF 报告生成 | 8h | P1 |
| 文本处理工具 | 4h | P2 |

### Phase 5: 集成测试 (Week 5)
```
目标：端到端测试，复现 FinRobot 所有 Demo
```

| 任务 | 预估时间 | 优先级 |
|------|----------|--------|
| Market Forecaster Demo | 4h | P0 |
| Equity Research Report Demo | 8h | P0 |
| CLI 完善 | 4h | P1 |
| 文档编写 | 4h | P1 |

---

## 🔌 依赖库选型

| 功能 | Python 原库 | Golang 替代 |
|------|-------------|-------------|
| LLM Agent | autogen | cloudwego/eino |
| HTTP Client | requests | net/http, resty |
| Data Processing | pandas | gonum/dataframe |
| JSON Processing | json | encoding/json |
| Chart Generation | matplotlib | go-echarts |
| PDF Generation | reportlab | gofpdf, maroto |
| Vector DB (RAG) | chromadb | qdrant-client |
| CLI | argparse | cobra, urfave/cli |

---

## 📊 功能覆盖检查清单

### Agent 类型
- [ ] Market Analyst (市场分析师)
- [ ] Expert Investor (专家投资者)
- [ ] Financial Analyst (财务分析师)
- [ ] Data Analyst (数据分析师)
- [ ] Software Developer (软件开发者)

### 核心功能
- [ ] 股票价格预测
- [ ] 公司基本面分析
- [ ] 10-K 报告解析
- [ ] 财务报表分析
- [ ] 竞争对手分析
- [ ] 风险评估
- [ ] 研究报告生成

### 工作流
- [ ] 单 Agent 对话
- [ ] RAG 增强查询
- [ ] 多 Agent 协作
- [ ] 嵌套任务分解

---

## 🎯 成功指标

1. **功能完整性**: 100% 覆盖 FinRobot 核心功能
2. **性能**: Golang 版本响应时间 ≤ Python 版本
3. **代码质量**: 单测覆盖率 > 80%
4. **文档**: 完整的 API 文档和使用示例

---

## 📚 参考资源

- [Eino 官方文档](https://cloudwego.io/zh/docs/eino/)
- [Eino GitHub](https://github.com/cloudwego/eino)
- [FinRobot 原仓库](https://github.com/AI4Finance-Foundation/FinRobot)
- [FinRobot 白皮书](https://arxiv.org/abs/2405.14767)

---

## ⚠️ 风险与挑战

| 风险 | 影响 | 缓解措施 |
|------|------|----------|
| YFinance 无 Golang 原生库 | 高 | 使用 HTTP 封装或调用 Python |
| SEC Filing 解析复杂 | 中 | 复用现有解析逻辑或简化 |
| PDF 生成库功能差异 | 中 | 评估 gofpdf/maroto 能力 |
| Eino 框架文档不完善 | 低 | 阅读源码，参考示例 |

---

## 🗓️ 时间表

```mermaid
gantt
    title FinRobot Golang 迁移计划
    dateFormat  YYYY-MM-DD
    section Phase 1
    基础框架搭建       :a1, 2026-02-01, 7d
    section Phase 2
    数据源集成         :a2, after a1, 7d
    section Phase 3
    工作流实现         :a3, after a2, 7d
    section Phase 4
    功能模块           :a4, after a3, 7d
    section Phase 5
    集成测试           :a5, after a4, 7d
```

---

*文档创建时间: 2026-01-31*
*作者: AI Assistant*
