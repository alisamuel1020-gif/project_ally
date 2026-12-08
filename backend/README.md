# Ally — Project Management API

A production-grade, project management API for small development teams (2–15 people), inspired by Linear. Built in Go with a clean three-layer architecture.

---

## Features

- **Authentication** — JWT-based auth with bcrypt password hashing, access + refresh tokens
- **Workspaces** — Multi-tenant workspaces with role-based access control (admin, member, viewer)
- **Projects** — Projects scoped to workspaces
- **Issues** — Full issue lifecycle with status, priority, filters, and pagination
- **Sprints** — Sprint management with issue assignment and state machine
- **Labels** — Workspace-scoped labels with many-to-many issue assignment
- **Comments** — Threaded comments on issues with author-only edit/delete
- **Activity Log** — Append-only audit trail for every mutation
- **Security** — CORS, rate limiting, security headers, graceful shutdown

---

## Tech Stack

| Concern | Choice |
|---------|--------|
| Language | Go 1.26+ |
| HTTP Router | chi |
| Database | PostgreSQL 16 |
| Query Layer | sqlc + pgx |
| Migrations | golang-migrate |
| Auth | JWT (golang-jwt) + bcrypt |
| Validation | go-playground/validator |
| Testing | Go stdlib + testify |
| Container | Docker + Docker Compose |

---

## Project Structure

```
ally/
├── cmd/server/         # Entry point
├── internal/
│   ├── auth/           # JWT and bcrypt logic
│   ├── handler/        # HTTP handlers
│   ├── middleware/     # Auth, CORS, rate limiting, security headers
│   ├── model/          # Request/response structs
│   ├── repository/     # sqlc-generated database layer
│   └── service/        # Business logic
├── pkg/
│   ├── config/         # Environment config
│   ├── database/       # Connection pool
│   └── response/       # Uniform JSON responses
├── migrations/         # SQL migration files
├── sqlc.yaml           # sqlc configuration
├── docker-compose.yml  # Local Postgres
├── Makefile
└── .env.example
```

---

## Getting Started

### Prerequisites

