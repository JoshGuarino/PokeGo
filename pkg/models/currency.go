package models

// Represents a single currency resource
type Currency struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Names []Name `json:"names"`
}
