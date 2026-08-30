# Auth Lab

A hands-on project for learning **authentication**, **authorization (RBAC)**, and
its **database design** — built with Go (Gin + GORM + PostgreSQL) and a React
(Vite) frontend.

We build it in phases. **Phase 0 (this commit) is a plain CRUD Tasks app with no
auth.** Each later phase layers a concept on top so you feel where it fits.

---

## Architecture (why it's split this way)

The backend uses a clean, layered structure. Each layer only knows about the one
below it — this is what makes auth easy to add later without rewrites.

```
HTTP request
   │
   ▼
router/      route table + middleware  ← Phase 1 auth middleware plugs in HERE
   │
   ▼
handler/     parse JSON, map errors → HTTP status   (knows gin, not the DB)
   │
   ▼
service/     business rules, validation             (knows nothing about HTTP or SQL)
   │
   ▼
repository/  the ONLY layer that touches GORM/SQL
   │
   ▼
models/      the entities + GORM tags
```

Frontend mirror:

```
pages/       React components (screens)
   │
api/client   single fetch wrapper  ← Phase 3 attaches the token HERE, in one place
```

**The whole point:** authentication becomes *new middleware + a new module*, and
authorization becomes *a permission check in that middleware* — the task CRUD
code barely changes.

---

## Prerequisites

- Go 1.23+
- Node 18+
- Docker (for Postgres)

## Running Phase 0

Three terminals.

**1. Database**
```bash
docker compose up -d          # from repo root; starts Postgres on :5432
```

**2. Backend**
```bash
cd backend
cp .env.example .env
go mod tidy                    # downloads deps listed below
go run ./cmd/api               # serves http://localhost:8080
```

**3. Frontend**
```bash
cd frontend
npm install
npm run dev                    # serves http://localhost:5173
```

Open http://localhost:5173 and add/toggle/delete tasks. Watch the Network tab —
every action is a call to `/api/tasks` proxied to the Go server.

### Quick API check (no frontend)
```bash
curl localhost:8080/api/tasks
curl -X POST localhost:8080/api/tasks -H 'Content-Type: application/json' \
     -d '{"title":"Learn RBAC","description":"start with the schema"}'
```

---

## The learning roadmap

### Phase 0 — CRUD, no auth ✅
Tasks: list / create / update / delete. Layered backend, React SPA.

### Phase 1 — Authentication ✅
- `users` table: `id`, `email` (unique), `password_hash`, `created_at`.
- **Hash passwords with bcrypt** (`golang.org/x/crypto/bcrypt`) — never store plaintext.
- `POST /api/auth/register`, `POST /api/auth/login` → returns a **JWT**.
- **Auth middleware** reads `Authorization: Bearer <token>`, verifies the JWT,
  and puts the user id on the gin context. Tasks routes get wrapped in it.
- Tasks gain an `owner_id` foreign key → a user only sees their own tasks.
- **Key idea:** *authentication = "who are you?"* — proven by the token.

**Testing Phase 1 with curl:**
```bash
# 1. Register
curl -sX POST localhost:8080/api/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"a@b.com","password":"password123"}'

# 2. Login — grab the token
TOKEN=$(curl -sX POST localhost:8080/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"a@b.com","password":"password123"}' | jq -r .token)

# 3. Call a protected route WITHOUT the token -> 401
curl -i localhost:8080/api/tasks

# 4. Call it WITH the token -> 200, only your tasks
curl localhost:8080/api/tasks -H "Authorization: Bearer $TOKEN"

# 5. Who am I?
curl localhost:8080/api/auth/me -H "Authorization: Bearer $TOKEN"
```


### Phase 2 — Authorization (RBAC) ✅
The classic role-based access control schema:

```
users ──< user_roles >── roles ──< role_permissions >── permissions

users(id, email, password_hash)
roles(id, name)                       -- 'admin', 'member', 'viewer'
permissions(id, name)                 -- 'task:create','task:read','task:update','task:delete','user:manage'
user_roles(user_id, role_id)          -- many-to-many
role_permissions(role_id, perm_id)    -- many-to-many
```

- A user has roles; a role bundles permissions. You check **permissions**, not
  roles, in code (`RequirePermission("task:delete")`) — so adding a role never
  means touching handlers.
