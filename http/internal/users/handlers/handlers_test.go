package usershandlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/criptycpizza7/habit-tracker/common/cache/token_blacklist"
	"github.com/criptycpizza7/habit-tracker/common/db"
	"github.com/criptycpizza7/habit-tracker/common/users"
	"github.com/criptycpizza7/habit-tracker/http/internal/web/router"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"golang.org/x/crypto/bcrypt"
)

var jwtToken = "jwtToken"
var refreshToken = "refreshToken"
var expiresAt = time.Date(2026, time.April, 25, 15, 15, 0, 0, time.UTC)

const testJWTSecret = "test-secret-key-for-handlers"

var testUserID = users.UserId(uuid.New())

var testUsername = "John"

var testCreatedAt = time.Date(2026, time.April, 25, 15, 15, 0, 0, time.UTC)
var testUpdatedAt = time.Date(2026, time.April, 25, 15, 15, 0, 0, time.UTC)

type testCtrl struct {
	methodName  string
	args        []any
	returnData  any
	returnErr   error
	singleError bool
}

type testHeader struct {
	key   string
	value string
}

type testRequest struct {
	target  string
	method  string
	body    string //TODO: поменять на map
	headers []testHeader
}

type testResponse struct {
	statusCode int
	body       map[string]any
	headers    []testHeader
}

type testCase struct {
	name     string
	ctrl     testCtrl
	request  testRequest
	response testResponse
}

type HandlersTestSuite struct {
	suite.Suite
	ctrl   *MockUserController
	hndls  *UserHandlers
	router *router.Router
}

func makeTestToken(userID users.UserId) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS512, users.JWTClaims{
		UserId: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(users.JWT_TOKEN_TTL)),
		},
	})
	tokenString, err := token.SignedString([]byte(testJWTSecret))
	if err != nil {
		return ""
	}
	return tokenString
}

func (h *HandlersTestSuite) makeTest(tc testCase) func() {
	return func() {
		if tc.ctrl.singleError {
			h.ctrl.
				On(tc.ctrl.methodName, tc.ctrl.args...).
				Return(tc.ctrl.returnErr).
				Once()
		} else {
			h.ctrl.
				On(tc.ctrl.methodName, tc.ctrl.args...).
				Return(tc.ctrl.returnData, tc.ctrl.returnErr).
				Once()
		}

		w := httptest.NewRecorder()
		r := httptest.NewRequest(
			tc.request.method,
			tc.request.target,
			strings.NewReader(tc.request.body),
		)
		for _, header := range tc.request.headers {
			r.Header.Set(header.key, header.value)
		}

		h.router.ServeHTTP(w, r)

		resp := w.Result()
		defer resp.Body.Close()

		h.Require().Equal(resp.StatusCode, tc.response.statusCode)

		bodyBytes, err := io.ReadAll(resp.Body)
		h.Require().NoError(err)

		if tc.response.statusCode != http.StatusNoContent && len(bodyBytes) > 0 {
			var response map[string]any
			err = json.Unmarshal(bodyBytes, &response)
			h.Require().NoError(err)
			h.Assert().Equal(tc.response.body, response)
		}

		for _, header := range tc.response.headers {
			actualHeader := resp.Header.Get(header.key)
			h.Assert().Equal(header.value, actualHeader)
		}

		h.ctrl.AssertExpectations(h.T())
	}
}

func TestHandlersTestSuite(t *testing.T) {
	suite.Run(t, &HandlersTestSuite{})
}

func (h *HandlersTestSuite) SetupSuite() {
	os.Setenv("JWT_SECRET", testJWTSecret)
	users.SetJWTSecret()
	blackList := &MockTokenBlacklist{}
	blackList.On("IsRevoked", mock.Anything, mock.Anything, mock.Anything).Return(false, nil)
	blackList.On("Revoke", mock.Anything, mock.Anything).Return(nil)
	token_blacklist.New(blackList)
}

func (h *HandlersTestSuite) TearDownSuite() {
	token_blacklist.Unset()
}

func (h *HandlersTestSuite) SetupTest() {
	h.ctrl = &MockUserController{}
	r := router.NewRouter()
	h.hndls = MakeHandler(h.ctrl)
	h.hndls.RegisterHandlers(r)
	h.router = r
}

