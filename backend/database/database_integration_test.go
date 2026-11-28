//go:build integration

package database

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Fozzyack/m/internal/store"
	"github.com/Fozzyack/m/migrations"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pressly/goose/v3"
)

// integrationDB isolates each test in a temporary schema, leaving local data intact.
func integrationDB(t *testing.T) *sql.DB {
	t.Helper()
	rawURL := os.Getenv("TEST_DATABASE_URL")
	if rawURL == "" {
		t.Fatal("TEST_DATABASE_URL must point to a running test PostgreSQL database")
	}
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
		t.Fatal("TEST_DATABASE_URL must be a postgres:// or postgresql:// URL")
	}
	t.Setenv("DATABASE_URL", rawURL)
	admin, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close() })

	// Only generated digits and a fixed prefix enter the SQL identifier.
	schema := fmt.Sprintf("aevo_integration_%d", time.Now().UnixNano())
	if _, err := admin.Exec(`CREATE SCHEMA "` + schema + `"`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(`DROP SCHEMA "` + schema + `" CASCADE`); err != nil {
			t.Errorf("clean up integration schema: %v", err)
		}
	})

	query := u.Query()
	query.Set("search_path", schema)
	u.RawQuery = query.Encode()
	t.Setenv("DATABASE_URL", u.String())
	db, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestIntegrationOpenAndMigrate(t *testing.T) {
	db := integrationDB(t)
	for i := 0; i < 2; i++ {
		got, err := Migrate(db)
		if err != nil || got != db {
			t.Fatalf("Migrate() = %v, %v; want original pool and no error", got, err)
		}
	}

	for _, version := range []int{4, 5, 6, 7, 8, 9} {
		var count int
		if err := db.QueryRow(`SELECT count(*) FROM goose_db_version WHERE version_id = $1 AND is_applied`, version).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("migration %d applied %d times; want 1", version, count)
		}
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("pool unusable after migrations: %v", err)
	}
}

func TestIntegrationLoginTables(t *testing.T) {
	db := integrationDB(t)
	if _, err := Migrate(db); err != nil {
		t.Fatal(err)
	}

	var userID string
	var name string
	if err := db.QueryRow(`INSERT INTO users (name, email, password_hash)
		VALUES ('Test Member', 'member@example.com', 'test-password-hash') RETURNING id, name`).Scan(&userID, &name); err != nil {
		t.Fatal(err)
	}
	if name != "Test Member" {
		t.Fatalf("name = %q; want Test Member", name)
	}
	if _, err := db.Exec(`INSERT INTO users (name, email, password_hash)
		VALUES ('  ', 'blank@example.com', 'another-hash')`); err == nil {
		t.Fatal("accepted a blank name")
	}
	if _, err := db.Exec(`INSERT INTO users (name, email, password_hash)
		VALUES ('Other Member', 'MEMBER@example.com', 'another-hash')`); err == nil {
		t.Fatal("accepted a case-insensitive duplicate email")
	}

	var sessionID string
	var createdAt, expiresAt time.Time
	if err := db.QueryRow(`INSERT INTO sessions (user_id, token_hash, expires_at)
		VALUES ($1, 'test-token-hash', now() + interval '1 hour')
		RETURNING id, created_at, expires_at`, userID).Scan(&sessionID, &createdAt, &expiresAt); err != nil {
		t.Fatal(err)
	}
	if sessionID == "" || createdAt.IsZero() || !expiresAt.After(createdAt) {
		t.Fatal("invalid session defaults or expiry")
	}
	if _, err := db.Exec(`INSERT INTO sessions (user_id, token_hash, expires_at)
		VALUES ($1, 'test-token-hash', now() + interval '1 hour')`, userID); err == nil {
		t.Fatal("accepted a duplicate session token hash")
	}
	if _, err := db.Exec(`INSERT INTO sessions (user_id, token_hash, expires_at)
		VALUES ($1, 'expired-token-hash', now() - interval '1 hour')`, userID); err == nil {
		t.Fatal("accepted expiry before session creation")
	}
	if _, err := db.Exec(`INSERT INTO sessions (user_id, token_hash, expires_at)
		VALUES (gen_random_uuid(), 'orphan-token-hash', now() + interval '1 hour')`); err == nil {
		t.Fatal("accepted a session without a user")
	}
	if _, err := db.Exec(`DELETE FROM users WHERE id = $1`, userID); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM sessions WHERE user_id = $1`, userID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("deleting a user did not cascade to their sessions")
	}
}

func TestIntegrationUserRoles(t *testing.T) {
	db := integrationDB(t)
	ctx := t.Context()
	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(ctx, 8); err != nil {
		t.Fatal(err)
	}

	var existingID string
	if err := db.QueryRow(`INSERT INTO users (name, email, password_hash)
		VALUES ('Existing Member', 'existing@example.com', 'test-hash') RETURNING id`).Scan(&existingID); err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatal(err)
	}

	users := store.NewUserStore(db)
	existing, err := users.GetUserByID(ctx, existingID)
	if err != nil {
		t.Fatal(err)
	}
	if existing.Role != "member" {
		t.Fatalf("existing user role = %q; want member", existing.Role)
	}
	created, err := users.CreateUser(ctx, "New Member", "new@example.com", "test-hash")
	if err != nil {
		t.Fatal(err)
	}
	if created.Role != "member" {
		t.Fatalf("new user role = %q; want member", created.Role)
	}

	_, err = db.Exec(`UPDATE users SET role = 'unknown' WHERE id = $1`, created.ID)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23503" {
		t.Fatalf("assigning an unknown role should violate the foreign key, got %v", err)
	}
	if _, err := db.Exec(`INSERT INTO roles (name) VALUES ('organizer')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE users SET role = 'organizer' WHERE id = $1`, created.ID); err != nil {
		t.Fatal(err)
	}
	updated, err := users.UpdateUser(ctx, created.ID, "Updated Member", created.Email, "new-test-hash")
	if err != nil {
		t.Fatal(err)
	}
	if updated.Role != "organizer" {
		t.Fatalf("profile update returned role %q; want organizer", updated.Role)
	}

	if _, err := provider.Down(ctx); err != nil {
		t.Fatal(err)
	}
	var name string
	if err := db.QueryRow(`SELECT name FROM users WHERE id = $1`, created.ID).Scan(&name); err != nil {
		t.Fatalf("rolling back roles should preserve users: %v", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("reapplying roles after rollback: %v", err)
	}
}

func TestIntegrationMigrationRollback(t *testing.T) {
	db := integrationDB(t)
	migrationFS := fstest.MapFS{
		"00001_rollback.sql": &fstest.MapFile{Data: []byte(`-- +goose Up
CREATE TABLE rollback_probe (id INTEGER PRIMARY KEY);
INSERT INTO rollback_probe VALUES (1);
INSERT INTO rollback_probe VALUES (1);
-- +goose Down
DROP TABLE rollback_probe;
`)},
	}
	if got, err := MigrateFS(db, migrationFS); err == nil || got != nil {
		t.Fatalf("MigrateFS() = %v, %v; want nil pool and migration error", got, err)
	}
	var absent bool
	if err := db.QueryRow(`SELECT to_regclass('rollback_probe') IS NULL`).Scan(&absent); err != nil {
		t.Fatal(err)
	}
	if !absent {
		t.Fatal("failed migration left its table behind")
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM goose_db_version WHERE version_id = 1 AND is_applied`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatal("failed migration was recorded as applied")
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("pool unusable after migration failure: %v", err)
	}
}
