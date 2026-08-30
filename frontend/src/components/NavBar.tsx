import { Link, useNavigate } from 'react-router-dom'

import { useAuth } from '../auth/AuthContext'

export function NavBar() {
  const { user, hasPermission, logout } = useAuth()
  const navigate = useNavigate()

  function handleLogout() {
    logout()
    navigate('/login')
  }

  return (
    <nav className="navbar">
      <Link to="/" className="brand">
        Auth Lab
      </Link>

      <div className="nav-right">
        {user ? (
          <>
            <Link to="/">Tasks</Link>
            {/* Admin link only shows if the user can read users. The backend
                still guards /api/admin/* regardless. */}
            {hasPermission('user:read') && <Link to="/admin">Admin</Link>}
            <span className="nav-user">{user.email}</span>
            <button className="link-btn" onClick={handleLogout}>
              Logout
            </button>
          </>
        ) : (
          <>
            <Link to="/login">Login</Link>
            <Link to="/register">Register</Link>
          </>
        )}
      </div>
    </nav>
  )
}
