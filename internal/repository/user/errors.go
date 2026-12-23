package user

import "errors"

var (
	ErrorEmailAlreadyExist    = errors.New("email already exists")
	ErrorUsernameAlreadyExist = errors.New("username already exists")
	ErrorUserNotFound         = errors.New("user not found")
)
