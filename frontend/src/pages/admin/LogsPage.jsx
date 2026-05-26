import { useEffect, useState } from 'react'
import { adminApi } from '../../api/client'
import { downloadAuthenticated } from '../../utils/download'
import { PageHeader } from '../../components/PageHeader'

export function LogsPage() {
  const [logs, setLogs] = useState([])

  useEffect(() => {
    adminApi.logs(200).then(setLogs)
  }, [])

  const downloadCsv = () => {
    downloadAuthenticated(adminApi.exportResults(), 'results.csv').catch((e) => alert(e.message))
  }

  return (
    <>
      <PageHeader
        title="Логи и экспорт"
        actions={<button type="button" className="btn btn-secondary" onClick={downloadCsv}>Экспорт результатов CSV</button>}
      />
      <div className="table-wrap card">
        <table>
          <thead>
            <tr><th>Время</th><th>Действие</th><th>Детали</th><th>User ID</th></tr>
          </thead>
          <tbody>
            {logs.map((l) => (
              <tr key={l.id}>
                <td>{new Date(l.created_at).toLocaleString('ru')}</td>
                <td>{l.action}</td>
                <td>{l.details}</td>
                <td>{l.user_id?.slice(0, 8) || '—'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </>
  )
}