func (h *HandlersTestSuite) TestHandler_Login() {
	testTable := []testCase{
		{
			name: "Success",
			ctrl: testCtrl{
				methodName: "Login",
				args:       []any{mock.Anything},
				returnData: &users.TokenPairDto{
					JWT:              jwtToken,
					Refresh:          refreshToken,
					RefreshExpiresAt: expiresAt,
				},
				returnErr: nil,
			},
			request: testRequest{
				target: LOGIN_ROUTE,
				method: http.MethodPost,
				body: `{
					"username": "John",
					"password": "password123"
				}`,
			},
			response: testResponse{
				statusCode: http.StatusOK,
				body: map[string]any{
					"status": "success",
					"data": map[string]any{
						"jwt": jwtToken,
					},
				},
				headers: []testHeader{
					{
						key:   "Set-Cookie",
						value: fmt.Sprintf("refresh_token=%s; Path=/users/refresh; Expires=Sat, 25 Apr 2026 15:15:00 GMT; HttpOnly; Secure; SameSite=None", refreshToken),
					},
				},
			},
		},
		{
			name: "Invalid credentials - user not found",
			ctrl: testCtrl{
				methodName: "Login",
				args:       []any{mock.Anything},
				returnData: nil,
				returnErr:  db.ErrUserNotFound,
			},
			request: testRequest{
				target: LOGIN_ROUTE,
				method: http.MethodPost,
				body: `{
					"username": "John",
					"password": "password123"
				}`,
			},
			response: testResponse{
				statusCode: http.StatusUnauthorized,
				body: map[string]any{
					"status": "error",
					"data":   "username or password are invalid",
				},
			},
		},
		{
			name: "Invalid credentials - wrong password",
			ctrl: testCtrl{
				methodName: "Login",
				args:       []any{mock.Anything},
				returnData: nil,
				returnErr:  bcrypt.ErrMismatchedHashAndPassword,
			},
			request: testRequest{
				target: LOGIN_ROUTE,
				method: http.MethodPost,
				body: `{
					"username": "John",
					"password": "password123"
				}`,
			},
			response: testResponse{
				statusCode: http.StatusUnauthorized,
				body: map[string]any{
					"status": "error",
					"data":   "username or password are invalid",
				},
			},
		},
	}

	for _, testCase := range testTable {
		h.Run(testCase.name, h.makeTest(testCase))
	}
}

func (h *HandlersTestSuite) TestHandler_Register() {
	testTable := []testCase{
		{
			name: "Success",
			ctrl: testCtrl{
				methodName: "Register",
				args:       []any{mock.Anything},
				returnData: &users.UserDto{
					ID:        testUserID,
					Username:  testUsername,
					CreatedAt: testCreatedAt,
					UpdatedAt: testUpdatedAt,
				},
				returnErr: nil,
			},
			request: testRequest{
				target: USERS_ROUTE,
				method: http.MethodPost,
				body:   `{"username":"John","password":"password123"}`,
			},
			response: testResponse{
				statusCode: http.StatusCreated,
				body: map[string]any{
					"status": "success",
					"data": map[string]any{
						"id":         testUserID.String(),
						"username":   testUsername,
						"created_at": testCreatedAt.Format(time.RFC3339),
						"updated_at": testUpdatedAt.Format(time.RFC3339),
					},
				},
			},
		},
		{
			name: "Username already taken",
			ctrl: testCtrl{
				methodName: "Register",
				args:       []any{mock.Anything},
				returnData: nil,
				returnErr:  db.ErrUserAlreadyExists,
			},
			request: testRequest{
				target: USERS_ROUTE,
				method: http.MethodPost,
				body:   `{"username":"John","password":"password123"}`,
			},
			response: testResponse{
				statusCode: http.StatusConflict,
				body: map[string]any{
					"status": "error",
					"data":   "username already taken",
				},
			},
		},
	}

	for _, testCase := range testTable {
		h.Run(testCase.name, h.makeTest(testCase))
	}
}

