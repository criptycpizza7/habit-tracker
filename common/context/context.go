package contexthelpers

import (
	"context"

	"github.com/criptycpizza7/habit-tracker/common/users"
	"github.com/golang-jwt/jwt/v5"
)

type userIdKey string
type dataKey string
type accessTokenKey string
type userKey string
type tgIDKey string

func WithUserId(ctx context.Context, userId users.UserId) context.Context {
	return context.WithValue(ctx, userIdKey("user_id"), userId)
}

func UserIdFromContext(ctx context.Context) *users.UserId {
	userId, ok := ctx.Value(userIdKey("user_id")).(users.UserId)
	if !ok {
		return nil
	}
	return &userId
}

func WithData[T any](ctx context.Context, data T) context.Context {
	return context.WithValue(ctx, dataKey("data"), data)
}

func DataFromContext[T any](ctx context.Context) *T {
	data, ok := ctx.Value(dataKey("data")).(T)
	if !ok {
		return nil
	}
	return &data
}

func WithAccessToken(ctx context.Context, token jwt.Token) context.Context {
	return context.WithValue(ctx, accessTokenKey("access_token"), token)
}

func AccessTokenFromContext(ctx context.Context) *jwt.Token {
	token, ok := ctx.Value(accessTokenKey("access_token")).(jwt.Token)
	if !ok {
		return nil
	}
	return &token
}

func WithUser(ctx context.Context, user users.UserDto) context.Context {
	return context.WithValue(ctx, userKey("user"), user)
}

func UserFromContext(ctx context.Context) *users.UserDto {
	user, ok := ctx.Value(userKey("user")).(users.UserDto)
	if !ok {
		return nil
	}
	return &user
}

func WithTgID(ctx context.Context, tgID int64) context.Context {
	return context.WithValue(ctx, tgIDKey("tg_id"), tgID)
}

func TgIDFromContext(ctx context.Context) *int64 {
	tgID, ok := ctx.Value(tgIDKey("tg_id")).(int64)
	if !ok {
		return nil
	}
	return &tgID
}
