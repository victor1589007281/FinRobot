# FinRobot 架构与实现分析

> FinRobot 是一个基于 LLM 的开源 AI Agent 平台，专为金融分析应用设计

---

## 1. 项目概述

### 1.1 核心定位

**FinRobot** 是 AI4Finance Foundation 开发的开源 AI Agent 平台，专注于金融领域应用：
- **投资研究自动化**：自动生成股票研究报告
- **市场预测**：利用 AI 分析市场趋势和股票走势
- **算法交易策略**：支持量化交易策略开发
- **风险评估**：全面的投资风险分析

### 1.2 核心概念

**AI Agent 定义**：
> AI Agent 是一种智能实体，使用大型语言模型作为"大脑"来感知环境、做出决策并执行动作。与传统 AI 不同，AI Agent 具备独立思考和利用工具逐步实现给定目标的能力。

### 1.3 产品矩阵

| 产品 | 定位 | 说明 |
|------|------|------|
| **FinRobot（开源）** | AI Agent 平台 | 本仓库，开源框架 |
| **FinRobot Pro** | 商业平台 | finrobot.ai，AI 驱动的股票研究平台 |

### 1.4 核心特性

| 特性 | 说明 |
|------|------|
| **多数据源集成** | FinnHub、YFinance、FMP、SEC |
| **自动报告生成** | 专业股票研究报告（PDF） |
| **财务分析** | 利润表、资产负债表、现金流分析 |
| **估值分析** | P/E 比率、EV/EBITDA、同业比较 |
| **风险评估** | 全面的投资风险评估 |
| **RAG 支持** | 文档检索增强生成 |

---

## 2. 整体架构

### 2.1 四层架构图

```mermaid
graph TB
    subgraph "**第 1 层：Financial AI Agents**"
        FORECAST[**Market Forecasting<br/>Agents**]
        DOCUMENT[**Document Analysis<br/>Agents**]
        TRADING[**Trading Strategies<br/>Agents**]
        COT[**Financial CoT<br/>Chain-of-Thought**]
    end

    subgraph "**第 2 层：Financial LLMs Algorithms**"
        DOMAIN[**领域专用模型**]
        GLOBAL[**全球市场分析**]
        FINETUNE[**微调模型**]
    end

    subgraph "**第 3 层：LLMOps & DataOps**"
        SCHEDULER[**Smart Scheduler**]
        DIRECTOR[**Director Agent**]
        REGISTRY[**Agent Registration**]
        ADAPTOR[**Agent Adaptor**]
        TASK[**Task Manager**]
    end

    subgraph "**第 4 层：Multi-source LLM Foundation**"
        GPT4[**GPT-4**]
        LLAMA[**LLaMA**]
        CLAUDE[**Claude**]
        GEMINI[**Gemini**]
        CUSTOM[**Custom LLMs**]
    end

    FORECAST --> DOMAIN
    DOCUMENT --> DOMAIN
    TRADING --> DOMAIN
    COT --> GLOBAL

    DOMAIN --> SCHEDULER
    GLOBAL --> SCHEDULER
    FINETUNE --> SCHEDULER

    SCHEDULER --> DIRECTOR
    DIRECTOR --> REGISTRY
    DIRECTOR --> ADAPTOR
    DIRECTOR --> TASK

    REGISTRY --> GPT4
    REGISTRY --> LLAMA
    ADAPTOR --> CLAUDE
    ADAPTOR --> GEMINI
    TASK --> CUSTOM

    style FORECAST fill:#ffe1e1,stroke:#333,stroke-width:2px,color:#000
    style DOCUMENT fill:#ffe1e1,stroke:#333,stroke-width:2px,color:#000
    style TRADING fill:#ffe1e1,stroke:#333,stroke-width:2px,color:#000
    style COT fill:#ffe1e1,stroke:#333,stroke-width:2px,color:#000
    style DOMAIN fill:#e1ffe1,stroke:#333,stroke-width:2px,color:#000
    style GLOBAL fill:#e1ffe1,stroke:#333,stroke-width:2px,color:#000
    style FINETUNE fill:#e1ffe1,stroke:#333,stroke-width:2px,color:#000
    style SCHEDULER fill:#e1f5ff,stroke:#333,stroke-width:2px,color:#000
    style DIRECTOR fill:#e1f5ff,stroke:#333,stroke-width:2px,color:#000
    style REGISTRY fill:#e1f5ff,stroke:#333,stroke-width:2px,color:#000
    style ADAPTOR fill:#e1f5ff,stroke:#333,stroke-width:2px,color:#000
    style TASK fill:#e1f5ff,stroke:#333,stroke-width:2px,color:#000
    style GPT4 fill:#fff3e1,stroke:#333,stroke-width:2px,color:#000
    style LLAMA fill:#fff3e1,stroke:#333,stroke-width:2px,color:#000
    style CLAUDE fill:#fff3e1,stroke:#333,stroke-width:2px,color:#000
    style GEMINI fill:#fff3e1,stroke:#333,stroke-width:2px,color:#000
    style CUSTOM fill:#fff3e1,stroke:#333,stroke-width:2px,color:#000
```

