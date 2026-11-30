package gormusers

import (
	"time"

	"github.com/google/uuid"

	"github.com/criptycpizza7/habit-tracker/common/clock"
	"github.com/criptycpizza7/habit-tracker/common/db"
	gormdb "github.com/criptycpizza7/habit-tracker/common/db/gorm_db"
	"github.com/criptycpizza7/habit-tracker/common/users"
	usermodels "github.com/criptycpizza7/habit-tracker/common/users/gorm/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserAccessor struct {
	db *gormdb.DB
}

func NewUserAccessor(db *gormdb.DB) *UserAccessor {
	return &UserAccessor{db}
}

func fromGormToDto(user *usermodels.User) *users.UserDto {
	return &users.UserDto{
		ID:        users.UserId(user.ID),
		Username:  user.Username,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func (a *UserAccessor) Get(id users.UserId) (*users.UserDto, error) {
	user := &usermodels.User{}
	result := a.db.First(user, "id = ?::uuid", id)
	if result.Error == gorm.ErrRecordNotFound {
		return nil, db.ErrUserNotFound
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return fromGormToDto(user), nil
}

func (a *UserAccessor) Register(user *users.CreateUserDto) (*users.UserDto, error) {
	user_model := &usermodels.User{
		Username: user.Username,
		Password: user.Password,
	}
	result := a.db.Create(user_model).Clauses(clause.Returning{})
	if result.Error == gorm.ErrDuplicatedKey {
		return nil, db.ErrUserAlreadyExists
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return fromGormToDto(user_model), nil
}

func (a *UserAccessor) Login(user *users.LoginUserDto) (*users.LoginUserReturnDto, error) {
	user_model := &usermodels.User{}
	result := a.db.First(user_model, "username = ?", user.Username)
	if result.Error == gorm.ErrRecordNotFound {
		return nil, db.ErrUserNotFound
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return &users.LoginUserReturnDto{
		ID:        users.UserId(user_model.ID),
		Username:  user_model.Username,
		CreatedAt: user_model.CreatedAt,
		UpdatedAt: user_model.UpdatedAt,
		Password:  user_model.Password,
	}, nil
}

func (a *UserAccessor) Update(id users.UserId, user *users.UpdateUserDto) (*users.UserDto, error) {
	user_model := &usermodels.User{ID: uuid.UUID(id)}
	result := a.db.Model(user_model).
		Clauses(clause.Returning{}).
		Updates(*user)
	if result.Error == gorm.ErrRecordNotFound {
		return nil, db.ErrUserNotFound
	}
	if result.Error == gorm.ErrDuplicatedKey {
		return nil, db.ErrUserAlreadyExists
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return fromGormToDto(user_model), nil
}

func (a *UserAccessor) Delete(id users.UserId) error {
	result := a.db.Delete(&usermodels.User{}, "id = ?", id)
	if result.Error == gorm.ErrRecordNotFound {
		return db.ErrUserNotFound
	}
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (a *UserAccessor) RotateRefreshToken(id users.UserId, refresh_token string, expires_at time.Time) error {
	return a.db.Transaction(
		func(tx *gorm.DB) error {
			err := a.revokeRefreshTokenTransaction(tx, id)
			if err != nil {
				return err
			}
			err = a.writeRefreshToken(tx, id, refresh_token, expires_at)
			return err
		},
	)
}

func (a *UserAccessor) writeRefreshToken(tx *gorm.DB, id users.UserId, refresh_token string, expires_at time.Time) error {
	refreshTokenModel := &usermodels.RefreshToken{
		UserID:    uuid.UUID(id),
		Token:     refresh_token,
		ExpiresAt: expires_at,
		Revoked:   false,
	}
	result := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}}, UpdateAll: true}).Create(
		refreshTokenModel,
	)
	return result.Error
}

func (a *UserAccessor) revokeRefreshTokenTransaction(tx *gorm.DB, id users.UserId) error {
	return tx.Model(&usermodels.RefreshToken{}).Where(
		"user_id = ?",
		id,
	).Updates(map[string]interface{}{"revoked": true}).Error
}

func (a *UserAccessor) RevokeRefreshToken(id users.UserId) error {
	return a.revokeRefreshTokenTransaction(a.db.DB, id)
}

func (a *UserAccessor) VerifyRefreshToken(refresh_token_hash string) (*users.UserId, error) {
	var token usermodels.RefreshToken
	result := a.db.Select("user_id").Where(
		"now() < expires_at and token = ? and revoked = false",
		refresh_token_hash,
	).Take(&token)
	user_id := users.UserId(token.UserID)
	return &user_id, result.Error
}

func (a *UserAccessor) GetUserByTelegramId(telegram_id int64) (*users.UserDto, error) {
	user := &usermodels.User{}
	result := a.db.First(user, "tg_id = ?", telegram_id)
	if result.Error == gorm.ErrRecordNotFound {
		return nil, db.ErrUserNotFound
	}
	if result.Error != nil {
		return nil, result.Error
	}
	return fromGormToDto(user), nil
}

func (a *UserAccessor) SaveTgCode(userCode *users.UserCodeDto) error {
	code := &usermodels.TgLinkCode{
		UserID:    uuid.UUID(*userCode.UserID),
		Code:      *userCode.Code,
		ExpiresAt: clock.Now().Add(users.TG_CONFIRMATION_CODE_TTL),
	}
	result := a.db.Create(code)
	return result.Error
}

func (a *UserAccessor) ConfirmTGCode(userCode *users.TGIDCodeDto) error {
	err := a.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Exec(`
				UPDATE users AS u
				SET tg_id = ?
				FROM tg_link_codes AS t
				WHERE t.user_id = u.id
					AND t.code = ?
					AND t.expires_at > NOW()
					AND t.deleted_at IS NULL
			`, userCode.TGID, userCode.Code)

		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrConfirmationCodeNotFound
		}

		return tx.Exec(`
				UPDATE tg_link_codes
				SET deleted_at = NOW()
				WHERE code = ?
				AND deleted_at IS NULL
			`, userCode.Code).Error
	})

	return err
}
