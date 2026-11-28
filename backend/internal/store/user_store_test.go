package store

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Fozzyack/m/internal/models"
)

func TestUserStore(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	store := NewUserStore(db)
	want := models.User{ID: "08a5037e-a1d3-4f65-b5be-f9478e2b9ca2", Name: "Test Member", Email: "Member@example.com", Role: "member", PasswordHash: "test-hash", CreatedAt: time.Unix(100, 0).UTC()}
	rows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"id", "name", "email", "role", "password_hash", "created_at"})
	}
	userRow := func() *sqlmock.Rows {
		return rows().AddRow(want.ID, want.Name, want.Email, want.Role, want.PasswordHash, want.CreatedAt)
	}
	check := func(got *models.User, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		if got == nil || *got != want {
			t.Fatal("returned user does not match the database row")
		}
	}

	const create = `INSERT INTO users (name, email, password_hash) VALUES ($1, $2, $3) RETURNING id, name, email, role, password_hash, created_at`
	mock.ExpectQuery(create).WithArgs(want.Name, want.Email, want.PasswordHash).WillReturnRows(userRow())
	check(store.CreateUser(t.Context(), " "+want.Name+" ", " "+want.Email+" ", want.PasswordHash))

	const byID = `SELECT id, name, email, role, password_hash, created_at FROM users WHERE id = $1`
	mock.ExpectQuery(byID).WithArgs(want.ID).WillReturnRows(userRow())
	check(store.GetUserByID(t.Context(), want.ID))

	const byEmail = `SELECT id, name, email, role, password_hash, created_at FROM users WHERE lower(email) = lower($1)`
	mock.ExpectQuery(byEmail).WithArgs("member@example.com").WillReturnRows(userRow())
	check(store.GetUserByEmail(t.Context(), " member@example.com "))

	mock.ExpectQuery(byEmail).WithArgs("missing@example.com").WillReturnRows(rows())
	if user, err := store.GetUserByEmail(t.Context(), "missing@example.com"); user != nil || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected no user and sql.ErrNoRows, got error %v", err)
	}

	dbErr := errors.New("database write failed")
	mock.ExpectQuery(create).WithArgs(want.Name, want.Email, want.PasswordHash).WillReturnError(dbErr)
	if user, err := store.CreateUser(t.Context(), want.Name, want.Email, want.PasswordHash); user != nil || !errors.Is(err, dbErr) {
		t.Fatalf("expected no user and original database error, got error %v", err)
	}

	const update = `UPDATE users SET name = $1, email = $2, password_hash = COALESCE(NULLIF($3, ''), password_hash) WHERE id = $4 RETURNING id, name, email, role, password_hash, created_at`
	want.Name, want.Email, want.PasswordHash = "Updated Member", "updated@example.com", "updated-hash"
	want.Role = "organizer"
	mock.ExpectQuery(update).WithArgs(want.Name, want.Email, want.PasswordHash, want.ID).WillReturnRows(userRow())
	check(store.UpdateUser(t.Context(), want.ID, " "+want.Name+" ", " "+want.Email+" ", want.PasswordHash))

	const missingID = "568b174e-9fb5-49c3-891c-08dd2c8af75d"
	mock.ExpectQuery(update).WithArgs(want.Name, want.Email, want.PasswordHash, missingID).WillReturnRows(rows())
	if user, err := store.UpdateUser(t.Context(), missingID, want.Name, want.Email, want.PasswordHash); user != nil || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected no user and sql.ErrNoRows, got error %v", err)
	}

	mock.ExpectQuery(update).WithArgs(want.Name, want.Email, want.PasswordHash, want.ID).WillReturnError(dbErr)
	if user, err := store.UpdateUser(t.Context(), want.ID, want.Name, want.Email, want.PasswordHash); user != nil || !errors.Is(err, dbErr) {
		t.Fatalf("expected no user and original database error, got error %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