### 2.2 Agent 工作流架构

```mermaid
graph LR
    subgraph "**Perception 感知层**"
        MARKET[**市场数据**]
        NEWS[**新闻资讯**]
        ECONOMIC[**经济指标**]
    end

    subgraph "**Brain 大脑层**"
        LLM[**LLM 处理**]
        COT2[**Financial CoT**]
        DECISION[**决策生成**]
    end

    subgraph "**Action 行动层**"
        TRADE[**交易执行**]
        REPORT[**报告生成**]
        ALERT[**预警发送**]
        PORTFOLIO[**组合调整**]
    end

    MARKET --> LLM
    NEWS --> LLM
    ECONOMIC --> LLM

    LLM --> COT2
    COT2 --> DECISION

    DECISION --> TRADE
    DECISION --> REPORT
    DECISION --> ALERT
    DECISION --> PORTFOLIO

    style MARKET fill:#ffe1e1,stroke:#333,stroke-width:2px,color:#000
    style NEWS fill:#ffe1e1,stroke:#333,stroke-width:2px,color:#000
    style ECONOMIC fill:#ffe1e1,stroke:#333,stroke-width:2px,color:#000
    style LLM fill:#e1f5ff,stroke:#333,stroke-width:2px,color:#000
    style COT2 fill:#e1f5ff,stroke:#333,stroke-width:2px,color:#000
    style DECISION fill:#e1f5ff,stroke:#333,stroke-width:2px,color:#000
    style TRADE fill:#e1ffe1,stroke:#333,stroke-width:2px,color:#000
    style REPORT fill:#e1ffe1,stroke:#333,stroke-width:2px,color:#000
    style ALERT fill:#e1ffe1,stroke:#333,stroke-width:2px,color:#000
    style PORTFOLIO fill:#e1ffe1,stroke:#333,stroke-width:2px,color:#000
```

### 2.3 目录结构

```
FinRobot/
├── finrobot/                     # 核心 Python 包
│   ├── agents/                   # Agent 层
│   │   ├── agent_library.py      # 预定义 Agent 库
│   │   ├── workflow.py           # Agent 工作流（Single/Multi）
│   │   ├── prompts.py            # 提示词模板
│   │   └── utils.py              # Agent 工具函数
│   │
│   ├── data_source/              # 数据源层
│   │   ├── finnhub_utils.py      # FinnHub API
│   │   ├── yfinance_utils.py     # YFinance API
│   │   ├── fmp_utils.py          # Financial Modeling Prep
│   │   ├── sec_utils.py          # SEC 文件解析
│   │   ├── reddit_utils.py       # Reddit 数据
│   │   ├── filings_src/          # SEC 文件处理
│   │   └── marker_sec_src/       # PDF 转换
│   │
│   ├── functional/               # 功能模块层
│   │   ├── analyzer.py           # 财务分析工具
│   │   ├── charting.py           # 图表生成
│   │   ├── coding.py             # 代码执行工具
│   │   ├── quantitative.py       # 量化分析（BackTrader）
│   │   ├── reportlab.py          # PDF 报告生成
│   │   ├── text.py               # 文本处理
│   │   ├── rag.py                # RAG 检索增强
│   │   └── ragquery.py           # RAG 查询
│   │
│   ├── toolkits.py               # 工具注册系统
│   └── utils.py                  # 通用工具函数
│
├── tutorials_beginner/           # 入门教程
│   ├── agent_fingpt_forecaster.ipynb
│   └── agent_annual_report.ipynb
│
├── tutorials_advanced/           # 进阶教程
│   ├── agent_trade_strategist.ipynb
│   ├── lmm_agent_mplfinance.ipynb
│   └── lmm_agent_opt_smacross.ipynb
│
├── configs/                      # 配置文件
├── experiments/                  # 实验代码
├── OAI_CONFIG_LIST               # OpenAI 配置
└── config_api_keys               # API 密钥配置
```

