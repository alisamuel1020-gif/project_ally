```bash
cd ~/Desktop/Projects/GoProjects/Ally
```

cat > README.md <<'EOF'
# Ally – Project Management Platform

Ally is a full-stack project management application built to help development teams organize projects, manage tasks, plan sprints, and collaborate through shared workspaces.

The application consists of a Go REST API, a Next.js frontend, and a PostgreSQL database.

**Status:** Under active development. Production deployment has not yet been verified.

---

## Table of Contents

1. [Features](#features)
2. [Technology Stack](#technology-stack)
3. [Architecture](#architecture)
4. [Project Structure](#project-structure)
5. [Prerequisites](#prerequisites)
6. [Installation and Setup](#installation-and-setup)
7. [Environment Configuration](#environment-configuration)
8. [Database and Migrations](#database-and-migrations)
9. [Running the Application](#running-the-application)
10. [API Reference](#api-reference)
11. [Testing and Code Quality](#testing-and-code-quality)
12. [Deployment](#deployment)
13. [Current Scope and Limitations](#current-scope-and-limitations)
14. [Contributing](#contributing)
15. [License](#license)

---

## Features

### Authentication
- User registration and login.
- Password hashing.
- JWT-based authentication.
- Access-token refresh endpoint.
- Authenticated user profile endpoint.

### Workspace Management
- Create and retrieve workspaces.
- Manage workspace membership.
- Support for Admin, Member, and Viewer roles.
- Add existing registered users to workspaces.
- Update member roles and remove members.
- Leave a workspace.
- Workspace-level labels.

### Project Management
- Create projects inside workspaces.
- Retrieve workspace projects.
- Update project information.
- Archive projects.

### Issue Management
- Create, view, update, and delete issues.
- Assign issues to users.
- Set issue priorities, estimates, and due dates.
- Track issue status.
- Attach and remove labels.
- Add, edit, and delete comments.
- View issue activity history.

Supported statuses:
- Backlog
- Todo
- In Progress
- In Review
- Done
- Cancelled

Supported priorities:
- None
- Low
- Medium
- High
- Urgent

### Sprint Management
- Create and retrieve project sprints.
- Update sprint information and status.
- Add issues to sprints.
- Remove issues from sprints.
- Enforce one active sprint per project at the database level.

Sprint statuses:
- Planned
- Active
- Completed

### Monitoring and Collaboration
- Project and sprint monitoring interfaces.
- Issue activity history.
- Comments and labels.
- Workspace member management.

---

## Technology Stack

### Backend

| Technology | Purpose |
|---|---|
| Go | Backend programming language |
| Chi | HTTP routing |
| PostgreSQL | Relational database |
| pgx | PostgreSQL connectivity |
| sqlc | Type-safe database query generation |
| golang-migrate | Database migrations |
| JWT | Authentication |
| bcrypt | Password hashing |
| godotenv | Local environment configuration |
| Testify | Test assertions |

### Frontend

| Technology | Purpose |
|---|---|
| Next.js | Application framework |
| React | User interface |
| TypeScript | Static typing |
| Tailwind CSS | Styling |
| TanStack Query | Server-state management |
| Axios | HTTP client |
| Zustand | Client-side state management |
| dnd-kit | Drag-and-drop interactions |
| Zod | Schema validation |
| React Hook Form | Form management |
| Radix UI | UI primitives |
| Lucide React | Icons |

### Development and Infrastructure
- Docker and Docker Compose
- PostgreSQL 16
- Git and GitHub
- Render backend deployment configuration
- Next.js-compatible frontend hosting

---

## Architecture

Ally uses a frontend/backend architecture. The frontend communicates with the backend through HTTP requests using JSON.

```text
                       USER
                         |
                         v
                +------------------+
                |  Next.js Client  |
                |  React / TypeScript
                +------------------+
                         |
                         | HTTP / JSON
                         | JWT Authentication
                         v
                +------------------+
                |    Go REST API   |
                |      Chi         |
                +------------------+
                         |
             +-----------+-----------+
             |           |           |
             v           v           v
        +---------+ +----------+ +-----------+
        | Handlers| |Middleware| | Services  |
        +---------+ +----------+ +-----------+
             |           |           |
             |           |           v
             |           |     +-------------+
             |           |     | Repositories|
             |           |     +-------------+
             |           |           |
             +-----------+-----------+
                         |
                         v
                +------------------+
                |    PostgreSQL    |
                +------------------+

```
### Frontend Layer
The Next.js application provides the user interface for authentication, dashboards, workspace settings, project management, issues, and sprints.
### Backend Layer
The Go API handles HTTP routing, authentication, authorization, validation, business logic, and database operations.

The backend follows a layered organization:
- Handlers: Process incoming HTTP requests and construct responses.
- Middleware: Provides authentication, CORS, rate limiting, and security headers.
- Services: Implement application business rules.
- Repositories: Handle database queries and persistence.
- Models: Define application data structures.
### Database Layer
PostgreSQL stores users, workspaces, memberships, projects, issues, sprints, labels, comments, and activity records.

Database schema changes are managed through versioned SQL migrations.
## Project Structure
```text
Ally/
├── backend/
│   ├── cmd/
│   │   └── server/
│   │       └── main.go
│   ├── internal/
│   │   ├── auth/
│   │   ├── config/
│   │   ├── database/
│   │   ├── handler/
│   │   ├── middleware/
│   │   ├── model/
│   │   ├── repository/
│   │   └── service/
│   ├── migrations/
│   ├── pkg/
│   │   └── response/
│   ├── docker-compose.yml
│   ├── render.yaml
│   ├── Makefile
│   ├── go.mod
│   └── README.md
│
├── frontend/
│   ├── public/
│   ├── src/
│   │   ├── app/
│   │   ├── components/
│   │   ├── hooks/
│   │   ├── lib/
│   │   ├── store/
│   │   └── types/
│   ├── package.json
│   ├── tsconfig.json
│   └── README.md
│
├── .gitignore
└── README.md

```
## Prerequisites
Install the following before setting up the application:
- Go version compatible with backend/go.mod.
- Node.js and npm.
- Docker and Docker Compose.
- Git.
- A PostgreSQL-compatible database.
## Installation and Setup
1. Clone the repository
```bash
git clone https://github.com/alisamuel1020-gif/project_ally.git
```
```bash
cd project_ally
```

2. Configure the backend
```bash
cd backend
```
```bash
cp .env.example .env
```

Review the environment configuration before starting the backend.
3. Start PostgreSQL
From the backend directory:
```bash
docker compose up -d
```

Check the database container:
```bash
docker compose ps
```

The local Docker configuration exposes PostgreSQL on host port 5433.
4. Apply database migrations
From the backend directory:
```bash
make migrate-up
```

5. Install backend dependencies
```bash
go mod download
```

6. Configure the frontend
Open another terminal:
```bash
cd frontend
```
```bash
cp .env.example .env.local
```

Set the frontend API origin:
```bash
NEXT_PUBLIC_API_URL=http://localhost:8080
```

Do not append /api/v1; the frontend API client adds that path.
7. Install frontend dependencies
```bash
npm install
```

## Environment Configuration
### Backend Environment Variables
The backend loads local configuration from backend/.env. Environment variables supplied by the operating system or hosting platform take precedence over values loaded from the file.
| Variable | Description | Local default |
| --- | --- | --- |
| PORT | Port supplied by the hosting platform | Platform supplied |
| APP_PORT | Fallback HTTP port | 8080 |
| APP_ENV | Application environment | development |
| DATABASE_URL | Full PostgreSQL connection URL | Empty |
| DB_HOST | Database hostname | localhost |
| DB_PORT | Database port | 5433 |
| DB_USER | Database username | ally_user |
| DB_PASSWORD | Database password | ally_pass |
| DB_NAME | Database name | ally_db |
| DB_SSLMODE | PostgreSQL SSL mode | disable |
| JWT_SECRET | JWT signing secret | Must be configured |
| CORS_ORIGINS | Comma-separated allowed frontend origins | http://localhost:3000 |

DATABASE_URL, when provided, takes precedence over the individual database connection settings.

For production:
- Use a secure JWT secret of at least 32 characters.
- Use a managed PostgreSQL database.
- Configure the appropriate database SSL mode.
- Set CORS_ORIGINS to the deployed frontend origin.
- Never commit real credentials or .env files.
### Frontend Environment Variables
| Variable | Description | Local value |
| --- | --- | --- |
| NEXT_PUBLIC_API_URL | Backend API origin | http://localhost:8080 |

Example:
```bash
NEXT_PUBLIC_API_URL=http://localhost:8080
```

Variables prefixed with NEXT_PUBLIC_ are exposed to the browser. Do not store secrets in them.
## Database and Migrations
Ally uses PostgreSQL 16.
### Local Database Configuration
| Setting | Value |
| --- | --- |
| Database | ally_db |
| Username | ally_user |
| Password | ally_pass |
| Host port | 5433 |
| Container port | 5432 |

These are development defaults, not production credentials.
### Main Database Tables
| Table | Purpose |
| --- | --- |
| users | Registered users |
| workspaces | Team workspaces |
| workspace_members | Workspace membership and roles |
| projects | Projects belonging to workspaces |
| issues | Project issues and tasks |
| sprints | Project sprints |
| labels | Workspace-level labels |
| issue_labels | Issue-to-label relationships |
| comments | Issue comments |
| activity_logs | Recorded application activity |
| schema_migrations | Migration version tracking |

Issues are connected to sprints through the sprint_id field. A database constraint enforces one active sprint per project.
### Migration Commands
Run these commands from backend:
```bash
make migrate-up
```

The Makefile also provides migration-related commands. Review its targets before using them with a database other than the local development database.
## Running the Application
Run the backend and frontend in separate terminals.
### Backend
```bash
cd backend
```
```bash
go run cmd/server/main.go
```

The default local backend address is:
```bash
http://localhost:8080
```

Health endpoint:
```bash
http://localhost:8080/health
```

### Frontend
```bash
cd frontend
```
```bash
npm run dev
```

Open the application at:
```bash
http://localhost:3000
```

### Production Frontend Build
```bash
cd frontend
```
```bash
npm run build
```
```bash
npm run start
```

### Backend Build
```bash
cd backend
```
```bash
go build -o bin/ally cmd/server/main.go
```

## API Reference
The REST API is versioned under:
```bash
/api/v1
```

The health endpoint is:
```bash
/health
```

### Authentication
| Method | Endpoint | Description |
| --- | --- | --- |
| POST | /api/v1/auth/register | Register a user |
| POST | /api/v1/auth/login | Authenticate a user |
| POST | /api/v1/auth/refresh | Refresh authentication |
| GET | /api/v1/auth/me | Retrieve authenticated user |

### Workspaces
| Method | Endpoint | Description |
| --- | --- | --- |
| POST | /api/v1/workspaces | Create workspace |
| GET | /api/v1/workspaces | List workspaces |
| GET | /api/v1/workspaces/{workspaceID} | Retrieve workspace |
| PUT | /api/v1/workspaces/{workspaceID} | Update workspace |
| DELETE | /api/v1/workspaces/{workspaceID} | Delete workspace |
| POST | /api/v1/workspaces/{workspaceID}/leave | Leave workspace |

### Workspace Members
| Method | Endpoint | Description |
| --- | --- | --- |
| GET | /api/v1/workspaces/{workspaceID}/members | List members |
| POST | /api/v1/workspaces/{workspaceID}/members | Add a member |
| PUT | /api/v1/workspaces/{workspaceID}/members/{userID} | Update member role |
| DELETE | /api/v1/workspaces/{workspaceID}/members/{userID} | Remove a member |

### Workspace Labels
| Method | Endpoint | Description |
| --- | --- | --- |
| POST | /api/v1/workspaces/{workspaceID}/labels | Create label |
| GET | /api/v1/workspaces/{workspaceID}/labels | List labels |

### Projects
| Method | Endpoint | Description |
| --- | --- | --- |
| POST | /api/v1/workspaces/{workspaceID}/projects | Create project |
| GET | /api/v1/workspaces/{workspaceID}/projects | List projects |
| PATCH | /api/v1/projects/{projectID} | Update project |
| DELETE | /api/v1/projects/{projectID} | Archive project |

### Issues
| Method | Endpoint | Description |
| --- | --- | --- |
| POST | /api/v1/projects/{projectID}/issues | Create issue |
| GET | /api/v1/projects/{projectID}/issues | List project issues |
| GET | /api/v1/issues/{issueID} | Retrieve issue |
| PUT | /api/v1/issues/{issueID} | Update issue |
| DELETE | /api/v1/issues/{issueID} | Delete issue |
| GET | /api/v1/issues/{issueID}/activity | Retrieve issue activity |

### Issue Labels
| Method | Endpoint | Description |
| --- | --- | --- |
| GET | /api/v1/issues/{issueID}/labels | List issue labels |
| POST | /api/v1/issues/{issueID}/labels | Attach label |
| DELETE | /api/v1/issues/{issueID}/labels/{labelID} | Remove label |

### Comments
| Method | Endpoint | Description |
| --- | --- | --- |
| POST | /api/v1/issues/{issueID}/comments | Create comment |
| GET | /api/v1/issues/{issueID}/comments | List comments |
| PUT | /api/v1/comments/{commentID} | Update comment |
| DELETE | /api/v1/comments/{commentID} | Delete comment |

### Sprints
| Method | Endpoint | Description |
| --- | --- | --- |
| POST | /api/v1/projects/{projectID}/sprints | Create sprint |
| GET | /api/v1/projects/{projectID}/sprints | List project sprints |
| PUT | /api/v1/sprints/{sprintID} | Update sprint |
| POST | /api/v1/sprints/{sprintID}/issues | Add issue to sprint |
| DELETE | /api/v1/sprints/{sprintID}/issues/{issueID} | Remove issue from sprint |

Authenticated endpoints require the appropriate authentication credentials. Authorization rules are enforced by the backend.
## Testing and Code Quality
### Backend Tests
Run all backend tests:
```bash
cd backend
```
```bash
go test ./...
```

Run tests with verbose output:
```bash
go test ./... -v
```

Run static analysis:
```bash
go vet ./...
```

Build the backend:
```bash
go build ./cmd/server
```

Some integration tests may require a configured test database. Use a dedicated test database rather than a production database.
### Frontend Checks
Run TypeScript checks:
```bash
cd frontend
```
```bash
npx tsc --noEmit
```

Run ESLint:
```bash
npm run lint
```

Build the frontend:
```bash
npm run build
```

The frontend package currently defines development, build, start, and lint scripts. It does not currently define an npm test script.
## Deployment
The backend contains a Render deployment configuration at:
backend/render.yaml

The configuration defines a Go web service named ally-api.

Deployment configuration does not mean the application is already deployed. Production deployment and verification remain separate steps.
### Backend Deployment
When configuring the backend on Render:
1. Connect the Ally repository.
2. Set the service root directory to backend.
3. Use the repository's Render configuration or equivalent build settings.
4. Configure production environment variables.
5. Configure a production PostgreSQL database.
6. Set CORS_ORIGINS to the deployed frontend origin.
7. Deploy the service.
8. Verify the /health endpoint.
Configured build command:
```bash
go build -o bin/ally cmd/server/main.go
```

Configured start command:
```bash
./bin/ally
```

The backend supports the PORT environment variable supplied by the hosting platform.
### Frontend Deployment
The frontend can be deployed to Vercel or another platform supporting Next.js.

Use frontend as the project root and configure:
```bash
NEXT_PUBLIC_API_URL=https://your-backend-domain
```

Replace the example value with the actual deployed backend origin.

Build command:
```bash
npm run build
```

### Production Verification Checklist
- [ ] Production PostgreSQL database configured.
- [ ] Database migrations applied.
- [ ] Secure JWT secret configured.
- [ ] Production CORS origins configured.
- [ ] Frontend API URL configured.
- [ ] Backend deployed.
- [ ] Backend health endpoint verified.
- [ ] Frontend deployed.
- [ ] Registration and login tested.
- [ ] Workspace membership permissions tested.
- [ ] Project creation and editing tested.
- [ ] Issue workflows tested.
- [ ] Sprint workflows tested.
- [ ] Comments and activity history tested.
- [ ] Browser console and server logs reviewed.
- [ ] Secrets checked to ensure they are not exposed.
## Current Scope and Limitations
The current application includes authentication, workspace management, project management, issue workflows, sprint management, labels, comments, and activity tracking.

The following distinctions are important:
- Workspace member management currently adds existing registered users. It is not a complete email invitation system with invitation delivery, tokens, acceptance, and expiry.
- Deployment configuration exists, but production deployment has not yet been verified.
- The frontend package does not currently define an npm test script.
- Production readiness must be established through deployment and end-to-end verification, not simply by a successful local build.
Further improvements should be guided by testing and real-world usage.
## Contributing
Contributions and improvements are welcome.
1. Create a focused branch for your change.
2. Keep changes scoped to a feature or fix.
3. Run relevant tests and quality checks.
4. Review the final Git diff.
5. Submit a pull request with a clear description.
## License
No root-level project license has been specified in this README. Review the repository's license files and ownership terms before redistributing or using the project.
