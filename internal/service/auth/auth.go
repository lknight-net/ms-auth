package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"ms-auth/internal/jwt"
	"ms-auth/internal/model"
	pass "ms-auth/internal/password"
	tokenRepos "ms-auth/internal/repository/token"
	userRepos "ms-auth/internal/repository/user"
	"time"

	"github.com/google/uuid"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *model.User) error
	GetUserByEmail(ctx context.Context, email string) (*model.User, error)
	GetUserByUsername(ctx context.Context, username string) (*model.User, error)
}

type TokenRepository interface {
	CreateToken(ctx context.Context, token *model.RefreshToken) error
	GetRefreshTokenBySessionUUIDAndUserID(ctx context.Context, sessionUUID string, userID int) (*model.RefreshToken, error)
}

type Auth struct {
	UserRepository  UserRepository
	TokenRepository TokenRepository

	secretJWT    string
	jwtManager   *jwt.Manager
	hashPassword *pass.HashPasswordArgon
	log          *slog.Logger
}

func (a *Auth) ParseAccessToken(ctx context.Context, secret, accessToken string) (*model.AccessToken, error) {
	if a.secretJWT != secret {
		return nil, ErrorInvalidSecret
	}

	claims, err := a.jwtManager.ParseAccessTokenForRefresh(accessToken)
	if err != nil {
		return nil, ErrorAccessTokenInvalid
	}

	accessTokenResponse := &model.AccessToken{
		UserID:      claims.UserID,
		Value:       accessToken,
		SessionUUID: claims.SessionUUID,
		IssuedAt:    claims.IssuedAt.Time,
		ExpiredAt:   claims.ExpiresAt.Time,
	}

	refreshToken, err := a.TokenRepository.GetRefreshTokenBySessionUUIDAndUserID(ctx, claims.SessionUUID, claims.UserID)
	if err != nil {
		if errors.Is(err, tokenRepos.ErrorTokenNotFound) {
			return nil, ErrorRefreshTokenNotFound
		}
	}

	if time.Now().After(refreshToken.ExpiredAt) {
		return nil, ErrorRefreshTokenExpired
	}

	accessTokenResponse.RefreshTokenID = refreshToken.ID

	return accessTokenResponse, err
}

func NewAuthService(userRepository UserRepository, tokenRepository TokenRepository, secretJWT string, jwtManager *jwt.Manager, hashPassword *pass.HashPasswordArgon, log *slog.Logger) *Auth {
	return &Auth{
		UserRepository:  userRepository,
		TokenRepository: tokenRepository,
		secretJWT:       secretJWT,
		jwtManager:      jwtManager,
		hashPassword:    hashPassword,
		log:             log,
	}
}

func (a *Auth) CreateUser(ctx context.Context, username, email, password string) error {
	hashPass, err := a.hashPassword.Hash(password)
	if err != nil {
		a.log.ErrorContext(ctx, "service/auth.go/CreateUser, failed to hash password", "error", err)
		return fmt.Errorf("service/auth.go/CreateUser, error hash password: %w", err)
	}

	modelUser := &model.User{
		Username:            username,
		Email:               email,
		Password:            hashPass,
		IsEmailConfirmation: false,
		CreatedAt:           time.Now(),
		Role:                model.RoleUser,
		PermissionLogin:     model.PermissionLoginExpected,
	}

	if err = a.UserRepository.CreateUser(ctx, modelUser); err != nil {

		if errors.Is(err, userRepos.ErrorEmailAlreadyExist) {
			return ErrorEmailAlreadyExist
		}

		if errors.Is(err, userRepos.ErrorUsernameAlreadyExist) {
			return ErrorUsernameAlreadyExist
		}

		a.log.ErrorContext(ctx, "service/auth.go/CreateUser, failed to create user in database", "error", err)
		return fmt.Errorf("service/auth.go/CreateUser, failed to create user in database: %w", err)
	}

	return nil

}

