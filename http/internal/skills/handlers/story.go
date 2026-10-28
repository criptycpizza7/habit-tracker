package skillshandlers

import (
	"log"
	"net/http"

	"github.com/criptycpizza7/habit-tracker/common/db"
	skillsschema "github.com/criptycpizza7/habit-tracker/common/skills/schema"
	"github.com/criptycpizza7/habit-tracker/common/users"
	skillshelpers "github.com/criptycpizza7/habit-tracker/http/internal/skills/helpers"
	"github.com/criptycpizza7/habit-tracker/http/internal/web/helpers"
)

func (h *SkillsHandlers) ListStory(w http.ResponseWriter, r *http.Request) {
	user_id := r.Context().Value("user_id").(users.UserId)
	data := r.Context().Value("data").(*skillshelpers.ListStoryInput)
	story_options := skillsschema.ListStoryInputDto{
		BaseOptionsDto: skillsschema.BaseOptionsDto{
			Limit:  data.Limit,
			Offset: data.Offset,
			Search: data.Search,
		},
	}
	story, err := h.ctrl.ListStory(user_id, story_options)
	if err != nil {
		log.Println(err)
		helpers.WriteEmptyError(w, http.StatusInternalServerError)
		return
	}
	helpers.WriteResponse(w, http.StatusOK, story)
}

func (h *SkillsHandlers) DeleteStory(w http.ResponseWriter, r *http.Request) {
	user_id := r.Context().Value("user_id").(users.UserId)
	story_input := r.Context().Value("data").(*skillshelpers.DeleteStory)

	story := &skillsschema.DeleteStoryDto{
		UserId:  user_id,
		StoryId: story_input.StoryId,
	}
	skill, err := h.ctrl.DeleteStory(story)
	if err == db.ErrStoryNotFound {
		helpers.WriteError(w, http.StatusNotFound, "story not found")
		return
	}
	if err != nil {
		log.Println(err)
		helpers.WriteEmptyError(w, http.StatusInternalServerError)
		return
	}
	helpers.WriteResponse(w, http.StatusOK, skill)
}
