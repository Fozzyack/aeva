<div align="center">

# AEVO

**A small members-voting app — Go API, Next.js frontend, PostgreSQL.**

<sub>Demo / sample project for CFC. Not production code.</sub>

</div>

---

## What's inside

| Path | Description |
| --- | --- |
| `backend/` | Go API — chi router, `database/sql` with pgx, zerolog, goose migrations |
| `frontend/` | Next.js 16 App Router UI (login, dashboard, ballot, stats) |
| `static-frontend/` | Archived pre-Next.js prototype — not developed |
| `docker-compose.yaml` | Local PostgreSQL 17 |

**Stack:** Go 1.27 · PostgreSQL 17 · Next.js 16 · React 19

## Getting started

Prerequisites: Go 1.27+, Node 20+, Docker.

**1. Start the database** (from the repo root):

```sh
docker compose up -d --wait db
```

**2. Configure and run the API:**

```sh
cd backend
cat > .env <<'EOF'
DATABASE_URL=postgres://aevo:password@127.0.0.1:5432/aevo?sslmode=disable
EOF
go run .
```

The server listens on `:8080` and applies pending migrations on startup.

**3. Seed a test member** (new terminal):

```sh
cd backend
go run ./cmd/seed-user
```

```text
email:    member@example.com
password: password123
```

**4. Run the frontend:**

```sh
cd frontend
npm ci
echo 'BACKEND_URL=http://127.0.0.1:8080' > .env.local
npm run dev
```

Open <http://localhost:3000> and sign in at `/login`.

## Environment variables

| Variable | Where | Purpose |
| --- | --- | --- |
| `DATABASE_URL` | `backend/.env` | PostgreSQL connection string |
| `BACKEND_URL` | `frontend/.env.local` | Go API origin, read server-side by Next.js |
| `SEED_USER_PASSWORD` | shell | Override the seed password |
| `POSTGRES_PASSWORD`, `POSTGRES_PORT` | root `.env` | Docker Compose overrides |

`.env*` files are gitignored — never commit them. Local defaults (`sslmode=disable`, seeded password) are for development only.

## API

| Method | Route | Notes |
| --- | --- | --- |
| `POST` | `/api/login` | Sets an HTTP-only session cookie |
| `POST` | `/api/users` | Register |
| `GET` | `/api/session` | Validate session (cookie required) |
| `PUT` | `/api/users/me` | Update profile (cookie required) |
| `GET` | `/health` | Liveness check |

The browser never talks to Go directly: `frontend/app/api/login/route.js` proxies to `BACKEND_URL` and relays the session cookie.

## Tests

```sh
cd backend
go test ./...        # unit tests, no database required
go vet ./...
gofmt -l .
```

Integration tests need a live database:

```sh
TEST_DATABASE_URL='postgres://aevo:password@127.0.0.1:5432/aevo?sslmode=disable' \
  go test -tags=integration -count=1 ./database
```

Each test runs in a throwaway schema. The frontend currently has no test or lint script.

```sh
docker compose down    # add -v to delete local data
```

## More

- [`backend/doc.md`](backend/doc.md) — database, migrations, seeding, integration tests
- [`frontend/README.md`](frontend/README.md) — pages and login flow
- [`AGENTS.md`](AGENTS.md) — conventions for AI coding agents
