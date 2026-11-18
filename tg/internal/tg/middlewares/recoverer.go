package middlewares

import (
	"context"
	"log"
	"runtime/debug"

	"github.com/criptycpizza7/habit-tracker/tg/internal/tg/helpers"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func Recoverer(next bot.HandlerFunc) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("recovered from panic: %v\n%s\n", r, debug.Stack())

				tg_user_id := helpers.GetFromId(update)

				if tg_user_id != 0 {
					params := helpers.DefaultErrorMessageParams(tg_user_id)
					if _, err := b.SendMessage(ctx, params); err != nil {
						log.Printf("failed to send error message: %v\n", err)
					}
				}
			}
		}()
		next(ctx, b, update)
	}
}
