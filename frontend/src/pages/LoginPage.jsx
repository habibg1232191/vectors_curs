import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

export function LoginPage() {
  const { login } = useAuth()
  const navigate = useNavigate()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const redirectByRole = (profile) => {
    const roles = profile.roles || [profile.role]
    if (roles.includes('admin')) navigate('/admin')
    else if (roles.includes('teacher')) navigate('/teacher')
    else navigate('/student')
  }

  const handleSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setLoading(true)
    try {
      const profile = await login(email, password)
      redirectByRole(profile)
    } catch (err) {
      setError(err.message || 'Неверный логин или пароль')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="auth-page">
      <div className="auth-card">
        <div className="auth-brand">
          <span className="brand-icon lg">∇</span>
          <h1>Векторы в пространстве</h1>
          <p className="muted">Платформа для обучения векторным операциям</p>
        </div>
        <div className="tabs">
          <span className="tab active">Войти</span>
          <Link to="/register" className="tab">
            Зарегистрироваться
          </Link>
        </div>
        <form onSubmit={handleSubmit} className="form">
          {error && <div className="alert alert-error">{error}</div>}
          <label>
            Email
            <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} required />
          </label>
          <label>
            Пароль
            <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} required />
          </label>
          <button type="submit" className="btn btn-primary btn-block" disabled={loading}>
            {loading ? 'Входим...' : 'Войти'}
          </button>
        </form>
        <p className="auth-hint muted">
          Демо: admin@example.com / teacher@example.com / student@example.com — пароль password123
        </p>
      </div>
    </div>
  )
}
