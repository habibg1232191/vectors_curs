import { useEffect, useState } from 'react'
import { teacherApi } from '../../api/client'
import { Modal } from '../../components/Modal'
import { PageHeader } from '../../components/PageHeader'
import { useToast } from '../../components/Toast'
import { VectorViewer3D } from '../../components/VectorViewer3D'
import { DIFFICULTIES, OPERATIONS, difficultyLabel, operationLabel } from '../../utils/labels'

const empty = () => ({
  a_x: 1, a_y: 2, a_z: 3, b_x: 4, b_y: 5, b_z: 6, operation: 'scalar_product', difficulty: 'medium',
})

export function ExercisesPage() {
  const { showToast } = useToast()
  const [list, setList] = useState([])
  const [form, setForm] = useState(empty())
  const [open, setOpen] = useState(false)
  const [show3d, setShow3d] = useState(null)
  const [search, setSearch] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [randomizing, setRandomizing] = useState(false)
  const [deletingId, setDeletingId] = useState(null)

  const load = async () => {
    setLoading(true)
    try {
      const data = await teacherApi.exercises()
      setList(data)
      setError('')
    } catch (e) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }
  useEffect(() => { load() }, [])

  const set = (k) => (e) => setForm({ ...form, [k]: e.target.type === 'number' ? +e.target.value : e.target.value })

  const save = async () => {
    setError('')
    setSaving(true)
    try {
      await teacherApi.createExercise(form)
      setOpen(false)
      setForm(empty())
      showToast({ message: 'Упражнение создано' })
      await load()
    } catch (e) {
      setError(e.message)
      showToast({ message: e.message, type: 'error' })
    } finally {
      setSaving(false)
    }
  }

  const random = async () => {
    setRandomizing(true)
    setError('')
    try {
      const ex = await teacherApi.randomExercise(form.difficulty, form.operation)
      setForm({
        a_x: ex.a_x, a_y: ex.a_y, a_z: ex.a_z,
        b_x: ex.b_x, b_y: ex.b_y, b_z: ex.b_z,
        operation: ex.operation, difficulty: ex.difficulty,
      })
      setOpen(true)
      showToast({ message: 'Случайные векторы готовы. Нажмите «Сохранить», чтобы добавить упражнение.' })
    } catch (e) {
      setError(e.message)
      showToast({ message: e.message, type: 'error' })
    } finally {
      setRandomizing(false)
    }
  }

  const remove = async (id) => {
    if (confirm('Удалить упражнение?')) {
      setDeletingId(id)
      try {
        await teacherApi.deleteExercise(id)
        showToast({ message: 'Упражнение удалено' })
        await load()
      } catch (e) {
        setError(e.message)
        showToast({ message: e.message, type: 'error' })
      } finally {
        setDeletingId(null)
      }
    }
  }

  const filtered = list.filter((ex) => {
    const q = search.toLowerCase()
    return !q || operationLabel(ex.operation).toLowerCase().includes(q) || String(ex.id).includes(q)
  })

  return (
    <>
      {error && <p className="alert alert-error">{error}</p>}
      <PageHeader
        title="Банк векторных упражнений"
        actions={
          <>
            <input className="search" placeholder="Поиск…" value={search} onChange={(e) => setSearch(e.target.value)} />
            <select className="select-inline" value={form.operation} onChange={set('operation')} aria-label="Операция для генерации">
              {OPERATIONS.map((o) => <option key={o.value} value={o.value}>{o.label}</option>)}
            </select>
            <select className="select-inline" value={form.difficulty} onChange={set('difficulty')} aria-label="Сложность для генерации">
              {DIFFICULTIES.map((d) => <option key={d.value} value={d.value}>{d.label}</option>)}
            </select>
            <button type="button" className="btn btn-secondary" onClick={random} disabled={randomizing}>
              {randomizing ? 'Генерируем...' : 'Случайные векторы'}
            </button>
            <button type="button" className="btn btn-primary" onClick={() => { setForm(empty()); setOpen(true) }}>Создать</button>
          </>
        }
      />
      <div className="table-wrap card">
        <table>
          <thead>
            <tr><th>ID</th><th>Векторы</th><th>Операция</th><th>Сложность</th><th>Ответ</th><th></th></tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={6} className="table-status">Загружаем упражнения...</td>
              </tr>
            )}
            {!loading && filtered.map((ex) => (
              <tr key={ex.id}>
                <td>{ex.id?.slice(0, 8)}…</td>
                <td>A({ex.a_x},{ex.a_y},{ex.a_z}) B({ex.b_x},{ex.b_y},{ex.b_z})</td>
                <td>{operationLabel(ex.operation)}</td>
                <td>{difficultyLabel(ex.difficulty)}</td>
                <td>{ex.correct_answer ?? ex.answer_scalar ?? 'вектор'}</td>
                <td className="actions-cell">
                  <button type="button" className="btn btn-sm" onClick={() => setShow3d(ex)}>3D</button>
                  <button type="button" className="btn btn-sm btn-danger" onClick={() => remove(ex.id)} disabled={deletingId === ex.id}>
                    {deletingId === ex.id ? 'Удаляем...' : 'Удалить'}
                  </button>
                </td>
              </tr>
            ))}
            {!loading && filtered.length === 0 && (
              <tr>
                <td colSpan={6} className="table-status">Нет упражнений под текущий поиск.</td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      <Modal open={open} title="Создать упражнение" onClose={() => setOpen(false)} wide>
        <div className="grid-2">
          <div className="form">
            <h4>Вектор A</h4>
            <div className="row-3">
              <label>x<input type="number" step="any" value={form.a_x} onChange={set('a_x')} /></label>
              <label>y<input type="number" step="any" value={form.a_y} onChange={set('a_y')} /></label>
              <label>z<input type="number" step="any" value={form.a_z} onChange={set('a_z')} /></label>
            </div>
            <h4>Вектор B</h4>
            <div className="row-3">
              <label>x<input type="number" step="any" value={form.b_x} onChange={set('b_x')} /></label>
              <label>y<input type="number" step="any" value={form.b_y} onChange={set('b_y')} /></label>
              <label>z<input type="number" step="any" value={form.b_z} onChange={set('b_z')} /></label>
            </div>
            <label>Операция<select value={form.operation} onChange={set('operation')}>{OPERATIONS.map((o) => <option key={o.value} value={o.value}>{o.label}</option>)}</select></label>
            <label>Сложность<select value={form.difficulty} onChange={set('difficulty')}>{DIFFICULTIES.map((d) => <option key={d.value} value={d.value}>{d.label}</option>)}</select></label>
            <button type="button" className="btn btn-primary" onClick={save} disabled={saving}>
              {saving ? 'Сохраняем...' : 'Сохранить'}
            </button>
          </div>
          <VectorViewer3D ax={form.a_x} ay={form.a_y} az={form.a_z} bx={form.b_x} by={form.b_y} bz={form.b_z} />
        </div>
      </Modal>
      <Modal open={!!show3d} title="3D визуализация" onClose={() => setShow3d(null)} wide>
        {show3d && (
          <VectorViewer3D
            ax={show3d.a_x} ay={show3d.a_y} az={show3d.a_z}
            bx={show3d.b_x} by={show3d.b_y} bz={show3d.b_z}
          />
        )}
      </Modal>
    </>
  )
}
