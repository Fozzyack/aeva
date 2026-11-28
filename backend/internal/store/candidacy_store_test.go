package store

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Fozzyack/m/internal/models"
)

func TestCandidacyStore(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := NewCandidacyStore(db)
	want := models.Candidacy{
		ID:         "15840cea-64ca-4a7d-a1bd-ff28d8442df8",
		PositionID: "a39c5501-dc94-4502-aed7-01b35cf8f022",
		UserID:     "561fc670-d55f-4783-92ae-4e09fb88eb15",
		BallotName: "Alex Smith",
	}
	columns := []string{"id", "position_id", "user_id", "ballot_name"}
	row := func() *sqlmock.Rows {
		return sqlmock.NewRows(columns).AddRow(want.ID, want.PositionID, want.UserID, want.BallotName)
	}
	check := func(got *models.Candidacy, err error) {
		t.Helper()
		if err != nil || got == nil || *got != want {
			t.Fatalf("want %+v, got %+v, err %v", want, got, err)
		}
	}
	const create = `INSERT INTO candidacies (position_id, user_id, ballot_name) VALUES ($1, $2, $3) RETURNING id, position_id, user_id, ballot_name`
	mock.ExpectQuery(create).WithArgs(want.PositionID, want.UserID, want.BallotName).WillReturnRows(row())
	check(s.CreateCandidacy(t.Context(), want.PositionID, want.UserID, " Alex Smith "))

	const byID = `SELECT id, position_id, user_id, ballot_name FROM candidacies WHERE id = $1`
	mock.ExpectQuery(byID).WithArgs(want.ID).WillReturnRows(row())
	check(s.GetCandidacyByID(t.Context(), want.ID))

	want.PositionID = "7ba47e1f-ddfb-43e6-b2ab-312eed65d053"
	want.UserID = "28859c90-6e4f-4987-95bc-0b44cc681345"
	want.BallotName = "Sam Jones"
	const update = `UPDATE candidacies SET position_id = $1, user_id = $2, ballot_name = $3 WHERE id = $4 RETURNING id, position_id, user_id, ballot_name`
	mock.ExpectQuery(update).WithArgs(want.PositionID, want.UserID, want.BallotName, want.ID).WillReturnRows(row())
	check(s.UpdateCandidacy(t.Context(), want.ID, want.PositionID, want.UserID, " Sam Jones "))

	mock.ExpectQuery(byID).WithArgs(want.ID).WillReturnRows(sqlmock.NewRows(columns))
	if got, err := s.GetCandidacyByID(t.Context(), want.ID); got != nil || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing candidacy: got %+v, err %v", got, err)
	}
	mock.ExpectQuery(update).WithArgs(want.PositionID, want.UserID, want.BallotName, want.ID).WillReturnRows(sqlmock.NewRows(columns))
	if got, err := s.UpdateCandidacy(t.Context(), want.ID, want.PositionID, want.UserID, want.BallotName); got != nil || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("update missing candidacy: got %+v, err %v", got, err)
	}
	createErr := errors.New("duplicate candidacy")
	mock.ExpectQuery(create).WithArgs(want.PositionID, want.UserID, want.BallotName).WillReturnError(createErr)
	if got, err := s.CreateCandidacy(t.Context(), want.PositionID, want.UserID, want.BallotName); got != nil || !errors.Is(err, createErr) {
		t.Fatalf("create candidacy failure: got %+v, err %v", got, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
