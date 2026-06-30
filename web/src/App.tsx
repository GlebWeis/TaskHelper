import { useEffect, useState } from 'react'
import Auth from './components/Auth'
import CreateTask from './components/CreateTask'
import TaskList from './components/TaskList'
import TaskDetail from './components/TaskDetail'
import { api } from './api'
import type { Task } from './types'

type View = { page: 'list' } | { page: 'detail'; id: string }

export default function App() {
  const [authed, setAuthed] = useState(() => !!localStorage.getItem('token'))
  const [tasks, setTasks] = useState<Task[]>([])
  const [loadingTasks, setLoadingTasks] = useState(false)
  const [view, setView] = useState<View>({ page: 'list' })
  const [mode, setMode] = useState<'select' | 'delete'>('select')
  const [refresh, setRefresh] = useState(0)

  const loadTasks = async () => {
    setLoadingTasks(true)
    try {
      const data = await api.listTasks()
      setTasks(data)
    } catch (err) {
      console.error('loadTasks failed:', err)
    } finally {
      setLoadingTasks(false)
    }
  }

  useEffect(() => {
    if (authed) loadTasks()
  }, [authed])

  const logout = () => {
    api.logout()
    setAuthed(false)
    setTasks([])
    setView({ page: 'list' })
  }

  const toggleDeleteMode = () => {
    setMode(prev => prev === 'delete' ? 'select' : 'delete')
  }

  const deleteTask = async (id: string) => {
    await api.deleteTask(id)
    setMode('select')
    await loadTasks()
  }

  const startTask = async () => {
    if (view.page !== 'detail') return
    try {
      await api.updateStatus(view.id, 'processing')
      console.log('updateStatus ok, bumping refresh')
      setRefresh(r => r + 1)
    } catch (err) {
      console.error('updateStatus failed:', err)
    }
  }

  const finishTask = async () => {
    if (view.page !== 'detail') return
    try {
      await api.updateStatus(view.id, 'done')
      console.log('updateStatus ok, bumping refresh')
      setRefresh(r => r + 1)
    } catch (err) {
      console.error('updateStatus failed:', err)
    }
  }

  const handleDeleteButton = () => {
    if (view.page === "list") {
      return (
        <button
          className={`btn ${mode === 'delete' ? 'btn-delete-active' : 'btn-danger'}`}
          onClick={toggleDeleteMode}
        >
          {mode === 'delete' ? 'Cancel' : 'Delete'}
        </button>
      );
    }
  }

  if (!authed) {
    return <Auth onLogin={() => setAuthed(true)} />
  }

  return (
    <div>
      <div className="dashboard-header">
        <h2>Task Queue</h2>
        {handleDeleteButton()}
        <button className="btn btn-danger" onClick={logout}>Logout</button>
      </div>

      {view.page === 'list' && (
        <>
          <CreateTask onCreated={loadTasks} />
          <div className={mode === 'delete' ? 'delete-mode' : ''}>
            <TaskList
              tasks={tasks}
              loading={loadingTasks}
              onSelect={id => setView({ page: 'detail', id })}
              deleteTask={deleteTask}
              mode={mode}
            />
          </div>
        </>
      )}

      {view.page === 'detail' && (
        <>
          <TaskDetail
            id={view.id}
            refreshToken={refresh}
            onBack={() => { setView({ page: 'list' }); loadTasks() }}
          />
          <div>
            <button className='btn btn-start-task' onClick={startTask}>Start</button>
            <button className='btn btn-start-task' onClick={finishTask}>Finish</button>
          </div>
        </>
      )}
    </div>
  )
}
