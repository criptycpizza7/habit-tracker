package usershandlers

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/criptycpizza7/habit-tracker/common/db"
	"github.com/criptycpizza7/habit-tracker/common/users"
	userhelpers "github.com/criptycpizza7/habit-tracker/http/internal/users/helpers"
	"github.com/criptycpizza7/habit-tracker/http/internal/web/helpers"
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
	user_body := r.Context().Value("data").(*userhelpers.CreateUserInput)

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
	user_body := r.Context().Value("data").(*userhelpers.LoginUserInput)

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

func (h *UserHandlers) Refresh(w http.ResponseWriter, r *http.Request) { // TODO: перезаписывать токен в одной и той же записи
	cookie, err := r.Cookie("refresh_token")
	if err == http.ErrNoCookie {
		helpers.WriteError(w, http.StatusUnauthorized, "No refresh token provided")
		return
	}
	if err != nil {
		helpers.WriteEmptyError(w, http.StatusInternalServerError)
		return
	}

	refresh_token := cookie.Value

	tokens, err := h.ctrl.Refresh(refresh_token)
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
