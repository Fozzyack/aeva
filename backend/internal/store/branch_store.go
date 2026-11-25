package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/Fozzyack/m/internal/models"
)

type BranchStore interface {
	CreateBranch(ctx context.Context, name string) (*models.Branch, error)
	GetBranchByID(ctx context.Context, id string) (*models.Branch, error)
	UpdateBranch(ctx context.Context, id string, name string) (*models.Branch, error)
}

func NewBranchStore(db *sql.DB) BranchStore {
	return NewPostgresStore(db)
}

func (s *PostgresStore) CreateBranch(ctx context.Context, name string) (*models.Branch, error) {
	row := s.db.QueryRowContext(ctx, `INSERT INTO branches (name) VALUES ($1) RETURNING id, name`, strings.TrimSpace(name))
	return scanBranch(row, "create branch")
}

func (s *PostgresStore) GetBranchByID(ctx context.Context, id string) (*models.Branch, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, name FROM branches WHERE id = $1`, id)
	return scanBranch(row, "get branch by ID")
}

func (s *PostgresStore) UpdateBranch(ctx context.Context, id string, name string) (*models.Branch, error) {
	row := s.db.QueryRowContext(ctx, `UPDATE branches SET name = $1 WHERE id = $2 RETURNING id, name`, strings.TrimSpace(name), id)
	return scanBranch(row, "update branch")
}

func scanBranch(row *sql.Row, operation string) (*models.Branch, error) {
	var branch models.Branch
	if err := row.Scan(&branch.ID, &branch.Name); err != nil {
		return nil, fmt.Errorf("%s: %w", operation, err)
	}
	return &branch, nil
}
