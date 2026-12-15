package models

// to register new user
type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// to log in an existing user
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login and refresh response. Refresh token is sent in a cookie.
type SessionResponse struct {
	User        User   `json:"user"`
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
}
