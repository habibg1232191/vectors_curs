import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { studentApi } from '../../api/client'

export function TheoryDetailPage() {
  const { id } = useParams()
  const [material, setMaterial] = useState(null)
  const [bookmarked, setBookmarked] = useState(false)

  useEffect(() => {
    studentApi.getTheory(id).then(setMaterial)
    studentApi.bookmarks().then((list) => setBookmarked(list.some((b) => b.id === id)))
  }, [id])

  const toggleBookmark = async () => {
    const added = await studentApi.toggleBookmark(id)
    setBookmarked(added)
  }

  if (!material) return <p>Загрузка…</p>

  return (
    <article className="card theory-view">
      <Link to="/student/theory" className="back-link">← Назад к теории</Link>
      <header className="theory-view-header">
        <h1>{material.title}</h1>
        <button type="button" className="btn btn-secondary" onClick={toggleBookmark}>
          {bookmarked ? 'Убрать из избранного' : 'В закладки'}
        </button>
      </header>
      <div className="theory-content">{material.content}</div>
    </article>
  )
}
