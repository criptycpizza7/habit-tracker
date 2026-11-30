package usershandlers

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"

	"github.com/criptycpizza7/habit-tracker/common/users"
)

type MockUserController struct {
	mock.Mock
}

func (m *MockUserController) Register(user *users.CreateUserDto) (*users.UserDto, error) {
	args := m.Called(user)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*users.UserDto), args.Error(1)
}

func (m *MockUserController) Login(user *users.LoginUserDto) (*users.TokenPairDto, error) {
	args := m.Called(user)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*users.TokenPairDto), args.Error(1)
}

func (m *MockUserController) Refresh(ctx context.Context, tokens *users.RefreshTokenPairDto) (*users.TokenPairDto, error) {
	args := m.Called(ctx, tokens)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*users.TokenPairDto), args.Error(1)
}

func (m *MockUserController) Logout(ctx context.Context, id users.UserId, accessToken *users.TokenDto) error {
	args := m.Called(ctx, id, accessToken)
	return args.Error(0)
}

func (m *MockUserController) Get(id users.UserId) (*users.UserDto, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*users.UserDto), args.Error(1)
}

func (m *MockUserController) Update(id users.UserId, user *users.UpdateUserDto) (*users.UserDto, error) {
	args := m.Called(id, user)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*users.UserDto), args.Error(1)
}

func (m *MockUserController) Delete(id users.UserId) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockUserController) LinkTg(userID *users.UserId) (*users.TGConfirmationLinkDto, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*users.TGConfirmationLinkDto), args.Error(1)
}

func (m *MockUserController) ConfirmTG(userCode *users.TGIDCodeDto) error {
	args := m.Called(userCode)
	return args.Error(0)
}

func (m *MockUserController) GetUserByTelegramId(telegramID int64) (*users.UserDto, error) {
	args := m.Called(telegramID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*users.UserDto), args.Error(1)
}

type MockTokenBlacklist struct {
	mock.Mock
}

func (m *MockTokenBlacklist) IsRevoked(ctx context.Context, token string) (bool, error) {
	args := m.Called(ctx, token)
	return args.Bool(0), args.Error(1)
}

func (m *MockTokenBlacklist) Revoke(ctx context.Context, token string, expiresAt time.Time) error {
	args := m.Called(ctx, token, expiresAt)
	return args.Error(0)
}
