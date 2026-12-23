package repository

import (
	"log/slog"
	"ms-auth/internal/repository/token"
	"ms-auth/internal/repository/user"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Repositories struct {
	UserRepository  *user.User
	TokenRepository *token.Token
}

func NewRepositories(db *pgxpool.Pool, log *slog.Logger) *Repositories {
	return &Repositories{
		UserRepository:  user.NewUserRepository(db, log),
		TokenRepository: token.NewTokenRepository(db, log),
	}
}
