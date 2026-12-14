package member

import apperror "go-api/internal/appHandleError"

var (
	ErrGroupAddressNotFound = apperror.New(
		"GROUP_ADDRESS_NOT_FOUND",
		"Group address not found",
		404,
	)
)
