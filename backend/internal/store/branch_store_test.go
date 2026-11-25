package store

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Fozzyack/m/internal/models"
)

func TestBranchStore(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := NewBranchStore(db)
	want := models.Branch{ID: "15840cea-64ca-4a7d-a1bd-ff28d8442df8", Name: "North"}
	row := func() *sqlmock.Rows { return sqlmock.NewRows([]string{"id", "name"}).AddRow(want.ID, want.Name) }
	check := func(got *models.Branch, err error) {
		t.Helper()
		if err != nil || got == nil || *got != want {
			t.Fatalf("want %+v, got %+v, err %v", want, got, err)
		}
	}
	mock.ExpectQuery(`INSERT INTO branches (name) VALUES ($1) RETURNING id, name`).WithArgs("North").WillReturnRows(row())
	check(s.CreateBranch(t.Context(), " North "))
	const byID = `SELECT id, name FROM branches WHERE id = $1`
	mock.ExpectQuery(byID).WithArgs(want.ID).WillReturnRows(row())
	check(s.GetBranchByID(t.Context(), want.ID))
	want.Name = "South"
	mock.ExpectQuery(`UPDATE branches SET name = $1 WHERE id = $2 RETURNING id, name`).WithArgs("South", want.ID).WillReturnRows(row())
	check(s.UpdateBranch(t.Context(), want.ID, " South "))
	mock.ExpectQuery(byID).WithArgs("a39c5501-dc94-4502-aed7-01b35cf8f022").WillReturnRows(sqlmock.NewRows([]string{"id", "name"}))
	if got, err := s.GetBranchByID(t.Context(), "a39c5501-dc94-4502-aed7-01b35cf8f022"); got != nil || !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("missing branch: got %+v, err %v", got, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
