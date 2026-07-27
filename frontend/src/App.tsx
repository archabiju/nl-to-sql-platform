import { useEffect, useState } from 'react'
import {
  fetchHealth,
  fetchHistory,
  fetchMetrics,
  submitFeedback,
  submitQueryBackground,
  waitForQueryResult,
  STAGE_LABELS,
  QueryLog,
  QueryResponse,
  MetricsSummary,
} from './api/client'
import ResultsChart from './components/ResultsChart'
import AgentChat from './components/AgentChat'
import Login from './components/Login'
import UserManagement from './components/UserManagement'
import { AgentChatResponse, agentResultToQueryResponse } from './api/agent'
import { useAuth } from './context/AuthContext'
import { ROLE_LABELS } from './api/auth'

type Mode = 'agent' | 'query'

const EXAMPLE_QUESTIONS = [
  { text: 'What is the company revenue for the last 5 years?', icon: '📈' },
  { text: 'Show top 10 customers by revenue', icon: '🏆' },
  { text: 'Orders grouped by region', icon: '🌍' },
  { text: 'Show monthly revenue trend', icon: '📊' },
  { text: 'Show recent orders', icon: '🕐' },
]

const STAGE_ORDER = ['starting', 'understanding', 'retrieving_context', 'generating_sql', 'validating', 'executing', 'building_chart', 'done']

