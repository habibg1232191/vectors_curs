import { useState } from 'react'
import { profileApi } from '../api/client'
import { useAuth } from '../context/AuthContext'
import { PageHeader } from '../components/PageHeader'
import { useToast } from '../components/Toast'
import { roleLabel } from '../utils/labels'

export function ProfilePage() {
  const { user, refresh } = useAuth()
  const { showToast } = useToast()
  const [name, setName] = useState(user?.name || '')
  const [email, setEmail] = useState(user?.email || '')
  const [oldPass, setOldPass] = useState('')
  const [newPass, setNewPass] = useState('')
  const [msg, setMsg] = useState('')
  const [err, setErr] = useState('')
  const [savingProfile, setSavingProfile] = useState(false)
  const [savingPassword, setSavingPassword] = useState(false)

  const saveProfile = async (e) => {
    e.preventDefault()
    setMsg('')
    setErr('')
    setSavingProfile(true)
    try {
      await profileApi.update({ name, email })
      await refresh()
      setMsg('Профиль сохранён')
      showToast({ message: 'Профиль сохранен' })
    } catch (ex) {
      setErr(ex.message)
      showToast({ message: ex.message, type: 'error' })
    } finally {
      setSavingProfile(false)
    }
  }

  const savePassword = async (e) => {
    e.preventDefault()
    setMsg('')
    setErr('')
    setSavingPassword(true)
    try {
      await profileApi.changePassword(oldPass, newPass)
      setOldPass('')
      setNewPass('')
      setMsg('Пароль изменён')
      showToast({ message: 'Пароль изменен' })
    } catch (ex) {
      setErr(ex.message)
      showToast({ message: ex.message, type: 'error' })
    } finally {
      setSavingPassword(false)
    }
  }

  return (
    <>
      <PageHeader title="Профиль" subtitle="Личные данные и безопасность" />
      <div className="grid-2">
        <section className="card">
          <h3>Данные</h3>
          <dl className="info-list">
            <dt>Роль</dt>
            <dd>{roleLabel(user?.role || user?.roles?.[0])}</dd>
            <dt>Группа</dt>
            <dd>{user?.group || '—'}</dd>
            <dt>Регистрация</dt>
            <dd>{user?.created_at ? new Date(user.created_at).toLocaleString('ru') : '—'}</dd>
            <dt>Последний вход</dt>
            <dd>{user?.last_login ? new Date(user.last_login).toLocaleString('ru') : '—'}</dd>
          </dl>
          <form onSubmit={saveProfile} className="form mt">
            <label>ФИО<input value={name} onChange={(e) => setName(e.target.value)} /></label>
            <label>Email<input type="email" value={email} onChange={(e) => setEmail(e.target.value)} /></label>
            <button type="submit" className="btn btn-primary" disabled={savingProfile}>
              {savingProfile ? 'Сохраняем...' : 'Сохранить'}
            </button>
          </form>
        </section>
        <section className="card">
          <h3>Смена пароля</h3>
          <form onSubmit={savePassword} className="form">
            <label>Старый пароль<input type="password" value={oldPass} onChange={(e) => setOldPass(e.target.value)} required /></label>
            <label>Новый пароль<input type="password" value={newPass} onChange={(e) => setNewPass(e.target.value)} minLength={6} required /></label>
            <button type="submit" className="btn btn-primary" disabled={savingPassword}>
              {savingPassword ? 'Обновляем...' : 'Изменить пароль'}
            </button>
          </form>
        </section>
      </div>
      {msg && <p className="alert alert-success">{msg}</p>}
      {err && <p className="alert alert-error">{err}</p>}
    </>
  )
}
