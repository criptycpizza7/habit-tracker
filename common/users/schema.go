package users

import (
	"time"
)

type UserDto struct {
	ID        UserId    `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateUserDto struct {
	Username string `json:"username" validate:"min=3,max=50"`
	Password string `json:"password" validate:"min=8,max=100"`
}

type LoginUserDto CreateUserDto

type LoginUserReturnDto struct {
	ID        UserId    `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Password  string    `json:"password"`
}

type UpdateUserDto struct {
	Username *string `json:"username" validate:"omitempty,min=3,max=50"`
	Password *string `json:"password" validate:"omitempty,min=8,max=100"`
}

type TokenPairDto struct {
	JWT              string
	Refresh          string
	RefreshExpiresAt time.Time
}

type TokenDto struct {
	Token     string
	ExpiresAt time.Time
}

type RefreshTokenPairDto struct {
	Refresh string
	Access  TokenDto
}

type UserCodeDto struct {
	UserID *UserId
	Code   *string
}

type TGIDCodeDto struct {
	TGID int64
	Code *string
}

type TGConfirmationLinkDto struct {
	Link string
}