- **Permission middleware** loads the user's permissions (from their roles) and
  rejects the request with `403` if the required one is missing.
- Seed data: give `admin` everything, `member` the `task:*` set, `viewer` only
  `task:read`.
- **Key idea:** *authorization = "what are you allowed to do?"* — `401` (not
  authenticated) vs `403` (authenticated but not permitted).

On startup the app **seeds** the permissions, the three roles, their
permission sets, and a bootstrap admin (`ADMIN_EMAIL`/`ADMIN_PASSWORD`). New
registrations get the `member` role automatically.

**Testing Phase 2 with curl** (see 401 vs 403 vs 200):
```bash
# A normal user (gets the 'member' role on register)
curl -sX POST localhost:8080/api/auth/register -H 'Content-Type: application/json' \
  -d '{"email":"member@b.com","password":"password123"}'
MEMBER=$(curl -sX POST localhost:8080/api/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"member@b.com","password":"password123"}' | jq -r .token)

# The seeded admin
ADMIN=$(curl -sX POST localhost:8080/api/auth/login -H 'Content-Type: application/json' \
  -d '{"email":"admin@authlab.local","password":"admin1234"}' | jq -r .token)

# member can create a task (has task:create) -> 201
curl -sX POST localhost:8080/api/tasks -H "Authorization: Bearer $MEMBER" \
  -H 'Content-Type: application/json' -d '{"title":"mine"}'

# member hitting an admin route (lacks user:read) -> 403 Forbidden
curl -i localhost:8080/api/admin/users -H "Authorization: Bearer $MEMBER"

# admin hitting the same route -> 200 with the user list
curl -s localhost:8080/api/admin/users -H "Authorization: Bearer $ADMIN" | jq

# /me shows your roles + permissions (drives the Phase 3 UI)
curl -s localhost:8080/api/auth/me -H "Authorization: Bearer $MEMBER" | jq
```

To watch the **viewer** case (read-only): register a user, have the admin
assign them `viewer` and remove `member`, then confirm `GET /api/tasks` works
but `POST` returns 403.

### Phase 3 — Frontend consumes auth ✅ (you are here)
- Login page → stores the JWT (in memory + `localStorage` to survive refresh).
- `api/client.ts` attaches `Authorization: Bearer <token>` to every request and
  redirects to login on a `401`.
- `AuthContext` holds the current user + roles/permissions.
- `<Protected>` route wrapper redirects unauthenticated users.
- **Role-based UI:** hide the Delete button unless the user has `task:delete`
  (while the backend *still* enforces it — the UI is convenience, not security).

**Frontend structure (`frontend/src/`):**
```
api/client.ts        single fetch wrapper: attaches Bearer token, auto-logout on 401
auth/AuthContext.tsx token in localStorage; user+permissions rehydrated from /me on boot
routes/ProtectedRoute.tsx  redirects to /login (or home if missing a permission)
components/NavBar.tsx  shows Admin link only if user has user:read
pages/  LoginPage, RegisterPage, TasksPage (perm-gated), AdminPage (perm-gated)
```

**Demo flow** (backend on :8080, `npm run dev` on :5173):
1. Register at `/register` → auto-logged in as a **member** → create/toggle/delete tasks.
2. Log out, log in as the seeded admin (`admin@authlab.local` / `admin1234`) → the
   **Admin** link appears → open `/admin`, assign/remove roles.
3. Assign a user the **viewer** role (and remove member): they can see tasks but the
   create form and delete buttons disappear — and the API 403s if forced.
4. **Prove UI ≠ security:** as a member, use browser devtools/Burp to fake extra
   permissions in the `/me` response — buttons appear, but every action still 403s.

---

## Dependencies (installed by `go mod tidy` / `npm install`)

Backend:
- `github.com/gin-gonic/gin` — HTTP framework
- `github.com/gin-contrib/cors` — CORS middleware
- `gorm.io/gorm` + `gorm.io/driver/postgres` — ORM
- `github.com/google/uuid` — UUID primary keys
- `github.com/joho/godotenv` — load `.env`

Frontend: React 18 + Vite + TypeScript.
