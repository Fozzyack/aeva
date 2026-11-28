package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/Fozzyack/m/internal/models"
)

type ElectionStore interface {
	CreateElection(ctx context.Context, branchID, name string, opensAt, closesAt time.Time) (*models.Election, error)
	GetElectionByID(ctx context.Context, id string) (*models.Election, error)
	UpdateElection(ctx context.Context, id, branchID, name string, opensAt, closesAt time.Time) (*models.Election, error)
}

func NewElectionStore(db *sql.DB) ElectionStore {
	return NewPostgresStore(db)
}

func (s *PostgresStore) CreateElection(ctx context.Context, branchID, name string, opensAt, closesAt time.Time) (*models.Election, error) {
	row := s.db.QueryRowContext(ctx, `
		INSERT INTO elections (branch_id, name, opens_at, closes_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, branch_id, name, opens_at, closes_at`, branchID, strings.TrimSpace(name), opensAt, closesAt)
	return scanElection(row, "create election")
}

func (s *PostgresStore) GetElectionByID(ctx context.Context, id string) (*models.Election, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, branch_id, name, opens_at, closes_at FROM elections WHERE id = $1`, id)
	return scanElection(row, "get election by ID")
}

func (s *PostgresStore) UpdateElection(ctx context.Context, id, branchID, name string, opensAt, closesAt time.Time) (*models.Election, error) {
	row := s.db.QueryRowContext(ctx, `
		UPDATE elections SET branch_id = $1, name = $2, opens_at = $3, closes_at = $4 WHERE id = $5
		RETURNING id, branch_id, name, opens_at, closes_at`, branchID, strings.TrimSpace(name), opensAt, closesAt, id)
	return scanElection(row, "update election")
}

func scanElection(row *sql.Row, operation string) (*models.Election, error) {
	var election models.Election
	if err := row.Scan(&election.ID, &election.BranchID, &election.Name, &election.OpensAt, &election.ClosesAt); err != nil {
		return nil, fmt.Errorf("%s: %w", operation, err)
	}
	return &election, nil
}
