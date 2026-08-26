import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { api } from '../api/client'
import type { Task, TaskStatus } from '../types'

// Clicking a task's status chip cycles it: todo -> in_progress -> done -> todo.
const nextStatus: Record<TaskStatus, TaskStatus> = {
  todo: 'in_progress',
  in_progress: 'done',
  done: 'todo',
}

export default function TasksPage() {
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
      <form className="create-form" onSubmit={handleCreate}>
        <input
          placeholder="Task title"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
        />
        <input
          placeholder="Description (optional)"
          value={description}
          onChange={(e) => setDescription(e.target.value)}
        />
        <button type="submit">Add task</button>
      </form>

      {error && <p className="error">Error: {error}</p>}
      {loading ? (
        <p>Loading…</p>
      ) : tasks.length === 0 ? (
        <p className="muted">No tasks yet. Add one above.</p>
      ) : (
        <ul className="task-list">
          {tasks.map((task) => (
            <li key={task.id} className="task">
              <button
                className={`status status-${task.status}`}
                onClick={() => handleCycleStatus(task)}
                title="Click to change status"
              >
                {task.status.replace('_', ' ')}
              </button>
              <div className="task-body">
                <strong>{task.title}</strong>
                {task.description && <span className="muted"> — {task.description}</span>}
              </div>
              <button className="delete" onClick={() => handleDelete(task.id)}>
                ✕
              </button>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
