package model

import "time"

type User struct {
	ID                  int
	Username            string
	Email               string
	Password            string
	IsEmailConfirmation bool
	CreatedAt           time.Time
	Role                Role
	PermissionLogin     PermissionLogin
}