---

## 3. Smart Scheduler 智能调度器

### 3.1 架构图

```mermaid
graph TB
    subgraph "**Smart Scheduler**"
        DIRECTOR2[**Director Agent<br/>任务分配**]
        REGISTRY2[**Agent Registration<br/>Agent 注册**]
        ADAPTOR2[**Agent Adaptor<br/>功能适配**]
        TASK2[**Task Manager<br/>任务管理**]
    end

    subgraph "**Agent 池**"
        MARKET2[**Market_Analyst**]
        INVESTOR[**Expert_Investor**]
        DEVELOPER[**Software_Developer**]
        FINANCIAL[**Financial_Analyst**]
    end

    DIRECTOR2 --> REGISTRY2
    DIRECTOR2 --> ADAPTOR2
    DIRECTOR2 --> TASK2

    REGISTRY2 --> MARKET2
    REGISTRY2 --> INVESTOR
    ADAPTOR2 --> DEVELOPER
    TASK2 --> FINANCIAL

    style DIRECTOR2 fill:#ffe1e1,stroke:#333,stroke-width:2px,color:#000
    style REGISTRY2 fill:#e1ffe1,stroke:#333,stroke-width:2px,color:#000
    style ADAPTOR2 fill:#e1f5ff,stroke:#333,stroke-width:2px,color:#000
    style TASK2 fill:#fff3e1,stroke:#333,stroke-width:2px,color:#000
    style MARKET2 fill:#f5e1ff,stroke:#333,stroke-width:2px,color:#000
    style INVESTOR fill:#f5e1ff,stroke:#333,stroke-width:2px,color:#000
    style DEVELOPER fill:#f5e1ff,stroke:#333,stroke-width:2px,color:#000
    style FINANCIAL fill:#f5e1ff,stroke:#333,stroke-width:2px,color:#000
```

### 3.2 组件说明

| 组件 | 职责 |
|------|------|
| **Director Agent** | 任务分配，根据性能指标和任务适配度分配 Agent |
| **Agent Registration** | 管理 Agent 注册，追踪 Agent 可用性 |
| **Agent Adaptor** | 定制 Agent 功能，增强任务适配性 |
| **Task Manager** | 管理和存储不同的 LLM-based Agents |

---

## 4. 核心模块详解

### 4.1 Agent 工作流类图

```mermaid
graph TB
    subgraph "**Agent 工作流**"
        BASE[**SingleAssistantBase**<br/>抽象基类]
        SINGLE[**SingleAssistant**<br/>单 Agent 工作流]
        RAG[**SingleAssistantRAG**<br/>带 RAG 的 Agent]
        SHADOW[**SingleAssistantShadow**<br/>带 Shadow 的 Agent]
        MULTIBASE[**MultiAssistantBase**<br/>多 Agent 基类]
        MULTI[**MultiAssistant**<br/>GroupChat 工作流]
        LEADER[**MultiAssistantWithLeader**<br/>Leader 模式]
    end

    subgraph "**核心组件**"
        FINROBOT[**FinRobot**<br/>继承自 AssistantAgent]
        PROXY[**UserProxyAgent**<br/>用户代理]
        TOOLKITS[**Toolkits**<br/>工具注册]
    end

    BASE --> SINGLE
    SINGLE --> RAG
    SINGLE --> SHADOW
    MULTIBASE --> MULTI
    MULTIBASE --> LEADER

    SINGLE --> FINROBOT
    SINGLE --> PROXY
    FINROBOT --> TOOLKITS

    style BASE fill:#ffe1e1,stroke:#333,stroke-width:2px,color:#000
    style SINGLE fill:#e1ffe1,stroke:#333,stroke-width:2px,color:#000
    style RAG fill:#e1f5ff,stroke:#333,stroke-width:2px,color:#000
    style SHADOW fill:#fff3e1,stroke:#333,stroke-width:2px,color:#000
    style MULTIBASE fill:#f5e1ff,stroke:#333,stroke-width:2px,color:#000
    style MULTI fill:#fffacd,stroke:#333,stroke-width:2px,color:#000
    style LEADER fill:#ffd7d7,stroke:#333,stroke-width:2px,color:#000
    style FINROBOT fill:#e8e1ff,stroke:#333,stroke-width:2px,color:#000
    style PROXY fill:#d7ffd7,stroke:#333,stroke-width:2px,color:#000
    style TOOLKITS fill:#ffe1f5,stroke:#333,stroke-width:2px,color:#000
```

