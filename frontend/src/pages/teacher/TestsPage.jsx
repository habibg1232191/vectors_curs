import { useEffect, useState } from 'react'
import { teacherApi } from '../../api/client'
import { Modal } from '../../components/Modal'
import { PageHeader } from '../../components/PageHeader'
import { useToast } from '../../components/Toast'
import { difficultyClass, difficultyLabel, formatAnswer, formatDuration, operationLabel } from '../../utils/labels'

const emptyForm = () => ({
  name: '',
  description: '',
  group_id: '',
  discipline_id: '',
  start_date: '',
  end_date: '',
  exercise_ids: [],
})

export function TestsPage() {
  const { showToast } = useToast()
  const [tests, setTests] = useState([])
  const [exercises, setExercises] = useState([])
  const [groups, setGroups] = useState([])
  const [disciplines, setDisciplines] = useState([])
  const [open, setOpen] = useState(false)
  const [error, setError] = useState('')
  const [form, setForm] = useState(emptyForm())
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [deletingId, setDeletingId] = useState(null)

  const load = async () => {
    setLoading(true)
    try {
      const [t, e, g, d] = await Promise.all([
        teacherApi.tests(),
        teacherApi.exercises(),
        teacherApi.groups(),
        teacherApi.disciplines(),
      ])
      setTests(t)
      setExercises(e)
      setGroups(g)
      setDisciplines(d)
      setError('')
    } catch (e) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }
  useEffect(() => { load() }, [])

  const toggleEx = (id) => {
    setForm((f) => ({
      ...f,
      exercise_ids: f.exercise_ids.includes(id) ? f.exercise_ids.filter((x) => x !== id) : [...f.exercise_ids, id],
    }))
  }

  const save = async () => {
    setError('')
    if (!form.name.trim()) {
      setError('Укажите название теста')
      return
    }
    if (!form.group_id) {
      setError('Выберите группу')
      return
    }
    if (!form.discipline_id) {
      setError('Выберите дисциплину')
      return
    }
    try {
      setSaving(true)
      const body = {
        name: form.name,
        description: form.description,
        group_id: form.group_id,
        discipline_id: form.discipline_id,
        exercise_ids: form.exercise_ids,
        start_date: form.start_date ? new Date(form.start_date).toISOString() : null,
        end_date: form.end_date ? new Date(form.end_date).toISOString() : null,
      }
      await teacherApi.createTest(body)
      setOpen(false)
      setForm(emptyForm())
      showToast({ message: 'Тест создан' })
      await load()
    } catch (e) {
      setError(e.message)
      showToast({ message: e.message, type: 'error' })
    } finally {
      setSaving(false)
    }
  }

  const remove = async (id) => {
    if (!confirm('Удалить тест?')) return
    try {
      setDeletingId(id)
      await teacherApi.deleteTest(id)
      showToast({ message: 'Тест удален' })
      await load()
    } catch (e) {
      setError(e.message)
      showToast({ message: e.message, type: 'error' })
    } finally {
      setDeletingId(null)
    }
  }

  return (
    <>
      <PageHeader title="Тесты" actions={<button type="button" className="btn btn-primary" onClick={() => { setForm(emptyForm()); setOpen(true) }}>Добавить тест</button>} />
      {error && <p className="alert alert-error">{error}</p>}
      <div className="table-wrap card">
        <table>
          <thead>
            <tr><th>Название</th><th>Описание</th><th>Вопросов</th><th>Классификация</th><th>Доступен</th><th></th></tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={6} className="table-status">Загружаем тесты...</td>
              </tr>
            )}
            {!loading && tests.map((t) => {
              const cls = t.classification
              return (
                <tr key={t.id}>
                  <td>{t.name || t.title}</td>
                  <td>{t.description}</td>
                  <td>{t.count}</td>
                  <td>
                    {cls ? (
                      <div className="classification-cell">
                        <span className={`badge ${difficultyClass(cls.difficulty)}`}>{difficultyLabel(cls.difficulty)}</span>
                        <small className="muted">
                          {formatDuration(cls.estimated_time_sec)} · ср. {cls.average_difficulty} · {Math.round((cls.confidence || 0) * 100)}%
                        </small>
                      </div>
                    ) : '—'}
                  </td>
                  <td>{t.available ? 'да' : 'нет'}</td>
                  <td>
                    <button type="button" className="btn btn-sm btn-danger" onClick={() => remove(t.id)} disabled={deletingId === t.id}>
                      {deletingId === t.id ? 'Удаляем...' : 'Удалить'}
                    </button>
                  </td>
                </tr>
              )
            })}
            {!loading && tests.length === 0 && (
              <tr>
                <td colSpan={6} className="table-status">Тесты пока не созданы.</td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      <Modal open={open} title="Новый тест" onClose={() => setOpen(false)} wide>
        <div className="form">
          <label>Название<input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} /></label>
          <label>Описание<textarea value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} /></label>
          <label>
            Группа
            <select value={form.group_id} onChange={(e) => setForm({ ...form, group_id: e.target.value })}>
              <option value="">— выберите группу —</option>
              {groups.map((g) => <option key={g.id} value={g.id}>{g.name}</option>)}
            </select>
          </label>
          <label>
            Дисциплина
            <select value={form.discipline_id} onChange={(e) => setForm({ ...form, discipline_id: e.target.value })}>
              <option value="">— выберите дисциплину —</option>
              {disciplines.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}
            </select>
          </label>
          <label>Начало<input type="datetime-local" value={form.start_date} onChange={(e) => setForm({ ...form, start_date: e.target.value })} /></label>
          <label>Окончание<input type="datetime-local" value={form.end_date} onChange={(e) => setForm({ ...form, end_date: e.target.value })} /></label>
          <section className="exercise-picker">
            <div className="exercise-picker-header">
              <div>
                <h3>Упражнения в тесте</h3>
                <p className="muted">Выберите задания, которые увидит студент.</p>
              </div>
              <span className="badge">{form.exercise_ids.length} выбрано</span>
            </div>
            <div className="exercise-options">
              {exercises.map((ex) => {
                const checked = form.exercise_ids.includes(ex.id)
                return (
                  <label key={ex.id} className={`exercise-option ${checked ? 'selected' : ''}`}>
                    <input type="checkbox" checked={checked} onChange={() => toggleEx(ex.id)} />
                    <span className="exercise-option-body">
                      <span className="exercise-option-top">
                        <strong>{operationLabel(ex.operation)}</strong>
                        <span className="badge">{difficultyLabel(ex.difficulty)}</span>
                      </span>
                      <span className="exercise-vectors">
                        A({ex.a_x}, {ex.a_y}, {ex.a_z}) · B({ex.b_x}, {ex.b_y}, {ex.b_z})
                      </span>
                      <span className="exercise-answer">Ответ: {formatAnswer(ex.correct_answer)}</span>
                    </span>
                  </label>
                )
              })}
              {exercises.length === 0 && (
                <div className="empty-state">Сначала создайте упражнения в банке векторных упражнений.</div>
              )}
            </div>
          </section>
          <button type="button" className="btn btn-primary" onClick={save} disabled={saving}>
            {saving ? 'Сохраняем...' : 'Сохранить'}
          </button>
        </div>
      </Modal>
    </>
  )
}
