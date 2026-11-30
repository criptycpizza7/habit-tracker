package usershandlers

import (
	"github.com/criptycpizza7/habit-tracker/common/users"
)

type UserHandlers struct {
	ctrl users.IUserController
}

func MakeHandler(ctrl users.IUserController) *UserHandlers {
	return &UserHandlers{ctrl}
}
