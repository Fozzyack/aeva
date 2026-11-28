package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/Fozzyack/m/internal/models"
)

type ElectionPositionStore interface {
	CreateElectionPosition(ctx context.Context, electionID, title string, displayOrder int) (*models.ElectionPosition, error)
	GetElectionPositionByID(ctx context.Context, id string) (*models.ElectionPosition, error)
	UpdateElectionPosition(ctx context.Context, id, electionID, title string, displayOrder int) (*models.ElectionPosition, error)
}

func NewElectionPositionStore(db *sql.DB) ElectionPositionStore {
	return NewPostgresStore(db)
}

func (s *PostgresStore) CreateElectionPosition(ctx context.Context, electionID, title string, displayOrder int) (*models.ElectionPosition, error) {
	row := s.db.QueryRowContext(ctx, `
		INSERT INTO election_positions (election_id, title, display_order)
		VALUES ($1, $2, $3)
		RETURNING id, election_id, title, display_order`, electionID, strings.TrimSpace(title), displayOrder)
	return scanElectionPosition(row, "create election position")
}

func (s *PostgresStore) GetElectionPositionByID(ctx context.Context, id string) (*models.ElectionPosition, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, election_id, title, display_order FROM election_positions WHERE id = $1`, id)
	return scanElectionPosition(row, "get election position by ID")
}

func (s *PostgresStore) UpdateElectionPosition(ctx context.Context, id, electionID, title string, displayOrder int) (*models.ElectionPosition, error) {
	row := s.db.QueryRowContext(ctx, `
		UPDATE election_positions SET election_id = $1, title = $2, display_order = $3 WHERE id = $4
		RETURNING id, election_id, title, display_order`, electionID, strings.TrimSpace(title), displayOrder, id)
	return scanElectionPosition(row, "update election position")
}

func scanElectionPosition(row *sql.Row, operation string) (*models.ElectionPosition, error) {
	var position models.ElectionPosition
	if err := row.Scan(&position.ID, &position.ElectionID, &position.Title, &position.DisplayOrder); err != nil {
		return nil, fmt.Errorf("%s: %w", operation, err)
	}
	return &position, nil
}