func (a *Auth) GetTokensByUsernameOrEmail(ctx context.Context, username, email, password string) (string, string, error) {
	var userGet *model.User
	if username != "" {
		user, err := a.UserRepository.GetUserByUsername(ctx, username)
		if err != nil {
			if errors.Is(err, userRepos.ErrorUserNotFound) {
				return "", "", ErrorUserNotFound
			}
			a.log.ErrorContext(ctx, "service/auth.go/GetTokensByUsernameOrEmail, failed to get user by username", "error", err)
			return "", "", fmt.Errorf("service/auth.go/GetTokensByUsernameOrEmail, failed to get user by username: %w", err)
		}
		userGet = user
	} else if email != "" {
		user, err := a.UserRepository.GetUserByEmail(ctx, email)
		if err != nil {
			if errors.Is(err, userRepos.ErrorUserNotFound) {
				return "", "", ErrorUserNotFound
			}
			a.log.ErrorContext(ctx, "service/auth.go/GetTokensByUsernameOrEmail, failed to get user by email", "error", err)
			return "", "", fmt.Errorf("service/auth.go/GetTokensByUsernameOrEmail, failed to get user by email: %w", err)
		}
		userGet = user
	}

	if userGet == nil {
		a.log.ErrorContext(ctx, "service/auth.go/GetTokensByUsernameOrEmail, user is nil",
			"username", username,
			"email", email,
			"password", password)
		return "", "", fmt.Errorf("service/auth.go/GetTokensByUsernameOrEmail, unknown error")
	}

	_, err := a.hashPassword.Verify(password, userGet.Password)
	if err != nil {
		if errors.Is(err, pass.ErrInvalidHash) {
			a.log.ErrorContext(ctx, "service/auth.go/GetTokensByUsernameOrEmail, verify is false",
				"username", username,
				"email", email,
				"password", password)
			return "", "", ErrorUserNotFound
		}
	}

	sessionUUID := uuid.NewString()
	iot := time.Now()

	accessToken, err := a.jwtManager.GenerateAccessToken(userGet.ID, sessionUUID, iot)
	if err != nil {
		a.log.ErrorContext(ctx, "service/auth.go/GetTokensByUsernameOrEmail, failed to generate access token", "error", err)
		return "", "", fmt.Errorf("service/auth.go/GetTokensByUsernameOrEmail, failed to generate access token: %w", err)
	}
	refreshToken, err := a.jwtManager.GenerateRefreshToken(userGet.ID, sessionUUID, iot)
	if err != nil {
		a.log.ErrorContext(ctx, "service/auth.go/GetTokensByUsernameOrEmail, failed to generate refresh token", "error", err)
		return "", "", fmt.Errorf("service/auth.go/GetTokensByUsernameOrEmail, failed to generate refresh token: %w", err)
	}

	refreshTokenModel := &model.RefreshToken{
		UserID:      userGet.ID,
		Value:       refreshToken,
		SessionUUID: sessionUUID,
		IssuedAt:    iot,
		ExpiredAt:   iot.Add(a.jwtManager.RefreshExpiredAt),
	}

	err = a.TokenRepository.CreateToken(ctx, refreshTokenModel)
	if err != nil {
		a.log.ErrorContext(ctx, "service/auth.go/GetTokensByUsernameOrEmail, failed to create refresh token in database", "error", err)
		return "", "", fmt.Errorf("service/auth.go/GetTokensByUsernameOrEmail, failed to create refresh token in database: %w", err)
	}

	return accessToken, refreshToken, nil
}

func (a *Auth) GetTokensByAccessToken(ctx context.Context, accessToken string) (string, string, error) {

	//todo: переписать нахуй пакет с jwt, я там нихуя не понимаю, че за кошмар, лр?

	claims, err := a.jwtManager.ParseAccessTokenForRefresh(accessToken)
	if err != nil {
		return "", "", ErrorAccessTokenInvalid
	}

	refreshToken, err := a.TokenRepository.GetRefreshTokenBySessionUUIDAndUserID(ctx, claims.SessionUUID, claims.UserID)
	if err != nil {
		if errors.Is(err, tokenRepos.ErrorTokenNotFound) {
			return "", "", ErrorRefreshTokenNotFound
		}
	}

	if time.Now().After(refreshToken.ExpiredAt) {
		return "", "", ErrorRefreshTokenExpired
	}

	sessionUUID := uuid.NewString()
	iot := time.Now()

	accessTokenNew, err := a.jwtManager.GenerateAccessToken(refreshToken.UserID, sessionUUID, iot)
	if err != nil {
		a.log.ErrorContext(ctx, "service/auth.go/GetTokensByAccessToken, failed to generate access token", "error", err)
		return "", "", fmt.Errorf("service/auth.go/GetTokensByAccessToken, failed to generate access token: %w", err)
	}
	refreshTokenNew, err := a.jwtManager.GenerateRefreshToken(refreshToken.UserID, sessionUUID, iot)
	if err != nil {
		a.log.ErrorContext(ctx, "service/auth.go/GetTokensByAccessToken, failed to generate refresh token", "error", err)
		return "", "", fmt.Errorf("service/auth.go/GetTokensByAccessToken, failed to generate refresh token: %w", err)
	}

	refreshTokenModel := &model.RefreshToken{
		UserID:      refreshToken.UserID,
		Value:       refreshTokenNew,
		SessionUUID: sessionUUID,
		IssuedAt:    iot,
		ExpiredAt:   iot.Add(a.jwtManager.RefreshExpiredAt),
	}

	err = a.TokenRepository.CreateToken(ctx, refreshTokenModel)
	if err != nil {
		a.log.ErrorContext(ctx, "service/auth.go/GetTokensByAccessToken, failed to create refresh token in database", "error", err)
		return "", "", fmt.Errorf("service/auth.go/GetTokensByAccessToken, failed to create refresh token in database: %w", err)
	}

	return accessTokenNew, refreshTokenNew, nil
}
