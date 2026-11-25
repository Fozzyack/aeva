package seed

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Fozzyack/m/internal/models"
	"github.com/Fozzyack/m/internal/store"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

// ErrUserExists reports that the email is already taken, compared
// case-insensitively. The existing user is left untouched.
var ErrUserExists = errors.New("seed user: a user with that email already exists")

// SeedUser creates a user from a plaintext password. It never overwrites an
// existing user; duplicate emails are rejected by the database.
func SeedUser(ctx context.Context, users store.UserStore, name, email, password string) (*models.User, error) {
	name, email = strings.TrimSpace(name), strings.TrimSpace(email)
	if name == "" || email == "" || password == "" {
		return nil, errors.New("seed user: name, email, and password are required")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("seed user: hash password: %w", err)
	}

	user, err := users.CreateUser(ctx, name, email, string(hash))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrUserExists
		}
		return nil, fmt.Errorf("seed user: %w", err)
	}
	return user, nil
}
