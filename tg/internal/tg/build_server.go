package tg

import (
	"context"

	"github.com/criptycpizza7/habit-tracker/common"
	"github.com/criptycpizza7/habit-tracker/common/config"
	gormdb "github.com/criptycpizza7/habit-tracker/common/db/gorm_db"
	gormaccessors "github.com/criptycpizza7/habit-tracker/common/db/gorm_db/gorm_accessors"
	"github.com/criptycpizza7/habit-tracker/tg/internal/tg/middlewares"
	"github.com/go-telegram/bot"
	"gorm.io/gorm"
)

type TGBot struct {
	tg_bot *bot.Bot
	ctx    context.Context
	ctrls  *common.Controllers
	opts   []bot.Option
}

func (b *TGBot) makeControllers() {
	db_config := config.DBConfig{}
	config.MustLoadConfig(&db_config)

	gorm_cfg := &gorm.Config{
		TranslateError: true,
	}
	db := gormdb.New(db_config, gorm_cfg)
	accessors := gormaccessors.New(db)
	b.ctrls = common.MakeControllers(accessors)
}

func (b *TGBot) makeOptions() {
	b.opts = []bot.Option{
		bot.WithMiddlewares(
			middlewares.GetUserFromDbFactory(*b.ctrls),
			middlewares.Recoverer,
		),
	}
}

func (b *TGBot) BuildBot(ctx context.Context) {
	tg_config := &config.TelegramConfig{}
	config.MustLoadConfig(tg_config)
	b.makeControllers()
	b.makeOptions()
	tg_bot, err := bot.New(tg_config.Token, b.opts...)
	if err != nil {
		panic(err)
	}
	b.tg_bot = tg_bot
	b.ctx = ctx
	b.registerHandlers()
}

func (b *TGBot) Start() {
	b.tg_bot.Start(b.ctx)
}
