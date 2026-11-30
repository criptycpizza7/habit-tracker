package users

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"
)

type MockUserStore struct {
	mock.Mock
}

func (m *MockUserStore) Get(id UserId) (*UserDto, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*UserDto), args.Error(1)
}

func (m *MockUserStore) Register(user *CreateUserDto) (*UserDto, error) {
	args := m.Called(user)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*UserDto), args.Error(1)
}

func (m *MockUserStore) Login(user *LoginUserDto) (*LoginUserReturnDto, error) {
	args := m.Called(user)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*LoginUserReturnDto), args.Error(1)
}

func (m *MockUserStore) Update(id UserId, user *UpdateUserDto) (*UserDto, error) {
	args := m.Called(id, user)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*UserDto), args.Error(1)
}

func (m *MockUserStore) Delete(id UserId) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockUserStore) RotateRefreshToken(id UserId, refreshToken string, expiresAt time.Time) error {
	args := m.Called(id, refreshToken, expiresAt)
	return args.Error(0)
}

func (m *MockUserStore) VerifyRefreshToken(refreshTokenHash string) (*UserId, error) {
	args := m.Called(refreshTokenHash)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*UserId), args.Error(1)
}

func (m *MockUserStore) RevokeRefreshToken(id UserId) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockUserStore) GetUserByTelegramId(telegramID int64) (*UserDto, error) {
	args := m.Called(telegramID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*UserDto), args.Error(1)
}

func (m *MockUserStore) SaveTgCode(userCode *UserCodeDto) error {
	args := m.Called(userCode)
	return args.Error(0)
}

func (m *MockUserStore) ConfirmTGCode(userCode *TGIDCodeDto) error {
	args := m.Called(userCode)
	return args.Error(0)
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
