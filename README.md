# NL → SQL Platform

Natural language to SQL converter with **React dashboard**, **Go REST API**, **RAG + LLM**, and **observability** (Prometheus, Grafana, Jaeger). Includes **Power BI** integration via audit tables.

## Architecture

```
React Dashboard  →  Go REST API  →  RAG  →  LLM  →  SQL Validator  →  PostgreSQL
                         ↓
              OpenTelemetry / Prometheus / Jaeger / Grafana
                         ↓
                   Power BI (query_logs tables)
```

## Project Structure

```
nl-to-sql-platform/
├── backend/          # Go REST API (chi, pgx, OTel, Prometheus)
├── frontend/         # React + Vite dashboard
├── migrations/       # PostgreSQL schema + sample data + RAG chunks
├── observability/    # Prometheus + Grafana config
├── powerbi/          # Power BI connection guide
└── docker-compose.yml
```

## Quick Start

### Prerequisites
- Go 1.22+
- Node.js 18+
- Docker Desktop

### Step 1 — Start infrastructure

```bash
cd nl-to-sql-platform
docker compose up -d
```

This starts:
| Service    | URL                        |
|------------|----------------------------|
| PostgreSQL | localhost:5432             |
| Prometheus | http://localhost:9090      |
| Grafana    | http://localhost:3001 (admin/admin) |
| Jaeger     | http://localhost:16686     |

### Step 2 — Start Go backend

```bash
cd backend
go run ./cmd/server
```

Backend runs at **http://localhost:8080**

> **LLM mode:** Works out of the box in **mock mode** (no API key). Set `OPENAI_API_KEY` in `.env` for real LLM generation.

### Step 3 — Start React frontend

```bash
cd frontend
npm install
npm run dev
```

Dashboard at **http://localhost:5173**

## REST API

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Health check |
| GET | `/metrics` | Prometheus metrics |
| POST | `/api/v1/query` | NL → SQL → execute |
| GET | `/api/v1/history` | Query history |
| POST | `/api/v1/feedback` | Thumbs up/down |
| GET | `/api/v1/metrics/summary` | 7-day metrics |

### Example query (background job)

```bash
# 1. Submit question — returns job_id immediately
curl -X POST http://localhost:8080/api/v1/query \
  -H "Content-Type: application/json" \
  -d '{"question": "What is the company revenue for the last 5 years?"}'

# 2. Poll until status=completed
curl http://localhost:8080/api/v1/query/jobs/{job_id}
```

The React dashboard handles this automatically and shows a **line chart** for revenue-over-time questions.

## What Each Step Built

### Step 1 — Foundation
- Docker Compose with Postgres, Prometheus, Grafana, Jaeger
- Database schema: `customers`, `orders`, `products`, `query_logs`, `schema_chunks`
- Sample business data + RAG knowledge base

### Step 2 — Go Backend
- REST API with chi router
- Middleware: request ID, structured logging, CORS, recovery
- OpenTelemetry tracing + Prometheus metrics
- Graceful shutdown

### Step 3 — RAG + LLM + SQL
- **RAG:** Cosine similarity retrieval over schema/glossary/golden SQL chunks
- **LLM:** OpenAI client (or mock mode for demo)
- **SQL:** Validator (SELECT-only) + executor with row limits

### Step 4 — React Dashboard
- Natural language query input
- SQL preview + results table
- Query history + feedback
- Metrics cards + links to observability tools

### Step 5 — Power BI
- `query_logs` and `query_metrics_daily` tables
- See `powerbi/README.md` for connection steps

## Observability

Every query creates spans:
1. `rag.retrieve` — context retrieval
2. `llm.generate` — SQL generation
3. `sql.execute` — query execution

Prometheus metrics:
- `nl2sql_queries_total{status}`
- `nl2sql_query_duration_seconds{stage}`
- `nl2sql_llm_tokens_total`
- `nl2sql_rag_retrievals_total`

## Environment Variables

Copy `.env.example` to `.env`:

```env
DATABASE_URL=postgres://nl2sql:nl2sql@localhost:5432/nl2sql?sslmode=disable
PORT=8080
OPENAI_API_KEY=          # optional — mock mode if empty
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318
```

## Power BI Showcase

1. Connect Power BI Desktop to PostgreSQL (`nl2sql` database)
2. Import `query_logs` and `query_metrics_daily`
3. Build adoption, quality, and performance dashboards
4. See `powerbi/README.md` for DAX measures and report ideas

## Agentic AI Integration

The platform includes an **autonomous AI agent** that goes beyond single-shot queries:

```
User message
    ↓
🎯 PLAN — agent creates execution plan
    ↓
🔧 search_knowledge — RAG retrieves schema & examples
    ↓
🔧 generate_sql — LLM writes SQL
    ↓
🔧 validate_sql — safety checks
    ↓
🔧 execute_sql — runs against DB (self-corrects on failure)
    ↓
🔧 analyze_results — generates insights & chart
    ↓
💬 RESPOND — natural language answer + follow-up suggestions
```

### Agent API

```bash
# Chat with the agent (multi-turn, session-aware)
curl -X POST http://localhost:8080/api/v1/agent/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "What is the company revenue for the last 5 years?"}'

# Continue conversation with session_id from previous response
curl -X POST http://localhost:8080/api/v1/agent/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "Which region grew fastest?", "session_id": "..."}'
```

### Agent capabilities
- **Multi-step reasoning** — plans before acting
- **Tool use** — RAG, LLM, SQL validator, executor, analyzer
- **Self-correction** — retries with fixed SQL if query fails
- **Session memory** — remembers conversation context
- **Insights** — e.g. "Revenue grew 59% from 2021 to 2024"
- **Follow-up suggestions** — "Which region contributed most?"

Use the **🤖 Agentic AI** tab in the React dashboard for the full experience.


1. Ask: *"Show top 10 customers by revenue"* in the React dashboard
2. Show generated SQL + results table
3. Open Jaeger → find the trace for that request
4. Open Grafana → show query latency metrics
5. Open Power BI → show adoption dashboard from `query_logs`
