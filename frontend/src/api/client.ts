import type { AuthMe, LoginResponse, Task, TaskStatus, User } from '../types'

// Single choke-point for every HTTP call. This is where the JWT is attached and
// where a 401 triggers an automatic logout — done ONCE here instead of in every
// component.
const BASE = '/api'
const TOKEN_KEY = 'authlab_token'

// --- token persistence (survives page refresh) -------------------------------
export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}
export function setToken(token: string): void {
  localStorage.setItem(TOKEN_KEY, token)
}
export function clearToken(): void {
  localStorage.removeItem(TOKEN_KEY)
}

// The AuthContext registers a callback here so a 401 anywhere can force a logout
// without this module importing React.
let onUnauthorized: (() => void) | null = null
export function setUnauthorizedHandler(fn: () => void): void {
  onUnauthorized = fn
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const token = getToken()

  const res = await fetch(BASE + path, {
    headers: {
      'Content-Type': 'application/json',
      // Attach the bearer token when we have one — this is what RequireAuth reads.
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    ...options,
  })

  // A 401 while we HELD a token means the session died (expired/invalid) — log
  // out. We check `token` so a 401 from a failed LOGIN (no token yet) is treated
  // as a normal "bad credentials" error instead of a session expiry.
  if (res.status === 401 && token) {
    clearToken()
    onUnauthorized?.()
    throw new Error('Session expired. Please log in again.')
  }

  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw new Error(body.error ?? `Request failed with ${res.status}`)
  }

  if (res.status === 204) return undefined as T
  return res.json() as Promise<T>
}

export const api = {
  // auth
  register: (email: string, password: string) =>
    request<User>('/auth/register', { method: 'POST', body: JSON.stringify({ email, password }) }),
  login: (email: string, password: string) =>
    request<LoginResponse>('/auth/login', { method: 'POST', body: JSON.stringify({ email, password }) }),
  me: () => request<AuthMe>('/auth/me'),

  // tasks
  listTasks: () => request<Task[]>('/tasks'),
  createTask: (input: { title: string; description: string }) =>
    request<Task>('/tasks', { method: 'POST', body: JSON.stringify(input) }),
  updateTask: (id: string, input: Partial<{ title: string; description: string; status: TaskStatus }>) =>
    request<Task>(`/tasks/${id}`, { method: 'PUT', body: JSON.stringify(input) }),
  deleteTask: (id: string) => request<void>(`/tasks/${id}`, { method: 'DELETE' }),

  // admin
  listUsers: () => request<User[]>('/admin/users'),
  assignRole: (userId: string, role: string) =>
    request<{ status: string }>(`/admin/users/${userId}/roles`, { method: 'POST', body: JSON.stringify({ role }) }),
  removeRole: (userId: string, role: string) =>
    request<{ status: string }>(`/admin/users/${userId}/roles/${role}`, { method: 'DELETE' }),
}
