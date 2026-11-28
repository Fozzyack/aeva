package models

type Candidacy struct {
	ID         string `json:"id" db:"id"`
	PositionID string `json:"position_id" db:"position_id"`
	UserID     string `json:"user_id" db:"user_id"`
	BallotName string `json:"ballot_name" db:"ballot_name"`
}
