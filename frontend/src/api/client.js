const API_BASE = import.meta.env.VITE_API_URL || '/api'

export function getToken() {
  return localStorage.getItem('token')
}

export function setToken(token) {
  if (token) localStorage.setItem('token', token)
  else localStorage.removeItem('token')
}

export async function api(path, options = {}) {
  const headers = {
    'Content-Type': 'application/json',
    ...(options.headers || {}),
  }
  const token = getToken()
  if (token) headers.Authorization = `Bearer ${token}`

  const res = await fetch(`${API_BASE}${path}`, { ...options, headers })
  const text = await res.text()
  let data = null
  if (text) {
    try {
      data = JSON.parse(text)
    } catch {
      data = text
    }
  }

  if (!res.ok) {
    const msg = data?.error || data || res.statusText
    throw new Error(typeof msg === 'string' ? msg : 'Ошибка запроса')
  }
  return data
}

export const authApi = {
  login: (email, password) =>
    api('/auth/login', { method: 'POST', body: JSON.stringify({ email, password }) }),
  register: (body) =>
    api('/auth/register', { method: 'POST', body: JSON.stringify(body) }),
}

export const profileApi = {
  get: () => api('/profile'),
  update: (body) => api('/profile', { method: 'PATCH', body: JSON.stringify(body) }),
  changePassword: (old_password, new_password) =>
    api('/profile/password', {
      method: 'PATCH',
      body: JSON.stringify({ old_password, new_password }),
    }),
}

export const adminApi = {
  users: (role) => api(`/admin/users${role ? `?role=${role}` : ''}`),
  createUser: (body) => api('/admin/users', { method: 'POST', body: JSON.stringify(body) }),
  updateUser: (id, body) => api(`/admin/users/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  deleteUser: (id) => api(`/admin/users/${id}`, { method: 'DELETE' }),
  resetPassword: (id, password) =>
    api(`/admin/users/${id}/reset-password`, { method: 'POST', body: JSON.stringify({ password }) }),
  groups: () => api('/admin/groups'),
  createGroup: (body) => api('/admin/groups', { method: 'POST', body: JSON.stringify(body) }),
  updateGroup: (id, body) => api(`/admin/groups/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  deleteGroup: (id) => api(`/admin/groups/${id}`, { method: 'DELETE' }),
  addStudent: (groupId, user_id) =>
    api(`/admin/groups/${groupId}/students`, { method: 'POST', body: JSON.stringify({ user_id }) }),
  assignTeacher: (groupId, teacher_id) =>
    api(`/admin/groups/${groupId}/teacher`, { method: 'POST', body: JSON.stringify({ teacher_id }) }),
  disciplines: () => api('/admin/disciplines'),
  createDiscipline: (body) =>
    api('/admin/disciplines', { method: 'POST', body: JSON.stringify(body) }),
  logs: (limit = 100) => api(`/admin/logs?limit=${limit}`),
  exportResults: () => `${API_BASE}/admin/export/results`,
}

export const teacherApi = {
  exercises: () => api('/teacher/exercises'),
  createExercise: (body) => api('/teacher/exercises', { method: 'POST', body: JSON.stringify(body) }),
  updateExercise: (id, body) =>
    api(`/teacher/exercises/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  deleteExercise: (id) => api(`/teacher/exercises/${id}`, { method: 'DELETE' }),
  randomExercise: (difficulty, operation) => {
    const q = new URLSearchParams()
    if (difficulty) q.set('difficulty', difficulty)
    if (operation) q.set('operation', operation)
    return api(`/teacher/exercises/random?${q}`)
  },
  checkExercise: (body) =>
    api('/teacher/exercises/check', { method: 'POST', body: JSON.stringify(body) }),
  tests: () => api('/teacher/tests'),
  getTest: (id) => api(`/teacher/tests/${id}`),
  createTest: (body) => api('/teacher/tests', { method: 'POST', body: JSON.stringify(body) }),
  updateTest: (id, body) => api(`/teacher/tests/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  deleteTest: (id) => api(`/teacher/tests/${id}`, { method: 'DELETE' }),
  theory: (q) => api(`/teacher/theory${q ? `?q=${encodeURIComponent(q)}` : ''}`),
  createTheory: (body) => api('/teacher/theory', { method: 'POST', body: JSON.stringify(body) }),
  updateTheory: (id, body) => api(`/teacher/theory/${id}`, { method: 'PUT', body: JSON.stringify(body) }),
  deleteTheory: (id) => api(`/teacher/theory/${id}`, { method: 'DELETE' }),
  results: (params) => {
    const q = new URLSearchParams(params).toString()
    return api(`/teacher/results${q ? `?${q}` : ''}`)
  },
  exportResults: (params) => {
    const q = new URLSearchParams(params).toString()
    return `${API_BASE}/teacher/results/export${q ? `?${q}` : ''}`
  },
  groups: () => api('/teacher/groups'),
  disciplines: () => api('/teacher/disciplines'),
  students: (groupId) =>
    api(`/teacher/students${groupId ? `?group_id=${encodeURIComponent(groupId)}` : ''}`),
}

export const studentApi = {
  tests: () => api('/student/tests'),
  startTest: (id) => api(`/student/tests/${id}/start`, { method: 'POST' }),
  getAttempt: (id) => api(`/student/attempts/${id}`),
  submitAnswer: (attemptId, body) =>
    api(`/student/attempts/${attemptId}/answer`, { method: 'POST', body: JSON.stringify(body) }),
  finishTest: (attemptId) => api(`/student/attempts/${attemptId}/finish`, { method: 'POST' }),
  results: () => api('/student/results'),
  stats: () => api('/student/stats'),
  theory: (q) => api(`/student/theory${q ? `?q=${encodeURIComponent(q)}` : ''}`),
  getTheory: (id) => api(`/student/theory/${id}`),
  toggleBookmark: (id) => api(`/student/theory/${id}/bookmark`, { method: 'POST' }),
  bookmarks: () => api('/student/bookmarks'),
}
