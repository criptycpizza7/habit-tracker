package userhelpers

import "github.com/criptycpizza7/habit-tracker/common/users"

type GetUser struct {
	Authorization string `in:"header=Authorization"`
}

type CreateUserInput struct {
	User *users.CreateUserDto `in:"body=json" validate:"required"`
}

type LoginUserInput CreateUserInput

type UpdateUserInput struct {
	User *users.UpdateUserDto `in:"body=json" validate:"required"`
}

type Token struct {
	JWT string `json:"jwt"`
}

type tgID struct {
	TGID int64 `json:"tg_id"`
}

type LinkTgInput struct {
	TGID *tgID `in:"body=json" validate:"required"`
}

type tgConfirmationCode struct {
	Code string `json:"code"`
}

type TgConfirmationCodeInput struct {
	Code tgConfirmationCode `in:"body=json" validate:"required"`
}
