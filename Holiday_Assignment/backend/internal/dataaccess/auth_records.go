package dataaccess

import "github.com/google/uuid"

// Used for internal login lookup
type UserCredentials struct {
	ID           uuid.UUID `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	Role         int       `json:"role"`
}

// Where DeletedAt is null
type ActiveUser struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	Role     int       `json:"role"`
}