func (h *HandlersTestSuite) TestHandler_Refresh() {
	authHeader := testHeader{key: "Authorization", value: "Bearer " + makeTestToken(testUserID)}
	cookieHeader := testHeader{key: "Cookie", value: "refresh_token=some-refresh-token"}

	testTable := []testCase{
		{
			name: "Success",
			ctrl: testCtrl{
				methodName: "Refresh",
				args:       []any{mock.Anything, mock.Anything},
				returnData: &users.TokenPairDto{
					JWT:              jwtToken,
					Refresh:          refreshToken,
					RefreshExpiresAt: expiresAt,
				},
				returnErr: nil,
			},
			request: testRequest{
				target:  REFRESH_ROUTE,
				method:  http.MethodPost,
				headers: []testHeader{authHeader, cookieHeader},
			},
			response: testResponse{
				statusCode: http.StatusOK,
				body: map[string]any{
					"status": "success",
					"data": map[string]any{
						"jwt": jwtToken,
					},
				},
				headers: []testHeader{
					{
						key:   "Set-Cookie",
						value: fmt.Sprintf("refresh_token=%s; Path=/users/refresh; Expires=Sat, 25 Apr 2026 15:15:00 GMT; HttpOnly; Secure; SameSite=None", refreshToken),
					},
				},
			},
		},
		{
			name: "Refresh token invalid",
			ctrl: testCtrl{
				methodName: "Refresh",
				args:       []any{mock.Anything, mock.Anything},
				returnData: nil,
				returnErr:  users.ErrRefreshTokenInvalid,
			},
			request: testRequest{
				target:  REFRESH_ROUTE,
				method:  http.MethodPost,
				headers: []testHeader{authHeader, cookieHeader},
			},
			response: testResponse{
				statusCode: http.StatusUnauthorized,
				body: map[string]any{
					"status": "error",
					"data":   "Invalid refresh token",
				},
			},
		},
	}

	for _, testCase := range testTable {
		h.Run(testCase.name, h.makeTest(testCase))
	}
}

func (h *HandlersTestSuite) TestHandler_Logout() {
	authHeader := testHeader{key: "Authorization", value: "Bearer " + makeTestToken(testUserID)}

	testTable := []testCase{
		{
			name: "Success",
			ctrl: testCtrl{
				methodName:  "Logout",
				args:        []any{mock.Anything, mock.Anything, mock.Anything},
				returnData:  nil,
				returnErr:   nil,
				singleError: true,
			},
			request: testRequest{
				target:  LOGOUT_ROUTE,
				method:  http.MethodPost,
				headers: []testHeader{authHeader},
			},
			response: testResponse{
				statusCode: http.StatusOK,
				body:       nil,
				headers: []testHeader{
					{
						key:   "Set-Cookie",
						value: "refresh_token=; Path=/users/refresh; Max-Age=0; HttpOnly; Secure; SameSite=None",
					},
				},
			},
		},
	}

	for _, testCase := range testTable {
		h.Run(testCase.name, h.makeTest(testCase))
	}
}

func (h *HandlersTestSuite) TestHandler_LinkTg() {
	authHeader := testHeader{key: "Authorization", value: "Bearer " + makeTestToken(testUserID)}

	testTable := []testCase{
		{
			name: "Success",
			ctrl: testCtrl{
				methodName: "LinkTg",
				args:       []any{mock.Anything},
				returnData: &users.TGConfirmationLinkDto{
					Link: "https://t.me/bot?start=ABCD1234",
				},
				returnErr: nil,
			},
			request: testRequest{
				target:  LINK_TG_ROUTE,
				method:  http.MethodPost,
				headers: []testHeader{authHeader},
			},
			response: testResponse{
				statusCode: http.StatusOK,
				body: map[string]any{
					"status": "success",
					"data": map[string]any{
						"Link": "https://t.me/bot?start=ABCD1234",
					},
				},
			},
		},
	}

	for _, testCase := range testTable {
		h.Run(testCase.name, h.makeTest(testCase))
	}
}

func (h *HandlersTestSuite) TestHandler_Get() {
	authHeader := testHeader{key: "Authorization", value: "Bearer " + makeTestToken(testUserID)}

	testTable := []testCase{
		{
			name: "Success",
			ctrl: testCtrl{
				methodName: "Get",
				args:       []any{mock.Anything},
				returnData: &users.UserDto{
					ID:        testUserID,
					Username:  testUsername,
					CreatedAt: testCreatedAt,
					UpdatedAt: testUpdatedAt,
				},
				returnErr: nil,
			},
			request: testRequest{
				target:  ME_ROUTE,
				method:  http.MethodGet,
				headers: []testHeader{authHeader},
			},
			response: testResponse{
				statusCode: http.StatusOK,
				body: map[string]any{
					"status": "success",
					"data": map[string]any{
						"id":         testUserID.String(),
						"username":   testUsername,
						"created_at": testCreatedAt.Format(time.RFC3339),
						"updated_at": testUpdatedAt.Format(time.RFC3339),
					},
				},
			},
		},
		{
			name: "User not found",
			ctrl: testCtrl{
				methodName: "Get",
				args:       []any{mock.Anything},
				returnData: nil,
				returnErr:  db.ErrUserNotFound,
			},
			request: testRequest{
				target:  ME_ROUTE,
				method:  http.MethodGet,
				headers: []testHeader{authHeader},
			},
			response: testResponse{
				statusCode: http.StatusNotFound,
				body: map[string]any{
					"status": "error",
					"data":   "user not found",
				},
			},
		},
	}

	for _, testCase := range testTable {
		h.Run(testCase.name, h.makeTest(testCase))
	}
}

