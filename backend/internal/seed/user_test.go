package seed

import (
	"database/sql/driver"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Fozzyack/m/internal/store"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type passwordHashFor string

func (p passwordHashFor) Match(value driver.Value) bool {
	hash, ok := value.(string)
	return ok && bcrypt.CompareHashAndPassword([]byte(hash), []byte(p)) == nil
}

func TestSeedUser(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	const name = "Test Member"
	const email = "member@example.com"
	const password = "test password"
	const insert = `INSERT INTO users (name, email, password_hash) VALUES ($1, $2, $3) RETURNING id, name, email, role, password_hash, created_at`
	mock.ExpectQuery(insert).WithArgs(name, email, passwordHashFor(password)).WillReturnRows(
		sqlmock.NewRows([]string{"id", "name", "email", "role", "password_hash", "created_at"}).AddRow("08a5037e-a1d3-4f65-b5be-f9478e2b9ca2", name, email, "member", "returned-hash", time.Now()),
	)
	users := store.NewUserStore(db)
	user, err := SeedUser(t.Context(), users, " "+name+" ", " "+email+" ", password)
	if err != nil {
		t.Fatal(err)
	}
	if user == nil || user.ID != "08a5037e-a1d3-4f65-b5be-f9478e2b9ca2" || user.Name != name || user.Email != email || user.Role != "member" {
		t.Fatal("expected the user returned by the database")
	}

	duplicate := &pgconn.PgError{Code: "23505", ConstraintName: "users_email_unique"}
	mock.ExpectQuery(insert).WithArgs(name, email, passwordHashFor(password)).WillReturnError(duplicate)
	if user, err := SeedUser(t.Context(), users, name, email, password); user != nil || !errors.Is(err, ErrUserExists) {
		t.Fatalf("expected ErrUserExists, got %v", err)
	}

	unavailable := errors.New("connection reset")
	mock.ExpectQuery(insert).WithArgs(name, email, passwordHashFor(password)).WillReturnError(unavailable)
	if user, err := SeedUser(t.Context(), users, name, email, password); user != nil || !errors.Is(err, unavailable) {
		t.Fatalf("expected the original insert error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestSeedUserRejectsInvalidInput(t *testing.T) {
	for _, tt := range []struct {
		label, name, email, password string
		want                         error
	}{
		{label: "blank name", name: " ", email: "member@example.com", password: "test password"},
		{label: "blank email", name: "Test Member", email: " ", password: "test password"},
		{label: "empty password", name: "Test Member", email: "member@example.com"},
		{label: "long password", name: "Test Member", email: "member@example.com", password: strings.Repeat("a", 73), want: bcrypt.ErrPasswordTooLong},
	} {
		t.Run(tt.label, func(t *testing.T) {
			user, err := SeedUser(t.Context(), nil, tt.name, tt.email, tt.password)
			if user != nil || err == nil || (tt.want != nil && !errors.Is(err, tt.want)) {
				t.Fatalf("expected an input error, got %v", err)
			}
		})
	}
}
