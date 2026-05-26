import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { studentApi } from '../../api/client'
import { PageHeader } from '../../components/PageHeader'

export function StudentTheoryPage() {
  const [list, setList] = useState([])
  const [q, setQ] = useState('')

  useEffect(() => {
    studentApi.theory(q).then(setList)
  }, [q])

  return (
    <>
      <PageHeader title="Теория" actions={<input className="search" placeholder="Поиск по ключевым словам…" value={q} onChange={(e) => setQ(e.target.value)} />} />
      <div className="cards-grid">
        {list.map((m) => (
          <Link key={m.id} to={`/student/theory/${m.id}`} className="card theory-card link-card">
            <h3>{m.title}</h3>
            <p className="preview">{m.content?.slice(0, 100)}…</p>
          </Link>
        ))}
      </div>
    </>
  )
}
