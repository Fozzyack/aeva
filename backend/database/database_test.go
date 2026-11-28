package database

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestOpenInvalidURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:password@localhost:invalid/db")
	db, err := Open()
	if err == nil || db != nil {
		t.Fatalf("Open() = %v, %v; want nil database and error", db, err)
	}
}

func TestOpenConnectionFailure(t *testing.T) {
	t.Setenv("DATABASE_URL", "host=/nonexistent-aevo-postgres-socket user=aevo dbname=aevo connect_timeout=1")
	db, err := Open()
	if err == nil || db != nil || !strings.Contains(err.Error(), "ping database") {
		t.Fatalf("Open() = %v, %v; want ping error", db, err)
	}
}

func TestMigrateFSInvalidInputs(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if _, err := MigrateFS(nil, fstest.MapFS{}); err == nil {
		t.Fatal("expected nil database error")
	}
	if _, err := MigrateFS(db, nil); err == nil {
		t.Fatal("expected nil filesystem error")
	}
	if _, err := MigrateFS(db, fstest.MapFS{}); err == nil {
		t.Fatal("expected empty migration filesystem error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func expectVersionTable(mock sqlmock.Sqlmock, applied bool, versions ...int64) {
	mock.ExpectQuery("SELECT EXISTS").WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	rows := sqlmock.NewRows([]string{"version_id", "is_applied"})
	if applied {
		if len(versions) == 0 {
			versions = []int64{1}
		}
		for _, version := range versions {
			rows.AddRow(version, true)
		}
	}
	rows.AddRow(0, true)
	mock.ExpectQuery("SELECT version_id, is_applied").WillReturnRows(rows)
	if !applied {
		mock.ExpectQuery("SELECT version_id, is_applied").WillReturnRows(sqlmock.NewRows([]string{"version_id", "is_applied"}).AddRow(0, true))
	}
}

func TestMigrateEmbedded(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT EXISTS").WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectBegin()
	mock.ExpectExec("CREATE TABLE goose_db_version").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO goose_db_version").WithArgs(int64(0), true).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	mock.ExpectQuery("SELECT version_id, is_applied").WillReturnRows(sqlmock.NewRows([]string{"version_id", "is_applied"}).AddRow(0, true))
	mock.ExpectQuery("SELECT version_id, is_applied").WillReturnRows(sqlmock.NewRows([]string{"version_id", "is_applied"}).AddRow(0, true))
	mock.ExpectBegin()
	mock.ExpectExec("CREATE TABLE branches").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO branches").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("CREATE TABLE users").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("CREATE UNIQUE INDEX users_email_unique").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("CREATE INDEX users_branch_id_idx").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO goose_db_version").WithArgs(int64(4), true).WillReturnResult(sqlmock.NewResult(2, 1))
	mock.ExpectCommit()
	mock.ExpectBegin()
	mock.ExpectExec("CREATE TABLE sessions").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("CREATE INDEX sessions_user_id_idx").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("CREATE INDEX sessions_expires_at_idx").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("INSERT INTO goose_db_version").WithArgs(int64(5), true).WillReturnResult(sqlmock.NewResult(3, 1))
	mock.ExpectCommit()
	for i, statements := range [][]string{
		{"CREATE TABLE elections", "CREATE INDEX elections_branch_id_idx"},
		{"CREATE TABLE election_positions"},
		{"CREATE TABLE candidacies"},
		{"CREATE TABLE roles", "INSERT INTO roles", "ALTER TABLE users ADD COLUMN role", "CREATE INDEX users_role_idx"},
	} {
		mock.ExpectBegin()
		for _, stmt := range statements {
			mock.ExpectExec(stmt).WillReturnResult(sqlmock.NewResult(0, 0))
		}
		mock.ExpectExec("INSERT INTO goose_db_version").WithArgs(int64(6+i), true).WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()
	}
	mock.ExpectQuery("SELECT max\\(version_id\\)").WillReturnRows(sqlmock.NewRows([]string{"max"}).AddRow(9))

	got, err := Migrate(db)
	if err != nil || got != db {
		t.Fatalf("Migrate() = %v, %v; want original database and no error", got, err)
	}

	expectVersionTable(mock, true, 4, 5, 6, 7, 8, 9)
	if _, err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateFSRollback(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	migrationFS := fstest.MapFS{
		"00001_test.sql": &fstest.MapFile{Data: []byte("-- +goose Up\nSELECT 42;\n-- +goose Down\nSELECT 1;\n"), Mode: fs.FileMode(0444)},
	}
	migrationErr := errors.New("migration failed")
	expectVersionTable(mock, false)
	mock.ExpectBegin()
	mock.ExpectExec("SELECT 42;").WillReturnError(migrationErr)
	mock.ExpectRollback()

	got, err := MigrateFS(db, migrationFS)
	if got != nil || !errors.Is(err, migrationErr) {
		t.Fatalf("MigrateFS() = %v, %v; want migration error", got, err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("database closed after migration failure: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
