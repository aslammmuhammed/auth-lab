// Mirrors the JSON the Go API returns. Keeping these in sync with the backend
// models is a manual step (a real project might codegen them).

export type TaskStatus = 'todo' | 'in_progress' | 'done'

export interface Task {
  id: string
  title: string
  description: string
  status: TaskStatus
  owner_id: string
  created_at: string
  updated_at: string
}

export interface Role {
  id: number
  name: string
}

export interface User {
  id: string
  email: string
  roles?: Role[]
  created_at: string
  updated_at?: string
}

// Shape of GET /api/auth/me — the user plus the flattened permission list the
// UI keys off (backend still enforces every check).
export interface AuthMe {
  user: User
  permissions: string[]
}

// Login returns a token + the user.
export interface LoginResponse {
  token: string
  user: User
}
