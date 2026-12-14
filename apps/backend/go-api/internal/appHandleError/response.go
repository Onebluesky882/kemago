package apperror

import "net/http"

var (
	// 400
	ErrBadRequest = New(
		"BAD_REQUEST",
		"Bad request",
		http.StatusBadRequest,
	)

	// 401
	ErrUnauthorized = New(
		"UNAUTHORIZED",
		"Unauthorized",
		http.StatusUnauthorized,
	)

	// 403
	ErrForbidden = New(
		"FORBIDDEN",
		"Forbidden",
		http.StatusForbidden,
	)

	// 404
	ErrNotFound = New(
		"RESOURCE_NOT_FOUND",
		"Resource not found",
		http.StatusNotFound,
	)

	// 405
	ErrMethodNotAllowed = New(
		"METHOD_NOT_ALLOWED",
		"Method not allowed",
		http.StatusMethodNotAllowed,
	)

	// 409
	ErrConflict = New(
		"RESOURCE_CONFLICT",
		"Resource already exists",
		http.StatusConflict,
	)

	// 410
	ErrGone = New(
		"RESOURCE_GONE",
		"Resource is no longer available",
		http.StatusGone,
	)

	// 422
	ErrValidation = New(
		"VALIDATION_ERROR",
		"Validation failed",
		http.StatusUnprocessableEntity,
	)

	// 429
	ErrTooManyRequests = New(
		"TOO_MANY_REQUESTS",
		"Too many requests",
		http.StatusTooManyRequests,
	)

	// 500
	ErrInternalServer = New(
		"INTERNAL_SERVER_ERROR",
		"Internal server error",
		http.StatusInternalServerError,
	)

	// 503
	ErrServiceUnavailable = New(
		"SERVICE_UNAVAILABLE",
		"Service unavailable",
		http.StatusServiceUnavailable,
	)
)

type ErrorResponse struct {
	Success bool        `json:"success"`
	Error   ErrorDetail `json:"error"`
}

type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func Response(err *AppError) ErrorResponse {
	return ErrorResponse{
		Success: false,
		Error: ErrorDetail{
			Code:    err.Code,
			Message: err.Message,
		},
	}
}
