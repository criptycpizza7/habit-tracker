package users

import "time"

const (
	HASH_COST = 10

	JWT_TOKEN_TTL = time.Minute * 15

	REFRESH_TOKEN_TTL = time.Hour * 30 * 24
)

var JWT_SECRET = []byte("secret") // TODO: грузить из .env
