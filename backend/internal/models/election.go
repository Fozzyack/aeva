package models

import "time"

type Election struct {
	ID       string    `json:"id" db:"id"`
	BranchID string    `json:"branch_id" db:"branch_id"`
	Name     string    `json:"name" db:"name"`
	OpensAt  time.Time `json:"opens_at" db:"opens_at"`
	ClosesAt time.Time `json:"closes_at" db:"closes_at"`
}
