# Backend

## PostgreSQL

The backend uses `database/sql` (`*sql.DB`) with the `jackc/pgx/v5/stdlib`
PostgreSQL driver and Goose SQL migrations.

From the repository root, copy the example configuration and start PostgreSQL:

```sh
cp .env.example .env
docker compose up -d --wait db
```

Data persists in the `postgres_data` volume. Stop the database with
`docker compose down`; add `-v` only when you want to delete local data.
Override `POSTGRES_PASSWORD` or `POSTGRES_PORT` if needed and update the
connection string accordingly. These defaults are for local development only.

Start the server:

```sh
cd backend
go run .
```

The server and `go run ./cmd/seed-user` both load `.env` from their working
directory. From `backend/`, they fall back to the repository root `.env` if
`backend/.env` does not exist. The file is optional: already-exported variables
always take precedence. Docker Compose uses the root `.env` for its settings.
If you change the Compose password or port, update `DATABASE_URL` to match.

Use `sslmode=disable` only for local development; configure TLS appropriately
for deployed databases. The database must already exist and the configured user
must have permission to apply schema migrations.

If `DATABASE_URL` is unset, pgx uses its standard PostgreSQL environment
variables, including `PGHOST`, `PGPORT`, `PGUSER`, `PGPASSWORD`, `PGDATABASE`, and
`PGSSLMODE`.

Startup opens and pings the connection pool (with a five-second timeout), then
applies pending migrations. Connection or migration errors prevent startup.
The pool is available as `Application.DB` and is closed if migration startup
fails or the server returns.

## Migrations

Place SQL migrations directly in `backend/migrations/`, with unique increasing
numeric prefixes, for example `00006_create_events.sql`:

```sql
-- +goose Up
CREATE TABLE events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL
);

-- +goose Down
DROP TABLE events;
```

Migrations are embedded in the backend binary, so rebuild after adding or editing
a migration. `database.Migrate(db)` applies embedded migrations regardless of the
working directory. `database.MigrateFS(db, migrationFS)` accepts an alternate
`fs.FS` whose root contains migration files. Neither helper closes the caller's
pool. Goose tracks applied versions in `goose_db_version`.

### Login tables

`00004_create_users.sql` creates `users` with a required, nonblank name,
case-insensitively unique email, password hash, and creation timestamp.
`00005_create_sessions.sql` creates `sessions` with a user reference, unique
token hash, creation time, and expiry time. Deleting a user deletes their
sessions. Both files include Goose down steps; roll back sessions before users.

Application IDs are PostgreSQL-generated UUIDs, represented as strings in JSON.
Users created without a branch (including seeded users) belong to the `Unassigned`
branch created by migration 4. The rewritten migrations expect a fresh database;
Goose does not rerun previously applied versions. To reset
an **older local Compose database**, run from the repository root:

```sh
docker compose down -v
docker compose up -d --wait db
```

`down -v` permanently deletes the local database volume, including all users
and sessions. Back up data you need before resetting, and do not use this reset
on a shared database. The backend or seed command applies the migrations on
its next run.

The matching `models.User` and `models.Session` types live in
`backend/internal/models/`. Password and session-token hashes are excluded from
JSON serialization. The session store accepts only a caller-provided token hash
and filters expired sessions on lookup. Expired rows are not automatically deleted.

Each user has one role, backed by the `roles` table. Existing and new users
start as `member`. User JSON includes `role`, but account creation and profile
updates do not accept it. Roles do not currently grant or restrict access.

### Login API

`POST /api/login` accepts `Content-Type: application/json` and a body such as
`{"email":"member@example.com","password":"your password"}`. The user must
already exist and have a bcrypt password hash. A successful request returns the
user as JSON and sets a 24-hour `__Host-session` cookie (`Secure`, `HttpOnly`,
`SameSite=Lax`). The database stores only the SHA-256 hash of the session token.
Unknown emails and incorrect passwords both return `401` with the same message.

Serve this route over HTTPS for browser use and configure login rate limits
before public deployment. The Next.js login form forwards only email and password;
`name` is required when creating a user, not when signing in. The member pages
use the resulting cookie to authenticate requests to the backend.

### Create and update accounts

- `POST /api/users` accepts JSON with `name`, `email`, and `password`. It creates an account
  and returns `201` with the user. It does not verify the email or set a session
  cookie; use `POST /api/login` to sign in.
- `GET /api/users/me` requires the login cookie and returns the signed-in user.
- `PUT /api/users/me` requires the login cookie and JSON with `name`, `email`,
  and `current_password`. Omit `password` or leave it empty to keep the existing
  password. The endpoint updates the signed-in user only and returns `200` with
  the updated user. Existing sessions are not revoked.

Passwords are hashed with bcrypt and the hash is never returned. New passwords
must be at least 12 characters and no more than 72 bytes. A duplicate email
returns `409`. Use HTTPS and rate-limit account creation before public deployment.

## Seed a user

Point `DATABASE_URL` at the database where you want to create the user, then run
from `backend/`:

```sh
go run ./cmd/seed-user
```

The command has hardcoded development credentials so there is nothing to look
up when testing locally:

```text
name:     Test Member
email:    member@example.com
password: password123
```

Pass `-name`, `-email`, and/or set `SEED_USER_PASSWORD` to seed something else. These
defaults are for local development only; never reuse them in a shared or
deployed database.

The command applies pending migrations, then calls `seed.SeedUser`, which stores
a bcrypt hash and rejects passwords longer than 72 bytes. It prints the new
user's ID and the credentials to use on success. If the email already exists
(even with different capitalization), it reports that the user exists and
leaves the existing user unchanged. Normal server startup does not seed users.

## Checks

```sh
cd backend
go test ./...
go vet ./...
```

Database unit tests use SQL mocks and do not require a running PostgreSQL server.

### PostgreSQL integration tests

From the repository root, start the Compose database and run the integration
suite against it:

```sh
docker compose up -d --wait db
cd backend
TEST_DATABASE_URL='postgres://aevo:password@127.0.0.1:5432/aevo?sslmode=disable' \
  go test -tags=integration -count=1 -v ./database
```

Adjust the URL if you override `POSTGRES_PASSWORD` or `POSTGRES_PORT`.
Integration tests require an explicit `TEST_DATABASE_URL`; they fail rather than
silently skip when it is missing. The configured user must be able to create
schemas. Each test creates an isolated schema and drops it afterward, without
modifying application tables. An interrupted test may leave a schema named
`aevo_integration_*` that can be removed manually.

These tests exercise real connections, embedded migrations, repeat migration
runs, transactional rollback on SQL failure, and pool usability after migrations.
The `-count=1` flag prevents cached results from hiding database failures.

After testing, stop PostgreSQL from the repository root:

```sh
docker compose down
```

