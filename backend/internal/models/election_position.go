package models

type ElectionPosition struct {
	ID           string `json:"id" db:"id"`
	ElectionID   string `json:"election_id" db:"election_id"`
	Title        string `json:"title" db:"title"`
	DisplayOrder int    `json:"display_order" db:"display_order"`
}
