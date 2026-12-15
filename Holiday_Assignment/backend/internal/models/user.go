package models

import "github.com/google/uuid"

const (
	RoleUser       = 0
	RoleSuperadmin = 1
)

// note: password not included
type User struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
}
