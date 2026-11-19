package users

import "github.com/golang-jwt/jwt/v5"

type JWTClaims struct {
	UserId UserId `json:"user_id"`
	jwt.RegisteredClaims
}

func KeyFunc(*jwt.Token) (any, error) {
	return jwtSecret, nil
}
