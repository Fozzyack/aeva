package store

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Fozzyack/m/internal/models"
)

func TestSessionStore(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	store := NewSessionStore(db)
	ctx := t.Context()
	createdAt := time.Unix(100, 0).UTC()
	want := models.Session{
		ID: "13955a1c-b009-419e-baee-c08bf6514e39", UserID: "08a5037e-a1d3-4f65-b5be-f9478e2b9ca2", TokenHash: "test-hash",
		CreatedAt: createdAt, ExpiresAt: createdAt.Add(time.Hour),
	}
	rows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"id", "user_id", "token_hash", "created_at", "expires_at"})
	}
	sessionRow := func() *sqlmock.Rows {
		return rows().AddRow(want.ID, want.UserID, want.TokenHash, want.CreatedAt, want.ExpiresAt)
	}
	check := func(got *models.Session, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		if got == nil || *got != want {
			t.Fatal("returned session does not match the database row")
		}
	}

	const create = `INSERT INTO sessions (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3) RETURNING id, user_id, token_hash, created_at, expires_at`
	mock.ExpectQuery(create).WithArgs(want.UserID, want.TokenHash, want.ExpiresAt).WillReturnRows(sessionRow())
	check(store.CreateSession(ctx, want.UserID, want.TokenHash, want.ExpiresAt))

	const lookup = `SELECT id, user_id, token_hash, created_at, expires_at
		FROM sessions WHERE token_hash = $1 AND expires_at > now()`
	mock.ExpectQuery(lookup).WithArgs(want.TokenHash).WillReturnRows(sessionRow())
	check(store.GetSessionByTokenHash(ctx, want.TokenHash))

	mock.ExpectQuery(lookup).WithArgs("missing-hash").WillReturnRows(rows())
	if session, err := store.GetSessionByTokenHash(ctx, "missing-hash"); session != nil || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected no session and sql.ErrNoRows, got error %v", err)
	}

	const deleteSession = `DELETE FROM sessions WHERE token_hash = $1`
	for _, affected := range []int64{1, 0} {
		mock.ExpectExec(deleteSession).WithArgs(want.TokenHash).WillReturnResult(sqlmock.NewResult(0, affected))
		if err := store.DeleteSessionByTokenHash(ctx, want.TokenHash); err != nil {
			t.Fatal(err)
		}
	}

	dbErr := errors.New("database delete failed")
	mock.ExpectExec(deleteSession).WithArgs(want.TokenHash).WillReturnError(dbErr)
	if err := store.DeleteSessionByTokenHash(ctx, want.TokenHash); !errors.Is(err, dbErr) {
		t.Fatalf("expected original database error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
