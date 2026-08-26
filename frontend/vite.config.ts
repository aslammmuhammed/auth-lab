import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// The `proxy` forwards any request starting with /api to the Go backend during
// development. This means the frontend can just call fetch('/api/tasks') with no
// hardcoded host and no CORS preflight in dev. In Phase 3, the same pattern
// carries the Authorization header straight through to the API.
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
})
