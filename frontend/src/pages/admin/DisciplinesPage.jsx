import { useEffect, useState } from 'react'
import { adminApi } from '../../api/client'
import { Modal } from '../../components/Modal'
import { PageHeader } from '../../components/PageHeader'
import { useToast } from '../../components/Toast'

export function DisciplinesPage() {
  const { showToast } = useToast()
  const [list, setList] = useState([])
  const [form, setForm] = useState({ name: '', description: '' })
  const [open, setOpen] = useState(false)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)

  const load = async () => {
    setLoading(true)
    try {
      const data = await adminApi.disciplines()
      setList(data)
      setError('')
    } catch (e) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }
  useEffect(() => { load() }, [])

  const save = async () => {
    setError('')
    if (!form.name.trim()) {
      setError('Укажите название курса')
      return
    }
    try {
      setSaving(true)
      await adminApi.createDiscipline(form)
      setOpen(false)
      setForm({ name: '', description: '' })
      showToast({ message: 'Курс добавлен' })
      await load()
    } catch (e) {
      setError(e.message)
      showToast({ message: e.message, type: 'error' })
    } finally {
      setSaving(false)
    }
  }

  return (
    <>
      <PageHeader title="Курсы (дисциплины)" actions={<button type="button" className="btn btn-primary" onClick={() => setOpen(true)}>Добавить курс</button>} />
      {error && <p className="alert alert-error">{error}</p>}
      <div className="cards-grid">
        {loading && <div className="card empty-state">Загружаем курсы...</div>}
        {!loading && list.map((d) => (
          <article key={d.id} className="card">
            <h3>{d.name}</h3>
            <p className="muted">{d.description || 'Без описания'}</p>
          </article>
        ))}
        {!loading && list.length === 0 && <div className="card empty-state">Курсы пока не добавлены.</div>}
      </div>
      <Modal open={open} title="Новый курс" onClose={() => setOpen(false)}>
        <div className="form">
          <label>Название<input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} /></label>
          <label>Описание<textarea value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} rows={3} /></label>
          <button type="button" className="btn btn-primary" onClick={save} disabled={saving}>
            {saving ? 'Сохраняем...' : 'Сохранить'}
          </button>
        </div>
      </Modal>
    </>
  )
}
