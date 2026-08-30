import React from 'react'
import ReactDOM from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'

import App from './App'
import { AuthProvider } from './auth/AuthContext'
import './index.css'

// Provider order matters: BrowserRouter (routing) wraps AuthProvider (identity),
// which wraps App. AuthProvider uses router hooks-free logic, so either order
// works, but keeping routing outermost is conventional.
ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <BrowserRouter>
      <AuthProvider>
        <App />
      </AuthProvider>
    </BrowserRouter>
  </React.StrictMode>,
)
