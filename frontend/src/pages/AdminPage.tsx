import { useEffect, useState } from 'react'

import { api } from '../api/client'
import { useAuth } from '../auth/AuthContext'
import type { User } from '../types'

const ALL_ROLES = ['admin', 'member', 'viewer']

export function AdminPage() {
  const { hasPermission } = useAuth()
  // The route already requires user:read to get here. Role MUTATIONS need
  // user:manage, so hide those controls otherwise (backend enforces too).
  const canManage = hasPermission('user:manage')

  const [users, setUsers] = useState<User[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  async function load() {
    try {
      setLoading(true)
      setUsers(await api.listUsers())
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

  async function assign(userId: string, role: string) {
    try {
      await api.assignRole(userId, role)
      await load()
    } catch (e) {
      setError((e as Error).message)
    }
  }

  async function remove(userId: string, role: string) {
    try {
      await api.removeRole(userId, role)
      await load()
    } catch (e) {
      setError((e as Error).message)
    }
  }

  return (
    <section>
      <h2>Users &amp; roles</h2>
      {!canManage && <p className="muted">You can view users but not change roles (no user:manage).</p>}
      {error && <p className="error">Error: {error}</p>}

      {loading ? (
        <p>Loading…</p>
      ) : (
        <table className="users-table">
          <thead>
            <tr>
              <th>Email</th>
              <th>Roles</th>
              {canManage && <th>Assign</th>}
            </tr>
          </thead>
          <tbody>
            {users.map((u) => (
              <tr key={u.id}>
                <td>{u.email}</td>
                <td>
                  {(u.roles ?? []).map((r) => (
                    <span key={r.id} className="role-chip">
                      {r.name}
                      {canManage && (
                        <button className="chip-x" onClick={() => remove(u.id, r.name)} title="Remove role">
                          ×
                        </button>
                      )}
                    </span>
                  ))}
                  {(u.roles ?? []).length === 0 && <span className="muted">none</span>}
                </td>
                {canManage && (
                  <td>
                    <RoleAssigner onAssign={(role) => assign(u.id, role)} />
                  </td>
                )}
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  )
}

function RoleAssigner({ onAssign }: { onAssign: (role: string) => void }) {
  const [role, setRole] = useState(ALL_ROLES[0])
  return (
    <div className="assigner">
      <select value={role} onChange={(e) => setRole(e.target.value)}>
        {ALL_ROLES.map((r) => (
          <option key={r} value={r}>
            {r}
          </option>
        ))}
      </select>
      <button onClick={() => onAssign(role)}>Assign</button>
    </div>
  )
}
