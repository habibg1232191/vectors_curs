import { useCallback, useEffect, useState } from 'react'
import { adminApi } from '../../api/client'
import { Modal } from '../../components/Modal'
import { PageHeader } from '../../components/PageHeader'
import { useToast } from '../../components/Toast'
import { roleLabel } from '../../utils/labels'

export function UsersPage() {
  const { showToast } = useToast()
  const [users, setUsers] = useState([])
  const [filter, setFilter] = useState('')
  const [error, setError] = useState('')
  const [modal, setModal] = useState(null)
  const [form, setForm] = useState({ name: '', email: '', password: '', role: 'student' })
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [deletingId, setDeletingId] = useState(null)
  const [resettingId, setResettingId] = useState(null)

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const data = await adminApi.users(filter || undefined)
      setUsers(data)
      setError('')
    } catch (e) {
      setError(e.message)
    } finally {
      setLoading(false)
    }
  }, [filter])
  useEffect(() => { load() }, [load])

  const openCreate = () => {
    setForm({ name: '', email: '', password: '', role: 'student' })
    setModal('create')
  }

  const save = async () => {
    setSaving(true)
    try {
      if (modal === 'create') await adminApi.createUser(form)
      setModal(null)
      showToast({ message: 'Пользователь добавлен' })
      await load()
    } catch (e) {
      setError(e.message)
      showToast({ message: e.message, type: 'error' })
    } finally {
      setSaving(false)
    }
  }

  const remove = async (id) => {
    if (!confirm('Удалить пользователя?')) return
    setDeletingId(id)
    try {
      await adminApi.deleteUser(id)
      showToast({ message: 'Пользователь удален' })
      await load()
    } catch (e) {
      setError(e.message)
      showToast({ message: e.message, type: 'error' })
    } finally {
      setDeletingId(null)
    }
  }

  const resetPwd = async (id) => {
    const password = prompt('Новый пароль (мин. 6 символов):')
    if (!password) return
    setResettingId(id)
    try {
      await adminApi.resetPassword(id, password)
      showToast({ message: 'Пароль обновлен' })
    } catch (e) {
      setError(e.message)
      showToast({ message: e.message, type: 'error' })
    } finally {
      setResettingId(null)
    }
  }

  return (
    <>
      <PageHeader
        title="Пользователи"
        actions={
          <>
            <select value={filter} onChange={(e) => setFilter(e.target.value)} className="select-inline">
              <option value="">Все роли</option>
              <option value="admin">Админ</option>
              <option value="teacher">Преподаватель</option>
              <option value="student">Студент</option>
            </select>
            <button type="button" className="btn btn-primary" onClick={openCreate}>Добавить</button>
          </>
        }
      />
      {error && <p className="alert alert-error">{error}</p>}
      <div className="table-wrap card">
        <table>
          <thead>
            <tr>
              <th>Email</th>
              <th>ФИО</th>
              <th>Роль</th>
              <th>Группа</th>
              <th>Действия</th>
            </tr>
          </thead>
          <tbody>
            {loading && (
              <tr>
                <td colSpan={5} className="table-status">Загружаем пользователей...</td>
              </tr>
            )}
            {!loading && users.map((u) => (
              <tr key={u.id}>
                <td>{u.email}</td>
                <td>{u.name}</td>
                <td>{(u.roles || [u.role]).map(roleLabel).join(', ')}</td>
                <td>{u.group || '—'}</td>
                <td className="actions-cell">
                  <button type="button" className="btn btn-sm" onClick={() => resetPwd(u.id)} disabled={resettingId === u.id}>
                    {resettingId === u.id ? 'Обновляем...' : 'Пароль'}
                  </button>
                  <button type="button" className="btn btn-sm btn-danger" onClick={() => remove(u.id)} disabled={deletingId === u.id}>
                    {deletingId === u.id ? 'Удаляем...' : 'Удалить'}
                  </button>
                </td>
              </tr>
            ))}
            {!loading && users.length === 0 && (
              <tr>
                <td colSpan={5} className="table-status">Пользователей с такими условиями нет.</td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      <Modal open={modal === 'create'} title="Новый пользователь" onClose={() => setModal(null)}>
        <div className="form">
          <label>ФИО<input value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} /></label>
          <label>Email<input value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} /></label>
          <label>Пароль<input type="password" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} /></label>
          <label>
            Роль
            <select value={form.role} onChange={(e) => setForm({ ...form, role: e.target.value })}>
              <option value="student">Студент</option>
              <option value="teacher">Преподаватель</option>
              <option value="admin">Администратор</option>
            </select>
          </label>
          <button type="button" className="btn btn-primary" onClick={save} disabled={saving}>
            {saving ? 'Сохраняем...' : 'Сохранить'}
          </button>
        </div>
      </Modal>
    </>
  )
}
