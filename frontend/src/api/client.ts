export interface ChartConfig {
  type: 'line' | 'bar' | 'table'
  title: string
  x_axis?: string
  y_axis?: string
  summary?: string
}

export interface QueryRequest {
  question: string
  explain_only?: boolean
  user_id?: string
  org_id?: string
}

export interface QueryResponse {
  request_id: string
  sql: string
  explanation?: string
  columns?: string[]
  rows?: Record<string, unknown>[]
  row_count: number
  latency_ms: number
  confidence: number
  rag_chunks_used: number
  query_log_id?: number
  chart?: ChartConfig
}

export interface QueryJobResponse {
  job_id: string
  status: 'processing' | 'completed' | 'failed'
  stage?: string
  result?: QueryResponse
  error?: string
  query_log_id?: number
}

export interface QueryLog {
  id: number
  request_id: string
  question: string
  generated_sql: string
  status: string
  row_count: number
  latency_ms: number
  created_at: string
  feedback?: number
}

export interface MetricsSummary {
  period: string
  total_queries: number
  successful_queries: number
  failed_queries: number
  avg_latency_ms: number
}

const API_BASE = import.meta.env.VITE_API_URL || ''

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: { 'Content-Type': 'application/json', ...options?.headers },
    ...options,
  })
  const data = await res.json()
  if (!res.ok && res.status !== 202) {
    throw new Error(data.error || `Request failed: ${res.status}`)
  }
  return data
}

function sleep(ms: number) {
  return new Promise((resolve) => setTimeout(resolve, ms))
}

export async function submitQueryBackground(req: QueryRequest): Promise<QueryJobResponse> {
  return request<QueryJobResponse>('/api/v1/query', {
    method: 'POST',
    body: JSON.stringify({ ...req, async: true }),
  })
}

export async function pollQueryJob(jobId: string): Promise<QueryJobResponse> {
  return request<QueryJobResponse>(`/api/v1/query/jobs/${jobId}`)
}

export async function waitForQueryResult(
  jobId: string,
  onStage?: (stage: string) => void,
  maxAttempts = 60,
): Promise<QueryJobResponse> {
  for (let i = 0; i < maxAttempts; i++) {
    const job = await pollQueryJob(jobId)
    if (job.stage && onStage) {
      onStage(job.stage)
    }
    if (job.status === 'completed') {
      return job
    }
    if (job.status === 'failed') {
      throw new Error(job.error || 'Query failed')
    }
    await sleep(500)
  }
  throw new Error('Query timed out')
}

export async function fetchHistory(limit = 20): Promise<QueryLog[]> {
  const data = await request<{ history: QueryLog[] }>(`/api/v1/history?limit=${limit}`)
  return data.history || []
}

export async function submitFeedback(queryLogId: number, score: number): Promise<void> {
  await request('/api/v1/feedback', {
    method: 'POST',
    body: JSON.stringify({ query_log_id: queryLogId, score }),
  })
}

export async function fetchMetrics(): Promise<MetricsSummary> {
  return request<MetricsSummary>('/api/v1/metrics/summary')
}

export async function fetchHealth(): Promise<{ status: string; db: string }> {
  return request('/health')
}

export const STAGE_LABELS: Record<string, string> = {
  starting: 'Starting...',
  understanding: 'Understanding your question...',
  retrieving_context: 'Searching knowledge base (RAG)...',
  generating_sql: 'Generating SQL with LLM...',
  validating: 'Validating query safety...',
  executing: 'Running query in background...',
  building_chart: 'Building visualization...',
  done: 'Complete!',
}
