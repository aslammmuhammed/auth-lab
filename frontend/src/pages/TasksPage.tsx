import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'

import { api } from '../api/client'
import { useAuth } from '../auth/AuthContext'
import type { Task, TaskStatus } from '../types'

const nextStatus: Record<TaskStatus, TaskStatus> = {
  todo: 'in_progress',
  in_progress: 'done',
  done: 'todo',
}

export default function TasksPage() {
  const { hasPermission } = useAuth()
  // Gate the UI on the same permissions the backend enforces. A viewer (only
  // task:read) sees the list but none of the write controls.
  const canCreate = hasPermission('task:create')
  const canUpdate = hasPermission('task:update')
  const canDelete = hasPermission('task:delete')

  const [tasks, setTasks] = useState<Task[]>([])
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  async function load() {
    try {
      setLoading(true)
      setTasks(await api.listTasks())
      setError(null)
    } catch (e) {
      setError((e as Error).message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load()
  }, [])

  async function handleCreate(e: FormEvent) {
    e.preventDefault()
    if (!title.trim()) return
    try {
      await api.createTask({ title, description })
      setTitle('')
      setDescription('')
      await load()
    } catch (e) {
      setError((e as Error).message)
    }
  }

  async function handleCycleStatus(task: Task) {
    try {
      await api.updateTask(task.id, { status: nextStatus[task.status] })
      await load()
    } catch (e) {
      setError((e as Error).message)
    }
  }

  async function handleDelete(id: string) {
    try {
      await api.deleteTask(id)
      await load()
    } catch (e) {
      setError((e as Error).message)
    }
  }

  return (
    <section>
      <h2>Your tasks</h2>

      {canCreate ? (
        <form className="create-form" onSubmit={handleCreate}>
          <input placeholder="Task title" value={title} onChange={(e) => setTitle(e.target.value)} />
          <input
            placeholder="Description (optional)"
            value={description}
            onChange={(e) => setDescription(e.target.value)}
          />
          <button type="submit">Add task</button>
        </form>
      ) : (
        <p className="muted">You have read-only access (no task:create).</p>
      )}

      {error && <p className="error">Error: {error}</p>}

      {loading ? (
        <p>Loading…</p>
      ) : tasks.length === 0 ? (
        <p className="muted">No tasks yet.</p>
      ) : (
        <ul className="task-list">
          {tasks.map((task) => (
            <li key={task.id} className="task">
              <button
                className={`status status-${task.status}`}
                onClick={() => canUpdate && handleCycleStatus(task)}
                disabled={!canUpdate}
                title={canUpdate ? 'Click to change status' : 'No task:update permission'}
              >
                {task.status.replace('_', ' ')}
              </button>
              <div className="task-body">
                <strong>{task.title}</strong>
                {task.description && <span className="muted"> — {task.description}</span>}
              </div>
              {canDelete && (
                <button className="delete" onClick={() => handleDelete(task.id)} title="Delete">
                  ✕
                </button>
              )}
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
