package helpers

import (
	"context"
	"log"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func SendMessage(ctx context.Context, b *bot.Bot, params *bot.SendMessageParams) *models.Message {
	message, err := b.SendMessage(ctx, params)
	if err != nil {
		log.Println(err)
		chatID, ok := params.ChatID.(int64)
		if !ok {
			log.Println("Cannot send error message")
		}
		b.SendMessage(ctx, DefaultErrorMessageParams(chatID))
	}
	return message
}

func EditMessage(ctx context.Context, b *bot.Bot, params *bot.EditMessageTextParams) *models.Message {
	message, err := b.EditMessageText(ctx, params)
	if err != nil {
		log.Println(err)
		chatID, ok := params.ChatID.(int64)
		if !ok {
			log.Println("Cannot send error message")
		}
		b.SendMessage(ctx, DefaultErrorMessageParams(chatID))
	}
	return message
}

func DeleteMessage(ctx context.Context, b *bot.Bot, params *bot.DeleteMessageParams) {
	_, err := b.DeleteMessage(ctx, params)
	if err != nil {
		log.Println(err)
	}
}