### 4.2 FinRobot Agent 类

```python
class FinRobot(AssistantAgent):
    """
    核心 Agent 类，继承自 AutoGen 的 AssistantAgent
    """
    def __init__(
        self,
        agent_config: str | Dict[str, Any],  # Agent 配置或预定义名称
        system_message: str | None = None,   # 系统提示词
        toolkits: List[Callable] = [],       # 工具集
        proxy: UserProxyAgent | None = None, # 用户代理
        **kwargs,
    ):
        # 从 agent_library 加载配置
        if isinstance(agent_config, str):
            agent_config = library[name]
        
        # 预处理配置（角色、职责、Leader 提示）
        agent_config = self._preprocess_config(agent_config)
        
        # 初始化父类
        super().__init__(name, system_message, ...)
        
        # 注册工具
        if proxy is not None:
            self.register_proxy(proxy)
```

### 4.3 预定义 Agent 库

| Agent 名称 | 职责 | 工具集 |
|-----------|------|--------|
| **Market_Analyst** | 市场分析、股票预测 | FinnHub（公司信息、新闻、财务）、YFinance |
| **Expert_Investor** | 生成定制化金融分析报告 | FMP、图表工具、ReportLab |
| **Financial_Analyst** | 数据分析、问题解决 | Python 数据分析 |
| **Software_Developer** | Python 编程协作 | 代码执行 |
| **Data_Analyst** | 数据分析、协作解决 | Python 数据分析 |
| **Statistician** | 统计分析 | Python 统计工具 |

### 4.4 工作流类型

#### SingleAssistant（单 Agent）

```python
class SingleAssistant(SingleAssistantBase):
    """单 Agent 工作流，一个 FinRobot + 一个 UserProxyAgent"""
    
    def __init__(self, agent_config, llm_config, ...):
        self.assistant = FinRobot(agent_config, llm_config)
        self.user_proxy = UserProxyAgent(
            name="User_Proxy",
            is_termination_msg=is_termination_msg,
            human_input_mode=human_input_mode,
            code_execution_config=code_execution_config,
        )
        self.assistant.register_proxy(self.user_proxy)
    
    def chat(self, message: str, use_cache=False):
        with Cache.disk() as cache:
            self.user_proxy.initiate_chat(
                self.assistant, message=message, cache=cache
            )
```

#### MultiAssistant（多 Agent GroupChat）

```python
class MultiAssistant(MultiAssistantBase):
    """多 Agent 工作流，使用 GroupChat 协调"""
    
    def _get_representative(self):
        # 自定义 speaker 选择逻辑
        self.group_chat = GroupChat(
            self.agents + [self.user_proxy],
            speaker_selection_method=custom_speaker_selection_func,
        )
        manager = GroupChatManager(self.group_chat, llm_config)
        return manager
```

#### MultiAssistantWithLeader（Leader 模式）

```python
class MultiAssistantWithLeader(MultiAssistantBase):
    """Leader 模式，Leader Agent 通过 nested chats 连接多个 Agent"""
    
    def _get_representative(self):
        # 初始化 Leader
        leader = self._init_single_agent(self.leader_config)
        
        # 注册 Leader-Agent 连接（nested chats）
        for agent in self.agents:
            self.user_proxy.register_nested_chats(
                [{
                    "sender": self.user_proxy,
                    "recipient": agent,
                    "message": order_message,
                    "summary_method": "reflection_with_llm",
                }],
                trigger=order_trigger,
            )
        return leader
```

---

## 5. 数据源层

### 5.1 数据源架构

