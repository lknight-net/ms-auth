package validation

import (
	"net/mail"
	"strings"
	"unicode/utf8"
)

type LoginType string

const (
	LoginByUsername LoginType = "username"
	LoginByEmail    LoginType = "email"
)

func RuleUsernameRequired(username string) bool {
	return username != ""
}

func RuleEmailRequired(email string) bool {
	return email != ""
}

func RulePasswordRequired(password string) bool {
	return password != ""
}

func RuleLoginRequired(username, email string) (LoginType, bool) {
	if username != "" && email == "" {
		return LoginByUsername, true
	}

	if username == "" && email != "" {
		return LoginByEmail, true
	}

	return "", false
}

func RuleLengthUsername(username string) bool {
	length := utf8.RuneCountInString(username)
	return length >= 4 && length <= 16
}

func RuleUsernameCharacters(username string) bool {
	for _, char := range username {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '(' ||
			char == ')') {
			return false
		}
	}

	return true
}

func RuleEmail(email string) bool {
	if len(email) > 254 || email == "" {
		return false
	}

	addr, err := mail.ParseAddress(email)
	if err != nil {
		return false
	}

	if addr.Address != email {
		return false
	}

	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return false
	}

	if len(parts[0]) > 64 {
		return false
	}

	if !strings.Contains(parts[1], ".") {
		return false
	}

	return true
}

func RuleLengthPassword(password string) bool {
	length := utf8.RuneCountInString(password)
	return length >= 8 && length <= 30
}
