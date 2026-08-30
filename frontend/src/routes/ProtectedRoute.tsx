import type { ReactNode } from 'react'
import { Navigate } from 'react-router-dom'

import { useAuth } from '../auth/AuthContext'

// ProtectedRoute is the frontend mirror of the backend's RequireAuth +
// RequirePermission. IMPORTANT: this is UX only — it hides screens the user
// can't use. The backend still enforces every check, so bypassing this in the
// browser gains nothing (see the Burp discussion).
export function ProtectedRoute({
  children,
  permission,
}: {
  children: ReactNode
  permission?: string
}) {
  const { user, loading, hasPermission } = useAuth()

  // Wait for the /me rehydrate before deciding — otherwise a refresh would
  // bounce a logged-in user to /login for a frame.
  if (loading) return <p style={{ padding: '2rem' }}>Loading…</p>

  if (!user) return <Navigate to="/login" replace /> // not authenticated -> login

  if (permission && !hasPermission(permission)) {
    return <Navigate to="/" replace /> // authenticated but not permitted -> home
  }

  return <>{children}</>
}
