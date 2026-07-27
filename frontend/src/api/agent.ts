import {
  ChartConfig,
  QueryResponse,
} from '../api/client'

export interface AgentStep {
  step: number
  type: 'plan' | 'tool' | 'think' | 'respond' | 'error'
  tool?: string
  input?: string
  output?: string
  metadata?: Record<string, unknown>
  timestamp: string
}

export interface AgentChatResponse {
  session_id: string
  answer: string
  steps: AgentStep[]
  sql?: string
  columns?: string[]
  rows?: Record<string, unknown>[]
  chart?: ChartConfig
  insights?: string[]
  follow_ups?: string[]
  latency_ms: number
  iterations: number
  self_corrected: boolean
}

export interface AgentMessage {
  role: 'user' | 'agent'
  content: string
  response?: AgentChatResponse
}

const API_BASE = import.meta.env.VITE_API_URL || ''

export async function agentChat(
  message: string,
  sessionId?: string,
): Promise<AgentChatResponse> {
  const res = await fetch(`${API_BASE}/api/v1/agent/chat`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ message, session_id: sessionId }),
  })
  const data = await res.json()
  if (!res.ok && !data.steps) {
    throw new Error(data.error || `Agent request failed: ${res.status}`)
  }
  return data
}

export function agentResultToQueryResponse(resp: AgentChatResponse): QueryResponse {
  return {
    request_id: resp.session_id,
    sql: resp.sql || '',
    columns: resp.columns,
    rows: resp.rows,
    row_count: resp.rows?.length || 0,
    latency_ms: resp.latency_ms,
    confidence: 0.9,
    rag_chunks_used: 0,
    chart: resp.chart,
  }
}

export const AGENT_EXAMPLES = [
  'What is the company revenue for the last 5 years?',
  'Analyze top customers and tell me who drives the most revenue',
  'Compare revenue across regions and recommend where to focus',
]

export const STEP_ICONS: Record<string, string> = {
  plan: '🎯',
  think: '🧠',
  tool: '🔧',
  respond: '💬',
  error: '⚠️',
}

export const TOOL_LABELS: Record<string, string> = {
  planner: 'Planning',
  search_knowledge: 'RAG Search',
  generate_sql: 'LLM SQL Generation',
  validate_sql: 'SQL Validation',
  execute_sql: 'Execute Query',
  analyze_results: 'Data Analysis',
  agent: 'Final Response',
}
