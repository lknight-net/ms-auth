package service

import (
	"log/slog"
	"ms-auth/internal/jwt"
	"ms-auth/internal/password"
	"ms-auth/internal/repository"
	"ms-auth/internal/service/auth"
)

type Services struct {
	AuthService *auth.Auth
}

func NewServices(repository *repository.Repositories, secretJWT string, jwtManager *jwt.Manager, hashPassword *password.HashPasswordArgon, log *slog.Logger) *Services {
	return &Services{
		AuthService: auth.NewAuthService(repository.UserRepository, repository.TokenRepository, secretJWT, jwtManager, hashPassword, log),
	}
}
