package skillshandlers

import (
	skillshelpers "github.com/criptycpizza7/habit-tracker/http/internal/skills/helpers"
	"github.com/criptycpizza7/habit-tracker/http/internal/web/middlewares"
	"github.com/criptycpizza7/habit-tracker/http/internal/web/router"
	"github.com/ggicci/httpin"
	"github.com/go-chi/chi/v5"
)

const (
	SKILLS_ROUTE     = "/skills"
	TIME_ROUTE       = SKILLS_ROUTE + "/time"
	TIME_BULK_ROUTE  = SKILLS_ROUTE + "/bulk" + "/time"
	STORY_ROUTE      = "/story"
	STORY_ITEM_ROUTE = STORY_ROUTE + "/{id}"
)

func (h *SkillsHandlers) RegisterHandlers(router *router.Router) {
	router.Group( // Группа скилов
		func(r chi.Router) {
			r.Use(middlewares.AuthMiddleware)

			r.With(
				httpin.NewInput(skillshelpers.ListSkillsInput{}),
				middlewares.ReadBodyMiddleware[skillshelpers.ListSkillsInput](),
			).Get(SKILLS_ROUTE, h.ListSkills)
			r.With(
				httpin.NewInput(skillshelpers.AddSkillInput{}),
				middlewares.ReadBodyMiddleware[skillshelpers.AddSkillInput](),
			).Post(SKILLS_ROUTE, h.AddSkill)
			r.With(
				httpin.NewInput(skillshelpers.DeleteSkill{}),
				middlewares.ReadBodyMiddleware[skillshelpers.DeleteSkill](),
			).Delete(SKILLS_ROUTE, h.DeleteSkill)
			r.With(
				httpin.NewInput(skillshelpers.AddTime{}),
				middlewares.ReadBodyMiddleware[skillshelpers.AddTime](),
			).Post(TIME_ROUTE, h.AddTime)
			r.With(
				httpin.NewInput(skillshelpers.AddTimeBulk{}),
				middlewares.ReadBodyMiddleware[skillshelpers.AddTimeBulk](),
			).Post(TIME_BULK_ROUTE, h.AddTimeBulk)
		},
	)

	router.Group( // Группа истории
		func(r chi.Router) {
			r.Use(middlewares.AuthMiddleware)

			r.With(
				httpin.NewInput(skillshelpers.ListStoryInput{}),
				middlewares.ReadBodyMiddleware[skillshelpers.ListStoryInput](),
			).Get(STORY_ROUTE, h.ListStory)
			r.With(
				httpin.NewInput(skillshelpers.DeleteStory{}),
				middlewares.ReadBodyMiddleware[skillshelpers.DeleteStory](),
			).Delete(STORY_ITEM_ROUTE, h.DeleteStory)
		},
	)
}
