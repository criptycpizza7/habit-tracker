package handlers

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/google/uuid"

	contexthelpers "github.com/criptycpizza7/habit-tracker/common/context"
	"github.com/criptycpizza7/habit-tracker/common/db"
	skillsschema "github.com/criptycpizza7/habit-tracker/common/skills/schema"
	"github.com/criptycpizza7/habit-tracker/common/users"
	"github.com/criptycpizza7/habit-tracker/tg/internal/tg/consts"
	"github.com/criptycpizza7/habit-tracker/tg/internal/tg/helpers"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const skillsPerPageLimit = 5

func (h *Handlers) HandleListSkills(ctx context.Context, b *bot.Bot, update *models.Update) { // загружаем страницу номер 1
	user := contexthelpers.UserFromContext(ctx)
	tgID := *contexthelpers.TgIDFromContext(ctx)

	limit := skillsPerPageLimit
	options := &skillsschema.ListSkillsOptionsDto{
		BaseOptionsDto: skillsschema.BaseOptionsDto{
			Limit: &limit,
		},
	}
	skills, err := h.ctrls.SkillController.ListSkills(user.ID, options)
	if err != nil {
		log.Println(err)
		params := &bot.SendMessageParams{
			ChatID: tgID,
			Text:   "Произошла ошибка, попробуйте позже",
		}
		helpers.SendMessage(ctx, b, params)
		return
	}
	if len(skills.Skills) == 0 {
		params := &bot.SendMessageParams{
			ChatID: tgID,
			Text:   "У вас нет навыков",
		}
		helpers.SendMessage(ctx, b, params)
		return
	}
	sendSkillsKeyboard(ctx, b, tgID, skills.Skills, 1)

}

func parseAddSkillCommand(text string) (name string, maxTime int, err error) {
	parts := strings.Fields(text)
	if len(parts) < 3 {
		return "", 0, fmt.Errorf("invalid command format")
	}
	name = parts[1]
	_, err = fmt.Sscanf(parts[2], "%d", &maxTime)
	if err != nil {
		return "", 0, fmt.Errorf("invalid max time format")
	}
	return name, maxTime, nil
}

func makeSkillsKeyboard(skills []*skillsschema.SkillDto, page_number int) [][]models.InlineKeyboardButton {
	buttons := [][]models.InlineKeyboardButton{}
	for index, skill := range skills {
		buttons = append(buttons, []models.InlineKeyboardButton{{
			Text:         fmt.Sprintf("%d. %s ❌", (page_number-1)*skillsPerPageLimit+index+1, skill.Name),
			CallbackData: fmt.Sprintf("%s%d_%s", consts.DELETE_SKILL_CALLBACK_PREFIX, page_number, skill.Id),
		}})
	}
	buttons = append(buttons, []models.InlineKeyboardButton{{
		Text:         "⬅️",
		CallbackData: consts.PREV_PAGE_CALLBACK_PREFIX + fmt.Sprintf("%d", page_number),
	}, {
		Text:         "➡️",
		CallbackData: consts.NEXT_PAGE_CALLBACK_PREFIX + fmt.Sprintf("%d", page_number),
	}})
	return buttons
}

func sendSkillsKeyboard(ctx context.Context, b *bot.Bot, tgID int64, skills []*skillsschema.SkillDto, pageNumber int) {
	buttons := makeSkillsKeyboard(skills, pageNumber)
	message := "Ваши навыки:"
	params := &bot.SendMessageParams{
		ChatID: tgID,
		Text:   message,
		ReplyMarkup: models.InlineKeyboardMarkup{
			InlineKeyboard: buttons,
		},
	}

	helpers.SendMessage(ctx, b, params)
}

