import { useEffect, useState } from 'react'
import { adminApi } from '../../api/client'
import { Modal } from '../../components/Modal'
import { PageHeader } from '../../components/PageHeader'
import { useToast } from '../../components/Toast'

export function GroupsPage() {
  const { showToast } = useToast()
  const [groups, setGroups] = useState([])
  const [users, setUsers] = useState([])
  const [disciplines, setDisciplines] = useState([])
  const [form, setForm] = useState({ name: '', curator_id: '', discipline_id: '' })
  const [modal, setModal] = useState(false)
  const [assign, setAssign] = useState(null)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [deletingId, setDeletingId] = useState(null)
  const [assigning, setAssigning] = useState(false)

  const load = async () => {
    setLoading(true)
    try {
      const [g, u, d] = await Promise.all([adminApi.groups(), adminApi.users(), adminApi.disciplines()])
      setGroups(g)
      setUsers(u)
      setDisciplines(d)
      setError('')
    } catch (e) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }
  useEffect(() => { load() }, [])

  const teachers = users.filter((u) => u.roles?.includes('teacher'))
  const studentsForAssign = users.filter(
    (u) => u.roles?.includes('student') && u.group_id !== assign?.groupId,
  )

  const teacherName = (id) => teachers.find((t) => t.id === id)?.name || '—'
  const disciplineName = (id) => disciplines.find((d) => d.id === id)?.name || '—'

  const save = async () => {
    setError('')
    if (!form.name.trim() || !form.curator_id || !form.discipline_id) {
      setError('Заполните все поля группы')
      return
    }
    try {
      setSaving(true)
      await adminApi.createGroup({
        name: form.name,
        curator_id: form.curator_id,
        discipline_id: form.discipline_id,
      })
      setModal(false)
      setForm({ name: '', curator_id: '', discipline_id: '' })
      showToast({ message: 'Группа создана' })
      await load()
    } catch (e) {
      setError(e.message)
      showToast({ message: e.message, type: 'error' })
    } finally {
      setSaving(false)
    }
  }

  const del = async (id) => {
    if (!confirm('Удалить группу?')) return
    try {
      setDeletingId(id)
      await adminApi.deleteGroup(id)
      showToast({ message: 'Группа удалена' })
      await load()
    } catch (e) {
      setError(e.message)
      showToast({ message: e.message, type: 'error' })
    } finally {
      setDeletingId(null)
    }
  }

  const addStudent = async (groupId) => {
    const user_id = assign?.studentId
    if (!user_id) {
      setError('Выберите студента')
      return
    }
    setError('')
    try {
      setAssigning(true)
      await adminApi.addStudent(groupId, user_id)
      setAssign(null)
      showToast({ message: 'Студент добавлен в группу' })
      await load()
    } catch (e) {
      setError(e.message)
      showToast({ message: e.message, type: 'error' })
    } finally {
      setAssigning(false)
    }
  }

  return (
    <>
      <PageHeader title="Группы" actions={<button type="button" className="btn btn-primary" onClick={() => setModal(true)}>Добавить группу</button>} />
      {error && <p className="alert alert-error">{error}</p>}
      <div className="table-wrap card">
        <table>
          <thead>
            <tr><th>Название</th><th>Куратор</th><th>Дисциплина</th><th>Действия</th></tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={4} className="table-status">Загружаем группы...</td>
              </tr>
            )}
            {!loading && groups.map((g) => (
              <tr key={g.id}>
                <td>{g.name}</td>
                <td>{teacherName(g.curator_id)}</td>
                <td>{disciplineName(g.discipline_id)}</td>
                <td className="actions-cell">
                  <button type="button" className="btn btn-sm" onClick={() => setAssign({ groupId: g.id, studentId: '' })}>+ студент</button>
                  <button type="button" className="btn btn-sm btn-danger" onClick={() => del(g.id)} disabled={deletingId === g.id}>
                    {deletingId === g.id ? 'Удаляем...' : 'Удалить'}
                  </button>
                </td>
              </tr>
            ))}
            {!loading && groups.length === 0 && (
              <tr>
                <td colSpan={4} className="table-status">Группы пока не созданы.</td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      <Modal open={modal} title="Новая группа" onClose={() => setModal(false)}>
        <div className="form">
          <label>Название<input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} /></label>
          <label>
            Преподаватель
            <select value={form.curator_id} onChange={(e) => setForm({ ...form, curator_id: e.target.value })}>
              <option value="">—</option>
              {teachers.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
            </select>
          </label>
          <label>
            Курс
            <select value={form.discipline_id} onChange={(e) => setForm({ ...form, discipline_id: e.target.value })}>
              <option value="">—</option>
              {disciplines.map((d) => <option key={d.id} value={d.id}>{d.name}</option>)}
            </select>
          </label>
          <button type="button" className="btn btn-primary" onClick={save} disabled={saving}>
            {saving ? 'Сохраняем...' : 'Сохранить'}
          </button>
        </div>
      </Modal>
      <Modal open={!!assign} title="Добавить студента в группу" onClose={() => setAssign(null)}>
        <div className="form">
          <label>
            Студент
            <select value={assign?.studentId || ''} onChange={(e) => setAssign({ ...assign, studentId: e.target.value })}>
              <option value="">—</option>
              {studentsForAssign.map((s) => (
                <option key={s.id} value={s.id}>
                  {s.name}{s.group ? ` (${s.group})` : ''}
                </option>
              ))}
            </select>
          </label>
          {studentsForAssign.length === 0 && (
            <p className="muted">Нет доступных студентов. Создайте студента в разделе «Пользователи».</p>
          )}
          <button type="button" className="btn btn-primary" onClick={() => addStudent(assign.groupId)} disabled={assigning}>
            {assigning ? 'Добавляем...' : 'Добавить'}
          </button>
        </div>
      </Modal>
    </>
  )
}
