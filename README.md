# MDT Scheduling CSP Solver

## 项目概述

**MDT 多学科会诊 CSP 排程器** — 用约束满足问题（CSP）建模多学科会诊排程，同时满足科室可用时间、专家在院状态、患者检查进度三个维度约束，输入待排程患者列表，输出满足所有约束的会诊时间表草案甘特图，供医务科和临床科室协调确认。

**技术栈**：Go + Cobra(CLI) + Gin(Web)，纯 CSP 规则引擎无 LLM 幻觉风险。

## 背景

多学科会诊（MDT）是医院疑难病例诊疗的重要机制，但手动排程费时费力。本工具将排程问题建模为 CSP（约束满足问题），自动求解满足所有业务约束的会诊时间表。

## 核心功能

- **CSP 求解引擎**：回溯搜索 + 前向传播剪枝，支持 MRV 变量选择策略
- **三大维度约束**：科室可用时间、专家在院状态、检查完成前置
- **甘特图可视化**：SVG 甘特图，支持时间轴缩放、悬停提示
- **Ledger 导出**：CSV 台账格式，便于医务科存档和协调
- **冲突分析**：定位无法安排的原因，生成中文说明供人工协调
- **公平性指标**：科室/专家会诊量分布分析

## 快速开始

### 前置依赖

- Go 1.21+
- Git

### 构建

```bash
git clone https://github.com/CCAUTORESEARCH/mdt-scheduler.git
cd mdt-scheduler
go build -o mdt-scheduler ./cmd/cli
```

### CLI 使用

```bash
# 求解排程
./mdt-scheduler solve --input data/input.json --output data/output.json --timeout 60

# 生成甘特图
./mdt-scheduler gantt --input data/output.json --output gantt.html

# 启动 Web 服务
./mdt-scheduler serve --port 8080
```

### Web API

- `POST /api/solve` — 执行 CSP 求解
- `GET /api/gantt/:id` — 获取甘特图 HTML
- `GET /api/dashboard` — 调度统计仪表盘
- `GET /api/applications` — 待排程申请列表
- `POST /api/applications` — 提交新申请

详细 API 文档见 [API.md](docs/api.md)。

## 项目结构

```
mdt-scheduler/
├── cmd/
│   ├── cli/          # CLI 命令入口
│   └── server/       # Web 服务入口
├── internal/
│   ├── csp/          # CSP 求解器引擎
│   ├── gantt/        # 甘特图生成器
│   ├── models/       # 数据模型
│   └── scheduler/    # 调度逻辑
├── data/             # 模拟数据
├── templates/        # HTML 模板
└── static/           # 静态资源
```

## 约束说明

### Hard Constraints（必须满足）

1. **专家唯一性**：同一时间槽一位专家只能参加一个会诊
2. **科室可用时间**：会诊必须在科室开放时间内
3. **检查完成前置**：相关检查完成后才能安排会诊
4. **会诊时长下限**：每个会诊至少需要特定时长

### Soft Constraints（尽量满足）

1. **专家在院状态**：优先安排专家在院时间段
2. **患者等待时间**：减少患者等待时间
3. **科室会诊均衡**：各科室会诊量尽量均衡

## 配置

通过 `.env` 文件配置：

```bash
cp .env.example .env
# 编辑 .env 填入实际配置
```

## License

MIT

---

## 支持作者

如果您觉得这个项目对您有帮助，欢迎打赏支持！
Wechat:gdgdmp
![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| 币种 | 地址 |
|------|------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