func (h *Handlers) HandleAddSkill(ctx context.Context, b *bot.Bot, update *models.Update) {
	user := *contexthelpers.UserFromContext(ctx)
	tgID := *contexthelpers.TgIDFromContext(ctx)
	text := update.Message.Text
	name, maxTime, err := parseAddSkillCommand(text)
	if err != nil {
		params := &bot.SendMessageParams{
			ChatID: tgID,
			Text:   "Неверный формат команды. Используйте: /add_skill <имя> <максимальное время>",
		}
		b.SendMessage(ctx, params)
		return
	}
	skill := &skillsschema.AddSkillDto{
		UserId:  users.UserId(user.ID),
		Name:    name,
		MaxTime: maxTime,
	}
	_, err = h.ctrls.SkillController.AddSkill(skill)
	if err == db.ErrSkillAlreadyExists {
		params := &bot.SendMessageParams{
			ChatID: tgID,
			Text:   fmt.Sprintf("Навык \"%s\" уже существует", name),
		}
		b.SendMessage(ctx, params)
		return
	}
	if err != nil {
		log.Println(err)
		params := &bot.SendMessageParams{
			ChatID: tgID,
			Text:   "Произошла ошибка, попробуйте позже",
		}
		b.SendMessage(ctx, params)
		return
	}
	params := &bot.SendMessageParams{
		ChatID: tgID,
		Text:   fmt.Sprintf("Навык \"%s\" с максимальным временем %d добавлен", name, maxTime),
	}
	b.SendMessage(ctx, params)
}

func parseCallbackCommandSkillID(text string) (uuid.UUID, error) {
	textParts := strings.Split(text, "_")
	rawSkillID := textParts[len(textParts)-1]
	skillID, err := uuid.Parse(rawSkillID)
	return skillID, err
}

func parseCallbackCommandPageNumber(text string) (int, error) {
	textParts := strings.Split(text, "_")
	var result int
	_, err := fmt.Sscanf(textParts[len(textParts)-1], "%d", &result)
	return result, err
}

func editSkillMessage(ctx context.Context, b *bot.Bot, tgID int64, skills []*skillsschema.SkillDto, pageNumber int, messageID int) {
	buttons := makeSkillsKeyboard(skills, pageNumber)
	message := "Ваши навыки:"
	params := &bot.EditMessageTextParams{
		ChatID:      tgID,
		MessageID:   messageID,
		Text:        message,
		ReplyMarkup: &models.InlineKeyboardMarkup{InlineKeyboard: buttons},
	}

	helpers.EditMessage(ctx, b, params)
}

func parseCallbackCommandPageNumberDeleteSkill(text string) (int, error) {
	textParts := strings.Split(text, "_")
	var result int
	_, err := fmt.Sscanf(textParts[len(textParts)-2], "%d", &result)
	return result, err
}

func (h *Handlers) HandleDeleteSkill(ctx context.Context, b *bot.Bot, update *models.Update) {
	userID := *contexthelpers.UserIdFromContext(ctx)
	tgID := *contexthelpers.TgIDFromContext(ctx)
	skillID, err := parseCallbackCommandSkillID(update.CallbackQuery.Data)
	if err != nil {
		log.Println(err)
		params := helpers.DefaultErrorMessageParams(tgID)
		b.SendMessage(ctx, params)
		return
	}
	deleteSkillDto := &skillsschema.DeleteSkillDto{
		UserId:  userID,
		SkillId: skillID,
	}
	err = h.ctrls.SkillController.DeleteSkill(deleteSkillDto)
	if err != nil {
		log.Println(err)
		params := helpers.DefaultErrorMessageParams(tgID)
		b.SendMessage(ctx, params)
		return
	}

	pageNumber, err := parseCallbackCommandPageNumberDeleteSkill(update.CallbackQuery.Data)
	if err != nil {
		log.Println(err)
		params := helpers.DefaultErrorMessageParams(tgID)
		b.SendMessage(ctx, params)
		return
	}
	limit := skillsPerPageLimit * 2                     // запрашиваем на эту страницу и предыдущую, чтобы при удалении последнего навыка на странице не остаться на пустой странице
	offset := max((pageNumber-2)*skillsPerPageLimit, 0) // Запрашиваем 2 страницы, но offset не может быть отрицательным
	options := &skillsschema.ListSkillsOptionsDto{
		BaseOptionsDto: skillsschema.BaseOptionsDto{
			Limit:  &limit,
			Offset: &offset,
		},
	}
	skillsDto, err := h.ctrls.SkillController.ListSkills(userID, options)

	if err != nil {
		log.Println(err)
		params := helpers.DefaultErrorMessageParams(tgID)
		b.SendMessage(ctx, params)
		return
	}
	if len(skillsDto.Skills) == 0 {
		params := &bot.SendMessageParams{
			ChatID: tgID,
			Text:   "У вас нет навыков",
		}
		helpers.SendMessage(ctx, b, params)
		helpers.DeleteMessage(ctx, b, &bot.DeleteMessageParams{
			ChatID:    tgID,
			MessageID: update.CallbackQuery.Message.Message.ID,
		})
		return
	}

	skills := skillsDto.Skills
	if len(skills) > skillsPerPageLimit {
		skills = skills[skillsPerPageLimit:] // забираем только скилы с последней страницы
	} else if len(skills) == skillsPerPageLimit {
		pageNumber = max(pageNumber-1, 1)
	}

	editSkillMessage(ctx, b, tgID, skills, pageNumber, update.CallbackQuery.Message.Message.ID)
}

