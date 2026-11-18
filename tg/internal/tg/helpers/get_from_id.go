package helpers

import "github.com/go-telegram/bot/models"

func GetFromId(update *models.Update) int64 {
	switch {
	case update.Message != nil:
		return update.Message.From.ID
	case update.CallbackQuery != nil:
		return update.CallbackQuery.From.ID
	default:
		return 0
	}
}
