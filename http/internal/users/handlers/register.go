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
	LOGOUT_ROUTE  = USERS_ROUTE + "/logout"
	LINK_TG_ROUTE = USERS_ROUTE + "/link-tg"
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

			router.Post(LOGOUT_ROUTE, h.Logout)

			router.Post(LINK_TG_ROUTE, h.LinkTg)
		},
	)
	router.Post(REFRESH_ROUTE, h.Refresh)
}
