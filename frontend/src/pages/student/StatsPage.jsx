import { useEffect, useState } from 'react'
import { studentApi } from '../../api/client'
import { PageHeader } from '../../components/PageHeader'
import { TrendChart } from '../../components/TrendChart'

export function StudentStatsPage() {
  const [stats, setStats] = useState(null)
  const [error, setError] = useState('')

  useEffect(() => {
    studentApi.stats()
      .then(setStats)
      .catch((e) => setError(e.message))
  }, [])

  if (error) return <p className="alert alert-error">{error}</p>
  if (!stats) return <p>Загрузка…</p>

  const totalAnswers = stats.total_answers ?? 0
  const correctAnswers = stats.correct_answers ?? stats.solved_exercises ?? 0

  return (
    <>
      <PageHeader title="Личная статистика" />
      <div className="stats-grid">
        <div className="stat-card">
          <span className="stat-value">{stats.attempts_count ?? 0}</span>
          <span className="stat-label">Завершённых тестов</span>
        </div>
        <div className="stat-card">
          <span className="stat-value">{totalAnswers}</span>
          <span className="stat-label">Отвечено заданий</span>
        </div>
        <div className="stat-card">
          <span className="stat-value">{correctAnswers}</span>
          <span className="stat-label">Правильных ответов</span>
        </div>
        <div className="stat-card">
          <span className="stat-value">{stats.average_score?.toFixed(1) ?? '0.0'}%</span>
          <span className="stat-label">Точность</span>
        </div>
        <div className="stat-card">
          <span className="stat-value">{stats.error_rate_percent?.toFixed(1) ?? '0.0'}%</span>
          <span className="stat-label">Доля ошибок</span>
        </div>
      </div>
      <TrendChart points={stats.trend || []} title="Линия тренда успеваемости" />
    </>
  )
}
