package validation

import (
	"ms-auth/internal/http/request"
	"ms-auth/internal/validation"
)

func ValidationSignupRequest(req *request.SignUpRequest) error {

	if ok := validation.RuleUsernameRequired(req.Username); ok != true {
		return ErrorUsernameRequired
	}
	if ok := validation.RuleEmailRequired(req.Email); ok != true {
		return ErrorEmailRequired
	}
	if ok := validation.RulePasswordRequired(req.Password); ok != true {
		return ErrorPasswordRequired
	}

	if ok := validation.RuleLengthUsername(req.Username); ok != true {
		return ErrorUsernameLength
	}
	if ok := validation.RuleUsernameCharacters(req.Username); ok != true {
		return ErrorUsernameCharacters
	}
	if ok := validation.RuleEmail(req.Email); ok != true {
		return ErrorEmail
	}
	if ok := validation.RuleLengthPassword(req.Password); ok != true {
		return ErrorPasswordLength
	}

	if req.Password != req.ConfirmPassword {
		return ErrorPasswordNotConfirm
	}

	return nil
}

func ValidationLoginRequest(req *request.LoginRequest) error {

	if ok := validation.RulePasswordRequired(req.Password); ok != true {
		return ErrorPasswordRequired
	}
	if ok := validation.RuleLengthPassword(req.Password); ok != true {
		return ErrorPasswordLength
	}

	loginType, ok := validation.RuleLoginRequired(req.Username, req.Email)
	if ok != true {
		return ErrorLoginRequired
	}

	if loginType == validation.LoginByUsername {
		if ok := validation.RuleLengthUsername(req.Username); ok != true {
			return ErrorUsernameLength
		}
		if ok := validation.RuleUsernameCharacters(req.Username); ok != true {
			return ErrorUsernameCharacters
		}
	}
	if loginType == validation.LoginByEmail {
		if ok := validation.RuleEmail(req.Email); ok != true {
			return ErrorEmail
		}
	}

	return nil
}
