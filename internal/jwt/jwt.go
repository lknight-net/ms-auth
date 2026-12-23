package jwt

import (
	"context"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID      int
	SessionUUID string
	TokenType   string
	jwt.RegisteredClaims
}

const (
	AccessTokenType  = "access"
	RefreshTokenType = "refresh"
)

func GetClaims(ctx context.Context) (*Claims, bool) {
	claims, ok := ctx.Value("jwt_claims").(*Claims)
	return claims, ok
}
