package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

//todo: весь пакет какая-то хуйня, переписать бы когда-нибудь, а смогу ли лучше?

type Manager struct {
	secret           []byte
	AccessExpiredAt  time.Duration
	RefreshExpiredAt time.Duration
}

func NewJWTManager(secret string, expAccess, expRefresh time.Duration) *Manager {
	return &Manager{
		secret:           []byte(secret),
		AccessExpiredAt:  expAccess,
		RefreshExpiredAt: expRefresh,
	}
}

func (m *Manager) ParseAccessToken(token string) (*Claims, error) {
	return m.parseToken(token, AccessTokenType, false)
}

func (m *Manager) ParseAccessTokenForRefresh(token string) (*Claims, error) {
	return m.parseToken(token, AccessTokenType, true)
}

func (m *Manager) ParseRefreshToken(token string) (*Claims, error) {
	return m.parseToken(token, RefreshTokenType, false)
}

func (m *Manager) parseToken(tokenString, expectedType string, skipExpiration bool) (*Claims, error) {
	options := []jwt.ParserOption{
		jwt.WithValidMethods([]string{
			jwt.SigningMethodHS256.Alg(),
		}),
	}

	if skipExpiration {
		options = append(options, jwt.WithoutClaimsValidation())
	} else {
		options = append(options, jwt.WithExpirationRequired())
	}

	parsedToken, err := jwt.ParseWithClaims(
		tokenString,
		&Claims{},
		func(token *jwt.Token) (any, error) {
			return m.secret, nil
		},
		options...,
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, err
	}

	if !parsedToken.Valid {
		return nil, ErrTokenInvalid
	}

	claims, ok := parsedToken.Claims.(*Claims)
	if !ok {
		return nil, ErrClaimsToken
	}

	if claims.UserID < 1 {
		return nil, ErrTokenInvalid
	}

	if claims.SessionUUID == "" {
		return nil, ErrTokenInvalid
	}

	if claims.TokenType != expectedType {
		return nil, ErrTokenInvalid
	}

	return claims, nil
}

func (m *Manager) GenerateAccessToken(userID int, sessionUUID string, iot time.Time) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &Claims{
		UserID:      userID,
		SessionUUID: sessionUUID,
		TokenType:   "access",
		ExpiresAt:   jwt.NewNumericDate(iot.Add(m.AccessExpiredAt)),
		IssuedAt:    jwt.NewNumericDate(iot),
	})

	tokenValue, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("failed to sign access token: %w", err)
	}
	return tokenValue, nil
}

func (m *Manager) GenerateRefreshToken(userID int, sessionUUID string, iot time.Time) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, &Claims{
		UserID:      userID,
		SessionUUID: sessionUUID,
		TokenType:   "refresh",
		ExpiresAt:   jwt.NewNumericDate(iot.Add(m.RefreshExpiredAt)),
		IssuedAt:    jwt.NewNumericDate(iot),
	})

	tokenValue, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("failed to sign refresh token: %w", err)
	}
	return tokenValue, nil
}
