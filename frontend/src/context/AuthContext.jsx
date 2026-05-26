import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react'
import { authApi, profileApi, setToken, getToken } from '../api/client'

const AuthContext = createContext(null)

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null)
  const [loading, setLoading] = useState(true)

  const loadProfile = useCallback(async () => {
    if (!getToken()) {
      setUser(null)
      setLoading(false)
      return
    }
    try {
      const profile = await profileApi.get()
      setUser(profile)
    } catch {
      setToken(null)
      setUser(null)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    loadProfile()
  }, [loadProfile])

  const login = async (email, password) => {
    const { token } = await authApi.login(email, password)
    setToken(token)
    const profile = await profileApi.get()
    setUser(profile)
    return profile
  }

  const register = async (data) => {
    const { token } = await authApi.register(data)
    setToken(token)
    const profile = await profileApi.get()
    setUser(profile)
    return profile
  }

  const logout = () => {
    setToken(null)
    setUser(null)
  }

  const primaryRole = useMemo(() => {
    if (!user?.roles?.length) return user?.role || 'student'
    if (user.roles.includes('admin')) return 'admin'
    if (user.roles.includes('teacher')) return 'teacher'
    return user.roles[0]
  }, [user])

  const value = {
    user,
    loading,
    login,
    register,
    logout,
    refresh: loadProfile,
    primaryRole,
    isAdmin: user?.roles?.includes('admin') || user?.role === 'admin',
    isTeacher: user?.roles?.includes('teacher') || user?.role === 'teacher',
    isStudent: user?.roles?.includes('student') || user?.role === 'student',
  }

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth outside provider')
  return ctx
}
