package usershandlers

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/criptycpizza7/habit-tracker/common/clock"
	globalconfig "github.com/criptycpizza7/habit-tracker/common/config/global"
	contexthelpers "github.com/criptycpizza7/habit-tracker/common/context"
	"github.com/criptycpizza7/habit-tracker/common/db"
	"github.com/criptycpizza7/habit-tracker/common/users"
	userhelpers "github.com/criptycpizza7/habit-tracker/http/internal/users/helpers"
	"github.com/criptycpizza7/habit-tracker/http/internal/web/helpers"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func isDebug() bool {
	debug, ok := (*globalconfig.GlobalConfigMap())["extras"].(map[string]any)["debug"].(bool)
	if !ok {
		debug = false
	}
	return debug
}

func (h *UserHandlers) setRefreshCookie(w http.ResponseWriter, value string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    value,
		Path:     USERS_ROUTE + "/refresh",
		HttpOnly: true,
		Secure:   !isDebug(),
		SameSite: http.SameSiteNoneMode,
		Expires:  expires,
	})
}

func (h *UserHandlers) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    "",
		Path:     USERS_ROUTE + "/refresh",
		HttpOnly: true,
		Secure:   !isDebug(),
		SameSite: http.SameSiteNoneMode,
		MaxAge:   -1,
	})
}

func (h *UserHandlers) Register(w http.ResponseWriter, r *http.Request) {
	user_body := contexthelpers.DataFromContext[userhelpers.CreateUserInput](r.Context())

	user, err := h.ctrl.Register(user_body.User)
	if err == db.ErrUserAlreadyExists {
		helpers.WriteError(w, http.StatusConflict, "username already taken")
		return
	}
	if err != nil {
		log.Println(err)
		helpers.WriteEmptyError(w, http.StatusInternalServerError)
		return
	}

	helpers.WriteResponse(w, http.StatusCreated, user)
}

func (h *UserHandlers) Login(w http.ResponseWriter, r *http.Request) {
	user_body := contexthelpers.DataFromContext[userhelpers.LoginUserInput](r.Context())

	user := users.LoginUserDto(*user_body.User)

	token, err := h.ctrl.Login(&user)
	if err == db.ErrUserNotFound || err == bcrypt.ErrMismatchedHashAndPassword {
		helpers.WriteError(w, http.StatusUnauthorized, "username or password are invalid")
		return
	}
	if err != nil {
		log.Println(err)
		helpers.WriteEmptyError(w, http.StatusInternalServerError)
		return
	}
	token_return := userhelpers.Token{
		JWT: token.JWT,
	}
	h.setRefreshCookie(w, token.Refresh, token.RefreshExpiresAt)
	helpers.WriteResponse(w, http.StatusOK, token_return)
}

func (h UserHandlers) getRefreshToken(w http.ResponseWriter, r *http.Request) (string, bool) {
	cookie, err := r.Cookie("refresh_token")
	if err == http.ErrNoCookie {
		helpers.WriteError(w, http.StatusUnauthorized, "No refresh token provided")
		return "", false
	}
	if err != nil {
		helpers.WriteEmptyError(w, http.StatusInternalServerError)
		return "", false
	}
	return cookie.Value, true
}

func (h *UserHandlers) tryGetAccessToken(r *http.Request) *users.TokenDto {
	authorization := r.Header.Get("Authorization")
	if authorization == "" {
		return nil
	}

	parts := strings.Split(authorization, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		return nil
	}

	token_string := parts[1]
	token, err := jwt.Parse(token_string, users.KeyFunc)
	if err != nil {
		return nil
	}
	expiration_date, err := token.Claims.GetExpirationTime()
	if err != nil {
		return nil
	}

	return &users.TokenDto{
		Token:     token_string,
		ExpiresAt: expiration_date.Time,
	}
}

func (h *UserHandlers) Refresh(w http.ResponseWriter, r *http.Request) {
	refresh_token, ok := h.getRefreshToken(w, r)
	if !ok {
		return
	}

	access_token := h.tryGetAccessToken(r)

	oldTokens := &users.RefreshTokenPairDto{
		Refresh: refresh_token,
		Access:  *access_token,
	}

	tokens, err := h.ctrl.Refresh(r.Context(), oldTokens)
	if err != nil {
		if errors.Is(err, users.ErrRefreshTokenInvalid) {
			h.clearRefreshCookie(w)
			helpers.WriteError(w, http.StatusUnauthorized, "Invalid refresh token")
			return
		}
		log.Println(err)
		helpers.WriteEmptyError(w, http.StatusInternalServerError)
		return
	}

	token := userhelpers.Token{
		JWT: tokens.JWT,
	}
	h.setRefreshCookie(w, tokens.Refresh, tokens.RefreshExpiresAt)
	helpers.WriteResponse(w, http.StatusOK, token)
}

func (h *UserHandlers) parseAccessToken(token *jwt.Token) *users.TokenDto {
	var expires_at time.Time
	expires_at_raw, err := token.Claims.GetExpirationTime()
	if err != nil {
		expires_at = clock.Now().Add(users.JWT_TOKEN_TTL)
	} else {
		expires_at = expires_at_raw.Time
	}
	return &users.TokenDto{
		Token:     token.Raw,
		ExpiresAt: expires_at,
	}
}

func (h *UserHandlers) Logout(w http.ResponseWriter, r *http.Request) {
	user_id := contexthelpers.UserIdFromContext(r.Context())
	access_token := contexthelpers.AccessTokenFromContext(r.Context())

	access_token_dto := h.parseAccessToken(access_token)

	err := h.ctrl.Logout(r.Context(), *user_id, access_token_dto)
	if err != nil {
		log.Println(err)
		helpers.WriteEmptyError(w, http.StatusInternalServerError)
		return
	}

	h.clearRefreshCookie(w)
	helpers.WriteResponse(w, http.StatusOK, nil)
}

func (h *UserHandlers) LinkTg(w http.ResponseWriter, r *http.Request) {
	userID := contexthelpers.UserIdFromContext(r.Context())

	link, err := h.ctrl.LinkTg(userID)
	if err != nil {
		log.Println(err)
		helpers.WriteEmptyError(w, http.StatusInternalServerError)
		return
	}

	helpers.WriteResponse(w, http.StatusOK, link)
}
