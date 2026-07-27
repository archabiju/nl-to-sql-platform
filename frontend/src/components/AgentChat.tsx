import { useState, useRef, useEffect } from 'react'
import {
  agentChat,
  AgentMessage,
  AgentChatResponse,
  AGENT_EXAMPLES,
  STEP_ICONS,
  TOOL_LABELS,
} from '../api/agent'
import ResultsChart from './ResultsChart'

interface Props {
  onResult?: (resp: AgentChatResponse) => void
}

export default function AgentChat({ onResult }: Props) {
  const [messages, setMessages] = useState<AgentMessage[]>([])
  const [input, setInput] = useState('')
  const [loading, setLoading] = useState(false)
  const [sessionId, setSessionId] = useState<string>()
  const [activeSteps, setActiveSteps] = useState<AgentChatResponse['steps']>([])
  const [expandedSteps, setExpandedSteps] = useState(true)
  const bottomRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: 'smooth' })
  }, [messages, activeSteps])

  async function sendMessage(text: string) {
    if (!text.trim() || loading) return

    setMessages((prev) => [...prev, { role: 'user', content: text }])
    setInput('')
    setLoading(true)
    setActiveSteps([])

    try {
      const resp = await agentChat(text, sessionId)
      setSessionId(resp.session_id)

      for (let i = 0; i < resp.steps.length; i++) {
        await sleep(180)
        setActiveSteps(resp.steps.slice(0, i + 1))
      }

      setMessages((prev) => [...prev, { role: 'agent', content: resp.answer, response: resp }])
      setActiveSteps([])
      onResult?.(resp)
    } catch (err) {
      const errMsg = err instanceof Error ? err.message : 'Agent failed'
      setMessages((prev) => [...prev, { role: 'agent', content: `Error: ${errMsg}` }])
    } finally {
      setLoading(false)
    }
  }

  const lastAgentResponse = [...messages].reverse().find((m) => m.response)?.response

  return (
    <div className="agent-panel">
      <div className="agent-header">
        <div>
          <h2>Agentic AI Assistant</h2>
          <p className="agent-subtitle">Plans → searches → generates SQL → analyzes → responds</p>
        </div>
        {sessionId && <span className="session-badge">● Live session</span>}
      </div>

      <div className="agent-messages">
        {messages.length === 0 && !loading && (
          <div className="agent-welcome">
            <div className="empty-icon">🤖</div>
            <p><strong>Hi! I'm your data analyst agent.</strong></p>
            <p className="muted">Ask me anything about your business data — I'll plan, query, and explain.</p>
            <div className="examples">
              {AGENT_EXAMPLES.map((q) => (
                <button key={q} className="chip" onClick={() => sendMessage(q)} disabled={loading}>{q}</button>
              ))}
            </div>
          </div>
        )}

        {messages.map((msg, i) => (
          <div key={i} className={`agent-msg ${msg.role}`}>
            <div className="msg-avatar">{msg.role === 'user' ? '👤' : '🤖'}</div>
            <div className="msg-body">
              <pre className="msg-text">{msg.content}</pre>
              {msg.response?.insights && msg.response.insights.length > 0 && (
                <div className="insights-box">
                  <strong>💡 Key Insights</strong>
                  <ul>{msg.response.insights.map((ins, j) => <li key={j}>{ins}</li>)}</ul>
                </div>
              )}
              {msg.response?.follow_ups && msg.response.follow_ups.length > 0 && (
                <div className="follow-ups">
                  <span>Try next:</span>
                  {msg.response.follow_ups.map((q) => (
                    <button key={q} className="chip" onClick={() => sendMessage(q)} disabled={loading}>{q}</button>
                  ))}
                </div>
              )}
            </div>
          </div>
        ))}

        {loading && activeSteps.length > 0 && (
          <div className="agent-steps-live">
            <button className="steps-toggle" onClick={() => setExpandedSteps(!expandedSteps)}>
              {expandedSteps ? '▼' : '▶'} Agent working — {activeSteps.length} steps
            </button>
            {expandedSteps && (
              <div className="steps-list">
                {activeSteps.map((step) => (
                  <div key={step.step} className={`step-item ${step.type}`}>
                    <span>{STEP_ICONS[step.type] || '•'}</span>
                    <div>
                      <span className="step-label">{step.tool ? TOOL_LABELS[step.tool] || step.tool : step.type}</span>
                      <span className="step-output">{truncate(step.output || step.input || '', 100)}</span>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}

        {loading && activeSteps.length === 0 && (
          <div className="agent-thinking">
            <div className="progress-spinner" />
            <span>Agent initializing...</span>
          </div>
        )}

        <div ref={bottomRef} />
      </div>

      {lastAgentResponse?.chart && lastAgentResponse.chart.type !== 'table' &&
        lastAgentResponse.rows && lastAgentResponse.rows.length > 0 && (
        <div className="agent-chart">
          <ResultsChart
            chart={lastAgentResponse.chart}
            columns={lastAgentResponse.columns || []}
            rows={lastAgentResponse.rows}
          />
        </div>
      )}

      <form className="agent-input-form" onSubmit={(e) => { e.preventDefault(); sendMessage(input) }}>
        <input
          value={input}
          onChange={(e) => setInput(e.target.value)}
          placeholder="Ask me anything about your data..."
          disabled={loading}
        />
        <button type="submit" disabled={loading || !input.trim()}>
          {loading ? 'Working...' : 'Send →'}
        </button>
      </form>
    </div>
  )
}

function sleep(ms: number) { return new Promise((r) => setTimeout(r, ms)) }
function truncate(s: string, n: number) { return s.length > n ? s.slice(0, n - 1) + '…' : s }
