package jwt

import (
	"errors"
	"time"

	jwtv5 "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	issuer        = "auth-service"
	signingMethod = "HS256"
)

var ErrInvalidToken = errors.New("invalid token")

// GenerateAccessToken signs a short-lived access token. TTL comes from the
// caller so it stays configurable through JWT_ACCESS_EXPIRE instead of being
// pinned in code.
func GenerateAccessToken(
	userID string,
	email string,
	secret string,
	ttl time.Duration,
) (string, error) {
	now := time.Now()

	claims := Claims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwtv5.RegisteredClaims{
			ID:        uuid.NewString(),
			Subject:   userID,
			Issuer:    issuer,
			IssuedAt:  jwtv5.NewNumericDate(now),
			NotBefore: jwtv5.NewNumericDate(now),
			ExpiresAt: jwtv5.NewNumericDate(now.Add(ttl)),
		},
	}

	token := jwtv5.NewWithClaims(jwtv5.SigningMethodHS256, claims)

	return token.SignedString([]byte(secret))
}

// ValidateAccessToken parses and verifies a token. The accepted algorithm is
// pinned to HS256: without that, a token signed with "none" or with an
// asymmetric algorithm would be accepted, which is the classic JWT
// algorithm-confusion bypass.
func ValidateAccessToken(
	tokenString string,
	secret string,
) (*Claims, error) {
	token, err := jwtv5.ParseWithClaims(
		tokenString,
		&Claims{},
		func(*jwtv5.Token) (any, error) {
			return []byte(secret), nil
		},
		jwtv5.WithValidMethods([]string{signingMethod}),
		jwtv5.WithIssuer(issuer),
		jwtv5.WithExpirationRequired(),
	)
	if err != nil {
		return nil, errors.Join(ErrInvalidToken, err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	if claims.UserID == "" {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
