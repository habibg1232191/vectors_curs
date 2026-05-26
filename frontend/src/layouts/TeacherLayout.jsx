import { AppLayout } from '../components/AppLayout'

const nav = [
  { to: '/teacher', label: 'Обзор', end: true },
  { to: '/teacher/exercises', label: 'Упражнения' },
  { to: '/teacher/tests', label: 'Тесты' },
  { to: '/teacher/theory', label: 'Теория' },
  { to: '/teacher/results', label: 'Результаты' },
]

export function TeacherLayout() {
  return <AppLayout title="Преподаватель" nav={nav} />
}
