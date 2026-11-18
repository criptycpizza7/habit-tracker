package skillshandlers

import (
	"log"
	"net/http"

	"github.com/google/uuid"

	contexthelpers "github.com/criptycpizza7/habit-tracker/common/context"
	"github.com/criptycpizza7/habit-tracker/common/db"
	skillsschema "github.com/criptycpizza7/habit-tracker/common/skills/schema"
	skillshelpers "github.com/criptycpizza7/habit-tracker/http/internal/skills/helpers"
	"github.com/criptycpizza7/habit-tracker/http/internal/web/helpers"
)

func (h *SkillsHandlers) ListSkills(w http.ResponseWriter, r *http.Request) {
	user_id := contexthelpers.UserIdFromContext(r.Context())
	data := contexthelpers.DataFromContext[skillshelpers.ListSkillsInput](r.Context())
	search_options := &skillsschema.ListSkillsOptionsDto{
		BaseOptionsDto: skillsschema.BaseOptionsDto{
			Limit:  data.Limit,
			Offset: data.Offset,
			Search: data.Search,
		},
	}
	skills_list, err := h.ctrl.ListSkills(*user_id, search_options)
	if err != nil {
		log.Println(err)
		helpers.WriteEmptyError(w, http.StatusInternalServerError)
		return
	}
	helpers.WriteResponse(w, http.StatusOK, skills_list)
}

func (h *SkillsHandlers) AddSkill(w http.ResponseWriter, r *http.Request) {
	user_id := contexthelpers.UserIdFromContext(r.Context())
	skill_input := contexthelpers.DataFromContext[skillshelpers.AddSkillInput](r.Context())

	skill_dto := &skillsschema.AddSkillDto{
		UserId:  *user_id,
		Name:    skill_input.Skill.Name,
		MaxTime: skill_input.Skill.MaxTime,
	}
	skill, err := h.ctrl.AddSkill(skill_dto)
	if err == db.ErrSkillAlreadyExists {
		helpers.WriteError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		log.Println(err)
		helpers.WriteEmptyError(w, http.StatusInternalServerError)
		return
	}
	skill_output := skillsschema.AddSkillOutput{
		Id:      skill.Id,
		Name:    skill.Name,
		MaxTime: skill.MaxTime,
	}
	helpers.WriteResponse(w, http.StatusOK, skill_output)
}

func (h *SkillsHandlers) DeleteSkill(w http.ResponseWriter, r *http.Request) {
	user_id := contexthelpers.UserIdFromContext(r.Context())
	skill_input := contexthelpers.DataFromContext[skillshelpers.DeleteSkill](r.Context())

	skill := &skillsschema.DeleteSkillDto{
		UserId:  *user_id,
		SkillId: skill_input.SkillId.SkillId,
	}
	err := h.ctrl.DeleteSkill(skill)
	if err == db.ErrSkillNotFound {
		helpers.WriteError(w, http.StatusNotFound, "skill not found")
		return
	}
	if err != nil {
		log.Println(err)
		helpers.WriteEmptyError(w, http.StatusInternalServerError)
		return
	}
	helpers.WriteResponse(w, http.StatusNoContent, nil)
}

func (h *SkillsHandlers) AddTime(w http.ResponseWriter, r *http.Request) {

	user_id := contexthelpers.UserIdFromContext(r.Context())
	skill_input := contexthelpers.DataFromContext[skillshelpers.AddTime](r.Context())

	skill_dto := &skillsschema.AddTimeDto{
		UserID:  *user_id,
		SkillId: &skill_input.Time.SkillId,
		Time:    skill_input.Time.Time,
	}
	skill, err := h.ctrl.AddTime(skill_dto)
	if err == db.ErrSkillNotFound {
		helpers.WriteError(w, http.StatusNotFound, "skill not found")
		return
	}
	if err != nil {
		log.Println(err)
		helpers.WriteEmptyError(w, http.StatusInternalServerError)
		return
	}
	helpers.WriteResponse(w, http.StatusOK, skill)
}

func (h *SkillsHandlers) AddTimeBulk(w http.ResponseWriter, r *http.Request) {
	user_id := contexthelpers.UserIdFromContext(r.Context())
	skill_input := contexthelpers.DataFromContext[skillshelpers.AddTimeBulk](r.Context())

	skill_dto := &skillsschema.AddTimeBulkDto{
		UserId: *user_id,
		Time:   skill_input.Time.Time,
		Skills: make([]*uuid.UUID, len(skill_input.Time.SkillIds)),
	}

	copy(skill_dto.Skills, skill_input.Time.SkillIds)

	skill, err := h.ctrl.AddTimeBulk(skill_dto)
	if err == db.ErrSkillNotFound {
		helpers.WriteError(w, http.StatusNotFound, "skill not found")
		return
	}
	if err != nil {
		log.Println(err)
		helpers.WriteEmptyError(w, http.StatusInternalServerError)
		return
	}
	helpers.WriteResponse(w, http.StatusOK, skill)
}
