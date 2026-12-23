package jwt

import "errors"

var (
	ErrTokenInvalid = errors.New("token is invalid")
	ErrClaimsToken  = errors.New("error claims token")
	ErrTokenExpired = errors.New("token is expired")
)
