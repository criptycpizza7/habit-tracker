package users

import (
	"os"
	"time"
)

const (
	HASH_COST = 10

	JWT_TOKEN_TTL = time.Minute * 15

	REFRESH_TOKEN_TTL = time.Hour * 30 * 24

	TG_CONFIRMATION_CODE_TTL = time.Minute * 10

	TG_BOT_LINK_TEMPLATE = "https://t.me/%s?start=%s"
)

var jwtSecret = []byte("")

func SetJWTSecret() {
	jwt_secret_raw := os.Getenv("JWT_SECRET")
	jwtSecret = []byte(jwt_secret_raw)
}
