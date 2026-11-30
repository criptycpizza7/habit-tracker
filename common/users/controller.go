package users

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/criptycpizza7/habit-tracker/common/cache/token_blacklist"
	"github.com/criptycpizza7/habit-tracker/common/clock"
	globalconfig "github.com/criptycpizza7/habit-tracker/common/config/global"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserController struct {
	userStore IUserStore
}

type IUserController interface {
	Register(*CreateUserDto) (*UserDto, error)
	Login(*LoginUserDto) (*TokenPairDto, error)
	Refresh(context.Context, *RefreshTokenPairDto) (*TokenPairDto, error)
	Logout(context.Context, UserId, *TokenDto) error
	Get(UserId) (*UserDto, error)
	Update(UserId, *UpdateUserDto) (*UserDto, error)
	Delete(UserId) error
	LinkTg(*UserId) (*TGConfirmationLinkDto, error)
	ConfirmTG(*TGIDCodeDto) error
	GetUserByTelegramId(int64) (*UserDto, error)
}

func NewController(userStore IUserStore) *UserController {
	return &UserController{userStore}
}

func (u *UserController) Get(id UserId) (*UserDto, error) {
	return u.userStore.Get(id)
}

func (u *UserController) makeHash(hashable_string string) (string, error) {
	new_password, err := bcrypt.GenerateFromPassword([]byte(hashable_string), HASH_COST)
	if err != nil {
		return "", err
	}
	return string(new_password), nil
}

func (u *UserController) generateRefreshToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func (u *UserController) makeHashRefreshToken(refresh_token string) string {
	sum := sha256.Sum256([]byte(refresh_token))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (u *UserController) generateTokenPair(id UserId, refreshExpiresAt time.Time) (jwt_token string, refresh_token string, err error) {
	claims := JWTClaims{
		id,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(clock.Now().Add(JWT_TOKEN_TTL)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS512, claims)

	token_string, err := token.SignedString(jwtSecret)

	if err != nil {
		return "", "", err
	}

	refresh_token_string := u.generateRefreshToken()
	refresh_token_hash := u.makeHashRefreshToken(refresh_token_string)
	err = u.userStore.RotateRefreshToken(id, refresh_token_hash, refreshExpiresAt)
	return token_string, refresh_token_string, err
}

func (u *UserController) Register(user *CreateUserDto) (*UserDto, error) {
	var err error
	user.Password, err = u.makeHash(user.Password)
	if err != nil {
		return nil, err
	}
	return u.userStore.Register(user)
}

func (u *UserController) Login(user *LoginUserDto) (*TokenPairDto, error) {
	login_user, err := u.userStore.Login(user)
	if err != nil {
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(login_user.Password), []byte(user.Password))
	if err != nil {
		return nil, err
	}

	expires_at := clock.Now().Add(REFRESH_TOKEN_TTL)

	token_string, refresh_token_string, err := u.generateTokenPair(login_user.ID, expires_at)

	if err != nil {
		return nil, err
	}

	return &TokenPairDto{
		JWT:              token_string,
		Refresh:          refresh_token_string,
		RefreshExpiresAt: expires_at,
	}, nil
}

func (u *UserController) Refresh(ctx context.Context, tokens *RefreshTokenPairDto) (*TokenPairDto, error) {
	old_refresh_token_hash := u.makeHashRefreshToken(tokens.Refresh)
	id, err := u.userStore.VerifyRefreshToken(old_refresh_token_hash)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrRefreshTokenInvalid
	}
	if err != nil {
		return nil, err
	}

	expires_at := clock.Now().Add(REFRESH_TOKEN_TTL)

	err = token_blacklist.Get().Revoke(ctx, tokens.Access.Token, tokens.Access.ExpiresAt)
	if err != nil {
		return nil, err
	}

	jwt_token, refresh_token, err := u.generateTokenPair(*id, expires_at)

	if err != nil {
		return nil, err
	}

	return &TokenPairDto{
		JWT:              jwt_token,
		Refresh:          refresh_token,
		RefreshExpiresAt: expires_at,
	}, nil
}

func (u *UserController) Logout(ctx context.Context, id UserId, access_token *TokenDto) error {
	err := u.userStore.RevokeRefreshToken(id)
	if err != nil {
		return err
	}

	err = token_blacklist.Get().Revoke(ctx, access_token.Token, access_token.ExpiresAt)
	if err != nil {
		return err
	}

	return nil
}

func (u *UserController) Update(id UserId, user *UpdateUserDto) (*UserDto, error) {
	return u.userStore.Update(id, user)
}

func (u *UserController) Delete(id UserId) error {
	return u.userStore.Delete(id)
}

func (u *UserController) GetUserByTelegramId(telegram_id int64) (*UserDto, error) {
	return u.userStore.GetUserByTelegramId(telegram_id)
}

func generateTgCode() (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	length := big.NewInt(int64(len(charset)))

	result := make([]byte, 8)
	for i := range result {
		n, err := rand.Int(rand.Reader, length)
		if err != nil {
			return "", err
		}
		result[i] = charset[n.Int64()]
	}
	return string(result), nil

}

func makeTgConfirmationLink(code string) string {
	config := globalconfig.GlobalConfigMap()
	bot_name, ok := (*config)["telegram"].(map[string]any)["bot_name"].(string)
	if !ok {
		return ""
	}
	return fmt.Sprintf(TG_BOT_LINK_TEMPLATE, bot_name, code)
}

func (u *UserController) LinkTg(userID *UserId) (*TGConfirmationLinkDto, error) {
	code, err := generateTgCode()
	if err != nil {
		return nil, err
	}
	userCode := &UserCodeDto{
		UserID: userID,
		Code:   &code,
	}
	err = u.userStore.SaveTgCode(userCode)
	if err != nil {
		return nil, err
	}

	link := makeTgConfirmationLink(code)

	return &TGConfirmationLinkDto{
		Link: link,
	}, nil
}

func (u *UserController) ConfirmTG(userCode *TGIDCodeDto) error {
	return u.userStore.ConfirmTGCode(userCode)
}