- [Go 1.26+](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/) and Docker Compose
- [golang-migrate](https://github.com/golang-migrate/migrate)
- [sqlc](https://sqlc.dev/)

### 1. Clone the repository

```bash
git clone https://github.com/your-username/ally.git
cd ally
```

### 2. Set up environment variables

```bash
cp .env.example .env
```

Edit `.env` with your values. The defaults work for local development with Docker.

### 3. Start the database

```bash
make db-up
```

### 4. Run migrations

```bash
make migrate-up
```

### 5. Start the server

```bash
make run
```

The server starts on `http://localhost:8080`.

### 6. Verify it's working

```bash
curl http://localhost:8080/health
```

Expected response:

```json
{"data": {"service": "ally", "status": "ok"}, "success": true}
```

---

## API Reference

All protected endpoints require an `Authorization: Bearer <token>` header.

### Auth

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/v1/auth/register` | No | Register a new user |
| POST | `/api/v1/auth/login` | No | Login and receive tokens |
| GET | `/api/v1/auth/me` | Yes | Get current user info |

### Workspaces

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/v1/workspaces` | Yes | Create workspace |
| GET | `/api/v1/workspaces` | Yes | List your workspaces |
| GET | `/api/v1/workspaces/:id` | Yes | Get workspace |
| GET | `/api/v1/workspaces/:id/members` | Yes | List members |
| POST | `/api/v1/workspaces/:id/members` | Yes (admin) | Invite member |
| DELETE | `/api/v1/workspaces/:id/members/:userId` | Yes (admin) | Remove member |
| POST | `/api/v1/workspaces/:id/labels` | Yes | Create label |
| GET | `/api/v1/workspaces/:id/labels` | Yes | List labels |

### Projects

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/v1/workspaces/:id/projects` | Yes | Create project |
| GET | `/api/v1/workspaces/:id/projects` | Yes | List projects |

### Issues

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/v1/projects/:id/issues` | Yes | Create issue |
| GET | `/api/v1/projects/:id/issues` | Yes | List issues |
| GET | `/api/v1/issues/:id` | Yes | Get issue |
| PUT | `/api/v1/issues/:id` | Yes | Update issue |
| DELETE | `/api/v1/issues/:id` | Yes | Delete issue |
| GET | `/api/v1/issues/:id/activity` | Yes | Get activity log |
| GET | `/api/v1/issues/:id/labels` | Yes | List labels on issue |
| POST | `/api/v1/issues/:id/labels` | Yes | Add label to issue |
| DELETE | `/api/v1/issues/:id/labels/:labelId` | Yes | Remove label from issue |
| GET | `/api/v1/issues/:id/comments` | Yes | List comments |
| POST | `/api/v1/issues/:id/comments` | Yes | Add comment |

### Comments

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| PUT | `/api/v1/comments/:id` | Yes (author) | Update comment |
| DELETE | `/api/v1/comments/:id` | Yes (author) | Delete comment |

### Sprints

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/api/v1/projects/:id/sprints` | Yes | Create sprint |
| GET | `/api/v1/projects/:id/sprints` | Yes | List sprints |
| PUT | `/api/v1/sprints/:id` | Yes | Update sprint |
| POST | `/api/v1/sprints/:id/issues` | Yes | Add issue to sprint |
| DELETE | `/api/v1/sprints/:id/issues/:issueId` | Yes | Remove issue from sprint |

### Issue Filters

The `GET /api/v1/projects/:id/issues` endpoint supports query parameters:

```
?status=in_progress
?priority=urgent
?page=2
?page_size=20
```

---

## Example Requests

### Register

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Ali Samuel","email":"ali@example.com","password":"securepass123"}'
```

### Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"ali@example.com","password":"securepass123"}'
```

### Create a workspace

```bash
curl -X POST http://localhost:8080/api/v1/workspaces \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"name":"Acme Corp","slug":"acme"}'
```

### Create an issue

```bash
curl -X POST http://localhost:8080/api/v1/projects/<project-id>/issues \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"title":"Fix login bug","priority":"urgent","status":"todo"}'
```

---

## Makefile Commands

```bash
make run            # Start the server
make build          # Compile to bin/ally
make db-up          # Start Postgres container
make db-down        # Stop Postgres container
make db-logs        # Follow Postgres logs
make migrate-up     # Apply all pending migrations
make migrate-down   # Roll back one migration
make migrate-create # Create a new migration file
make tidy           # Clean up go.mod
make test           # Run all tests
make test-unit      # Run unit tests only
make test-integration # Run integration tests only
```

---

## Running Tests

```bash
# All tests
make test

# Unit tests only (fast, no database needed)
make test-unit

# Integration tests (requires database running)
make db-up
make test-integration
```

---

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `APP_PORT` | `8080` | Port the server listens on |
| `APP_ENV` | `development` | Environment name |
| `DB_HOST` | `localhost` | Postgres host |
| `DB_PORT` | `5433` | Postgres port |
| `DB_USER` | `ally_user` | Postgres username |
| `DB_PASSWORD` | `ally_pass` | Postgres password |
| `DB_NAME` | `ally_db` | Postgres database name |
| `DB_SSLMODE` | `disable` | SSL mode (`disable` for local, `require` for production) |
| `JWT_SECRET` | — | Secret key for signing JWTs. Use a strong random string in production. |
| `CORS_ORIGINS` | — | Comma-separated allowed origins. All origins allowed if empty. |

---

## Database Schema

```
users
workspaces
  └── workspace_members
  └── labels
projects
  └── sprints
  └── issues
        └── issue_labels (join)
        └── comments
        └── activity_logs
```

---

## Development Notes

- **Never edit files in `internal/repository/db/`** — these are generated by sqlc. Run `sqlc generate` after changing `.sql` query files.
- **Never edit applied migrations** — always create a new migration file.
- **Run `go mod tidy`** after adding or removing dependencies.
- **Access tokens expire in 15 minutes.** Use the refresh token to obtain a new access token.

---

## Roadmap

- [ ] Phase 2 — React/Next.js frontend
- [ ] Refresh token endpoint
- [ ] File attachments on issues
- [ ] Real-time updates (WebSockets)
- [ ] Email notifications
- [ ] Analytics and reporting

---

## License

MIT