func (h *Handlers) HandleNextPage(ctx context.Context, b *bot.Bot, update *models.Update) {
	user := contexthelpers.UserFromContext(ctx)
	tgID := *contexthelpers.TgIDFromContext(ctx)

	pageNumber, err := parseCallbackCommandPageNumber(update.CallbackQuery.Data)
	if err != nil {
		log.Println(err)
		params := helpers.DefaultErrorMessageParams(*contexthelpers.TgIDFromContext(ctx))
		b.SendMessage(ctx, params)
		return
	}
	limit := skillsPerPageLimit
	offset := pageNumber * skillsPerPageLimit // Нумерация страниц начинается с 1, поэтому для следующей страницы умножаем на limit
	options := &skillsschema.ListSkillsOptionsDto{
		BaseOptionsDto: skillsschema.BaseOptionsDto{
			Limit:  &limit,
			Offset: &offset,
		},
	}
	skills, err := h.ctrls.SkillController.ListSkills(user.ID, options)
	if err != nil {
		log.Println(err)
		params := helpers.DefaultErrorMessageParams(tgID)
		b.SendMessage(ctx, params)
		return
	}
	if len(skills.Skills) == 0 {
		// Если дошли до последней страницы, останавливаемся
		params := &bot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
			Text:            "Вы уже на последней странице",
			ShowAlert:       true,
		}
		b.AnswerCallbackQuery(ctx, params)
		return
	}

	editSkillMessage(ctx, b, tgID, skills.Skills, pageNumber+1, update.CallbackQuery.Message.Message.ID)
}

func (h *Handlers) HandlePrevPage(ctx context.Context, b *bot.Bot, update *models.Update) {
	user := contexthelpers.UserFromContext(ctx)
	tgID := *contexthelpers.TgIDFromContext(ctx)

	pageNumber, err := parseCallbackCommandPageNumber(update.CallbackQuery.Data)
	if err != nil {
		log.Println(err)
		params := helpers.DefaultErrorMessageParams(*contexthelpers.TgIDFromContext(ctx))
		b.SendMessage(ctx, params)
		return
	}
	if pageNumber <= 1 {
		// Если уже на первой странице, останавливаемся
		params := &bot.AnswerCallbackQueryParams{
			CallbackQueryID: update.CallbackQuery.ID,
			Text:            "Вы уже на первой странице",
			ShowAlert:       true,
		}
		b.AnswerCallbackQuery(ctx, params)
		return
	}
	offset := (pageNumber - 2) * skillsPerPageLimit // Нумерация страниц начинается с 1, поэтому для предыдущей страницы вычитаем 2 и умножаем на limit
	limit := skillsPerPageLimit
	options := &skillsschema.ListSkillsOptionsDto{
		BaseOptionsDto: skillsschema.BaseOptionsDto{
			Limit:  &limit,
			Offset: &offset,
		},
	}
	skills, err := h.ctrls.SkillController.ListSkills(user.ID, options)
	if err != nil {
		log.Println(err)
		params := helpers.DefaultErrorMessageParams(tgID)
		b.SendMessage(ctx, params)
		return
	}
	if len(skills.Skills) == 0 { // Если навыки были удалены в вебе
		params := &bot.SendMessageParams{
			ChatID: tgID,
			Text:   "У вас нет навыков",
		}
		helpers.SendMessage(ctx, b, params)
		return
	}

	editSkillMessage(ctx, b, tgID, skills.Skills, pageNumber-1, update.CallbackQuery.Message.Message.ID)
}
