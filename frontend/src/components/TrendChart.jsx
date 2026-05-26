function normalizePoints(points) {
  return (points || [])
    .map((point, index) => ({
      index: point.index ?? index + 1,
      label: point.test_name || point.name || `Тест ${index + 1}`,
      score: Number(point.score_percent ?? point.score ?? 0),
      trend: point.trend_percent == null ? null : Number(point.trend_percent),
      completedAt: point.completed_at,
    }))
    .filter((point) => Number.isFinite(point.score))
    .sort((a, b) => {
      if (a.completedAt && b.completedAt) return new Date(a.completedAt) - new Date(b.completedAt)
      return a.index - b.index
    })
    .map((point, index) => ({ ...point, index: index + 1 }))
}

function applyTrend(points) {
  if (points.length === 0) return []
  if (points.every((point) => point.trend != null)) return points
  if (points.length === 1) return points.map((point) => ({ ...point, trend: point.score }))

  const n = points.length
  const sums = points.reduce((acc, point) => {
    const x = point.index
    const y = point.score
    acc.x += x
    acc.y += y
    acc.xy += x * y
    acc.xx += x * x
    return acc
  }, { x: 0, y: 0, xy: 0, xx: 0 })

  const denominator = n * sums.xx - sums.x * sums.x
  if (denominator === 0) return points.map((point) => ({ ...point, trend: point.score }))

  const slope = (n * sums.xy - sums.x * sums.y) / denominator
  const intercept = (sums.y - slope * sums.x) / n
  return points.map((point) => ({
    ...point,
    trend: Math.max(0, Math.min(100, intercept + slope * point.index)),
  }))
}

function polyline(points, width, height, pad, key) {
  if (points.length === 0) return ''
  const maxIndex = Math.max(1, points.length - 1)
  return points.map((point, index) => {
    const x = pad + (index / maxIndex) * (width - pad * 2)
    const y = pad + ((100 - point[key]) / 100) * (height - pad * 2)
    return `${x.toFixed(1)},${y.toFixed(1)}`
  }).join(' ')
}

export function TrendChart({ points, title = 'Линия тренда' }) {
  const chartPoints = applyTrend(normalizePoints(points))
  const width = 640
  const height = 260
  const pad = 34

  if (chartPoints.length < 2) {
    return (
      <section className="card trend-card">
        <div className="trend-head">
          <h3>{title}</h3>
          <span className="muted">Недостаточно данных</span>
        </div>
        <p className="muted">Линия тренда появится после двух и более завершённых тестов.</p>
      </section>
    )
  }

  const first = chartPoints[0].score
  const last = chartPoints[chartPoints.length - 1].score
  const delta = last - first

  return (
    <section className="card trend-card">
      <div className="trend-head">
        <div>
          <h3>{title}</h3>
          <p className="muted">Процент выполнения по завершённым попыткам</p>
        </div>
        <span className={`trend-delta ${delta >= 0 ? 'positive' : 'negative'}`}>
          {delta >= 0 ? '+' : ''}{delta.toFixed(1)}%
        </span>
      </div>
      <svg className="trend-svg" viewBox={`0 0 ${width} ${height}`} role="img" aria-label={title}>
        {[0, 25, 50, 75, 100].map((value) => {
          const y = pad + ((100 - value) / 100) * (height - pad * 2)
          return (
            <g key={value}>
              <line x1={pad} y1={y} x2={width - pad} y2={y} className="trend-grid-line" />
              <text x={8} y={y + 4} className="trend-axis-label">{value}</text>
            </g>
          )
        })}
        <polyline points={polyline(chartPoints, width, height, pad, 'score')} className="trend-score-line" />
        <polyline points={polyline(chartPoints, width, height, pad, 'trend')} className="trend-line" />
        {chartPoints.map((point, index) => {
          const x = pad + (index / Math.max(1, chartPoints.length - 1)) * (width - pad * 2)
          const y = pad + ((100 - point.score) / 100) * (height - pad * 2)
          return (
            <circle key={`${point.label}-${index}`} cx={x} cy={y} r="4.5" className="trend-point">
              <title>{point.label}: {point.score.toFixed(1)}%</title>
            </circle>
          )
        })}
      </svg>
      <div className="trend-legend">
        <span><i className="legend-score" />Результаты</span>
        <span><i className="legend-trend" />Линия тренда</span>
      </div>
    </section>
  )
}
