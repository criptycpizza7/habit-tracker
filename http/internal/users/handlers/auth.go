package usershandlers

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	contexthelpers "github.com/criptycpizza7/habit-tracker/common/context"
	"github.com/criptycpizza7/habit-tracker/common/db"
	"github.com/criptycpizza7/habit-tracker/common/tg_binder"
	"github.com/criptycpizza7/habit-tracker/common/users"
	gormusers "github.com/criptycpizza7/habit-tracker/common/users/gorm"
	userhelpers "github.com/criptycpizza7/habit-tracker/http/internal/users/helpers"
	"github.com/criptycpizza7/habit-tracker/http/internal/web/helpers"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func (h *UserHandlers) setRefreshCookie(w http.ResponseWriter, value string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    value,
		Path:     USERS_ROUTE + "/refresh",
		HttpOnly: true,
		Secure:   true,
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
		Secure:   true,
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

func (h *UserHandlers) tryGetAccessToken(r *http.Request) *users.AccessTokenDto {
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

	return &users.AccessTokenDto{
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

	tokens, err := h.ctrl.Refresh(r.Context(), refresh_token, access_token)
	if err != nil {
		h.clearRefreshCookie(w)
		if errors.Is(err, users.ErrRefreshTokenInvalid) {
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

func (h *UserHandlers) parseAccessToken(token *jwt.Token) *users.AccessTokenDto {
	var expires_at time.Time
	expires_at_raw, err := token.Claims.GetExpirationTime()
	if err != nil {
		expires_at = time.Now().Add(users.JWT_TOKEN_TTL)
	} else {
		expires_at = expires_at_raw.Time
	}
	return &users.AccessTokenDto{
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
	data := contexthelpers.DataFromContext[userhelpers.LinkTgInput](r.Context())

	userIDs := &users.UserIDsDto{
		UserID: userID,
		TGID:   data.TGID.TGID,
	}

	err := h.ctrl.LinkTg(userIDs)
	if err == tg_binder.ErrChatNotFound {
		helpers.WriteError(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		log.Println(err)
		helpers.WriteEmptyError(w, http.StatusInternalServerError)
		return
	}

	helpers.WriteResponse(w, http.StatusOK, nil)
}

func (h *UserHandlers) ConfirmTgLink(w http.ResponseWriter, r *http.Request) {
	userID := contexthelpers.UserIdFromContext(r.Context())
	data := contexthelpers.DataFromContext[userhelpers.TgConfirmationCodeInput](r.Context())

	userCode := &users.UserCodeDto{
		UserID: userID,
		Code:   &data.Code.Code,
	}

	err := h.ctrl.ConfirmTG(userCode)
	if err == gormusers.ErrConfirmationCodeNotFound {
		helpers.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		helpers.WriteEmptyError(w, http.StatusInternalServerError)
		return
	}

	helpers.WriteResponse(w, http.StatusOK, nil)
}
