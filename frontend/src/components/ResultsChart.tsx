import { ChartConfig } from '../api/client'

interface Props {
  chart: ChartConfig
  columns: string[]
  rows: Record<string, unknown>[]
}

const CHART_COLORS = ['#6366f1', '#8b5cf6', '#a78bfa', '#c4b5fd', '#818cf8']

export default function ResultsChart({ chart, columns, rows }: Props) {
  const xKey = chart.x_axis || columns[0]
  const yKey = chart.y_axis || columns[1]
  const isCurrency = isMoneyColumn(yKey)

  const data = rows.map((row) => ({
    label: String(row[xKey] ?? ''),
    value: toNumber(row[yKey]),
  }))

  const maxVal = Math.max(...data.map((d) => d.value), 1)
  const width = 720
  const height = 320
  const padL = 64
  const padR = 28
  const padT = 32
  const padB = 56
  const chartW = width - padL - padR
  const chartH = height - padT - padB

  const format = (n: number) => formatValue(n, isCurrency)

  if (chart.type === 'line') {
    const points = data.map((d, i) => {
      const x = padL + (i / Math.max(data.length - 1, 1)) * chartW
      const y = padT + chartH - (d.value / maxVal) * chartH
      return { x, y, ...d }
    })
    const pathD = points.map((p, i) => `${i === 0 ? 'M' : 'L'} ${p.x} ${p.y}`).join(' ')
    const areaD = `${pathD} L ${points[points.length - 1].x} ${padT + chartH} L ${points[0].x} ${padT + chartH} Z`

    return (
      <div className="chart-container">
        <div className="chart-header">
          <div>
            <h3 className="chart-title">{chart.title}</h3>
            {chart.summary && <p className="chart-summary">{chart.summary}</p>}
          </div>
          <span className="chart-type-badge">Line Chart</span>
        </div>
        <svg viewBox={`0 0 ${width} ${height}`} className="chart-svg" role="img">
          <defs>
            <linearGradient id="lineGrad" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="#6366f1" stopOpacity="0.35" />
              <stop offset="100%" stopColor="#6366f1" stopOpacity="0" />
            </linearGradient>
          </defs>
          {[0, 0.25, 0.5, 0.75, 1].map((pct) => {
            const y = padT + chartH * (1 - pct)
            return (
              <g key={pct}>
                <line x1={padL} y1={y} x2={width - padR} y2={y} className="chart-grid-line" />
                <text x={padL - 10} y={y + 4} textAnchor="end" className="chart-axis-label">
                  {format(maxVal * pct)}
                </text>
              </g>
            )
          })}
          <path d={areaD} fill="url(#lineGrad)" />
          <path d={pathD} fill="none" stroke="#818cf8" strokeWidth="3" strokeLinecap="round" strokeLinejoin="round" />
          {points.map((p, i) => (
            <g key={i}>
              <circle cx={p.x} cy={p.y} r="6" fill="#6366f1" stroke="#0f0f14" strokeWidth="2" />
              <text x={p.x} y={height - 16} textAnchor="middle" className="chart-x-label">{p.label}</text>
              <text x={p.x} y={p.y - 12} textAnchor="middle" className="chart-value-label">{format(p.value)}</text>
            </g>
          ))}
        </svg>
      </div>
    )
  }

  const barW = (chartW / Math.max(data.length, 1)) * 0.62
  const gap = chartW / Math.max(data.length, 1)

  return (
    <div className="chart-container">
      <div className="chart-header">
        <div>
          <h3 className="chart-title">{chart.title}</h3>
          {chart.summary && <p className="chart-summary">{chart.summary}</p>}
        </div>
        <span className="chart-type-badge">Bar Chart</span>
      </div>
      <svg viewBox={`0 0 ${width} ${height}`} className="chart-svg" role="img">
        <defs>
          {CHART_COLORS.map((color, i) => (
            <linearGradient key={i} id={`barGrad${i}`} x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor={color} stopOpacity="1" />
              <stop offset="100%" stopColor={color} stopOpacity="0.6" />
            </linearGradient>
          ))}
        </defs>
        {[0, 0.25, 0.5, 0.75, 1].map((pct) => {
          const y = padT + chartH * (1 - pct)
          return (
            <g key={pct}>
              <line x1={padL} y1={y} x2={width - padR} y2={y} className="chart-grid-line" />
              <text x={padL - 10} y={y + 4} textAnchor="end" className="chart-axis-label">
                {format(maxVal * pct)}
              </text>
            </g>
          )
        })}
        {data.map((d, i) => {
          const barH = (d.value / maxVal) * chartH
          const x = padL + i * gap + (gap - barW) / 2
          const y = padT + chartH - barH
          return (
            <g key={i}>
              <rect x={x} y={y} width={barW} height={barH} fill={`url(#barGrad${i % CHART_COLORS.length})`} rx="6" />
              <text x={x + barW / 2} y={height - 16} textAnchor="middle" className="chart-x-label">
                {truncate(d.label, 12)}
              </text>
              <text x={x + barW / 2} y={y - 8} textAnchor="middle" className="chart-value-label">
                {format(d.value)}
              </text>
            </g>
          )
        })}
      </svg>
    </div>
  )
}

function isMoneyColumn(col: string): boolean {
  const lower = col.toLowerCase()
  return lower.includes('revenue') || lower.includes('amount') || lower.includes('total') || lower.includes('price') || lower.includes('sales')
}

function toNumber(v: unknown): number {
  if (typeof v === 'number') return v
  if (typeof v === 'string') return parseFloat(v) || 0
  return 0
}

function formatValue(n: number, currency: boolean): string {
  if (currency) {
    if (n >= 1_000_000) return `$${(n / 1_000_000).toFixed(1)}M`
    if (n >= 1_000) return `$${(n / 1_000).toFixed(0)}K`
    return `$${n.toLocaleString(undefined, { maximumFractionDigits: 0 })}`
  }
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`
  if (n >= 1_000) return `${(n / 1_000).toFixed(1)}K`
  return n.toLocaleString(undefined, { maximumFractionDigits: 0 })
}

function truncate(s: string, max: number): string {
  return s.length > max ? s.slice(0, max - 1) + '…' : s
}
