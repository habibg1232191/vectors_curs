import { Link } from 'react-router-dom'
import { PageHeader } from '../../components/PageHeader'

export function AdminHome() {
  return (
    <>
      <PageHeader title="Панель администратора" subtitle="Управление пользователями, группами и курсами" />
      <div className="cards-grid">
        <Link to="/admin/users" className="dash-card">
          <h3>Пользователи</h3>
          <p>Добавление, редактирование, сброс пароля</p>
        </Link>
        <Link to="/admin/groups" className="dash-card">
          <h3>Группы</h3>
          <p>Учебные группы и кураторы</p>
        </Link>
        <Link to="/admin/disciplines" className="dash-card">
          <h3>Курсы</h3>
          <p>Дисциплины и программы</p>
        </Link>
        <Link to="/admin/logs" className="dash-card">
          <h3>Логи</h3>
          <p>Журнал действий в системе</p>
        </Link>
      </div>
    </>
  )
}
