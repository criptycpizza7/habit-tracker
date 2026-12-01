package token_blacklist

import (
	"context"
	"time"
)

type TokenBlacklist interface {
	IsRevoked(ctx context.Context, token string) (bool, error)
	Revoke(ctx context.Context, token string, expiresAt time.Time) error
}

var token_blacklist TokenBlacklist = nil

func New(token_blacklist_impl TokenBlacklist) {
	if token_blacklist != nil {
		panic("TokenBlacklist already initialized")
	}

	token_blacklist = token_blacklist_impl
}

func Get() TokenBlacklist {
	if token_blacklist == nil {
		panic("TokenBlacklist is not initialized")
	}
	return token_blacklist
}

func Unset() {
	token_blacklist = nil
}
