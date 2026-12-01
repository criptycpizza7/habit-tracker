package users

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jonboulle/clockwork"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/criptycpizza7/habit-tracker/common/cache/token_blacklist"
	"github.com/criptycpizza7/habit-tracker/common/clock"
	"github.com/criptycpizza7/habit-tracker/common/db"
)

var testUserID = UserId(uuid.Must(uuid.Parse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")))
var testUsername = "John"
var testPassword = "password123"
var currentTime = time.Date(2026, time.April, 15, 15, 15, 0, 0, time.UTC)

var testJWTSecret = "test-secret-key-for-testing"

type ControllerTestSuite struct {
	suite.Suite
	store          *MockUserStore
	ctrl           *UserController
	tokenBlacklist *MockTokenBlacklist
}

func TestControllerTestSuite(t *testing.T) {
	suite.Run(t, &ControllerTestSuite{})
}

func (c *ControllerTestSuite) SetupSuite() {
	SetJWTSecret(testJWTSecret)

	clock.SetupClock(clockwork.NewFakeClockAt(currentTime))
}

func (c *ControllerTestSuite) SetupTest() {
	store := &MockUserStore{}
	ctrl := NewController(store)
	testBlacklist := &MockTokenBlacklist{}
	token_blacklist.New(testBlacklist)
	c.store = store
	c.ctrl = ctrl
	c.tokenBlacklist = testBlacklist
}

func (c *ControllerTestSuite) TearDownTest() {
	token_blacklist.Unset()
}

func hashPassword(t *testing.T, password string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), HASH_COST)
	require.NoError(t, err)
	return string(hash)
}

func (c *ControllerTestSuite) TestController_Login() {
	hashedPassword := hashPassword(c.T(), testPassword)
	hashedWrongPassword := hashPassword(c.T(), "password")
	testTable := []struct {
		name          string
		input         *LoginUserDto
		loginReturn   *LoginUserReturnDto
		loginErr      error
		rotateErr     error
		controllerErr error
	}{
		{
			name:  "Success",
			input: &LoginUserDto{Username: testUsername, Password: testPassword},
			loginReturn: &LoginUserReturnDto{
				ID:        testUserID,
				Username:  testUsername,
				Password:  hashedPassword,
				CreatedAt: currentTime,
				UpdatedAt: currentTime,
			},
			loginErr:      nil,
			controllerErr: nil,
		},
		{
			name:          "Wrong password",
			input:         &LoginUserDto{Username: testUsername, Password: testPassword},
			loginReturn:   &LoginUserReturnDto{ID: testUserID, Password: hashedWrongPassword},
			loginErr:      bcrypt.ErrMismatchedHashAndPassword,
			controllerErr: bcrypt.ErrMismatchedHashAndPassword,
		},
		{
			name:          "User not found",
			input:         &LoginUserDto{Username: testUsername, Password: testPassword},
			loginReturn:   nil,
			loginErr:      db.ErrUserNotFound,
			controllerErr: db.ErrUserNotFound,
		},
	}

	for _, testCase := range testTable {
		c.Run(testCase.name, func() {
			c.store.On("Login", testCase.input).Return(testCase.loginReturn, testCase.loginErr).Once()
			c.store.On("RotateRefreshToken", mock.Anything, mock.Anything, mock.Anything).Return(nil).Once()

			actual, err := c.ctrl.Login(testCase.input)

			if testCase.controllerErr != nil {
				c.Require().ErrorIs(err, testCase.controllerErr)
				c.Assert().Nil(actual)
			} else {
				c.Require().NoError(err)
				c.Assert().NotEmpty(actual.JWT)
				c.Assert().NotEmpty(actual.Refresh)
				c.Assert().NotZero(actual.RefreshExpiresAt)
			}
		})
	}

}

func (c *ControllerTestSuite) TestController_Refresh() {
	testTable := []struct {
		name          string
		input         *RefreshTokenPairDto
		verifyReturn  *UserId
		verifyErr     error
		rotateErr     error
		revokeErr     error
		controllerErr error
	}{
		{
			name: "Success",
			input: &RefreshTokenPairDto{
				Refresh: "old-refresh-token",
				Access: TokenDto{
					Token:     "access-token",
					ExpiresAt: clock.Now().Add(JWT_TOKEN_TTL),
				},
			},
			verifyReturn:  &testUserID,
			verifyErr:     nil,
			rotateErr:     nil,
			revokeErr:     nil,
			controllerErr: nil,
		},
		{
			name: "Token not found",
			input: &RefreshTokenPairDto{
				Refresh: "old-refresh-token",
				Access: TokenDto{
					Token:     "access-token",
					ExpiresAt: clock.Now().Add(JWT_TOKEN_TTL),
				},
			},
			verifyReturn:  nil,
			verifyErr:     gorm.ErrRecordNotFound,
			rotateErr:     nil,
			revokeErr:     nil,
			controllerErr: ErrRefreshTokenInvalid,
		},
	}

	for _, testCase := range testTable {
		c.store.On("VerifyRefreshToken", mock.Anything).Return(testCase.verifyReturn, testCase.verifyErr).Once()
		c.store.On("RotateRefreshToken", mock.Anything, mock.Anything, mock.Anything).Return(testCase.rotateErr).Once()
		c.tokenBlacklist.On("Revoke", mock.Anything, mock.Anything, mock.Anything).Return(testCase.revokeErr).Once()

		actual, err := c.ctrl.Refresh(context.Background(), testCase.input)

		if testCase.controllerErr != nil {
			c.Require().ErrorIs(err, testCase.controllerErr)
			c.Assert().Nil(actual)
		} else {
			c.Require().NoError(err)
			c.Assert().NotNil(actual.JWT)
			c.Assert().NotNil(actual.Refresh)
			c.Assert().NotNil(actual.RefreshExpiresAt)
		}
	}
}
