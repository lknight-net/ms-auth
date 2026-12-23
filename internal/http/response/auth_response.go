package response

import "time"

type TokensResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type AccessTokenResponse struct {
	UserID         int       `json:"user_id"`
	SessionUUID    string    `json:"session_uuid"`
	Value          string    `json:"value"`
	IssuedAt       time.Time `json:"issued_at"`
	ExpiredAt      time.Time `json:"expired_at"`
	RefreshTokenID int       `json:"refresh_token_id"`
}
