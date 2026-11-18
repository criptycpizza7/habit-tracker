package users

import "time"

type IUserStore interface {
	Get(id UserId) (*UserDto, error)
	Register(user *CreateUserDto) (*UserDto, error)
	Login(user *LoginUserDto) (*LoginUserReturnDto, error)
	Update(id UserId, user *UpdateUserDto) (*UserDto, error)
	Delete(id UserId) error

	RotateRefreshToken(id UserId, refresh_token string, expires_at time.Time) error
	VerifyRefreshToken(refresh_token_hash string) (*UserId, error)
	RevokeRefreshToken(id UserId) error

	GetUserByTelegramId(telegram_id int64) (*UserDto, error)
	SaveTgCode(userCode *UserIDsCodeDto) error
	ConfirmTGCode(userCode *UserCodeDto) error
}
