package apperror

import (
	"net/http"
)

var (
	ErrGroupAlreadyExists = New(
		"GROUP_ALREADY_EXISTS",
		"Group already exists",
		409,
	)

	ErrGroupNotFound = New(
		"GROUP_NOT_FOUND",
		"Group not found",
		404,
	)
	ErrGroupUnavailable = New(
		"GROUP_UNAVAILABLE",
		"Group is unavailable",
		404,
	)

	ErrGroupFull = New(
		"GROUP_FULL",
		"Group has reached maximum members",
		409,
	)

	ErrGroupUnauthorized = New(
		"GROUP_UNAUTHORIZED", "You are not authorized to access this group", http.StatusForbidden,
	)

	ErrGroupAddressNotFound = New(
		"GROUP_ADDRESS_NOT_FOUND",
		"Group address not found",
		404,
	)
)
