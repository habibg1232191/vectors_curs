import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { studentApi } from '../../api/client'
import { PageHeader } from '../../components/PageHeader'
import { difficultyClass, difficultyLabel, formatDuration } from '../../utils/labels'

export function StudentTestsPage() {
  const [tests, setTests] = useState([])
  const [search, setSearch] = useState('')

  useEffect(() => {
    studentApi.tests().then(setTests)
  }, [])

  const filtered = tests.filter((t) => {
    const name = (t.name || t.title || '').toLowerCase()
    return !search || name.includes(search.toLowerCase())
  })

  return (
    <>
      <PageHeader title="Доступные тесты" actions={<input className="search" placeholder="Поиск…" value={search} onChange={(e) => setSearch(e.target.value)} />} />
      <div className="cards-grid">
        {filtered.map((t) => {
          const cls = t.classification
          return (
            <article key={t.id} className={`card test-card ${t.available === false ? 'disabled' : ''}`}>
              <h3>{t.name || t.title}</h3>
              <p className="muted">{t.description}</p>
              <div className="test-card-meta">
                <span className="badge">{t.available === false ? 'Недоступен' : 'Активен'}</span>
                {cls && <span className={`badge ${difficultyClass(cls.difficulty)}`}>{difficultyLabel(cls.difficulty)}</span>}
              </div>
              {cls && (
                <p className="muted test-classification-note">
                  {cls.exercise_count} заданий · {formatDuration(cls.estimated_time_sec)} · уверенность {Math.round((cls.confidence || 0) * 100)}%
                </p>
              )}
              {t.available !== false && (
                <Link to={`/student/tests/${t.id}/play`} className="btn btn-primary">Начать тест</Link>
              )}
            </article>
          )
        })}
        {filtered.length === 0 && <p className="muted">Нет доступных тестов</p>}
      </div>
    </>
  )
}
