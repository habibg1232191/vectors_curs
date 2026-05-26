import { Link } from 'react-router-dom'
import { PageHeader } from '../../components/PageHeader'

export function TeacherHome() {
  return (
    <>
      <PageHeader title="Панель преподавателя" subtitle="Банк упражнений, тесты и аналитика" />
      <div className="cards-grid">
        <Link to="/teacher/exercises" className="dash-card"><h3>Упражнения</h3><p>Создание и генерация векторов</p></Link>
        <Link to="/teacher/tests" className="dash-card"><h3>Тесты</h3><p>Сборка тестов из упражнений</p></Link>
        <Link to="/teacher/theory" className="dash-card"><h3>Теория</h3><p>Учебные материалы</p></Link>
        <Link to="/teacher/results" className="dash-card"><h3>Результаты</h3><p>Успеваемость студентов</p></Link>
      </div>
    </>
  )
}
