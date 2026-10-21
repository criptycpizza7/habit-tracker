package users

import "errors"

var ErrRefreshTokenInvalid = errors.New("provided refresh token is invalid")
