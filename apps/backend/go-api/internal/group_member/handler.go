package groupmember

import (
	"go-api/internal/models"

	"github.com/gofiber/fiber/v3"
)

type Handler interface {
	JoinGroup(c fiber.Ctx) error
	LeaveGroup(c fiber.Ctx) error
	FindMyGroups(c fiber.Ctx) error
	// PendingMember(ctx context.Context, groupID uuid.UUID, userID []string) error
	// AcceptMember(ctx context.Context, groupID uuid.UUID, userID []string) error
	// RejectMember(ctx context.Context, groupID uuid.UUID, userID []string) error
}

type groupMemberHandler struct {
	service Service
}

func NewHandler(service Service) Handler {
	return &groupMemberHandler{
		service: service,
	}
}

func (h *groupMemberHandler) JoinGroup(c fiber.Ctx) error {
	var body models.GroupMember
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	userID := c.Locals("userID").(string)

	body.UserID = userID

	err := h.service.JoinGroup(c.Context(), &body)

	if err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusCreated)
}

func (h *groupMemberHandler) LeaveGroup(c fiber.Ctx) error {
	return nil
}

func (h *groupMemberHandler) FindMyGroups(c fiber.Ctx) error {
	userID := c.Locals("userID").(string)
	_, err := h.service.FindMyGroups(c.Context(), userID)
	if err != nil {
		return nil
	}
	return nil
}
