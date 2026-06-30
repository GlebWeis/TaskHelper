import { useEffect, useState } from 'react'
import { api } from '../api'
import type { Task } from '../types'

interface Props {
  id: string
  refreshToken: number
  onBack: () => void
}

function StatusBadge({ status }: { status: Task['status'] }) {
  return <span className={`badge badge-${status}`}>{status}</span>
}

function formatPayload(payload: unknown): string {
  if (typeof payload === 'string') {
    try { return JSON.stringify(JSON.parse(payload), null, 2) } catch { return payload }
  }
  return JSON.stringify(payload, null, 2)
}

function fmt(iso?: string) {
  return iso ? new Date(iso).toLocaleString() : '—'
}

const TERMINAL = new Set<Task['status']>(['done', 'failed'])

export default function TaskDetail({ id, refreshToken, onBack }: Props) {
  const [task, setTask] = useState<Task | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    let cancelled = false

    const poll = async () => {
      try {
        const t = await api.getTask(id)
        console.log('poll result:', t.status)
        if (!cancelled) {
          setTask(t)
          if (!TERMINAL.has(t.status)) {
            setTimeout(poll, 2000)
          }
        }
      } catch (err) {
        if (!cancelled) setError(err instanceof Error ? err.message : 'Error')
      }
    }

    poll()
    return () => { cancelled = true }
  }, [id, refreshToken])

  return (
    <div>
      <span className="back-link" onClick={onBack}>← Back to tasks</span>
      <div className="card">
        <h3>Task Detail</h3>
        {error && <p className="error">{error}</p>}
        {!task && !error && <p>Loading…</p>}
        {task && (
          <dl className="detail-grid">
            <dt>ID</dt>       <dd>{task.id}</dd>
            <dt>Title</dt>    <dd>{task.title}</dd>
            <dt>Status</dt>   <dd><StatusBadge status={task.status} /></dd>
            <dt>Retries</dt>  <dd>{task.retry_count}</dd>
            <dt>Payload</dt>  <dd><pre style={{ margin: 0, whiteSpace: 'pre-wrap', wordBreak: 'break-word' }}>{formatPayload(task.payload)}</pre></dd>
            <dt>Created</dt>  <dd>{fmt(task.created_at)}</dd>
            <dt>Started</dt>  <dd>{fmt(task.started_at)}</dd>
            <dt>Completed</dt><dd>{fmt(task.completed_at)}</dd>
          </dl>
        )}
        {task && !TERMINAL.has(task.status) && (
          <p style={{ marginTop: '1rem', color: '#666', fontSize: '.85rem' }}>
            Polling every 2s…
          </p>
        )}
      </div>
    </div>
  )
}