```mermaid
graph TB
    subgraph "**数据源层**"
        FINNHUB[**FinnHubUtils**<br/>公司信息/新闻/财务]
        YFINANCE[**YFinanceUtils**<br/>股票数据/财报]
        FMP[**FMPUtils**<br/>SEC 报告/目标价]
        SEC[**SECUtils**<br/>10-K/10-Q 文件]
        REDDIT[**RedditUtils**<br/>社交数据]
        FINNLP[**FinNLPUtils**<br/>可选 NLP]
    end

    subgraph "**API 服务**"
        API1[**finnhub.io**]
        API2[**yfinance**]
        API3[**financialmodelingprep**]
        API4[**SEC EDGAR**]
        API5[**Reddit API**]
    end

    FINNHUB --> API1
    YFINANCE --> API2
    FMP --> API3
    SEC --> API4
    REDDIT --> API5

    style FINNHUB fill:#ffe1e1,stroke:#333,stroke-width:2px,color:#000
    style YFINANCE fill:#e1ffe1,stroke:#333,stroke-width:2px,color:#000
    style FMP fill:#e1f5ff,stroke:#333,stroke-width:2px,color:#000
    style SEC fill:#fff3e1,stroke:#333,stroke-width:2px,color:#000
    style REDDIT fill:#f5e1ff,stroke:#333,stroke-width:2px,color:#000
    style FINNLP fill:#fffacd,stroke:#333,stroke-width:2px,color:#000
    style API1 fill:#ffd7d7,stroke:#333,stroke-width:2px,color:#000
    style API2 fill:#e8e1ff,stroke:#333,stroke-width:2px,color:#000
    style API3 fill:#d7ffd7,stroke:#333,stroke-width:2px,color:#000
    style API4 fill:#ffe1f5,stroke:#333,stroke-width:2px,color:#000
    style API5 fill:#f5ffe1,stroke:#333,stroke-width:2px,color:#000
```

### 5.2 FinnHubUtils

| 方法 | 功能 | 返回类型 |
|------|------|---------|
| `get_company_profile(symbol)` | 获取公司信息 | str |
| `get_company_news(symbol, start, end)` | 获取公司新闻 | DataFrame |
| `get_basic_financials(symbol)` | 获取最新财务指标 | str (JSON) |
| `get_basic_financials_history(symbol, freq, start, end)` | 获取历史财务数据 | DataFrame |

### 5.3 YFinanceUtils

| 方法 | 功能 |
|------|------|
| `get_stock_data(symbol, start, end)` | 获取股票历史数据 |
| `get_stock_info(symbol)` | 获取股票基本信息 |
| `get_income_stmt(symbol)` | 获取利润表 |
| `get_balance_sheet(symbol)` | 获取资产负债表 |
| `get_cash_flow(symbol)` | 获取现金流量表 |
| `get_analyst_recommendations(symbol)` | 获取分析师推荐 |

### 5.4 SECUtils

| 方法 | 功能 |
|------|------|
| `get_10k_section(symbol, year, section)` | 获取 10-K 指定章节 |

---

## 6. 功能模块层

### 6.1 ReportAnalysisUtils（财务分析）

```mermaid
graph TB
    subgraph "**财务分析工具**"
        INCOME[**analyze_income_stmt**<br/>利润表分析]
        BALANCE[**analyze_balance_sheet**<br/>资产负债表分析]
        CASHFLOW[**analyze_cash_flow**<br/>现金流分析]
        SEGMENT[**analyze_segment_stmt**<br/>业务板块分析]
        RISK[**get_risk_assessment**<br/>风险评估]
        COMP[**get_competitors_analysis**<br/>竞争对手分析]
        BUSINESS[**analyze_business_highlights**<br/>业务亮点分析]
        DESC[**analyze_company_description**<br/>公司描述分析]
    end

    subgraph "**数据输入**"
        YFINANCE2[**YFinance 财报**]
        SEC2[**SEC 10-K 章节**]
        FMP2[**FMP 财务指标**]
    end

    YFINANCE2 --> INCOME
    YFINANCE2 --> BALANCE
    YFINANCE2 --> CASHFLOW
    SEC2 --> INCOME
    SEC2 --> RISK
    FMP2 --> COMP

    style INCOME fill:#ffe1e1,stroke:#333,stroke-width:2px,color:#000
    style BALANCE fill:#e1ffe1,stroke:#333,stroke-width:2px,color:#000
    style CASHFLOW fill:#e1f5ff,stroke:#333,stroke-width:2px,color:#000
    style SEGMENT fill:#fff3e1,stroke:#333,stroke-width:2px,color:#000
    style RISK fill:#f5e1ff,stroke:#333,stroke-width:2px,color:#000
    style COMP fill:#fffacd,stroke:#333,stroke-width:2px,color:#000
    style BUSINESS fill:#ffd7d7,stroke:#333,stroke-width:2px,color:#000
    style DESC fill:#e8e1ff,stroke:#333,stroke-width:2px,color:#000
    style YFINANCE2 fill:#d7ffd7,stroke:#333,stroke-width:2px,color:#000
    style SEC2 fill:#ffe1f5,stroke:#333,stroke-width:2px,color:#000
    style FMP2 fill:#f5ffe1,stroke:#333,stroke-width:2px,color:#000
```

