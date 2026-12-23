package auth

import "errors"

var (
	ErrorEmailAlreadyExist    = errors.New("email already exists")
	ErrorUsernameAlreadyExist = errors.New("username already exists")
	ErrorUserNotFound         = errors.New("user not found")
	ErrorAccessTokenInvalid   = errors.New("token invalid")
	ErrorRefreshTokenNotFound = errors.New("token not found")
	ErrorRefreshTokenExpired  = errors.New("token expired")

	ErrorInvalidSecret = errors.New("invalid secret")
)
