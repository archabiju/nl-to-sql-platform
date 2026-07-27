# InsightSQL — Complete Project Documentation

> **Natural Language → SQL Analytics Platform**  
> React frontend · Go backend · RAG · LLM · Agentic AI · Observability · Power BI

---

## Table of Contents

1. [What Is This Project?](#1-what-is-this-project)
2. [Architecture Overview](#2-architecture-overview)
3. [Technologies Used](#3-technologies-used)
4. [Project File Structure](#4-project-file-structure)
5. [How It Was Built (Step by Step)](#5-how-it-was-built-step-by-step)
6. [Backend (Go) — Deep Dive](#6-backend-go--deep-dive)
7. [Frontend (React) — Deep Dive](#7-frontend-react--deep-dive)
8. [Database Schema](#8-database-schema)
9. [REST API Reference](#9-rest-api-reference)
10. [Agentic AI System](#10-agentic-ai-system)
11. [Observability Stack](#11-observability-stack)
12. [Power BI Integration](#12-power-bi-integration)
13. [How to Run Locally](#13-how-to-run-locally)
14. [Environment Variables](#14-environment-variables)
15. [Demo Script for Organization](#15-demo-script-for-organization)

---

## 1. What Is This Project?

**InsightSQL** is an organization-ready platform that lets business users ask questions in **plain English** and get back:

- Auto-generated **SQL queries**
- **Charts and visualizations** (bar, line)
- **AI-generated insights** (trends, growth %)
- Full **audit logging** for Power BI reporting

### Real-World Use Case

A sales manager asks:
> *"What is the company revenue for the last 5 years?"*

The system:
1. Searches a knowledge base (RAG) for schema + business glossary
2. Uses an LLM to generate safe SQL
3. Executes the query against PostgreSQL
4. Returns a **line chart** + insights like *"Revenue grew 59% from 2021 to 2024"*
5. Logs everything for observability and Power BI

### Two Modes

| Mode | Description |
|------|-------------|
| **Quick Query** | Fast background query → chart + table |
| **Agentic AI** | Autonomous agent that plans, uses tools, self-corrects, and explains |

---

## 2. Architecture Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                     React Dashboard (Port 5173)                  │
│   Quick Query  │  Agentic AI Chat  │  Charts  │  History        │
└──────────────────────────┬──────────────────────────────────────┘
                           │ REST API
┌──────────────────────────▼──────────────────────────────────────┐
│                   Go Backend (Port 8080)                         │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌─────────────────┐ │
│  │ REST API │  │  Agent   │  │  Query   │  │ Observability   │ │
│  │ (chi)    │  │Orchestr. │  │ Service  │  │ OTel + Prom     │ │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └─────────────────┘ │
│       │             │             │                              │
│  ┌────▼─────────────▼─────────────▼──────────────────────────┐  │
│  │  RAG Retriever  →  LLM Client  →  SQL Validator/Executor │  │
│  └──────────────────────────┬────────────────────────────────┘  │
└─────────────────────────────┼───────────────────────────────────┘
                              │
         ┌────────────────────▼────────────────────┐
         │         PostgreSQL (Port 5432)           │
         │  Business Data  │  Query Logs  │  RAG   │
         └────────────────────┬────────────────────┘
                              │
         ┌────────────────────▼────────────────────┐
         │  Power BI  ←  query_logs table         │
         └─────────────────────────────────────────┘

Observability: Prometheus (9090) · Grafana (3001) · Jaeger (16686)
```

### Data Flow (Single Query)

```
User Question
    → POST /api/v1/query (returns job_id immediately)
    → Background: RAG retrieve (5 schema chunks)
    → LLM generate SQL
    → Validate (SELECT-only, no DROP/DELETE)
    → Execute against PostgreSQL
    → Analyze → pick chart type (line/bar/table)
    → Return results + chart config
    → Frontend polls GET /api/v1/query/jobs/{id}
    → Display chart + table
```

---

## 3. Technologies Used

### Frontend
| Technology | Purpose |
|------------|---------|
| **React 18** | UI framework |
| **TypeScript** | Type safety |
| **Vite** | Build tool & dev server |
| **CSS (custom)** | Styling — no UI library, full control |
| **SVG Charts** | Custom bar/line charts (no Chart.js dependency) |
| **Inter font** | Typography via Google Fonts |

### Backend
| Technology | Purpose |
|------------|---------|
| **Go 1.22+** | REST API server |
| **chi router** | HTTP routing & middleware |
| **pgx/v5** | PostgreSQL driver & connection pool |
| **OpenTelemetry** | Distributed tracing → Jaeger |
| **Prometheus** | Metrics (`/metrics` endpoint) |
| **slog** | Structured JSON logging |

### AI / Data
| Technology | Purpose |
|------------|---------|
| **RAG** | Cosine similarity over schema chunks |
| **LLM (OpenAI)** | SQL generation (mock mode without API key) |
| **PostgreSQL 16** | Business data + audit logs + RAG knowledge |

### Infrastructure
| Technology | Purpose |
|------------|---------|
| **Docker Compose** | Postgres, Prometheus, Grafana, Jaeger |
| **Power BI** | Connects to `query_logs` for org dashboards |

### Go Concepts Demonstrated
- Clean architecture (handlers → service → repository)
- Interface-based LLM client (mock + OpenAI)
- Context propagation for timeouts & tracing
- Middleware chain (CORS, logging, request ID, recovery)
- Graceful shutdown (`signal.Notify` + `http.Server.Shutdown`)
- Goroutines for background job processing
- Structured error wrapping

---

## 4. Project File Structure

```
nl-to-sql-platform/
│
├── README.md                          # Quick start guide
├── PROJECT_DOCUMENTATION.md           # This file — full project docs
├── Makefile                           # Shortcuts: make infra, make backend
├── docker-compose.yml                 # Postgres + Prometheus + Grafana + Jaeger
├── .env.example                       # Environment variable template
├── .gitignore                         # Ignores node_modules, .env, dist
│
├── backend/                           # Go REST API
│   ├── go.mod                         # Go module definition
│   ├── go.sum                         # Dependency checksums
│   ├── cmd/server/main.go             # Application entry point
│   └── internal/
│       ├── api/
│       │   ├── router.go              # Route definitions
│       │   ├── handlers/
│       │   │   ├── handlers.go        # Query, history, feedback, health
│       │   │   └── agent.go           # Agent chat endpoints
│       │   └── middleware/
│       │       └── middleware.go      # Request ID, structured logging
│       ├── agent/
│       │   ├── orchestrator.go        # ReAct agent loop + tool execution
│       │   ├── session.go             # Multi-turn conversation memory
│       │   └── insights.go            # Auto-generate insights & follow-ups
│       ├── charts/
│       │   └── analyzer.go            # Detect chart type from query results
│       ├── config/
│       │   └── config.go              # Load env vars
│       ├── jobs/
│       │   └── store.go               # In-memory async job store
│       ├── llm/
│       │   └── client.go              # OpenAI + Mock LLM clients
│       ├── models/
│       │   ├── models.go              # Query, response, log types
│       │   └── agent.go               # Agent message, step, session types
│       ├── observability/
│       │   ├── tracer.go              # OpenTelemetry setup
│       │   └── metrics.go             # Prometheus counters/histograms
│       ├── rag/
│       │   └── retriever.go           # Cosine similarity RAG retrieval
│       ├── repository/
│       │   └── repository.go          # Database queries (logs, schema chunks)
│       ├── service/
│       │   └── query_service.go       # Orchestrates RAG→LLM→SQL pipeline
│       └── sqlengine/
│           └── engine.go              # SQL validator + executor
│
├── frontend/                          # React dashboard
│   ├── index.html                     # HTML shell + Inter font
│   ├── package.json                   # npm dependencies
│   ├── vite.config.ts                 # Vite config + API proxy
│   ├── tsconfig.json                  # TypeScript config
│   └── src/
│       ├── main.tsx                   # React entry point
│       ├── App.tsx                    # Main dashboard layout
│       ├── index.css                  # Full UI design system
│       ├── api/
│       │   ├── client.ts              # Query API + polling
│       │   └── agent.ts               # Agent chat API
│       └── components/
│           ├── ResultsChart.tsx       # SVG bar/line charts
│           └── AgentChat.tsx          # Agentic AI chat UI
│
├── migrations/
│   ├── init.sql                       # DB schema + sample data + RAG chunks
│   └── seed_revenue_5yr.sql           # Re-seed 5 years revenue data
│
├── observability/
│   ├── prometheus.yml                 # Scrape config for Go backend
│   └── grafana/provisioning/
│       └── datasources/datasource.yml # Grafana → Prometheus
│
└── powerbi/
    └── README.md                      # Power BI connection guide + DAX
```

---

## 5. How It Was Built (Step by Step)

### Step 1 — Foundation
**Files created:** `docker-compose.yml`, `migrations/init.sql`, `observability/`

- Docker Compose starts PostgreSQL, Prometheus, Grafana, Jaeger
- Database schema: business tables + audit logs + RAG knowledge base
- 5 years of sample order data (2021–2025) for revenue demos

### Step 2 — Go REST API
**Files created:** `backend/cmd/server/main.go`, `internal/api/`, `internal/config/`

- chi router with REST endpoints
- Middleware: request ID, JSON logging, CORS, panic recovery
- OpenTelemetry tracing + Prometheus `/metrics`
- Graceful shutdown on SIGTERM

### Step 3 — RAG + LLM + SQL Pipeline
**Files created:** `internal/rag/`, `internal/llm/`, `internal/sqlengine/`, `internal/service/`

- **RAG:** Retrieves top-5 schema/glossary chunks via cosine similarity
- **LLM:** OpenAI when `OPENAI_API_KEY` set; mock mode otherwise
- **SQL Validator:** Blocks INSERT/UPDATE/DELETE/DROP; SELECT-only
- **SQL Executor:** Runs query with 15s timeout, 1000 row limit

### Step 4 — Background Jobs + Charts
**Files created:** `internal/jobs/`, `internal/charts/`, updated handlers

- Queries run in background goroutines
- Frontend polls job status every 500ms
- Chart analyzer picks line (time series) or bar (categories)

### Step 5 — React Dashboard
**Files created:** `frontend/src/App.tsx`, `components/ResultsChart.tsx`

- Sidebar navigation (Quick Query / Agentic AI)
- Search-style query input with suggestion cards
- Step progress tracker during query execution
- SVG charts with smart formatting ($ for revenue, plain numbers for counts)

### Step 6 — Agentic AI
**Files created:** `internal/agent/`, `handlers/agent.go`, `components/AgentChat.tsx`

- ReAct agent: Plan → RAG → LLM → Validate → Execute → Analyze → Respond
- Self-correction on SQL errors (retries with fixed SQL)
- Session memory for multi-turn conversations
- Auto insights + follow-up question suggestions

### Step 7 — UI Redesign
**Files updated:** `index.css`, `App.tsx`, `ResultsChart.tsx`

- InsightSQL branding with sidebar layout
- Inter font, indigo/purple gradient theme
- Card-based design, stat pills, history cards

### Step 8 — Power BI
**Files created:** `powerbi/README.md`

- `query_logs` and `query_metrics_daily` tables designed for BI
- Connection guide + sample DAX measures

---

## 6. Backend (Go) — Deep Dive

### Entry Point — `cmd/server/main.go`

```go
// Wires everything together:
pool := pgxpool.New(ctx, cfg.DatabaseURL)       // PostgreSQL
retriever := rag.NewRetriever(repo)            // RAG
llmClient := llm.NewClient(apiKey, model, base) // LLM
validator := sqlengine.NewValidator()          // SQL safety
executor := sqlengine.NewExecutor(pool, maxRows) // SQL execution
querySvc := service.NewQueryService(...)       // Orchestrator
agentOrch := agent.NewOrchestrator(...)        // Agent
router := api.NewRouter(cfg, h, ah, logger)    // HTTP routes
```

### RAG — `internal/rag/retriever.go`

```go
// Tokenizes question and schema chunks
// Computes cosine similarity
// Returns top-K most relevant chunks

chunks, err := retriever.Retrieve(ctx, "revenue last 5 years", 5)
// Returns: schema for orders table, glossary "revenue = SUM(amount)", 
//          golden SQL example for revenue by year
```

### LLM — `internal/llm/client.go`

Two implementations of `Client` interface:

| Client | When Used |
|--------|-----------|
| `MockClient` | No API key — rule-based SQL for demo |
| `OpenAIClient` | `OPENAI_API_KEY` set — real GPT generation |

Mock handles: revenue by year, top customers, by region, recent orders, products.

### SQL Engine — `internal/sqlengine/engine.go`

```go
// Validator blocks:
forbidden := []string{"INSERT", "UPDATE", "DELETE", "DROP", "ALTER", "TRUNCATE"}

// Executor:
// - 15 second timeout
// - Max 1000 rows
// - Normalizes pgtype.Numeric → float64 for JSON
```

### Query Service — `internal/service/query_service.go`

Background job flow:
```go
func (s *QueryService) StartQuery(ctx, req) (jobID, error) {
    s.jobs.Create(jobID, req)
    go s.runJob(context.Background(), jobID, req)  // goroutine
    return jobID, nil  // returns immediately
}
```

Stages logged: `understanding` → `retrieving_context` → `generating_sql` → `validating` → `executing` → `building_chart` → `done`

---

## 7. Frontend (React) — Deep Dive

### App Layout — `src/App.tsx`

```
Sidebar (InsightSQL brand + nav)
    ├── Quick Query tab
    └── Agentic AI tab

Main Content
    ├── Top bar (title + stat pills)
    ├── Dashboard grid (query card | results card)
    ├── Metrics row
    └── History cards
```

### API Client — `src/api/client.ts`

```typescript
// Background query with polling:
const job = await submitQueryBackground({ question })
const result = await waitForQueryResult(job.job_id, onStage)
// Polls every 500ms until status === 'completed'
```

### Charts — `src/components/ResultsChart.tsx`

```typescript
// Smart formatting:
isMoneyColumn('revenue') → "$293K"
isMoneyColumn('order_count') → "28"  (no dollar sign)

// Line chart: filled area gradient + dots + value labels
// Bar chart: gradient bars per category
```

### Agent Chat — `src/components/AgentChat.tsx`

```typescript
// Multi-turn conversation:
const resp = await agentChat(message, sessionId)
// Shows agent steps animating one by one
// Displays insights, follow-ups, and chart
```

---

## 8. Database Schema

### Business Tables

```sql
customers  (id, name, email, department, region, created_at)
orders     (id, customer_id, amount, status, order_date)  -- amount = revenue USD
products   (id, name, category, price)
```

### Audit / Observability Tables

```sql
query_logs (
    id, request_id, user_id, org_id,
    question, generated_sql, status,
    row_count, latency_ms, llm_tokens,
    rag_chunks_used, error_message, feedback, created_at
)

query_metrics_daily (
    metric_date, total_queries, successful_queries,
    failed_queries, avg_latency_ms, unique_users
)
```

### RAG Knowledge Base

```sql
schema_chunks (
    id, content, source_type,  -- 'schema' | 'glossary' | 'example' | 'policy'
    embedding, metadata
)
```

Sample RAG content:
- Table definitions for customers, orders, products
- Business glossary: "revenue = SUM(orders.amount) WHERE status='completed'"
- Golden SQL examples for common questions
- Policy: "SELECT only, max 1000 rows"

---

## 9. REST API Reference

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check (API + DB status) |
| GET | `/metrics` | Prometheus metrics scrape |
| POST | `/api/v1/query` | Submit NL query (returns job_id) |
| GET | `/api/v1/query/jobs/{jobID}` | Poll job status + results |
| GET | `/api/v1/history` | Query history (last N) |
| POST | `/api/v1/feedback` | Thumbs up/down on query |
| GET | `/api/v1/metrics/summary` | 7-day aggregated metrics |
| POST | `/api/v1/agent/chat` | Agentic AI chat message |
| GET | `/api/v1/agent/sessions/{sessionID}` | Get agent session history |

### Example: Submit Query

```bash
curl -X POST http://localhost:8080/api/v1/query \
  -H "Content-Type: application/json" \
  -d '{"question": "What is the company revenue for the last 5 years?"}'

# Response (immediate):
{"job_id": "abc-123", "status": "processing", "stage": "starting"}

# Poll:
curl http://localhost:8080/api/v1/query/jobs/abc-123

# Response (when done):
{
  "status": "completed",
  "result": {
    "sql": "SELECT EXTRACT(YEAR FROM order_date)...",
    "columns": ["year", "revenue"],
    "rows": [{"year": 2021, "revenue": 184000}, ...],
    "chart": {"type": "line", "x_axis": "year", "y_axis": "revenue"},
    "latency_ms": 305,
    "confidence": 0.92
  }
}
```

---

## 10. Agentic AI System

### Agent Tools

| Tool | What It Does |
|------|-------------|
| `planner` | Creates execution plan for the question |
| `search_knowledge` | RAG retrieval from schema_chunks |
| `generate_sql` | LLM generates SQL with context |
| `validate_sql` | Safety check (SELECT-only) |
| `execute_sql` | Runs query; self-corrects on failure |
| `analyze_results` | Generates insights + chart + follow-ups |

### Self-Correction

```go
// If SQL execution fails, agent retries with fixed SQL:
if execErr != nil && ShouldRetry(err, attempt) {
    currentSQL = FixSQL(currentSQL, err.Error())
    selfCorrected = true
    continue  // retry loop
}
```

### Session Memory

```go
// Multi-turn: agent remembers previous messages in session
contextMsg := buildConversationContext(sessions.RecentContext(sessionID, 6))
enrichedQuestion := contextMsg + "\nCurrent question: " + req.Message
```

### Auto Insights Example

For *"revenue last 5 years"*:
1. "Total revenue across all years: $1,038,000."
2. "Revenue grew from $184,000 (2021) to $293,000 (2024) — a 59.2% change."
3. "Peak year: 2024 with $293,000."

---

## 11. Observability Stack

### Prometheus Metrics

| Metric | Description |
|--------|-------------|
| `nl2sql_queries_total{status}` | Total queries (success/error/agent_success) |
| `nl2sql_query_duration_seconds{stage}` | Latency per stage (rag/llm/sql) |
| `nl2sql_llm_tokens_total` | LLM token consumption |
| `nl2sql_rag_retrievals_total` | RAG retrieval count |

### OpenTelemetry Traces

Every request creates spans:
```
ProcessQuery
  ├── rag.retrieve
  ├── llm.generate
  └── sql.execute

AgentChat
  └── (same spans + agent steps)
```

### Access URLs

| Tool | URL | Credentials |
|------|-----|-------------|
| Prometheus | http://localhost:9090 | — |
| Grafana | http://localhost:3001 | admin / admin |
| Jaeger | http://localhost:16686 | — |

---

## 12. Power BI Integration

### Tables to Import

1. **`query_logs`** — every query (fact table)
2. **`query_metrics_daily`** — pre-aggregated daily metrics

### Connection Steps

1. Open Power BI Desktop
2. Get Data → PostgreSQL → `localhost:5432` / database `nl2sql`
3. Import `query_logs` and `query_metrics_daily`
4. Build reports: Adoption, Quality, Performance

### Sample DAX

```dax
Success Rate = 
DIVIDE(
    SUM(query_metrics_daily[successful_queries]),
    SUM(query_metrics_daily[total_queries]), 0
)

Avg Latency (ms) = AVERAGE(query_logs[latency_ms])
```

See `powerbi/README.md` for full guide.

---

## 13. How to Run Locally

### Prerequisites
- Go 1.22+
- Node.js 18+ (`brew install node`)
- Docker Desktop

### Start Everything

```bash
# Terminal 1 — Infrastructure
cd nl-to-sql-platform
docker compose up -d

# Terminal 2 — Go Backend
cd backend
go run ./cmd/server

# Terminal 3 — React Frontend
cd frontend
npm install
npm run dev
```

### URLs

| Service | URL |
|---------|-----|
| Dashboard | http://localhost:5173 |
| API | http://localhost:8080 |
| Health | http://localhost:8080/health |
| Prometheus | http://localhost:9090 |
| Grafana | http://localhost:3001 |
| Jaeger | http://localhost:16686 |

---

## 14. Environment Variables

Copy `.env.example` to `.env`:

```env
DATABASE_URL=postgres://nl2sql:nl2sql@localhost:5432/nl2sql?sslmode=disable
PORT=8080
CORS_ORIGIN=http://localhost:5173

# Optional — mock LLM used when empty
OPENAI_API_KEY=
OPENAI_MODEL=gpt-4o-mini

# Observability
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
OTEL_SERVICE_NAME=nl2sql-backend
```

---

## 15. Demo Script for Organization

### 5-Minute Demo

1. **Open dashboard** → show InsightSQL branding + sidebar
2. **Quick Query tab** → ask *"What is the company revenue for the last 5 years?"*
3. **Show progress steps** → RAG → LLM → SQL → Chart building
4. **Point to line chart** → revenue growth 2021–2025
5. **Expand SQL section** → show AI-generated query
6. **Switch to Agentic AI tab** → ask *"Analyze top customers and tell me who drives the most revenue"*
7. **Show agent steps** → plan, tools, insights, follow-ups
8. **Open Jaeger** → show distributed trace for the request
9. **Open Grafana** → show query latency metrics
10. **Mention Power BI** → `query_logs` table ready for org adoption dashboards

### Key Talking Points

- **Go backend** demonstrates clean architecture, REST APIs, observability
- **RAG** ensures SQL uses correct schema and business terms
- **Agentic AI** shows autonomous planning, tool use, self-correction
- **Power BI** connects to audit tables for executive reporting
- **Security**: SELECT-only, row limits, no destructive SQL

---

## Summary

| Component | Technology | Port |
|-----------|-----------|------|
| Frontend | React + Vite + TypeScript | 5173 |
| Backend | Go + chi + pgx | 8080 |
| Database | PostgreSQL 16 | 5432 |
| Metrics | Prometheus | 9090 |
| Dashboards | Grafana | 3001 |
| Tracing | Jaeger | 16686 |
| BI | Power BI → PostgreSQL | — |

**Total files created:** 40+  
**Lines of Go code:** ~2,000  
**Lines of React/TS code:** ~1,200  
**Lines of SQL:** ~120  

---

*Built as an organization showcase for NL→SQL, Agentic AI, Go REST APIs, and observability.*
