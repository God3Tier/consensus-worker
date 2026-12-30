package handler

import (
	"consensus/src/controller"
)

type Handler struct {
	controller controller.Ctr
}

func New(controller controller.Ctr) Handler {
	return Handler{
		controller: controller,
	}
}