export default function App() {
  const { user, permissions, loading: authLoading, logout } = useAuth()
  const [question, setQuestion] = useState('')
  const [loading, setLoading] = useState(false)
  const [stage, setStage] = useState('')
  const [result, setResult] = useState<QueryResponse | null>(null)
  const [queryLogId, setQueryLogId] = useState<number | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [history, setHistory] = useState<QueryLog[]>([])
  const [metrics, setMetrics] = useState<MetricsSummary | null>(null)
  const [health, setHealth] = useState<string>('checking...')
  const [mode, setMode] = useState<Mode>('query')

  useEffect(() => {
    if (user) loadDashboard()
  }, [user])

  if (authLoading) {
    return <div className="login-page"><div className="pulse-ring" /></div>
  }

  if (!user) {
    return <Login />
  }

  const canQuery = permissions?.can_query ?? false

  async function loadDashboard() {
    try {
      const [h, m, hist] = await Promise.all([fetchHealth(), fetchMetrics(), fetchHistory(15)])
      setHealth(h.db === 'ok' ? 'Connected' : h.status)
      setMetrics(m)
      setHistory(hist)
    } catch {
      setHealth('Offline')
    }
  }

  async function runQuery(q: string) {
    if (!q.trim() || loading) return
    setQuestion(q)
    setLoading(true)
    setError(null)
    setResult(null)
    setQueryLogId(null)
    setStage('starting')

    try {
      const job = await submitQueryBackground({ question: q })
      const completed = await waitForQueryResult(job.job_id, setStage)
      if (completed.result) {
        setResult(completed.result)
        setQueryLogId(completed.query_log_id ?? null)
      }
      await loadDashboard()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Query failed')
    } finally {
      setLoading(false)
      setStage('')
    }
  }

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    await runQuery(question)
  }

  async function handleFeedback(score: number) {
    if (!queryLogId) return
    await submitFeedback(queryLogId, score)
    await loadDashboard()
  }

  function handleAgentResult(resp: AgentChatResponse) {
    setResult(agentResultToQueryResponse(resp))
    setError(null)
    loadDashboard()
  }

  const hasChart = result?.chart && result.chart.type !== 'table' && result.rows && result.rows.length > 0
  const isOnline = health === 'Connected'
  const stageIndex = STAGE_ORDER.indexOf(stage)

  return (
    <div className="app-shell">
      <div className="bg-glow bg-glow-1" />
      <div className="bg-glow bg-glow-2" />

      <aside className="sidebar">
        <div className="brand">
          <div className="brand-icon">⚡</div>
          <div>
            <h1>InsightSQL</h1>
            <p>NL → SQL Analytics</p>
          </div>
        </div>

        <nav className="nav">
          <button className={`nav-item ${mode === 'query' ? 'active' : ''}`} onClick={() => setMode('query')}>
            <span className="nav-icon">🔍</span>
            <span>Quick Query</span>
          </button>
          <button className={`nav-item ${mode === 'agent' ? 'active' : ''}`} onClick={() => setMode('agent')}>
            <span className="nav-icon">🤖</span>
            <span>Agentic AI</span>
          </button>
        </nav>

        <div className="sidebar-footer">
          <div className="user-profile">
            <div className="user-avatar">{user.full_name.charAt(0)}</div>
            <div>
              <strong>{user.full_name}</strong>
              <span>{user.department_name || 'All Departments'}</span>
              <span className={`role-tag ${user.role}`}>{ROLE_LABELS[user.role]}</span>
            </div>
          </div>
          <button className="logout-btn" onClick={logout}>Sign Out</button>
          <div className={`status-pill ${isOnline ? 'online' : 'offline'}`}>
            <span className="status-dot" />
            {health}
          </div>
          <div className="obs-links">
            <a href="http://localhost:9090" target="_blank" rel="noreferrer">Prometheus</a>
            <a href="http://localhost:3001" target="_blank" rel="noreferrer">Grafana</a>
            <a href="http://localhost:16686" target="_blank" rel="noreferrer">Jaeger</a>
          </div>
        </div>
      </aside>

      <main className="main">
        <header className="topbar">
          <div>
            <h2>{mode === 'agent' ? 'AI Agent Assistant' : 'Analytics Dashboard'}</h2>
            <p className="topbar-sub">
              {mode === 'agent'
                ? 'Autonomous agent with planning, tools & self-correction'
                : 'Ask business questions in plain English — get charts instantly'}
            </p>
          </div>
          {metrics && (
            <div className="topbar-stats">
              <StatPill label="Queries" value={metrics.total_queries} />
              <StatPill label="Success" value={`${metrics.successful_queries}`} accent="green" />
              <StatPill label="Latency" value={`${Math.round(metrics.avg_latency_ms)}ms`} accent="purple" />
            </div>
          )}
        </header>

        {mode === 'agent' ? (
          canQuery ? (
            <section className="card agent-card">
              <AgentChat onResult={handleAgentResult} />
            </section>
          ) : (
            <section className="card"><p className="muted center">View-only access — you cannot run the AI agent.</p></section>
          )
        ) : (
          <div className="dashboard-grid">
            {canQuery ? (
            <section className="card query-card">
              <div className="card-head">
                <h3>Ask a question</h3>
                <span className="card-badge">Powered by RAG + LLM</span>
              </div>

              <form onSubmit={handleSubmit} className="query-form">
                <div className="search-box">
                  <span className="search-icon">💬</span>
                  <textarea
                    value={question}
                    onChange={(e) => setQuestion(e.target.value)}
                    placeholder="What is the company revenue for the last 5 years?"
                    rows={2}
                    disabled={loading}
                  />
                </div>
                <button type="submit" className="btn-primary" disabled={loading || !question.trim()}>
                  {loading ? (
                    <>
                      <span className="btn-spinner" />
                      Analyzing...
                    </>
                  ) : (
                    <>Run Analysis →</>
                  )}
                </button>
              </form>

              {loading && stage && (
                <div className="stage-tracker">
                  {STAGE_ORDER.filter(s => s !== 'starting').map((s, i) => (
                    <div key={s} className={`stage-step ${stageIndex >= i ? 'active' : ''} ${stage === s ? 'current' : ''}`}>
                      <div className="stage-dot">{stageIndex > i ? '✓' : i + 1}</div>
                      <span>{STAGE_LABELS[s]?.replace('...', '') || s}</span>
                    </div>
                  ))}
                </div>
              )}

              <div className="suggestions">
                <span className="suggestions-label">Suggested questions</span>
                <div className="suggestion-grid">
                  {EXAMPLE_QUESTIONS.map(({ text, icon }) => (
                    <button
                      key={text}
                      type="button"
                      className="suggestion-card"
                      onClick={() => runQuery(text)}
                      disabled={loading}
                    >
                      <span className="suggestion-icon">{icon}</span>
                      <span>{text}</span>
                    </button>
                  ))}
                </div>
              </div>
            </section>
            ) : (
            <section className="card query-card view-only-notice">
              <div className="empty-hero">
                <div className="empty-icon">👁️</div>
                <h3>View Only Access</h3>
                <p>You can view query history and results below, but cannot run new queries.</p>
              </div>
            </section>
            )}

            <section className="card results-card">
              {error && <div className="alert alert-error">{error}</div>}

              {!result && !error && !loading && (
                <div className="empty-hero">
                  <div className="empty-icon">📊</div>
                  <h3>Your insights will appear here</h3>
                  <p>Ask a question or pick a suggestion to generate SQL, charts, and analysis.</p>
                </div>
              )}

              {loading && !result && (
                <div className="empty-hero loading-hero">
                  <div className="pulse-ring" />
                  <h3>Working on your question...</h3>
                  <p>{STAGE_LABELS[stage] || 'Processing'}</p>
                </div>
              )}

              {result && (
                <div className="results-content">
                  <div className="results-header">
                    <div>
                      <h3>{result.chart?.title || 'Query Results'}</h3>
                      {result.explanation && <p className="results-desc">{result.explanation}</p>}
                    </div>
                    <div className="result-badges">
                      <Badge label={`${result.row_count} rows`} />
                      <Badge label={`${result.latency_ms} ms`} />
                      <Badge label={`${(result.confidence * 100).toFixed(0)}% match`} variant="accent" />
                    </div>
                  </div>

                  {hasChart && result.chart && result.columns && result.rows && (
                    <ResultsChart chart={result.chart} columns={result.columns} rows={result.rows} />
                  )}

                  {result.rows && result.rows.length > 0 && (
                    <details className="collapse-panel" open={!hasChart}>
                      <summary>
                        <span>📋 Data Table</span>
                        <span className="collapse-meta">{result.row_count} rows</span>
                      </summary>
                      <ResultsTable columns={result.columns || []} rows={result.rows} />
                    </details>
                  )}

                  <details className="collapse-panel">
                    <summary>
                      <span>⚙️ Generated SQL</span>
                    </summary>
                    <pre className="sql-block">{result.sql}</pre>
                  </details>

                  {queryLogId && (
                    <div className="feedback-bar">
                      <span>Was this helpful?</span>
                      <button className="feedback-btn" onClick={() => handleFeedback(1)}>👍 Yes</button>
                      <button className="feedback-btn" onClick={() => handleFeedback(-1)}>👎 No</button>
                    </div>
                  )}
                </div>
              )}
            </section>
          </div>
        )}

        {result && mode === 'agent' && (
          <section className="card results-card agent-results">
            <div className="results-header">
              <h3>{result.chart?.title || 'Latest Results'}</h3>
            </div>
            {hasChart && result.chart && result.columns && result.rows && (
              <ResultsChart chart={result.chart} columns={result.columns} rows={result.rows} />
            )}
          </section>
        )}

        <UserManagement />

        <section className="card history-card">
          <div className="card-head">
            <h3>Recent Questions</h3>
            <span className="card-badge">{history.length} queries</span>
          </div>
          {history.length === 0 ? (
            <p className="muted center">No queries yet — ask your first question above.</p>
          ) : (
            <div className="history-list">
              {history.map((log) => (
                <button
                  key={log.id}
                  className="history-item"
                  onClick={() => { setMode('query'); setQuestion(log.question); runQuery(log.question) }}
                >
                  <div className="history-main">
                    <span className="history-q">{log.question}</span>
                    <span className="history-meta">
                      {new Date(log.created_at).toLocaleString()} · {log.row_count} rows · {log.latency_ms}ms
                    </span>
                  </div>
                  <span className={`status-tag ${log.status}`}>{log.status}</span>
                </button>
              ))}
            </div>
          )}
        </section>
      </main>
    </div>
  )
}