func (h *HandlersTestSuite) TestHandler_Patch() {
	authHeader := testHeader{key: "Authorization", value: "Bearer " + makeTestToken(testUserID)}

	testTable := []testCase{
		{
			name: "Success",
			ctrl: testCtrl{
				methodName: "Update",
				args:       []any{mock.Anything, mock.Anything},
				returnData: &users.UserDto{
					ID:        testUserID,
					Username:  testUsername,
					CreatedAt: testCreatedAt,
					UpdatedAt: testUpdatedAt,
				},
				returnErr: nil,
			},
			request: testRequest{
				target:  USERS_ROUTE,
				method:  http.MethodPatch,
				body:    `{"user":{"username":"John"}}`,
				headers: []testHeader{authHeader},
			},
			response: testResponse{
				statusCode: http.StatusOK,
				body: map[string]any{
					"status": "success",
					"data": map[string]any{
						"id":         testUserID.String(),
						"username":   testUsername,
						"created_at": testCreatedAt.Format(time.RFC3339),
						"updated_at": testUpdatedAt.Format(time.RFC3339),
					},
				},
			},
		},
		{
			name: "User not found",
			ctrl: testCtrl{
				methodName: "Update",
				args:       []any{mock.Anything, mock.Anything},
				returnData: nil,
				returnErr:  db.ErrUserNotFound,
			},
			request: testRequest{
				target:  USERS_ROUTE,
				method:  http.MethodPatch,
				body:    `{"user":{"username":"John"}}`,
				headers: []testHeader{authHeader},
			},
			response: testResponse{
				statusCode: http.StatusNotFound,
				body: map[string]any{
					"status": "error",
					"data":   "user not found",
				},
			},
		},
		{
			name: "Username already taken",
			ctrl: testCtrl{
				methodName: "Update",
				args:       []any{mock.Anything, mock.Anything},
				returnData: nil,
				returnErr:  db.ErrUserAlreadyExists,
			},
			request: testRequest{
				target:  USERS_ROUTE,
				method:  http.MethodPatch,
				body:    `{"user":{"username":"John"}}`,
				headers: []testHeader{authHeader},
			},
			response: testResponse{
				statusCode: http.StatusConflict,
				body: map[string]any{
					"status": "error",
					"data":   "username already taken",
				},
			},
		},
	}

	for _, testCase := range testTable {
		h.Run(testCase.name, h.makeTest(testCase))
	}
}

func (h *HandlersTestSuite) TestHandler_Delete() {
	authHeader := testHeader{key: "Authorization", value: "Bearer " + makeTestToken(testUserID)}

	testTable := []testCase{
		{
			name: "Success",
			ctrl: testCtrl{
				methodName:  "Delete",
				args:        []any{mock.Anything},
				returnData:  nil,
				returnErr:   nil,
				singleError: true,
			},
			request: testRequest{
				target:  USERS_ROUTE,
				method:  http.MethodDelete,
				headers: []testHeader{authHeader},
			},
			response: testResponse{
				statusCode: http.StatusNoContent,
				body:       nil,
			},
		},
		{
			name: "User not found",
			ctrl: testCtrl{
				methodName:  "Delete",
				args:        []any{mock.Anything},
				returnData:  nil,
				returnErr:   db.ErrUserNotFound,
				singleError: true,
			},
			request: testRequest{
				target:  USERS_ROUTE,
				method:  http.MethodDelete,
				headers: []testHeader{authHeader},
			},
			response: testResponse{
				statusCode: http.StatusNotFound,
				body: map[string]any{
					"status": "error",
					"data":   "user not found",
				},
			},
		},
	}

	for _, testCase := range testTable {
		h.Run(testCase.name, h.makeTest(testCase))
	}
}
