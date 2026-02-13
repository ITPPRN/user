package controller

import (
	"github.com/gofiber/fiber/v2"

	"user-service/modules/entities/models"
	"user-service/pkg/middlewares"
)

type userController struct {
	userSrv models.UsersService
}

func NewUserController(router fiber.Router, userSrv models.UsersService) {
	controller := &userController{userSrv: userSrv}

	router.Get("user/:username", middlewares.InternalAuth(controller.FindByUsername))
}

func (h *userController) FindByUsername(c *fiber.Ctx) error {
	username := c.Params("username")

	if username == "" {
		return badReqErrResponse(c, "username is required")
	}

	res, err := h.userSrv.SyncUserByUserName(username)
	if err != nil {
		return responseWithError(c, err)
	}
	return responseSuccess(c, res)
}
