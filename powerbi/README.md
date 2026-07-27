# Power BI Integration Guide

This project logs every NL→SQL query to PostgreSQL tables designed for Power BI reporting.

## Tables for Power BI

### `query_logs` (fact table)
| Column | Description |
|--------|-------------|
| id | Primary key |
| request_id | Trace/request correlation ID |
| user_id | User who ran the query |
| org_id | Organization/tenant |
| question | Natural language input |
| generated_sql | SQL produced by LLM |
| status | `success` or `error` |
| row_count | Rows returned |
| latency_ms | End-to-end latency |
| llm_tokens | Tokens consumed |
| rag_chunks_used | RAG context chunks |
| feedback | 1 (thumbs up) or -1 (thumbs down) |
| created_at | Timestamp |

### `query_metrics_daily` (pre-aggregated)
| Column | Description |
|--------|-------------|
| metric_date | Date |
| total_queries | Total queries that day |
| successful_queries | Successful count |
| failed_queries | Failed count |
| avg_latency_ms | Average latency |
| unique_users | Unique users |

## Connect Power BI to PostgreSQL

1. Open **Power BI Desktop**
2. **Get Data** → **PostgreSQL database**
3. Server: `localhost:5432` (or your deployed host)
4. Database: `nl2sql`
5. Import these tables:
   - `query_logs`
   - `query_metrics_daily`
   - `customers`, `orders`, `products` (optional — business context)

## Recommended Reports

### 1. Adoption Dashboard
- Line chart: queries per day (`query_metrics_daily`)
- Card: total queries (7 days)
- Bar chart: queries by user (`query_logs.user_id`)

### 2. Quality Dashboard
- Gauge: success rate = `successful / total`
- Table: failed queries with `error_message`
- Average feedback score

### 3. Performance Dashboard
- Line chart: avg latency over time
- Histogram: latency distribution from `query_logs.latency_ms`
- Compare LLM tokens vs latency

### 4. Business Intelligence
- Word cloud / bar chart: most common question patterns
- Join query volume with departments (via user metadata if added)

## Sample DAX Measures

```dax
Success Rate = 
DIVIDE(
    SUM(query_metrics_daily[successful_queries]),
    SUM(query_metrics_daily[total_queries]),
    0
)

Avg Latency (ms) = 
AVERAGE(query_logs[latency_ms])

Queries Today = 
CALCULATE(
    COUNTROWS(query_logs),
    query_logs[created_at] >= TODAY()
)
```

## Production Notes

- Use a **read replica** or dedicated reporting DB for Power BI
- Schedule a nightly refresh in Power BI Service
- Do not expose PII in `question` field — hash if needed
- Add `dim_user` and `dim_department` tables for richer org reporting
