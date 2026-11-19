package skillsschema

import (
	"github.com/criptycpizza7/habit-tracker/common/users"
	"github.com/google/uuid"
)

type AddSkillDto struct {
	UserId  users.UserId `json:"user_id"`
	Name    string       `json:"name"`
	MaxTime int          `json:"max_time"`
}

type DeleteSkillDto struct {
	UserId  users.UserId `json:"user_id"`
	SkillId uuid.UUID    `json:"skill_id"`
}

type SkillDto struct {
	Id          uuid.UUID    `json:"id"`
	UserId      users.UserId `json:"user_id"`
	Name        string       `json:"name"`
	CurrentTime int          `json:"current_time"`
	MaxTime     int          `json:"max_time"`
}

type SkillsDto struct {
	Skills []*SkillDto `json:"skills"`
}

type AddSkillOutput struct {
	Id      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	MaxTime int       `json:"max_time"`
}

type ListSkillsOptionsDto struct {
	BaseOptionsDto
}
