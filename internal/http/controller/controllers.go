package controller

import (
	"log/slog"
	"ms-auth/internal/http/controller/auth"
	"ms-auth/internal/service"
)

type Controllers struct {
	AuthControllers *auth.Auth
}

func NewControllers(services *service.Services, log *slog.Logger) *Controllers {
	return &Controllers{
		AuthControllers: auth.NewAuthControllers(services.AuthService, log),
	}
}
