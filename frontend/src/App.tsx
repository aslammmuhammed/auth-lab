import TasksPage from './pages/TasksPage'

// Phase 0 has a single page. In Phase 3 this becomes a react-router tree with a
// <Login> route and a <Protected> wrapper around <TasksPage>.
export default function App() {
  return (
    <div className="container">
      <header>
        <h1>Auth Lab</h1>
        <p className="subtitle">Phase 0 — Tasks CRUD, no auth yet.</p>
      </header>
      <TasksPage />
    </div>
  )
}
