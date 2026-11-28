package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/Fozzyack/m/internal/models"
)

type UserStore interface {
	CreateUser(ctx context.Context, name, email, passwordHash string) (*models.User, error)
	// UpdateUser leaves the existing password unchanged if passwordHash is empty.
	UpdateUser(ctx context.Context, id string, name, email, passwordHash string) (*models.User, error)
	GetUserByID(ctx context.Context, id string) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
}

func NewUserStore(db *sql.DB) UserStore {
	return NewPostgresStore(db)
}

func (s *PostgresStore) CreateUser(ctx context.Context, name, email, passwordHash string) (*models.User, error) {
	row := s.db.QueryRowContext(ctx, `
		INSERT INTO users (name, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, name, email, role, password_hash, created_at`, strings.TrimSpace(name), strings.TrimSpace(email), passwordHash)
	return scanUser(row, "create user")
}

func (s *PostgresStore) UpdateUser(ctx context.Context, id string, name, email, passwordHash string) (*models.User, error) {
	row := s.db.QueryRowContext(ctx, `
		UPDATE users SET name = $1, email = $2, password_hash = COALESCE(NULLIF($3, ''), password_hash) WHERE id = $4
		RETURNING id, name, email, role, password_hash, created_at`, strings.TrimSpace(name), strings.TrimSpace(email), passwordHash, id)
	return scanUser(row, "update user")
}

func (s *PostgresStore) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, name, email, role, password_hash, created_at FROM users WHERE id = $1`, id)
	return scanUser(row, "get user by ID")
}

func (s *PostgresStore) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, name, email, role, password_hash, created_at FROM users WHERE lower(email) = lower($1)`, strings.TrimSpace(email))
	return scanUser(row, "get user by email")
}

func scanUser(row *sql.Row, operation string) (*models.User, error) {
	var user models.User
	if err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Role, &user.PasswordHash, &user.CreatedAt); err != nil {
		return nil, fmt.Errorf("%s: %w", operation, err)
	}
	return &user, nil
}
