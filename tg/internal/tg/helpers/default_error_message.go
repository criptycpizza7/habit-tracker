package helpers

import "github.com/go-telegram/bot"

func DefaultErrorMessageParams(chatID int64) *bot.SendMessageParams {
	return &bot.SendMessageParams{
		ChatID: chatID,
		Text:   "Произошла ошибка, попробуйте позже",
	}
}
