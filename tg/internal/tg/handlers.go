package tg

import (
	"github.com/criptycpizza7/habit-tracker/tg/internal/tg/consts"
	"github.com/criptycpizza7/habit-tracker/tg/internal/tg/handlers"
	"github.com/go-telegram/bot"
)

func registerTextHandlers(b *TGBot, hndls *handlers.Handlers) {
	b.tg_bot.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypeCommandStartOnly, hndls.HandleStart)
	b.tg_bot.RegisterHandler(bot.HandlerTypeMessageText, "/help", bot.MatchTypeExact, hndls.HandleHelp)
	b.tg_bot.RegisterHandler(bot.HandlerTypeMessageText, "/list_skills", bot.MatchTypePrefix, hndls.HandleListSkills)
	b.tg_bot.RegisterHandler(bot.HandlerTypeMessageText, "/add_skill", bot.MatchTypePrefix, hndls.HandleAddSkill)
	b.tg_bot.RegisterHandler(bot.HandlerTypeMessageText, "/list_history", bot.MatchTypePrefix, hndls.HandleListHistory)
	b.tg_bot.RegisterHandler(bot.HandlerTypeMessageText, "/add_time", bot.MatchTypePrefix, hndls.HandleAddTime)
}

func registerCallbackHandlers(b *TGBot, hndls *handlers.Handlers) {
	b.tg_bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, consts.DELETE_SKILL_CALLBACK_PREFIX, bot.MatchTypePrefix, hndls.HandleDeleteSkill)
	b.tg_bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, consts.PREV_PAGE_CALLBACK_PREFIX, bot.MatchTypePrefix, hndls.HandlePrevPage)
	b.tg_bot.RegisterHandler(bot.HandlerTypeCallbackQueryData, consts.NEXT_PAGE_CALLBACK_PREFIX, bot.MatchTypePrefix, hndls.HandleNextPage)
}

func (b *TGBot) registerHandlers() {
	hndls := &handlers.Handlers{}
	hndls.SetControllers(b.ctrls)
	registerTextHandlers(b, hndls)
	registerCallbackHandlers(b, hndls)
}
