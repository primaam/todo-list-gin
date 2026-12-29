# Todo List API (Gin + GORM + PostgreSQL)

Backend API for todo list management with JWT authentication, categories, and user profiles. Built with Go, Gin web framework, GORM ORM, and PostgreSQL database. Designed for learning backend Go development from scratch.

## 🚀 Key Features (3 MVP)

### MVP 1: Authentication & Security
- **Sign up** — register new user with email and password
- **Login** — access token valid for **15 minutes**, refresh token valid for **24 hours**
- **Remember me** — refresh token valid for **7 days** (168 hours)
- **Change password** — change password with old password verification
- All routes protected by JWT middleware

### MVP 2: CRUD To-Do List
- **Create** — create new todo (title, description, optional category)
- **Read detail** — view single todo by ID
- **Update** — change title, description, completion status, and category
- **Delete** — remove todo
- Without category → automatically goes to **"Uncategorized"**

### MVP 3: CRUD Category & Profile
- **Category** — create, read, update, delete categories (separate from todos)
- **Profile** — public data (nickname, profile photo) and sensitive data (date of birth, address)

## 📁 Project Structure

```
todo-list-gin/
├── cmd/server/main.go          # Application entry point
├── internal/
│   ├── config/                 # Environment configuration
│   ├── handler/                # Gin controllers (routes & request handlers)
│   ├── middleware/             # Auth middleware (JWT verification)
│   ├── model/                  # Database model structs (GORM)
│   ├── repository/             # Database access (GORM queries)
│   └── service/                # Business logic
├── pkg/
│   ├── jwt/                    # JWT token creation & verification utilities
│   └── password/               # Password hashing utilities (bcrypt)
├── migrations/                 # SQL migration files
├── docs/
│   └── mvp-stories/            # Stories & explanations for each MVP
├── docker-compose.yml          # Run Postgres + App via Docker
├── Dockerfile                  # Build Go app image
├── .env.example                # Example environment variables
├── .gitignore                  # Files not to push to git
└── go.mod                      # Go dependencies
```

## 🛠️ Installation & Running

### Prerequisites
- [Go](https://go.dev/) 1.22 or newer
- [Docker](https://www.docker.com/) + [OrbStack](https://orbstack.dev/) (Mac)
- [Postman](https://www.postman.com/) or browser for API testing

### Option 1: Using Docker (Recommended)

1. Clone or create this project
2. Copy `.env.example` to `.env`:
   ```bash
   cp .env.example .env
   ```
3. Run with Docker Compose:
   ```bash
   docker-compose up --build
   ```
4. Server will run at `http://localhost:8080`
5. PostgreSQL runs at `localhost:5432`

### Option 2: Without Docker (Manual)

1. Make sure PostgreSQL is installed and running
2. Create database `todo_list`
3. Copy `.env.example` to `.env` and adjust database config
4. Install dependencies:
   ```bash
   go mod tidy
   ```
5. Run migrations (optional, GORM auto-migrates on first run):
   ```bash
   psql -U postgres -d todo_list -f migrations/001_init_schema.sql
   ```
6. Run the application:
   ```bash
   go run ./cmd/server
   ```

## 🧪 API Testing

Use Postman or curl to test endpoints:

### Example: Signup
```bash
curl -X POST http://localhost:8080/auth/signup \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123","full_name":"John Doe"}'
```

### Example: Login
```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123","remember_me":false}'
```

### Example: Create To-Do (requires access token)
```bash
curl -X POST http://localhost:8080/todos \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <ACCESS_TOKEN>" \
  -d '{"title":"Learn Go","description":"Learn Gin framework","category_id":null}'
```

## 📖 MVP Documentation

See folder `docs/mvp-stories/` for stories and detailed explanations for each feature:
- [mvp-1-auth.md](docs/mvp-stories/mvp-1-auth.md) — Authentication & Security
- [mvp-2-todo.md](docs/mvp-stories/mvp-2-todo.md) — CRUD To-Do List
- [mvp-3-category-profile.md](docs/mvp-stories/mvp-3-category-profile.md) — Categories & Profiles

## ⚠️ .gitignore & Security

The `.gitignore` file is included to prevent sensitive files from being pushed to git:

| File/Folder | Reason not to push |
|-------------|-------------------|
| `.env` | Contains secrets (JWT_SECRET, DB_PASSWORD, etc.) that must not be exposed |
| `.env.local` | Local-specific configuration |
| `bin/`, `dist/` | Build output binaries — can be regenerated with `go build` |
| `.DS_Store`, `Thumbs.db` | OS system files, not relevant to Go code |
| `.vscode/`, `.idea/` | IDE personal configuration |
| `go.work` | Go workspace that may differ per developer |
| `coverage.out` | Test coverage output |

**Never commit `.env` to git** because it contains secrets and database credentials. Use `.env.example` as a safe template to share with team members.

## 📦 Tech Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.22 |
| Web Framework | Gin |
| ORM | GORM |
| Database | PostgreSQL |
| JWT | golang-jwt/jwt/v5 |
| Password Hash | bcrypt (golang.org/x/crypto) |
| Env Loader | godotenv |
| Container | Docker + OrbStack |

## 🎓 For Go Beginners

This project is designed to help you learn:
1. Clean Go project structure (cmd/, internal/, pkg/)
2. Separation of concerns: Handler → Service → Repository
3. Using GORM for database operations
4. JWT authentication (access token + refresh token)
5. Password security with bcrypt
6. Containerizing Go applications with Docker
