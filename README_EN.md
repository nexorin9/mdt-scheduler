# MDT Scheduling CSP Solver

## Project Overview

**MDT Multi-Disciplinary Team CSP Scheduler** — Models multi-disciplinary consultation scheduling as a Constraint Satisfaction Problem (CSP), simultaneously satisfying constraints across three dimensions: department availability, expert on-site status, and patient examination progress. Given a list of patients awaiting scheduling, it outputs a draft consultation schedule as a Gantt chart for medical affairs and clinical departments to coordinate and confirm.

**Tech Stack**: Go + Cobra (CLI) + Gin (Web), pure CSP rule engine with no LLM hallucination risk.

## Background

Multi-Disciplinary Team (MDT) consultation is an important mechanism for diagnosing complex cases in hospitals, but manual scheduling is time-consuming. This tool models the scheduling problem as a CSP (Constraint Satisfaction Problem) and automatically finds consultation schedules that satisfy all business constraints.

## Core Features

- **CSP Solver Engine**: Backtracking search with forward propagation pruning, supports MRV variable selection strategy
- **Three-Dimensional Constraints**: Department availability, expert on-site status, examination completion prerequisites
- **Gantt Chart Visualization**: SVG Gantt chart with timeline zoom and hover tooltips
- **Ledger Export**: CSV ledger format for medical affairs archives and coordination
- **Conflict Analysis**: Identifies reasons why certain patients cannot be scheduled, generates Chinese explanations for manual coordination
- **Fairness Metrics**: Department/expert consultation volume distribution analysis

## Quick Start

### Prerequisites

- Go 1.21+
- Git

### Build

```bash
git clone https://github.com/CCAUTORESEARCH/mdt-scheduler.git
cd mdt-scheduler
go build -o mdt-scheduler ./cmd/cli
```

### CLI Usage

```bash
# Solve scheduling
./mdt-scheduler solve --input data/input.json --output data/output.json --timeout 60

# Generate Gantt chart
./mdt-scheduler gantt --input data/output.json --output gantt.html

# Start Web service
./mdt-scheduler serve --port 8080
```

### Web API

- `POST /api/solve` — Execute CSP solving
- `GET /api/gantt/:id` — Get Gantt chart HTML
- `GET /api/dashboard` — Scheduling statistics dashboard
- `GET /api/applications` — List of pending scheduling applications
- `POST /api/applications` — Submit new application

See [API.md](docs/api.md) for detailed API documentation.

## Project Structure

```
mdt-scheduler/
├── cmd/
│   ├── cli/          # CLI command entry point
│   └── server/       # Web service entry point
├── internal/
│   ├── csp/          # CSP solver engine
│   ├── gantt/        # Gantt chart generator
│   ├── models/       # Data models
│   └── scheduler/    # Scheduling logic
├── data/             # Mock data
├── templates/        # HTML templates
└── static/           # Static assets
```

## Constraint Description

### Hard Constraints (Must be satisfied)

1. **Expert Uniqueness**: An expert can only participate in one consultation per time slot
2. **Department Availability**: Consultations must be within department operating hours
3. **Examination Completion Prerequisite**: Consultation can only be scheduled after related examinations are completed
4. **Minimum Consultation Duration**: Each consultation requires a minimum specific duration

### Soft Constraints (Try to satisfy)

1. **Expert On-Site Status**: Prioritize scheduling during expert on-site time periods
2. **Patient Waiting Time**: Reduce patient waiting time
3. **Balanced Department Consultations**: Keep consultation volume balanced across departments

## Configuration

Configure via `.env` file:

```bash
cp .env.example .env
# Edit .env with actual configuration
```

## License

MIT

---

## Support the Author

If you find this project helpful, feel free to buy me a coffee! ☕

![Buy Me a Coffee](buymeacoffee.png)

**Buy me a coffee (crypto)**

| Chain | Address |
|-------|---------|
| BTC | `bc1qc0f5tv577z7yt59tw8sqaq3tey98xehy32frzd` |
| ETH / USDT | `0x3b7b6c47491e4778157f0756102f134d05070704` |
| SOL | `6Xuk373zc6x6XWcAAuqvbWW92zabJdCmN3CSwpsVM6sd` |
