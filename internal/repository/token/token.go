package token

import (
	"context"
	"errors"
	"log/slog"
	"ms-auth/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Token struct {
	db *pgxpool.Pool

	log *slog.Logger
}

// todo: заглушка блять, транзакция
func (t *Token) GetRefreshTokenBySessionUUIDAndUserID(ctx context.Context, sessionUUID string, userID int) (*model.RefreshToken, error) {
	query := `SELECT (id, userID, value, sessionUUID, issuedAt, expiredAt) FROM tokens WHERE sessionUUID = $1 AND userID = $2 ORDER BY issuedAt DESC LIMIT 1`

	var token model.RefreshToken
	err := t.db.QueryRow(ctx, query, sessionUUID, userID).Scan(&token.ID, &token.UserID, &token.Value, &token.SessionUUID, &token.IssuedAt, &token.ExpiredAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrorTokenNotFound
		}
	}
	return &token, nil
}

func (t *Token) CreateToken(ctx context.Context, token *model.RefreshToken) error {
	query := `INSERT INTO tokens (userID, value, sessionUUID, issuedAt, expiredAt) VALUES ($1, $2, $3, $4, $5)`

	if _, err := t.db.Exec(ctx, query, token.UserID, token.Value, token.SessionUUID, token.ExpiredAt); err != nil {
		//var pgErr *pgconn.PgError
		//
		//if errors.As(err, &pgErr) {
		//	if pgErr.Code == "23505" && pgErr.ConstraintName == "unique_token_value" {
		//		return ErrorEmailAlreadyExist
		//	} else if pgErr.Code == "23505" && pgErr.ConstraintName == "unique_token_sessionUUID" {
		//		return ErrorUsernameAlreadyExist
		//	}
		//}
		return err
	}
	return nil
}

func NewTokenRepository(db *pgxpool.Pool, log *slog.Logger) *Token {
	return &Token{
		db:  db,
		log: log,
	}
}
