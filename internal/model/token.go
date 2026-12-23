package model

import "time"

type RefreshToken struct {
	ID          int
	UserID      int
	Value       string
	SessionUUID string
	IssuedAt    time.Time
	ExpiredAt   time.Time
}

type AccessToken struct {
	UserID         int
	SessionUUID    string
	Value          string
	IssuedAt       time.Time
	ExpiredAt      time.Time
	RefreshTokenID int
}
