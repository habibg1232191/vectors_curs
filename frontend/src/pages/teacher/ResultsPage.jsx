import { useCallback, useEffect, useState } from 'react'
import { teacherApi } from '../../api/client'
import { PageHeader } from '../../components/PageHeader'
import { TrendChart } from '../../components/TrendChart'
import { downloadAuthenticated } from '../../utils/download'

export function TeacherResultsPage() {
  const [results, setResults] = useState([])
  const [tests, setTests] = useState([])
  const [groups, setGroups] = useState([])
  const [students, setStudents] = useState([])
  const [error, setError] = useState('')
  const [filters, setFilters] = useState({ test_id: '', group_id: '', student_id: '' })

  const loadMeta = async () => {
    const [t, g] = await Promise.all([teacherApi.tests(), teacherApi.groups()])
    setTests(t)
    setGroups(g)
  }

  const loadStudents = async (groupId) => {
    const list = await teacherApi.students(groupId || undefined)
    setStudents(list)
  }

  const load = useCallback(async () => {
    setError('')
    const params = {}
    if (filters.test_id) params.test_id = filters.test_id
    if (filters.group_id) params.group_id = filters.group_id
    if (filters.student_id) params.student_id = filters.student_id
    try {
      const data = await teacherApi.results(params)
      setResults(data)
    } catch (e) {
      setError(e.message)
    }
  }, [filters])

  useEffect(() => {
    loadMeta().catch((e) => setError(e.message))
    loadStudents()
    load()
  }, [load])

  useEffect(() => {
    loadStudents(filters.group_id)
    setFilters((f) => ({ ...f, student_id: '' }))
  }, [filters.group_id])

  const exportCsv = () => {
    downloadAuthenticated(`${teacherApi.exportResults(filters)}`, 'results.csv').catch((e) => setError(e.message))
  }

  return (
    <>
      <PageHeader title="Результаты студентов" actions={<button type="button" className="btn btn-secondary" onClick={exportCsv}>CSV</button>} />
      {error && <p className="alert alert-error">{error}</p>}
      <div className="filters card">
        <select value={filters.test_id} onChange={(e) => setFilters({ ...filters, test_id: e.target.value })}>
          <option value="">Все тесты</option>
          {tests.map((t) => <option key={t.id} value={t.id}>{t.name || t.title}</option>)}
        </select>
        <select value={filters.group_id} onChange={(e) => setFilters({ ...filters, group_id: e.target.value })}>
          <option value="">Все группы</option>
          {groups.map((g) => <option key={g.id} value={g.id}>{g.name}</option>)}
        </select>
        <select value={filters.student_id} onChange={(e) => setFilters({ ...filters, student_id: e.target.value })}>
          <option value="">Все студенты</option>
          {students.map((s) => <option key={s.id} value={s.id}>{s.name}</option>)}
        </select>
        <button type="button" className="btn btn-primary" onClick={load}>Применить</button>
      </div>
      <TrendChart points={results} title="Линия тренда по выбранным результатам" />
      <div className="table-wrap card">
        <table>
          <thead>
            <tr><th>Тест</th><th>Баллы</th><th>Макс</th><th>Процент</th><th>Время</th><th>Завершён</th></tr>
          </thead>
          <tbody>
            {results.map((r) => (
              <tr key={r.attempt_id || r.AttemptID}>
                <td>{r.test_name || r.TestName}</td>
                <td>{r.score}</td>
                <td>{r.max_score}</td>
                <td>{(r.score_percent ?? 0).toFixed(1)}%</td>
                <td>{r.time_spent_sec ? `${r.time_spent_sec} сек.` : '—'}</td>
                <td>{r.completed_at ? new Date(r.completed_at).toLocaleString('ru') : '—'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </>
  )
}
