import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { AuthProvider, useAuth } from './context/AuthContext'
import { ErrorBoundary } from './components/ErrorBoundary'
import { ProtectedRoute } from './components/ProtectedRoute'
import { RippleEffect } from './components/RippleEffect'
import { ToastProvider } from './components/Toast'
import { LoginPage } from './pages/LoginPage'
import { RegisterPage } from './pages/RegisterPage'
import { ProfilePage } from './pages/ProfilePage'
import { AdminLayout } from './layouts/AdminLayout'
import { TeacherLayout } from './layouts/TeacherLayout'
import { StudentLayout } from './layouts/StudentLayout'
import { AdminHome } from './pages/admin/AdminHome'
import { UsersPage } from './pages/admin/UsersPage'
import { GroupsPage } from './pages/admin/GroupsPage'
import { DisciplinesPage } from './pages/admin/DisciplinesPage'
import { LogsPage } from './pages/admin/LogsPage'
import { TeacherHome } from './pages/teacher/TeacherHome'
import { ExercisesPage } from './pages/teacher/ExercisesPage'
import { TestsPage } from './pages/teacher/TestsPage'
import { TeacherTheoryPage } from './pages/teacher/TheoryPage'
import { TeacherResultsPage } from './pages/teacher/ResultsPage'
import { StudentHome } from './pages/student/StudentHome'
import { StudentTestsPage } from './pages/student/TestsPage'
import { TestSessionPage } from './pages/student/TestSessionPage'
import { StudentTheoryPage } from './pages/student/TheoryPage'
import { TheoryDetailPage } from './pages/student/TheoryDetailPage'
import { StudentResultsPage } from './pages/student/ResultsPage'
import { StudentStatsPage } from './pages/student/StatsPage'

function HomeRedirect() {
  const { user, loading, primaryRole } = useAuth()
  if (loading) {
    return (
      <div className="page-center">
        <div className="spinner" />
        <p>Загрузка профиля...</p>
      </div>
    )
  }
  if (!user) return <Navigate to="/login" replace />
  if (primaryRole === 'admin') return <Navigate to="/admin" replace />
  if (primaryRole === 'teacher') return <Navigate to="/teacher" replace />
  return <Navigate to="/student" replace />
}

function GuestOnly({ children }) {
  const { user, loading } = useAuth()
  if (loading) {
    return (
      <div className="page-center">
        <div className="spinner" />
        <p>Проверяем вход...</p>
      </div>
    )
  }
  if (user) return <HomeRedirect />
  return children
}

export default function App() {
  return (
    <BrowserRouter>
      <ToastProvider>
        <RippleEffect />
        <AuthProvider>
          <ErrorBoundary>
            <Routes>
              <Route path="/login" element={<GuestOnly><LoginPage /></GuestOnly>} />
              <Route path="/register" element={<GuestOnly><RegisterPage /></GuestOnly>} />
              <Route path="/" element={<HomeRedirect />} />

              <Route element={<ProtectedRoute />}>
                <Route path="/profile" element={<ProfilePage />} />
              </Route>

              <Route element={<ProtectedRoute roles={['admin']} />}>
                <Route element={<AdminLayout />}>
                  <Route path="/admin" element={<AdminHome />} />
                  <Route path="/admin/users" element={<UsersPage />} />
                  <Route path="/admin/groups" element={<GroupsPage />} />
                  <Route path="/admin/disciplines" element={<DisciplinesPage />} />
                  <Route path="/admin/logs" element={<LogsPage />} />
                </Route>
              </Route>

              <Route element={<ProtectedRoute roles={['teacher', 'admin']} />}>
                <Route element={<TeacherLayout />}>
                  <Route path="/teacher" element={<TeacherHome />} />
                  <Route path="/teacher/exercises" element={<ExercisesPage />} />
                  <Route path="/teacher/tests" element={<TestsPage />} />
                  <Route path="/teacher/theory" element={<TeacherTheoryPage />} />
                  <Route path="/teacher/results" element={<TeacherResultsPage />} />
                </Route>
              </Route>

              <Route element={<ProtectedRoute roles={['student']} />}>
                <Route element={<StudentLayout />}>
                  <Route path="/student" element={<StudentHome />} />
                  <Route path="/student/tests" element={<StudentTestsPage />} />
                  <Route path="/student/tests/:testId/play" element={<TestSessionPage />} />
                  <Route path="/student/theory" element={<StudentTheoryPage />} />
                  <Route path="/student/theory/:id" element={<TheoryDetailPage />} />
                  <Route path="/student/results" element={<StudentResultsPage />} />
                  <Route path="/student/stats" element={<StudentStatsPage />} />
                </Route>
              </Route>

              <Route path="*" element={<Navigate to="/" replace />} />
            </Routes>
          </ErrorBoundary>
        </AuthProvider>
      </ToastProvider>
    </BrowserRouter>
  )
}
