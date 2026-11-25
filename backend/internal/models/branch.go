package models

type Branch struct {
	ID   string `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}
