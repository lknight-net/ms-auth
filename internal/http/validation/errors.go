package validation

import "errors"

var (
	ErrorUsernameRequired = errors.New("username is required")
	ErrorEmailRequired    = errors.New("email is required")
	ErrorPasswordRequired = errors.New("password is required")
	ErrorLoginRequired    = errors.New("username or email is required")

	ErrorUsernameLength     = errors.New("username must be between 4 and 16 characters")
	ErrorUsernameCharacters = errors.New("username can contain only English letters, digits and parentheses")
	ErrorEmail              = errors.New("invalid email address")
	ErrorPasswordLength     = errors.New("password must be between 8 and 30 characters")
	ErrorPasswordNotConfirm = errors.New("passwords do not match")
)
