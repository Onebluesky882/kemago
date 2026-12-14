package group

import apperror "go-api/internal/appHandleError"

var (
	ErrGroupAlreadyExists = apperror.New(
		"GROUP_ALREADY_EXISTS",
		"Group already exists",
		409,
	)

	ErrGroupNotFound = apperror.New(
		"GROUP_NOT_FOUND",
		"Group not found",
		404,
	)

	ErrGroupFull = apperror.New(
		"GROUP_FULL",
		"Group has reached maximum members",
		409,
	)
)
