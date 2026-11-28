package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/Fozzyack/m/internal/models"
)

type CandidacyStore interface {
	CreateCandidacy(ctx context.Context, positionID, userID, ballotName string) (*models.Candidacy, error)
	GetCandidacyByID(ctx context.Context, id string) (*models.Candidacy, error)
	UpdateCandidacy(ctx context.Context, id, positionID, userID, ballotName string) (*models.Candidacy, error)
}

func NewCandidacyStore(db *sql.DB) CandidacyStore {
	return NewPostgresStore(db)
}

func (s *PostgresStore) CreateCandidacy(ctx context.Context, positionID, userID, ballotName string) (*models.Candidacy, error) {
	row := s.db.QueryRowContext(ctx, `
		INSERT INTO candidacies (position_id, user_id, ballot_name)
		VALUES ($1, $2, $3)
		RETURNING id, position_id, user_id, ballot_name`, positionID, userID, strings.TrimSpace(ballotName))
	return scanCandidacy(row, "create candidacy")
}

func (s *PostgresStore) GetCandidacyByID(ctx context.Context, id string) (*models.Candidacy, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, position_id, user_id, ballot_name FROM candidacies WHERE id = $1`, id)
	return scanCandidacy(row, "get candidacy by ID")
}

func (s *PostgresStore) UpdateCandidacy(ctx context.Context, id, positionID, userID, ballotName string) (*models.Candidacy, error) {
	row := s.db.QueryRowContext(ctx, `
		UPDATE candidacies SET position_id = $1, user_id = $2, ballot_name = $3 WHERE id = $4
		RETURNING id, position_id, user_id, ballot_name`, positionID, userID, strings.TrimSpace(ballotName), id)
	return scanCandidacy(row, "update candidacy")
}

func scanCandidacy(row *sql.Row, operation string) (*models.Candidacy, error) {
	var candidacy models.Candidacy
	if err := row.Scan(&candidacy.ID, &candidacy.PositionID, &candidacy.UserID, &candidacy.BallotName); err != nil {
		return nil, fmt.Errorf("%s: %w", operation, err)
	}
	return &candidacy, nil
}
