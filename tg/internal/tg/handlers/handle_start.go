package handlers

import (
	"context"
	"errors"
	"strings"

	contexthelpers "github.com/criptycpizza7/habit-tracker/common/context"
	"github.com/criptycpizza7/habit-tracker/common/users"
	gormusers "github.com/criptycpizza7/habit-tracker/common/users/gorm"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func (h *Handlers) HandleStart(ctx context.Context, b *bot.Bot, update *models.Update) {
	tgID := *contexthelpers.TgIDFromContext(ctx)
	parts := strings.Fields(update.Message.Text)
	token := parts[1]

	userCode := &users.TGIDCodeDto{
		TGID: tgID,
		Code: &token,
	}

	err := h.ctrls.UserController.ConfirmTG(userCode)
	if errors.Is(err, gormusers.ErrConfirmationCodeNotFound) {
		params := &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   "Код не найден, зарегистрируйтесь на сайте",
		}
		b.SendMessage(ctx, params)
		return
	}
	if err != nil {
		params := &bot.SendMessageParams{
			ChatID: update.Message.Chat.ID,
			Text:   "Ошибка при подтверждении токена, попробуйте еще раз",
		}
		b.SendMessage(ctx, params)
		return
	}

	params := &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "Аккаунт связан",
	}
	b.SendMessage(ctx, params)
}
