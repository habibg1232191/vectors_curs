import { AppLayout } from '../components/AppLayout'

const nav = [
  { to: '/student', label: 'Главная', end: true },
  { to: '/student/tests', label: 'Тесты' },
  { to: '/student/theory', label: 'Теория' },
  { to: '/student/results', label: 'Результаты' },
  { to: '/student/stats', label: 'Статистика' },
]

export function StudentLayout() {
  return <AppLayout title="Студент" nav={nav} />
}
