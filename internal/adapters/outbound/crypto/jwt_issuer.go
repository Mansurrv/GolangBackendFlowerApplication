package crypto

import (
	"context"
	"time"

	"FlowerApplication/internal/usecase/errs"
	"github.com/golang-jwt/jwt/v5"
)

type jwtClaims struct {
	ID   string `json:"id"`
	Role string `json:"role"`
	jwt.RegisteredClaims
}

type JWTIssuer struct {
	secret []byte
}

func NewJWTIssuer(secret []byte) *JWTIssuer {
	return &JWTIssuer{secret: secret}
}

func (i *JWTIssuer) Issue(ctx context.Context, userID string, role string, ttl time.Duration) (string, error) {
	_ = ctx
	claims := jwtClaims{
		ID:   userID,
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	s, err := token.SignedString(i.secret)
	if err != nil {
		return "", errs.ErrTokenIssueFailed
	}
	return s, nil
}
