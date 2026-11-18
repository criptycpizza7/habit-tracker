package handlers

import (
	"context"
	"fmt"
	"strings"

	contexthelpers "github.com/criptycpizza7/habit-tracker/common/context"
	skillsschema "github.com/criptycpizza7/habit-tracker/common/skills/schema"
	"github.com/criptycpizza7/habit-tracker/common/users"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

func (h *Handlers) HandleListHistory(ctx context.Context, b *bot.Bot, update *models.Update) {
	user := contexthelpers.UserFromContext(ctx)
	tgID := *contexthelpers.TgIDFromContext(ctx)

	limit := 15
	options := &skillsschema.ListStoryInputDto{
		BaseOptionsDto: skillsschema.BaseOptionsDto{
			Limit: &limit,
		},
	}
	story, err := h.ctrls.SkillController.ListStory(user.ID, options)
	if err != nil {
		params := &bot.SendMessageParams{
			ChatID: tgID,
			Text:   "Произошла ошибка, попробуйте позже",
		}
		b.SendMessage(ctx, params)
		return
	}
	story_strings := []string{}
	for index, skill := range story.Story {
		story_strings = append(story_strings, fmt.Sprintf(
			"%d. %s - %d/%.2f",
			index+1,
			skill.SkillName,
			skill.Time,
			skill.TimePercent,
		))
	}
	message := strings.Join(story_strings, "\n")
	params := &bot.SendMessageParams{
		ChatID: tgID,
		Text:   message,
	}
	b.SendMessage(ctx, params)
}

func parseAddTimeCommand(message string) (skillName string, time int, err error) {
	parts := strings.Fields(message)
	if len(parts) < 3 {
		return "", 0, fmt.Errorf("invalid command format")
	}
	skillName = parts[1]
	_, err = fmt.Sscanf(parts[2], "%d", &time)
	if err != nil {
		return "", 0, fmt.Errorf("invalid time format")
	}
	return skillName, time, nil
}

func (h *Handlers) HandleAddTime(ctx context.Context, b *bot.Bot, update *models.Update) {
	user := ctx.Value("user").(*users.UserDto)
	text := update.Message.Text
	skillName, time, err := parseAddTimeCommand(text)
	if err != nil {
		params := &bot.SendMessageParams{
			ChatID: update.Message.From.ID,
			Text:   "Неверный формат команды. Используйте: /addtime <имя навыка> <время>",
		}
		b.SendMessage(ctx, params)
		return
	}
	time_dto := &skillsschema.AddTimeDto{
		UserID:    user.ID,
		SkillName: &skillName,
		Time:      time,
	}
	_, err = h.ctrls.SkillController.AddTime(time_dto)
	if err != nil {
		params := &bot.SendMessageParams{
			ChatID: update.Message.From.ID,
			Text:   "Произошла ошибка, попробуйте позже",
		}
		b.SendMessage(ctx, params)
		return
	}
	params := &bot.SendMessageParams{
		ChatID: update.Message.From.ID,
		Text:   fmt.Sprintf("Добавлено %d минут к навыку \"%s\"", time, skillName),
	}
	b.SendMessage(ctx, params)
}
