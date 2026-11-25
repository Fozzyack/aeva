package store

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/Fozzyack/m/internal/models"
)

type SessionStore interface {
	CreateSession(ctx context.Context, userID string, tokenHash string, expiresAt time.Time) (*models.Session, error)
	GetSessionByTokenHash(ctx context.Context, tokenHash string) (*models.Session, error)
	DeleteSessionByTokenHash(ctx context.Context, tokenHash string) error
}

func NewSessionStore(db *sql.DB) SessionStore {
	return NewPostgresStore(db)
}

func (s *PostgresStore) CreateSession(ctx context.Context, userID string, tokenHash string, expiresAt time.Time) (*models.Session, error) {
	row := s.db.QueryRowContext(ctx, `
		INSERT INTO sessions (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, token_hash, created_at, expires_at`, userID, tokenHash, expiresAt)
	return scanSession(row, "create session")
}

func (s *PostgresStore) GetSessionByTokenHash(ctx context.Context, tokenHash string) (*models.Session, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, user_id, token_hash, created_at, expires_at
		FROM sessions WHERE token_hash = $1 AND expires_at > now()`, tokenHash)
	return scanSession(row, "get session by token hash")
}

func (s *PostgresStore) DeleteSessionByTokenHash(ctx context.Context, tokenHash string) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash); err != nil {
		return fmt.Errorf("delete session by token hash: %w", err)
	}
	return nil
}

func scanSession(row *sql.Row, operation string) (*models.Session, error) {
	var session models.Session
	if err := row.Scan(&session.ID, &session.UserID, &session.TokenHash, &session.CreatedAt, &session.ExpiresAt); err != nil {
		return nil, fmt.Errorf("%s: %w", operation, err)
	}
	return &session, nil
}
