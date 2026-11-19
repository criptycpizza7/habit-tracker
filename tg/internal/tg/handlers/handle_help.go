package handlers

import (
	"context"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func (h *Handlers) HandleHelp(ctx context.Context, b *bot.Bot, update *models.Update) {
	params := &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "Welcome to the bot!",
	}
	b.SendMessage(ctx, params)
}
