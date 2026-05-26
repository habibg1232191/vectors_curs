import { useEffect, useState } from 'react'
import { studentApi } from '../../api/client'
import { PageHeader } from '../../components/PageHeader'

export function StudentResultsPage() {
  const [results, setResults] = useState([])
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    studentApi.results()
      .then(setResults)
      .catch((e) => setError(e.message))
      .finally(() => setLoading(false))
  }, [])

  return (
    <>
      <PageHeader title="История попыток" />
      {error && <p className="alert alert-error">{error}</p>}
      {loading && <p>Загрузка…</p>}
      {!loading && !error && results.length === 0 && (
        <p className="muted card">Пока нет завершённых попыток. Пройдите тест в разделе «Тесты».</p>
      )}
      {results.length > 0 && (
        <div className="table-wrap card">
          <table>
            <thead>
              <tr><th>Тест</th><th>Баллы</th><th>Из</th><th>Процент</th><th>Дата</th></tr>
            </thead>
            <tbody>
              {results.map((r) => (
                <tr key={r.attempt_id}>
                  <td>{r.test_name}</td>
                  <td>{r.score}</td>
                  <td>{r.max_score}</td>
                  <td>{(r.score_percent ?? 0).toFixed(1)}%</td>
                  <td>{r.completed_at ? new Date(r.completed_at).toLocaleString('ru') : '—'}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </>
  )
}
