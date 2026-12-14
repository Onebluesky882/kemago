package group

import (
	"errors"

	"github.com/google/uuid"

	apperror "go-api/internal/appHandleError"
	appValidator "go-api/internal/validator"

	"github.com/gofiber/fiber/v3"
)

type Handler interface {
	HandleCreateGroup(c fiber.Ctx) error
}

type handlerGroup struct {
	service Service
}

func NewHandler(service Service) Handler {
	return &handlerGroup{
		service: service,
	}
}

func (h *handlerGroup) HandleCreateGroup(c fiber.Ctx) error {
	ctx := c.Context()

	var body CreateGroupRequest
	// 1. Bind Request Body
	if err := c.Bind().Body(&body); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}

	// 2. Validate Request
	if err := appValidator.Validate.Struct(body); err != nil {
		return fiber.NewError(
			fiber.StatusBadRequest,
			err.Error(),
		)
	}

	// 3. Get UserID from JWT
	userID, ok := c.Locals("userID").(string)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "unauthorized")
	}

	// 4. Parse Category UUID
	categoryID, err := uuid.Parse(body.CategoryID)
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "invalid category_id")
	}

	// 5. Default JoinPolicy
	joinPolicy := "open"
	if body.JoinPolicy != nil {
		joinPolicy = *body.JoinPolicy
	}

	// 6. Create Group Model
	group := &Group{
		Name:         body.Name,
		GroupAddress: NormalizeGroupAddress(body.GroupAddress),
		Description:  body.Description,
		CategoryID:   &categoryID,
		OwnerID:      userID,
		CoverImageID: body.CoverImageID,
		JoinPolicy:   joinPolicy,
		MaxMembers:   body.MaxMembers,
	}

	// 7. Call Service
	if err := h.service.CreateGroup(ctx, group); err != nil {
		var appErr *apperror.AppError
		if errors.As(err, &appErr) {

			return c.Status(appErr.StatusCode).JSON(
				apperror.Response(appErr),
			)
		}
		return err
	}

	return c.Status(fiber.StatusCreated).JSON(group)
}
