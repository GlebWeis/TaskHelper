import type { Task, User } from './types'

const token = () => localStorage.getItem('token') ?? ''

const authHeader = () => ({ Authorization: `Bearer ${token()}` })
const jsonHeader = () => ({ 'Content-Type': 'application/json' })

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, init)
  if (res.status === 401) {
    localStorage.removeItem("token")
    window.location.reload()
  }
  if (!res.ok) {
    const text = await res.text()
    throw new Error(text || `HTTP ${res.status}`)
  }
  return res.json() as Promise<T>
}

export const api = {
  register: (username: string, password: string) =>
    request<User>('/auth/register', {
      method: 'POST',
      headers: jsonHeader(),
      body: JSON.stringify({ username, password }),
    }),

  login: async (username: string, password: string) => {
    const data = await request<{ token: string }>('/auth/login', {
      method: 'POST',
      headers: jsonHeader(),
      body: JSON.stringify({ username, password }),
    })
    localStorage.setItem('token', data.token)
    return data
  },

  logout: () => localStorage.removeItem('token'),

  createTask: (title: string, payload: Record<string, unknown>) =>
    request<Task>('/tasks', {
      method: 'POST',
      headers: { ...jsonHeader(), ...authHeader() },
      body: JSON.stringify({ title, payload }),
    }),

  listTasks: async () => {
    const data = await request<Task[] | { tasks: Task[]; total: number }>('/tasks', { headers: authHeader() })
    return Array.isArray(data) ? data : data.tasks
  },

  updateStatus: async (id: string, status: string) =>
    request<Task>(`/tasks/${id}`, {
      method: "POST",
      headers: { ...jsonHeader(), ...authHeader() },
      body: JSON.stringify({ "status": status })
    }),

  getTask: (id: string) =>
    request<Task>(`/tasks/${id}`, { headers: authHeader() }),

  deleteTask: (id: string) =>
    request<Task>(`/tasks/${id}`, {
      method: 'DELETE',
      headers: { ...jsonHeader(), ...authHeader() },
      body: JSON.stringify({}),
    }),
}
