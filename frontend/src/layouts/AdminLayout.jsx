import { AppLayout } from '../components/AppLayout'

const nav = [
  { to: '/admin', label: 'Обзор', end: true },
  { to: '/admin/users', label: 'Пользователи' },
  { to: '/admin/groups', label: 'Группы' },
  { to: '/admin/disciplines', label: 'Курсы' },
  { to: '/admin/logs', label: 'Логи' },
]

export function AdminLayout() {
  return <AppLayout title="Администратор" nav={nav} />
}