### 6.2 ReportChartUtils（图表生成）

| 方法 | 功能 |
|------|------|
| `get_share_performance(symbol, date, path)` | 股价表现对比 S&P500（1年） |
| `get_pe_eps_performance(symbol, date, years, path)` | PE 和 EPS 走势图 |

### 6.3 ReportLabUtils（PDF 报告）

```python
def build_annual_report(
    ticker_symbol,
    save_path,
    operating_results,      # 经营成果摘要
    market_position,        # 市场地位
    business_overview,      # 业务概览
    risk_assessment,        # 风险评估
    competitors_analysis,   # 竞争分析
    share_performance_image_path,  # 股价图
    pe_eps_performance_image_path, # PE/EPS 图
    filing_date,
) -> str:
    """聚合所有分析生成 PDF 报告"""
```

### 6.4 RAG 功能

```python
def get_rag_function(retrieve_config, description=""):
    """创建 RAG 检索函数和 RetrieveUserProxyAgent"""
    
    rag_assistant = RetrieveUserProxyAgent(
        name="RAG_Assistant",
        retrieve_config=retrieve_config,
    )
    
    def retrieve_content(message, n_results=3) -> str:
        """从文档中检索内容以辅助问答"""
        ...
    
    return retrieve_content, rag_assistant
```

---

## 7. 工具注册系统

### 7.1 工具注册流程

```mermaid
sequenceDiagram
    participant AGENT as **FinRobot**
    participant TOOLKIT as **register_toolkits**
    participant AUTOGEN as **AutoGen**
    participant PROXY as **UserProxyAgent**

    AGENT->>TOOLKIT: **注册工具列表**
    
    loop **每个工具**
        alt **是类（type）**
            TOOLKIT->>TOOLKIT: **register_tookits_from_cls**
            TOOLKIT->>TOOLKIT: **提取所有公共方法**
        else **是函数**
            TOOLKIT->>TOOLKIT: **stringify_output 包装**
        end
        
        TOOLKIT->>AUTOGEN: **register_function**
        AUTOGEN->>AGENT: **注册到 caller**
        AUTOGEN->>PROXY: **注册到 executor**
    end
```

### 7.2 工具注册代码

```python
def register_toolkits(
    config: List[dict | Callable | type],
    caller: ConversableAgent,  # FinRobot
    executor: ConversableAgent,  # UserProxyAgent
):
    """注册工具到 Agent"""
    
    for tool in config:
        if isinstance(tool, type):
            # 整个类的所有方法作为工具
            register_tookits_from_cls(caller, executor, tool)
        else:
            # 单个函数
            tool_function = tool if callable(tool) else tool["function"]
            register_function(
                stringify_output(tool_function),
                caller=caller,
                executor=executor,
                name=name,
                description=description,
            )
```

---

## 8. 完整工作流程

### 8.1 市场预测 Agent 流程

