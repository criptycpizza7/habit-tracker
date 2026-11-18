package handlers

import "github.com/criptycpizza7/habit-tracker/common"

type Handlers struct {
	ctrls *common.Controllers
}

func (h *Handlers) SetControllers(ctrls *common.Controllers) {
	h.ctrls = ctrls
}
