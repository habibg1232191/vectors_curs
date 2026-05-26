import { useCallback, useEffect, useState } from 'react'
import { teacherApi } from '../../api/client'
import { Modal } from '../../components/Modal'
import { PageHeader } from '../../components/PageHeader'
import { useToast } from '../../components/Toast'

const emptyForm = () => ({ title: '', content: '', keywords: '', discipline_id: '' })

export function TeacherTheoryPage() {
  const { showToast } = useToast()
  const [list, setList] = useState([])
  const [disciplines, setDisciplines] = useState([])
  const [q, setQ] = useState('')
  const [open, setOpen] = useState(false)
  const [edit, setEdit] = useState(null)
  const [error, setError] = useState('')
  const [form, setForm] = useState(emptyForm())
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [deletingId, setDeletingId] = useState(null)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const [materials, discs] = await Promise.all([
        teacherApi.theory(q),
        teacherApi.disciplines(),
      ])
      setList(materials)
      setDisciplines(discs)
      setError('')
    } catch (e) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }, [q])
  useEffect(() => { load() }, [load])

  const save = async () => {
    setError('')
    if (!form.title.trim() || !form.content.trim()) {
      setError('Заполните заголовок и содержание')
      return
    }
    const body = {
      title: form.title,
      content: form.content,
      keywords: form.keywords,
      discipline_id: form.discipline_id || null,
    }
    try {
      setSaving(true)
      if (edit) await teacherApi.updateTheory(edit.id, body)
      else await teacherApi.createTheory(body)
      setOpen(false)
      setEdit(null)
      setForm(emptyForm())
      showToast({ message: edit ? 'Материал обновлен' : 'Материал создан' })
      await load()
    } catch (e) {
      setError(e.message)
      showToast({ message: e.message, type: 'error' })
    } finally {
      setSaving(false)
    }
  }

  const startEdit = (item) => {
    setEdit(item)
    setForm({
      title: item.title,
      content: item.content,
      keywords: item.keywords || '',
      discipline_id: item.discipline_id || '',
    })
    setOpen(true)
  }

  const remove = async (id) => {
    if (!confirm('Удалить материал?')) return
    try {
      setDeletingId(id)
      await teacherApi.deleteTheory(id)
      showToast({ message: 'Материал удален' })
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
      <PageHeader
        title="Теоретические материалы"
        actions={
          <>
            <input className="search" placeholder="Поиск…" value={q} onChange={(e) => setQ(e.target.value)} />
            <button type="button" className="btn btn-primary" onClick={() => { setEdit(null); setForm(emptyForm()); setOpen(true) }}>Добавить тему</button>
          </>
        }
      />
      {error && <p className="alert alert-error">{error}</p>}
      <div className="cards-grid">
        {loading && <div className="card empty-state">Загружаем материалы...</div>}
        {!loading && list.map((m) => (
          <article key={m.id} className="card theory-card">
            <h3>{m.title}</h3>
            <p className="preview">{m.content?.slice(0, 120)}…</p>
            <div className="card-actions">
              <button type="button" className="btn btn-sm" onClick={() => startEdit(m)}>Редактировать</button>
              <button type="button" className="btn btn-sm btn-danger" onClick={() => remove(m.id)} disabled={deletingId === m.id}>
                {deletingId === m.id ? 'Удаляем...' : 'Удалить'}
              </button>
            </div>
          </article>
        ))}
        {!loading && list.length === 0 && <div className="card empty-state">Материалы не найдены.</div>}
      </div>
      <Modal open={open} title={edit ? 'Редактировать' : 'Новая тема'} onClose={() => setOpen(false)} wide>
        <div className="form">
          <label>Заголовок<input value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} /></label>
          <label>Ключевые слова<input value={form.keywords} onChange={(e) => setForm({ ...form, keywords: e.target.value })} /></label>
          <label>
            Дисциплина
            <select value={form.discipline_id} onChange={(e) => setForm({ ...form, discipline_id: e.target.value })}>
              <option value="">— не выбрана —</option>
              {disciplines.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}
            </select>
          </label>
          <label>Контент<textarea rows={10} value={form.content} onChange={(e) => setForm({ ...form, content: e.target.value })} /></label>
          <button type="button" className="btn btn-primary" onClick={save} disabled={saving}>
            {saving ? 'Сохраняем...' : 'Сохранить'}
          </button>
        </div>
      </Modal>
    </>
  )
}