```mermaid
sequenceDiagram
    participant USER as **用户**
    participant PROXY2 as **UserProxyAgent**
    participant ANALYST as **Market_Analyst**
    participant FINNHUB2 as **FinnHub**
    participant YFINANCE3 as **YFinance**
    participant LLM2 as **GPT-4**

    USER->>PROXY2: **启动预测任务<br/>"分析 NVDA 并预测下周走势"**
    PROXY2->>ANALYST: **initiate_chat**
    
    rect rgb(240, 248, 255)
    Note over ANALYST,LLM2: **数据收集阶段**
    ANALYST->>FINNHUB2: **get_company_profile(NVDA)**
    FINNHUB2-->>ANALYST: **公司信息**
    ANALYST->>FINNHUB2: **get_company_news(NVDA)**
    FINNHUB2-->>ANALYST: **近期新闻**
    ANALYST->>FINNHUB2: **get_basic_financials(NVDA)**
    FINNHUB2-->>ANALYST: **财务指标**
    ANALYST->>YFINANCE3: **get_stock_data(NVDA)**
    YFINANCE3-->>ANALYST: **股票数据**
    end
    
    rect rgb(255, 250, 205)
    Note over ANALYST,LLM2: **分析生成阶段**
    ANALYST->>LLM2: **Financial CoT 分析**
    LLM2-->>ANALYST: **正面因素（2-4 个）**
    LLM2-->>ANALYST: **潜在风险（2-4 个）**
    LLM2-->>ANALYST: **价格预测（涨/跌 2-3%）**
    end
    
    ANALYST-->>PROXY2: **分析结果 + TERMINATE**
    PROXY2-->>USER: **最终预测报告**
```

### 8.2 股票研究报告生成流程（Financial CoT）

```mermaid
graph TB
    subgraph "**1. 数据准备**"
        GATHER[**收集基础数据**<br/>10-K 报告、市场数据、财务比率]
    end

    subgraph "**2. 财务分析**"
        INCOME2[**利润表分析**]
        BALANCE2[**资产负债表分析**]
        CASHFLOW2[**现金流分析**]
    end

    subgraph "**3. 公司分析**"
        DESC2[**公司描述**]
        HIGHLIGHTS[**业务亮点**]
        SEGMENT2[**板块分析**]
    end

    subgraph "**4. 风险评估**"
        RISK2[**风险因素**]
    end

    subgraph "**5. 可视化**"
        SHARE[**股价表现图**]
        PEEPS[**PE/EPS 图**]
    end

    subgraph "**6. 合成输出**"
        COMBINE[**合并各部分分析**]
    end

    subgraph "**7. PDF 生成**"
        PDF[**build_annual_report**]
    end

    subgraph "**8. 质量保证**"
        QA[**检查字数**]
    end

    GATHER --> INCOME2
    GATHER --> BALANCE2
    GATHER --> CASHFLOW2
    INCOME2 --> COMBINE
    BALANCE2 --> COMBINE
    CASHFLOW2 --> COMBINE
    DESC2 --> COMBINE
    HIGHLIGHTS --> COMBINE
    SEGMENT2 --> COMBINE
    RISK2 --> COMBINE
    SHARE --> PDF
    PEEPS --> PDF
    COMBINE --> PDF
    PDF --> QA

    style GATHER fill:#ffe1e1,stroke:#333,stroke-width:2px,color:#000
    style INCOME2 fill:#e1ffe1,stroke:#333,stroke-width:2px,color:#000
    style BALANCE2 fill:#e1ffe1,stroke:#333,stroke-width:2px,color:#000
    style CASHFLOW2 fill:#e1ffe1,stroke:#333,stroke-width:2px,color:#000
    style DESC2 fill:#e1f5ff,stroke:#333,stroke-width:2px,color:#000
    style HIGHLIGHTS fill:#e1f5ff,stroke:#333,stroke-width:2px,color:#000
    style SEGMENT2 fill:#e1f5ff,stroke:#333,stroke-width:2px,color:#000
    style RISK2 fill:#fff3e1,stroke:#333,stroke-width:2px,color:#000
    style SHARE fill:#f5e1ff,stroke:#333,stroke-width:2px,color:#000
    style PEEPS fill:#f5e1ff,stroke:#333,stroke-width:2px,color:#000
    style COMBINE fill:#fffacd,stroke:#333,stroke-width:2px,color:#000
    style PDF fill:#ffd7d7,stroke:#333,stroke-width:2px,color:#000
    style QA fill:#e8e1ff,stroke:#333,stroke-width:2px,color:#000
```

---

## 9. 使用指南

### 9.1 安装

```bash
# 创建虚拟环境
conda create --name finrobot python=3.10
conda activate finrobot

# 克隆仓库
git clone https://github.com/AI4Finance-Foundation/FinRobot.git
cd FinRobot

# 安装（PyPI 或本地）
pip install -U finrobot
# 或
pip install -e .
```

