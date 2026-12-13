package models

// to register new user
type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
