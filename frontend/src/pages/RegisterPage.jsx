import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

export function RegisterPage() {
  const { register } = useAuth()
  const navigate = useNavigate()
  const [form, setForm] = useState({ name: '', email: '', password: '', role: 'student' })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const set = (k) => (e) => setForm({ ...form, [k]: e.target.value })

  const handleSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      const profile = await register(form)
      const roles = profile.roles || [profile.role]
      if (roles.includes('admin')) navigate('/admin')
      else if (roles.includes('teacher')) navigate('/teacher')
      else navigate('/student')
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="auth-page">
      <div className="auth-card">
        <div className="auth-brand">
          <span className="brand-icon lg">∇</span>
          <h1>Регистрация</h1>
        </div>
        <div className="tabs">
          <Link to="/login" className="tab">Войти</Link>
          <span className="tab active">Зарегистрироваться</span>
        </div>
        <form onSubmit={handleSubmit} className="form">
          {error && <div className="alert alert-error">{error}</div>}
          <label>ФИО<input value={form.name} onChange={set('name')} required /></label>
          <label>Email<input type="email" value={form.email} onChange={set('email')} required /></label>
          <label>Пароль<input type="password" value={form.password} onChange={set('password')} minLength={6} required /></label>
          <label>
            Роль
            <select value={form.role} onChange={set('role')}>
              <option value="student">Студент</option>
              <option value="teacher">Преподаватель</option>
            </select>
          </label>
          <button type="submit" className="btn btn-primary btn-block" disabled={loading}>
            {loading ? 'Создаем профиль...' : 'Зарегистрироваться'}
          </button>
        </form>
      </div>
    </div>
  )
}
