package skillshelpers

import (
	"github.com/google/uuid"
)

type addSkillInput struct {
	Name    string `json:"name" validate:"min=3,max=50"`
	MaxTime int    `json:"max_time" validate:"min=1"`
}

type AddSkillInput struct {
	Skill *addSkillInput `in:"body" validate:"required"`
}

type deleteSkillInput struct {
	SkillId uuid.UUID `json:"skill_id"`
}

type DeleteSkill struct {
	SkillId *deleteSkillInput `in:"body" validate:"required"`
}

type addTimeInput struct {
	SkillId uuid.UUID `json:"skill_id"`
	Time    int       `json:"time" validate:"min=1"`
}

type AddTime struct {
	Time *addTimeInput `in:"body" validate:"required"`
}

type addTimeBulkInput struct {
	SkillIds []*uuid.UUID `json:"skill_ids" validate:"min=1,dive,required"`
	Time     int          `json:"time" validate:"min=1"`
}

type AddTimeBulk struct {
	Time *addTimeBulkInput `in:"body" validate:"required"`
}

type DeleteStory struct {
	StoryId uuid.UUID `in:"path=id"`
}

type SkillOutput struct {
	Id          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	CurrentTime int       `json:"current_time"`
	MaxTime     int       `json:"max_time"`
}

type SkillsOutput struct {
	Skills []*SkillOutput `json:"skills"`
}

type ListSkillsInput struct {
	Limit  *int    `in:"query=limit" validate:"omitempty,min=1,max=50"`
	Offset *int    `in:"query=offset" validate:"omitempty,min=1"`
	Search *string `in:"query=search"`
}

type ListStoryInput struct {
	Limit  *int    `in:"query=limit" validate:"omitempty,min=1,max=50"`
	Offset *int    `in:"query=offset" validate:"omitempty,min=1"`
	Search *string `in:"query=search"`
}
