package web

import (
	"net/http"

	"github.com/criptycpizza7/habit-tracker/common"
	"github.com/criptycpizza7/habit-tracker/common/cache/redis"
	redisaccessor "github.com/criptycpizza7/habit-tracker/common/cache/redis/accessor"
	"github.com/criptycpizza7/habit-tracker/common/cache/token_blacklist"
	"github.com/criptycpizza7/habit-tracker/common/clock"
	"github.com/criptycpizza7/habit-tracker/common/config"
	globalconfig "github.com/criptycpizza7/habit-tracker/common/config/global"
	gormdb "github.com/criptycpizza7/habit-tracker/common/db/gorm_db"
	gormaccessors "github.com/criptycpizza7/habit-tracker/common/db/gorm_db/gorm_accessors"
	"github.com/criptycpizza7/habit-tracker/common/users"
	"github.com/criptycpizza7/habit-tracker/http/internal"
	webmiddlewares "github.com/criptycpizza7/habit-tracker/http/internal/web/middlewares"
	httpin_integration "github.com/ggicci/httpin/integration"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jonboulle/clockwork"
	"gorm.io/gorm"
)

func buildTime() {
	clock.SetupClock(clockwork.NewRealClock())
}

func (s *Server) buildHttpConfig() {
	http_config := &internal.HTTPConfig{}
	config.MustLoadConfig(http_config)
	s.HttpConfig = http_config
}

func (s *Server) buildDbConfig() {
	db_config := &config.DBConfig{}
	config.MustLoadConfig(db_config)
	s.DbConfig = db_config
}

func (s *Server) buildTokenBlacklist() {
	token_blacklist_config := &config.RedisConfig{}
	config.MustLoadConfig(token_blacklist_config)
	redis := redis.New(token_blacklist_config)
	token_blacklist_redis := redisaccessor.New(redis)
	token_blacklist.New(token_blacklist_redis)
	s.TokenBlackList = token_blacklist_redis
}

func (s *Server) buildHandlers() {
	gorm_cfg := &gorm.Config{
		TranslateError: true,
	}
	db := gormdb.New(*s.DbConfig, gorm_cfg)
	accessors := gormaccessors.New(db)
	controllers := common.MakeControllers(accessors)
	s.Handlers = MakeHandlers(controllers)
}

func buildHttpin() {
	httpin_integration.UseGochiURLParam("path", chi.URLParam)

}

func (s *Server) buildMiddlewares() {
	middlewares := make([]func(http.Handler) http.Handler, 0)
	middlewares = append(middlewares, middleware.Recoverer)
	middlewares = append(middlewares, middleware.Logger)
	middlewares = append(middlewares, webmiddlewares.CORSMiddleware())
	s.Middlewares = middlewares
}

func (s *Server) BuildServer() {
	buildTime()
	s.buildHttpConfig()
	config := globalconfig.GlobalConfigMap()
	jwtSecret := (*config)["secrets"].(map[string]any)["jwt_secret"].(string)
	users.SetJWTSecret(jwtSecret)
	s.buildDbConfig()
	s.buildTokenBlacklist()
	s.buildHandlers()
	buildHttpin()
	s.buildMiddlewares()
}
