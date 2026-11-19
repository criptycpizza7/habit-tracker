package web

import (
	"log"
	"net/http"

	"github.com/criptycpizza7/habit-tracker/common/cache/token_blacklist"
	"github.com/criptycpizza7/habit-tracker/common/config"
	"github.com/criptycpizza7/habit-tracker/http/internal"
	"github.com/criptycpizza7/habit-tracker/http/internal/web/router"
)

type Server struct {
	HttpConfig     *internal.HTTPConfig
	DbConfig       *config.DBConfig
	TokenBlackList token_blacklist.TokenBlacklist
	Handlers       *handlers
	Middlewares    []func(http.Handler) http.Handler
}

func (s *Server) RunServer() error {
	r := router.NewRouter()
	r.Use(
		s.Middlewares...,
	)
	s.Handlers.RegisterHandlers(r)
	log.Println("Starting server")
	return http.ListenAndServe(s.HttpConfig.Addr(), r)
}
