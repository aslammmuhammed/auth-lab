import type { Task, TaskStatus } from '../types'

// Single choke-point for every HTTP call. In Phase 3 this is exactly where we'll
// attach `Authorization: Bearer <token>` and handle 401s (redirect to login) in
// ONE place, instead of sprinkling headers across every component.
const BASE = '/api'

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const res = await fetch(BASE + path, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  })

  if (!res.ok) {
    // The Go API always returns { "error": "..." } on failure.
    const body = await res.json().catch(() => ({}))
    throw new Error(body.error ?? `Request failed with ${res.status}`)
  }

  // 204 No Content (e.g. DELETE) has no body to parse.
  if (res.status === 204) return undefined as T

  return res.json() as Promise<T>
}

export const api = {
  listTasks: () => request<Task[]>('/tasks'),

  createTask: (input: { title: string; description: string }) =>
    request<Task>('/tasks', { method: 'POST', body: JSON.stringify(input) }),

  updateTask: (
    id: string,
    input: Partial<{ title: string; description: string; status: TaskStatus }>,
  ) => request<Task>(`/tasks/${id}`, { method: 'PUT', body: JSON.stringify(input) }),

  deleteTask: (id: string) => request<void>(`/tasks/${id}`, { method: 'DELETE' }),
}
