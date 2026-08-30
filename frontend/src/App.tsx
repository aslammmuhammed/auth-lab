import { Navigate, Route, Routes } from 'react-router-dom'

import { NavBar } from './components/NavBar'
import { AdminPage } from './pages/AdminPage'
import { LoginPage } from './pages/LoginPage'
import { RegisterPage } from './pages/RegisterPage'
import TasksPage from './pages/TasksPage'
import { ProtectedRoute } from './routes/ProtectedRoute'

// The route table is the frontend's map of public vs protected screens, mirror-
// ing the backend's public vs authMW/requirePerm routes.
export default function App() {
  return (
    <>
      <NavBar />
      <div className="container">
        <Routes>
          {/* Public */}
          <Route path="/login" element={<LoginPage />} />
          <Route path="/register" element={<RegisterPage />} />

          {/* Protected — must be logged in */}
          <Route
            path="/"
            element={
              <ProtectedRoute>
                <TasksPage />
              </ProtectedRoute>
            }
          />

          {/* Protected + permission — must also hold user:read */}
          <Route
            path="/admin"
            element={
              <ProtectedRoute permission="user:read">
                <AdminPage />
              </ProtectedRoute>
            }
          />

          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </div>
    </>
  )
}
