package middlewares

import (
	"context"
	"log"

	"github.com/criptycpizza7/habit-tracker/common"
	contexthelpers "github.com/criptycpizza7/habit-tracker/common/context"
	"github.com/criptycpizza7/habit-tracker/common/db"
	"github.com/criptycpizza7/habit-tracker/tg/internal/tg/helpers"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func GetUserFromDbFactory(ctrls common.Controllers) func(bot.HandlerFunc) bot.HandlerFunc {
	return func(next bot.HandlerFunc) bot.HandlerFunc {
		return func(ctx context.Context, b *bot.Bot, update *models.Update) {
			tg_user_id := helpers.GetFromId(update)
			if tg_user_id == 0 {
				log.Printf("update couldn't be processed %d\n", update.ID)
				return
			}

			user, err := ctrls.UserController.GetUserByTelegramId(tg_user_id)
			if err == db.ErrUserNotFound {
				params := &bot.SendMessageParams{
					ChatID: tg_user_id,
					Text:   "Пользователь не найден, пожалуйста, зарегистрируйтесь через веб-приложение",
				}
				b.SendMessage(ctx, params)
				return
			}
			if err != nil {
				params := &bot.SendMessageParams{
					ChatID: tg_user_id,
					Text:   "Произошла ошибка, попробуйте позже",
				}
				b.SendMessage(ctx, params)
				return
			}
			ctx = contexthelpers.WithUserId(ctx, user.ID)
			ctx = contexthelpers.WithUser(ctx, *user)
			ctx = contexthelpers.WithTgID(ctx, tg_user_id)
			next(ctx, b, update)
		}
	}
}
