package usershandlers

import (
	userhelpers "github.com/criptycpizza7/habit-tracker/http/internal/users/helpers"
	"github.com/criptycpizza7/habit-tracker/http/internal/web/middlewares"
	"github.com/criptycpizza7/habit-tracker/http/internal/web/router"
	"github.com/ggicci/httpin"
	"github.com/go-chi/chi/v5"
)

const (
	USER_ROUTE    = "/users/{id}"
	ME_ROUTE      = "/users/me"
	USERS_ROUTE   = "/users"
	LOGIN_ROUTE   = USERS_ROUTE + "/login"
	REFRESH_ROUTE = USERS_ROUTE + "/refresh"
)

func (h *UserHandlers) RegisterHandlers(router *router.Router) {
	router.With(
		httpin.NewInput(userhelpers.CreateUserInput{}),
		middlewares.ReadBodyMiddleware[userhelpers.CreateUserInput](),
	).Post(USERS_ROUTE, h.Register)

	router.With(
		httpin.NewInput(userhelpers.LoginUserInput{}),
		middlewares.ReadBodyMiddleware[userhelpers.LoginUserInput](),
	).Post(LOGIN_ROUTE, h.Login)

	router.Group(
		func(router chi.Router) {
			router.Use(middlewares.AuthMiddleware)

			router.With(
				httpin.NewInput(userhelpers.GetUser{}),
			).Get(ME_ROUTE, h.Get)

			router.With(
				httpin.NewInput(userhelpers.UpdateUserInput{}),
				middlewares.ReadBodyMiddleware[userhelpers.UpdateUserInput](),
			).Patch(USERS_ROUTE, h.Patch)

			router.With(
				httpin.NewInput(userhelpers.GetUser{}),
			).Delete(USERS_ROUTE, h.Delete)

			router.Post(USERS_ROUTE+"/logout", h.Logout)

			router.With(
				httpin.NewInput(userhelpers.LinkTgInput{}),
				middlewares.ReadBodyMiddleware[userhelpers.LinkTgInput](),
			).Post(USERS_ROUTE+"/link-tg", h.LinkTg)

			router.With(
				httpin.NewInput(userhelpers.TgConfirmationCodeInput{}),
				middlewares.ReadBodyMiddleware[userhelpers.TgConfirmationCodeInput](),
			).Post(USERS_ROUTE+"/confirm-tg", h.ConfirmTgLink)
		},
	)
	router.Post(REFRESH_ROUTE, h.Refresh)
}
