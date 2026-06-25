package jwt

import (
	"time"

	jwtv5 "github.com/golang-jwt/jwt/v5"
)

func GenerateAccessToken(
	userID string,
	email string,
	secret string,
) (string, error) {

	claims := Claims{
		UserID: userID,
		Email:  email,
		RegisteredClaims: jwtv5.RegisteredClaims{
			ExpiresAt: jwtv5.NewNumericDate(
				time.Now().Add(15 * time.Minute),
			),
			IssuedAt: jwtv5.NewNumericDate(time.Now()),
		},
	}

	token := jwtv5.NewWithClaims(
		jwtv5.SigningMethodHS256,
		claims,
	)

	return token.SignedString([]byte(secret))
}

func ValidateAccessToken(
	tokenString string,
	secret string,
) (*Claims, error) {

	token, err := jwtv5.ParseWithClaims(
		tokenString,
		&Claims{},
		func(token *jwtv5.Token) (interface{}, error) {
			return []byte(secret), nil
		},
	)

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)

	if !ok || !token.Valid {
		return nil, jwtv5.ErrTokenInvalidClaims
	}

	return claims, nil
}
