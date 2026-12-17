package usersetting

import (
	"go-api/internal/models"

	"github.com/gofiber/fiber/v3"
)

type Handler interface {
	HandlerCreate(c fiber.Ctx) error
	HandlerGetByUserID(c fiber.Ctx) error
}

type handlerUserSetting struct {
	service Service
}

func NewHandler(service Service) Handler {
	return &handlerUserSetting{
		service: service,
	}
}

func (h *handlerUserSetting) HandlerCreate(c fiber.Ctx) error {
	var body models.UserSetting

	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	userID, ok := c.Locals("userID").(string)

	if !ok || userID == "" {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")

	}

	body.UserID = userID

	err := h.service.Create(c.Context(), &body)
	if err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusCreated)
}

func (h *handlerUserSetting) HandlerGetByUserID(c fiber.Ctx) error {
	userID, ok := c.Locals("userID").(string)
	if !ok || userID == "" {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}
	setting, err := h.service.GetByUserID(c.Context(), userID)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusOK).JSON(setting)
}