### 9.2 配置 API 密钥

```bash
# 1. 配置 OpenAI
# 将 OAI_CONFIG_LIST_sample 重命名为 OAI_CONFIG_LIST
# 添加你的 OpenAI API key

# 2. 配置数据源 API
# 将 config_api_keys_sample 重命名为 config_api_keys
# 添加 FINNHUB_API_KEY、FMP_API_KEY、SEC_API_KEY
```

### 9.3 市场预测示例

```python
import autogen
from finrobot.utils import get_current_date, register_keys_from_json
from finrobot.agents.workflow import SingleAssistant

# 配置
llm_config = {
    "config_list": autogen.config_list_from_json(
        "OAI_CONFIG_LIST",
        filter_dict={"model": ["gpt-4-0125-preview"]},
    ),
    "timeout": 120,
    "temperature": 0,
}
register_keys_from_json("config_api_keys")

# 创建 Agent
assistant = SingleAssistant(
    "Market_Analyst",
    llm_config,
    human_input_mode="NEVER",
)

# 执行预测
company = "NVDA"
assistant.chat(
    f"Use all the tools provided to retrieve information for {company} "
    f"upon {get_current_date()}. Analyze the positive developments and "
    f"potential concerns with 2-4 factors respectively. Then predict the "
    f"stock price movement for next week."
)
```

### 9.4 股票研究报告示例

```python
from finrobot.agents.workflow import SingleAssistantShadow
from textwrap import dedent

# 配置
llm_config = {
    "config_list": autogen.config_list_from_json(
        "OAI_CONFIG_LIST",
        filter_dict={"model": ["gpt-4-0125-preview"]},
    ),
    "timeout": 120,
    "temperature": 0.5,
}
register_keys_from_json("config_api_keys")

# 创建 Agent
assistant = SingleAssistantShadow(
    "Expert_Investor",
    llm_config,
    human_input_mode="TERMINATE",
)

# 生成报告
company = "Microsoft"
fyear = "2023"
work_dir = "./report"

message = dedent(f"""
    Write an annual report based on {company}'s {fyear} 10-k report, 
    format it into a pdf.
    - Explicitly explain your working plan before you kick off.
    - Use tools one by one for clarity.
    - All file operations should be done in "{work_dir}".
    - All paragraphs should be 400-450 words.
""")

assistant.chat(message, use_cache=True, max_turns=50)
```

---

## 10. 技术亮点

### 10.1 设计亮点

| 亮点 | 说明 |
|------|------|
| **Financial CoT** | 金融专用的思维链，分步骤解析金融问题 |
| **Multi-Agent 协作** | GroupChat / Leader 模式支持多 Agent 协作 |
| **工具即知识** | 通过工具注册系统赋予 Agent 领域知识 |
| **多数据源融合** | FinnHub + YFinance + FMP + SEC 全面覆盖 |
| **自动报告生成** | 端到端生成专业 PDF 研究报告 |
| **RAG 增强** | 支持文档检索增强生成 |

### 10.2 与其他框架对比

| 对比项 | FinRobot | 通用 Agent 框架 |
|--------|---------|----------------|
| **领域专注** | 金融专用 | 通用领域 |
| **数据集成** | 内置金融数据源 | 需自行集成 |
| **报告生成** | 内置 PDF 模板 | 需自行开发 |
| **Financial CoT** | 专业金融思维链 | 通用 CoT |
| **工具库** | 金融分析工具 | 通用工具 |

---

## 11. 依赖技术栈

| 技术 | 用途 |
|------|------|
| **AutoGen** | Agent 框架（Microsoft） |
| **LangChain** | LLM 应用框架 |
| **mplfinance** | 金融图表绘制 |
| **ReportLab** | PDF 生成 |
| **BackTrader** | 量化回测 |
| **ChromaDB** | RAG 向量存储 |

---

## 12. 参考资源

- **GitHub**: https://github.com/AI4Finance-Foundation/FinRobot
- **FinRobot Pro**: https://finrobot.ai/
- **白皮书**: https://arxiv.org/abs/2405.14767
- **Discord**: https://discord.gg/trsr8SXpW5
- **AI4Finance**: https://ai4finance.org/
