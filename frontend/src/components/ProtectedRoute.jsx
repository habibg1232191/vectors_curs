import { Navigate, Outlet } from 'react-router-dom'
import { useAuth } from '../context/AuthContext'

export function ProtectedRoute({ roles }) {
  const { user, loading, primaryRole } = useAuth()

  if (loading) {
    return (
      <div className="page-center">
        <div className="spinner" />
        <p>Загрузка...</p>
      </div>
    )
  }

  if (!user) return <Navigate to="/login" replace />

  if (roles?.length) {
    const hasRole = roles.some((r) => user.roles?.includes(r) || user.role === r)
    if (!hasRole) {
      const home = primaryRole === 'admin' ? '/admin' : primaryRole === 'teacher' ? '/teacher' : '/student'
      return <Navigate to={home} replace />
    }
  }

  return <Outlet />
}
