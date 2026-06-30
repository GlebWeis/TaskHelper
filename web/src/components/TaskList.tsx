import type { Task } from '../types'

interface Props {
  tasks: Task[]
  loading: boolean
  onSelect: (id: string) => void
  deleteTask: (id: string) => void
  mode: string
}

function StatusBadge({ status }: { status: Task['status'] }) {
  return <span className={`badge badge-${status}`}>{status}</span>
}

function fmt(iso: string) {
  return new Date(iso).toLocaleString()
}

export default function TaskList({ tasks, loading, onSelect, deleteTask, mode }: Props) {
  if (loading) return <div className="card">Loading tasks…</div>

  return (
    <div className="card">
      <h3>Your Tasks ({tasks.length})</h3>
      {tasks.length === 0 ? (
        <p style={{ color: '#888', fontSize: '.9rem' }}>No tasks yet. Create one above.</p>
      ) : (
        <table>
          <thead>
            <tr>
              <th>Title</th>
              <th>Status</th>
              <th>Retries</th>
              <th>Created</th>
            </tr>
          </thead>
          <tbody>
            {tasks.map(t => (
              <tr key={t.id} onClick={() => {
                if (mode === "delete") {
                  deleteTask(t.id)
                }
                else {
                  onSelect(t.id)
                }
              }}
              >
                <td>{t.title}</td>
                <td><StatusBadge status={t.status} /></td>
                <td>{t.retry_count}</td>
                <td>{fmt(t.created_at)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  )
}
