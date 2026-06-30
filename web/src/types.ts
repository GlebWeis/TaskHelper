export type TaskStatus = 'pending' | 'processing' | 'done' | 'failed'

export interface Task {
  id: string
  title: string
  payload?: Record<string, unknown>
  status: TaskStatus
  retry_count: number
  created_by?: string
  created_at: string
  updated_at: string
  started_at?: string
  completed_at?: string
}

export interface User {
  id: string
  username: string
  created_at: string
}
