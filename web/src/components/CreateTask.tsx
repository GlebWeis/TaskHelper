import { useState } from 'react'
import { api } from '../api'

interface Props {
  onCreated: () => void
}

export default function CreateTask({ onCreated }: Props) {
  const [title, setTitle] = useState('')
  const [payload, setPayload] = useState('{"delay_seconds": 2}')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  const submit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')

    let parsed: Record<string, unknown> = {}
    try {
      parsed = JSON.parse(payload)
    } catch {
      setError('Payload must be valid JSON')
      return
    }

    setLoading(true)
    try {
      await api.createTask(title, parsed)
      setTitle('')
      setPayload('{"delay_seconds": 2}')
      onCreated()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create task')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="card">
      <h3>New Task</h3>
      <form onSubmit={submit}>
        <div>
          <label htmlFor="task-title">Title</label>
          <input
            id="task-title"
            name="task-title"
            autoComplete="off"
            value={title}
            onChange={e => setTitle(e.target.value)}
            placeholder="e.g. process image"
            required
          />
        </div>
        <div>
          <label htmlFor="task-payload">Payload (JSON)</label>
          <textarea id="task-payload" name="task-payload" autoComplete="off" value={payload} onChange={e => setPayload(e.target.value)} />
        </div>
        {error && <p className="error">{error}</p>}
        <button type="submit" disabled={loading}>
          {loading ? 'Submitting…' : 'Submit Task'}
        </button>
      </form>
    </div>
  )
}
