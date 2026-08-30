import { createContext, useCallback, useContext, useEffect, useState } from 'react'
import type { ReactNode } from 'react'

import { api, clearToken, getToken, setToken, setUnauthorizedHandler } from '../api/client'
import type { User } from '../types'

// AuthContext is the in-memory source of identity for the UI. The TOKEN is
// persisted in localStorage (see client.ts); the USER + PERMISSIONS are
// re-fetched from /me on every app load, so they're never a stale copy.
interface AuthState {
  user: User | null
  permissions: string[]
  loading: boolean // true while we rehydrate from /me on first load
  login: (email: string, password: string) => Promise<void>
  register: (email: string, password: string) => Promise<void>
  logout: () => void
  hasPermission: (permission: string) => boolean
}

const AuthContext = createContext<AuthState | undefined>(undefined)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(null)
  const [permissions, setPermissions] = useState<string[]>([])
  const [loading, setLoading] = useState(true)

  const logout = useCallback(() => {
    clearToken()
    setUser(null)
    setPermissions([])
  }, [])

  // Let client.ts force a logout when any request 401s (expired token).
  useEffect(() => {
    setUnauthorizedHandler(logout)
  }, [logout])

  // On boot: if a token was persisted, rehydrate the user from /me.
  useEffect(() => {
    if (!getToken()) {
      setLoading(false)
      return
    }
    api
      .me()
      .then((me) => {
        setUser(me.user)
        setPermissions(me.permissions)
      })
      .catch(() => logout()) // token invalid/expired → clear it
      .finally(() => setLoading(false))
  }, [logout])

  async function login(email: string, password: string) {
    const { token } = await api.login(email, password)
    setToken(token) // persist first, so the /me call below is authenticated
    const me = await api.me()
    setUser(me.user)
    setPermissions(me.permissions)
  }

  async function register(email: string, password: string) {
    await api.register(email, password)
    await login(email, password) // auto-login after successful registration
  }

  const hasPermission = (permission: string) => permissions.includes(permission)

  return (
    <AuthContext.Provider value={{ user, permissions, loading, login, register, logout, hasPermission }}>
      {children}
    </AuthContext.Provider>
  )
}

// eslint-disable-next-line react-refresh/only-export-components
export function useAuth(): AuthState {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within an AuthProvider')
  return ctx
}
