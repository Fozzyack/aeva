package store

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Fozzyack/m/internal/models"
)

func TestElectionStore(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := NewElectionStore(db)
	want := models.Election{
		ID:       "15840cea-64ca-4a7d-a1bd-ff28d8442df8",
		BranchID: "a39c5501-dc94-4502-aed7-01b35cf8f022",
		Name:     "Annual election",
		OpensAt:  time.Date(2026, time.June, 1, 9, 0, 0, 0, time.UTC),
		ClosesAt: time.Date(2026, time.June, 2, 9, 0, 0, 0, time.UTC),
	}
	columns := []string{"id", "branch_id", "name", "opens_at", "closes_at"}
	row := func() *sqlmock.Rows {
		return sqlmock.NewRows(columns).AddRow(want.ID, want.BranchID, want.Name, want.OpensAt, want.ClosesAt)
	}
	check := func(got *models.Election, err error) {
		t.Helper()
		if err != nil || got == nil || *got != want {
			t.Fatalf("want %+v, got %+v, err %v", want, got, err)
		}
	}
	const create = `INSERT INTO elections (branch_id, name, opens_at, closes_at) VALUES ($1, $2, $3, $4) RETURNING id, branch_id, name, opens_at, closes_at`
	mock.ExpectQuery(create).WithArgs(want.BranchID, want.Name, want.OpensAt, want.ClosesAt).WillReturnRows(row())
	check(s.CreateElection(t.Context(), want.BranchID, " Annual election ", want.OpensAt, want.ClosesAt))

	const byID = `SELECT id, branch_id, name, opens_at, closes_at FROM elections WHERE id = $1`
	mock.ExpectQuery(byID).WithArgs(want.ID).WillReturnRows(row())
	check(s.GetElectionByID(t.Context(), want.ID))

	want.BranchID = "561fc670-d55f-4783-92ae-4e09fb88eb15"
	want.Name = "Special election"
	want.OpensAt = want.OpensAt.AddDate(0, 1, 0)
	want.ClosesAt = want.ClosesAt.AddDate(0, 1, 0)
	const update = `UPDATE elections SET branch_id = $1, name = $2, opens_at = $3, closes_at = $4 WHERE id = $5 RETURNING id, branch_id, name, opens_at, closes_at`
	mock.ExpectQuery(update).WithArgs(want.BranchID, want.Name, want.OpensAt, want.ClosesAt, want.ID).WillReturnRows(row())
	check(s.UpdateElection(t.Context(), want.ID, want.BranchID, " Special election ", want.OpensAt, want.ClosesAt))

	mock.ExpectQuery(byID).WithArgs(want.ID).WillReturnRows(sqlmock.NewRows(columns))
	if got, err := s.GetElectionByID(t.Context(), want.ID); got != nil || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing election: got %+v, err %v", got, err)
	}
	mock.ExpectQuery(update).WithArgs(want.BranchID, want.Name, want.OpensAt, want.ClosesAt, want.ID).WillReturnRows(sqlmock.NewRows(columns))
	if got, err := s.UpdateElection(t.Context(), want.ID, want.BranchID, want.Name, want.OpensAt, want.ClosesAt); got != nil || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("update missing election: got %+v, err %v", got, err)
	}
	createErr := errors.New("elections_valid_window constraint violation")
	mock.ExpectQuery(create).WithArgs(want.BranchID, want.Name, want.OpensAt, want.OpensAt).WillReturnError(createErr)
	if got, err := s.CreateElection(t.Context(), want.BranchID, want.Name, want.OpensAt, want.OpensAt); got != nil || !errors.Is(err, createErr) {
		t.Fatalf("create election failure: got %+v, err %v", got, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
