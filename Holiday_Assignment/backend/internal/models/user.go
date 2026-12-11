package models

import "github.com/google/uuid"

// note: password not included
type User struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
}
