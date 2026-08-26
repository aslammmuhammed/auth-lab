// Mirrors the JSON the Go API returns for a Task. Keeping this in sync with the
// backend model is a manual step (a real project might codegen it).
export type TaskStatus = 'todo' | 'in_progress' | 'done'

export interface Task {
  id: string
  title: string
  description: string
  status: TaskStatus
  created_at: string
  updated_at: string
}
