package skillshandlers

import "github.com/criptycpizza7/habit-tracker/common/skills"

type SkillsHandlers struct {
	ctrl skills.ISkillController
}

func MakeHandlers(ctrl skills.ISkillController) *SkillsHandlers {
	return &SkillsHandlers{ctrl}
}
