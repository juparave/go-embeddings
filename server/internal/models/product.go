package models

// Product represents a product in the system
type Product struct {
	ID          string `json:"id" db:"id"`
	Model       string `json:"model" db:"model"`
	Name        string `json:"name" db:"name"`
	Description string `json:"description" db:"description"`
	IsDisabled  bool   `json:"is_disabled" db:"is_disabled"`
}
