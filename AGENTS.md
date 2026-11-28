# AGENTS.md

AEVO is a demo voting/members app: a Go API in `backend/` and a Next.js App Router frontend in `frontend/`, backed by Postgres from `docker-compose.yaml`. Treat it as sample code, not production.

## Layout

- `backend/` — Go 1.27 API: chi router, `database/sql` + pgx stdlib, zerolog, goose SQL migrations.
- `frontend/` — Next.js 16 App Router. Read `frontend/AGENTS.md` first; that Next version differs from most examples.
- `static-frontend/` — archived pre-Next.js page. Do not develop here.
- `docker-compose.yaml` — local Postgres only (db on 127.0.0.1:5432, user/pass/db `aevo`).

## Commands

Backend (run from `backend/`):

- `go test ./...` — unit tests (no DB needed).
- `TEST_DATABASE_URL=postgres://aevo:password@127.0.0.1:5432/aevo go test -tags integration ./...` — integration tests; each runs in a throwaway schema.
- `go run .` — start API on :8080 (`-port` flag to change).
- `go run ./cmd/seed-user` — seed `member@example.com` / `password123`.
- `gofmt -l .` and `go vet ./...` — formatting/lint.

Frontend (run from `frontend/`): `npm ci`, `npm run dev`, `npm run build`, `npm start`. There is no lint or test script.

Database (from repo root): `docker compose up -d --wait db`.

## Conventions and gotchas

- Config is environment-only. Go needs `DATABASE_URL`; the Next server needs `BACKEND_URL` (e.g. `http://127.0.0.1:8080`). `.env*` files are gitignored.
- Migrations: add `backend/migrations/000NN_verb_noun.sql` with `-- +goose Up` and `-- +goose Down`, unique increasing prefix. Never edit a migration that has already run — goose won't reapply it. Migrations assume a fresh DB; reset with `docker compose down -v`.
- Go layers: SQL in `internal/store`, HTTP handlers in `internal/api`, wiring in `internal/router`, models in `internal/models`. No ORM — hand-written SQL. Unit tests use `go-sqlmock`.
- Auth flows browser → `frontend/app/api/login/route.js` → Go; Go sets an HTTP-only session cookie that Next relays.
- Never commit `.env` files, `node_modules/`, or `.next/`.

# When Making Changes

- Keep changes scoped to the tasks.
- If a fix needs to be made fix the root issue and **DO NOT** patch arount it.
- When making changes to anything (code, documentation etc) make sure to commit changes.