function StatPill({ label, value, accent }: { label: string; value: string | number; accent?: string }) {
  return (
    <div className={`stat-pill ${accent || ''}`}>
      <span className="stat-value">{value}</span>
      <span className="stat-label">{label}</span>
    </div>
  )
}

function Badge({ label, variant }: { label: string; variant?: string }) {
  return <span className={`badge ${variant || ''}`}>{label}</span>
}

function ResultsTable({ columns, rows }: { columns: string[]; rows: Record<string, unknown>[] }) {
  return (
    <div className="table-wrap">
      <table>
        <thead>
          <tr>{columns.map((c) => <th key={c}>{c.replace(/_/g, ' ')}</th>)}</tr>
        </thead>
        <tbody>
          {rows.map((row, i) => (
            <tr key={i}>
              {columns.map((c) => (
                <td key={c}>{formatCell(row[c], c)}</td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

function formatCell(value: unknown, col: string): string {
  if (value === null || value === undefined) return '—'
  if (typeof value === 'number') {
    const lower = col.toLowerCase()
    if (lower.includes('revenue') || lower.includes('amount') || lower.includes('total') || lower.includes('price')) {
      return `$${value.toLocaleString(undefined, { maximumFractionDigits: 0 })}`
    }
    return value.toLocaleString()
  }
  return String(value)
}
