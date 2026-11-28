package store

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Fozzyack/m/internal/models"
)

func TestElectionPositionStore(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := NewElectionPositionStore(db)
	want := models.ElectionPosition{
		ID:           "15840cea-64ca-4a7d-a1bd-ff28d8442df8",
		ElectionID:   "a39c5501-dc94-4502-aed7-01b35cf8f022",
		Title:        "Chair",
		DisplayOrder: 0,
	}
	columns := []string{"id", "election_id", "title", "display_order"}
	row := func() *sqlmock.Rows {
		return sqlmock.NewRows(columns).AddRow(want.ID, want.ElectionID, want.Title, want.DisplayOrder)
	}
	check := func(got *models.ElectionPosition, err error) {
		t.Helper()
		if err != nil || got == nil || *got != want {
			t.Fatalf("want %+v, got %+v, err %v", want, got, err)
		}
	}
	const create = `INSERT INTO election_positions (election_id, title, display_order) VALUES ($1, $2, $3) RETURNING id, election_id, title, display_order`
	mock.ExpectQuery(create).WithArgs(want.ElectionID, want.Title, want.DisplayOrder).WillReturnRows(row())
	check(s.CreateElectionPosition(t.Context(), want.ElectionID, " Chair ", want.DisplayOrder))

	const byID = `SELECT id, election_id, title, display_order FROM election_positions WHERE id = $1`
	mock.ExpectQuery(byID).WithArgs(want.ID).WillReturnRows(row())
	check(s.GetElectionPositionByID(t.Context(), want.ID))

	want.ElectionID = "561fc670-d55f-4783-92ae-4e09fb88eb15"
	want.Title = "Secretary"
	want.DisplayOrder = 1
	const update = `UPDATE election_positions SET election_id = $1, title = $2, display_order = $3 WHERE id = $4 RETURNING id, election_id, title, display_order`
	mock.ExpectQuery(update).WithArgs(want.ElectionID, want.Title, want.DisplayOrder, want.ID).WillReturnRows(row())
	check(s.UpdateElectionPosition(t.Context(), want.ID, want.ElectionID, " Secretary ", want.DisplayOrder))

	mock.ExpectQuery(byID).WithArgs(want.ID).WillReturnRows(sqlmock.NewRows(columns))
	if got, err := s.GetElectionPositionByID(t.Context(), want.ID); got != nil || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing election position: got %+v, err %v", got, err)
	}
	mock.ExpectQuery(update).WithArgs(want.ElectionID, want.Title, want.DisplayOrder, want.ID).WillReturnRows(sqlmock.NewRows(columns))
	if got, err := s.UpdateElectionPosition(t.Context(), want.ID, want.ElectionID, want.Title, want.DisplayOrder); got != nil || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("update missing election position: got %+v, err %v", got, err)
	}
	createErr := errors.New("display_order constraint violation")
	mock.ExpectQuery(create).WithArgs(want.ElectionID, want.Title, -1).WillReturnError(createErr)
	if got, err := s.CreateElectionPosition(t.Context(), want.ElectionID, want.Title, -1); got != nil || !errors.Is(err, createErr) {
		t.Fatalf("create election position failure: got %+v, err %v", got, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
