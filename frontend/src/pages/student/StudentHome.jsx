import { Link } from 'react-router-dom'
import { PageHeader } from '../../components/PageHeader'

export function StudentHome() {
  return (
    <>
      <PageHeader title="Добро пожаловать" subtitle="Тесты и теория по векторным операциям" />
      <div className="cards-grid">
        <Link to="/student/tests" className="dash-card highlight">
          <h3>Доступные тесты</h3>
          <p>Начать прохождение теста</p>
        </Link>
        <Link to="/student/theory" className="dash-card">
          <h3>Теория</h3>
          <p>Учебные материалы и поиск</p>
        </Link>
        <Link to="/student/stats" className="dash-card">
          <h3>Статистика</h3>
          <p>Личная успеваемость</p>
        </Link>
      </div>
    </>
  )
}
