package user

import (
	"context"
	"errors"
	"log/slog"
	"ms-auth/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	db *pgxpool.Pool

	log *slog.Logger
}

func (u *User) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	query := `SELECT id, username, email, password, isEmailConfirmation, createdAt, role, permissionLogin  FROM users WHERE email = $1`

	var user model.User
	err := u.db.QueryRow(ctx, query, email).
		Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.IsEmailConfirmation, &user.CreatedAt, &user.Role, &user.PermissionLogin)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrorUserNotFound
		}
		return nil, err
	}
	return &user, nil

}

func (u *User) GetUserByUsername(ctx context.Context, username string) (*model.User, error) {
	query := `SELECT id, username, email, password, isEmailConfirmation, createdAt, role, permissionLogin FROM users WHERE username = $1`

	var user model.User
	err := u.db.QueryRow(ctx, query, username).
		Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.IsEmailConfirmation, &user.CreatedAt, &user.Role, &user.PermissionLogin)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrorUserNotFound
		}
		return nil, err
	}
	return &user, nil

}

func (u *User) CreateUser(ctx context.Context, user *model.User) error {
	query := `INSERT INTO users (username, email, password, isEmailConfirmation, createdAt, role, permissionLogin) VALUES ($1, $2, $3, $4, $5, $6, $7)`

	if _, err := u.db.Exec(ctx, query, user.Username, user.Email, user.Password, user.IsEmailConfirmation, user.CreatedAt, user.Role, user.PermissionLogin); err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" && pgErr.ConstraintName == "unique_user_email" {
				return ErrorEmailAlreadyExist
			} else if pgErr.Code == "23505" && pgErr.ConstraintName == "unique_user_username" {
				return ErrorUsernameAlreadyExist
			}
		}
		return err
	}

	return nil
}

func NewUserRepository(db *pgxpool.Pool, log *slog.Logger) *User {
	return &User{db: db, log: log}
}
